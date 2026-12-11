package chambers

import "logic-hub/sim/core"

func (b *BoardGen) toProblem() BoardProblem {
	return BoardProblem{
		GridN:       b.GridN,
		RoomCount:   b.RoomCount,
		CellRoom:    b.CellRoom,
		RoomQuota:   b.RoomQuota,
		CellKind:    b.CellKind,
		LinkPartner: b.LinkPartner,
		FixedPrisms: b.FixedPrisms,
	}
}

func generateSolution(n int, rng *core.Rng32) ([MaxCells]bool, bool) {
	var sol [MaxCells]bool
	var colCnt [MaxGridDim]int
	var rowCols [MaxGridDim][2]int

	type pair struct{ c1, c2 int }
	var pairsBuf [MaxGridDim * MaxGridDim]pair
	pairCnt := 0
	for a := 0; a < n; a++ {
		for b := a + 2; b < n; b++ {
			pairsBuf[pairCnt] = pair{a, b}
			pairCnt++
		}
	}

	var backtrack func(r int) bool
	backtrack = func(r int) bool {
		if r == n {
			for c := 0; c < n; c++ {
				if colCnt[c] != 2 {
					return false
				}
			}
			return true
		}
		remRows := n - r
		// Shuffle copy of pair indices for this row
		var order [MaxGridDim * MaxGridDim]int
		for i := 0; i < pairCnt; i++ {
			order[i] = i
		}
		for i := pairCnt - 1; i > 0; i-- {
			j := rng.Intn(i + 1)
			order[i], order[j] = order[j], order[i]
		}

		for oi := 0; oi < pairCnt; oi++ {
			p := pairsBuf[order[oi]]
			if colCnt[p.c1] >= 2 || colCnt[p.c2] >= 2 {
				continue
			}
			// Check 8-adjacency with previous row
			if r > 0 {
				p0, p1 := rowCols[r-1][0], rowCols[r-1][1]
				d10 := p.c1 - p0
				d11 := p.c1 - p1
				d20 := p.c2 - p0
				d21 := p.c2 - p1
				if (d10 >= -1 && d10 <= 1) || (d11 >= -1 && d11 <= 1) || (d20 >= -1 && d20 <= 1) || (d21 >= -1 && d21 <= 1) {
					continue
				}
			}
			colCnt[p.c1]++
			colCnt[p.c2]++
			// Column feasibility pruning (cannot place 2 in consecutive rows without parity skip, max ceil(remNext/2))
			feasible := true
			maxAdd := (remRows) / 2
			for c := 0; c < n; c++ {
				if colCnt[c]+maxAdd < 2 {
					feasible = false
					break
				}
			}
			if feasible {
				rowCols[r][0] = p.c1
				rowCols[r][1] = p.c2
				if backtrack(r + 1) {
					return true
				}
			}
			colCnt[p.c1]--
			colCnt[p.c2]--
		}
		return false
	}

	if !backtrack(0) {
		return sol, false
	}
	for r := 0; r < n; r++ {
		sol[r*n+rowCols[r][0]] = true
		sol[r*n+rowCols[r][1]] = true
	}
	return sol, true
}

func buildQuotas(n int, mech uint32, rng *core.Rng32) (int, [MaxRooms]int) {
	var quotas [MaxRooms]int
	if (mech & MechSpecialQuota) == 0 {
		for i := 0; i < n; i++ {
			quotas[i] = 2
		}
		return n, quotas
	}
	pairPairs := 1
	if n >= 10 && rng.Intn(3) == 0 {
		pairPairs = 2
	}
	idx := 0
	for p := 0; p < pairPairs; p++ {
		quotas[idx] = 1
		idx++
		quotas[idx] = 3
		idx++
	}
	rem := 2*n - pairPairs*4
	for rem > 0 {
		quotas[idx] = 2
		idx++
		rem -= 2
	}
	// Shuffle quotas slightly
	for i := idx - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		quotas[i], quotas[j] = quotas[j], quotas[i]
	}
	return idx, quotas
}

