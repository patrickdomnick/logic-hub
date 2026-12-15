export interface Env {
  DB: D1Database;
  ALLOWED_ORIGINS?: string;
  APP_VERSION?: string;
  MIN_APP_VERSION?: string;
}

const KNOWN_GAMES = new Set(['bridges', 'chambers', 'trails', 'steps']);
const BOARD_KEY_RE = /^(?:level:(?:0|[1-9]\d{0,5})|daily:20[2-9][0-9](?:0[1-9]|1[0-2])(?:0[1-9]|[12][0-9]|3[01]))$/;
const AVATAR_COLOR_RE = /^#[0-9a-fA-F]{6}$/;
const SYNC_CODE_RE = /^LH-[A-Z2-9]{4}-[A-Z2-9]{2}$/;
const REQUEST_ID_RE = /^[A-Za-z0-9._-]{8,64}$/;
const SYNC_ALPHABET = 'ABCDEFGHJKLMNPQRSTUVWXYZ23456789';
const LINK_CODE_TTL_MS = 15 * 60 * 1000;
const SUBMIT_COOLDOWN_MS = 1200;

function logEvent(level: 'info' | 'warn' | 'error', event: string, requestId: string, fields: Record<string, unknown> = {}): void {
  const payload = JSON.stringify({ level, event, requestId, ts: Date.now(), ...fields });
  if (level === 'error') console.error(payload);
  else if (level === 'warn') console.warn(payload);
  else console.log(payload);
}

function resolveRequestId(request: Request): string {
  const incoming = request.headers.get('X-Request-Id')?.trim() ?? '';
  if (REQUEST_ID_RE.test(incoming)) return incoming;
  if (typeof crypto.randomUUID === 'function') return crypto.randomUUID();
  return `${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 10)}`;
}

function checkCors(
  request: Request,
  env: Env,
  requestId: string,
): { allowed: boolean; headers: Record<string, string> } {
  const origin = request.headers.get('Origin')?.trim() ?? '';
  const allowedList = (env.ALLOWED_ORIGINS ?? '')
    .split(',')
    .map((s) => s.trim())
    .filter(Boolean);

  const isAllowedOrigin = !origin || allowedList.includes(origin);
  const headers: Record<string, string> = {
    'Access-Control-Allow-Methods': 'GET, POST, OPTIONS',
    'Access-Control-Allow-Headers': 'Content-Type, Authorization, X-Request-Id, X-App-Version',
    'Access-Control-Expose-Headers': 'X-Request-Id',
    'Vary': 'Origin',
    'X-Request-Id': requestId,
  };
  if (origin && isAllowedOrigin) {
    headers['Access-Control-Allow-Origin'] = origin;
  } else if (!origin && allowedList[0]) {
    headers['Access-Control-Allow-Origin'] = allowedList[0];
  }
  return { allowed: isAllowedOrigin, headers };
}

function jsonResponse(data: unknown, status: number, cors: Record<string, string>): Response {
  return new Response(JSON.stringify(data), {
    status,
    headers: {
      'Content-Type': 'application/json; charset=utf-8',
      'Cache-Control': 'no-store',
      ...cors,
    },
  });
}

async function sha256Hex(input: string): Promise<string> {
  const bytes = new TextEncoder().encode(input);
  const digest = await crypto.subtle.digest('SHA-256', bytes);
  return Array.from(new Uint8Array(digest))
    .map((b) => b.toString(16).padStart(2, '0'))
    .join('');
}

function randomHex(byteCount: number): string {
  const bytes = new Uint8Array(byteCount);
  crypto.getRandomValues(bytes);
  return Array.from(bytes)
    .map((b) => b.toString(16).padStart(2, '0'))
    .join('');
}

function generateSyncCode(): string {
  const bytes = new Uint8Array(6);
  crypto.getRandomValues(bytes);
  const pick = (i: number) => SYNC_ALPHABET[bytes[i] % SYNC_ALPHABET.length];
  return `LH-${pick(0)}${pick(1)}${pick(2)}${pick(3)}-${pick(4)}${pick(5)}`;
}

