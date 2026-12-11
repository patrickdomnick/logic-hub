package bridges

import "logic-hub/sim/core"

func (e *Engine) findNodeAtCell(col, row int) int {
	for i := 0; i < e.NodeCount; i++ {
		if e.Nodes[i].Col == col && e.Nodes[i].Row == row {
			return i
		}
	}
	return -1
}

func (e *Engine) propKindAt(col, row int) int {
	for i := 0; i < e.PropCount; i++ {
		if e.Props[i].Col == col && e.Props[i].Row == row {
			return e.Props[i].Kind
		}
	}
	return PropNone
}

func (e *Engine) buildCandidateEdges() {
	e.EdgeCount = 0
	for i := 0; i < MaxEdges; i++ {
		e.Edges[i] = EdgeState{}
	}
	for i := 0; i < e.NodeCount; i++ {
		ni := e.Nodes[i]
		bestRight, bestRightCol := -1, 1<<30
		bestDown, bestDownRow := -1, 1<<30
		for j := 0; j < e.NodeCount; j++ {
			if i == j {
				continue
			}
			nj := e.Nodes[j]
			if nj.Row == ni.Row && nj.Col > ni.Col && nj.Col < bestRightCol {
				bestRightCol, bestRight = nj.Col, j
			}
			if nj.Col == ni.Col && nj.Row > ni.Row && nj.Row < bestDownRow {
				bestDownRow, bestDown = nj.Row, j
			}
		}

		if bestRight >= 0 && e.EdgeCount < MaxEdges {
			blocked := false
			hasPass := false
			for c := ni.Col + 1; c < bestRightCol; c++ {
				pk := e.propKindAt(c, ni.Row)
				if pk == PropRoadblock {
					blocked = true
					break
				}
				if pk == PropOverpass {
					hasPass = true
				}
			}
			if !blocked {
				e.Edges[e.EdgeCount] = EdgeState{
					A:            i,
					B:            bestRight,
					IsHorizontal: true,
					HasOverpass:  hasPass,
				}
				e.EdgeCount++
			}
		}

		if bestDown >= 0 && e.EdgeCount < MaxEdges {
			blocked := false
			hasPass := false
			for r := ni.Row + 1; r < bestDownRow; r++ {
				pk := e.propKindAt(ni.Col, r)
				if pk == PropRoadblock {
					blocked = true
					break
				}
				if pk == PropOverpass {
					hasPass = true
				}
			}
			if !blocked {
				e.Edges[e.EdgeCount] = EdgeState{
					A:            i,
					B:            bestDown,
					IsHorizontal: false,
					HasOverpass:  hasPass,
				}
				e.EdgeCount++
			}
		}
	}
}

func (e *Engine) FindEdge(a, b int) int {
	if a < 0 || b < 0 || a >= e.NodeCount || b >= e.NodeCount || a == b {
		return -1
	}
	for i := 0; i < e.EdgeCount; i++ {
		ed := e.Edges[i]
		if (ed.A == a && ed.B == b) || (ed.A == b && ed.B == a) {
			return i
		}
	}
	return -1
}

func (e *Engine) findCrossingEdge(edgeIdx int) int {
	ed := e.Edges[edgeIdx]
	na, nb := e.Nodes[ed.A], e.Nodes[ed.B]
	for i := 0; i < e.EdgeCount; i++ {
		if i == edgeIdx || e.Edges[i].Count == 0 {
			continue
		}
		other := e.Edges[i]
		if other.IsHorizontal == ed.IsHorizontal {
			continue
		}
		oa, ob := e.Nodes[other.A], e.Nodes[other.B]
		if ed.IsHorizontal {
			cMin, cMax := na.Col, nb.Col
			if cMin > cMax {
				cMin, cMax = cMax, cMin
			}
			rMin, rMax := oa.Row, ob.Row
			if rMin > rMax {
				rMin, rMax = rMax, rMin
			}
			if oa.Col > cMin && oa.Col < cMax && na.Row > rMin && na.Row < rMax {
				if e.propKindAt(oa.Col, na.Row) == PropOverpass {
					continue
				}
				return i
			}
		} else {
			rMin, rMax := na.Row, nb.Row
			if rMin > rMax {
				rMin, rMax = rMax, rMin
			}
			cMin, cMax := oa.Col, ob.Col
			if cMin > cMax {
				cMin, cMax = cMax, cMin
			}
			if na.Col > cMin && na.Col < cMax && oa.Row > rMin && oa.Row < rMax {
				if e.propKindAt(na.Col, oa.Row) == PropOverpass {
					continue
				}
				return i
			}
		}
	}
	return -1
}

