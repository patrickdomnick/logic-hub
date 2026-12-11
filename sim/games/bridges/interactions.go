package bridges

import (
	"math"

	"logic-hub/sim/core"
)

func (e *Engine) clearHint() {
	e.HintEdge = -1
	e.HintAction = HintNone
	e.HintPulseTimer = 0
}

func (e *Engine) CycleEdgeByNodes(nodeA, nodeB int) bool {
	idx := e.FindEdge(nodeA, nodeB)
	if idx < 0 {
		return false
	}
	return e.CycleEdge(idx)
}

// CycleEdge enforces crossing & capacity guardrails and cycles 0 -> 1 -> 2 -> 0.
func (e *Engine) CycleEdge(edgeIdx int) bool {
	if e.Phase == core.PhaseComplete || edgeIdx < 0 || edgeIdx >= e.EdgeCount {
		return false
	}

	ed := &e.Edges[edgeIdx]
	a := ed.A
	b := ed.B
	prev := ed.Count

	var next int
	switch prev {
	case 0:
		if blocker := e.findCrossingEdge(edgeIdx); blocker >= 0 {
			e.Edges[blocker].FlashTimer = 0.72
			e.Nodes[a].ErrorTimer = 0.45
			e.Nodes[b].ErrorTimer = 0.45
			e.AlertKind = AlertCrossing
			e.AlertTimer = 0.90
			e.BlockedEvents++
			e.Settled = false
			e.syncBuffers()
			return false
		}
		fullA := !e.nodeCanAdd(a)
		fullB := !e.nodeCanAdd(b)
		if fullA || fullB {
			if fullA {
				e.Nodes[a].ErrorTimer = 0.55
			}
			if fullB {
				e.Nodes[b].ErrorTimer = 0.55
			}
			e.AlertKind = AlertCapacity
			e.AlertTimer = 0.90
			e.BlockedEvents++
			e.Settled = false
			e.syncBuffers()
			return false
		}
		next = 1
	case 1:
		if e.nodeCanAdd(a) && e.nodeCanAdd(b) {
			next = 2
		} else {
			next = 0
		}
	default:
		next = 0
	}

	ed.Count = next
	if next == 1 {
		ed.AnimProgress = 0.08
		e.PrimaryEvents++
	} else if next == 2 {
		ed.AnimProgress = 0.35
		e.SecondaryEvents++
	} else {
		ed.AnimProgress = 0.0
		e.RemoveEvents++
	}

	e.clearHint()
	e.pushUndo(edgeIdx, prev, next)
	e.SelectedNode = -1

	e.recomputeGraph(true)
	e.Settled = !e.isAnimating()
	e.syncBuffers()
	return true
}

// DecrementEdge removes 1 bridge (2 -> 1 -> 0) for instant desktop right-click ergonomics.
func (e *Engine) DecrementEdge(edgeIdx int) bool {
	if e.Phase == core.PhaseComplete || edgeIdx < 0 || edgeIdx >= e.EdgeCount {
		return false
	}
	ed := &e.Edges[edgeIdx]
	if ed.Count <= 0 {
		return false
	}
	prev := ed.Count
	next := prev - 1
	ed.Count = next
	if next == 0 {
		ed.AnimProgress = 0.0
	}
	e.RemoveEvents++
	e.clearHint()
	e.pushUndo(edgeIdx, prev, next)
	e.SelectedNode = -1
	e.recomputeGraph(true)
	e.Settled = !e.isAnimating()
	e.syncBuffers()
	return true
}

func (e *Engine) pushUndo(edgeIdx, prev, next int) {
	if e.UndoCount >= MaxUndo {
		for i := 1; i < MaxUndo; i++ {
			e.UndoStack[i-1] = e.UndoStack[i]
		}
		e.UndoCount = MaxUndo - 1
	}
	e.UndoStack[e.UndoCount] = UndoEntry{
		EdgeIdx:   edgeIdx,
		PrevCount: prev,
		NewCount:  next,
	}
	e.UndoCount++
}

// Undo reverts the last bridge change without decrementing HintCount.
func (e *Engine) Undo() bool {
	if e.UndoCount <= 0 {
		return false
	}
	if e.Phase == core.PhaseComplete {
		e.Phase = core.PhasePlaying
		e.VictoryT = 0
	}
	e.UndoCount--
	entry := e.UndoStack[e.UndoCount]
	e.Edges[entry.EdgeIdx].Count = entry.PrevCount
	if entry.PrevCount > 0 {
		e.Edges[entry.EdgeIdx].AnimProgress = 1.0
	} else {
		e.Edges[entry.EdgeIdx].AnimProgress = 0.0
	}
	e.UndoEvents++
	e.clearHint()
	e.SelectedNode = -1
	e.recomputeGraph(false)
	e.Settled = !e.isAnimating()
	e.syncBuffers()
	return true
}

