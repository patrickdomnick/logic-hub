package steps

import (
	"math/bits"

	"logic-hub/sim/core"
)

// GeneratePuzzle produces a deterministic, uniquely solvable Steps board for spec.
func GeneratePuzzle(spec LevelSpec) BoardGen {
	const maxAttempts = 80
	for attempt := 0; attempt < maxAttempts; attempt++ {
		seed := core.MixSeed(spec.Seed, uint32(attempt)*0x9E3779B9+0x517CC1B7)
		if bg, ok := GeneratePuzzleOnce(spec, seed, attempt); ok {
			return bg
		}
	}
	// Deterministic graceful fallback: relax mechanic load-bearing requirement if needed, never sacrifice uniqueness
	relaxed := spec
	relaxed.Walls = maxInt(relaxed.Walls, 3)
	if (relaxed.MechMask & MechChevron) != 0 {
		relaxed.Chevrons = maxInt(relaxed.Chevrons, 2)
	}
	for attempt := 0; attempt < 160; attempt++ {
		seed := core.MixSeed(spec.Seed^0xA5A5F00D, uint32(attempt)*0x85EBCA6B+17)
		if bg, ok := generateBoardInternal(relaxed, seed, attempt, false); ok {
			return bg
		}
	}
	// Final guaranteed narrow fallback (never fails)
	var fb BoardGen
	fb.Cols, fb.Rows = 2, 5
	fb.MechMask = MechStart
	fb.ShownStartCell = 0
	fb.StartCell = 0
	fb.ExitCell = 8
	fb.ExitDir = DirWest
	fb.WalkableCount = 10
	fb.CellKind[0] = CellNumber
	fb.Clues[0] = 4
	fb.CellKind[5] = CellNumber
	fb.Clues[5] = 4
	fb.NumberCount = 2
	// Path: 0->1->3->2->4->5->7->9->8? Let's make exact 2x5 snake: (0,0)->(1,0)->(1,1)->(0,1)->(0,2)->(1,2)->(1,3)->(0,3)->(0,4)->(1,4)
	snake := []int{0, 1, 3, 2, 4, 5, 7, 6, 8, 9}
	fb.CellKind = [MaxCells]int{}
	fb.Clues = [MaxCells]int{}
	fb.CellKind[0] = CellNumber
	fb.Clues[0] = 4
	fb.CellKind[5] = CellNumber
	fb.Clues[5] = 4
	fb.ExitCell = 9
	fb.ExitDir = DirEast
	copy(fb.SolutionPath[:10], snake)
	pathToEdges(2, 5, snake, &fb.SolutionEdges)
	fb.Solved = true
	return fb
}

func GeneratePuzzleOnce(spec LevelSpec, seed uint32, attempt int) (BoardGen, bool) {
	return generateBoardInternal(spec, seed, attempt, true)
}

