package steps

import (
	"math"

	"logic-hub/sim/core"
)

func (e *Engine) pushUndo() {
	var snap UndoSnapshot
	for ei := 0; ei < e.EdgeCount; ei++ {
		snap.EdgeStates[ei] = uint8(e.Edges[ei].State)
	}
	snap.HintEdge = e.HintEdge
	snap.HintAct = e.HintAct
	snap.HintTimer = e.HintPulseTimer

	if e.UndoCount >= MaxUndo {
		copy(e.UndoStack[:MaxUndo-1], e.UndoStack[1:MaxUndo])
		e.UndoCount = MaxUndo - 1
	}
	e.UndoStack[e.UndoCount] = snap
	e.UndoCount++
}

// Undo reverts the last stroke or toggle.
func (e *Engine) Undo() bool {
	if e.UndoCount <= 0 {
		return false
	}
	e.UndoCount--
	snap := e.UndoStack[e.UndoCount]
	for ei := 0; ei < e.EdgeCount; ei++ {
		e.Edges[ei].State = int(snap.EdgeStates[ei])
	}
	e.HintEdge = snap.HintEdge
	e.HintAct = snap.HintAct
	e.HintPulseTimer = snap.HintTimer
	e.Phase = core.PhasePlaying
	e.ShockProgress = 0
	e.VictoryTimer = 0
	e.AlertKind = AlertNone
	e.AlertTimer = 0
	e.AudioUndoSeq++
	e.Settled = false
	e.recomputeBoard(false)
	e.syncBuffers()
	return true
}

// pickCell returns the walkable cell index under world (wx, wz), or -1.
func (e *Engine) pickCell(wx, wz float32) int {
	if e.CellSize <= 0 {
		return -1
	}
	fc := (wx - e.BoardOriginX) / e.CellSize
	fr := (wz - e.BoardOriginZ) / e.CellSize
	if fc < 0 || fr < 0 || fc >= float32(e.Cols) || fr >= float32(e.Rows) {
		return -1
	}
	c := int(fc)
	r := int(fr)
	if c < 0 || c >= e.Cols || r < 0 || r >= e.Rows {
		return -1
	}
	idx := cellIdx(e.Cols, c, r)
	if !isWalkableKind(e.Cells[idx].Kind) {
		return -1
	}
	return idx
}

// pickEdge returns the nearest interior open edge within maxDist of (wx, wz), or -1.
func (e *Engine) pickEdge(wx, wz, maxDist float32) int {
	best := -1
	bestD2 := maxDist * maxDist
	for ei := 0; ei < e.EdgeCount; ei++ {
		if e.Edges[ei].Kind == EdgeBlocked {
			continue
		}
		dx := wx - e.Edges[ei].MidX
		dz := wz - e.Edges[ei].MidZ
		d2 := dx*dx + dz*dz
		if d2 < bestD2 {
			bestD2 = d2
			best = ei
		}
	}
	return best
}

// isAnchoredCell returns true if cell is a Number node, the Exit tile, or already connected to an active path.
func (e *Engine) isAnchoredCell(cell int) bool {
	if cell < 0 || cell >= e.CellCount {
		return false
	}
	return e.Cells[cell].Kind == CellNumber || cell == e.ExitCell || e.Cells[cell].Degree > 0
}