function sanitizeDisplayName(raw: unknown): string {
  if (typeof raw !== 'string') return 'Player';
  const cleaned = raw.replace(/[\u0000-\u001f<>]/g, '').trim().slice(0, 24);
  return cleaned || 'Player';
}

function sanitizeAvatarColor(raw: unknown): string {
  if (typeof raw === 'string' && AVATAR_COLOR_RE.test(raw.trim())) {
    return raw.trim();
  }
  return '#38bdf8';
}

async function readJsonBody(request: Request): Promise<Record<string, unknown> | null> {
  try {
    const parsed = await request.json();
    if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
      return parsed as Record<string, unknown>;
    }
    return null;
  } catch {
    return null;
  }
}

async function authenticateRequest(
  request: Request,
  env: Env,
  nowMs: number,
): Promise<{ userId: string; displayName: string; avatarColor: string; lastSubmitMs: number } | null> {
  const auth = request.headers.get('Authorization') ?? '';
  if (!auth.startsWith('Bearer ')) return null;
  const token = auth.slice('Bearer '.length).trim();
  if (token.length < 16) return null;

  const tokenHash = await sha256Hex(token);
  const row = await env.DB.prepare(
    `SELECT u.user_id, u.display_name, u.avatar_color, u.last_submit_ms
     FROM device_tokens dt
     JOIN users u ON u.user_id = dt.user_id
     WHERE dt.token_hash = ?1`,
  )
    .bind(tokenHash)
    .first<{ user_id: string; display_name: string; avatar_color: string; last_submit_ms: number }>();

  if (!row) return null;

  await env.DB.prepare('UPDATE device_tokens SET last_seen_at = ?1 WHERE token_hash = ?2')
    .bind(nowMs, tokenHash)
    .run();

  return {
    userId: row.user_id,
    displayName: row.display_name,
    avatarColor: row.avatar_color,
    lastSubmitMs: row.last_submit_ms,
  };
}

function parseSemver(v: string): [number, number, number] | null {
  const m = /^v?(\d+)\.(\d+)\.(\d+)/.exec(v.trim());
  return m ? [Number(m[1]), Number(m[2]), Number(m[3])] : null;
}

function isVersionBelow(current: string, min: string): boolean {
  const minVer = parseSemver(min);
  if (!minVer) return false;
  const curVer = parseSemver(current);
  if (!curVer) return true;
  for (let i = 0; i < 3; i++) {
    if (curVer[i] !== minVer[i]) return curVer[i] < minVer[i];
  }
  return false;
}

function formatUtcDateKey(nowMs: number): string {
  return new Date(nowMs).toISOString().slice(0, 10).replaceAll('-', '');
}

async function validateAndUpsertCompletion(
  env: Env,
  userId: string,
  nowMs: number,
  raw: Record<string, unknown>,
): Promise<{ ok: true; gameId: string; boardKey: string; noHints: boolean } | { ok: false; status: number; error: string }> {
  const gameId = typeof raw.gameId === 'string' ? raw.gameId.trim() : '';
  if (!KNOWN_GAMES.has(gameId)) return { ok: false, status: 400, error: 'unknown_game' };

  const boardKey = typeof raw.boardKey === 'string' ? raw.boardKey.trim() : '';
  if (!BOARD_KEY_RE.test(boardKey)) return { ok: false, status: 400, error: 'invalid_board_key' };

  let kind = 'level';
  let levelNum = -1;
  if (boardKey.startsWith('daily:')) {
    kind = 'daily';
    const dateStr = boardKey.slice('daily:'.length);
    if (dateStr > formatUtcDateKey(nowMs + 86_400_000)) {
      return { ok: false, status: 400, error: 'board_not_open_yet' };
    }
  } else {
    levelNum = Number.parseInt(boardKey.slice('level:'.length), 10);
  }

  const noHintsInt = raw.noHints === true || raw.noHints === 1 ? 1 : 0;
  const rawCompletedAt = Number(raw.completedAt ?? nowMs);
  const completedAt =
    Number.isFinite(rawCompletedAt) && rawCompletedAt > 0 && rawCompletedAt <= nowMs + 86_400_000
      ? Math.trunc(rawCompletedAt)
      : nowMs;
  const cleanAt = noHintsInt === 1 ? completedAt : 0;

  await env.DB.prepare(
    `INSERT INTO completions (game_id, board_key, user_id, kind, level_num, no_hints, completed_at, clean_at)
     VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8)
     ON CONFLICT (game_id, board_key, user_id) DO UPDATE SET
       no_hints = MAX(completions.no_hints, excluded.no_hints),
       clean_at = CASE
         WHEN completions.no_hints = 0 AND excluded.no_hints = 1 THEN excluded.clean_at
         ELSE completions.clean_at
       END,
       completed_at = MIN(completions.completed_at, excluded.completed_at)
     WHERE excluded.no_hints > completions.no_hints`,
  )
    .bind(gameId, boardKey, userId, kind, levelNum, noHintsInt, completedAt, cleanAt)
    .run();

  return { ok: true, gameId, boardKey, noHints: noHintsInt === 1 };
}

