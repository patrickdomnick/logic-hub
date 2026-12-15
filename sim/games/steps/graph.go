package steps

// Grid indexing helpers for a cols x rows board (cols <= 7, rows <= 7).

func cellIdx(cols, c, r int) int {
	return r*cols + c
}

func edgeCountFor(cols, rows int) int {
	if cols <= 0 || rows <= 0 {
		return 0
	}
	return (cols-1)*rows + cols*(rows-1)
}

func hEdgeIdx(cols, c, r int) int {
	return r*(cols-1) + c
}

func vEdgeIdx(cols, rows, c, r int) int {
	return (cols-1)*rows + r*cols + c
}

func edgeBetween(cols, rows, a, b int) int {
	ac, ar := a%cols, a/cols
	bc, br := b%cols, b/cols
	dc := bc - ac
	dr := br - ar
	if dr == 0 && dc == 1 {
		return hEdgeIdx(cols, ac, ar)
	}
	if dr == 0 && dc == -1 {
		return hEdgeIdx(cols, bc, br)
	}
	if dc == 0 && dr == 1 {
		return vEdgeIdx(cols, rows, ac, ar)
	}
	if dc == 0 && dr == -1 {
		return vEdgeIdx(cols, rows, bc, br)
	}
	return -1
}

func neighborInDir(cols, rows, cell, dir int) int {
	c, r := cell%cols, cell/cols
	switch dir {
	case DirNorth:
		if r > 0 {
			return cellIdx(cols, c, r-1)
		}
	case DirEast:
		if c+1 < cols {
			return cellIdx(cols, c+1, r)
		}
	case DirSouth:
		if r+1 < rows {
			return cellIdx(cols, c, r+1)
		}
	case DirWest:
		if c > 0 {
			return cellIdx(cols, c-1, r)
		}
	}
	return -1
}

func dirBetween(cols, from, to int) int {
	fc, fr := from%cols, from/cols
	tc, tr := to%cols, to/cols
	if tc == fc && tr == fr-1 {
		return DirNorth
	}
	if tc == fc+1 && tr == fr {
		return DirEast
	}
	if tc == fc && tr == fr+1 {
		return DirSouth
	}
	if tc == fc-1 && tr == fr {
		return DirWest
	}
	return DirNone
}

func isWalkableKind(k int) bool {
	return k == CellEmpty || k == CellNumber
}

// exteriorVoidMask marks CellVoid cells reachable from outside the bounding box
// (so Exit doors only ever face exterior open space, never an enclosed courtyard hole).
func exteriorVoidMask(cols, rows int, kinds *[MaxCells]int) uint64 {
	var ext uint64
	var queue [MaxCells]int
	head, tail := 0, 0
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if c != 0 && c != cols-1 && r != 0 && r != rows-1 {
				continue
			}
			idx := cellIdx(cols, c, r)
			if kinds[idx] == CellVoid && (ext&(uint64(1)<<uint(idx))) == 0 {
				ext |= uint64(1) << uint(idx)
				queue[tail] = idx
				tail++
			}
		}
	}
	for head < tail {
		u := queue[head]
		head++
		for dir := DirNorth; dir <= DirWest; dir++ {
			v := neighborInDir(cols, rows, u, dir)
			if v >= 0 && kinds[v] == CellVoid && (ext&(uint64(1)<<uint(v))) == 0 {
				ext |= uint64(1) << uint(v)
				queue[tail] = v
				tail++
			}
		}
	}
	return ext
}

// canPlaceExitDir returns true if dir from cell points out-of-bounds or to an exterior CellVoid.
func canPlaceExitDir(cols, rows, cell, dir int, extVoid uint64) bool {
	nb := neighborInDir(cols, rows, cell, dir)
	if nb < 0 {
		return true
	}
	return (extVoid & (uint64(1) << uint(nb))) != 0
}

