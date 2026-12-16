import { reportClientError } from './errorReporter';

declare const __APP_BUILD_ID__: string | undefined;

export interface SimExports {
  memory: WebAssembly.Memory;
  sim_reset: () => void;
  sim_load_level: (idx: number) => void;
  sim_load_daily: (dateKey: number) => void;
  sim_restart: () => void;
  sim_step: (dt: number) => void;
  sim_set_time_of_day: (hours: number) => void;
  sim_set_theme: (idx: number) => void;
  sim_set_option?: (key: number, val: number) => void;
  sim_undo: () => number;
  sim_hint: () => number;
  sim_tap_world: (wx: number, wz: number) => number;
  sim_right_click_world: (wx: number, wz: number) => number;
  sim_hover_world: (wx: number, wz: number) => number;
  sim_begin_drag: (wx: number, wz: number) => number;
  sim_hold_drag?: () => number;
  sim_update_drag: (wx: number, wz: number) => number;
  sim_end_drag: (wx: number, wz: number) => number;
  sim_tap_node: (idx: number) => number;
  sim_cycle_edge: (idx: number) => number;
  sim_cycle_edge_by_nodes: (a: number, b: number) => number;
  sim_restore_edge: (idx: number, count: number) => void;
  sim_finish_restore: (hintCount: number) => void;
  sim_node_count?: () => number;
  sim_save_len?: () => number;
  sim_save_get?: (idx: number) => number;
  sim_scene_ptr: () => number;
  sim_scene_len: () => number;
  sim_state_ptr: () => number;
  sim_state_len: () => number;
  sim_nodes_ptr: () => number;
  sim_nodes_len: () => number;
  sim_edges_ptr: () => number;
  sim_edges_len: () => number;
  sim_props_ptr: () => number;
  sim_props_len: () => number;
}

export type SimPhase = 'playing' | 'complete';
export type SimMode = 'sequence' | 'daily';

export interface CellTelemetry {
  index: number;
  wx: number;
  wy: number;
  wz: number;
  lit: boolean;
}

export interface NodeTelemetry {
  index: number;
  col: number;
  row: number;
  target: number;
  connected: number;
  wx: number;
  wy: number;
  wz: number;
  flags: number;
  satisfied: boolean;
  isolated: boolean;
  kind: number;
}

export interface EdgeTelemetry {
  index: number;
  a: number;
  b: number;
  count: number;
  isHorizontal: boolean;
  midX: number;
  midZ: number;
  hasOverpass: boolean;
  flags: number;
}

export interface PropTelemetry {
  index: number;
  col: number;
  row: number;
  kind: number; // 1=roadblock, 2=overpass
  pflags: number;
  wx: number;
  wz: number;
}

export interface AudioEventCounters {
  primarySeq: number;
  secondarySeq: number;
  removeSeq: number;
  satisfySeq: number;
  blockedSeq: number;
  undoSeq: number;
  hintSeq: number;
  victorySeq: number;
}

export interface SimSnapshot {
  phase: SimPhase;
  mode: SimMode;
  levelIndex: number;
  gridCols: number;
  gridRows: number;
  progressDone: number;
  progressTotal: number;
  undoCount: number;
  hintCount: number;
  themeIdx: number;
  solarHour: number;
  isSettled: boolean;
  shockProgress: number;
  seed: number;
  mechMask: number;
  selectedNode: number;
  hoveredNode: number;
  hoveredEdge: number;
  hintEdge: number;
  hintAction: number; // 0=none, 1=add, 2=remove
  alertKind: number;  // 0=none, 1=crossing, 2=capacity, 3=disconnected
  activeEdges: number;
  components: number;
  audio: AudioEventCounters;
}

const PHASE_NAMES: readonly SimPhase[] = ['playing', 'complete'];
const MODE_NAMES: readonly SimMode[] = ['sequence', 'daily'];

export class WasmSimulation {
  readonly exports: SimExports;
  readonly sceneFloats: number;
  readonly stateFloats: number;
  readonly nodesFloats: number;
  readonly edgesFloats: number;
  readonly propsFloats: number;

