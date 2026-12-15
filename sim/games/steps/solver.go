package steps

import "math/bits"

// SolverContext holds precomputed bitmasks for zero-alloc backwards search from ExitCell.
type SolverContext struct {
	Board       *BoardGen
	Cols        int
	Rows        int
	Walkable    int
	MaxClue     int
	AllWalkMask uint64
	NumMask     uint64
	AdjMask     [MaxCells]uint64
	ChevTgt     [MaxCells]int
	InChevMask  [MaxCells]uint64
	PathBuf     [MaxCells]int
	FirstPath   [MaxCells]int
	SecondPath  [MaxCells]int
	Solutions   int
	Limit       int
	Nodes       int
	MaxNodes    int
	Aborted     bool
}

func (sc *SolverContext) init(b *BoardGen, limit, maxNodes int) bool {
	*sc = SolverContext{
		Board:    b,
		Cols:     b.Cols,
		Rows:     b.Rows,
		Limit:    limit,
		MaxNodes: maxNodes,
	}
	nCells := b.Cols * b.Rows
	if b.ExitCell < 0 || b.ExitCell >= nCells || b.CellKind[b.ExitCell] != CellEmpty {
		return false
	}
	for i := 0; i < nCells; i++ {
		sc.ChevTgt[i] = -1
		k := b.CellKind[i]
		if !isWalkableKind(k) {
			continue
		}
		sc.Walkable++
		sc.AllWalkMask |= uint64(1) << uint(i)
		if k == CellNumber {
			sc.NumMask |= uint64(1) << uint(i)
			if b.Clues[i] > sc.MaxClue {
				sc.MaxClue = b.Clues[i]
			}
		}
	}
	if sc.Walkable < 2 || sc.NumMask == 0 || sc.MaxClue < 1 {
		return false
	}

	nEdges := edgeCountFor(b.Cols, b.Rows)
	// Build adjacency masks from open edges
	for r := 0; r < b.Rows; r++ {
		for c := 0; c < b.Cols; c++ {
			a := cellIdx(b.Cols, c, r)
			if !isWalkableKind(b.CellKind[a]) {
				continue
			}
			if c+1 < b.Cols {
				nb := cellIdx(b.Cols, c+1, r)
				ei := hEdgeIdx(b.Cols, c, r)
				if ei < nEdges && b.EdgeKind[ei] == EdgeOpen && isWalkableKind(b.CellKind[nb]) {
					sc.AdjMask[a] |= uint64(1) << uint(nb)
					sc.AdjMask[nb] |= uint64(1) << uint(a)
				}
			}
			if r+1 < b.Rows {
				nb := cellIdx(b.Cols, c, r+1)
				ei := vEdgeIdx(b.Cols, b.Rows, c, r)
				if ei < nEdges && b.EdgeKind[ei] == EdgeOpen && isWalkableKind(b.CellKind[nb]) {
					sc.AdjMask[a] |= uint64(1) << uint(nb)
					sc.AdjMask[nb] |= uint64(1) << uint(a)
				}
			}
		}
	}

	// Precompute chevron targets & incoming chevron masks
	for i := 0; i < nCells; i++ {
		if b.CellKind[i] != CellEmpty || b.Chevrons[i] == DirNone {
			continue
		}
		if i == b.ExitCell {
			return false
		}
		tgt := neighborInDir(b.Cols, b.Rows, i, b.Chevrons[i])
		if tgt < 0 || (sc.AdjMask[i]&(uint64(1)<<uint(tgt))) == 0 {
			return false
		}
		sc.ChevTgt[i] = tgt
		sc.InChevMask[tgt] |= uint64(1) << uint(i)
	}
	return true
}

func (sc *SolverContext) isConnected(cur int, unvis uint64) bool {
	if unvis == 0 {
		return true
	}
	allowed := unvis | (uint64(1) << uint(cur))
	reach := uint64(1) << uint(cur)
	frontier := reach
	for frontier != 0 {
		var next uint64
		for f := frontier; f != 0; f &= f - 1 {
			u := bits.TrailingZeros64(f)
			next |= sc.AdjMask[u] & allowed &^ reach
		}
		reach |= next
		frontier = next
	}
	return (reach & unvis) == unvis
}

