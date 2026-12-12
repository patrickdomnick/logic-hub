package trails

import "logic-hub/sim/core"

func (b *BoardGen) toSolverBoard() SolverBoard {
	var sb SolverBoard
	sb.N = b.GridN
	sb.Clues = b.Clues
	eTotal := edgeCountFor(b.GridN)
	for e := 0; e < eTotal; e++ {
		if b.EdgeKind[e] != EdgeNormal {
			sb.BlockedEdge[e] = true
		}
	}
	vTotal := vertCountFor(b.GridN)
	for v := 0; v < vTotal; v++ {
		if b.VertKind[v] == VertBeacon {
			sb.Beacon[v] = true
		}
	}
	return sb
}

func isSimplyConnected(n int, inside *[MaxCells]bool) bool {
	total := n * n
	inCnt := 0
	firstIn := -1
	for i := 0; i < total; i++ {
		if inside[i] {
			inCnt++
			if firstIn < 0 {
				firstIn = i
			}
		}
	}
	if inCnt == 0 {
		return false
	}

	// 1. Inside must be 4-connected
	var visIn [MaxCells]bool
	var q [MaxCells]int
	qh, qt := 0, 0
	visIn[firstIn] = true
	q[qt] = firstIn
	qt++
	seenIn := 0
	dr4 := [4]int{-1, 1, 0, 0}
	dc4 := [4]int{0, 0, -1, 1}
	for qh < qt {
		cur := q[qh]
		qh++
		seenIn++
		r, c := cur/n, cur%n
		for d := 0; d < 4; d++ {
			rr, cc := r+dr4[d], c+dc4[d]
			if rr >= 0 && rr < n && cc >= 0 && cc < n {
				nb := rr*n + cc
				if inside[nb] && !visIn[nb] {
					visIn[nb] = true
					q[qt] = nb
					qt++
				}
			}
		}
	}
	if seenIn != inCnt {
		return false
	}

	// 2. Outside (all !inside cells) must be 4-connected to the outer grid border (no interior holes)
	outTotal := total - inCnt
	if outTotal > 0 {
		var visOut [MaxCells]bool
		qh, qt = 0, 0
		for r := 0; r < n; r++ {
			for c := 0; c < n; c++ {
				if r == 0 || r == n-1 || c == 0 || c == n-1 {
					idx := r*n + c
					if !inside[idx] && !visOut[idx] {
						visOut[idx] = true
						q[qt] = idx
						qt++
					}
				}
			}
		}
		seenOut := 0
		for qh < qt {
			cur := q[qh]
			qh++
			seenOut++
			r, c := cur/n, cur%n
			for d := 0; d < 4; d++ {
				rr, cc := r+dr4[d], c+dc4[d]
				if rr >= 0 && rr < n && cc >= 0 && cc < n {
					nb := rr*n + cc
					if !inside[nb] && !visOut[nb] {
						visOut[nb] = true
						q[qt] = nb
						qt++
					}
				}
			}
		}
		if seenOut != outTotal {
			return false
		}
	}

	// 3. Zero pinch vertices (no diagonal 2x2 checkerboard at interior vertices)
	for r := 0; r < n-1; r++ {
		for c := 0; c < n-1; c++ {
			a := inside[r*n+c]
			b := inside[r*n+c+1]
			d := inside[(r+1)*n+c]
			e := inside[(r+1)*n+c+1]
			if a == e && b == d && a != b {
				return false
			}
		}
	}
	return true
}