  private readonly scenePtr: number;
  private readonly statePtr: number;
  private readonly nodesPtr: number;
  private readonly edgesPtr: number;
  private readonly propsPtr: number;

  private constructor(exports: SimExports) {
    this.exports = exports;
    this.scenePtr = exports.sim_scene_ptr();
    this.sceneFloats = exports.sim_scene_len();
    this.statePtr = exports.sim_state_ptr();
    this.stateFloats = exports.sim_state_len();
    this.nodesPtr = exports.sim_nodes_ptr();
    this.nodesFloats = exports.sim_nodes_len();
    this.edgesPtr = exports.sim_edges_ptr();
    this.edgesFloats = exports.sim_edges_len();
    this.propsPtr = exports.sim_props_ptr();
    this.propsFloats = exports.sim_props_len();
  }

  static async load(wasmUrl: string): Promise<WasmSimulation> {
    const decoder = new TextDecoder();
    let wasmMemory: WebAssembly.Memory | null = null;
    let stdoutBuf = '';

    const wasiImports: WebAssembly.Imports = {
      wasi_snapshot_preview1: {
        fd_write: (fd: number, iovsPtr: number, iovsLen: number, nwrittenPtr: number): number => {
          if (!wasmMemory) return 0;
          const view = new DataView(wasmMemory.buffer);
          let written = 0;
          for (let i = 0; i < iovsLen; i++) {
            const ptr = view.getUint32(iovsPtr + i * 8, true);
            const len = view.getUint32(iovsPtr + i * 8 + 4, true);
            const bytes = new Uint8Array(wasmMemory.buffer, ptr, len);
            if (fd === 1 || fd === 2) {
              stdoutBuf += decoder.decode(bytes, { stream: true });
              const nl = stdoutBuf.lastIndexOf('\n');
              if (nl >= 0) {
                const lines = stdoutBuf.slice(0, nl);
                stdoutBuf = stdoutBuf.slice(nl + 1);
                if (fd === 2 && lines.trim()) console.warn('[sim]', lines);
              }
            }
            written += len;
          }
          view.setUint32(nwrittenPtr, written, true);
          return 0;
        },
        proc_exit: (code: number) => {
          throw new Error(`WASM sim exited with code ${code}`);
        },
        clock_time_get: (_id: number, _prec: bigint, outPtr: number): number => {
          if (wasmMemory) {
            const view = new DataView(wasmMemory.buffer);
            view.setBigUint64(outPtr, BigInt(Math.floor(performance.now() * 1e6)), true);
          }
          return 0;
        },
        environ_sizes_get: (countPtr: number, bufSizePtr: number): number => {
          if (wasmMemory) {
            const view = new DataView(wasmMemory.buffer);
            view.setUint32(countPtr, 0, true);
            view.setUint32(bufSizePtr, 0, true);
          }
          return 0;
        },
        environ_get: (): number => 0,
        random_get: (bufPtr: number, bufLen: number): number => {
          if (wasmMemory) {
            const target = new Uint8Array(wasmMemory.buffer, bufPtr, bufLen);
            crypto.getRandomValues(target);
          }
          return 0;
        },
      },
    };

    try {
      const buildId = typeof __APP_BUILD_ID__ === 'string' && __APP_BUILD_ID__.length > 0 ? __APP_BUILD_ID__ : '';
      const versionedUrl = buildId && !wasmUrl.includes('?') ? `${wasmUrl}?b=${encodeURIComponent(buildId)}` : wasmUrl;
      const response = await fetch(versionedUrl, { cache: 'no-cache' });
      if (!response.ok) {
        throw new Error(`HTTP ${response.status} loading ${versionedUrl}`);
      }
      let result: WebAssembly.WebAssemblyInstantiatedSource;
      if (typeof WebAssembly.instantiateStreaming === 'function') {
        try {
          result = await WebAssembly.instantiateStreaming(response.clone(), wasiImports);
        } catch {
          const buf = await response.arrayBuffer();
          result = await WebAssembly.instantiate(buf, wasiImports);
        }
      } else {
        const buf = await response.arrayBuffer();
        result = await WebAssembly.instantiate(buf, wasiImports);
      }

      const exports = result.instance.exports as unknown as SimExports & { _initialize?: () => void };
      wasmMemory = exports.memory;
      if (typeof exports._initialize === 'function') {
        exports._initialize();
      }
      exports.sim_reset();
      return new WasmSimulation(exports);
    } catch (err) {
      reportClientError('wasm', err);
      throw err;
    }
  }