func isRoomConnected(n, rm int, cellRoom *[MaxCells]int, cellKind *[MaxCells]int) bool {
	total := n * n
	start := -1
	expected := 0
	for i := 0; i < total; i++ {
		if cellRoom[i] == rm && cellKind[i] != CellPillar {
			if start < 0 {
				start = i
			}
			expected++
		}
	}
	if expected == 0 {
		return false
	}
	var vis [MaxCells]bool
	var q [MaxCells]int
	head, tail := 0, 0
	q[tail] = start
	tail++
	vis[start] = true
	dirs := [4]int{-n, 1, n, -1}
	for head < tail {
		cur := q[head]
		head++
		_, cc := cur/n, cur%n
		for d := 0; d < 4; d++ {
			if d == 1 && cc == n-1 {
				continue
			}
			if d == 3 && cc == 0 {
				continue
			}
			nb := cur + dirs[d]
			if nb >= 0 && nb < total && !vis[nb] && cellRoom[nb] == rm && cellKind[nb] != CellPillar {
				vis[nb] = true
				q[tail] = nb
				tail++
			}
		}
	}
	return tail == expected
}

func minRoomSize(quota int) int {
	switch quota {
	case 1:
		return 2
	case 3:
		return 6
	default:
		return 3
	}
}

func partitionRooms(n, roomCount int, quotas [MaxRooms]int, sol [MaxCells]bool, rng *core.Rng32) ([MaxCells]int, [MaxRooms]int, bool) {
	var cellRoom [MaxCells]int
	var roomSize [MaxRooms]int
	total := n * n
	for i := 0; i < total; i++ {
		cellRoom[i] = -1
	}

	// Collect stars
	var stars [MaxRooms * 2]int
	starCnt := 0
	for i := 0; i < total; i++ {
		if sol[i] {
			stars[starCnt] = i
			starCnt++
		}
	}
	for i := starCnt - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		stars[i], stars[j] = stars[j], stars[i]
	}

	var usedStar [MaxRooms * 2]bool
	var clusterStars [MaxRooms][4]int
	var clusterCount [MaxRooms]int

	// Assign nearby star clusters matching room quotas
	for rm := 0; rm < roomCount; rm++ {
		q := quotas[rm]
		seedS := -1
		for si := 0; si < starCnt; si++ {
			if !usedStar[si] {
				seedS = si
				break
			}
		}
		if seedS < 0 {
			return cellRoom, roomSize, false
		}
		usedStar[seedS] = true
		clusterStars[rm][0] = stars[seedS]
		clusterCount[rm] = 1
		sr, sc := stars[seedS]/n, stars[seedS]%n

		for k := 1; k < q; k++ {
			bestSi := -1
			bestDist := 999
			for si := 0; si < starCnt; si++ {
				if usedStar[si] {
					continue
				}
				dr := stars[si]/n - sr
				dc := stars[si]%n - sc
				if dr < 0 {
					dr = -dr
				}
				if dc < 0 {
					dc = -dc
				}
				dist := dr + dc + rng.Intn(3)
				if dist < bestDist {
					bestDist = dist
					bestSi = si
				}
			}
			if bestSi < 0 {
				return cellRoom, roomSize, false
			}
			usedStar[bestSi] = true
			clusterStars[rm][k] = stars[bestSi]
			clusterCount[rm]++
		}
	}

	// Reserve all star cells first so paths don't accidentally cross another cluster's star
	for rm := 0; rm < roomCount; rm++ {
		for k := 0; k < clusterCount[rm]; k++ {
			cell := clusterStars[rm][k]
			cellRoom[cell] = rm
			roomSize[rm]++
		}
	}

	// Connect multi-star clusters via shortest 4-connected BFS over empty (-1) cells
	dirs := [4]int{-n, 1, n, -1}
	for rm := 0; rm < roomCount; rm++ {
		for k := 1; k < clusterCount[rm]; k++ {
			targetCell := clusterStars[rm][k]
			var vis [MaxCells]bool
			var parent [MaxCells]int
			var q [MaxCells]int
			for i := 0; i < total; i++ {
				parent[i] = -1
			}
			head, tail := 0, 0
			startCell := clusterStars[rm][0]
			q[tail] = startCell
			tail++
			vis[startCell] = true
			found := false
			for head < tail {
				cur := q[head]
				head++
				if cur == targetCell {
					found = true
					break
				}
				_, cc := cur/n, cur%n
				var dOrder [4]int
				for d := 0; d < 4; d++ {
					dOrder[d] = d
				}
				for d := 3; d > 0; d-- {
					j := rng.Intn(d + 1)
					dOrder[d], dOrder[j] = dOrder[j], dOrder[d]
				}
				for di := 0; di < 4; di++ {
					d := dOrder[di]
					if d == 1 && cc == n-1 {
						continue
					}
					if d == 3 && cc == 0 {
						continue
					}
					nb := cur + dirs[d]
					if nb < 0 || nb >= total || vis[nb] {
						continue
					}
					if cellRoom[nb] != -1 && cellRoom[nb] != rm {
						continue
					}
					vis[nb] = true
					parent[nb] = cur
					q[tail] = nb
					tail++
				}
			}
			if !found {
				return cellRoom, roomSize, false
			}
			cur := targetCell
			for cur >= 0 {
				if cellRoom[cur] == -1 {
					cellRoom[cur] = rm
					roomSize[rm]++
				}
				cur = parent[cur]
			}
		}
	}

	// Bimodal target sizes: tight anchor chambers (4-6) paired with larger compact chambers (<= 16).
	var targetMax [MaxRooms]int
	for rm := 0; rm < roomCount; rm++ {
		switch quotas[rm] {
		case 1:
			targetMax[rm] = 2 + rng.Intn(3)
		case 3:
			targetMax[rm] = 9 + rng.Intn(4)
		default:
			if rm%2 == 0 {
				targetMax[rm] = 4 + rng.Intn(3)
			} else if n >= 10 {
				targetMax[rm] = 14 + rng.Intn(3)
			} else if n == 9 {
				targetMax[rm] = 11 + rng.Intn(4)
			} else {
				targetMax[rm] = 9 + rng.Intn(4)
			}
		}
	}

	// Round-robin BFS expansion keeping capped small rooms tight while larger rooms absorb remainder.
	assigned := 0
	for i := 0; i < total; i++ {
		if cellRoom[i] >= 0 {
			assigned++
		}
	}
	for assigned < total {
		progressed := false
		bestCell := -1
		bestRm := -1
		bestPri := -99999

		for i := 0; i < total; i++ {
			if cellRoom[i] >= 0 {
				continue
			}
			_, c := i/n, i%n
			for d := 0; d < 4; d++ {
				if d == 1 && c == n-1 {
					continue
				}
				if d == 3 && c == 0 {
					continue
				}
				nb := i + dirs[d]
				if nb < 0 || nb >= total {
					continue
				}
				rm := cellRoom[nb]
				if rm < 0 {
					continue
				}
				sameNb := 0
				for d2 := 0; d2 < 4; d2++ {
					if d2 == 1 && c == n-1 {
						continue
					}
					if d2 == 3 && c == 0 {
						continue
					}
					nb2 := i + dirs[d2]
					if nb2 >= 0 && nb2 < total && cellRoom[nb2] == rm {
						sameNb++
					}
				}
				var pri int
				if roomSize[rm] < targetMax[rm] {
					pri = 200 + sameNb*18 - roomSize[rm]*3 + rng.Intn(7)
				} else {
					pri = -200 + sameNb*18 - (roomSize[rm]-targetMax[rm])*25 + rng.Intn(7)
				}
				if pri > bestPri {
					bestPri = pri
					bestCell = i
					bestRm = rm
				}
			}
		}
		if bestCell >= 0 {
			cellRoom[bestCell] = bestRm
			roomSize[bestRm]++
			assigned++
			progressed = true
		}
		if !progressed {
			return cellRoom, roomSize, false
		}
	}

	for rm := 0; rm < roomCount; rm++ {
		if roomSize[rm] < minRoomSize(quotas[rm]) {
			return cellRoom, roomSize, false
		}
	}
	return cellRoom, roomSize, true
}

