package trails

import (
	"math"

	"logic-hub/sim/core"
)

func (e *Engine) cellAtWorld(wx, wz float32) int {
	if e.GridN <= 0 || e.CellSize <= 0 {
		return -1
	}
	localX := (wx + e.BoardHalfW) / e.CellSize
	localZ := (wz - e.BoardOffZ + e.BoardHalfH) / e.CellSize
	if localX < 0 || localZ < 0 || localX >= float32(e.GridN) || localZ >= float32(e.GridN) {
		return -1
	}
	c := int(localX)
	r := int(localZ)
	if c < 0 || c >= e.GridN || r < 0 || r >= e.GridN {
		return -1
	}
	return r*e.GridN + c
}

func (e *Engine) vertAtWorld(wx, wz, maxDist float32) int {
	if e.GridN <= 0 || e.CellSize <= 0 {
		return -1
	}
	vTotal := vertCountFor(e.GridN)
	best := -1
	bestD2 := maxDist * maxDist
	for v := 0; v < vTotal; v++ {
		dx := wx - e.Verts[v].WorldX
		dz := wz - e.Verts[v].WorldZ
		d2 := dx*dx + dz*dz
		if d2 <= bestD2 {
			bestD2 = d2
			best = v
		}
	}
	return best
}

func (e *Engine) edgeIncidentAligned(vertIdx int, dx, dz float32) int {
	if vertIdx < 0 || vertIdx >= vertCountFor(e.GridN) {
		return -1
	}
	lenSq := dx*dx + dz*dz
	if lenSq < 1e-6 {
		return -1
	}
	invLen := float32(1.0 / math.Sqrt(float64(lenSq)))
	ux, uz := dx*invLen, dz*invLen
	vt := e.Verts[vertIdx]
	eTotal := edgeCountFor(e.GridN)
	best := -1
	bestDot := float32(0.55)
	for i := 0; i < eTotal; i++ {
		ed := e.Edges[i]
		if ed.Kind != EdgeNormal {
			continue
		}
		if ed.VertA != vertIdx && ed.VertB != vertIdx {
			continue
		}
		ex := ed.MidX - vt.WorldX
		ez := ed.MidZ - vt.WorldZ
		eLenSq := ex*ex + ez*ez
		if eLenSq < 1e-6 {
			continue
		}
		eInv := float32(1.0 / math.Sqrt(float64(eLenSq)))
		dot := ux*(ex*eInv) + uz*(ez*eInv)
		if dot > bestDot {
			bestDot = dot
			best = i
		}
	}
	return best
}

func (e *Engine) edgeAtWorld(wx, wz float32) int {
	if e.GridN <= 0 || e.CellSize <= 0 {
		return -1
	}
	cs := e.CellSize
	perpLim := cs * 0.42
	alongLim := cs * 0.56
	eTotal := edgeCountFor(e.GridN)
	best := -1
	bestScore := float32(1e9)

	for i := 0; i < eTotal; i++ {
		ed := e.Edges[i]
		dx := wx - ed.MidX
		dz := wz - ed.MidZ
		var perp, along float32
		if ed.IsVertical {
			perp = dx
			along = dz
		} else {
			perp = dz
			along = dx
		}
		if perp < 0 {
			perp = -perp
		}
		if along < 0 {
			along = -along
		}
		if perp > perpLim || along > alongLim {
			continue
		}
		score := perp*perp + along*along*0.18
		if score < bestScore {
			bestScore = score
			best = i
		}
	}
	return best
}