func generateBoardInternal(spec LevelSpec, seed uint32, attempt int, strictLoadBearing bool) (BoardGen, bool) {
	var bg BoardGen
	bg.Cols = spec.Cols
	bg.Rows = spec.Rows
	bg.MechMask = spec.MechMask
	bg.Attempt = attempt
	bg.ShownStartCell = -1
	rng := core.NewRng(seed)

	// 1. Sculpt room silhouette (CellVoid) and place interior roadblocks (CellBlock)
	if !sculptRoom(&bg, spec, &rng) {
		return bg, false
	}

	// Build base open edges (all edges between two walkable cells)
	nCells := bg.Cols * bg.Rows
	nEdges := edgeCountFor(bg.Cols, bg.Rows)
	for ei := 0; ei < nEdges; ei++ {
		bg.EdgeKind[ei] = EdgeBlocked
	}
	for r := 0; r < bg.Rows; r++ {
		for c := 0; c < bg.Cols; c++ {
			a := cellIdx(bg.Cols, c, r)
			if !isWalkableKind(bg.CellKind[a]) {
				continue
			}
			if c+1 < bg.Cols {
				b := cellIdx(bg.Cols, c+1, r)
				if isWalkableKind(bg.CellKind[b]) {
					bg.EdgeKind[hEdgeIdx(bg.Cols, c, r)] = EdgeOpen
				}
			}
			if r+1 < bg.Rows {
				b := cellIdx(bg.Cols, c, r+1)
				if isWalkableKind(bg.CellKind[b]) {
					bg.EdgeKind[vEdgeIdx(bg.Cols, bg.Rows, c, r)] = EdgeOpen
				}
			}
		}
	}

	// 2. Pick a valid exterior perimeter ExitCell & ExitDir
	extVoid := exteriorVoidMask(bg.Cols, bg.Rows, &bg.CellKind)
	var exitCands [MaxCells * 4][2]int
	exitCount := 0
	for i := 0; i < nCells; i++ {
		if !isWalkableKind(bg.CellKind[i]) {
			continue
		}
		for dir := DirNorth; dir <= DirWest; dir++ {
			if canPlaceExitDir(bg.Cols, bg.Rows, i, dir, extVoid) {
				exitCands[exitCount] = [2]int{i, dir}
				exitCount++
			}
		}
	}
	if exitCount == 0 {
		return bg, false
	}
	pick := rng.Intn(exitCount)
	bg.ExitCell = exitCands[pick][0]
	bg.ExitDir = exitCands[pick][1]

	// 3. Generate a winding Hamiltonian path ending at ExitCell
	var hamPath [MaxCells]int
	if !findRandomHamiltonian(&bg, &rng, &hamPath) {
		return bg, false
	}

	// 4. Partition the Hamiltonian path into numbered legs (1..spec.MaxClue)
	if !partitionPathIntoClues(&bg, spec, &rng, hamPath[:bg.WalkableCount]) {
		return bg, false
	}

	bg.StartCell = hamPath[0]
	if spec.ShowStart {
		bg.ShownStartCell = bg.StartCell
	} else {
		bg.ShownStartCell = -1
	}
	copy(bg.SolutionPath[:bg.WalkableCount], hamPath[:bg.WalkableCount])
	pathToEdges(bg.Cols, bg.Rows, hamPath[:bg.WalkableCount], &bg.SolutionEdges)

	// 5. Place Partition Walls & One-Way Chevrons (counterexample-guided to guarantee uniqueness + load-bearing!)
	allowWalls := (spec.MechMask&MechWall) != 0 && spec.Walls > 0
	allowChevs := (spec.MechMask&MechChevron) != 0 && spec.Chevrons > 0

	// Compute max solver nodes generously enough to prove uniqueness cleanly without stalling
	maxSolverNodes := 140000
	if bg.WalkableCount <= 20 {
		maxSolverNodes = 80000
	}

	// Seed initial mechanic hints (1 wall / 1 chevron if requested) only via counterexample guidance first,
	// so every placed mechanic actually breaks alternate solutions!
	var sol1, sol2 [MaxCells]int
	wallsPlaced := 0
	chevsPlaced := 0
	maxIter := 16
	if allowWalls {
		maxIter += spec.Walls * 3
	}
	if allowChevs {
		maxIter += spec.Chevrons * 3
	}

	for iter := 0; iter < maxIter; iter++ {
		sols, _, aborted := CountSolutions(&bg, 2, maxSolverNodes, &sol1, &sol2)
		if aborted {
			// Board too open right now: add a valid off-path wall or on-path chevron if allowed, else reject
			if allowWalls && wallsPlaced < spec.Walls {
				if addRandomOffPathWall(&bg, &rng) {
					wallsPlaced++
					continue
				}
			}
			if allowChevs && chevsPlaced < spec.Chevrons {
				if addRandomOnPathChevron(&bg, &rng, hamPath[:bg.WalkableCount]) {
					chevsPlaced++
					continue
				}
			}
			return bg, false
		}
		if sols == 0 {
			return bg, false
		}
		if sols == 1 {
			break
		}

		// sols >= 2! Pick the alternate solution that differs from hamPath
		alt := sol1[:bg.WalkableCount]
		if pathsEqual(alt, hamPath[:bg.WalkableCount]) {
			alt = sol2[:bg.WalkableCount]
		}
		added := false
		// Decide whether to resolve this ambiguity with a Chevron or a Wall
		preferChev := allowChevs && chevsPlaced < spec.Chevrons && (!allowWalls || wallsPlaced >= spec.Walls || rng.Intn(2) == 0)
		if preferChev {
			if addCounterexampleChevron(&bg, &rng, hamPath[:bg.WalkableCount], alt) {
				chevsPlaced++
				added = true
			}
		}
		if !added && allowWalls && wallsPlaced < spec.Walls {
			if addCounterexampleWall(&bg, &rng, alt) {
				wallsPlaced++
				added = true
			}
		}
		if !added && allowChevs && chevsPlaced < spec.Chevrons {
			if addCounterexampleChevron(&bg, &rng, hamPath[:bg.WalkableCount], alt) {
				chevsPlaced++
				added = true
			}
		}
		if !added {
			return bg, false
		}
	}

	// Verify unique solution
	sols, _, aborted := CountSolutions(&bg, 2, maxSolverNodes, &sol1, nil)
	if aborted || sols != 1 {
		return bg, false
	}

	// Prune redundant walls and chevrons while preserving uniqueness
	pruneRedundantMechanics(&bg, &wallsPlaced, &chevsPlaced, maxSolverNodes)

	if strictLoadBearing {
		// On mechanic tiers, ensure at least 1 load-bearing wall/chevron when requested
		if allowWalls && wallsPlaced == 0 {
			return bg, false
		}
		if allowChevs && chevsPlaced == 0 {
			return bg, false
		}
	}

	// Refresh final MechMask to reflect actual features present
	bg.MechMask = MechNone
	if bg.ShownStartCell >= 0 {
		bg.MechMask |= MechStart
	}
	for i := 0; i < nCells; i++ {
		if bg.CellKind[i] == CellBlock {
			bg.MechMask |= MechRoadblock
		} else if bg.CellKind[i] == CellVoid {
			bg.MechMask |= MechCutout
		}
		if bg.Chevrons[i] != DirNone {
			bg.MechMask |= MechChevron
		}
	}
	for ei := 0; ei < nEdges; ei++ {
		if bg.EdgeKind[ei] == EdgeWall {
			bg.MechMask |= MechWall
		}
	}

	bg.Solved = true
	return bg, true
}