// pruneUnanchoredFragments clears any connected path component containing neither a Number nor ExitCell,
// guaranteeing every drawn trail on the board always stays anchored with known remaining moves.
func (e *Engine) pruneUnanchoredFragments() {
	nCells := e.CellCount
	var seen [MaxCells]bool
	var queue [MaxCells]int
	var comp [MaxCells]int

	for start := 0; start < nCells; start++ {
		if seen[start] {
			continue
		}
		// Check if start touches any active EdgePath
		hasEdge := false
		for ei := 0; ei < e.EdgeCount; ei++ {
			if e.Edges[ei].State == EdgePath && (e.Edges[ei].CellA == start || e.Edges[ei].CellB == start) {
				hasEdge = true
				break
			}
		}
		if !hasEdge {
			continue
		}
		head, tail, cLen := 0, 0, 0
		seen[start] = true
		queue[tail] = start
		tail++
		anchored := false
		for head < tail {
			u := queue[head]
			head++
			comp[cLen] = u
			cLen++
			if e.Cells[u].Kind == CellNumber || u == e.ExitCell {
				anchored = true
			}
			for ei := 0; ei < e.EdgeCount; ei++ {
				if e.Edges[ei].State != EdgePath {
					continue
				}
				v := -1
				if e.Edges[ei].CellA == u {
					v = e.Edges[ei].CellB
				} else if e.Edges[ei].CellB == u {
					v = e.Edges[ei].CellA
				}
				if v >= 0 && !seen[v] {
					seen[v] = true
					queue[tail] = v
					tail++
				}
			}
		}
		if !anchored {
			var inComp [MaxCells]bool
			for i := 0; i < cLen; i++ {
				inComp[comp[i]] = true
			}
			for ei := 0; ei < e.EdgeCount; ei++ {
				if e.Edges[ei].State == EdgePath && (inComp[e.Edges[ei].CellA] || inComp[e.Edges[ei].CellB]) {
					e.Edges[ei].State = EdgeEmpty
				}
			}
		}
	}
}

// canAddPathOnEdge checks hard structural guardrails (walls, blocks, anchor rule, 3-way branch, Exit/Start degree 1).
func (e *Engine) canAddPathOnEdge(ei int) (bool, int) {
	if ei < 0 || ei >= e.EdgeCount {
		return false, AlertBlocked
	}
	ed := &e.Edges[ei]
	if ed.Kind != EdgeOpen {
		return false, AlertBlocked
	}
	if ed.State == EdgePath {
		return true, AlertNone
	}
	if !e.isAnchoredCell(ed.CellA) && !e.isAnchoredCell(ed.CellB) {
		return false, AlertNeedAnchor
	}
	if e.Cells[ed.CellA].Degree >= e.cellMaxDegree(ed.CellA) ||
		e.Cells[ed.CellB].Degree >= e.cellMaxDegree(ed.CellB) {
		return false, AlertBranch
	}
	return true, AlertNone
}

// setEdgePath adds or removes a link on edge ei (used by drag, tap, and test bridge).
func (e *Engine) setEdgePath(ei int, wantPath bool, pushUndoNow bool) bool {
	if ei < 0 || ei >= e.EdgeCount || e.Phase == core.PhaseComplete {
		return false
	}
	ed := &e.Edges[ei]
	if ed.Kind != EdgeOpen {
		e.setAlert(AlertBlocked)
		e.AudioBlockedSeq++
		e.syncBuffers()
		return false
	}
	if wantPath {
		if ed.State == EdgePath {
			return false
		}
		ok, alert := e.canAddPathOnEdge(ei)
		if !ok {
			e.setAlert(alert)
			e.AudioBlockedSeq++
			e.syncBuffers()
			return false
		}
		if pushUndoNow {
			e.pushUndo()
		}
		ed.State = EdgePath
		ed.FlashTimer = 0.38
		prevBlocked := e.AudioBlockedSeq
		prevSat := e.AudioSatisfySeq
		prevVic := e.AudioVictorySeq
		e.Settled = false
		e.recomputeBoard(true)
		e.updateStepAudioFromEdge(ei)
		// Only play the ascending step note if this move didn't trigger an error, leg-complete, or victory sound
		if e.AudioBlockedSeq == prevBlocked && e.AudioSatisfySeq == prevSat && e.AudioVictorySeq == prevVic {
			e.AudioPrimarySeq++
		}
		e.syncBuffers()
		return true
	}
	if ed.State != EdgePath {
		return false
	}
	if pushUndoNow {
		e.pushUndo()
	}
	ed.State = EdgeEmpty
	e.pruneUnanchoredFragments()
	e.Settled = false
	e.recomputeBoard(true)
	e.updateStepAudioFromEdge(ei)
	e.AudioRemoveSeq++
	e.syncBuffers()
	return true
}