// edgeAtWorldForDrag selects the intended edge while tracing a line, weighting
// pointer motion direction and vertex adjacency so fast mobile drags turn corners
// accurately without grabbing stray perpendicular spurs near vertices.
func (e *Engine) edgeAtWorldForDrag(wx, wz, mvx, mvz float32, prevEdge int, perpLim, alongLim float32) int {
	if e.GridN <= 0 || e.CellSize <= 0 {
		return -1
	}
	cs := e.CellSize
	moveLenSq := mvx*mvx + mvz*mvz
	hasDir := moveLenSq > (cs*0.02)*(cs*0.02)
	var mux, muz float32
	if hasDir {
		invM := float32(1.0 / math.Sqrt(float64(moveLenSq)))
		mux = mvx * invM
		muz = mvz * invM
	}

	prevVA, prevVB := -1, -1
	if prevEdge >= 0 && prevEdge < edgeCountFor(e.GridN) {
		prevVA = e.Edges[prevEdge].VertA
		prevVB = e.Edges[prevEdge].VertB
	}

	eTotal := edgeCountFor(e.GridN)
	best := -1
	bestScore := float32(1e9)

	for i := 0; i < eTotal; i++ {
		ed := e.Edges[i]
		if ed.Kind != EdgeNormal {
			continue
		}
		dx := wx - ed.MidX
		dz := wz - ed.MidZ
		var perp, along, align float32
		if ed.IsVertical {
			perp = dx
			along = dz
			align = muz
		} else {
			perp = dz
			along = dx
			align = mux
		}
		if perp < 0 {
			perp = -perp
		}
		if along < 0 {
			along = -along
		}
		if align < 0 {
			align = -align
		}
		if perp > perpLim || along > alongLim {
			continue
		}
		// Avoid accidental perpendicular spurs when gliding straight past a vertex.
		if hasDir && along > cs*0.33 && align < 0.35 && perp > cs*0.13 {
			continue
		}
		score := perp*perp + along*along*0.22
		if hasDir {
			score *= 1.32 - 0.62*align
		}
		if prevEdge >= 0 && i != prevEdge && (ed.VertA == prevVA || ed.VertA == prevVB || ed.VertB == prevVA || ed.VertB == prevVB) {
			score *= 0.78
		}
		if score < bestScore {
			bestScore = score
			best = i
		}
	}
	return best
}

func (e *Engine) pushUndo() {
	var snap UndoSnapshot
	eTotal := edgeCountFor(e.GridN)
	for i := 0; i < eTotal; i++ {
		snap.EdgeStates[i] = uint8(e.Edges[i].State)
	}
	snap.HintEdge = e.HintEdge
	snap.HintAct = e.HintAction
	snap.HintTimer = e.HintPulseTimer
	if e.UndoCount < MaxUndo {
		e.UndoStack[e.UndoCount] = snap
		e.UndoCount++
	} else {
		for i := 1; i < MaxUndo; i++ {
			e.UndoStack[i-1] = e.UndoStack[i]
		}
		e.UndoStack[MaxUndo-1] = snap
	}
}

// Undo restores the previous board edge snapshot without resetting HintCount.
func (e *Engine) Undo() bool {
	if e.Phase != core.PhasePlaying || e.UndoCount <= 0 {
		return false
	}
	e.UndoCount--
	snap := e.UndoStack[e.UndoCount]
	eTotal := edgeCountFor(e.GridN)
	for i := 0; i < eTotal; i++ {
		if e.Edges[i].Kind != EdgeNormal {
			e.Edges[i].State = EdgeEmpty
		} else {
			e.Edges[i].State = int(snap.EdgeStates[i])
		}
	}
	e.HintEdge = snap.HintEdge
	e.HintAction = snap.HintAct
	e.HintPulseTimer = snap.HintTimer
	e.AlertKind = AlertNone
	e.AlertTimer = 0
	e.UndoEvents++
	e.recomputeBoard(false)
	e.Settled = false
	e.syncBuffers()
	return true
}

func (e *Engine) canPlaceTrail(edgeIdx int) (ok bool, alertKind int, flashCell int, flashVert int) {
	ed := e.Edges[edgeIdx]
	if ed.Kind != EdgeNormal {
		return false, AlertBlocked, -1, -1
	}
	if e.Verts[ed.VertA].Degree >= 2 {
		return false, AlertBranch, -1, ed.VertA
	}
	if e.Verts[ed.VertB].Degree >= 2 {
		return false, AlertBranch, -1, ed.VertB
	}
	if ed.CellA >= 0 {
		ca := e.Cells[ed.CellA]
		if ca.Clue > 0 && ca.TrailCount >= int(ca.Clue) {
			return false, AlertClueFull, ed.CellA, -1
		}
	}
	if ed.CellB >= 0 {
		cb := e.Cells[ed.CellB]
		if cb.Clue > 0 && cb.TrailCount >= int(cb.Clue) {
			return false, AlertClueFull, ed.CellB, -1
		}
	}
	return true, AlertNone, -1, -1
}

