import type { TranslationKey } from '../../i18n';
import commonWgsl from '../../renderer/common.wgsl?raw';
import type { GamePlugin } from '../types';
import stepsWgsl from './shader.wgsl?raw';

export const STEPS_SCENE_FLOATS = 1120;
export const STEPS_SCENE_BUFFER_BYTES = STEPS_SCENE_FLOATS * 4;

const STEPS_ALERTS: Record<number, TranslationKey> = {
  1: 'steps.alert.blocked',
  2: 'steps.alert.branch',
  3: 'steps.alert.wrongSteps',
  4: 'steps.alert.chevron',
  5: 'steps.alert.closedLoop',
  6: 'steps.alert.deadEnd',
  7: 'steps.alert.needAnchor',
};

export const STEPS_PLUGIN: GamePlugin = {
  id: 'steps',
  nameKey: 'game.steps.name',
  taglineKey: 'game.steps.tagline',
  genreKey: 'game.steps.genre',
  summaryPointsKeys: ['game.steps.summaryGoal', 'game.steps.summaryControls', 'game.steps.summaryProgression'],
  mechanicChipKeys: ['game.steps.chip1', 'game.steps.chip2', 'game.steps.chip3', 'game.steps.chip4'],
  tipsKeys: ['game.steps.tip1', 'game.steps.tip2', 'game.steps.tip3'],
  rulesKeys: [
    'game.steps.rule1',
    'game.steps.rule2',
    'game.steps.rule3',
    'game.steps.rule4',
    'game.steps.rule5',
  ],
  alertKeys: STEPS_ALERTS,
  hintKeys: {},
  wasmUrl: './games/steps.wasm',
  shaderCode: `${commonWgsl}\n${stepsWgsl}`,
  sceneFloats: STEPS_SCENE_FLOATS,
  curatedCount: 100,
  tiers: [
    { id: 'strips', labelKey: 'game.steps.tier1', rangeLabel: '1–25 · 2×6–3×6', startIndex: 0, endIndex: 24 },
    { id: 'rooms', labelKey: 'game.steps.tier2', rangeLabel: '26–50 · 4×5–5×5', startIndex: 25, endIndex: 49 },
    { id: 'halls', labelKey: 'game.steps.tier3', rangeLabel: '51–75 · 5×5–5×6', startIndex: 50, endIndex: 74 },
    { id: 'master', labelKey: 'game.steps.tier4', rangeLabel: '76–100 · 6×6–7×7', startIndex: 75, endIndex: 99 },
  ],
};