func transferBoundaryCell(
	n int,
	sol, alt *[MaxCells]bool,
	cellRoom, cellKind *[MaxCells]int,
	roomQuota, roomSize *[MaxRooms]int,
	rng *core.Rng32,
) bool {
	total := n * n
	dirs := [4]int{-n, 1, n, -1}
	bestScore := -999999
	bestI := -1
	bestRm2 := -1

	for i := 0; i < total; i++ {
		if cellKind[i] != CellNormal || sol[i] || !alt[i] {
			continue
		}
		rm1 := cellRoom[i]
		if roomSize[rm1] <= minRoomSize(roomQuota[rm1]) {
			continue
		}
		col := i % n
		var seenRm [4]int
		seenCnt := 0
		for d := 0; d < 4; d++ {
			if d == 1 && col == n-1 {
				continue
			}
			if d == 3 && col == 0 {
				continue
			}
			nb := i + dirs[d]
			if nb < 0 || nb >= total {
				continue
			}
			rm2 := cellRoom[nb]
			if rm2 == rm1 || rm2 < 0 {
				continue
			}
			maxRm2 := 18
			if roomQuota[rm2] == 3 {
				maxRm2 = 14
			}
			if roomSize[rm2] >= maxRm2 {
				continue
			}
			dup := false
			for s := 0; s < seenCnt; s++ {
				if seenRm[s] == rm2 {
					dup = true
					break
				}
			}
			if dup {
				continue
			}
			seenRm[seenCnt] = rm2
			seenCnt++

			cellRoom[i] = rm2
			okConn := isRoomConnected(n, rm1, cellRoom, cellKind)
			cellRoom[i] = rm1
			if !okConn {
				continue
			}

			sameRm2Nb := 0
			for d2 := 0; d2 < 4; d2++ {
				if d2 == 1 && col == n-1 {
					continue
				}
				if d2 == 3 && col == 0 {
					continue
				}
				nb2 := i + dirs[d2]
				if nb2 >= 0 && nb2 < total && cellRoom[nb2] == rm2 {
					sameRm2Nb++
				}
			}

			score := (roomSize[rm2]-roomSize[rm1])*4 + sameRm2Nb*10 + rng.Intn(7)
			if roomSize[rm1] <= 7 {
				score += 18
			}
			if score > bestScore {
				bestScore = score
				bestI = i
				bestRm2 = rm2
			}
		}
	}

	if bestI >= 0 {
		rm1 := cellRoom[bestI]
		cellRoom[bestI] = bestRm2
		roomSize[rm1]--
		roomSize[bestRm2]++
		return true
	}
	return false
}