// ToggleEdgePath toggles Empty/Cross <-> Path on edge ei.
func (e *Engine) ToggleEdgePath(ei int) bool {
	if ei < 0 || ei >= e.EdgeCount || e.Phase == core.PhaseComplete {
		return false
	}
	ed := &e.Edges[ei]
	if ed.Kind != EdgeOpen {
		e.setAlert(AlertBlocked)
		e.AudioBlockedSeq++
		e.syncBuffers()
		return false
	}
	if ed.State == EdgePath {
		return e.setEdgePath(ei, false, true)
	}
	if ed.State == EdgeManualCross {
		e.pushUndo()
		ed.State = EdgeEmpty
		e.AudioRemoveSeq++
		e.Settled = false
		e.recomputeBoard(true)
		e.syncBuffers()
		return true
	}
	return e.setEdgePath(ei, true, true)
}

// CycleEdgeByCells connects or disconnects two orthogonally adjacent cells (used by tests & bridge).
func (e *Engine) CycleEdgeByCells(a, b int) bool {
	if a < 0 || a >= e.CellCount || b < 0 || b >= e.CellCount {
		return false
	}
	ei := edgeBetween(e.Cols, e.Rows, a, b)
	if ei < 0 {
		return false
	}
	return e.ToggleEdgePath(ei)
}

// ToggleEdgeCross toggles Empty <-> ManualCross on an open edge.
func (e *Engine) ToggleEdgeCross(ei int) bool {
	if ei < 0 || ei >= e.EdgeCount || e.Phase == core.PhaseComplete {
		return false
	}
	ed := &e.Edges[ei]
	if ed.Kind != EdgeOpen {
		return false
	}
	e.pushUndo()
	if ed.State == EdgeManualCross {
		ed.State = EdgeEmpty
		e.AudioRemoveSeq++
	} else {
		wasPath := ed.State == EdgePath
		ed.State = EdgeManualCross
		if wasPath {
			e.pruneUnanchoredFragments()
		}
		e.AudioSecondarySeq++
	}
	e.Settled = false
	e.recomputeBoard(false)
	e.syncBuffers()
	return true
}

// TapWorld handles a single click/tap (toggles a drawn link or seam near tap point).
func (e *Engine) TapWorld(wx, wz float32) bool {
	if e.Phase == core.PhaseComplete {
		return false
	}
	ei := e.pickEdge(wx, wz, e.CellSize*0.42)
	if ei >= 0 {
		return e.ToggleEdgePath(ei)
	}
	return false
}

// RightClickWorld toggles a manual × mark on the seam nearest (wx, wz).
func (e *Engine) RightClickWorld(wx, wz float32) bool {
	if e.Phase == core.PhaseComplete {
		return false
	}
	ei := e.pickEdge(wx, wz, e.CellSize*0.48)
	if ei >= 0 {
		return e.ToggleEdgeCross(ei)
	}
	return false
}

// HoverWorld updates desktop hover cursor & highlight state.
func (e *Engine) HoverWorld(wx, wz float32) (int, int) {
	prevCell := e.HoveredCell
	prevEdge := e.HoveredEdge
	e.HoveredCell = e.pickCell(wx, wz)
	e.HoveredEdge = e.pickEdge(wx, wz, e.CellSize*0.36)
	if e.HoveredEdge >= 0 && e.Edges[e.HoveredEdge].Kind != EdgeOpen {
		e.HoveredEdge = -1
	}
	if e.HoveredCell != prevCell || e.HoveredEdge != prevEdge {
		e.syncBuffers()
	}
	if e.HoveredCell >= 0 || e.HoveredEdge >= 0 {
		return 1, e.HoveredCell
	}
	return 0, -1
}

// BeginDrag starts a bidirectional path drag from a walkable cell or seam.
func (e *Engine) BeginDrag(wx, wz float32) int {
	if e.Phase == core.PhaseComplete {
		return -1
	}
	cell := e.pickCell(wx, wz)
	edge := e.pickEdge(wx, wz, e.CellSize*0.38)
	if cell < 0 && edge < 0 {
		return -1
	}
	e.DragActive = true
	e.DragCrossMode = false
	e.DragStrokeOpen = false
	e.DragLastCell = cell
	e.DragPrevCell = -1
	e.DragEdgeLast = edge
	e.DragBlockedEdge = -1
	e.SelectedCell = cell
	e.refreshDragStepReadout()
	e.syncBuffers()
	if cell >= 0 {
		return cell
	}
	return edge
}