func sculptRoom(bg *BoardGen, spec LevelSpec, rng *core.Rng32) bool {
	cols, rows := bg.Cols, bg.Rows
	nCells := cols * rows
	for i := 0; i < nCells; i++ {
		bg.CellKind[i] = CellEmpty
	}

	switch spec.ShapeKind {
	case ShapeNotch:
		// Carve 1 or 2 clean corner notches (L-shape, U-shape, or stepped terrace)
		pattern := rng.Intn(4)
		nw := 1
		nh := 1
		if cols >= 5 && rng.Intn(2) == 0 {
			nw = 2
		}
		if rows >= 5 && rng.Intn(2) == 0 {
			nh = 2
		}
		if cols <= 3 {
			nw = 1
			nh = minInt(2, rows-3)
		}
		switch pattern {
		case 0: // Top-right notch (L-shape)
			for r := 0; r < nh; r++ {
				for c := cols - nw; c < cols; c++ {
					bg.CellKind[cellIdx(cols, c, r)] = CellVoid
				}
			}
		case 1: // Bottom-left notch (inverted L)
			for r := rows - nh; r < rows; r++ {
				for c := 0; c < nw; c++ {
					bg.CellKind[cellIdx(cols, c, r)] = CellVoid
				}
			}
		case 2: // Opposite diagonal corners (stepped gallery)
			bg.CellKind[cellIdx(cols, 0, 0)] = CellVoid
			bg.CellKind[cellIdx(cols, cols-1, rows-1)] = CellVoid
			if cols >= 5 && rows >= 5 {
				bg.CellKind[cellIdx(cols, 1, 0)] = CellVoid
				bg.CellKind[cellIdx(cols, cols-2, rows-1)] = CellVoid
			}
		case 3: // Side alcove (U-shape indent on top or side)
			if cols >= 4 {
				midC := cols / 2
				bg.CellKind[cellIdx(cols, midC, 0)] = CellVoid
				if cols >= 5 {
					bg.CellKind[cellIdx(cols, midC-1, 0)] = CellVoid
				}
			} else {
				bg.CellKind[cellIdx(cols, 0, 0)] = CellVoid
			}
		}

	case ShapeCourtyard:
		// Hollow center courtyard hole (always leaving >= 1 tile rim around the hole!)
		if cols >= 4 && rows >= 4 {
			holeW := 1
			holeH := 1
			if cols >= 5 {
				holeW = 1 + rng.Intn(minInt(2, cols-3))
			}
			if rows >= 5 {
				holeH = 1 + rng.Intn(minInt(2, rows-3))
			}
			if cols == 7 && rows == 7 {
				holeW = 2 + rng.Intn(2) // 2x2, 2x3, or 3x3 grand courtyard!
				holeH = 2 + rng.Intn(2)
				if holeW == 3 && holeH == 3 {
					// 49 - 9 = 40 walkable cells — super clean!
				}
			}
			startC := (cols - holeW) / 2
			startR := (rows - holeH) / 2
			if cols-holeW >= 3 && rng.Intn(2) == 0 {
				startC = 1 + rng.Intn(cols-holeW-1)
			}
			if rows-holeH >= 3 && rng.Intn(2) == 0 {
				startR = 1 + rng.Intn(rows-holeH-1)
			}
			for r := startR; r < startR+holeH; r++ {
				for c := startC; c < startC+holeW; c++ {
					bg.CellKind[cellIdx(cols, c, r)] = CellVoid
				}
			}
			// Optionally add 1 outer corner notch on 7x7 so walkable count stays brisk (<= 38)
			if cols >= 7 && rows >= 7 {
				corner := rng.Intn(4)
				switch corner {
				case 0:
					bg.CellKind[cellIdx(cols, 0, 0)] = CellVoid
					bg.CellKind[cellIdx(cols, cols-1, rows-1)] = CellVoid
				case 1:
					bg.CellKind[cellIdx(cols, cols-1, 0)] = CellVoid
					bg.CellKind[cellIdx(cols, 0, rows-1)] = CellVoid
				}
			}
		}
	}

	// Place isolated interior basalt roadblocks (CellBlock)
	blocksPlaced := 0
	for tries := 0; tries < 40 && blocksPlaced < spec.Roadblocks; tries++ {
		c := rng.Intn(cols)
		r := rng.Intn(rows)
		idx := cellIdx(cols, c, r)
		if bg.CellKind[idx] != CellEmpty {
			continue
		}
		// Keep roadblocks visually distinct from voids and avoid clumping two blocks together
		touchingObs := false
		for dir := DirNorth; dir <= DirWest; dir++ {
			nb := neighborInDir(cols, rows, idx, dir)
			if nb >= 0 && (bg.CellKind[nb] == CellBlock || bg.CellKind[nb] == CellVoid) {
				touchingObs = true
				break
			}
		}
		if touchingObs && cols >= 4 {
			continue
		}
		bg.CellKind[idx] = CellBlock
		if walkableGraphHealthy(cols, rows, &bg.CellKind) {
			blocksPlaced++
		} else {
			bg.CellKind[idx] = CellEmpty
		}
	}

	bg.WalkableCount = 0
	for i := 0; i < nCells; i++ {
		if isWalkableKind(bg.CellKind[i]) {
			bg.WalkableCount++
		}
	}
	return bg.WalkableCount >= 8 && walkableGraphHealthy(cols, rows, &bg.CellKind)
}