func (e *Engine) setAlert(kind int, flashEdge, flashCell, flashVert int) {
	e.AlertKind = kind
	e.AlertTimer = 2.0
	e.BlockedEvents++
	if flashEdge >= 0 && flashEdge < edgeCountFor(e.GridN) {
		e.Edges[flashEdge].FlashTimer = 0.65
	}
	if flashCell >= 0 && flashCell < e.GridN*e.GridN {
		e.Cells[flashCell].FlashTimer = 0.65
	}
	if flashVert >= 0 && flashVert < vertCountFor(e.GridN) {
		e.Verts[flashVert].FlashTimer = 0.65
	}
	e.Settled = false
}

func (e *Engine) recomputeBoard(emitEvents bool) {
	n := e.GridN
	totalCells := n * n
	vTotal := vertCountFor(n)
	eTotal := edgeCountFor(n)

	var prevCellSat [MaxCells]bool
	var prevVertSat [MaxVerts]bool
	for i := 0; i < totalCells; i++ {
		prevCellSat[i] = e.Cells[i].Clue > 0 && e.Cells[i].TrailCount == int(e.Cells[i].Clue)
		e.Cells[i].TrailCount = 0
		e.Cells[i].InsideVictory = false
	}
	for v := 0; v < vTotal; v++ {
		prevVertSat[v] = e.Verts[v].Kind == VertBeacon && e.Verts[v].Degree == 2
		e.Verts[v].Degree = 0
	}

	e.ActiveTrails = 0
	e.ActiveMarks = 0
	var on [MaxEdges]bool
	for i := 0; i < eTotal; i++ {
		ed := &e.Edges[i]
		ed.AutoCross = false
		ed.LoopOrder = 0
		ed.OnVictory = false
		if ed.Kind != EdgeNormal {
			ed.State = EdgeEmpty
			continue
		}
		if ed.State != EdgeEmpty {
			e.ActiveMarks++
		}
		if ed.State == EdgeTrail {
			e.ActiveTrails++
			on[i] = true
			e.Verts[ed.VertA].Degree++
			e.Verts[ed.VertB].Degree++
			if ed.CellA >= 0 {
				e.Cells[ed.CellA].TrailCount++
			}
			if ed.CellB >= 0 {
				e.Cells[ed.CellB].TrailCount++
			}
		}
	}

	totalClues, satClues := 0, 0
	newlySatisfied := false
	for i := 0; i < totalCells; i++ {
		cl := e.Cells[i]
		if cl.Clue > 0 {
			totalClues++
			if cl.TrailCount == int(cl.Clue) {
				satClues++
				if emitEvents && !prevCellSat[i] {
					newlySatisfied = true
					e.Cells[i].SatFlashTimer = 0.55
				}
			}
		}
	}

	totalBeacons, litBeacons := 0, 0
	for v := 0; v < vTotal; v++ {
		vt := e.Verts[v]
		if vt.Kind == VertBeacon {
			totalBeacons++
			if vt.Degree == 2 {
				litBeacons++
				if emitEvents && !prevVertSat[v] {
					newlySatisfied = true
				}
			}
		}
	}

	if emitEvents && newlySatisfied {
		e.SatisfyEvents++
	}

	e.ProgressDone = satClues + litBeacons
	e.ProgressTotal = totalClues + totalBeacons
	if e.ProgressTotal <= 0 {
		e.ProgressTotal = 1
	}

	// Zero-spoiler Auto-Crossout: subtly mark Empty normal edges ruled out by satisfied clues or deg-2 vertices.
	if !e.AutoCrossoutDisabled {
		for i := 0; i < eTotal; i++ {
			ed := &e.Edges[i]
			if ed.Kind != EdgeNormal || ed.State != EdgeEmpty {
				continue
			}
			if e.Verts[ed.VertA].Degree >= 2 || e.Verts[ed.VertB].Degree >= 2 {
				ed.AutoCross = true
				continue
			}
			if ed.CellA >= 0 {
				ca := e.Cells[ed.CellA]
				if ca.Clue > 0 && ca.TrailCount >= int(ca.Clue) {
					ed.AutoCross = true
					continue
				}
			}
			if ed.CellB >= 0 {
				cb := e.Cells[ed.CellB]
				if cb.Clue > 0 && cb.TrailCount >= int(cb.Clue) {
					ed.AutoCross = true
				}
			}
		}
	}

	topo := analyzeLoops(n, &on)
	var pathOrder [MaxEdges]float32
	tracePathOrder(n, &on, &pathOrder)
	for i := 0; i < eTotal; i++ {
		e.Edges[i].LoopOrder = pathOrder[i]
	}
	allCluesOk := satClues == totalClues
	allBeaconsOk := litBeacons == totalBeacons

	if e.Phase == core.PhasePlaying && topo.SingleLoop && allCluesOk && allBeaconsOk {
		e.Phase = core.PhaseComplete
		e.VictoryT = 0.001
		e.HintEdge = -1
		e.HintAction = HintNone
		e.HintPulseTimer = 0
		e.AlertKind = AlertNone
		e.AlertTimer = 0
		for i := 0; i < eTotal; i++ {
			e.Edges[i].OnVictory = on[i]
		}
		for i := 0; i < totalCells; i++ {
			e.Cells[i].InsideVictory = topo.Inside[i]
		}
		e.CompleteEvents++
		return
	}

	// Soft topology warnings (never block player placement, just advise clearly)
	if emitEvents && e.Phase == core.PhasePlaying && e.AlertKind == AlertNone {
		if topo.SingleLoop && allCluesOk && !allBeaconsOk {
			e.AlertKind = AlertBeaconMissed
			e.AlertTimer = 2.4
			for v := 0; v < vTotal; v++ {
				if e.Verts[v].Kind == VertBeacon && e.Verts[v].Degree != 2 {
					e.Verts[v].FlashTimer = 0.75
				}
			}
		} else if topo.ClosedLoopCount >= 1 && (!topo.SingleLoop || !allCluesOk) {
			e.AlertKind = AlertSplitLoop
			e.AlertTimer = 2.2
		}
	}
}

