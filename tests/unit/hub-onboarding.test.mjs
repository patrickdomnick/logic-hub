import assert from 'node:assert/strict';
import test from 'node:test';
import { createDefaultStore, migrateStore } from '../../src/store.ts';

test('fresh store defaults to onboarded=false for first-load Hub prompt', () => {
  const fresh = createDefaultStore();
  assert.equal(fresh.auth.onboarded, false);
});

test('returning legacy or pre-v0.5 stores migrate onboarded=true when progress or custom name exists', () => {
  const returningByName = migrateStore({
    version: 3,
    auth: { userId: '', token: '', displayName: 'Nova', avatarColor: '#38bdf8' },
  });
  assert.equal(returningByName.auth.onboarded, true);

  const returningByGameProgress = migrateStore({
    version: 3,
    auth: { userId: '', token: '', displayName: 'Player', avatarColor: '#38bdf8' },
    games: {
      bridges: { highestUnlocked: 2, levels: {}, dailies: {}, activeRun: null },
    },
  });
  assert.equal(returningByGameProgress.auth.onboarded, true);

  const blankMigrated = migrateStore({
    version: 3,
    auth: { userId: '', token: '', displayName: 'Player', avatarColor: '#38bdf8' },
    games: {},
  });
  assert.equal(blankMigrated.auth.onboarded, false);
});
