import type { Soundscape } from '../../audio/soundscape';
import type { WasmSimulation } from '../../wasmBridge';

/** Must match `ORB_CELLS_PER_SEC` / `orbPhase` in src/games/bridges/shader.wgsl. */
export const ORB_CELLS_PER_SEC = 1.15;
const GOLDEN = 0.61803399;
const REFRESH_SEC = 0.4;

export function orbPhase(edgeIdx: number, lane: number): number {
  const v = edgeIdx * GOLDEN + lane * 0.5;
  return v - Math.floor(v);
}

interface OrbLane {
  edgeIdx: number;
  lane: number;
  period: number;
  degA: number;
  degB: number;
  panA: number;
  panB: number;
  glowA: number;
  glowB: number;
}

/**
 * Plays a soft, pitched "plink" whenever a courier orb reaches a station.
 * Each station sings its own number, so a busy network becomes a gentle melody.
 * Kinematics are mirrored from the shader so sound and light stay in sync.
 */
export class BridgesOrbAudio {
  private lanes: OrbLane[] = [];
  private sinceRefresh = REFRESH_SEC;

  invalidate(): void {
    this.sinceRefresh = REFRESH_SEC;
  }

  private refresh(sim: WasmSimulation): void {
    this.sinceRefresh = 0;
    const nodes = sim.getNodes();
    const edges = sim.getEdges();
    let maxAbsX = 1;
    for (const nd of nodes) maxAbsX = Math.max(maxAbsX, Math.abs(nd.wx));
    const lanes: OrbLane[] = [];
    for (const ed of edges) {
      if (ed.count <= 0) continue;
      const na = nodes[ed.a];
      const nb = nodes[ed.b];
      if (!na || !nb) continue;
      const span = Math.max(1, Math.abs(na.col - nb.col) + Math.abs(na.row - nb.row));
      for (let lane = 0; lane < ed.count; lane++) {
        lanes.push({
          edgeIdx: ed.index,
          lane,
          period: (2 * span) / ORB_CELLS_PER_SEC,
          degA: na.target + lane * 2,
          degB: nb.target + lane * 2,
          panA: na.wx / maxAbsX,
          panB: nb.wx / maxAbsX,
          glowA: na.satisfied ? 1 : 0.6,
          glowB: nb.satisfied ? 1 : 0.6,
        });
      }
    }
    this.lanes = lanes;
  }

  /** Detect station arrivals between two motion-clock samples. */
  update(sim: WasmSimulation, sound: Soundscape, prevClock: number, clock: number, dtSec: number): void {
    this.sinceRefresh += dtSec;
    if (this.sinceRefresh >= REFRESH_SEC) this.refresh(sim);
    if (clock <= prevClock || clock - prevClock > 0.25) return; // wrapped or stalled: skip silently
    for (const l of this.lanes) {
      const phase = orbPhase(l.edgeIdx, l.lane);
      const u0 = (prevClock / l.period + phase) * 2;
      const u1 = (clock / l.period + phase) * 2;
      const k0 = Math.floor(u0);
      const k1 = Math.floor(u1);
      if (k1 === k0) continue;
      // Even half-cycle boundary = back at station A, odd = arrived at station B
      if (k1 % 2 === 0) sound.playOrbTick(l.degA, l.panA, l.glowA);
      else sound.playOrbTick(l.degB, l.panB, l.glowB);
    }
  }
}