// RestoreEdge restores an active-run edge count silently without audio events.
func (e *Engine) RestoreEdge(edgeIdx, count int) {
	if edgeIdx < 0 || edgeIdx >= e.EdgeCount {
		return
	}
	if count < 0 {
		count = 0
	}
	if count > 2 {
		count = 2
	}
	e.Edges[edgeIdx].Count = count
	if count > 0 {
		e.Edges[edgeIdx].AnimProgress = 1.0
	} else {
		e.Edges[edgeIdx].AnimProgress = 0.0
	}
}

// FinishRestore finalizes restored board state & HintCount silently for zero-tap resume.
func (e *Engine) FinishRestore(hintCount int) {
	if hintCount < 0 {
		hintCount = 0
	}
	e.HintCount = hintCount
	e.UndoCount = 0
	e.SelectedNode = -1
	e.clearHint()
	e.recomputeGraph(false)
	e.Settled = !e.isAnimating()
	e.syncBuffers()
}

func (e *Engine) TapNode(idx int) bool {
	if e.Phase == core.PhaseComplete || idx < 0 || idx >= e.NodeCount {
		return false
	}
	if e.SelectedNode < 0 {
		e.SelectedNode = idx
		e.syncBuffers()
		return true
	}
	if e.SelectedNode == idx {
		e.SelectedNode = -1
		e.syncBuffers()
		return true
	}
	if edgeIdx := e.FindEdge(e.SelectedNode, idx); edgeIdx >= 0 {
		return e.CycleEdge(edgeIdx)
	}
	e.SelectedNode = idx
	e.syncBuffers()
	return true
}

// TapWorld handles tapping a station, active bridge, or valid empty orthogonal corridor.
func (e *Engine) TapWorld(wx, wz float32, allowEmptyCorridor bool) bool {
	if e.Phase == core.PhaseComplete {
		return false
	}
	if nodeIdx := e.findNodeNear(wx, wz, e.CellSize*0.48); nodeIdx >= 0 {
		return e.TapNode(nodeIdx)
	}
	if edgeIdx := e.findEdgeNear(wx, wz, e.CellSize*0.30, true); edgeIdx >= 0 {
		e.SelectedNode = -1
		return e.CycleEdge(edgeIdx)
	}
	if allowEmptyCorridor {
		if edgeIdx := e.findEdgeNear(wx, wz, e.CellSize*0.28, false); edgeIdx >= 0 {
			e.SelectedNode = -1
			return e.CycleEdge(edgeIdx)
		}
	}
	if e.SelectedNode >= 0 {
		e.SelectedNode = -1
		e.syncBuffers()
	}
	return false
}

// RightClickWorld lets desktop players decrement/clear an active bridge directly.
func (e *Engine) RightClickWorld(wx, wz float32) bool {
	if e.Phase == core.PhaseComplete {
		return false
	}
	if edgeIdx := e.findEdgeNear(wx, wz, e.CellSize*0.34, true); edgeIdx >= 0 {
		return e.DecrementEdge(edgeIdx)
	}
	if e.SelectedNode >= 0 {
		e.SelectedNode = -1
		e.syncBuffers()
	}
	return false
}

// HoverWorld updates desktop hover state without waking settled idle loops unless target changes.
// Returns (interactive, changed).
func (e *Engine) HoverWorld(wx, wz float32) (int, bool) {
	if e.Phase == core.PhaseComplete {
		changed := e.HoveredNode != -1 || e.HoveredEdge != -1
		if changed {
			e.HoveredNode = -1
			e.HoveredEdge = -1
			e.syncBuffers()
		}
		return 0, changed
	}
	prevN, prevE := e.HoveredNode, e.HoveredEdge
	e.HoveredNode = -1
	e.HoveredEdge = -1

	if nodeIdx := e.findNodeNear(wx, wz, e.CellSize*0.46); nodeIdx >= 0 {
		e.HoveredNode = nodeIdx
	} else if edgeIdx := e.findEdgeNear(wx, wz, e.CellSize*0.30, true); edgeIdx >= 0 {
		e.HoveredEdge = edgeIdx
	} else if edgeIdx := e.findEdgeNear(wx, wz, e.CellSize*0.26, false); edgeIdx >= 0 {
		e.HoveredEdge = edgeIdx
	}

	changed := e.HoveredNode != prevN || e.HoveredEdge != prevE
	if changed {
		e.syncBuffers()
	}
	if e.HoveredNode >= 0 || e.HoveredEdge >= 0 {
		return 1, changed
	}
	return 0, changed
}

func (e *Engine) BeginDrag(wx, wz float32) int {
	if e.Phase == core.PhaseComplete {
		return -1
	}
	nodeIdx := e.findNodeNear(wx, wz, e.CellSize*0.48)
	if nodeIdx < 0 {
		e.DragActive = false
		e.DragFromNode = -1
		return -1
	}
	e.DragActive = true
	e.DragFromNode = nodeIdx
	e.DragWorldX = wx
	e.DragWorldZ = wz
	e.DragTargetIdx = -1
	e.DragValid = false
	e.Settled = false
	e.syncBuffers()
	return nodeIdx
}