func generateLoopRegion(n int, blockedSquaresNeeded int, rng *core.Rng32) ([MaxCells]bool, [MaxEdges]bool, int) {
	var inside [MaxCells]bool
	var sol [MaxEdges]bool
	total := n * n
	eTotal := edgeCountFor(n)

	minLoop := 8
	if n == 4 {
		minLoop = 10
	} else if n == 5 {
		minLoop = 14
	} else if n >= 6 {
		minLoop = 18
	}

	// Optional reserved corner/edge anchor when BlockedSquares are needed so 0-edge cells appear naturally.
	anchorR, anchorC := -1, -1
	if blockedSquaresNeeded > 0 {
		corners := [4][2]int{{0, 0}, {0, n - 1}, {n - 1, 0}, {n - 1, n - 1}}
		pick := corners[rng.Intn(4)]
		anchorR, anchorC = pick[0], pick[1]
	}

	for try := 0; try < 20; try++ {
		for i := 0; i < total; i++ {
			inside[i] = false
		}
		seedR := rng.Intn(n)
		seedC := rng.Intn(n)
		if anchorR >= 0 && n >= 4 && seedR == anchorR && seedC == anchorC {
			seedR = n / 2
			seedC = n / 2
		}
		inside[seedR*n+seedC] = true

		steps := n * n * 4
		for s := 0; s < steps; s++ {
			idx := rng.Intn(total)
			r, c := idx/n, idx%n
			if anchorR >= 0 && !inside[idx] {
				dist := r - anchorR
				if dist < 0 {
					dist = -dist
				}
				dc := c - anchorC
				if dc < 0 {
					dc = -dc
				}
				if dist+dc <= 1 && try < 14 {
					continue
				}
			}
			inside[idx] = !inside[idx]
			if !isSimplyConnected(n, &inside) {
				inside[idx] = !inside[idx]
			}
		}

		// Extract boundary edges
		loopLen := 0
		for e := 0; e < eTotal; e++ {
			cA, cB := edgeCells(n, e)
			inA := cA >= 0 && inside[cA]
			inB := cB >= 0 && inside[cB]
			on := inA != inB
			sol[e] = on
			if on {
				loopLen++
			}
		}
		if loopLen < minLoop {
			continue
		}

		// Check rectangle triviality on 4x4+
		if n >= 4 {
			minR, maxR, minC, maxC, inCnt := n, -1, n, -1, 0
			for i := 0; i < total; i++ {
				if inside[i] {
					inCnt++
					r, c := i/n, i%n
					if r < minR {
						minR = r
					}
					if r > maxR {
						maxR = r
					}
					if c < minC {
						minC = c
					}
					if c > maxC {
						maxC = c
					}
				}
			}
			rectArea := (maxR - minR + 1) * (maxC - minC + 1)
			if inCnt == rectArea && try < 16 {
				continue
			}
		}

		// Verify enough 0-edge cells if BlockedSquares requested
		if blockedSquaresNeeded > 0 {
			zeroCnt := 0
			for r := 0; r < n; r++ {
				for c := 0; c < n; c++ {
					ce := cellEdges(n, r, c)
					has := false
					for k := 0; k < 4; k++ {
						if sol[ce[k]] {
							has = true
							break
						}
					}
					if !has {
						zeroCnt++
					}
				}
			}
			if zeroCnt < blockedSquaresNeeded {
				continue
			}
		}
		return inside, sol, loopLen
	}
	return inside, sol, 0
}

