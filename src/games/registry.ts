import { BRIDGES_PLUGIN } from './bridges';
import { CHAMBERS_PLUGIN } from './chambers';
import type { GamePlugin } from './types';

export const GAME_REGISTRY: readonly GamePlugin[] = [BRIDGES_PLUGIN, CHAMBERS_PLUGIN];

export function getGamePlugin(gameId: string): GamePlugin {
  return GAME_REGISTRY.find((g) => g.id === gameId) ?? GAME_REGISTRY[0];
}