// HoldDrag is intentionally disabled for Steps so thumb pauses while thinking never spawn stray × marks.
func (e *Engine) HoldDrag() bool {
	return false
}

// UpdateDrag steps smoothly from cell to adjacent cell (or interpolates across fast pointer moves),
// connecting open edges or backtracking over existing links in 1 grouped Undo step.
func (e *Engine) UpdateDrag(wx, wz float32) int {
	if !e.DragActive || e.Phase == core.PhaseComplete {
		return -1
	}
	if e.DragCrossMode {
		ei := e.pickEdge(wx, wz, e.CellSize*0.42)
		if ei < 0 || ei == e.DragEdgeLast || e.Edges[ei].Kind != EdgeOpen {
			return -1
		}
		e.DragEdgeLast = ei
		if e.Edges[ei].State == e.DragCrossTargetState {
			return -1
		}
		e.Edges[ei].State = e.DragCrossTargetState
		if e.DragCrossTargetState == EdgeManualCross {
			e.AudioSecondarySeq++
		} else {
			e.AudioRemoveSeq++
		}
		e.Settled = false
		e.recomputeBoard(false)
		e.syncBuffers()
		return ei
	}

	cur := e.pickCell(wx, wz)
	if cur < 0 {
		return -1
	}
	if e.DragLastCell < 0 {
		e.DragLastCell = cur
		e.DragBlockedEdge = -1
		e.SelectedCell = cur
		e.refreshDragStepReadout()
		e.syncBuffers()
		return -1
	}
	if cur == e.DragLastCell {
		e.DragBlockedEdge = -1
		return -1
	}

	// Step toward cur one orthogonal cell at a time (handles fast finger swipes cleanly!)
	changedEdge := -1
	for guard := 0; guard < 6 && e.DragLastCell != cur; guard++ {
		next := e.stepTowardCell(e.DragLastCell, cur)
		if next < 0 {
			break
		}
		ei := edgeBetween(e.Cols, e.Rows, e.DragLastCell, next)
		if ei < 0 {
			break
		}
		if e.Edges[ei].Kind != EdgeOpen {
			if e.DragBlockedEdge != ei {
				e.DragBlockedEdge = ei
				e.setAlert(AlertBlocked)
				e.AudioBlockedSeq++
				e.syncBuffers()
			}
			break
		}

		// Backtrack-erase if stepping back along an existing link!
		if e.Edges[ei].State == EdgePath {
			if !e.DragStrokeOpen {
				e.pushUndo()
				e.DragStrokeOpen = true
			}
			e.Edges[ei].State = EdgeEmpty
			e.pruneUnanchoredFragments()
			e.DragPrevCell = e.DragLastCell
			e.DragLastCell = next
			e.DragBlockedEdge = -1
			e.SelectedCell = next
			e.Settled = false
			e.recomputeBoard(true)
			e.updateStepAudioFromEdge(ei)
			e.AudioRemoveSeq++
			changedEdge = ei
			continue
		}

		// Connect forward!
		ok, alert := e.canAddPathOnEdge(ei)
		if !ok {
			if e.DragBlockedEdge != ei {
				e.DragBlockedEdge = ei
				e.setAlert(alert)
				e.AudioBlockedSeq++
				e.syncBuffers()
			}
			break
		}
		if !e.DragStrokeOpen {
			e.pushUndo()
			e.DragStrokeOpen = true
		}
		e.Edges[ei].State = EdgePath
		e.Edges[ei].FlashTimer = 0.38
		prevBlocked := e.AudioBlockedSeq
		prevSat := e.AudioSatisfySeq
		prevVic := e.AudioVictorySeq
		e.DragPrevCell = e.DragLastCell
		e.DragLastCell = next
		e.DragBlockedEdge = -1
		e.SelectedCell = next
		e.Settled = false
		e.recomputeBoard(true)
		e.updateStepAudioFromEdge(ei)
		if e.AudioBlockedSeq == prevBlocked && e.AudioSatisfySeq == prevSat && e.AudioVictorySeq == prevVic {
			e.AudioPrimarySeq++
		}
		changedEdge = ei
		if e.Phase == core.PhaseComplete {
			break
		}
	}

	if changedEdge >= 0 {
		e.syncBuffers()
	}
	return changedEdge
}

