import assert from 'node:assert/strict';
import { test } from 'node:test';
import { dateKeyToNumber, formatDateKey } from '../../src/clock.ts';
import {
  SUPPORTED_LOCALES,
  TRANSLATIONS,
  isLanguagePref,
  resolveLocale,
  setLanguagePref,
  t,
} from '../../src/i18n.ts';
import {
  countCleanDailies,
  countCleanLevels,
  createDefaultStore,
  enqueueOutboxCompletion,
  getGameProgress,
  highestCleanLevel,
  migrateStore,
  recordDailyCompletion,
  recordLevelCompletion,
  setActiveRun,
} from '../../src/store.ts';

test('multi-game store defaults, monotonic hint-free completions, activeRun, and outbox deduplication', () => {
  const def = createDefaultStore();
  assert.equal(def.version, 1);
  assert.equal(def.activeGameId, 'bridges');
  assert.ok(def.games.chambers);
  assert.ok(def.games.trails);
  assert.ok(def.games.steps);
  assert.equal(def.settings.solarAuto, true);
  assert.equal(def.settings.autoCrossout, true);

  const migrated = migrateStore({ settings: { muted: true } });
  assert.equal(migrated.settings.muted, true);
  assert.equal(migrated.settings.hapticsEnabled, true);
  assert.equal(migrated.settings.autoCrossout, true);
  assert.equal(migrated.activeGameId, 'bridges');
  assert.equal(migrateStore({ settings: { autoCrossout: false } }).settings.autoCrossout, false);

  // Level 0 solved with hint: unlocks level 1, does NOT count as clean
  recordLevelCompletion(migrated, 'bridges', 0, false, 1000);
  const prog = getGameProgress(migrated, 'bridges');
  assert.equal(prog.highestUnlocked, 1);
  assert.equal(prog.levels[0].noHints, false);
  assert.equal(countCleanLevels(prog), 0);
  assert.equal(highestCleanLevel(prog), 0);

  // Level 0 replayed cleanly: upgrades monotonically to noHints = true
  recordLevelCompletion(migrated, 'bridges', 0, true, 2000);
  assert.equal(prog.levels[0].noHints, true);
  assert.equal(countCleanLevels(prog), 1);
  assert.equal(highestCleanLevel(prog), 1);

  // Re-playing cleanly->hinted never downgrades noHints
  recordLevelCompletion(migrated, 'bridges', 0, false, 3000);
  assert.equal(prog.levels[0].noHints, true);

  // Chambers progress & dailies are tracked independently
  recordLevelCompletion(migrated, 'chambers', 0, true, 1200);
  recordDailyCompletion(migrated, 'chambers', '20261210', true, 1300);
  assert.equal(countCleanLevels(getGameProgress(migrated, 'chambers')), 1);
  assert.equal(countCleanDailies(getGameProgress(migrated, 'chambers')), 1);

  // Trails progress & dailies are tracked independently
  recordLevelCompletion(migrated, 'trails', 0, true, 1400);
  recordDailyCompletion(migrated, 'trails', '20261210', true, 1500);
  assert.equal(countCleanLevels(getGameProgress(migrated, 'trails')), 1);
  assert.equal(countCleanDailies(getGameProgress(migrated, 'trails')), 1);

  // Steps progress & dailies are tracked independently
  recordLevelCompletion(migrated, 'steps', 0, true, 1600);
  recordDailyCompletion(migrated, 'steps', '20261215', true, 1700);
  assert.equal(countCleanLevels(getGameProgress(migrated, 'steps')), 1);
  assert.equal(countCleanDailies(getGameProgress(migrated, 'steps')), 1);

  // Daily completions track clean vs hinted separately
  recordDailyCompletion(migrated, 'bridges', '20261209', false, 1000);
  recordDailyCompletion(migrated, 'bridges', '20261210', true, 1500);
  assert.equal(countCleanDailies(prog), 1);

  // Active run persistence
  setActiveRun(migrated, 'bridges', {
    mode: 'sequence',
    levelIndex: 1,
    dateKey: '20261210',
    edgeCounts: [1, 0, 2],
    hintCount: 1,
  });
  const roundtrip = migrateStore(JSON.parse(JSON.stringify(migrated)));
  assert.deepEqual(getGameProgress(roundtrip, 'bridges').activeRun?.edgeCounts, [1, 0, 2]);
  assert.equal(getGameProgress(roundtrip, 'bridges').activeRun?.hintCount, 1);

  // Outbox deduplicates by (gameId, boardKey) and upgrades noHints monotonically
  enqueueOutboxCompletion(migrated, {
    gameId: 'bridges',
    boardKey: 'level:0',
    noHints: false,
    completedAt: 100,
    queuedAt: 1,
  });
  enqueueOutboxCompletion(migrated, {
    gameId: 'bridges',
    boardKey: 'level:0',
    noHints: true,
    completedAt: 200,
    queuedAt: 2,
  });
  assert.equal(migrated.outbox.length, 1);
  assert.equal(migrated.outbox[0].noHints, true);
});