// AnalysisResult holds the spoiler-free causal evaluation of the player's current links.
type AnalysisResult struct {
	CellSatisfied [MaxCells]bool
	CellError     [MaxCells]bool
	CellMatched   [MaxCells]int
	CellStepIdx   [MaxCells]int
	CellVisited   [MaxCells]bool
	CellOrder     [MaxCells]float32
	EdgeSatisfied [MaxEdges]bool
	EdgeError     [MaxEdges]bool
	EdgeFlowCode  [MaxEdges]float32
	HasLoop       bool
	HasWrongSteps bool
	HasChevronErr bool
	SatisfiedNums int
	TotalNums     int
	ActiveLinks   int
	Solved        bool
}

// analyzeBoard performs a pure rule-based, zero-alloc, spoiler-free analysis of current player links.
func (e *Engine) analyzeBoard(out *AnalysisResult) {
	*out = AnalysisResult{}
	cols, rows := e.Cols, e.Rows
	nCells := cols * rows
	nEdges := e.EdgeCount

	var deg [MaxCells]int
	var nbr [MaxCells][2]int
	var nbrEdge [MaxCells][2]int
	for i := 0; i < nCells; i++ {
		if e.Cells[i].Kind == CellNumber {
			out.TotalNums++
		}
		nbr[i][0], nbr[i][1] = -1, -1
		nbrEdge[i][0], nbrEdge[i][1] = -1, -1
	}

	for ei := 0; ei < nEdges; ei++ {
		if e.Edges[ei].State != EdgePath {
			continue
		}
		out.ActiveLinks++
		a, b := e.Edges[ei].CellA, e.Edges[ei].CellB
		if deg[a] < 2 {
			nbr[a][deg[a]] = b
			nbrEdge[a][deg[a]] = ei
		}
		deg[a]++
		if deg[b] < 2 {
			nbr[b][deg[b]] = a
			nbrEdge[b][deg[b]] = ei
		}
		deg[b]++
		out.CellVisited[a] = true
		out.CellVisited[b] = true
	}

	var seen [MaxCells]bool
	var chain [MaxCells]int
	var chainEdges [MaxCells]int

	// 1. Trace all open chains (starting from endpoints with deg == 1)
	for start := 0; start < nCells; start++ {
		if deg[start] != 1 || seen[start] {
			continue
		}
		clen := 0
		cur := start
		prev := -1
		for cur >= 0 {
			seen[cur] = true
			chain[clen] = cur
			clen++
			next := -1
			nextE := -1
			for k := 0; k < deg[cur] && k < 2; k++ {
				if nbr[cur][k] != prev {
					next = nbr[cur][k]
					nextE = nbrEdge[cur][k]
					break
				}
			}
			if next >= 0 {
				chainEdges[clen-1] = nextE
			}
			prev = cur
			cur = next
		}
		e.analyzeOpenChain(chain[:clen], chainEdges[:clen-1], out)
	}

	// 2. Trace any remaining components (must be closed loops, deg == 2 everywhere)
	for start := 0; start < nCells; start++ {
		if deg[start] == 0 || seen[start] {
			continue
		}
		out.HasLoop = true
		cur := start
		prev := -1
		for !seen[cur] {
			seen[cur] = true
			out.CellError[cur] = true
			next := -1
			nextE := -1
			for k := 0; k < deg[cur] && k < 2; k++ {
				if nbr[cur][k] != prev {
					next = nbr[cur][k]
					nextE = nbrEdge[cur][k]
					break
				}
			}
			if nextE >= 0 {
				out.EdgeError[nextE] = true
			}
			if next < 0 {
				break
			}
			prev = cur
			cur = next
		}
		// Close back edge
		for k := 0; k < deg[cur] && k < 2; k++ {
			if nbr[cur][k] == start {
				out.EdgeError[nbrEdge[cur][k]] = true
			}
		}
	}

	// 3. Count satisfied numbers and verify global victory strictly by rules
	for i := 0; i < nCells; i++ {
		if e.Cells[i].Kind == CellNumber && out.CellSatisfied[i] {
			out.SatisfiedNums++
		}
	}

	if out.ActiveLinks == e.WalkableCount-1 && !out.HasLoop && !out.HasWrongSteps && !out.HasChevronErr &&
		out.TotalNums > 0 && out.SatisfiedNums == out.TotalNums {
		// Verify ExitCell has degree 1 and all walkable cells were visited in one chain
		if e.ExitCell >= 0 && deg[e.ExitCell] == 1 {
			allVisited := true
			for i := 0; i < nCells; i++ {
				if isWalkableKind(e.Cells[i].Kind) && !out.CellVisited[i] {
					allVisited = false
					break
				}
			}
			if allVisited {
				out.Solved = e.verifyCompleteChain(deg[:], nbr[:])
			}
		}
	}
}

