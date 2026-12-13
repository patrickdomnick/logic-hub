import type { AudioDiagnostics } from './audio/soundscape';
import type { LeaderboardKind } from './backend';
import type { RendererDiagnostics } from './renderer/webgpu';
import type { AppStore } from './store';
import type { CellTelemetry, EdgeTelemetry, NodeTelemetry, PropTelemetry, SimSnapshot } from './wasmBridge';

export interface MotionDiagnostics {
  enabled: boolean;
  active: boolean;
  level: number;
  clock: number;
}

export type SheetName = 'menu' | 'levels' | 'rules' | 'settings' | 'profile' | 'leaderboard' | 'feedback' | 'complete' | 'none';

export interface GameTestApi {
  version: string;
  getActiveGameId(): string;
  selectGame(gameId: string): Promise<void>;
  getSnapshot(): SimSnapshot;
  getCells(): CellTelemetry[];
  getNodes(): NodeTelemetry[];
  getEdges(): EdgeTelemetry[];
  getProps(): PropTelemetry[];
  getScreen(): string;
  getStoreSnapshot(): AppStore;
  getRendererDiagnostics(): RendererDiagnostics | null;
  getAudioDiagnostics(): AudioDiagnostics;
  stepTicks(ticks: number): Promise<SimSnapshot>;
  startLevel(levelIdx?: number): void;
  startCampaign(levelIdx?: number): void;
  startDaily(dateKey?: number): void;
  restart(): void;
  tapCell(idx: number): boolean;
  tapNode(idx: number): boolean;
  cycleEdge(edgeIdx: number): boolean;
  cycleEdgeByNodes(a: number, b: number): boolean;
  undo(): boolean;
  hint(): number;
  setSolarHour(hour: number): void;
  setTheme(themeIdx: number): void;
  simulatePwaUpdate(): void;
  getLeaderboardTab(): LeaderboardKind;
  setLeaderboardTab(kind: LeaderboardKind): Promise<void>;
  openSheet(name: SheetName): void;
  /** Battery Saver: pauses ambient motion so the board can rest at a true 0 FPS. */
  setBatterySaver(on: boolean): void;
  getMotionDiagnostics(): MotionDiagnostics;
}

declare global {
  interface Window {
    __GAME_TEST__?: GameTestApi;
  }
}

export function installTestBridge(api: GameTestApi): void {
  window.__GAME_TEST__ = api;
}