// GeneratePuzzleOnce attempts to build a unique, zero-guessing Chambers board on a single seed attempt.
func GeneratePuzzleOnce(spec LevelSpec) BoardGen {
	var out BoardGen
	n := spec.GridN
	if n < 8 {
		n = 8
	}
	if n > MaxGridDim {
		n = MaxGridDim
	}
	total := n * n
	out.GridN = n
	out.MechMask = spec.MechMask
	for i := 0; i < total; i++ {
		out.LinkPartner[i] = -1
	}

	rng := core.NewRng(spec.Seed)
	sol, ok := generateSolution(n, &rng)
	if !ok {
		return out
	}
	out.Solution = sol

	roomCount, quotas := buildQuotas(n, spec.MechMask, &rng)
	cellRoom, roomSize, pOk := partitionRooms(n, roomCount, quotas, sol, &rng)
	if !pOk {
		return out
	}
	out.RoomCount = roomCount
	out.RoomQuota = quotas
	out.CellRoom = cellRoom

	// Optional starter Given prisms (Tier 1 onboarding Lv 1..10)
	if spec.GivenCount > 0 {
		var starCells [MaxRooms * 2]int
		sc := 0
		for i := 0; i < total; i++ {
			if sol[i] && out.CellKind[i] == CellNormal {
				starCells[sc] = i
				sc++
			}
		}
		for i := sc - 1; i > 0; i-- {
			j := rng.Intn(i + 1)
			starCells[i], starCells[j] = starCells[j], starCells[i]
		}
		placed := 0
		for i := 0; i < sc && placed < spec.GivenCount; i++ {
			c := starCells[i]
			out.CellKind[c] = CellGiven
			out.FixedPrisms[c] = true
			placed++
		}
	}

	// Starter space-reducing Blocked Pillars (especially Tier 1 guided onboarding & Tier 2):
	// Pass 0 prefers open non-adjacent cells to Given Prisms; Pass 1 fills remaining legal !sol cells.
	if spec.MinPillars > 0 {
		for pass := 0; pass < 2 && out.PillarCount < spec.MinPillars; pass++ {
			offset := rng.Intn(total)
			for oi := 0; oi < total && out.PillarCount < spec.MinPillars; oi++ {
				idx := (oi + offset) % total
				if out.CellKind[idx] != CellNormal || sol[idx] {
					continue
				}
				if pass == 0 {
					adjToGiven := false
					for gi := 0; gi < total; gi++ {
						if out.FixedPrisms[gi] && adjacentCells(idx, gi, n) {
							adjToGiven = true
							break
						}
					}
					if adjToGiven {
						continue
					}
				}
				rm := out.CellRoom[idx]
				if roomSize[rm] <= minRoomSize(out.RoomQuota[rm]) {
					continue
				}
				out.CellKind[idx] = CellPillar
				if isRoomConnected(n, rm, &out.CellRoom, &out.CellKind) {
					roomSize[rm]--
					out.PillarCount++
				} else {
					out.CellKind[idx] = CellNormal
				}
			}
		}
		if out.PillarCount < spec.MinPillars {
			return out
		}
	}

	// Phase 1: Counterexample-guided Wall-Carving Refinement.
	// Moves non-solution alt-occupied cells across room boundaries to collapse alternate solutions.
	type roomSnap struct {
		cellRoom [MaxCells]int
		roomSize [MaxRooms]int
	}
	var hist [4]roomSnap
	histLen := 0
	phase1Unique := false
	stoppedByNoMove := false

	for iter := 0; iter < 22; iter++ {
		prob := out.toProblem()
		alt, found, complete := FindAlternateSolution(&prob, sol, 1200)
		if !complete {
			return out
		}
		if !found {
			phase1Unique = true
			break
		}
		if histLen < 4 {
			hist[histLen] = roomSnap{cellRoom: out.CellRoom, roomSize: roomSize}
			histLen++
		} else {
			hist[0], hist[1], hist[2] = hist[1], hist[2], hist[3]
			hist[3] = roomSnap{cellRoom: out.CellRoom, roomSize: roomSize}
		}
		if !transferBoundaryCell(n, &sol, &alt, &out.CellRoom, &out.CellKind, &out.RoomQuota, &roomSize, &rng) {
			stoppedByNoMove = true
			break
		}
	}

	if !phase1Unique && !stoppedByNoMove {
		return out
	}

	// Phase 2: Load-Bearing Blocked Pillars & Linked Pads synthesis.
	if (spec.MechMask & (MechPillar | MechLinked)) != 0 {
		back := 1
		if (spec.MechMask&MechPillar) != 0 && (spec.MechMask&MechLinked) != 0 {
			back = 2
		}
		if phase1Unique && histLen > 0 {
			stepBack := back
			if stepBack > histLen {
				stepBack = histLen
			}
			snap := hist[histLen-stepBack]
			out.CellRoom = snap.cellRoom
			roomSize = snap.roomSize
		}

		maxPillars := 4
		if spec.MinPillars+2 > maxPillars {
			maxPillars = spec.MinPillars + 2
		}
		maxPairs := 1
		if n >= 10 && rng.Intn(2) == 0 {
			maxPairs = 2
		}
		var pillarAlt [MaxCells]bool
		hasPillarAlt := false

		for iter := 0; iter < 8; iter++ {
			prob := out.toProblem()
			alt, found, complete := FindAlternateSolution(&prob, sol, 2500)
			if !complete {
				return out
			}
			if !found {
				break
			}

			added := false
			tryAddPillar := func(saveAlt bool) bool {
				offset := rng.Intn(total)
				for oi := 0; oi < total; oi++ {
					idx := (oi + offset) % total
					if out.CellKind[idx] != CellNormal || sol[idx] || !alt[idx] {
						continue
					}
					rm := out.CellRoom[idx]
					if roomSize[rm] <= minRoomSize(out.RoomQuota[rm]) {
						continue
					}
					out.CellKind[idx] = CellPillar
					if isRoomConnected(n, rm, &out.CellRoom, &out.CellKind) {
						roomSize[rm]--
						out.PillarCount++
						if saveAlt {
							pillarAlt = alt
							hasPillarAlt = true
						}
						return true
					}
					out.CellKind[idx] = CellNormal
				}
				return false
			}

			// Priority 1: Place first Pillar so it kills an alternate solution.
			if (spec.MechMask&MechPillar) != 0 && out.PillarCount == 0 {
				added = tryAddPillar(true)
			}

			// Priority 2: Place Linked Pad(s), preferring pairs neutral wrt pillarAlt.
			if !added && (spec.MechMask&MechLinked) != 0 && out.PairCount < maxPairs {
				wantStar := (out.PairCount + int(spec.Seed))%2 == 0
				pairA, pairB := -1, -1
				for strict := 0; strict < 2 && pairA < 0; strict++ {
					if strict == 0 && !hasPillarAlt {
						continue
					}
					for pass := 0; pass < 2 && pairA < 0; pass++ {
						targetTruth := wantStar
						if pass == 1 {
							targetTruth = !wantStar
						}
						for a := 0; a < total && pairA < 0; a++ {
							if out.CellKind[a] != CellNormal || sol[a] != targetTruth {
								continue
							}
							for b := a + 1; b < total; b++ {
								if out.CellKind[b] != CellNormal || sol[b] != targetTruth {
									continue
								}
								if out.CellRoom[a] == out.CellRoom[b] || adjacentCells(a, b, n) {
									continue
								}
								if alt[a] != alt[b] {
									if strict == 0 && pillarAlt[a] != pillarAlt[b] {
										continue
									}
									pairA, pairB = a, b
									break
								}
							}
						}
					}
				}
				if pairA >= 0 {
					kind := CellLinkPair1
					if out.PairCount == 1 {
						kind = CellLinkPair2
					}
					out.CellKind[pairA] = kind
					out.CellKind[pairB] = kind
					out.LinkPartner[pairA] = pairB
					out.LinkPartner[pairB] = pairA
					out.Pairs[out.PairCount] = LinkPair{A: pairA, B: pairB, Kind: kind}
					out.PairCount++
					added = true
				}
			}

			// Priority 3: Extra Pillar up to maxPillars.
			if !added && (spec.MechMask&MechPillar) != 0 && out.PillarCount < maxPillars {
				added = tryAddPillar(false)
			}

			// Priority 4: Fallback wall carving for residual alternate solutions.
			if !added {
				added = transferBoundaryCell(n, &sol, &alt, &out.CellRoom, &out.CellKind, &out.RoomQuota, &roomSize, &rng)
			}
			if !added {
				return out
			}
		}

		if (spec.MechMask&MechPillar) != 0 && out.PillarCount < 1 {
			return out
		}
		if (spec.MechMask&MechLinked) != 0 && out.PairCount < 1 {
			return out
		}
	}

	prob := out.toProblem()
	cnt, complete := CountSolutions(&prob, 2, 12000, nil)
	if !complete || cnt != 1 {
		return out
	}

	allowLook := spec.Difficulty >= 2 || (spec.MechMask&(MechSpecialQuota|MechLinked)) != 0
	solved, score, _, dSol := DeduceSolve(&prob, allowLook)
	if !solved {
		return out
	}
	for i := 0; i < total; i++ {
		if dSol[i] != sol[i] {
			return out
		}
	}

	out.Solved = true
	out.DiffScore = score + out.PillarCount*12 + out.PairCount*28
	return out
}

