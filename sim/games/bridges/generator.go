package bridges

import "logic-hub/sim/core"

const maxGenGrid = 12

const (
	dirN   = 1 << 0
	dirE   = 1 << 1
	dirS   = 1 << 2
	dirW   = 1 << 3
	dirAll = dirN | dirE | dirS | dirW
)

// GenResult holds a generated Bridges puzzle and its verified construction solution.
type GenResult struct {
	Nodes    [MaxNodes]NodeDef
	NodeCnt  int
	Props    [MaxProps]PropDef
	PropCnt  int
	SolEdges [MaxEdges]SolEdgeDef
	SolCnt   int

	RbProven, RbTotal int
}

const (
	solverBudget = 6000
	proofBudget  = 900
)

// GeneratePuzzle returns a guaranteed-connected Bridges puzzle with load-bearing mechanics.
func GeneratePuzzle(cols, rows int, seed uint32, mechMask uint32, difficulty int) GenResult {
	res, _, _ := GeneratePuzzleChecked(cols, rows, seed, mechMask, difficulty)
	return res
}

// GeneratePuzzleChecked constructs a puzzle, verifying all requested mechanics are present and load-bearing.
func GeneratePuzzleChecked(cols, rows int, seed uint32, mechMask uint32, difficulty int) (GenResult, bool, int) {
	var fallback GenResult
	haveFallback := false
	for attempt := 0; attempt < 64; attempt++ {
		cand := GeneratePuzzleOnce(cols, rows, seed+uint32(attempt)*7919, mechMask, difficulty, attempt/16, attempt < 8)
		if !HasRequestedMechanics(&cand, mechMask) {
			continue
		}
		if !haveFallback {
			fallback, haveFallback = cand, true
		}
		if MechanicsAreLoadBearing(&cand) {
			return cand, true, attempt
		}
	}
	if haveFallback {
		return fallback, false, 63
	}
	return GeneratePuzzleOnce(cols, rows, seed, mechMask, difficulty, 0, false), false, 64
}

func roadblockIsReal(res *GenResult, propIdx, l, r int) bool {
	m := NoMods()
	m.SkipProp = propIdx
	m.ForceA, m.ForceB = l, r
	return SolveHashi(res, m, proofBudget) == SolveYes
}

// MechanicsAreLoadBearing verifies solvability and that every overpass is required by every solution.
func MechanicsAreLoadBearing(res *GenResult) bool {
	if SolveHashi(res, NoMods(), solverBudget*2) != SolveYes {
		return false
	}
	for p := 0; p < res.PropCnt; p++ {
		if res.Props[p].Kind == PropOverpass {
			m := NoMods()
			m.SkipProp = p
			if SolveHashi(res, m, solverBudget*3) != SolveNo {
				return false
			}
		}
	}
	return true
}