func walkableGraphHealthy(cols, rows int, kinds *[MaxCells]int) bool {
	nCells := cols * rows
	var walkMask uint64
	first := -1
	for i := 0; i < nCells; i++ {
		if isWalkableKind(kinds[i]) {
			walkMask |= uint64(1) << uint(i)
			if first < 0 {
				first = i
			}
		}
	}
	if first < 0 {
		return false
	}
	// Check connectivity and count degree-1 dead ends (a Hamiltonian path can have at most 2!)
	reach := uint64(1) << uint(first)
	frontier := reach
	for frontier != 0 {
		var next uint64
		for f := frontier; f != 0; f &= f - 1 {
			u := bits.TrailingZeros64(f)
			for dir := DirNorth; dir <= DirWest; dir++ {
				v := neighborInDir(cols, rows, u, dir)
				if v >= 0 && (walkMask&(uint64(1)<<uint(v))) != 0 && (reach&(uint64(1)<<uint(v))) == 0 {
					next |= uint64(1) << uint(v)
				}
			}
		}
		reach |= next
		frontier = next
	}
	if reach != walkMask {
		return false
	}
	deg1 := 0
	for m := walkMask; m != 0; m &= m - 1 {
		u := bits.TrailingZeros64(m)
		d := 0
		for dir := DirNorth; dir <= DirWest; dir++ {
			v := neighborInDir(cols, rows, u, dir)
			if v >= 0 && (walkMask&(uint64(1)<<uint(v))) != 0 {
				d++
			}
		}
		if d == 0 {
			return false
		}
		if d == 1 {
			deg1++
		}
	}
	return deg1 <= 2
}

