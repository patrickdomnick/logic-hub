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

/**
 * Zero-spoiler Chambers (Star Battle variant) solver operating strictly on public
 * NodeTelemetry + PropTelemetry (room quotas + linked pair specs).
 */
export function solvePublicChambers(
  nodes: readonly NodeTelemetry[],
  props: readonly PropTelemetry[],
  gridN: number,
): boolean[] {
  const total = gridN * gridN;
  if (nodes.length < total) {
    throw new Error(`Expected ${total} cell telemetry entries, got ${nodes.length}`);
  }

  const cellRoom = new Array<number>(total);
  const isPillar = new Array<boolean>(total);
  const isGiven = new Array<boolean>(total);
  const linkPartner = new Array<number>(total).fill(-1);

  let maxRoom = 0;
  for (let i = 0; i < total; i++) {
    cellRoom[i] = nodes[i].target;
    if (cellRoom[i] + 1 > maxRoom) maxRoom = cellRoom[i] + 1;
    isPillar[i] = nodes[i].kind === 1;
    isGiven[i] = nodes[i].kind === 2;
  }

  const roomQuota = new Array<number>(maxRoom).fill(2);
  for (const p of props) {
    if (p.kind >= 11 && p.kind <= 13) {
      if (p.col >= 0 && p.col < maxRoom) {
        roomQuota[p.col] = p.kind - 10;
      }
    } else if (p.kind === 3 || p.kind === 4) {
      const a = Math.round(p.wx);
      const b = p.pflags;
      if (a >= 0 && a < total && b >= 0 && b < total) {
        linkPartner[a] = b;
        linkPartner[b] = a;
      }
    }
  }

  const neighbors: number[][] = Array.from({ length: total }, () => []);
  const roomCells: number[][] = Array.from({ length: maxRoom }, () => []);
  const rowCells: number[][] = Array.from({ length: gridN }, () => []);
  const colCells: number[][] = Array.from({ length: gridN }, () => []);

  for (let i = 0; i < total; i++) {
    const r = Math.floor(i / gridN);
    const c = i % gridN;
    roomCells[cellRoom[i]].push(i);
    rowCells[r].push(i);
    colCells[c].push(i);
    for (let dr = -1; dr <= 1; dr++) {
      for (let dc = -1; dc <= 1; dc++) {
        if (dr === 0 && dc === 0) continue;
        const rr = r + dr;
        const cc = c + dc;
        if (rr >= 0 && rr < gridN && cc >= 0 && cc < gridN) {
          neighbors[i].push(rr * gridN + cc);
        }
      }
    }
  }

  const allUnits: Array<{ cells: number[]; quota: number }> = [];
  for (let rm = 0; rm < maxRoom; rm++) allUnits.push({ cells: roomCells[rm], quota: roomQuota[rm] });
  for (let r = 0; r < gridN; r++) allUnits.push({ cells: rowCells[r], quota: 2 });
  for (let c = 0; c < gridN; c++) allUnits.push({ cells: colCells[c], quota: 2 });

  const setCell = (val: Int8Array, idx: number, v: 0 | 1): boolean => {
    if (val[idx] === v) return true;
    if (val[idx] !== -1) return false;
    if (v === 1 && isPillar[idx]) return false;
    val[idx] = v;
    if (v === 1) {
      for (const nb of neighbors[idx]) {
        if (!setCell(val, nb, 0)) return false;
      }
    }
    const partner = linkPartner[idx];
    if (partner >= 0 && !setCell(val, partner, v)) return false;
    return true;
  };

  const propagate = (val: Int8Array): boolean => {
    let changed = true;
    while (changed) {
      changed = false;
      for (const u of allUnits) {
        let p = 0;
        let uk = 0;
        for (const i of u.cells) {
          if (val[i] === 1) p++;
          else if (val[i] === -1) uk++;
        }
        if (p > u.quota || p + uk < u.quota) return false;
        if (uk === 0) continue;
        if (p === u.quota) {
          for (const i of u.cells) {
            if (val[i] === -1) {
              if (!setCell(val, i, 0)) return false;
              changed = true;
            }
          }
        } else if (p + uk === u.quota) {
          for (const i of u.cells) {
            if (val[i] === -1) {
              if (!setCell(val, i, 1)) return false;
              changed = true;
            }
          }
        }
      }
    }
    return true;
  };

  const init = new Int8Array(total).fill(-1);
  for (let i = 0; i < total; i++) {
    if (isPillar[i] && !setCell(init, i, 0)) throw new Error('Inconsistent pillars');
    if (isGiven[i] && !setCell(init, i, 1)) throw new Error('Inconsistent givens');
  }

  let steps = 0;
  const search = (state: Int8Array): Int8Array | null => {
    steps++;
    if (steps > 80_000 || !propagate(state)) return null;

    let bestCell = -1;
    let bestScore = 1e9;
    for (const u of allUnits) {
      let p = 0;
      let uk = 0;
      let firstUnk = -1;
      for (const i of u.cells) {
        if (state[i] === 1) p++;
        else if (state[i] === -1) {
          if (firstUnk < 0) firstUnk = i;
          uk++;
        }
      }
      if (uk === 0) continue;
      const slack = uk - (u.quota - p);
      if (slack < bestScore) {
        bestScore = slack;
        bestCell = firstUnk;
      }
    }
    if (bestCell < 0) return state;

    const b1 = state.slice();
    if (setCell(b1, bestCell, 1)) {
      const r1 = search(b1);
      if (r1) return r1;
    }
    const b0 = state.slice();
    if (setCell(b0, bestCell, 0)) {
      const r0 = search(b0);
      if (r0) return r0;
    }
    return null;
  };

  const solved = search(init);
  if (!solved) throw new Error('Public Chambers E2E solver failed to solve board');
  return Array.from(solved, (v) => v === 1);
}