// verifyCompleteChain walks from the single non-exit endpoint to ExitCell and checks every rule.
func (e *Engine) verifyCompleteChain(deg []int, nbr [][2]int) bool {
	cols, rows := e.Cols, e.Rows
	nCells := cols * rows
	startCell := -1
	endCount := 0
	for i := 0; i < nCells; i++ {
		if !isWalkableKind(e.Cells[i].Kind) {
			continue
		}
		if deg[i] == 1 {
			endCount++
			if i != e.ExitCell {
				startCell = i
			}
		} else if deg[i] != 2 {
			return false
		}
	}
	if endCount != 2 || startCell < 0 {
		return false
	}
	if e.Cells[startCell].Kind != CellNumber {
		return false
	}
	if e.ShownStartCell >= 0 && startCell != e.ShownStartCell {
		return false
	}

	cur := startCell
	prev := -1
	visited := 0
	rem := e.Cells[cur].Clue
	for {
		visited++
		if cur == e.ExitCell {
			return visited == e.WalkableCount && rem == 0
		}
		next := -1
		for k := 0; k < deg[cur] && k < 2; k++ {
			if nbr[cur][k] != prev {
				next = nbr[cur][k]
				break
			}
		}
		if next < 0 {
			return false
		}
		if e.Cells[cur].Kind == CellEmpty && e.Cells[cur].ChevronDir != DirNone {
			if dirBetween(cols, cur, next) != e.Cells[cur].ChevronDir {
				return false
			}
		}
		if rem > 0 {
			if e.Cells[next].Kind != CellEmpty {
				return false
			}
			rem--
		} else {
			if e.Cells[next].Kind != CellNumber {
				return false
			}
			rem = e.Cells[next].Clue
		}
		prev = cur
		cur = next
	}
}

