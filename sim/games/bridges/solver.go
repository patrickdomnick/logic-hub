package bridges

// Bounded Hashiwokakero solver (generation-time, test-time, and explicit Hint ONLY — never called from renderSync).

type SolveMods struct {
	SkipProp int // prop index treated as absent (-1 = none)
	ForceA   int // when >= 0, corridor ForceA<->ForceB must carry >= 1 bridge
	ForceB   int
}

func NoMods() SolveMods {
	return SolveMods{SkipProp: -1, ForceA: -1, ForceB: -1}
}

const (
	SolveNo      = 0
	SolveYes     = 1
	SolveUnknown = 2
)

type solverState struct {
	nodeCnt   int
	target    [MaxNodes]int
	nodeEdge  [MaxNodes][4]int
	nodeEdgeN [MaxNodes]int

	edgeCnt int
	ea, eb  [MaxEdges]int
	horiz   [MaxEdges]bool
	minC    [MaxEdges]int
	val     [MaxEdges]int
	blocked [MaxEdges]int
	conflN  [MaxEdges]int
	conflL  [MaxEdges][16]int

	conn   [MaxNodes]int
	budget int
	steps  int

	uf [MaxNodes]int

	countMode bool
	solCount  int
	firstSol  [MaxEdges]int
}

var solverScratch solverState

type solverProp struct {
	col, row, kind int
}

func (s *solverState) find(x int) int {
	for s.uf[x] != x {
		s.uf[x] = s.uf[s.uf[x]]
		x = s.uf[x]
	}
	return x
}

func (s *solverState) resetArrays(nodeCnt int) {
	s.nodeCnt = nodeCnt
	s.edgeCnt = 0
	s.solCount = 0
	for i := 0; i < nodeCnt; i++ {
		s.nodeEdgeN[i] = 0
		s.conn[i] = 0
	}
}

func (s *solverState) buildFromGen(res *GenResult, mods SolveMods) bool {
	s.resetArrays(res.NodeCnt)
	var props [MaxProps]solverProp
	pc := 0
	for i := 0; i < res.PropCnt; i++ {
		if i == mods.SkipProp {
			continue
		}
		if pc < MaxProps {
			props[pc] = solverProp{res.Props[i].Col, res.Props[i].Row, res.Props[i].Kind}
			pc++
		}
	}
	propAt := func(c, r int) int {
		for i := 0; i < pc; i++ {
			if props[i].col == c && props[i].row == r {
				return props[i].kind
			}
		}
		return PropNone
	}

	for i := 0; i < res.NodeCnt; i++ {
		s.target[i] = res.Nodes[i].Target
	}

	for i := 0; i < res.NodeCnt; i++ {
		ni := res.Nodes[i]
		bestRight, bestRightCol := -1, 1<<30
		bestDown, bestDownRow := -1, 1<<30
		for j := 0; j < res.NodeCnt; j++ {
			if i == j {
				continue
			}
			nj := res.Nodes[j]
			if nj.Row == ni.Row && nj.Col > ni.Col && nj.Col < bestRightCol {
				bestRightCol, bestRight = nj.Col, j
			}
			if nj.Col == ni.Col && nj.Row > ni.Row && nj.Row < bestDownRow {
				bestDownRow, bestDown = nj.Row, j
			}
		}
		if bestRight >= 0 {
			blocked := false
			for c := ni.Col + 1; c < bestRightCol; c++ {
				if propAt(c, ni.Row) == PropRoadblock {
					blocked = true
					break
				}
			}
			if !blocked && !s.addEdge(i, bestRight, true) {
				return false
			}
		}
		if bestDown >= 0 {
			blocked := false
			for r := ni.Row + 1; r < bestDownRow; r++ {
				if propAt(ni.Col, r) == PropRoadblock {
					blocked = true
					break
				}
			}
			if !blocked && !s.addEdge(i, bestDown, false) {
				return false
			}
		}
	}

	s.initConflicts(mods, func(col, row int) int {
		return propAt(col, row)
	}, func(i int) (int, int) {
		return res.Nodes[i].Col, res.Nodes[i].Row
	})
	return true
}

func (s *solverState) initConflicts(mods SolveMods, propAt func(int, int) int, nodeCoords func(int) (int, int)) {
	for a := 0; a < s.edgeCnt; a++ {
		s.conflN[a] = 0
	}
	for a := 0; a < s.edgeCnt; a++ {
		if !s.horiz[a] {
			continue
		}
		ac, ar := nodeCoords(s.ea[a])
		bc, _ := nodeCoords(s.eb[a])
		cMin, cMax := ac, bc
		if cMin > cMax {
			cMin, cMax = cMax, cMin
		}
		for b := 0; b < s.edgeCnt; b++ {
			if s.horiz[b] {
				continue
			}
			oc, or0 := nodeCoords(s.ea[b])
			_, or1 := nodeCoords(s.eb[b])
			rMin, rMax := or0, or1
			if rMin > rMax {
				rMin, rMax = rMax, rMin
			}
			if oc > cMin && oc < cMax && ar > rMin && ar < rMax {
				if propAt(oc, ar) == PropOverpass {
					continue
				}
				if s.conflN[a] < 16 {
					s.conflL[a][s.conflN[a]] = b
					s.conflN[a]++
				}
				if s.conflN[b] < 16 {
					s.conflL[b][s.conflN[b]] = a
					s.conflN[b]++
				}
			}
		}
	}

	for e := 0; e < s.edgeCnt; e++ {
		s.val[e] = -1
		s.blocked[e] = 0
		s.minC[e] = 0
		if mods.ForceA >= 0 && ((s.ea[e] == mods.ForceA && s.eb[e] == mods.ForceB) || (s.ea[e] == mods.ForceB && s.eb[e] == mods.ForceA)) {
			s.minC[e] = 1
		}
	}
}