  getSceneView(): Float32Array {
    return new Float32Array(this.exports.memory.buffer, this.scenePtr, this.sceneFloats);
  }

  private getStateView(): Float32Array {
    return new Float32Array(this.exports.memory.buffer, this.statePtr, this.stateFloats);
  }

  getSnapshot(): SimSnapshot {
    const s = this.getStateView();
    const seedLo = Math.round(s[13]) & 0xffff;
    const seedHi = Math.round(s[14]) & 0xffff;
    return {
      phase: PHASE_NAMES[Math.round(s[0])] ?? 'playing',
      mode: MODE_NAMES[Math.round(s[1])] ?? 'sequence',
      levelIndex: Math.round(s[2]),
      gridCols: Math.round(s[3]),
      gridRows: Math.round(s[4]),
      progressDone: Math.round(s[5]),
      progressTotal: Math.round(s[6]),
      undoCount: Math.round(s[7]),
      hintCount: Math.round(s[8]),
      themeIdx: Math.round(s[9]),
      solarHour: s[10],
      isSettled: s[11] > 0.5,
      shockProgress: s[12] ?? 0,
      seed: ((seedHi << 16) | seedLo) >>> 0,
      mechMask: Math.round(s[15]),
      audio: {
        primarySeq: Math.round(s[16]),
        secondarySeq: Math.round(s[17]),
        removeSeq: Math.round(s[18]),
        satisfySeq: Math.round(s[19]),
        blockedSeq: Math.round(s[20]),
        undoSeq: Math.round(s[21]),
        hintSeq: Math.round(s[22]),
        victorySeq: Math.round(s[23]),
      },
      selectedNode: Math.round(s[24]),
      hoveredNode: Math.round(s[25]),
      hoveredEdge: Math.round(s[26]),
      hintEdge: Math.round(s[27]),
      hintAction: Math.round(s[28]),
      alertKind: Math.round(s[29]),
      activeEdges: Math.round(s[30]),
      components: Math.round(s[31]),
    };
  }

  getNodes(): NodeTelemetry[] {
    const snap = this.getSnapshot();
    const count = this.exports.sim_node_count ? this.exports.sim_node_count() : snap.progressTotal;
    const view = new Float32Array(this.exports.memory.buffer, this.nodesPtr, this.nodesFloats);
    const out: NodeTelemetry[] = [];
    for (let i = 0; i < count; i++) {
      const off = i * 8;
      const flags = Math.round(view[off + 6]);
      out.push({
        index: i,
        col: Math.round(view[off + 0]),
        row: Math.round(view[off + 1]),
        target: Math.round(view[off + 2]),
        connected: Math.round(view[off + 3]),
        wx: view[off + 4],
        wy: 0.04,
        wz: view[off + 5],
        flags,
        satisfied: (flags & 2) !== 0,
        isolated: (flags & 4) !== 0,
        kind: Math.round(view[off + 7]),
      });
    }
    return out;
  }

  getCells(): CellTelemetry[] {
    return this.getNodes().map((n) => ({
      index: n.index,
      wx: n.wx,
      wy: n.wy,
      wz: n.wz,
      lit: n.satisfied,
    }));
  }