// MechanicsAreLoadBearing verifies that spatial mechanics meaningfully constrain uniqueness.
func MechanicsAreLoadBearing(gen *BoardGen) bool {
	if !gen.Solved {
		return false
	}
	total := gen.GridN * gen.GridN
	hasGivens := false
	for i := 0; i < total; i++ {
		if gen.FixedPrisms[i] {
			hasGivens = true
			break
		}
	}
	if (gen.MechMask & MechPillar) != 0 {
		if hasGivens {
			if gen.PillarCount < 2 {
				return false
			}
		} else {
			if gen.PillarCount < 1 {
				return false
			}
			noPil := gen.toProblem()
			for i := 0; i < total; i++ {
				if noPil.CellKind[i] == CellPillar {
					noPil.CellKind[i] = CellNormal
				}
			}
			cnt, complete := CountSolutions(&noPil, 2, 8000, nil)
			if complete && cnt == 1 {
				return false
			}
		}
	}
	if (gen.MechMask & MechSpecialQuota) != 0 {
		has1, has3 := false, false
		for rm := 0; rm < gen.RoomCount; rm++ {
			if gen.RoomQuota[rm] == 1 {
				has1 = true
			} else if gen.RoomQuota[rm] == 3 {
				has3 = true
			}
		}
		if !has1 || !has3 {
			return false
		}
	}
	if (gen.MechMask & MechLinked) != 0 {
		if gen.PairCount < 1 {
			return false
		}
		unlinked := gen.toProblem()
		total := gen.GridN * gen.GridN
		for i := 0; i < total; i++ {
			unlinked.LinkPartner[i] = -1
			if unlinked.CellKind[i] == CellLinkPair1 || unlinked.CellKind[i] == CellLinkPair2 {
				unlinked.CellKind[i] = CellNormal
			}
		}
		cnt, complete := CountSolutions(&unlinked, 2, 8000, nil)
		if complete && cnt == 1 {
			return false
		}
	}
	return true
}