func (s *solverState) addEdge(a, b int, horiz bool) bool {
	if s.edgeCnt >= MaxEdges || s.nodeEdgeN[a] >= 4 || s.nodeEdgeN[b] >= 4 {
		return false
	}
	e := s.edgeCnt
	s.ea[e], s.eb[e], s.horiz[e] = a, b, horiz
	s.nodeEdge[a][s.nodeEdgeN[a]] = e
	s.nodeEdgeN[a]++
	s.nodeEdge[b][s.nodeEdgeN[b]] = e
	s.nodeEdgeN[b]++
	s.edgeCnt++
	return true
}

func (s *solverState) nodeOK(n int) bool {
	assigned := s.conn[n]
	if assigned > s.target[n] {
		return false
	}
	avail := 0
	for k := 0; k < s.nodeEdgeN[n]; k++ {
		e := s.nodeEdge[n][k]
		if s.val[e] < 0 && s.blocked[e] == 0 {
			avail += 2
		}
	}
	return assigned+avail >= s.target[n]
}

func (s *solverState) connectivityOK() bool {
	for i := 0; i < s.nodeCnt; i++ {
		s.uf[i] = i
	}
	for e := 0; e < s.edgeCnt; e++ {
		if s.val[e] > 0 || (s.val[e] < 0 && s.blocked[e] == 0) {
			ra, rb := s.find(s.ea[e]), s.find(s.eb[e])
			if ra != rb {
				s.uf[ra] = rb
			}
		}
	}
	root := s.find(0)
	for i := 1; i < s.nodeCnt; i++ {
		if s.find(i) != root {
			return false
		}
	}

	// Prune sealed saturated sub-networks smaller than the full graph.
	for i := 0; i < s.nodeCnt; i++ {
		s.uf[i] = i
	}
	for e := 0; e < s.edgeCnt; e++ {
		if s.val[e] > 0 {
			ra, rb := s.find(s.ea[e]), s.find(s.eb[e])
			if ra != rb {
				s.uf[ra] = rb
			}
		}
	}
	var open [MaxNodes]bool
	for i := 0; i < s.nodeCnt; i++ {
		if s.conn[i] != s.target[i] {
			open[s.find(i)] = true
		}
	}
	comps := 0
	hasSealed := false
	for i := 0; i < s.nodeCnt; i++ {
		if s.find(i) == i {
			comps++
			if !open[i] {
				hasSealed = true
			}
		}
	}
	if hasSealed && comps > 1 {
		return false
	}
	return true
}

func (s *solverState) fullyConnected() bool {
	for i := 0; i < s.nodeCnt; i++ {
		s.uf[i] = i
	}
	for e := 0; e < s.edgeCnt; e++ {
		if s.val[e] > 0 {
			ra, rb := s.find(s.ea[e]), s.find(s.eb[e])
			if ra != rb {
				s.uf[ra] = rb
			}
		}
	}
	root := s.find(0)
	for i := 1; i < s.nodeCnt; i++ {
		if s.find(i) != root {
			return false
		}
	}
	return true
}

func (s *solverState) assign(e, v int) bool {
	s.val[e] = v
	s.conn[s.ea[e]] += v
	s.conn[s.eb[e]] += v
	if v > 0 {
		for k := 0; k < s.conflN[e]; k++ {
			s.blocked[s.conflL[e][k]]++
		}
	}
	ok := s.nodeOK(s.ea[e]) && s.nodeOK(s.eb[e])
	if ok && v > 0 {
		for k := 0; k < s.conflN[e] && ok; k++ {
			c := s.conflL[e][k]
			ok = s.nodeOK(s.ea[c]) && s.nodeOK(s.eb[c])
		}
	}
	return ok
}

func (s *solverState) unassign(e, v int) {
	s.val[e] = -1
	s.conn[s.ea[e]] -= v
	s.conn[s.eb[e]] -= v
	if v > 0 {
		for k := 0; k < s.conflN[e]; k++ {
			s.blocked[s.conflL[e][k]]--
		}
	}
}