  getEdges(): EdgeTelemetry[] {
    const view = new Float32Array(this.exports.memory.buffer, this.edgesPtr, this.edgesFloats);
    const maxEdges = Math.floor(this.edgesFloats / 8);
    const out: EdgeTelemetry[] = [];
    for (let i = 0; i < maxEdges; i++) {
      const off = i * 8;
      const a = Math.round(view[off + 0]);
      const b = Math.round(view[off + 1]);
      if (a === 0 && b === 0) break;
      if (a < 0 || b < 0) break;
      out.push({
        index: i,
        a,
        b,
        count: Math.round(view[off + 2]),
        isHorizontal: view[off + 3] < 0.5,
        midX: view[off + 4],
        midZ: view[off + 5],
        hasOverpass: view[off + 6] > 0.5,
        flags: Math.round(view[off + 7]),
      });
    }
    return out;
  }

  getProps(): PropTelemetry[] {
    const view = new Float32Array(this.exports.memory.buffer, this.propsPtr, this.propsFloats);
    const maxProps = Math.floor(this.propsFloats / 8);
    const out: PropTelemetry[] = [];
    for (let i = 0; i < maxProps; i++) {
      const off = i * 8;
      const kind = Math.round(view[off + 2]);
      if (kind === 0) break;
      out.push({
        index: i,
        col: Math.round(view[off + 0]),
        row: Math.round(view[off + 1]),
        kind,
        pflags: Math.round(view[off + 3]),
        wx: view[off + 4],
        wz: view[off + 5],
      });
    }
    return out;
  }

  reset(): void {
    this.exports.sim_reset();
  }

  loadLevel(idx: number): void {
    this.exports.sim_load_level(idx);
  }

  loadDaily(dateKey: number): void {
    this.exports.sim_load_daily(dateKey);
  }

  restart(): void {
    this.exports.sim_restart();
  }

  step(dt: number): void {
    this.exports.sim_step(dt);
  }

  setTimeOfDayHours(hours: number): void {
    this.exports.sim_set_time_of_day(hours);
  }

  setTheme(idx: number): void {
    this.exports.sim_set_theme(idx);
  }

  tapWorld(wx: number, wz: number): boolean {
    return this.exports.sim_tap_world(wx, wz) === 1;
  }

  rightClickWorld(wx: number, wz: number): boolean {
    return this.exports.sim_right_click_world(wx, wz) === 1;
  }

  hoverWorld(wx: number, wz: number): boolean {
    return this.exports.sim_hover_world(wx, wz) === 1;
  }

  beginDrag(wx: number, wz: number): number {
    return this.exports.sim_begin_drag(wx, wz);
  }

  holdDrag(): boolean {
    return this.exports.sim_hold_drag?.() === 1;
  }

  updateDrag(wx: number, wz: number): number {
    return this.exports.sim_update_drag(wx, wz);
  }

  endDrag(wx: number, wz: number): boolean {
    return this.exports.sim_end_drag(wx, wz) === 1;
  }

  tapNode(idx: number): boolean {
    return this.exports.sim_tap_node(idx) === 1;
  }

  cycleEdge(idx: number): boolean {
    return this.exports.sim_cycle_edge(idx) === 1;
  }

  cycleEdgeByNodes(a: number, b: number): boolean {
    return this.exports.sim_cycle_edge_by_nodes(a, b) === 1;
  }

  undo(): boolean {
    return this.exports.sim_undo() === 1;
  }

  hint(): number {
    return this.exports.sim_hint();
  }

  setOption(key: number, val: number): void {
    this.exports.sim_set_option?.(key, val);
  }

  getSaveValues(): number[] {
    if (this.exports.sim_save_len && this.exports.sim_save_get) {
      const len = this.exports.sim_save_len();
      const out: number[] = [];
      for (let i = 0; i < len; i++) {
        out.push(this.exports.sim_save_get(i));
      }
      return out;
    }
    return this.getEdges().map((e) => e.count);
  }

  restoreBoard(edgeCounts: readonly number[], hintCount: number): void {
    for (let i = 0; i < edgeCounts.length; i++) {
      this.exports.sim_restore_edge(i, edgeCounts[i]);
    }
    this.exports.sim_finish_restore(hintCount);
  }
}