// MechanicsAreLoadBearing checks that requested Tier mechanics actually exist and contribute to deduction/uniqueness.
func MechanicsAreLoadBearing(b *BoardGen, maxTier int) bool {
	if !b.Solved {
		return false
	}
	eTotal := edgeCountFor(b.GridN)
	vTotal := vertCountFor(b.GridN)
	totalCells := b.GridN * b.GridN

	if (b.MechMask & MechBlockedSquare) != 0 {
		cnt := 0
		for i := 0; i < totalCells; i++ {
			if b.CellKind[i] == CellBlockedSquare {
				cnt++
			}
		}
		if cnt == 0 {
			return false
		}
	}

	if (b.MechMask & MechBlockedBorder) != 0 {
		cnt := 0
		for e := 0; e < eTotal; e++ {
			if b.EdgeKind[e] == EdgeBlockedBorder {
				cnt++
			}
		}
		if cnt == 0 {
			return false
		}
		if (b.MechMask & MechBlockedSquare) == 0 {
			// Verify at least one BlockedBorder is load-bearing
			loadBearing := false
			for e := 0; e < eTotal; e++ {
				if b.EdgeKind[e] != EdgeBlockedBorder {
					continue
				}
				sb := b.toSolverBoard()
				sb.BlockedEdge[e] = false
				ok, _, _ := DeduceSolve(&sb, maxTier, nil)
				if !ok || CountSolutions(&sb, 2) != 1 {
					loadBearing = true
					break
				}
			}
			if !loadBearing {
				return false
			}
		}
	}

	if (b.MechMask & MechBeacon) != 0 {
		cnt := 0
		for v := 0; v < vTotal; v++ {
			if b.VertKind[v] == VertBeacon {
				cnt++
			}
		}
		if cnt == 0 {
			return false
		}
		loadBearing := false
		for v := 0; v < vTotal; v++ {
			if b.VertKind[v] != VertBeacon {
				continue
			}
			sb := b.toSolverBoard()
			sb.Beacon[v] = false
			ok, _, _ := DeduceSolve(&sb, maxTier, nil)
			if !ok || CountSolutions(&sb, 2) != 1 {
				loadBearing = true
				break
			}
		}
		if !loadBearing {
			return false
		}
	}

	return true
}