// updateStepAudioFromEdge derives the invariant moves-left audio cue:
// 1..7 => 0..6 tiles remaining on the current node (same note for every "N left" regardless of node size!)
// 11..17 => 1..7 empty steps back from the Exit doorway
// 0 => unanchored free segment
func (e *Engine) updateStepAudioFromEdge(ei int) {
	e.LastRemCue = 0
	if ei < 0 || ei >= e.EdgeCount {
		return
	}
	// If actively dragging out from a Number node, use its exact remaining turns (0..6)
	if e.DragActive && e.DragOriginCell >= 0 && e.DragOriginRem >= 0 && e.DragOriginRem <= 6 {
		e.LastRemCue = e.DragOriginRem + 1
		return
	}
	ca, cb := e.Edges[ei].CellA, e.Edges[ei].CellB
	for _, cid := range [2]int{ca, cb} {
		tb := e.Cells[cid].TipBadge
		if tb == 10 {
			e.LastRemCue = 1 // 0 left!
			return
		}
		if tb >= 1 && tb <= 6 {
			e.LastRemCue = tb + 1 // 1..6 left -> cue 2..7
			return
		}
		if tb < 0 && tb >= -MaxClue {
			e.LastRemCue = 10 + (-tb) // 1..7 steps back from Exit -> cue 11..17
			return
		}
	}
	// If backtracking onto a Number cell itself (back to full clue), cue its full remaining count
	for _, cid := range [2]int{ca, cb} {
		if e.Cells[cid].Kind == CellNumber && !e.Cells[cid].Satisfied {
			rem := e.Cells[cid].Clue - e.Cells[cid].DrawnSteps
			if rem >= 0 && rem <= 6 {
				e.LastRemCue = rem + 1
				return
			}
		}
	}
}

// stepTowardCell chooses the best single orthogonal neighbor stepping from `from` toward `target`.
func (e *Engine) stepTowardCell(from, target int) int {
	fc, fr := from%e.Cols, from/e.Cols
	tc, tr := target%e.Cols, target/e.Cols
	dc := tc - fc
	dr := tr - fr
	if dc == 0 && dr == 0 {
		return -1
	}
	// Already orthogonally adjacent
	if (dc == 0 && (dr == 1 || dr == -1)) || (dr == 0 && (dc == 1 || dc == -1)) {
		return target
	}
	// Choose primary axis with larger delta, falling back to secondary if blocked
	var cand1, cand2 int = -1, -1
	if math.Abs(float64(dc)) >= math.Abs(float64(dr)) {
		if dc > 0 {
			cand1 = cellIdx(e.Cols, fc+1, fr)
		} else {
			cand1 = cellIdx(e.Cols, fc-1, fr)
		}
		if dr > 0 {
			cand2 = cellIdx(e.Cols, fc, fr+1)
		} else if dr < 0 {
			cand2 = cellIdx(e.Cols, fc, fr-1)
		}
	} else {
		if dr > 0 {
			cand1 = cellIdx(e.Cols, fc, fr+1)
		} else {
			cand1 = cellIdx(e.Cols, fc, fr-1)
		}
		if dc > 0 {
			cand2 = cellIdx(e.Cols, fc+1, fr)
		} else if dc < 0 {
			cand2 = cellIdx(e.Cols, fc-1, fr)
		}
	}
	if cand1 >= 0 && isWalkableKind(e.Cells[cand1].Kind) {
		ei := edgeBetween(e.Cols, e.Rows, from, cand1)
		if ei >= 0 && e.Edges[ei].Kind == EdgeOpen {
			return cand1
		}
	}
	if cand2 >= 0 && isWalkableKind(e.Cells[cand2].Kind) {
		ei := edgeBetween(e.Cols, e.Rows, from, cand2)
		if ei >= 0 && e.Edges[ei].Kind == EdgeOpen {
			return cand2
		}
	}
	return -1
}