func (sc *SolverContext) dfs(cur int, visited uint64, visCount int, emptyRun int) {
	if sc.Solutions >= sc.Limit || sc.Aborted {
		return
	}
	sc.Nodes++
	if sc.MaxNodes > 0 && sc.Nodes > sc.MaxNodes {
		sc.Aborted = true
		return
	}
	if emptyRun > sc.MaxClue {
		return
	}

	b := sc.Board
	unvis := sc.AllWalkMask &^ visited
	if unvis == 0 {
		return
	}

	// 1. Incoming chevron constraint: any unvisited cell whose chevron points to cur MUST be prev
	forcedMask := sc.InChevMask[cur] & unvis
	if forcedMask != 0 {
		if bits.OnesCount64(forcedMask) > 1 {
			return
		}
	}

	// 2. Connectivity check across remaining unvisited cells + cur
	if !sc.isConnected(cur, unvis) {
		return
	}

	// 3. Dead-end & forced-neighbor pruning across unvisited cells
	curBit := uint64(1) << uint(cur)
	allowed := unvis | curBit
	shownStart := b.ShownStartCell
	mustStartCount := 0
	var forcedDeg uint64

	for m := unvis; m != 0; m &= m - 1 {
		c := bits.TrailingZeros64(m)
		avail := sc.AdjMask[c] & allowed
		deg := bits.OnesCount64(avail)
		if deg == 0 {
			return
		}
		adjCur := (avail & curBit) != 0
		isNum := b.CellKind[c] == CellNumber

		if !isNum || (shownStart >= 0 && c != shownStart) {
			// Cell cannot be the start endpoint: must have >= 2 available neighbors
			if deg < 2 {
				return
			}
			if deg == 2 && adjCur {
				// Dropping cur would leave this cell with degree 1 in unvis -> must visit now!
				forcedDeg |= uint64(1) << uint(c)
			}
		} else if shownStart < 0 && isNum {
			// Start-free board: at most one number can be the start endpoint (deg == 1 in unvis)
			if deg == 1 {
				if adjCur {
					// Adjacent ONLY to cur: must be visited as the very last cell (v_0)
					if visCount+1 != sc.Walkable {
						return
					}
					forcedDeg |= uint64(1) << uint(c)
				} else {
					mustStartCount++
					if mustStartCount > 1 {
						return
					}
				}
			}
		} else if shownStart >= 0 && c == shownStart {
			if deg == 1 && adjCur && visCount+1 != sc.Walkable {
				return
			}
		}
	}

	if forcedDeg != 0 {
		if bits.OnesCount64(forcedDeg) > 1 {
			return
		}
		if forcedMask != 0 && forcedMask != forcedDeg {
			return
		}
		forcedMask = forcedDeg
	}

	// Build candidate mask of predecessors of cur
	cands := sc.AdjMask[cur] & unvis
	if forcedMask != 0 {
		cands &= forcedMask
	}
	if cands == 0 {
		return
	}

	pos := sc.Walkable - 1 - visCount
	for m := cands; m != 0; m &= m - 1 {
		prev := bits.TrailingZeros64(m)

		// If prev has a chevron, it MUST point to cur
		if sc.ChevTgt[prev] >= 0 && sc.ChevTgt[prev] != cur {
			continue
		}

		if b.CellKind[prev] == CellNumber {
			// Number clue must match exact accumulated emptyRun
			if emptyRun != b.Clues[prev] {
				continue
			}
			if visCount+1 == sc.Walkable {
				if shownStart >= 0 && prev != shownStart {
					continue
				}
				sc.PathBuf[0] = prev
				if sc.Solutions == 0 {
					copy(sc.FirstPath[:sc.Walkable], sc.PathBuf[:sc.Walkable])
				} else if sc.Solutions == 1 {
					copy(sc.SecondPath[:sc.Walkable], sc.PathBuf[:sc.Walkable])
				}
				sc.Solutions++
				if sc.Solutions >= sc.Limit {
					return
				}
				continue
			}
			// Not yet at start cell: cannot visit ShownStartCell prematurely
			if shownStart >= 0 && prev == shownStart {
				continue
			}
			sc.PathBuf[pos] = prev
			sc.dfs(prev, visited|(uint64(1)<<uint(prev)), visCount+1, 0)
		} else {
			// Empty cell cannot be v_0 (path must start at a Number)
			if visCount+1 >= sc.Walkable {
				continue
			}
			if emptyRun+1 > sc.MaxClue {
				continue
			}
			sc.PathBuf[pos] = prev
			sc.dfs(prev, visited|(uint64(1)<<uint(prev)), visCount+1, emptyRun+1)
		}
	}
}

// CountSolutions counts valid solutions up to limit (using zero heap allocations).
// Returns (solutionsFound, nodesVisited, aborted).
func CountSolutions(b *BoardGen, limit, maxNodes int, outFirst *[MaxCells]int, outSecond *[MaxCells]int) (int, int, bool) {
	var sc SolverContext
	if !sc.init(b, limit, maxNodes) {
		return 0, 0, false
	}
	sc.PathBuf[sc.Walkable-1] = b.ExitCell
	sc.dfs(b.ExitCell, uint64(1)<<uint(b.ExitCell), 1, 1)
	if outFirst != nil && sc.Solutions >= 1 {
		copy(outFirst[:sc.Walkable], sc.FirstPath[:sc.Walkable])
	}
	if outSecond != nil && sc.Solutions >= 2 {
		copy(outSecond[:sc.Walkable], sc.SecondPath[:sc.Walkable])
	}
	return sc.Solutions, sc.Nodes, sc.Aborted
}