// GeneratePuzzle deterministically produces a guaranteed unique human-solvable board.
// Curated seeds succeed on attempt 0 cleanly; endless/daily try up to 400 variants.
func GeneratePuzzle(spec LevelSpec) BoardGen {
	cur := spec
	for attempt := 0; attempt < 400; attempt++ {
		if attempt > 0 {
			cur.Seed = core.MixSeed(spec.Seed, uint32(attempt)*0x9E3779B9)
			if cur.Seed == 0 {
				cur.Seed = uint32(attempt)
			}
		}
		res := GeneratePuzzleOnce(cur)
		if res.Solved {
			if attempt == 0 || (spec.MechMask == MechNone || MechanicsAreLoadBearing(&res)) {
				res.Attempt = attempt
				return res
			}
		}
	}
	// Fallback deterministic classic if tight mechanic retry ever runs long
	fallback := LevelSpec{GridN: spec.GridN, Seed: spec.Seed ^ 0xA5A55A5A, Difficulty: 4}
	for attempt := 0; attempt < 400; attempt++ {
		fallback.Seed = core.MixSeed(spec.Seed^0xA5A55A5A, uint32(attempt+1)*0x85EBCA6B)
		res := GeneratePuzzleOnce(fallback)
		if res.Solved {
			res.Attempt = attempt + 400
			return res
		}
	}
	return BoardGen{}
}
