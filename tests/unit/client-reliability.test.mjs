import assert from 'node:assert/strict';
import { test } from 'node:test';
import { createBackendClient } from '../../src/backend.ts';
import {
  initErrorReporter,
  reportClientError,
  resetErrorReporterForTests,
} from '../../src/errorReporter.ts';
import { createDefaultStore } from '../../src/store.ts';

test('errorReporter filters noise, deduplicates, enforces 5-per-session cap, and correlates X-Request-Id', () => {
  resetErrorReporterForTests();
  const calls = [];
  const mockFetch = async (url, init) => {
    calls.push({ url, headers: init.headers, body: JSON.parse(init.body) });
    return new Response('{}', { status: 202 });
  };

  initErrorReporter({
    apiBaseUrl: 'https://api.example.test',
    appVersion: '0.1.0',
    enabled: true,
    getScreen: () => 'none',
    fetchFn: mockFetch,
    forceEnable: true,
  });

  reportClientError('error', 'Script error.');
  reportClientError('error', 'ResizeObserver loop completed');
  reportClientError('error', new Error('Boom from chrome-extension://abc/content.js'));
  assert.equal(calls.length, 0);

  reportClientError('wasm', new Error('Same crash'));
  reportClientError('wasm', new Error('Same crash'));
  assert.equal(calls.length, 1);
  assert.equal(calls[0].headers['X-Request-Id'], calls[0].body.requestId);

  for (let i = 0; i < 8; i++) {
    reportClientError('gpu-validation', `Shader error #${i}`);
  }
  assert.equal(calls.length, 5);
  resetErrorReporterForTests();
});

test('backend circuit breaker opens after 2 failures, queues outbox, and handles 426 upgrade required', async () => {
  const store = createDefaultStore();
  store.auth.userId = 'u_test';
  store.auth.token = 'tok_1234567890abcdef';

  let fetchCount = 0;
  let mode = '500';
  let upgradeCalls = 0;
  const seenVersionHeaders = [];

  const mockFetch = async (_url, init) => {
    fetchCount++;
    seenVersionHeaders.push(init?.headers?.['X-App-Version']);
    if (mode === '500') return new Response('{}', { status: 500 });
    if (mode === '426') return new Response('{"error":"upgrade_required"}', { status: 426, headers: { 'content-type': 'application/json' } });
    return new Response('{"ok":true}', { status: 200, headers: { 'content-type': 'application/json' } });
  };

  const client = createBackendClient(
    {
      version: 1,
      leaderboard: { mode: 'cloudflare', apiBaseUrl: 'https://api.example.test', requestTimeoutMs: 2000 },
    },
    {
      appVersion: '0.1.0',
      onUpgradeRequired: () => {
        upgradeCalls++;
      },
      fetchFn: mockFetch,
    },
  );

  await client.submitCompletion(store, { gameId: 'bridges', boardKey: 'level:0', noHints: true, completedAt: 100 });
  await client.submitCompletion(store, { gameId: 'bridges', boardKey: 'level:1', noHints: false, completedAt: 200 });
  assert.equal(fetchCount, 2);

  await client.submitCompletion(store, { gameId: 'bridges', boardKey: 'level:2', noHints: true, completedAt: 300 });
  assert.equal(fetchCount, 2);
  assert.equal(store.outbox.length, 3);
  assert.equal(seenVersionHeaders[0], '0.1.0');

  client.resetCircuit();
  mode = '426';
  const flushed426 = await client.flushOutbox(store);
  assert.equal(flushed426, 0);
  assert.equal(store.outbox.length, 3);
  assert.ok(upgradeCalls >= 1);

  mode = '200';
  const flushed200 = await client.flushOutbox(store);
  assert.equal(flushed200, 3);
  assert.equal(store.outbox.length, 0);
});
