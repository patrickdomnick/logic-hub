import type { TranslationKey } from '../../i18n';
import commonWgsl from '../../renderer/common.wgsl?raw';
import type { GamePlugin } from '../types';
import chambersWgsl from './shader.wgsl?raw';

export const CHAMBERS_SCENE_FLOATS = 944;
export const CHAMBERS_SCENE_BUFFER_BYTES = CHAMBERS_SCENE_FLOATS * 4;

const CHAMBERS_ALERTS: Record<number, TranslationKey> = {
  1: 'chambers.alert.touching',
  2: 'chambers.alert.rowFull',
  3: 'chambers.alert.colFull',
  4: 'chambers.alert.roomFull',
  5: 'chambers.alert.locked',
  6: 'chambers.alert.linked',
};

export const CHAMBERS_PLUGIN: GamePlugin = {
  id: 'chambers',
  nameKey: 'game.chambers.name',
  taglineKey: 'game.chambers.tagline',
  genreKey: 'game.chambers.genre',
  summaryPointsKeys: [
    'game.chambers.summaryGoal',
    'game.chambers.summaryControls',
    'game.chambers.summaryProgression',
  ],
  mechanicChipKeys: [
    'game.chambers.chip1',
    'game.chambers.chip2',
    'game.chambers.chip3',
    'game.chambers.chip4',
  ],
  rulesKeys: [
    'game.chambers.rule1',
    'game.chambers.rule2',
    'game.chambers.rule3',
    'game.chambers.rule4',
    'game.chambers.rule5',
  ],
  tipsKeys: [
    'game.chambers.tip1',
    'game.chambers.tip2',
    'game.chambers.tip3',
    'game.chambers.tip4',
  ],
  alertKeys: CHAMBERS_ALERTS,
  hintKeys: {},
  wasmUrl: './games/chambers.wasm',
  shaderCode: `${commonWgsl}\n${chambersWgsl}`,
  sceneFloats: CHAMBERS_SCENE_FLOATS,
  curatedCount: 100,
  tiers: [
    { id: 'classic', labelKey: 'game.chambers.tier1', rangeLabel: '1–25 · 8×8', startIndex: 0, endIndex: 24 },
    { id: 'pillars', labelKey: 'game.chambers.tier2', rangeLabel: '26–50 · 8×8–9×9', startIndex: 25, endIndex: 49 },
    { id: 'specials', labelKey: 'game.chambers.tier3', rangeLabel: '51–75 · 9×9–10×10', startIndex: 50, endIndex: 74 },
    { id: 'linked', labelKey: 'game.chambers.tier4', rangeLabel: '76–100 · 10×10', startIndex: 75, endIndex: 99 },
  ],
};
