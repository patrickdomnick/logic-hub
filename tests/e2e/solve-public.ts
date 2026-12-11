import type { EdgeTelemetry, NodeTelemetry, PropTelemetry } from '../../src/wasmBridge';

/**
 * Zero-spoiler Hashiwokakero solver used strictly by E2E & AI playtests
 * operating only on public Node/Edge/Prop telemetry (never reading private WASM state).
 */
export function solvePublicBoard(
  nodes: readonly NodeTelemetry[],
  edges: readonly EdgeTelemetry[],
  props: readonly PropTelemetry[],
): number[] {
  const nCnt = nodes.length;
  const eCnt = edges.length;
  const target = nodes.map((n) => n.target);
  const conn = new Array<number>(nCnt).fill(0);
  const val = new Array<number>(eCnt).fill(-1);
  const blocked = new Array<number>(eCnt).fill(0);
  const nodeEdges: number[][] = Array.from({ length: nCnt }, () => []);
  const confl: number[][] = Array.from({ length: eCnt }, () => []);

  const hasOverpassAt = (col: number, row: number): boolean =>
    props.some((p) => p.kind === 2 && p.col === col && p.row === row);

  for (let e = 0; e < eCnt; e++) {
    nodeEdges[edges[e].a].push(e);
    nodeEdges[edges[e].b].push(e);
  }

  for (let a = 0; a < eCnt; a++) {
    if (!edges[a].isHorizontal) continue;
    const na = nodes[edges[a].a];
    const nb = nodes[edges[a].b];
    const cMin = Math.min(na.col, nb.col);
    const cMax = Math.max(na.col, nb.col);
    const rH = na.row;
    for (let b = 0; b < eCnt; b++) {
      if (edges[b].isHorizontal) continue;
      const oa = nodes[edges[b].a];
      const ob = nodes[edges[b].b];
      const rMin = Math.min(oa.row, ob.row);
      const rMax = Math.max(oa.row, ob.row);
      const cV = oa.col;
      if (cV > cMin && cV < cMax && rH > rMin && rH < rMax) {
        if (hasOverpassAt(cV, rH)) continue;
        confl[a].push(b);
        confl[b].push(a);
      }
    }
  }

  const uf = new Array<number>(nCnt);
  const find = (x: number): number => {
    while (uf[x] !== x) {
      uf[x] = uf[uf[x]];
      x = uf[x];
    }
    return x;
  };

  const nodeOK = (n: number): boolean => {
    if (conn[n] > target[n]) return false;
    let avail = 0;
    for (const e of nodeEdges[n]) {
      if (val[e] < 0 && blocked[e] === 0) avail += 2;
    }
    return conn[n] + avail >= target[n];
  };

  const connectivityOK = (): boolean => {
    for (let i = 0; i < nCnt; i++) uf[i] = i;
    for (let e = 0; e < eCnt; e++) {
      if (val[e] > 0 || (val[e] < 0 && blocked[e] === 0)) {
        const ra = find(edges[e].a);
        const rb = find(edges[e].b);
        if (ra !== rb) uf[ra] = rb;
      }
    }
    const root = find(0);
    for (let i = 1; i < nCnt; i++) {
      if (find(i) !== root) return false;
    }

    for (let i = 0; i < nCnt; i++) uf[i] = i;
    for (let e = 0; e < eCnt; e++) {
      if (val[e] > 0) {
        const ra = find(edges[e].a);
        const rb = find(edges[e].b);
        if (ra !== rb) uf[ra] = rb;
      }
    }
    const open = new Array<boolean>(nCnt).fill(false);
    for (let i = 0; i < nCnt; i++) {
      if (conn[i] !== target[i]) open[find(i)] = true;
    }
    let comps = 0;
    let hasSealed = false;
    for (let i = 0; i < nCnt; i++) {
      if (uf[i] === i) {
        comps++;
        if (!open[i]) hasSealed = true;
      }
    }
    return !(hasSealed && comps > 1);
  };

  const pickEdge = (): number => {
    for (let e = 0; e < eCnt; e++) {
      if (val[e] < 0 && blocked[e] > 0) return e;
    }
    let best = -1;
    let bestSlack = 1e9;
    for (let n = 0; n < nCnt; n++) {
      let avail = 0;
      let und = -1;
      for (const e of nodeEdges[n]) {
        if (val[e] < 0) {
          if (und < 0) und = e;
          if (blocked[e] === 0) avail += 2;
        }
      }
      if (und < 0) continue;
      const need = target[n] - conn[n];
      const slack = need === 0 ? -1 : avail - need;
      if (slack < bestSlack) {
        bestSlack = slack;
        best = und;
      }
    }
    return best;
  };

  const assign = (e: number, v: number): boolean => {
    val[e] = v;
    conn[edges[e].a] += v;
    conn[edges[e].b] += v;
    if (v > 0) {
      for (const c of confl[e]) blocked[c]++;
    }
    let ok = nodeOK(edges[e].a) && nodeOK(edges[e].b);
    if (ok && v > 0) {
      for (const c of confl[e]) {
        if (!nodeOK(edges[c].a) || !nodeOK(edges[c].b)) {
          ok = false;
          break;
        }
      }
    }
    return ok;
  };

  const unassign = (e: number, v: number): void => {
    val[e] = -1;
    conn[edges[e].a] -= v;
    conn[edges[e].b] -= v;
    if (v > 0) {
      for (const c of confl[e]) blocked[c]--;
    }
  };

  let steps = 0;
  const dfs = (): boolean => {
    steps++;
    if (steps > 100_000 || !connectivityOK()) return false;
    const e = pickEdge();
    if (e < 0) {
      for (let i = 0; i < nCnt; i++) {
        if (conn[i] !== target[i]) return false;
      }
      for (let i = 0; i < nCnt; i++) uf[i] = i;
      for (let i = 0; i < eCnt; i++) {
        if (val[i] > 0) {
          const ra = find(edges[i].a);
          const rb = find(edges[i].b);
          if (ra !== rb) uf[ra] = rb;
        }
      }
      const root = find(0);
      for (let i = 1; i < nCnt; i++) {
        if (find(i) !== root) return false;
      }
      return true;
    }
    for (let v = 2; v >= 0; v--) {
      if (v > 0 && blocked[e] > 0) continue;
      if (assign(e, v) && dfs()) return true;
      unassign(e, v);
    }
    return false;
  };

  if (!dfs()) throw new Error('Public E2E solver failed to solve board');
  return val.slice();
}