// GeneratePuzzleOnce runs one deterministic puzzle synthesis attempt for spec.
func GeneratePuzzleOnce(spec LevelSpec) BoardGen {
	var gen BoardGen
	gen.GridN = spec.GridN
	gen.MechMask = spec.MechMask
	n := spec.GridN
	if n < 3 {
		n = 3
	}
	if n > MaxGridDim {
		n = MaxGridDim
	}
	gen.GridN = n
	maxTier := spec.Difficulty
	if maxTier < 1 {
		maxTier = 1
	}
	if maxTier > 3 {
		maxTier = 3
	}

	rng := core.NewRng(spec.Seed)
	totalCells := n * n
	eTotal := edgeCountFor(n)
	vTotal := vertCountFor(n)
	stride := n + 1

	_, sol, loopLen := generateLoopRegion(n, spec.BlockedSquares, &rng)
	if loopLen == 0 {
		return gen
	}
	gen.Solution = sol
	gen.LoopLen = loopLen

	// Count solution edges around each cell
	var counts [MaxCells]int8
	var zeroCells [MaxCells]int
	zeroCnt := 0
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			idx := r*n + c
			ce := cellEdges(n, r, c)
			cnt := int8(0)
			for k := 0; k < 4; k++ {
				if sol[ce[k]] {
					cnt++
				}
			}
			counts[idx] = cnt
			if cnt == 0 {
				zeroCells[zeroCnt] = idx
				zeroCnt++
			}
		}
	}

	// 1. Place Blocked Squares on 0-edge cells
	if (spec.MechMask&MechBlockedSquare) != 0 && spec.BlockedSquares > 0 {
		if zeroCnt < spec.BlockedSquares {
			return gen
		}
		for i := zeroCnt - 1; i > 0; i-- {
			j := rng.Intn(i + 1)
			zeroCells[i], zeroCells[j] = zeroCells[j], zeroCells[i]
		}
		for k := 0; k < spec.BlockedSquares; k++ {
			ci := zeroCells[k]
			gen.CellKind[ci] = CellBlockedSquare
			r, c := ci/n, ci%n
			ce := cellEdges(n, r, c)
			for d := 0; d < 4; d++ {
				gen.EdgeKind[ce[d]] = EdgeBlockedBySquare
			}
		}
	}

	// 2. Place Blocked Borders on off-loop normal edges
	if (spec.MechMask&MechBlockedBorder) != 0 && spec.BlockedBorders > 0 {
		var cands [MaxEdges]int
		candCnt := 0
		for e := 0; e < eTotal; e++ {
			if sol[e] || gen.EdgeKind[e] != EdgeNormal {
				continue
			}
			cA, cB := edgeCells(n, e)
			adjClued := (cA >= 0 && counts[cA] > 0) || (cB >= 0 && counts[cB] > 0)
			if adjClued {
				cands[candCnt] = e
				candCnt++
			}
		}
		if candCnt < spec.BlockedBorders {
			return gen
		}
		for i := candCnt - 1; i > 0; i-- {
			j := rng.Intn(i + 1)
			cands[i], cands[j] = cands[j], cands[i]
		}
		for k := 0; k < spec.BlockedBorders; k++ {
			gen.EdgeKind[cands[k]] = EdgeBlockedBorder
		}
	}

	// 3. Place Corner Beacons on loop vertices (preferring corners/turns spaced apart)
	if (spec.MechMask&MechBeacon) != 0 && spec.Beacons > 0 {
		var turnVerts [MaxVerts]int
		turnCnt := 0
		var straightVerts [MaxVerts]int
		straightCnt := 0
		for v := 0; v < vTotal; v++ {
			vr, vc := v/stride, v%stride
			ve, deg := vertEdges(n, vr, vc)
			var act [2]int
			aCnt := 0
			for k := 0; k < deg; k++ {
				if sol[ve[k]] {
					if aCnt < 2 {
						act[aCnt] = ve[k]
					}
					aCnt++
				}
			}
			if aCnt != 2 {
				continue
			}
			hCount := n * (n + 1)
			v0 := act[0] >= hCount
			v1 := act[1] >= hCount
			if v0 != v1 {
				turnVerts[turnCnt] = v
				turnCnt++
			} else {
				straightVerts[straightCnt] = v
				straightCnt++
			}
		}
		for i := turnCnt - 1; i > 0; i-- {
			j := rng.Intn(i + 1)
			turnVerts[i], turnVerts[j] = turnVerts[j], turnVerts[i]
		}
		for i := straightCnt - 1; i > 0; i-- {
			j := rng.Intn(i + 1)
			straightVerts[i], straightVerts[j] = straightVerts[j], straightVerts[i]
		}
		var ordered [MaxVerts]int
		ordCnt := 0
		for i := 0; i < turnCnt; i++ {
			ordered[ordCnt] = turnVerts[i]
			ordCnt++
		}
		for i := 0; i < straightCnt; i++ {
			ordered[ordCnt] = straightVerts[i]
			ordCnt++
		}
		if ordCnt < spec.Beacons {
			return gen
		}
		placed := 0
		for i := 0; i < ordCnt && placed < spec.Beacons; i++ {
			v := ordered[i]
			vr, vc := v/stride, v%stride
			tooClose := false
			for pv := 0; pv < vTotal; pv++ {
				if gen.VertKind[pv] != VertBeacon {
					continue
				}
				pr, pc := pv/stride, pv%stride
				dr, dc := vr-pr, vc-pc
				if dr < 0 {
					dr = -dr
				}
				if dc < 0 {
					dc = -dc
				}
				if dr+dc < 2 {
					tooClose = true
					break
				}
			}
			if !tooClose {
				gen.VertKind[v] = VertBeacon
				placed++
			}
		}
		for i := 0; i < ordCnt && placed < spec.Beacons; i++ {
			v := ordered[i]
			if gen.VertKind[v] != VertBeacon {
				gen.VertKind[v] = VertBeacon
				placed++
			}
		}
		if placed < spec.Beacons {
			return gen
		}
	}

	// 4. Enable all 1..3 clues initially, verify deductibility & uniqueness, then carve down to minimal clues
	var nearMechClues [MaxCells]int
	nearCnt := 0
	var otherClues [MaxCells]int
	otherCnt := 0
	for i := 0; i < totalCells; i++ {
		if gen.CellKind[i] == CellNormal && counts[i] >= 1 && counts[i] <= 3 {
			gen.Clues[i] = counts[i]
			// Prioritize carving clues touching BlockedBorders or Beacons so those mechanics become load-bearing!
			r, c := i/n, i%n
			ce := cellEdges(n, r, c)
			near := false
			for k := 0; k < 4; k++ {
				if gen.EdgeKind[ce[k]] == EdgeBlockedBorder {
					near = true
					break
				}
				va, vb := edgeVerts(n, ce[k])
				if gen.VertKind[va] == VertBeacon || gen.VertKind[vb] == VertBeacon {
					near = true
					break
				}
			}
			if near {
				nearMechClues[nearCnt] = i
				nearCnt++
			} else {
				otherClues[otherCnt] = i
				otherCnt++
			}
		}
	}
	clueCnt := nearCnt + otherCnt
	if clueCnt < spec.MinClues || clueCnt < 2 {
		return gen
	}

	sb := gen.toSolverBoard()
	ok, usedTier, solvedArr := DeduceSolve(&sb, maxTier, nil)
	if !ok {
		return gen
	}
	for e := 0; e < eTotal; e++ {
		if solvedArr[e] != sol[e] {
			return gen
		}
	}
	if CountSolutions(&sb, 2) != 1 {
		return gen
	}

	for i := nearCnt - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		nearMechClues[i], nearMechClues[j] = nearMechClues[j], nearMechClues[i]
	}
	for i := otherCnt - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		otherClues[i], otherClues[j] = otherClues[j], otherClues[i]
	}
	var clueCells [MaxCells]int
	for i := 0; i < nearCnt; i++ {
		clueCells[i] = nearMechClues[i]
	}
	for i := 0; i < otherCnt; i++ {
		clueCells[nearCnt+i] = otherClues[i]
	}

	activeClues := clueCnt
	for k := 0; k < clueCnt && activeClues > spec.MinClues; k++ {
		ci := clueCells[k]
		saved := gen.Clues[ci]
		gen.Clues[ci] = 0
		sbTest := gen.toSolverBoard()
		okT, tierT, _ := DeduceSolve(&sbTest, maxTier, nil)
		if okT && CountSolutions(&sbTest, 2) == 1 {
			activeClues--
			if tierT > usedTier {
				usedTier = tierT
			}
		} else {
			gen.Clues[ci] = saved
		}
	}

	gen.ClueCount = activeClues
	gen.MaxDiffUsed = usedTier
	gen.DiffScore = usedTier*100 + (clueCnt-activeClues)*6 + (totalCells-activeClues)*2 + loopLen
	gen.Solved = true
	return gen
}

