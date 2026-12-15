import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { DatabaseSync } from 'node:sqlite';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import worker from '../../workers/api/src/index.ts';

const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../..');
const MIGRATION_0001 = fs.readFileSync(path.join(ROOT, 'workers/api/migrations/0001_initial.sql'), 'utf8');

function createSqliteD1() {
  const db = new DatabaseSync(':memory:');
  db.exec('PRAGMA foreign_keys = ON;');
  db.exec(MIGRATION_0001);

  const makeStmt = (sql, params = []) => ({
    sql,
    params,
    bind(...args) {
      return makeStmt(sql, args);
    },
    async first() {
      const row = db.prepare(sql).get(...params);
      return row ?? null;
    },
    async all() {
      const results = db.prepare(sql).all(...params);
      return { results, success: true };
    },
    async run() {
      const info = db.prepare(sql).run(...params);
      return { success: true, meta: { changes: Number(info.changes ?? 0) } };
    },
  });

  return {
    db,
    d1: {
      prepare(sql) {
        return makeStmt(sql);
      },
    },
  };
}

async function callWorker(d1, pathname, opts = {}) {
  const req = new Request(`https://api.example.test${pathname}`, {
    method: opts.method ?? 'GET',
    headers: {
      Origin: opts.origin ?? 'http://localhost:5173',
      'X-Request-Id': opts.requestId ?? 'test-req-123456',
      ...(opts.appVersion ? { 'X-App-Version': opts.appVersion } : {}),
      ...(opts.token ? { Authorization: `Bearer ${opts.token}` } : {}),
      ...(opts.body ? { 'Content-Type': 'application/json' } : {}),
    },
    body: opts.body ? JSON.stringify(opts.body) : undefined,
  });
  const res = await worker.fetch(req, {
    DB: d1,
    ALLOWED_ORIGINS: 'http://localhost:5173',
    APP_VERSION: '0.1.0',
    ...(opts.minAppVersion ? { MIN_APP_VERSION: opts.minAppVersion } : {}),
  });
  const data = await res.json();
  return { res, data };
}

