package chambers

import "logic-hub/sim/core"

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

func (e *Engine) pushUndo() {
	var snap UndoSnapshot
	total := e.GridN * e.GridN
	for i := 0; i < total; i++ {
		snap.Marks[i] = uint8(e.Cells[i].Mark)
	}
	snap.HintCell = e.HintCell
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

// Undo restores the previous board mark snapshot without ever resetting HintCount.
func (e *Engine) Undo() bool {
	if e.Phase != core.PhasePlaying || e.UndoCount <= 0 {
		return false
	}
	e.UndoCount--
	snap := e.UndoStack[e.UndoCount]
	total := e.GridN * e.GridN
	for i := 0; i < total; i++ {
		if e.Cells[i].Kind == CellGiven {
			e.Cells[i].Mark = MarkPrism
		} else {
			e.Cells[i].Mark = int(snap.Marks[i])
		}
	}
	e.HintCell = snap.HintCell
	e.HintAction = snap.HintAct
	e.HintPulseTimer = snap.HintTimer
	e.AlertKind = AlertNone
	e.AlertTimer = 0
	for i := 0; i < MaxGridDim; i++ {
		e.RowFlash[i] = 0
		e.ColFlash[i] = 0
	}
	for rm := 0; rm < MaxRooms; rm++ {
		e.RoomFlash[rm] = 0
	}
	e.UndoEvents++
	e.recomputeBoard(false)
	e.Settled = false
	e.syncBuffers()
	return true
}

func (e *Engine) findConflict(idx int) (alertKind int, conflictIdx int) {
	cl := e.Cells[idx]
	if cl.Kind == CellPillar || cl.Kind == CellGiven {
		return AlertLockedCell, idx
	}
	n := e.GridN
	r, c := cl.Row, cl.Col
	for dr := -1; dr <= 1; dr++ {
		rr := r + dr
		if rr < 0 || rr >= n {
			continue
		}
		for dc := -1; dc <= 1; dc++ {
			if dr == 0 && dc == 0 {
				continue
			}
			cc := c + dc
			if cc < 0 || cc >= n {
				continue
			}
			nb := rr*n + cc
			if e.Cells[nb].Mark == MarkPrism {
				return AlertTouching, nb
			}
		}
	}
	if e.RowPlaced[r] >= 2 {
		return AlertRowFull, idx
	}
	if e.ColPlaced[c] >= 2 {
		return AlertColFull, idx
	}
	if e.Rooms[cl.RoomID].Placed >= e.Rooms[cl.RoomID].Quota {
		return AlertRoomFull, idx
	}
	return AlertNone, -1
}

func (e *Engine) canPlaceWithLink(idx int) (bool, int, int) {
	ak, cf := e.findConflict(idx)
	if ak != AlertNone {
		return false, ak, cf
	}
	p := e.Cells[idx].LinkPartner
	if p >= 0 {
		if adjacentCells(idx, p, e.GridN) {
			return false, AlertLinkedBlocked, p
		}
		ak2, cf2 := e.findConflict(p)
		if ak2 != AlertNone {
			return false, AlertLinkedBlocked, cf2
		}
		cA, cB := e.Cells[idx], e.Cells[p]
		if cA.Row == cB.Row && e.RowPlaced[cA.Row]+2 > 2 {
			return false, AlertLinkedBlocked, p
		}
		if cA.Col == cB.Col && e.ColPlaced[cA.Col]+2 > 2 {
			return false, AlertLinkedBlocked, p
		}
		if cA.RoomID == cB.RoomID && e.Rooms[cA.RoomID].Placed+2 > e.Rooms[cA.RoomID].Quota {
			return false, AlertLinkedBlocked, p
		}
	}
	return true, AlertNone, -1
}

func (e *Engine) recomputeBoard(emitEvents bool) {
	n := e.GridN
	total := n * n
	var prevRowFull [MaxGridDim]bool
	var prevColFull [MaxGridDim]bool
	var prevRoomFull [MaxRooms]bool
	for i := 0; i < n; i++ {
		prevRowFull[i] = e.RowPlaced[i] == 2
		prevColFull[i] = e.ColPlaced[i] == 2
		e.RowPlaced[i] = 0
		e.ColPlaced[i] = 0
	}
	for rm := 0; rm < e.RoomCount; rm++ {
		prevRoomFull[rm] = e.Rooms[rm].Placed == e.Rooms[rm].Quota
		e.Rooms[rm].Placed = 0
	}

	e.PlacedTotal = 0
	e.ActiveMarks = 0
	for i := 0; i < total; i++ {
		cl := &e.Cells[i]
		cl.AutoCross = false
		if cl.Kind == CellGiven {
			cl.Mark = MarkPrism
		} else if cl.Mark != MarkEmpty {
			e.ActiveMarks++
		}
		if cl.Mark == MarkPrism {
			e.RowPlaced[cl.Row]++
			e.ColPlaced[cl.Col]++
			e.Rooms[cl.RoomID].Placed++
			e.PlacedTotal++
		}
	}

	e.SatisfiedRooms = 0
	newlySatisfied := false
	for rm := 0; rm < e.RoomCount; rm++ {
		if e.Rooms[rm].Placed == e.Rooms[rm].Quota {
			e.SatisfiedRooms++
			if emitEvents && !prevRoomFull[rm] {
				e.RoomFlash[rm] = 0.75
				newlySatisfied = true
			}
		} else {
			e.RoomFlash[rm] = 0
		}
	}
	if emitEvents {
		for i := 0; i < n; i++ {
			if e.RowPlaced[i] == 2 && !prevRowFull[i] {
				e.RowFlash[i] = 0.65
				newlySatisfied = true
			}
			if e.ColPlaced[i] == 2 && !prevColFull[i] {
				e.ColFlash[i] = 0.65
				newlySatisfied = true
			}
		}
		if newlySatisfied {
			e.SatisfyEvents++
		}
	}

	if !e.AutoCrossoutDisabled {
		for i := 0; i < total; i++ {
			if e.Cells[i].Mark == MarkEmpty && e.Cells[i].Kind != CellPillar {
				ok, _, _ := e.canPlaceWithLink(i)
				if !ok {
					e.Cells[i].AutoCross = true
				}
			}
		}
	}

	// Victory check
	if e.Phase == core.PhasePlaying && e.PlacedTotal == 2*n {
		won := true
		for i := 0; i < n; i++ {
			if e.RowPlaced[i] != 2 || e.ColPlaced[i] != 2 {
				won = false
				break
			}
		}
		for rm := 0; rm < e.RoomCount && won; rm++ {
			if e.Rooms[rm].Placed != e.Rooms[rm].Quota {
				won = false
			}
		}
		for i := 0; i < total && won; i++ {
			if e.Cells[i].Mark != MarkPrism {
				continue
			}
			for j := i + 1; j < total; j++ {
				if e.Cells[j].Mark == MarkPrism && adjacentCells(i, j, n) {
					won = false
					break
				}
			}
		}
		for pi := 0; pi < e.PairCount && won; pi++ {
			pr := e.Pairs[pi]
			if e.Cells[pr.A].Mark != e.Cells[pr.B].Mark {
				won = false
			}
		}
		if won {
			e.Phase = core.PhaseComplete
			e.VictoryT = 0.001
			e.HintCell = -1
			e.HintAction = HintNone
			e.HintPulseTimer = 0
			e.AlertKind = AlertNone
			e.AlertTimer = 0
			e.CompleteEvents++
		}
	}
}

func (e *Engine) setAlert(kind int, flashCellA, flashCellB int) {
	e.AlertKind = kind
	e.AlertTimer = 2.0
	e.BlockedEvents++
	if flashCellA >= 0 && flashCellA < e.GridN*e.GridN {
		e.Cells[flashCellA].FlashTimer = 0.65
	}
	if flashCellB >= 0 && flashCellB < e.GridN*e.GridN {
		e.Cells[flashCellB].FlashTimer = 0.65
	}
	e.Settled = false
}

// TapNode performs direct 1-tap Star Prism placement on Empty cells,
// or clears an active ManualCross / Prism back to Empty (guardrailed).
func (e *Engine) TapNode(idx int) bool {
	if e.Phase != core.PhasePlaying || idx < 0 || idx >= e.GridN*e.GridN {
		return false
	}
	cl := &e.Cells[idx]
	if cl.Kind == CellPillar || cl.Kind == CellGiven {
		e.setAlert(AlertLockedCell, idx, -1)
		e.syncBuffers()
		return false
	}
	p := cl.LinkPartner

	switch cl.Mark {
	case MarkEmpty:
		ok, ak, cf := e.canPlaceWithLink(idx)
		if !ok {
			e.setAlert(ak, idx, cf)
			e.syncBuffers()
			return false
		}
		e.pushUndo()
		cl.Mark = MarkPrism
		if p >= 0 {
			e.Cells[p].Mark = MarkPrism
			e.SecondaryEvents++
		} else {
			e.PrimaryEvents++
		}
		if e.HintCell == idx || (p >= 0 && e.HintCell == p) {
			e.HintCell = -1
			e.HintAction = HintNone
			e.HintPulseTimer = 0
		}
	case MarkManualCross:
		e.pushUndo()
		cl.Mark = MarkEmpty
		if p >= 0 && e.Cells[p].Mark == MarkManualCross {
			e.Cells[p].Mark = MarkEmpty
		}
		e.RemoveEvents++
	case MarkPrism:
		e.pushUndo()
		cl.Mark = MarkEmpty
		if p >= 0 {
			e.Cells[p].Mark = MarkEmpty
		}
		e.RemoveEvents++
		if (e.HintCell == idx || (p >= 0 && e.HintCell == p)) && e.HintAction == HintRemoveConflict {
			e.HintCell = -1
			e.HintAction = HintNone
			e.HintPulseTimer = 0
		}
	}

	e.AlertKind = AlertNone
	e.AlertTimer = 0
	e.recomputeBoard(true)
	e.Settled = false
	e.syncBuffers()
	return true
}

func (e *Engine) TapWorld(wx, wz float32) bool {
	idx := e.cellAtWorld(wx, wz)
	if idx < 0 {
		return false
	}
	return e.TapNode(idx)
}

// RightClickWorld toggles ManualCross on empty/cross cells or clears an active Prism.
func (e *Engine) RightClickWorld(wx, wz float32) bool {
	if e.Phase != core.PhasePlaying {
		return false
	}
	idx := e.cellAtWorld(wx, wz)
	if idx < 0 {
		return false
	}
	cl := &e.Cells[idx]
	if cl.Kind == CellPillar || cl.Kind == CellGiven {
		e.setAlert(AlertLockedCell, idx, -1)
		e.syncBuffers()
		return false
	}
	e.pushUndo()
	p := cl.LinkPartner
	if cl.Mark == MarkPrism || cl.Mark == MarkManualCross {
		if cl.Mark == MarkPrism && e.HintCell == idx && e.HintAction == HintRemoveConflict {
			e.HintCell = -1
			e.HintAction = HintNone
			e.HintPulseTimer = 0
		}
		cl.Mark = MarkEmpty
		if p >= 0 {
			e.Cells[p].Mark = MarkEmpty
		}
	} else {
		cl.Mark = MarkManualCross
		if p >= 0 {
			e.Cells[p].Mark = MarkManualCross
		}
	}
	e.RemoveEvents++
	e.recomputeBoard(false)
	e.Settled = false
	e.syncBuffers()
	return true
}

func (e *Engine) HoverWorld(wx, wz float32) (int, int) {
	if e.Phase != core.PhasePlaying {
		e.HoveredCell = -1
		e.HoveredRoom = -1
		e.syncBuffers()
		return 0, -1
	}
	idx := e.cellAtWorld(wx, wz)
	if idx == e.HoveredCell {
		if idx >= 0 {
			return 1, idx
		}
		return 0, -1
	}
	e.HoveredCell = idx
	if idx >= 0 {
		e.HoveredRoom = e.Cells[idx].RoomID
		e.Settled = false
		e.syncBuffers()
		return 1, idx
	}
	e.HoveredRoom = -1
	e.Settled = false
	e.syncBuffers()
	return 0, -1
}

func (e *Engine) paintCrossCell(idx, mark int) bool {
	if idx < 0 || idx >= e.GridN*e.GridN {
		return false
	}
	cl := &e.Cells[idx]
	if cl.Kind == CellPillar || cl.Kind == CellGiven || cl.Mark == MarkPrism || cl.Mark == mark {
		return false
	}
	if !e.DragPushedUndo {
		e.pushUndo()
		e.DragPushedUndo = true
	}
	cl.Mark = mark
	if p := cl.LinkPartner; p >= 0 && e.Cells[p].Mark != MarkPrism {
		e.Cells[p].Mark = mark
	}
	return true
}

func (e *Engine) BeginDrag(wx, wz float32) int {
	if e.Phase != core.PhasePlaying {
		return -1
	}
	idx := e.cellAtWorld(wx, wz)
	if idx < 0 {
		return -1
	}
	e.DragActive = true
	e.DragStartCell = idx
	e.DragLastCell = idx
	e.DragPainting = false
	e.DragPushedUndo = false
	if e.Cells[idx].Mark == MarkManualCross {
		e.DragPaintMark = MarkEmpty
	} else {
		e.DragPaintMark = MarkManualCross
	}
	return idx
}

// HoldDrag activates long-press × marker painting on the pressed starting tile.
func (e *Engine) HoldDrag() bool {
	if !e.DragActive || e.Phase != core.PhasePlaying || e.DragPainting {
		return false
	}
	e.DragPainting = true
	if e.paintCrossCell(e.DragStartCell, e.DragPaintMark) {
		e.RemoveEvents++
		e.recomputeBoard(false)
		e.Settled = false
		e.syncBuffers()
		return true
	}
	return false
}

func (e *Engine) UpdateDrag(wx, wz float32) int {
	if !e.DragActive || e.Phase != core.PhasePlaying {
		return -1
	}
	cur := e.cellAtWorld(wx, wz)
	if cur < 0 || cur == e.DragLastCell {
		return -1
	}
	e.DragLastCell = cur
	changed := false
	if !e.DragPainting {
		e.DragPainting = true
		if e.paintCrossCell(e.DragStartCell, e.DragPaintMark) {
			changed = true
		}
	}
	if e.paintCrossCell(cur, e.DragPaintMark) {
		changed = true
	}
	if changed {
		e.RemoveEvents++
		e.recomputeBoard(false)
		e.Settled = false
		e.syncBuffers()
		return cur
	}
	return -1
}

func (e *Engine) EndDrag(wx, wz float32) bool {
	if !e.DragActive {
		return false
	}
	wasPainting := e.DragPainting
	pushed := e.DragPushedUndo
	startCell := e.DragStartCell
	e.DragActive = false
	e.DragStartCell = -1
	e.DragLastCell = -1
	e.DragPainting = false
	e.DragPushedUndo = false
	if !wasPainting {
		return e.TapNode(startCell)
	}
	return pushed
}

// RestoreEdge restores cell i's saved mark state across reloads (edges telemetry compatibility).
func (e *Engine) RestoreEdge(idx, mark int) {
	if idx < 0 || idx >= e.GridN*e.GridN {
		return
	}
	if e.Cells[idx].Kind == CellPillar || e.Cells[idx].Kind == CellGiven {
		return
	}
	if mark < MarkEmpty || mark > MarkPrism {
		mark = MarkEmpty
	}
	e.Cells[idx].Mark = mark
	if mark != MarkEmpty {
		e.Cells[idx].AnimProg = 1
	} else {
		e.Cells[idx].AnimProg = 0
	}
}

// FinishRestore finalizes restored board state and restores HintCount.
func (e *Engine) FinishRestore(hintCount int) {
	if hintCount < 0 {
		hintCount = 0
	}
	e.HintCount = hintCount
	for i := 0; i < MaxGridDim; i++ {
		e.RowFlash[i] = 0
		e.ColFlash[i] = 0
	}
	for rm := 0; rm < MaxRooms; rm++ {
		e.RoomFlash[rm] = 0
	}
	e.recomputeBoard(false)
	e.Settled = !e.isAnimating()
	e.syncBuffers()
}