// GeneratePuzzle synthesizes a guaranteed uniquely solvable, zero-guess Trails board for spec.
func GeneratePuzzle(spec LevelSpec) BoardGen {
	for attempt := 0; attempt < 160; attempt++ {
		trySpec := spec
		if attempt > 0 {
			trySpec.Seed = core.MixSeed(spec.Seed, uint32(attempt)*0x9e3779b9+1)
			if trySpec.Seed == 0 {
				trySpec.Seed = uint32(attempt) + 1
			}
		}
		res := GeneratePuzzleOnce(trySpec)
		if res.Solved && MechanicsAreLoadBearing(&res, spec.Difficulty) {
			res.Attempt = attempt
			return res
		}
	}

	// Relaxed fallback preserving exact grid & uniqueness if a dense endless spec hit rare seed friction
	for attempt := 0; attempt < 160; attempt++ {
		trySpec := spec
		trySpec.Seed = core.MixSeed(spec.Seed^0x517cc1b7, uint32(attempt+1)*2654435761)
		trySpec.Difficulty = 3
		trySpec.MinClues = 3
		res := GeneratePuzzleOnce(trySpec)
		if res.Solved {
			res.Attempt = attempt + 160
			return res
		}
	}
	return BoardGen{GridN: spec.GridN}
}