// pathToEdges converts a directed cell path of length w into an edge boolean mask.
func pathToEdges(cols, rows int, path []int, out *[MaxEdges]bool) {
	for i := 0; i < MaxEdges; i++ {
		out[i] = false
	}
	for i := 0; i+1 < len(path); i++ {
		ei := edgeBetween(cols, rows, path[i], path[i+1])
		if ei >= 0 && ei < MaxEdges {
			out[ei] = true
		}
	}
}

// ComputeNextHint selects a visual-only hint (edge index + HintAddLink/HintRemoveLink).
// Prioritizes removing wrong drawn links first, then the most humanly deducible forced link.
func (e *Engine) ComputeNextHint() (edgeIdx int, action int) {
	nEdges := e.EdgeCount
	if e.Phase == 1 || nEdges == 0 {
		return -1, HintNone
	}

	// 1. Check for any wrong player-drawn link (not in the unique solution)
	wrongErr := -1
	wrongAny := -1
	for ei := 0; ei < nEdges; ei++ {
		if e.Edges[ei].State == EdgePath && !e.SolutionEdges[ei] {
			if e.Edges[ei].ErrorFlag && wrongErr < 0 {
				wrongErr = ei
			}
			if wrongAny < 0 {
				wrongAny = ei
			}
		}
	}
	if wrongErr >= 0 {
		return wrongErr, HintRemoveLink
	}
	if wrongAny >= 0 {
		return wrongAny, HintRemoveLink
	}

	// 2. All drawn links are valid — pick the most human-deducible missing solution link!
	bestEdge := -1
	bestScore := -1
	cols, rows := e.Cols, e.Rows

	// Count open un-crossed available neighbors per cell for corner/forced detection
	var availDeg [MaxCells]int
	for ei := 0; ei < nEdges; ei++ {
		if e.Edges[ei].Kind != EdgeOpen || e.Edges[ei].State == EdgeManualCross || e.Edges[ei].AutoCross {
			continue
		}
		availDeg[e.Edges[ei].CellA]++
		availDeg[e.Edges[ei].CellB]++
	}

	for ei := 0; ei < nEdges; ei++ {
		if !e.SolutionEdges[ei] || e.Edges[ei].State == EdgePath {
			continue
		}
		a, b := e.Edges[ei].CellA, e.Edges[ei].CellB
		// Only hint links the player can immediately draw (anchored to a Number, Exit, or active strand)
		if !e.isAnchoredCell(a) && !e.isAnchoredCell(b) {
			continue
		}
		score := 10

		// Priority 1: Link directly touching ExitCell
		if a == e.ExitCell || b == e.ExitCell {
			score += 90
		}
		// Priority 2: Outgoing link of a One-Way Chevron
		if e.Cells[a].Kind == CellEmpty && e.Cells[a].ChevronDir != DirNone && dirBetween(cols, a, b) == e.Cells[a].ChevronDir {
			score += 80
		}
		if e.Cells[b].Kind == CellEmpty && e.Cells[b].ChevronDir != DirNone && dirBetween(cols, b, a) == e.Cells[b].ChevronDir {
			score += 80
		}
		// Priority 3: Forced corner / degree-2 empty cell
		if (e.Cells[a].Kind == CellEmpty && availDeg[a] <= 2) || (e.Cells[b].Kind == CellEmpty && availDeg[b] <= 2) {
			score += 65
		}
		// Priority 4: Guided Start tile's first step
		if e.ShownStartCell >= 0 && (a == e.ShownStartCell || b == e.ShownStartCell) {
			score += 60
		}
		// Priority 5: Continuing an active strand endpoint (deg == 1)
		if e.Cells[a].Degree == 1 || e.Cells[b].Degree == 1 {
			score += 45
		}
		// Priority 6: Touching a small number clue (1 or 2)
		if e.Cells[a].Kind == CellNumber {
			score += (8 - e.Cells[a].Clue) * 3
		}
		if e.Cells[b].Kind == CellNumber {
			score += (8 - e.Cells[b].Clue) * 3
		}
		// Tie-breaker: closer to Exit or Start along valid geometry
		_ = rows
		if score > bestScore {
			bestScore = score
			bestEdge = ei
		}
	}

	if bestEdge >= 0 {
		return bestEdge, HintAddLink
	}
	return -1, HintNone
}