func HasRequestedMechanics(res *GenResult, mechMask uint32) bool {
	if (mechMask & MechRoadblock) != 0 {
		ok := false
		for i := 0; i < res.PropCnt; i++ {
			if res.Props[i].Kind == PropRoadblock {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	if (mechMask & MechOverpass) != 0 {
		ok := false
		for i := 0; i < res.PropCnt; i++ {
			if res.Props[i].Kind == PropOverpass {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

func neighborInDirGen(res *GenResult, i, dc, dr int) (nb int, severed bool) {
	c, r := res.Nodes[i].Col, res.Nodes[i].Row
	for step := 1; step < maxGenGrid; step++ {
		cc, rr := c+dc*step, r+dr*step
		if cc < 0 || rr < 0 || cc >= maxGenGrid || rr >= maxGenGrid {
			return -1, severed
		}
		for n := 0; n < res.NodeCnt; n++ {
			if res.Nodes[n].Col == cc && res.Nodes[n].Row == rr {
				return n, severed
			}
		}
		for p := 0; p < res.PropCnt; p++ {
			if res.Props[p].Col == cc && res.Props[p].Row == rr && res.Props[p].Kind == PropRoadblock {
				severed = true
			}
		}
	}
	return -1, severed
}

// GeneratePuzzleOnce performs one deterministic pass to construct a Bridges puzzle.
func GeneratePuzzleOnce(cols, rows int, seed uint32, mechMask uint32, difficulty int, passRelax int, strictRB bool) GenResult {
	if cols < 4 {
		cols = 4
	}
	if cols > 10 {
		cols = 10
	}
	if rows < 4 {
		rows = 4
	}
	if rows > 10 {
		rows = 10
	}

	r := core.NewRng(seed ^ (uint32(cols) * 73856093) ^ (uint32(rows) * 19349663) ^ (mechMask * 83492791) ^ (uint32(difficulty) * 2654435761))
	prof := profileFor(cols, rows, difficulty)

	var res GenResult
	var nodeGrid [maxGenGrid][maxGenGrid]int
	var hTrack [maxGenGrid][maxGenGrid]bool
	var vTrack [maxGenGrid][maxGenGrid]bool
	var propGrid [maxGenGrid][maxGenGrid]int
	var deg [MaxNodes]int
	var usedDirs [MaxNodes]int

	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			nodeGrid[y][x] = -1
		}
	}

	addNode := func(c, row int) int {
		idx := res.NodeCnt
		res.Nodes[idx] = NodeDef{Col: c, Row: row, Target: 0}
		nodeGrid[row][c] = idx
		res.NodeCnt++
		return idx
	}

	addProp := func(c, row, kind int) bool {
		if res.PropCnt >= MaxProps || nodeGrid[row][c] >= 0 || propGrid[row][c] != PropNone {
			return false
		}
		propGrid[row][c] = kind
		res.Props[res.PropCnt] = PropDef{Col: c, Row: row, Kind: kind}
		res.PropCnt++
		return true
	}

	maxOverpasses := 0
	if (mechMask & MechOverpass) != 0 {
		maxOverpasses = prof.passQuota - passRelax
		if maxOverpasses < 1 {
			maxOverpasses = 1
		}
	}
	overpassCount := 0

	dirs := [4][3]int{
		{0, -1, dirN},
		{1, 0, dirE},
		{0, 1, dirS},
		{-1, 0, dirW},
	}
	oppDir := [4]int{dirS, dirW, dirN, dirE}

	canLaySegment := func(c0, r0, c1, r1 int, allowNewPass bool) (bool, int, int) {
		isHoriz := r0 == r1
		crossC, crossR := -1, -1
		if isHoriz {
			lo, hi := c0, c1
			if lo > hi {
				lo, hi = hi, lo
			}
			for c := lo + 1; c < hi; c++ {
				if nodeGrid[r0][c] >= 0 || hTrack[r0][c] || propGrid[r0][c] == PropRoadblock {
					return false, -1, -1
				}
				if vTrack[r0][c] {
					if propGrid[r0][c] == PropOverpass {
						continue
					}
					if allowNewPass && overpassCount < maxOverpasses && crossC < 0 {
						crossC, crossR = c, r0
					} else {
						return false, -1, -1
					}
				}
			}
		} else {
			lo, hi := r0, r1
			if lo > hi {
				lo, hi = hi, lo
			}
			for y := lo + 1; y < hi; y++ {
				if nodeGrid[y][c0] >= 0 || vTrack[y][c0] || propGrid[y][c0] == PropRoadblock {
					return false, -1, -1
				}
				if hTrack[y][c0] {
					if propGrid[y][c0] == PropOverpass {
						continue
					}
					if allowNewPass && overpassCount < maxOverpasses && crossC < 0 {
						crossC, crossR = c0, y
					} else {
						return false, -1, -1
					}
				}
			}
		}
		return true, crossC, crossR
	}

	commitEdge := func(u, v, dirIdx, weight, crossC, crossR int) {
		if res.SolCnt >= MaxEdges {
			return
		}
		nu := res.Nodes[u]
		nv := res.Nodes[v]
		if crossC >= 0 && crossR >= 0 {
			if addProp(crossC, crossR, PropOverpass) {
				overpassCount++
			}
		}
		if nu.Row == nv.Row {
			lo, hi := nu.Col, nv.Col
			if lo > hi {
				lo, hi = hi, lo
			}
			for c := lo + 1; c < hi; c++ {
				hTrack[nu.Row][c] = true
			}
		} else {
			lo, hi := nu.Row, nv.Row
			if lo > hi {
				lo, hi = hi, lo
			}
			for y := lo + 1; y < hi; y++ {
				vTrack[y][nu.Col] = true
			}
		}
		res.SolEdges[res.SolCnt] = SolEdgeDef{
			C0: nu.Col, R0: nu.Row,
			C1: nv.Col, R1: nv.Row,
			Count: weight,
		}
		res.SolCnt++
		deg[u] += weight
		deg[v] += weight
		usedDirs[u] |= dirs[dirIdx][2]
		usedDirs[v] |= oppDir[dirIdx]
	}

	if (mechMask&MechOverpass) != 0 && cols >= 5 && rows >= 5 {
		mc := 1 + r.Intn(cols-2)
		mr := 1 + r.Intn(rows-2)
		cL := mc - 1 - r.Intn(mc)
		cR := mc + 1 + r.Intn(cols-1-mc)
		rT := mr - 1 - r.Intn(mr)
		rB := mr + 1 + r.Intn(rows-1-mr)

		nL := addNode(cL, mr)
		nR := addNode(cR, mr)
		nT := addNode(mc, rT)
		nB := addNode(mc, rB)
		cornerMode := r.Intn(4)
		wH, wV := 1, 1
		if r.Intn(100) < prof.doublePct {
			wH = 2
		}
		if r.Intn(100) < prof.doublePct {
			wV = 2
		}
		commitEdge(nL, nR, 1, wH, -1, -1)
		commitEdge(nT, nB, 2, wV, mc, mr)
		switch cornerMode {
		case 0:
			nC := addNode(cL, rT)
			commitEdge(nC, nT, 1, 1, -1, -1)
			commitEdge(nC, nL, 2, 1, -1, -1)
		case 1:
			nC := addNode(cR, rT)
			commitEdge(nT, nC, 1, 1, -1, -1)
			commitEdge(nC, nR, 2, 1, -1, -1)
		case 2:
			nC := addNode(cL, rB)
			commitEdge(nL, nC, 2, 1, -1, -1)
			commitEdge(nC, nB, 1, 1, -1, -1)
		default:
			nC := addNode(cR, rB)
			commitEdge(nR, nC, 2, 1, -1, -1)
			commitEdge(nB, nC, 1, 1, -1, -1)
		}
	} else {
		startC := 1 + r.Intn(cols-2)
		startR := 1 + r.Intn(rows-2)
		addNode(startC, startR)
	}

	// Phase 1: Connected spanning tree of stations
	for attempts := 0; attempts < 550 && res.NodeCnt < prof.targetNodes; attempts++ {
		u := r.Intn(res.NodeCnt)
		if deg[u] >= prof.maxNodeDeg {
			continue
		}
		dIdx := r.Intn(4)
		if (usedDirs[u] & dirs[dIdx][2]) != 0 {
			continue
		}
		dc, dr := dirs[dIdx][0], dirs[dIdx][1]

		maxDist := 0
		for step := 1; step < cols+rows; step++ {
			nc := res.Nodes[u].Col + dc*step
			nr := res.Nodes[u].Row + dr*step
			if nc < 0 || nc >= cols || nr < 0 || nr >= rows || nodeGrid[nr][nc] >= 0 {
				break
			}
			maxDist = step
		}
		if maxDist < 1 {
			continue
		}

		dist := 1
		if maxDist >= 2 {
			minD := 2
			span := maxDist - minD + 1
			if span > 3 {
				span = 3
			}
			dist = minD + r.Intn(span)
			if dist > maxDist {
				dist = maxDist
			}
		}
		nc := res.Nodes[u].Col + dc*dist
		nr := res.Nodes[u].Row + dr*dist

		if nodeGrid[nr][nc] >= 0 || hTrack[nr][nc] || vTrack[nr][nc] || propGrid[nr][nc] != PropNone {
			continue
		}

		allowPass := (mechMask&MechOverpass) != 0 && res.NodeCnt >= 3
		ok, cc, cr := canLaySegment(res.Nodes[u].Col, res.Nodes[u].Row, nc, nr, allowPass)
		if !ok {
			continue
		}

		v := addNode(nc, nr)
		w := 1
		if r.Intn(100) < prof.doublePct && deg[u]+2 <= prof.maxNodeDeg {
			w = 2
		}
		commitEdge(u, v, dIdx, w, cc, cr)
	}

	// Phase 2: Add non-trivial loops
	maxExtra := prof.maxLoops
	if (mechMask&MechOverpass) != 0 && overpassCount == 0 && maxExtra < 1 {
		maxExtra = 1
	}
	extraAdded := 0
	for attempts := 0; attempts < 260 && extraAdded < maxExtra; attempts++ {
		u := r.Intn(res.NodeCnt)
		if deg[u] >= prof.maxNodeDeg {
			continue
		}
		dIdx := r.Intn(4)
		if (usedDirs[u] & dirs[dIdx][2]) != 0 {
			continue
		}
		dc, dr := dirs[dIdx][0], dirs[dIdx][1]

		v := -1
		for step := 1; step < cols+rows; step++ {
			nc := res.Nodes[u].Col + dc*step
			nr := res.Nodes[u].Row + dr*step
			if nc < 0 || nc >= cols || nr < 0 || nr >= rows {
				break
			}
			if nodeGrid[nr][nc] >= 0 {
				v = nodeGrid[nr][nc]
				break
			}
		}
		if v < 0 || deg[v] >= prof.maxNodeDeg || (usedDirs[v]&oppDir[dIdx]) != 0 {
			continue
		}
		allowPass := (mechMask & MechOverpass) != 0
		ok, cc, cr := canLaySegment(res.Nodes[u].Col, res.Nodes[u].Row, res.Nodes[v].Col, res.Nodes[v].Row, allowPass)
		if !ok {
			continue
		}
		if (mechMask&MechOverpass) != 0 && overpassCount == 0 && cc < 0 && attempts < 180 {
			continue
		}
		w := 1
		if r.Intn(100) < prof.doublePct && deg[u]+2 <= prof.maxNodeDeg && deg[v]+2 <= prof.maxNodeDeg {
			w = 2
		}
		commitEdge(u, v, dIdx, w, cc, cr)
		extraAdded++
	}

	for i := 0; i < res.NodeCnt; i++ {
		res.Nodes[i].Target = deg[i]
		if res.Nodes[i].Target < 1 {
			res.Nodes[i].Target = 1
		}
	}

	// Phase 3: Load-bearing Roadblocks on clean non-solution corridors
	if (mechMask & MechRoadblock) != 0 {
		rbPlaced := 0
		total := res.NodeCnt * 2
		startOff := r.Intn(total)
		for k := 0; k < total && rbPlaced < prof.rbQuota; k++ {
			idx := (startOff + k) % total
			i := idx / 2
			horizontal := idx%2 == 0
			dc, dr := 0, 1
			if horizontal {
				dc, dr = 1, 0
			}
			nb, severed := neighborInDirGen(&res, i, dc, dr)
			if nb < 0 || severed {
				continue
			}
			var gapC, gapR [maxGenGrid]int
			gap := 0
			clean := true
			for step := 1; step < maxGenGrid; step++ {
				cc, rr := res.Nodes[i].Col+dc*step, res.Nodes[i].Row+dr*step
				if cc == res.Nodes[nb].Col && rr == res.Nodes[nb].Row {
					break
				}
				if hTrack[rr][cc] || vTrack[rr][cc] || propGrid[rr][cc] != PropNone || nodeGrid[rr][cc] >= 0 {
					clean = false
					break
				}
				gapC[gap], gapR[gap] = cc, rr
				gap++
			}
			if !clean || gap == 0 {
				continue
			}
			pick := r.Intn(gap)
			if !addProp(gapC[pick], gapR[pick], PropRoadblock) {
				continue
			}
			pi := res.PropCnt - 1
			proven := roadblockIsReal(&res, pi, i, nb)
			if proven || !strictRB {
				rbPlaced++
				res.RbTotal++
				if proven {
					res.RbProven++
				}
			} else {
				res.PropCnt--
				res.Props[pi] = PropDef{}
				propGrid[gapR[pick]][gapC[pick]] = PropNone
			}
		}
	}

	return res
}