// analyzeOpenChain evaluates one connected open chain of cells (chain[0..clen-1]) and its edges.
func (e *Engine) analyzeOpenChain(chain []int, edges []int, out *AnalysisResult) {
	clen := len(chain)
	if clen < 2 {
		return
	}
	cols := e.Cols

	// Determine whether the chain has a known global orientation:
	// +1 = forward (0 -> clen-1), -1 = reverse (clen-1 -> 0), 0 = undetermined yet.
	fwdVotes := 0
	revVotes := 0
	if chain[clen-1] == e.ExitCell {
		fwdVotes += 10
	} else if chain[0] == e.ExitCell {
		revVotes += 10
	}
	if e.ShownStartCell >= 0 {
		if chain[0] == e.ShownStartCell {
			fwdVotes += 10
		} else if chain[clen-1] == e.ShownStartCell {
			revVotes += 10
		}
	}

	// Check chevrons along the chain for orientation hints
	for i := 0; i < clen; i++ {
		c := chain[i]
		chDir := e.Cells[c].ChevronDir
		if e.Cells[c].Kind != CellEmpty || chDir == DirNone {
			continue
		}
		canFwd := i+1 < clen && dirBetween(cols, c, chain[i+1]) == chDir
		canRev := i > 0 && dirBetween(cols, c, chain[i-1]) == chDir
		if canFwd && !canRev {
			fwdVotes += 2
		} else if canRev && !canFwd {
			revVotes += 2
		} else if !canFwd && !canRev && i > 0 && i+1 < clen {
			// Both interior edges of chevron cell are drawn and NEITHER obeys the chevron!
			out.CellError[c] = true
			out.EdgeError[edges[i-1]] = true
			out.EdgeError[edges[i]] = true
			out.HasChevronErr = true
		}
	}

	// Orient chain forward if reverse won (using a stack-local copy, zero alloc)
	var ordered [MaxCells]int
	var ordEdges [MaxCells]int
	orientKnown := fwdVotes != revVotes
	if revVotes > fwdVotes {
		for i := 0; i < clen; i++ {
			ordered[i] = chain[clen-1-i]
		}
		for i := 0; i < clen-1; i++ {
			ordEdges[i] = edges[clen-2-i]
		}
	} else {
		copy(ordered[:clen], chain)
		copy(ordEdges[:clen-1], edges)
	}
	ch := ordered[:clen]
	ed := ordEdges[:clen-1]

	// Pack ambient flow order for edges along this chain
	// Same compact formula as Trails: dir * ((len*2)*128 + step + 1)
	edgeLen := clen - 1
	for i := 0; i < edgeLen; i++ {
		ei := ed[i]
		var dir float32 = 1.0
		if e.Edges[ei].CellA != ch[i] {
			dir = -1.0
		}
		code := float32((edgeLen*2)*128 + i + 1)
		out.EdgeFlowCode[ei] = dir * code
		out.CellOrder[ch[i]] = float32(i+1) / float32(clen)
	}
	out.CellOrder[ch[clen-1]] = 1.0

	// Collect indices of number tiles along ch
	var numPos [MaxCells]int
	numCount := 0
	for i := 0; i < clen; i++ {
		if e.Cells[ch[i]].Kind == CellNumber {
			numPos[numCount] = i
			numCount++
		}
	}

	// Helper to check chevrons along ch[from..to] (excluding destination endpoint if number/exit)
	checkChevronsRange := func(from, to int, forward bool) bool {
		if forward {
			for i := from; i < to; i++ {
				c := ch[i]
				if e.Cells[c].Kind == CellEmpty && e.Cells[c].ChevronDir != DirNone {
					if dirBetween(cols, c, ch[i+1]) != e.Cells[c].ChevronDir {
						return false
					}
				}
			}
			return true
		}
		for i := to; i > from; i-- {
			c := ch[i]
			if e.Cells[c].Kind == CellEmpty && e.Cells[c].ChevronDir != DirNone {
				if dirBetween(cols, c, ch[i-1]) != e.Cells[c].ChevronDir {
					return false
				}
			}
		}
		return true
	}

	markLegError := func(aPos, bPos int, isChevron bool) {
		for i := aPos; i < bPos; i++ {
			out.EdgeError[ed[i]] = true
		}
		for i := aPos; i <= bPos; i++ {
			out.CellError[ch[i]] = true
		}
		if isChevron {
			out.HasChevronErr = true
		} else {
			out.HasWrongSteps = true
		}
	}

	markLegSatisfied := func(aPos, bPos, numCell, clue int, forward bool) {
		out.CellSatisfied[numCell] = true
		out.CellMatched[numCell] = clue
		for i := aPos; i < bPos; i++ {
			out.EdgeSatisfied[ed[i]] = true
		}
		step := 1
		if forward {
			for i := aPos + 1; i <= bPos; i++ {
				if e.Cells[ch[i]].Kind == CellEmpty {
					out.CellSatisfied[ch[i]] = true
					out.CellStepIdx[ch[i]] = step
					step++
				}
			}
		} else {
			for i := bPos - 1; i >= aPos; i-- {
				if e.Cells[ch[i]].Kind == CellEmpty {
					out.CellSatisfied[ch[i]] = true
					out.CellStepIdx[ch[i]] = step
					step++
				}
			}
		}
	}

	// Check every bounded leg between consecutive numbers numPos[k] and numPos[k+1]
	for k := 0; k+1 < numCount; k++ {
		pA := numPos[k]
		pB := numPos[k+1]
		cA := ch[pA]
		cB := ch[pB]
		emptyCount := pB - pA - 1
		clueA := e.Cells[cA].Clue
		clueB := e.Cells[cB].Clue

		fwdStepOk := emptyCount == clueA && cB != e.ShownStartCell
		revStepOk := emptyCount == clueB && cA != e.ShownStartCell && !orientKnown
		if orientKnown {
			// Global orientation is fixed forward (0 -> clen-1)
			revStepOk = false
		}
		fwdChevOk := fwdStepOk && checkChevronsRange(pA, pB, true)
		revChevOk := revStepOk && checkChevronsRange(pA, pB, false)

		if fwdChevOk && !revChevOk {
			markLegSatisfied(pA, pB, cA, clueA, true)
		} else if revChevOk && !fwdChevOk {
			markLegSatisfied(pA, pB, cB, clueB, false)
		} else if fwdChevOk && revChevOk {
			// Symmetric match before global orientation resolves: credit forward tentatively
			markLegSatisfied(pA, pB, cA, clueA, true)
		} else {
			isChev := (fwdStepOk && !fwdChevOk) || (revStepOk && !revChevOk)
			markLegError(pA, pB, isChev)
		}
	}

	// Check tail after the last number: numPos[numCount-1] .. clen-1
	if numCount > 0 {
		lastP := numPos[numCount-1]
		lastCell := ch[lastP]
		tailEmpties := clen - 1 - lastP
		if tailEmpties > 0 {
			if ch[clen-1] == e.ExitCell {
				// Bounded final leg: Number -> ExitCell!
				stepOk := tailEmpties == e.Cells[lastCell].Clue
				chevOk := checkChevronsRange(lastP, clen-1, true)
				if stepOk && chevOk {
					markLegSatisfied(lastP, clen-1, lastCell, e.Cells[lastCell].Clue, true)
				} else {
					markLegError(lastP, clen-1, stepOk && !chevOk)
				}
			} else {
				// Partial open tail extending from lastCell
				for i := lastP + 1; i < clen; i++ {
					out.CellStepIdx[ch[i]] = i - lastP
				}
				// Check chevron violation if orientation is known forward
				if orientKnown && !checkChevronsRange(lastP, clen-1, true) {
					markLegError(lastP, clen-1, true)
				} else if tailEmpties > e.Cells[lastCell].Clue && (orientKnown || out.CellSatisfied[lastCell] || tailEmpties > MaxClue) {
					// Clearly exceeded target count along a known outgoing tail
					if orientKnown || tailEmpties > MaxClue {
						markLegError(lastP, clen-1, false)
					}
				}
			}
		}

		// Check head before the first number: 0 .. numPos[0]
		firstP := numPos[0]
		firstCell := ch[firstP]
		headEmpties := firstP
		if headEmpties > 0 {
			if ch[0] == e.ExitCell {
				// Reversed final leg into Exit (only possible if Exit wasn't flipped to end)
				stepOk := headEmpties == e.Cells[firstCell].Clue
				chevOk := checkChevronsRange(0, firstP, false)
				if stepOk && chevOk {
					markLegSatisfied(0, firstP, firstCell, e.Cells[firstCell].Clue, false)
				} else {
					markLegError(0, firstP, stepOk && !chevOk)
				}
			} else {
				// Partial open head leading into (or away from) firstCell
				for i := firstP - 1; i >= 0; i-- {
					out.CellStepIdx[ch[i]] = firstP - i
				}
				if orientKnown && !checkChevronsRange(0, firstP, true) {
					markLegError(0, firstP, true)
				} else if headEmpties > MaxClue {
					markLegError(0, firstP, false)
				}
			}
		}
	} else {
		// Pure empty-cell strand (no numbers attached yet)
		if ch[clen-1] == e.ExitCell {
			// Working backwards from ExitCell: label ExitCell = 1, previous = 2, ...
			for i := clen - 1; i >= 0; i-- {
				out.CellStepIdx[ch[i]] = clen - i
			}
			if !checkChevronsRange(0, clen-1, true) {
				markLegError(0, clen-1, true)
			} else if clen > MaxClue {
				markLegError(0, clen-1, false)
			}
		} else {
			for i := 0; i < clen; i++ {
				out.CellStepIdx[ch[i]] = i + 1
			}
			if orientKnown && !checkChevronsRange(0, clen-1, true) {
				markLegError(0, clen-1, true)
			}
		}
	}
}