// ToggleEdgeTrail performs 1-tap Empty <-> Trail (or clears ManualCross -> Empty) with live guardrails.
func (e *Engine) ToggleEdgeTrail(edgeIdx int) bool {
	if e.Phase != core.PhasePlaying || edgeIdx < 0 || edgeIdx >= edgeCountFor(e.GridN) {
		return false
	}
	ed := &e.Edges[edgeIdx]
	if ed.Kind != EdgeNormal {
		e.setAlert(AlertBlocked, edgeIdx, -1, -1)
		e.syncBuffers()
		return false
	}

	switch ed.State {
	case EdgeEmpty:
		ok, ak, fc, fv := e.canPlaceTrail(edgeIdx)
		if !ok {
			e.setAlert(ak, edgeIdx, fc, fv)
			e.syncBuffers()
			return false
		}
		e.pushUndo()
		ed.State = EdgeTrail
		e.PrimaryEvents++
		if e.HintEdge == edgeIdx {
			e.HintEdge = -1
			e.HintAction = HintNone
			e.HintPulseTimer = 0
		}
	case EdgeManualCross:
		e.pushUndo()
		ed.State = EdgeEmpty
		e.RemoveEvents++
	case EdgeTrail:
		e.pushUndo()
		ed.State = EdgeEmpty
		e.RemoveEvents++
		if e.HintEdge == edgeIdx && e.HintAction == HintRemoveTrail {
			e.HintEdge = -1
			e.HintAction = HintNone
			e.HintPulseTimer = 0
		}
	}

	e.SelectedEdge = edgeIdx
	e.AlertKind = AlertNone
	e.AlertTimer = 0
	e.recomputeBoard(true)
	e.Settled = false
	e.syncBuffers()
	return true
}

func (e *Engine) TapNode(idx int) bool {
	return e.ToggleEdgeTrail(idx)
}