// EndDrag finishes an active drag; if the pointer never crossed into another cell, treats it as a seam tap!
func (e *Engine) EndDrag(wx, wz float32) bool {
	if !e.DragActive {
		return false
	}
	wasCross := e.DragCrossMode
	hadStroke := e.DragStrokeOpen
	e.DragActive = false
	e.DragCrossMode = false
	e.DragStrokeOpen = false
	e.DragLastCell = -1
	e.DragPrevCell = -1
	e.DragEdgeLast = -1
	e.DragBlockedEdge = -1
	e.SelectedCell = -1
	e.DragStepCount = 0
	e.DragTargetClue = 0
	e.DragOriginCell = -1
	e.DragOriginRem = -1

	if !wasCross && !hadStroke && e.Phase == core.PhasePlaying {
		// Tap release without dragging across cells -> toggle seam if user tapped on a link/seam!
		ei := e.pickEdge(wx, wz, e.CellSize*0.38)
		if ei >= 0 && e.Edges[ei].Kind == EdgeOpen {
			return e.ToggleEdgePath(ei)
		}
	}
	e.syncBuffers()
	return hadStroke
}

// refreshDragStepReadout updates live empty-step counter and origin Number countdown while dragging.
func (e *Engine) refreshDragStepReadout() {
	e.DragStepCount = 0
	e.DragTargetClue = 0
	e.DragOriginCell = -1
	e.DragOriginRem = -1
	if !e.DragActive || e.DragLastCell < 0 || e.DragLastCell >= e.CellCount {
		return
	}
	tip := e.DragLastCell
	if e.Cells[tip].Kind == CellNumber {
		e.DragOriginCell = tip
		e.DragTargetClue = e.Cells[tip].Clue
		if !e.Cells[tip].Satisfied {
			rem := e.Cells[tip].Clue - e.Cells[tip].DrawnSteps
			if rem < 0 {
				rem = 0
			}
			e.DragOriginRem = rem
		}
		return
	}
	if e.Cells[tip].StepIndex > 0 {
		e.DragStepCount = e.Cells[tip].StepIndex
	}
	// Walk backward along active path from tip to find its anchoring origin Number cell
	cur := tip
	prev := -1
	steps := 0
	for guard := 0; guard < MaxCells; guard++ {
		if e.Cells[cur].Kind == CellNumber {
			e.DragOriginCell = cur
			e.DragTargetClue = e.Cells[cur].Clue
			e.DragStepCount = steps
			if e.Cells[cur].Satisfied {
				// Leg already completed cleanly — let medallion show its true satisfied number
				e.DragOriginRem = -1
				return
			}
			rem := e.Cells[cur].Clue - steps
			if rem < 0 || e.Cells[tip].TipBadge == 11 {
				e.DragOriginRem = -2
			} else {
				e.DragOriginRem = rem
			}
			return
		}
		steps++
		if cur == e.ExitCell && cur != tip {
			e.DragStepCount = steps
			return
		}
		next := -1
		for ei := 0; ei < e.EdgeCount; ei++ {
			if e.Edges[ei].State != EdgePath {
				continue
			}
			if e.Edges[ei].CellA == cur && e.Edges[ei].CellB != prev {
				next = e.Edges[ei].CellB
				break
			}
			if e.Edges[ei].CellB == cur && e.Edges[ei].CellA != prev {
				next = e.Edges[ei].CellA
				break
			}
		}
		if next < 0 {
			return
		}
		prev = cur
		cur = next
	}
}

// RestoreEdge restores saved edge state (0=Empty, 1=Path, 2=ManualCross) on resume.
func (e *Engine) RestoreEdge(idx, state int) {
	if idx < 0 || idx >= e.EdgeCount {
		return
	}
	if e.Edges[idx].Kind != EdgeOpen {
		return
	}
	if state < EdgeEmpty || state > EdgeManualCross {
		state = EdgeEmpty
	}
	e.Edges[idx].State = state
	if state == EdgePath {
		e.Edges[idx].AnimProg = 1.0
	}
}

// FinishRestore finalizes restored session state.
func (e *Engine) FinishRestore(hintCount int) {
	if hintCount < 0 {
		hintCount = 0
	}
	e.HintCount = hintCount
	e.pruneUnanchoredFragments()
	e.recomputeBoard(false)
	e.syncBuffers()
}