/**
 * Zero-spoiler Trails (Slitherlink + Barriers + Corner Beacons) solver operating
 * strictly on public NodeTelemetry, EdgeTelemetry, and PropTelemetry.
 */
export function solvePublicTrails(
  nodes: readonly NodeTelemetry[],
  edges: readonly EdgeTelemetry[],
  props: readonly PropTelemetry[],
  gridN: number,
): boolean[] {
  const n = gridN;
  const totalCells = n * n;
  const vTotal = (n + 1) * (n + 1);
  const eTotal = edges.length;
  const hCount = n * (n + 1);
  const stride = n + 1;

  const clues = new Int8Array(totalCells);
  for (let i = 0; i < totalCells; i++) {
    clues[i] = nodes[i].target;
  }
  const blockedEdge = new Uint8Array(eTotal);
  const vEdges: number[][] = Array.from({ length: vTotal }, () => []);
  for (let e = 0; e < eTotal; e++) {
    if (edges[e].hasOverpass) blockedEdge[e] = 1;
    vEdges[edges[e].a].push(e);
    vEdges[edges[e].b].push(e);
  }
  const beacons = new Uint8Array(vTotal);
  for (const p of props) {
    if (p.kind === 3 && p.pflags >= 0 && p.pflags < vTotal) {
      beacons[p.pflags] = 1;
    }
  }
  const cellEdgesArr: number[][] = Array.from({ length: totalCells }, (_, i) => {
    const r = Math.floor(i / n);
    const c = i % n;
    return [r * n + c, hCount + r * stride + (c + 1), (r + 1) * n + c, hCount + r * stride + c];
  });

  // val: -1 unknown, 0 off, 1 on
  const propagate = (val: Int8Array): boolean => {
    let changed = true;
    while (changed) {
      changed = false;
      for (let i = 0; i < totalCells; i++) {
        const clue = clues[i];
        if (clue <= 0) continue;
        let on = 0;
        let unk = 0;
        for (const e of cellEdgesArr[i]) {
          if (val[e] === 1) on++;
          else if (val[e] === -1) unk++;
        }
        if (on > clue || on + unk < clue) return false;
        if (unk === 0) continue;
        if (on === clue) {
          for (const e of cellEdgesArr[i]) {
            if (val[e] === -1) {
              val[e] = 0;
              changed = true;
            }
          }
        } else if (on + unk === clue) {
          for (const e of cellEdgesArr[i]) {
            if (val[e] === -1) {
              val[e] = 1;
              changed = true;
            }
          }
        }
      }
      for (let v = 0; v < vTotal; v++) {
        let on = 0;
        let unk = 0;
        for (const e of vEdges[v]) {
          if (val[e] === 1) on++;
          else if (val[e] === -1) unk++;
        }
        if (on > 2 || (on === 1 && unk === 0)) return false;
        if (beacons[v] && on + unk < 2) return false;
        if (unk === 0) continue;
        if (on === 2 || (on === 0 && unk === 1 && !beacons[v])) {
          for (const e of vEdges[v]) {
            if (val[e] === -1) {
              val[e] = 0;
              changed = true;
            }
          }
        } else if (on === 1 && unk === 1) {
          for (const e of vEdges[v]) {
            if (val[e] === -1) {
              val[e] = 1;
              changed = true;
            }
          }
        } else if (beacons[v] && on + unk === 2) {
          for (const e of vEdges[v]) {
            if (val[e] === -1) {
              val[e] = 1;
              changed = true;
            }
          }
        }
      }
    }
    return true;
  };

  const checkSolved = (val: Int8Array): 'yes' | 'no' | 'continue' => {
    const deg = new Int8Array(vTotal);
    const active: number[] = [];
    for (let e = 0; e < eTotal; e++) {
      if (val[e] === 1) {
        active.push(e);
        deg[edges[e].a]++;
        deg[edges[e].b]++;
      }
    }
    if (active.length === 0) return 'continue';
    for (let v = 0; v < vTotal; v++) {
      if (deg[v] > 2) return 'no';
    }

    // Check closed components
    const visE = new Uint8Array(eTotal);
    let closedComps = 0;
    let totalComps = 0;
    for (const startE of active) {
      if (visE[startE]) continue;
      totalComps++;
      let isClosed = true;
      const q = [edges[startE].a, edges[startE].b];
      visE[startE] = 1;
      const visV = new Set<number>(q);
      while (q.length > 0) {
        const v = q.shift()!;
        if (deg[v] !== 2) isClosed = false;
        for (const ne of vEdges[v]) {
          if (val[ne] !== 1 || visE[ne]) continue;
          visE[ne] = 1;
          for (const nv of [edges[ne].a, edges[ne].b]) {
            if (!visV.has(nv)) {
              visV.add(nv);
              q.push(nv);
            }
          }
        }
      }
      if (isClosed) closedComps++;
    }
    if (closedComps === 0) return 'continue';
    if (closedComps > 1 || totalComps > 1) return 'no';

    for (let i = 0; i < totalCells; i++) {
      if (clues[i] <= 0) continue;
      let on = 0;
      for (const e of cellEdgesArr[i]) if (val[e] === 1) on++;
      if (on !== clues[i]) return 'no';
    }
    for (let v = 0; v < vTotal; v++) {
      if (beacons[v] && deg[v] !== 2) return 'no';
    }
    return 'yes';
  };

  const init = new Int8Array(eTotal).fill(-1);
  for (let e = 0; e < eTotal; e++) {
    if (blockedEdge[e]) init[e] = 0;
  }

  let steps = 0;
  const search = (state: Int8Array): Int8Array | null => {
    steps++;
    if (steps > 80_000 || !propagate(state)) return null;
    const status = checkSolved(state);
    if (status === 'yes') return state;
    if (status === 'no') return null;

    let bestE = -1;
    let bestScore = -1;
    for (let e = 0; e < eTotal; e++) {
      if (state[e] !== -1) continue;
      let score = 0;
      for (const v of [edges[e].a, edges[e].b]) {
        let onV = 0;
        for (const ve of vEdges[v]) if (state[ve] === 1) onV++;
        if (onV === 1) score += 40;
        if (beacons[v]) score += 15;
      }
      if (score > bestScore) {
        bestScore = score;
        bestE = e;
      }
    }
    if (bestE < 0) return null;

    const b1 = state.slice();
    b1[bestE] = 1;
    const r1 = search(b1);
    if (r1) return r1;
    const b0 = state.slice();
    b0[bestE] = 0;
    return search(b0);
  };

  const sol = search(init);
  if (!sol) throw new Error('Public Trails E2E solver failed to solve board');
  return Array.from(sol, (v) => v === 1);
}
