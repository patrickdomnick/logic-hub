import { BRIDGES_PLUGIN } from './bridges';
import { CHAMBERS_PLUGIN } from './chambers';
import { STEPS_PLUGIN } from './steps';
import { TRAILS_PLUGIN } from './trails';
import type { GamePlugin } from './types';

export const GAME_REGISTRY: readonly GamePlugin[] = [BRIDGES_PLUGIN, CHAMBERS_PLUGIN, TRAILS_PLUGIN, STEPS_PLUGIN];

export function getGamePlugin(gameId: string): GamePlugin {
  return GAME_REGISTRY.find((g) => g.id === gameId) ?? GAME_REGISTRY[0];
}