func (e *Engine) TapWorld(wx, wz float32) bool {
	idx := e.edgeAtWorld(wx, wz)
	if idx < 0 {
		return false
	}
	return e.ToggleEdgeTrail(idx)
}

// RightClickWorld toggles ManualCross on an edge (or clears Trail -> Empty).
func (e *Engine) RightClickWorld(wx, wz float32) bool {
	if e.Phase != core.PhasePlaying {
		return false
	}
	idx := e.edgeAtWorld(wx, wz)
	if idx < 0 {
		return false
	}
	ed := &e.Edges[idx]
	if ed.Kind != EdgeNormal {
		e.setAlert(AlertBlocked, idx, -1, -1)
		e.syncBuffers()
		return false
	}
	e.pushUndo()
	if ed.State == EdgeTrail || ed.State == EdgeManualCross {
		if ed.State == EdgeTrail && e.HintEdge == idx && e.HintAction == HintRemoveTrail {
			e.HintEdge = -1
			e.HintAction = HintNone
			e.HintPulseTimer = 0
		}
		ed.State = EdgeEmpty
	} else {
		ed.State = EdgeManualCross
	}
	e.AlertKind = AlertNone
	e.AlertTimer = 0
	e.RemoveEvents++
	e.recomputeBoard(false)
	e.Settled = false
	e.syncBuffers()
	return true
}

func (e *Engine) HoverWorld(wx, wz float32) (int, int) {
	if e.Phase != core.PhasePlaying {
		e.HoveredEdge = -1
		e.HoveredCell = -1
		e.syncBuffers()
		return 0, -1
	}
	edgeIdx := e.edgeAtWorld(wx, wz)
	cellIdx := e.cellAtWorld(wx, wz)
	if edgeIdx >= 0 && e.Edges[edgeIdx].Kind != EdgeNormal {
		edgeIdx = -1
	}
	if edgeIdx == e.HoveredEdge && cellIdx == e.HoveredCell {
		if edgeIdx >= 0 {
			return 1, edgeIdx
		}
		return 0, -1
	}
	e.HoveredEdge = edgeIdx
	e.HoveredCell = cellIdx
	e.Settled = !e.isAnimating()
	e.syncBuffers()
	if edgeIdx >= 0 {
		return 1, edgeIdx
	}
	return 0, -1
}

func (e *Engine) applyDragPaint(idx int, targetState int, allowAlert bool) bool {
	if idx < 0 || idx >= edgeCountFor(e.GridN) {
		return false
	}
	ed := &e.Edges[idx]
	if ed.Kind != EdgeNormal || ed.State == targetState {
		return false
	}
	if targetState == EdgeTrail {
		ok, ak, fc, fv := e.canPlaceTrail(idx)
		if !ok {
			if allowAlert {
				e.setAlert(ak, idx, fc, fv)
			}
			return false
		}
	}
	if targetState == EdgeManualCross && ed.State == EdgeTrail {
		return false
	}
	if !e.DragPushedUndo {
		e.pushUndo()
		e.DragPushedUndo = true
	}
	ed.State = targetState
	if e.HintEdge == idx && ((targetState == EdgeTrail && e.HintAction == HintAddTrail) || (targetState == EdgeEmpty && e.HintAction == HintRemoveTrail)) {
		e.HintEdge = -1
		e.HintAction = HintNone
		e.HintPulseTimer = 0
	}
	return true
}

func (e *Engine) BeginDrag(wx, wz float32) int {
	if e.Phase != core.PhasePlaying {
		return -1
	}
	idx := e.edgeAtWorld(wx, wz)
	anchorVert := e.vertAtWorld(wx, wz, e.CellSize*0.24)
	if idx < 0 && anchorVert < 0 {
		return -1
	}
	e.DragActive = true
	e.DragStartEdge = idx
	e.DragLastEdge = idx
	e.DragAnchorVert = anchorVert
	e.DragStartX = wx
	e.DragStartZ = wz
	e.DragPrevX = wx
	e.DragPrevZ = wz
	e.DragTracing = false
	e.DragHolding = false
	e.DragPushedUndo = false
	if idx >= 0 && anchorVert < 0 {
		e.DragHasPaintState = true
		if e.Edges[idx].State == EdgeTrail {
			e.DragPaintState = EdgeEmpty
		} else {
			e.DragPaintState = EdgeTrail
		}
	} else {
		e.DragHasPaintState = false
		e.DragPaintState = EdgeTrail
	}
	if idx >= 0 && e.Edges[idx].State == EdgeManualCross {
		e.DragHoldState = EdgeEmpty
	} else {
		e.DragHoldState = EdgeManualCross
	}
	if idx >= 0 {
		return idx
	}
	return 0
}