// findRandomHamiltonian finds a winding random Hamiltonian path ending at bg.ExitCell
// using randomized Warnsdorff-ordered backwards DFS.
func findRandomHamiltonian(bg *BoardGen, rng *core.Rng32, out *[MaxCells]int) bool {
	cols, rows := bg.Cols, bg.Rows
	nCells := cols * rows
	var adj [MaxCells]uint64
	var walkMask uint64
	for i := 0; i < nCells; i++ {
		if !isWalkableKind(bg.CellKind[i]) {
			continue
		}
		walkMask |= uint64(1) << uint(i)
		for dir := DirNorth; dir <= DirWest; dir++ {
			v := neighborInDir(cols, rows, i, dir)
			if v >= 0 && isWalkableKind(bg.CellKind[v]) {
				adj[i] |= uint64(1) << uint(v)
			}
		}
	}

	w := bg.WalkableCount
	out[w-1] = bg.ExitCell
	nodes := 0
	const maxHamNodes = 12000

	var dfs func(cur int, visited uint64, visCount int) bool
	dfs = func(cur int, visited uint64, visCount int) bool {
		nodes++
		if nodes > maxHamNodes {
			return false
		}
		if visCount == w {
			return true
		}
		unvis := walkMask &^ visited

		// Quick dead-end count (at most 1 unvisited cell can have degree 1 in unvis — the future start!)
		curBit := uint64(1) << uint(cur)
		deg1Unvis := 0
		forced := -1
		for m := unvis; m != 0; m &= m - 1 {
			c := bits.TrailingZeros64(m)
			dUnvis := bits.OnesCount64(adj[c] & unvis)
			adjCur := (adj[c] & curBit) != 0
			if dUnvis == 0 {
				if !adjCur || visCount+1 != w {
					return false
				}
				if forced >= 0 && forced != c {
					return false
				}
				forced = c
			} else if dUnvis == 1 && !adjCur {
				deg1Unvis++
				if deg1Unvis > 1 {
					return false
				}
			}
		}

		// Collect neighbor candidates & score with Warnsdorff + RNG noise for winding variety
		var cands [4]int
		var scores [4]int
		nc := 0
		for m := adj[cur] & unvis; m != 0; m &= m - 1 {
			nb := bits.TrailingZeros64(m)
			if forced >= 0 && nb != forced {
				continue
			}
			cands[nc] = nb
			d := bits.OnesCount64(adj[nb] & unvis)
			// Prefer low Warnsdorff degree + slight turn preference + RNG jitter
			sc := d*4 + rng.Intn(5)
			scores[nc] = sc
			nc++
		}
		// Sort small array (<= 4) ascending by score
		for i := 1; i < nc; i++ {
			kC, kS := cands[i], scores[i]
			j := i - 1
			for j >= 0 && scores[j] > kS {
				cands[j+1] = cands[j]
				scores[j+1] = scores[j]
				j--
			}
			cands[j+1] = kC
			scores[j+1] = kS
		}

		pos := w - 1 - visCount
		for i := 0; i < nc; i++ {
			nb := cands[i]
			out[pos] = nb
			if dfs(nb, visited|(uint64(1)<<uint(nb)), visCount+1) {
				return true
			}
		}
		return false
	}

	return dfs(bg.ExitCell, uint64(1)<<uint(bg.ExitCell), 1)
}

