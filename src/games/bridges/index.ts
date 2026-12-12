import commonWgsl from '../../renderer/common.wgsl?raw';
import type { GamePlugin } from '../types';
import bridgesWgsl from './shader.wgsl?raw';

export const BRIDGES_SCENE_FLOATS = 1304;
export const BRIDGES_SCENE_BUFFER_BYTES = BRIDGES_SCENE_FLOATS * 4;

export const BRIDGES_PLUGIN: GamePlugin = {
  id: 'bridges',
  nameKey: 'game.bridges.name',
  taglineKey: 'game.bridges.tagline',
  genreKey: 'game.bridges.genre',
  summaryPointsKeys: [
    'game.bridges.summaryGoal',
    'game.bridges.summaryControls',
    'game.bridges.summaryProgression',
  ],
  mechanicChipKeys: [
    'game.bridges.chip1',
    'game.bridges.chip2',
    'game.bridges.chip3',
    'game.bridges.chip4',
  ],
  rulesKeys: [
    'game.bridges.rule1',
    'game.bridges.rule2',
    'game.bridges.rule3',
    'game.bridges.rule4',
    'game.bridges.rule5',
  ],
  tipsKeys: [
    'game.bridges.tip1',
    'game.bridges.tip2',
    'game.bridges.tip3',
  ],
  alertKeys: {
    1: 'alert.crossing',
    2: 'alert.capacity',
    3: 'alert.disconnected',
  },
  hintKeys: {
    1: 'hint.added',
    2: 'hint.removed',
  },
  wasmUrl: './games/bridges.wasm',
  shaderCode: `${commonWgsl}\n${bridgesWgsl}`,
  sceneFloats: BRIDGES_SCENE_FLOATS,
  curatedCount: 100,
  tiers: [
    { id: 'classic', labelKey: 'game.bridges.tier1', rangeLabel: '1–25 · 4×4–6×6', startIndex: 0, endIndex: 24 },
    { id: 'roadblocks', labelKey: 'game.bridges.tier2', rangeLabel: '26–50 · 6×6–8×8', startIndex: 25, endIndex: 49 },
    { id: 'overpasses', labelKey: 'game.bridges.tier3', rangeLabel: '51–75 · 7×7–9×9', startIndex: 50, endIndex: 74 },
    { id: 'combined', labelKey: 'game.bridges.tier4', rangeLabel: '76–100 · 8×8–10×10', startIndex: 75, endIndex: 99 },
  ],
};