// HoldDrag activates long-press manual × marker painting on the pressed edge.
func (e *Engine) HoldDrag() bool {
	if !e.DragActive || e.Phase != core.PhasePlaying || e.DragTracing || e.DragHolding || e.DragStartEdge < 0 {
		return false
	}
	e.DragHolding = true
	ed := &e.Edges[e.DragStartEdge]
	if ed.Kind != EdgeNormal {
		e.setAlert(AlertBlocked, e.DragStartEdge, -1, -1)
		e.syncBuffers()
		return false
	}
	e.pushUndo()
	e.DragPushedUndo = true
	if ed.State == EdgeTrail || ed.State == EdgeManualCross {
		ed.State = EdgeEmpty
	} else {
		ed.State = EdgeManualCross
	}
	e.RemoveEvents++
	e.recomputeBoard(false)
	e.Settled = false
	e.syncBuffers()
	return true
}

func (e *Engine) UpdateDrag(wx, wz float32) int {
	if !e.DragActive || e.Phase != core.PhasePlaying {
		return -1
	}
	cs := e.CellSize
	prevX, prevZ := e.DragPrevX, e.DragPrevZ
	stepDx, stepDz := wx-prevX, wz-prevZ
	stepDist := float32(math.Sqrt(float64(stepDx*stepDx + stepDz*stepDz)))
	e.DragPrevX = wx
	e.DragPrevZ = wz

	dx := wx - e.DragStartX
	dz := wz - e.DragStartZ
	movedFar := dx*dx+dz*dz > (0.13*cs)*(0.13*cs)

	if e.DragHolding {
		cur := e.edgeAtWorld(wx, wz)
		if cur < 0 || cur == e.DragLastEdge {
			return -1
		}
		e.DragLastEdge = cur
		if e.applyDragPaint(cur, e.DragHoldState, false) {
			e.RemoveEvents++
			e.recomputeBoard(false)
			e.Settled = false
			e.syncBuffers()
			return cur
		}
		return -1
	}

	changed := false
	lastPainted := -1

	// If drag began near a vertex, wait for a clear directional pull and snap to the aligned incident edge.
	if !e.DragTracing && e.DragAnchorVert >= 0 {
		vt := e.Verts[e.DragAnchorVert]
		vdx, vdz := wx-vt.WorldX, wz-vt.WorldZ
		if vdx*vdx+vdz*vdz < (0.20*cs)*(0.20*cs) && !movedFar {
			return -1
		}
		chosen := e.edgeIncidentAligned(e.DragAnchorVert, vdx, vdz)
		if chosen < 0 {
			chosen = e.edgeAtWorldForDrag(wx, wz, stepDx, stepDz, -1, cs*0.36, cs*0.52)
		}
		if chosen < 0 {
			return -1
		}
		e.DragAnchorVert = -1
		e.DragTracing = true
		if !e.DragHasPaintState {
			e.DragHasPaintState = true
			if e.Edges[chosen].State == EdgeTrail {
				e.DragPaintState = EdgeEmpty
			} else {
				e.DragPaintState = EdgeTrail
			}
		}
		e.DragLastEdge = chosen
		if e.applyDragPaint(chosen, e.DragPaintState, false) {
			changed = true
			lastPainted = chosen
		}
	} else if !e.DragTracing {
		cur := e.edgeAtWorldForDrag(wx, wz, stepDx, stepDz, e.DragStartEdge, cs*0.36, cs*0.52)
		if !movedFar && (cur < 0 || cur == e.DragLastEdge) {
			return -1
		}
		e.DragTracing = true
		if e.DragStartEdge >= 0 && e.applyDragPaint(e.DragStartEdge, e.DragPaintState, false) {
			changed = true
			lastPainted = e.DragStartEdge
		}
	}

	// Trace continuously along the pointer segment so fast mobile strokes never skip edges.
	if e.DragTracing {
		if stepDist > cs*0.22 && stepDist <= cs*1.75 {
			steps := int(stepDist/(cs*0.20)) + 1
			if steps > 8 {
				steps = 8
			}
			for s := 1; s < steps; s++ {
				t := float32(s) / float32(steps)
				sx := prevX + stepDx*t
				sz := prevZ + stepDz*t
				midEdge := e.edgeAtWorldForDrag(sx, sz, stepDx, stepDz, e.DragLastEdge, cs*0.24, cs*0.44)
				if midEdge >= 0 && midEdge != e.DragLastEdge {
					e.DragLastEdge = midEdge
					if e.applyDragPaint(midEdge, e.DragPaintState, false) {
						changed = true
						lastPainted = midEdge
					}
				}
			}
		}

		cur := e.edgeAtWorldForDrag(wx, wz, stepDx, stepDz, e.DragLastEdge, cs*0.36, cs*0.52)
		if cur >= 0 && cur != e.DragLastEdge {
			e.DragLastEdge = cur
			if e.applyDragPaint(cur, e.DragPaintState, false) {
				changed = true
				lastPainted = cur
			}
		}
	}

	if changed {
		e.AlertKind = AlertNone
		e.AlertTimer = 0
		if e.DragPaintState == EdgeTrail {
			e.PrimaryEvents++
		} else {
			e.RemoveEvents++
		}
		e.recomputeBoard(true)
		e.Settled = false
		e.syncBuffers()
		return lastPainted
	}
	return -1
}