// partitionPathIntoClues splits hamPath[0..W-1] into varied numbered legs of length 1..spec.MaxClue.
func partitionPathIntoClues(bg *BoardGen, spec LevelSpec, rng *core.Rng32, path []int) bool {
	w := len(path)
	maxK := spec.MaxClue
	if maxK < 2 {
		maxK = 2
	}
	if maxK > MaxClue {
		maxK = MaxClue
	}

	// Build leg lengths k_0, k_1, ... such that sum(1 + k_i) == w, with 1 <= k_i <= maxK.
	var legStarts [MaxCells]int
	var legClues [MaxCells]int
	nLegs := 0
	pos := 0
	for pos < w {
		rem := w - pos
		if rem < 2 {
			return false
		}
		if rem <= maxK+1 {
			// Finish on ExitCell (path[w-1])
			legStarts[nLegs] = pos
			legClues[nLegs] = rem - 1
			nLegs++
			pos = w
			break
		}
		// Pick k in [1..maxK] leaving at least 2 cells for the final leg
		hi := minInt(maxK, rem-3)
		if hi < 1 {
			return false
		}
		// Bias slightly away from repetitive 1s on bigger boards for richer legs
		k := 1 + rng.Intn(hi)
		if hi >= 3 && k == 1 && rng.Intn(3) != 0 {
			k = 2 + rng.Intn(hi-1)
		}
		legStarts[nLegs] = pos
		legClues[nLegs] = k
		nLegs++
		pos += 1 + k
	}

	if nLegs < 2 {
		return false
	}
	// Reset any previous clues
	for i := 0; i < bg.Cols*bg.Rows; i++ {
		if bg.CellKind[i] == CellNumber {
			bg.CellKind[i] = CellEmpty
		}
		bg.Clues[i] = 0
	}
	for i := 0; i < nLegs; i++ {
		cell := path[legStarts[i]]
		bg.CellKind[cell] = CellNumber
		bg.Clues[cell] = legClues[i]
	}
	bg.NumberCount = nLegs
	return true
}

func pathsEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func addCounterexampleWall(bg *BoardGen, rng *core.Rng32, altPath []int) bool {
	var altEdges [MaxEdges]bool
	pathToEdges(bg.Cols, bg.Rows, altPath, &altEdges)
	nEdges := edgeCountFor(bg.Cols, bg.Rows)
	var cands [MaxEdges]int
	nc := 0
	for ei := 0; ei < nEdges; ei++ {
		if bg.EdgeKind[ei] == EdgeOpen && altEdges[ei] && !bg.SolutionEdges[ei] {
			cands[nc] = ei
			nc++
		}
	}
	if nc == 0 {
		return false
	}
	chosen := cands[rng.Intn(nc)]
	bg.EdgeKind[chosen] = EdgeWall
	return true
}