func (e *Engine) nodeCanAdd(idx int) bool {
	return e.Nodes[idx].Connected < e.Nodes[idx].Target
}

func (e *Engine) nodeSatisfied(idx int) bool {
	return e.Nodes[idx].Connected == e.Nodes[idx].Target
}

func (e *Engine) recomputeGraph(emitEvents bool) {
	var prevSat [MaxNodes]bool
	for i := 0; i < e.NodeCount; i++ {
		prevSat[i] = e.nodeSatisfied(i)
		e.Nodes[i].Connected = 0
		e.Nodes[i].Isolated = false
	}
	for i := 0; i < e.PropCount; i++ {
		e.Props[i].HasH = false
		e.Props[i].HasV = false
	}

	e.ActiveEdges = 0
	for i := 0; i < e.EdgeCount; i++ {
		ed := e.Edges[i]
		c := ed.Count
		if c > 0 {
			e.Nodes[ed.A].Connected += c
			e.Nodes[ed.B].Connected += c
			e.ActiveEdges += c

			if ed.HasOverpass {
				na, nb := e.Nodes[ed.A], e.Nodes[ed.B]
				for pi := 0; pi < e.PropCount; pi++ {
					pr := &e.Props[pi]
					if pr.Kind != PropOverpass {
						continue
					}
					if ed.IsHorizontal && pr.Row == na.Row && pr.Col > na.Col && pr.Col < nb.Col {
						pr.HasH = true
					} else if !ed.IsHorizontal && pr.Col == na.Col && pr.Row > na.Row && pr.Row < nb.Row {
						pr.HasV = true
					}
				}
			}
		}
	}

	e.SatisfiedCount = 0
	for i := 0; i < e.NodeCount; i++ {
		if e.nodeSatisfied(i) {
			e.SatisfiedCount++
			if emitEvents && !prevSat[i] {
				e.Nodes[i].PulseTimer = 0.55
				e.SatisfyEvents++
			}
		}
	}

	for i := 0; i < e.NodeCount; i++ {
		e.bfsVisited[i] = false
	}
	e.ComponentCount = 0
	sealedIsolatedFound := false

	for start := 0; start < e.NodeCount; start++ {
		if e.bfsVisited[start] {
			continue
		}
		e.ComponentCount++
		head, tail := 0, 0
		e.bfsQueue[tail] = start
		tail++
		e.bfsVisited[start] = true

		compLen := 0
		allSealed := true
		for head < tail {
			u := e.bfsQueue[head]
			head++
			e.compNodes[compLen] = u
			compLen++
			if e.Nodes[u].Connected != e.Nodes[u].Target {
				allSealed = false
			}
			for ei := 0; ei < e.EdgeCount; ei++ {
				ed := e.Edges[ei]
				if ed.Count == 0 {
					continue
				}
				v := -1
				if ed.A == u {
					v = ed.B
				} else if ed.B == u {
					v = ed.A
				}
				if v >= 0 && !e.bfsVisited[v] {
					e.bfsVisited[v] = true
					e.bfsQueue[tail] = v
					tail++
				}
			}
		}

		if allSealed && compLen >= 2 && compLen < e.NodeCount {
			sealedIsolatedFound = true
			for k := 0; k < compLen; k++ {
				e.Nodes[e.compNodes[k]].Isolated = true
			}
		}
	}

	if e.NodeCount > 0 && e.SatisfiedCount == e.NodeCount && e.ComponentCount == 1 {
		if e.Phase != core.PhaseComplete {
			e.Phase = core.PhaseComplete
			e.VictoryT = 0
			e.AlertKind = AlertNone
			e.AlertTimer = 0
			e.SelectedNode = -1
			e.HoveredNode = -1
			e.HoveredEdge = -1
			e.HintEdge = -1
			e.HintAction = HintNone
			e.HintPulseTimer = 0
			e.CompleteEvents++
		}
	} else if e.SatisfiedCount == e.NodeCount && e.ComponentCount > 1 {
		e.AlertKind = AlertDisconnected
		e.AlertTimer = 2.5
	} else if sealedIsolatedFound && e.AlertTimer <= 0 {
		e.AlertKind = AlertDisconnected
		e.AlertTimer = 1.4
	} else if !sealedIsolatedFound && e.AlertKind == AlertDisconnected {
		e.AlertKind = AlertNone
		e.AlertTimer = 0
	}
}