func (s *solverState) pickEdge() int {
	for e := 0; e < s.edgeCnt; e++ {
		if s.val[e] < 0 && (s.blocked[e] > 0 || s.minC[e] > 0) {
			return e
		}
	}
	best, bestSlack := -1, 1<<30
	for n := 0; n < s.nodeCnt; n++ {
		avail := 0
		und := -1
		for k := 0; k < s.nodeEdgeN[n]; k++ {
			e := s.nodeEdge[n][k]
			if s.val[e] < 0 {
				if und < 0 {
					und = e
				}
				if s.blocked[e] == 0 {
					avail += 2
				}
			}
		}
		if und < 0 {
			continue
		}
		need := s.target[n] - s.conn[n]
		slack := avail - need
		if need == 0 {
			slack = -1
		}
		if slack < bestSlack {
			bestSlack, best = slack, und
		}
	}
	if best < 0 {
		for e := 0; e < s.edgeCnt; e++ {
			if s.val[e] < 0 {
				return e
			}
		}
	}
	return best
}

func (s *solverState) dfs() int {
	s.steps++
	if s.steps > s.budget {
		return SolveUnknown
	}
	if !s.connectivityOK() {
		return SolveNo
	}
	e := s.pickEdge()
	if e < 0 {
		for n := 0; n < s.nodeCnt; n++ {
			if s.conn[n] != s.target[n] {
				return SolveNo
			}
		}
		if !s.fullyConnected() {
			return SolveNo
		}
		if s.countMode {
			if s.solCount == 0 {
				for i := 0; i < s.edgeCnt; i++ {
					s.firstSol[i] = s.val[i]
				}
			}
			s.solCount++
			if s.solCount >= 2 {
				return SolveYes
			}
			return SolveNo
		}
		for i := 0; i < s.edgeCnt; i++ {
			s.firstSol[i] = s.val[i]
		}
		return SolveYes
	}

	unknown := false
	for v := 2; v >= s.minC[e]; v-- {
		if v > 0 && s.blocked[e] != 0 {
			continue
		}
		if s.assign(e, v) {
			r := s.dfs()
			if r == SolveYes {
				s.unassign(e, v)
				return SolveYes
			}
			if r == SolveUnknown {
				unknown = true
			}
		}
		s.unassign(e, v)
		if unknown && s.steps > s.budget {
			return SolveUnknown
		}
	}
	if unknown {
		return SolveUnknown
	}
	return SolveNo
}

// SolveHashi returns SolveYes / SolveNo / SolveUnknown for res under mods.
func SolveHashi(res *GenResult, mods SolveMods, budget int) int {
	s := &solverScratch
	s.countMode = false
	if !s.buildFromGen(res, mods) || s.nodeCnt == 0 {
		return SolveNo
	}
	s.budget = budget
	s.steps = 0
	if mods.ForceA >= 0 {
		found := false
		for e := 0; e < s.edgeCnt; e++ {
			if s.minC[e] > 0 {
				found = true
				break
			}
		}
		if !found {
			return SolveNo
		}
	}
	for n := 0; n < s.nodeCnt; n++ {
		if !s.nodeOK(n) {
			return SolveNo
		}
	}
	return s.dfs()
}

// CountSolutions counts up to 2 valid solutions and returns (count, steps, complete).
func CountSolutions(res *GenResult, budget int) (count int, steps int, complete bool) {
	s := &solverScratch
	s.countMode = true
	if !s.buildFromGen(res, NoMods()) || s.nodeCnt == 0 {
		return 0, 0, true
	}
	s.budget = budget
	s.steps = 0
	for n := 0; n < s.nodeCnt; n++ {
		if !s.nodeOK(n) {
			return 0, s.steps, true
		}
	}
	resCode := s.dfs()
	s.countMode = false
	if resCode == SolveUnknown {
		return s.solCount, s.steps, false
	}
	return s.solCount, s.steps, true
}

// SolveFromPartial solves the live engine board respecting fixedMin[i] <= sol[i].
func SolveFromPartial(e *Engine, fixedMin *[MaxEdges]int, budget int) (bool, [MaxEdges]int) {
	var sol [MaxEdges]int
	s := &solverScratch
	s.countMode = false
	s.resetArrays(e.NodeCount)
	if s.nodeCnt == 0 {
		return false, sol
	}
	for i := 0; i < e.NodeCount; i++ {
		s.target[i] = e.Nodes[i].Target
	}
	for i := 0; i < e.EdgeCount; i++ {
		ed := e.Edges[i]
		if !s.addEdge(ed.A, ed.B, ed.IsHorizontal) {
			return false, sol
		}
	}
	s.initConflicts(NoMods(), func(col, row int) int {
		return e.propKindAt(col, row)
	}, func(i int) (int, int) {
		return e.Nodes[i].Col, e.Nodes[i].Row
	})
	for i := 0; i < e.EdgeCount; i++ {
		s.minC[i] = fixedMin[i]
		if fixedMin[i] == 2 {
			if !s.assign(i, 2) {
				return false, sol
			}
		}
	}
	for n := 0; n < s.nodeCnt; n++ {
		if !s.nodeOK(n) {
			return false, sol
		}
	}
	s.budget = budget
	s.steps = 0
	if s.dfs() == SolveYes {
		sol = s.firstSol
		return true, sol
	}
	return false, sol
}