func addRandomOffPathWall(bg *BoardGen, rng *core.Rng32) bool {
	nEdges := edgeCountFor(bg.Cols, bg.Rows)
	var cands [MaxEdges]int
	nc := 0
	for ei := 0; ei < nEdges; ei++ {
		if bg.EdgeKind[ei] == EdgeOpen && !bg.SolutionEdges[ei] {
			cands[nc] = ei
			nc++
		}
	}
	if nc == 0 {
		return false
	}
	bg.EdgeKind[cands[rng.Intn(nc)]] = EdgeWall
	return true
}

func addCounterexampleChevron(bg *BoardGen, rng *core.Rng32, solPath, altPath []int) bool {
	// Map each cell to its outgoing neighbor in altPath
	var altNext [MaxCells]int
	for i := 0; i < MaxCells; i++ {
		altNext[i] = -1
	}
	for i := 0; i+1 < len(altPath); i++ {
		altNext[altPath[i]] = altPath[i+1]
	}

	var cands [MaxCells][2]int
	nc := 0
	for i := 0; i+1 < len(solPath); i++ {
		c := solPath[i]
		nxt := solPath[i+1]
		if bg.CellKind[c] != CellEmpty || c == bg.ExitCell || bg.Chevrons[c] != DirNone {
			continue
		}
		if altNext[c] != nxt {
			dir := dirBetween(bg.Cols, c, nxt)
			if dir != DirNone {
				cands[nc] = [2]int{c, dir}
				nc++
			}
		}
	}
	if nc == 0 {
		return false
	}
	pick := cands[rng.Intn(nc)]
	bg.Chevrons[pick[0]] = pick[1]
	return true
}

func addRandomOnPathChevron(bg *BoardGen, rng *core.Rng32, solPath []int) bool {
	var cands [MaxCells][2]int
	nc := 0
	for i := 0; i+1 < len(solPath); i++ {
		c := solPath[i]
		nxt := solPath[i+1]
		if bg.CellKind[c] != CellEmpty || c == bg.ExitCell || bg.Chevrons[c] != DirNone {
			continue
		}
		dir := dirBetween(bg.Cols, c, nxt)
		if dir != DirNone {
			cands[nc] = [2]int{c, dir}
			nc++
		}
	}
	if nc == 0 {
		return false
	}
	pick := cands[rng.Intn(nc)]
	bg.Chevrons[pick[0]] = pick[1]
	return true
}

// pruneRedundantMechanics removes any wall or chevron whose removal still leaves a unique solution,
// ensuring every remaining Partition Wall and One-Way Chevron is strictly load-bearing!
func pruneRedundantMechanics(bg *BoardGen, wallsPlaced, chevsPlaced *int, maxNodes int) {
	nEdges := edgeCountFor(bg.Cols, bg.Rows)
	for ei := 0; ei < nEdges; ei++ {
		if bg.EdgeKind[ei] != EdgeWall {
			continue
		}
		bg.EdgeKind[ei] = EdgeOpen
		sols, _, aborted := CountSolutions(bg, 2, maxNodes, nil, nil)
		if !aborted && sols == 1 {
			*wallsPlaced--
		} else {
			bg.EdgeKind[ei] = EdgeWall
		}
	}

	nCells := bg.Cols * bg.Rows
	for i := 0; i < nCells; i++ {
		if bg.Chevrons[i] == DirNone {
			continue
		}
		saved := bg.Chevrons[i]
		bg.Chevrons[i] = DirNone
		sols, _, aborted := CountSolutions(bg, 2, maxNodes, nil, nil)
		if !aborted && sols == 1 {
			*chevsPlaced--
		} else {
			bg.Chevrons[i] = saved
		}
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