func (e *Engine) UpdateDrag(wx, wz float32) int {
	if !e.DragActive || e.DragFromNode < 0 {
		return -1
	}
	e.DragWorldX = wx
	e.DragWorldZ = wz
	from := e.Nodes[e.DragFromNode]
	dx := wx - from.WorldX
	dz := wz - from.WorldZ
	dist := float32(math.Sqrt(float64(dx*dx + dz*dz)))
	thresh := e.CellSize * 0.28

	e.DragTargetIdx = -1
	e.DragValid = false
	if dist >= thresh {
		var dirCol, dirRow int
		if math.Abs(float64(dx)) >= math.Abs(float64(dz)) {
			if dx > 0 {
				dirCol = 1
			} else {
				dirCol = -1
			}
		} else {
			if dz > 0 {
				dirRow = 1
			} else {
				dirRow = -1
			}
		}
		target := e.findNeighborInDir(e.DragFromNode, dirCol, dirRow)
		if target >= 0 {
			e.DragTargetIdx = target
			edgeIdx := e.FindEdge(e.DragFromNode, target)
			if edgeIdx >= 0 {
				ed := e.Edges[edgeIdx]
				if ed.Count > 0 {
					e.DragValid = true
				} else {
					crossed := e.findCrossingEdge(edgeIdx) >= 0
					full := !e.nodeCanAdd(e.DragFromNode) || !e.nodeCanAdd(target)
					e.DragValid = !crossed && !full
				}
			}
		}
	}
	e.syncBuffers()
	return e.DragTargetIdx
}

func (e *Engine) EndDrag(wx, wz float32) bool {
	if !e.DragActive || e.DragFromNode < 0 {
		return e.TapWorld(wx, wz, true)
	}
	fromIdx := e.DragFromNode
	e.UpdateDrag(wx, wz)
	targetIdx := e.DragTargetIdx

	from := e.Nodes[fromIdx]
	dx := wx - from.WorldX
	dz := wz - from.WorldZ
	dist := float32(math.Sqrt(float64(dx*dx + dz*dz)))

	e.DragActive = false
	e.DragFromNode = -1
	e.DragTargetIdx = -1
	e.DragValid = false

	if dist >= e.CellSize*0.28 {
		if targetIdx >= 0 {
			return e.CycleEdgeByNodes(fromIdx, targetIdx)
		}
		e.Settled = !e.isAnimating()
		e.syncBuffers()
		return false
	}

	e.Settled = !e.isAnimating()
	return e.TapNode(fromIdx)
}

func (e *Engine) findNodeNear(wx, wz, radius float32) int {
	best := -1
	bestD2 := radius * radius
	for i := 0; i < e.NodeCount; i++ {
		dx := wx - e.Nodes[i].WorldX
		dz := wz - e.Nodes[i].WorldZ
		d2 := dx*dx + dz*dz
		if d2 <= bestD2 {
			bestD2 = d2
			best = i
		}
	}
	return best
}

func (e *Engine) findEdgeNear(wx, wz, radius float32, activeOnly bool) int {
	best := -1
	bestD2 := radius * radius
	margin := e.CellSize * 0.36

	for i := 0; i < e.EdgeCount; i++ {
		ed := e.Edges[i]
		if activeOnly && ed.Count == 0 {
			continue
		}
		if !activeOnly && ed.Count > 0 {
			continue
		}
		na := e.Nodes[ed.A]
		nb := e.Nodes[ed.B]
		var d2 float32
		if ed.IsHorizontal {
			minX, maxX := na.WorldX, nb.WorldX
			if minX > maxX {
				minX, maxX = maxX, minX
			}
			if wx < minX+margin || wx > maxX-margin {
				continue
			}
			dz := wz - na.WorldZ
			d2 = dz * dz
		} else {
			minZ, maxZ := na.WorldZ, nb.WorldZ
			if minZ > maxZ {
				minZ, maxZ = maxZ, minZ
			}
			if wz < minZ+margin || wz > maxZ-margin {
				continue
			}
			dx := wx - na.WorldX
			d2 = dx * dx
		}
		if d2 <= bestD2 {
			bestD2 = d2
			best = i
		}
	}
	return best
}

func (e *Engine) findNeighborInDir(nodeIdx, dirCol, dirRow int) int {
	n := e.Nodes[nodeIdx]
	for i := 0; i < e.EdgeCount; i++ {
		ed := e.Edges[i]
		other := -1
		if ed.A == nodeIdx {
			other = ed.B
		} else if ed.B == nodeIdx {
			other = ed.A
		}
		if other < 0 {
			continue
		}
		o := e.Nodes[other]
		if dirCol > 0 && o.Row == n.Row && o.Col > n.Col {
			return other
		}
		if dirCol < 0 && o.Row == n.Row && o.Col < n.Col {
			return other
		}
		if dirRow > 0 && o.Col == n.Col && o.Row > n.Row {
			return other
		}
		if dirRow < 0 && o.Col == n.Col && o.Row < n.Row {
			return other
		}
	}
	return -1
}