test('Worker health, LH sync codes, multi-game completions, hint-free Progress & Daily leaderboards, and telemetry', async () => {
  const { db, d1 } = createSqliteD1();

  // Health & Time + X-Request-Id echo
  const health = await callWorker(d1, '/api/health', { requestId: 'trace-abc-0001' });
  assert.equal(health.res.status, 200);
  assert.equal(health.res.headers.get('X-Request-Id'), 'trace-abc-0001');
  assert.equal(health.data.ok, true);
  assert.equal(health.data.gamesCount, 4);

  const time = await callWorker(d1, '/api/time');
  assert.equal(time.res.status, 200);
  assert.match(time.data.dateKey, /^\d{8}$/);

  // Register player A & player B
  const regA = await callWorker(d1, '/api/auth/register', {
    method: 'POST',
    body: { displayName: 'Nova', avatarColor: '#38bdf8', platform: 'ios-pwa' },
  });
  assert.equal(regA.res.status, 201);
  assert.ok(regA.data.token.length >= 32);

  const regB = await callWorker(d1, '/api/auth/register', {
    method: 'POST',
    body: { displayName: 'Orion', avatarColor: '#10b981', platform: 'desktop-pwa' },
  });
  assert.equal(regB.res.status, 201);

  // Sync code generate (LH-XXXX-XX) & single-use redeem
  const link = await callWorker(d1, '/api/auth/link-code', {
    method: 'POST',
    token: regA.data.token,
  });
  assert.equal(link.res.status, 201);
  assert.match(link.data.code, /^LH-[A-Z2-9]{4}-[A-Z2-9]{2}$/);

  const redeem = await callWorker(d1, '/api/auth/redeem', {
    method: 'POST',
    body: { code: link.data.code, platform: 'desktop-pwa' },
  });
  assert.equal(redeem.res.status, 200);
  assert.equal(redeem.data.userId, regA.data.userId);

  const reuse = await callWorker(d1, '/api/auth/redeem', {
    method: 'POST',
    body: { code: link.data.code },
  });
  assert.equal(reuse.res.status, 400);

  // Unknown game & invalid board rejected
  const badGame = await callWorker(d1, '/api/completions', {
    method: 'POST',
    token: regA.data.token,
    body: { gameId: 'unknown', boardKey: 'level:0', noHints: true },
  });
  assert.equal(badGame.res.status, 400);

  // Future daily board rejected
  const futureDaily = await callWorker(d1, '/api/completions', {
    method: 'POST',
    token: regA.data.token,
    body: { gameId: 'bridges', boardKey: 'daily:20991231', noHints: true },
  });
  assert.equal(futureDaily.res.status, 400);
  assert.equal(futureDaily.data.error, 'board_not_open_yet');

  // Player A finishes level 0 WITH hints -> synced, NOT counted on progress leaderboard
  const hintLv0 = await callWorker(d1, '/api/completions', {
    method: 'POST',
    token: regA.data.token,
    body: { gameId: 'bridges', boardKey: 'level:0', noHints: false, completedAt: 1000 },
  });
  assert.equal(hintLv0.res.status, 200);

  const lbProgEmpty = await callWorker(d1, '/api/leaderboard?game=bridges&kind=progress');
  assert.equal(lbProgEmpty.res.status, 200);
  assert.equal(lbProgEmpty.data.entries.length, 0);

  // Player A finishes daily WITH hints -> synced, NOT counted on daily leaderboard
  db.prepare('UPDATE users SET last_submit_ms = 0 WHERE user_id = ?').run(regA.data.userId);
  await callWorker(d1, '/api/completions', {
    method: 'POST',
    token: regA.data.token,
    body: { gameId: 'bridges', boardKey: `daily:${time.data.dateKey}`, noHints: false, completedAt: 1200 },
  });
  const lbDailyEmpty = await callWorker(d1, '/api/leaderboard?game=bridges&kind=daily');
  assert.equal(lbDailyEmpty.data.entries.length, 0);

  // Player A replays level 0 cleanly AND Player B solves levels 0 & 1 cleanly
  db.prepare('UPDATE users SET last_submit_ms = 0 WHERE user_id = ?').run(regA.data.userId);
  await callWorker(d1, '/api/completions', {
    method: 'POST',
    token: regA.data.token,
    body: { gameId: 'bridges', boardKey: 'level:0', noHints: true, completedAt: 2000 },
  });
  await callWorker(d1, '/api/completions', {
    method: 'POST',
    token: regB.data.token,
    body: { gameId: 'bridges', boardKey: 'level:0', noHints: true, completedAt: 1500 },
  });
  db.prepare('UPDATE users SET last_submit_ms = 0 WHERE user_id = ?').run(regB.data.userId);
  await callWorker(d1, '/api/completions', {
    method: 'POST',
    token: regB.data.token,
    body: { gameId: 'bridges', boardKey: 'level:1', noHints: true, completedAt: 1600 },
  });

  // Clean daily for Player A
  db.prepare('UPDATE users SET last_submit_ms = 0 WHERE user_id = ?').run(regA.data.userId);
  await callWorker(d1, '/api/completions', {
    method: 'POST',
    token: regA.data.token,
    body: { gameId: 'bridges', boardKey: `daily:${time.data.dateKey}`, noHints: true, completedAt: 2500 },
  });

  const lbProg = await callWorker(d1, '/api/leaderboard?game=bridges&kind=progress');
  assert.equal(lbProg.data.entries.length, 2);
  assert.equal(lbProg.data.entries[0].userId, regB.data.userId);
  assert.equal(lbProg.data.entries[0].count, 2);
  assert.equal(lbProg.data.entries[0].maxLevel, 2);
  assert.equal(lbProg.data.entries[1].userId, regA.data.userId);
  assert.equal(lbProg.data.entries[1].count, 1);

  const lbDaily = await callWorker(d1, '/api/leaderboard?game=bridges&kind=daily');
  assert.equal(lbDaily.data.entries.length, 1);
  assert.equal(lbDaily.data.entries[0].userId, regA.data.userId);
  assert.equal(lbDaily.data.entries[0].count, 1);

  // Re-submitting clean level 0 as hinted does NOT downgrade clean status
  db.prepare('UPDATE users SET last_submit_ms = 0 WHERE user_id = ?').run(regA.data.userId);
  await callWorker(d1, '/api/completions', {
    method: 'POST',
    token: regA.data.token,
    body: { gameId: 'bridges', boardKey: 'level:0', noHints: false, completedAt: 5000 },
  });
  const afterDown = db
    .prepare("SELECT no_hints, clean_at FROM completions WHERE user_id = ? AND board_key = 'level:0'")
    .get(regA.data.userId);
  assert.equal(afterDown.no_hints, 1);
  assert.equal(afterDown.clean_at, 2000);

  // Bi-directional sync across linked device token
  const syncMerge = await callWorker(d1, '/api/me/sync', {
    method: 'POST',
    token: redeem.data.token,
    body: {
      completions: [
        { gameId: 'bridges', boardKey: 'level:0', noHints: false, completedAt: 9999 }, // keep noHints=true
        { gameId: 'bridges', boardKey: 'level:2', noHints: false, completedAt: 3500 }, // new hinted clear synced
      ],
    },
  });
  assert.equal(syncMerge.res.status, 200);
  const compMap = new Map(syncMerge.data.completions.map((c) => [c.boardKey, c.noHints]));
  assert.equal(compMap.get('level:0'), true);
  assert.equal(compMap.get('level:2'), false);

  // Chambers completions & isolated leaderboards
  db.prepare('UPDATE users SET last_submit_ms = 0 WHERE user_id = ?').run(regA.data.userId);
  const chSub = await callWorker(d1, '/api/completions', {
    method: 'POST',
    token: regA.data.token,
    body: { gameId: 'chambers', boardKey: 'level:0', noHints: true, completedAt: 4100 },
  });
  assert.equal(chSub.res.status, 200);
  const lbChProg = await callWorker(d1, '/api/leaderboard?game=chambers&kind=progress');
  assert.equal(lbChProg.data.entries.length, 1);
  assert.equal(lbChProg.data.entries[0].userId, regA.data.userId);
  assert.equal(lbChProg.data.entries[0].count, 1);
  assert.equal((await callWorker(d1, '/api/leaderboard?game=chambers&kind=daily')).data.entries.length, 0);

  // Trails completions & isolated leaderboards
  db.prepare('UPDATE users SET last_submit_ms = 0 WHERE user_id = ?').run(regA.data.userId);
  const trSub = await callWorker(d1, '/api/completions', {
    method: 'POST',
    token: regA.data.token,
    body: { gameId: 'trails', boardKey: 'level:0', noHints: true, completedAt: 4200 },
  });
  assert.equal(trSub.res.status, 200);
  const lbTrProg = await callWorker(d1, '/api/leaderboard?game=trails&kind=progress');
  assert.equal(lbTrProg.data.entries.length, 1);
  assert.equal(lbTrProg.data.entries[0].userId, regA.data.userId);
  assert.equal(lbTrProg.data.entries[0].count, 1);
  assert.equal((await callWorker(d1, '/api/leaderboard?game=trails&kind=daily')).data.entries.length, 0);

  // Steps completions & isolated leaderboards
  db.prepare('UPDATE users SET last_submit_ms = 0 WHERE user_id = ?').run(regA.data.userId);
  const stSub = await callWorker(d1, '/api/completions', {
    method: 'POST',
    token: regA.data.token,
    body: { gameId: 'steps', boardKey: 'level:0', noHints: true, completedAt: 4400 },
  });
  assert.equal(stSub.res.status, 200);
  const lbStProg = await callWorker(d1, '/api/leaderboard?game=steps&kind=progress');
  assert.equal(lbStProg.data.entries.length, 1);
  assert.equal(lbStProg.data.entries[0].userId, regA.data.userId);
  assert.equal(lbStProg.data.entries[0].count, 1);
  assert.equal((await callWorker(d1, '/api/leaderboard?game=steps&kind=daily')).data.entries.length, 0);

  // Feedback, crash telemetry, 403 CORS & 426 Upgrade Required
  const fb = await callWorker(d1, '/api/feedback', {
    method: 'POST',
    token: regA.data.token,
    body: { category: 'idea', message: 'Add more logic games!', platform: 'ios-pwa' },
  });
  assert.equal(fb.res.status, 201);

  const err1 = await callWorker(d1, '/api/client-error', {
    method: 'POST',
    requestId: 'crash-trace-777',
    body: { kind: 'wasm', message: 'Out of memory', stack: 'at boot', appVersion: '0.1.0', screen: 'none' },
  });
  assert.equal(err1.res.status, 202);

  const evilOrigin = await callWorker(d1, '/api/auth/register', {
    method: 'POST',
    origin: 'https://evil.example',
    body: { displayName: 'Evil' },
  });
  assert.equal(evilOrigin.res.status, 403);

  const stale = await callWorker(d1, '/api/completions', {
    method: 'POST',
    token: regA.data.token,
    appVersion: '0.1.0',
    minAppVersion: '0.2.0',
    body: { gameId: 'bridges', boardKey: 'level:3', noHints: true },
  });
  assert.equal(stale.res.status, 426);
});
