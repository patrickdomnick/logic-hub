import type { TranslationKey } from '../../i18n';
import commonWgsl from '../../renderer/common.wgsl?raw';
import type { GamePlugin } from '../types';
import trailsWgsl from './shader.wgsl?raw';

export const TRAILS_SCENE_FLOATS = 1068;
export const TRAILS_SCENE_BUFFER_BYTES = TRAILS_SCENE_FLOATS * 4;

const TRAILS_ALERTS: Record<number, TranslationKey> = {
  1: 'trails.alert.blocked',
  2: 'trails.alert.branch',
  3: 'trails.alert.clueFull',
  4: 'trails.alert.splitLoop',
  5: 'trails.alert.beaconMissed',
};

export const TRAILS_PLUGIN: GamePlugin = {
  id: 'trails',
  nameKey: 'game.trails.name',
  taglineKey: 'game.trails.tagline',
  genreKey: 'game.trails.genre',
  summaryPointsKeys: ['game.trails.summaryGoal', 'game.trails.summaryControls', 'game.trails.summaryProgression'],
  mechanicChipKeys: ['game.trails.chip1', 'game.trails.chip2', 'game.trails.chip3', 'game.trails.chip4'],
  tipsKeys: ['game.trails.tip1', 'game.trails.tip2', 'game.trails.tip3'],
  rulesKeys: [
    'game.trails.rule1',
    'game.trails.rule2',
    'game.trails.rule3',
    'game.trails.rule4',
    'game.trails.rule5',
  ],
  alertKeys: TRAILS_ALERTS,
  hintKeys: {},
  wasmUrl: './games/trails.wasm',
  shaderCode: `${commonWgsl}\n${trailsWgsl}`,
  sceneFloats: TRAILS_SCENE_FLOATS,
  curatedCount: 100,
  tiers: [
    { id: 'grid3', labelKey: 'game.trails.tier1', rangeLabel: '1–25 · 3×3', startIndex: 0, endIndex: 24 },
    { id: 'grid4', labelKey: 'game.trails.tier2', rangeLabel: '26–50 · 4×4', startIndex: 25, endIndex: 49 },
    { id: 'grid5', labelKey: 'game.trails.tier3', rangeLabel: '51–75 · 5×5', startIndex: 50, endIndex: 74 },
    { id: 'grid6', labelKey: 'game.trails.tier4', rangeLabel: '76–100 · 6×6', startIndex: 75, endIndex: 99 },
  ],
};