test('i18n interpolation and clock date key formatting', () => {
  setLanguagePref('en');
  assert.equal(t('hud.progress', { done: 2, total: 5 }), '2/5 Done');
  assert.equal(t('game.chambers.name'), 'Chambers');
  assert.equal(t('game.trails.name'), 'Trails');
  assert.equal(t('game.steps.name'), 'Steps');
  assert.equal(t('settings.autoCrossout'), 'Auto-Crossout Invalid Tiles');
  const key = formatDateKey(new Date(Date.UTC(2026, 0, 15, 12, 0, 0)));
  assert.equal(key, '20260115');
  assert.equal(dateKeyToNumber(key), 20260115);
});

test('German localization: parity, placeholders, interpolation, auto-detection & migration', () => {
  assert.ok(SUPPORTED_LOCALES.includes('en'));
  assert.ok(SUPPORTED_LOCALES.includes('de'));

  const placeholderTokens = (text) => Array.from(text.matchAll(/\{[^}]+\}/g), (m) => m[0]).sort();
  const enKeys = Object.keys(TRANSLATIONS.en);
  const deKeys = Object.keys(TRANSLATIONS.de);
  assert.deepEqual(deKeys.sort(), [...enKeys].sort());
  for (const key of enKeys) {
    assert.ok(TRANSLATIONS.de[key].trim().length > 0, `Empty German translation for ${key}`);
    assert.deepEqual(
      placeholderTokens(TRANSLATIONS.de[key]),
      placeholderTokens(TRANSLATIONS.en[key]),
      `Placeholder mismatch for ${key}`,
    );
  }

  setLanguagePref('de');
  assert.equal(t('hud.progress', { done: 2, total: 5 }), '2/5 fertig');
  assert.equal(t('game.bridges.name'), 'Brücken');
  assert.equal(t('game.chambers.name'), 'Kammern');
  assert.equal(t('game.trails.name'), 'Pfade');
  assert.equal(t('game.steps.name'), 'Schritte');
  assert.equal(t('profile.syncOffline'), 'Offline- / Demo-Modus');

  const origDesc = Object.getOwnPropertyDescriptor(globalThis, 'navigator');
  const setNav = (nav) => Object.defineProperty(globalThis, 'navigator', { value: nav, configurable: true });
  try {
    setNav({ language: 'de-DE', languages: ['de-DE'] });
    assert.equal(resolveLocale('auto'), 'de');
    assert.equal(resolveLocale('en'), 'en');

    setNav({ language: 'de-AT', languages: ['de-AT'] });
    assert.equal(resolveLocale('auto'), 'de');

    setNav({ language: 'fr-FR', languages: ['fr-FR', 'de-CH'] });
    assert.equal(resolveLocale('auto'), 'de');
    assert.equal(resolveLocale('en'), 'en');

    setNav({ language: 'fr-FR', languages: ['fr-FR'] });
    assert.equal(resolveLocale('auto'), 'en');
    assert.equal(resolveLocale('de'), 'de');
  } finally {
    if (origDesc) Object.defineProperty(globalThis, 'navigator', origDesc);
    else delete globalThis.navigator;
    setLanguagePref('en');
  }

  assert.equal(isLanguagePref('auto'), true);
  assert.equal(isLanguagePref('en'), true);
  assert.equal(isLanguagePref('de'), true);
  assert.equal(isLanguagePref('fr'), false);
  assert.equal(isLanguagePref(null), false);

  assert.equal(migrateStore({ settings: { language: 'de' } }).settings.language, 'de');
  assert.equal(migrateStore({ settings: { language: 'xx' } }).settings.language, 'auto');
});