func (e *Engine) EndDrag(wx, wz float32) bool {
	if !e.DragActive {
		return false
	}
	_ = wx
	_ = wz
	wasTracing := e.DragTracing
	wasHolding := e.DragHolding
	pushed := e.DragPushedUndo
	startEdge := e.DragStartEdge
	e.DragActive = false
	e.DragStartEdge = -1
	e.DragLastEdge = -1
	e.DragAnchorVert = -1
	e.DragTracing = false
	e.DragHolding = false
	e.DragHasPaintState = false
	e.DragPushedUndo = false
	if !wasTracing && !wasHolding {
		if startEdge >= 0 {
			return e.ToggleEdgeTrail(startEdge)
		}
		return false
	}
	e.Settled = !e.isAnimating()
	e.syncBuffers()
	return pushed
}

// CycleEdgeByVerts toggles the edge connecting vertices vA and vB.
func (e *Engine) CycleEdgeByVerts(vA, vB int) bool {
	eTotal := edgeCountFor(e.GridN)
	for i := 0; i < eTotal; i++ {
		if (e.Edges[i].VertA == vA && e.Edges[i].VertB == vB) || (e.Edges[i].VertA == vB && e.Edges[i].VertB == vA) {
			return e.ToggleEdgeTrail(i)
		}
	}
	return false
}

// RestoreEdge restores edge i's saved state across reloads.
func (e *Engine) RestoreEdge(idx, st int) {
	if idx < 0 || idx >= edgeCountFor(e.GridN) {
		return
	}
	if e.Edges[idx].Kind != EdgeNormal {
		e.Edges[idx].State = EdgeEmpty
		e.Edges[idx].AnimProg = 0
		return
	}
	if st < EdgeEmpty || st > EdgeManualCross {
		st = EdgeEmpty
	}
	e.Edges[idx].State = st
	if st != EdgeEmpty {
		e.Edges[idx].AnimProg = 1
	} else {
		e.Edges[idx].AnimProg = 0
	}
}

// FinishRestore finalizes restored board state and restores HintCount.
func (e *Engine) FinishRestore(hintCount int) {
	if hintCount < 0 {
		hintCount = 0
	}
	e.HintCount = hintCount
	e.recomputeBoard(false)
	e.Settled = !e.isAnimating()
	e.syncBuffers()
}