export default {
  async fetch(request: Request, env: Env): Promise<Response> {
    const requestId = resolveRequestId(request);
    const { allowed: corsAllowed, headers: cors } = checkCors(request, env, requestId);

    if (!corsAllowed && (request.method === 'OPTIONS' || request.method === 'POST')) {
      return jsonResponse({ error: 'origin_not_allowed', requestId }, 403, cors);
    }
    if (request.method === 'OPTIONS') {
      return new Response(null, { status: 204, headers: cors });
    }

    const url = new URL(request.url);
    const pathname = url.pathname;
    const nowMs = Date.now();

    try {
      if (request.method === 'GET' && pathname === '/api/health') {
        const row = await env.DB.prepare('SELECT COUNT(*) AS cnt FROM users').first<{ cnt: number }>();
        return jsonResponse(
          {
            ok: true,
            db: 'ok',
            usersCount: Number(row?.cnt ?? 0),
            gamesCount: KNOWN_GAMES.size,
            version: env.APP_VERSION ?? '0.1.0',
            requestId,
          },
          200,
          cors,
        );
      }

      if (request.method === 'GET' && pathname === '/api/time') {
        return jsonResponse({ nowMs, dateKey: formatUtcDateKey(nowMs), requestId }, 200, cors);
      }

      if (request.method === 'POST' && pathname === '/api/auth/register') {
        const body = (await readJsonBody(request)) ?? {};
        const userId = `u_${randomHex(12)}`;
        const token = randomHex(32);
        const tokenHash = await sha256Hex(token);
        const displayName = sanitizeDisplayName(body.displayName);
        const avatarColor = sanitizeAvatarColor(body.avatarColor);
        const platform = typeof body.platform === 'string' ? body.platform.slice(0, 32) : 'web';

        await env.DB.prepare(
          `INSERT INTO users (user_id, display_name, avatar_color, last_submit_ms, created_at, updated_at)
           VALUES (?1, ?2, ?3, 0, ?4, ?4)`,
        )
          .bind(userId, displayName, avatarColor, nowMs)
          .run();

        await env.DB.prepare(
          `INSERT INTO device_tokens (token_hash, user_id, platform, created_at, last_seen_at)
           VALUES (?1, ?2, ?3, ?4, ?4)`,
        )
          .bind(tokenHash, userId, platform, nowMs)
          .run();

        logEvent('info', 'user_registered', requestId, { userId, platform });
        return jsonResponse({ userId, token, displayName, avatarColor, requestId }, 201, cors);
      }

      if (request.method === 'POST' && pathname === '/api/auth/profile') {
        const user = await authenticateRequest(request, env, nowMs);
        if (!user) return jsonResponse({ error: 'unauthorized', requestId }, 401, cors);
        const body = await readJsonBody(request);
        if (!body) return jsonResponse({ error: 'invalid_json', requestId }, 400, cors);

        const displayName = sanitizeDisplayName(body.displayName);
        const avatarColor = sanitizeAvatarColor(body.avatarColor);
        await env.DB.prepare('UPDATE users SET display_name = ?1, avatar_color = ?2, updated_at = ?3 WHERE user_id = ?4')
          .bind(displayName, avatarColor, nowMs, user.userId)
          .run();

        return jsonResponse({ ok: true, displayName, avatarColor, requestId }, 200, cors);
      }

      if (request.method === 'POST' && pathname === '/api/auth/link-code') {
        const user = await authenticateRequest(request, env, nowMs);
        if (!user) return jsonResponse({ error: 'unauthorized', requestId }, 401, cors);

        const code = generateSyncCode();
        const codeHash = await sha256Hex(code);
        const expiresAt = nowMs + LINK_CODE_TTL_MS;

        await env.DB.prepare(
          `INSERT INTO link_codes (code_hash, user_id, expires_at, used_at, created_at)
           VALUES (?1, ?2, ?3, NULL, ?4)`,
        )
          .bind(codeHash, user.userId, expiresAt, nowMs)
          .run();

        return jsonResponse({ code, expiresAt, requestId }, 201, cors);
      }

      if (request.method === 'POST' && pathname === '/api/auth/redeem') {
        const body = await readJsonBody(request);
        const rawCode = typeof body?.code === 'string' ? body.code.trim().toUpperCase() : '';
        if (!SYNC_CODE_RE.test(rawCode)) {
          return jsonResponse({ error: 'invalid_code_format', requestId }, 400, cors);
        }

        const codeHash = await sha256Hex(rawCode);
        const link = await env.DB.prepare(
          `SELECT lc.user_id, lc.expires_at, lc.used_at, u.display_name, u.avatar_color
           FROM link_codes lc
           JOIN users u ON u.user_id = lc.user_id
           WHERE lc.code_hash = ?1`,
        )
          .bind(codeHash)
          .first<{ user_id: string; expires_at: number; used_at: number | null; display_name: string; avatar_color: string }>();

        if (!link || link.used_at !== null || link.expires_at < nowMs) {
          return jsonResponse({ error: 'code_expired_or_used', requestId }, 400, cors);
        }

        const claim = await env.DB.prepare('UPDATE link_codes SET used_at = ?1 WHERE code_hash = ?2 AND used_at IS NULL')
          .bind(nowMs, codeHash)
          .run();
        if (!claim.meta?.changes) {
          return jsonResponse({ error: 'code_already_claimed', requestId }, 409, cors);
        }

        const token = randomHex(32);
        const tokenHash = await sha256Hex(token);
        const platform = typeof body?.platform === 'string' ? body.platform.slice(0, 32) : 'web';
        await env.DB.prepare(
          `INSERT INTO device_tokens (token_hash, user_id, platform, created_at, last_seen_at)
           VALUES (?1, ?2, ?3, ?4, ?4)`,
        )
          .bind(tokenHash, link.user_id, platform, nowMs)
          .run();

        return jsonResponse(
          {
            userId: link.user_id,
            token,
            displayName: link.display_name,
            avatarColor: link.avatar_color,
            requestId,
          },
          200,
          cors,
        );
      }

      if (request.method === 'POST' && pathname === '/api/completions') {
        if (env.MIN_APP_VERSION && isVersionBelow(request.headers.get('X-App-Version') ?? '', env.MIN_APP_VERSION)) {
          return jsonResponse({ error: 'upgrade_required', minVersion: env.MIN_APP_VERSION, requestId }, 426, cors);
        }
        const user = await authenticateRequest(request, env, nowMs);
        if (!user) return jsonResponse({ error: 'unauthorized', requestId }, 401, cors);
        if (nowMs - user.lastSubmitMs < SUBMIT_COOLDOWN_MS) {
          logEvent('warn', 'rate_limited', requestId, { userId: user.userId });
          return jsonResponse({ error: 'rate_limited', requestId }, 429, cors);
        }

        const body = await readJsonBody(request);
        if (!body) return jsonResponse({ error: 'invalid_json', requestId }, 400, cors);

        const outcome = await validateAndUpsertCompletion(env, user.userId, nowMs, body);
        if (!outcome.ok) return jsonResponse({ error: outcome.error, requestId }, outcome.status, cors);

        await env.DB.prepare('UPDATE users SET last_submit_ms = ?1, updated_at = ?1 WHERE user_id = ?2')
          .bind(nowMs, user.userId)
          .run();

        return jsonResponse(
          { ok: true, gameId: outcome.gameId, boardKey: outcome.boardKey, noHints: outcome.noHints, requestId },
          200,
          cors,
        );
      }

      if (request.method === 'POST' && pathname === '/api/me/sync') {
        if (env.MIN_APP_VERSION && isVersionBelow(request.headers.get('X-App-Version') ?? '', env.MIN_APP_VERSION)) {
          return jsonResponse({ error: 'upgrade_required', minVersion: env.MIN_APP_VERSION, requestId }, 426, cors);
        }
        const user = await authenticateRequest(request, env, nowMs);
        if (!user) return jsonResponse({ error: 'unauthorized', requestId }, 401, cors);

        const body = (await readJsonBody(request)) ?? {};
        const incoming = Array.isArray(body.completions) ? body.completions.slice(0, 500) : [];
        for (const item of incoming) {
          if (item && typeof item === 'object' && !Array.isArray(item)) {
            await validateAndUpsertCompletion(env, user.userId, nowMs, item as Record<string, unknown>);
          }
        }

        const merged = await env.DB.prepare(
          `SELECT game_id, board_key, no_hints, completed_at
           FROM completions
           WHERE user_id = ?1
           ORDER BY completed_at DESC
           LIMIT 1000`,
        )
          .bind(user.userId)
          .all<{ game_id: string; board_key: string; no_hints: number; completed_at: number }>();

        return jsonResponse(
          {
            ok: true,
            profile: { displayName: user.displayName, avatarColor: user.avatarColor },
            completions: (merged.results ?? []).map((r) => ({
              gameId: r.game_id,
              boardKey: r.board_key,
              noHints: r.no_hints === 1,
              completedAt: r.completed_at,
            })),
            requestId,
          },
          200,
          cors,
        );
      }

      if (request.method === 'GET' && pathname === '/api/leaderboard') {
        const gameId = url.searchParams.get('game')?.trim() ?? 'bridges';
        const kind = url.searchParams.get('kind')?.trim() ?? 'progress';
        if (!KNOWN_GAMES.has(gameId)) {
          return jsonResponse({ error: 'unknown_game', requestId }, 400, cors);
        }
        if (kind !== 'progress' && kind !== 'daily') {
          return jsonResponse({ error: 'invalid_leaderboard_kind', requestId }, 400, cors);
        }

        const sql =
          kind === 'progress'
            ? `SELECT c.user_id, u.display_name, u.avatar_color,
                      COUNT(*) AS count_val,
                      (MAX(c.level_num) + 1) AS max_level,
                      MAX(c.clean_at) AS last_clean_at
               FROM completions c
               JOIN users u ON u.user_id = c.user_id
               WHERE c.game_id = ?1 AND c.kind = 'level' AND c.no_hints = 1
               GROUP BY c.user_id
               ORDER BY count_val DESC, max_level DESC, last_clean_at ASC
               LIMIT 50`
            : `SELECT c.user_id, u.display_name, u.avatar_color,
                      COUNT(*) AS count_val,
                      0 AS max_level,
                      MAX(c.clean_at) AS last_clean_at
               FROM completions c
               JOIN users u ON u.user_id = c.user_id
               WHERE c.game_id = ?1 AND c.kind = 'daily' AND c.no_hints = 1
               GROUP BY c.user_id
               ORDER BY count_val DESC, last_clean_at ASC
               LIMIT 50`;

        const result = await env.DB.prepare(sql)
          .bind(gameId)
          .all<{
            user_id: string;
            display_name: string;
            avatar_color: string;
            count_val: number;
            max_level: number;
          }>();

        const entries = (result.results ?? []).map((r, idx) => ({
          rank: idx + 1,
          userId: r.user_id,
          displayName: r.display_name,
          avatarColor: r.avatar_color,
          count: Number(r.count_val),
          maxLevel: Number(r.max_level),
        }));

        return jsonResponse({ gameId, kind, entries, requestId }, 200, cors);
      }

      if (request.method === 'POST' && pathname === '/api/feedback') {
        const body = await readJsonBody(request);
        if (!body) return jsonResponse({ error: 'invalid_json', requestId }, 400, cors);

        const user = await authenticateRequest(request, env, nowMs);
        const category = body.category === 'bug' || body.category === 'idea' ? body.category : 'feedback';
        const message = typeof body.message === 'string' ? body.message.trim().slice(0, 1200) : '';
        if (message.length < 3) {
          return jsonResponse({ error: 'message_too_short', requestId }, 400, cors);
        }

        const clientIp = request.headers.get('CF-Connecting-IP') ?? 'unknown';
        const clientHash = (await sha256Hex(`${clientIp}:${user?.userId ?? ''}`)).slice(0, 24);
        const id = `fb_${randomHex(10)}`;
        const displayName = sanitizeDisplayName(body.displayName ?? user?.displayName ?? 'Player');
        const platform = typeof body.platform === 'string' ? body.platform.slice(0, 32) : 'web';
        const ua = (request.headers.get('User-Agent') ?? '').slice(0, 240);
        const diagnostics = JSON.stringify({
          ...(typeof body.diagnostics === 'object' && body.diagnostics ? body.diagnostics : {}),
          requestId,
        }).slice(0, 4000);

        await env.DB.prepare(
          `INSERT INTO feedback_reports
           (id, user_id, client_hash, category, message, display_name, app_version, platform, user_agent, diagnostics_json, status, created_at)
           VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8, ?9, ?10, 'pending', ?11)`,
        )
          .bind(
            id,
            user?.userId ?? null,
            clientHash,
            category,
            message,
            displayName,
            env.APP_VERSION ?? '0.1.0',
            platform,
            ua,
            diagnostics,
            nowMs,
          )
          .run();

        return jsonResponse({ ok: true, id, requestId }, 201, cors);
      }

      if (request.method === 'POST' && pathname === '/api/client-error') {
        const body = await readJsonBody(request);
        if (!body) return jsonResponse({ error: 'invalid_json', requestId }, 400, cors);

        const kind = typeof body.kind === 'string' ? body.kind.slice(0, 32) : 'error';
        const message = typeof body.message === 'string' ? body.message.trim().slice(0, 600) : '';
        if (!message) return jsonResponse({ error: 'missing_message', requestId }, 400, cors);

        const stack = typeof body.stack === 'string' ? body.stack.slice(0, 2000) : '';
        const appVersion = typeof body.appVersion === 'string' ? body.appVersion.slice(0, 32) : '';
        const platform = typeof body.platform === 'string' ? body.platform.slice(0, 32) : 'web';
        const screen = typeof body.screen === 'string' ? body.screen.slice(0, 32) : 'unknown';
        const ua = (request.headers.get('User-Agent') ?? '').slice(0, 240);
        const fp = (await sha256Hex(`${kind}|${message.slice(0, 140)}|${stack.split('\n')[0] ?? ''}`)).slice(0, 32);

        await env.DB.prepare(
          `INSERT INTO client_errors
           (fingerprint, kind, message, stack, first_version, last_version, platform, user_agent, screen, request_id, count, first_seen, last_seen, status)
           VALUES (?1, ?2, ?3, ?4, ?5, ?5, ?6, ?7, ?8, ?9, 1, ?10, ?10, 'pending')
           ON CONFLICT (fingerprint) DO UPDATE SET
             count = client_errors.count + 1,
             last_seen = excluded.last_seen,
             last_version = excluded.last_version,
             request_id = excluded.request_id`,
        )
          .bind(fp, kind, message, stack, appVersion, platform, ua, screen, requestId, nowMs)
          .run();

        return jsonResponse({ ok: true, fingerprint: fp, requestId }, 202, cors);
      }

      return jsonResponse({ error: 'not_found', requestId }, 404, cors);
    } catch (err) {
      logEvent('error', 'internal_error', requestId, {
        path: pathname,
        message: err instanceof Error ? err.message : String(err),
      });
      return jsonResponse({ error: 'internal_error', requestId }, 500, cors);
    }
  },
};
