import type { TranslationKey } from '../i18n';

export interface GameTierInfo {
  id: string;
  labelKey: TranslationKey;
  rangeLabel: string;
  startIndex: number; // 0-based
  endIndex: number;   // inclusive 0-based
}

export interface GamePlugin {
  id: string;
  nameKey: TranslationKey;
  taglineKey: TranslationKey;
  genreKey: TranslationKey;
  summaryPointsKeys: readonly TranslationKey[];
  mechanicChipKeys: readonly TranslationKey[];
  rulesKeys: readonly TranslationKey[];
  tipsKeys: readonly TranslationKey[];
  alertKeys: Readonly<Record<number, TranslationKey>>;
  hintKeys: Readonly<Record<number, TranslationKey>>;
  wasmUrl: string;
  shaderCode: string;
  sceneFloats: number;
  curatedCount: number;
  tiers: readonly GameTierInfo[];
}
