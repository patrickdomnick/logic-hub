package steps

import "logic-hub/sim/core"

// Engine owns the complete Steps simulation state and flat GPU/telemetry buffers.
// Zero heap allocations in Step().
type Engine struct {
	Phase      int
	Mode       int
	LevelIndex int
	Seed       uint32
	MechMask   uint32
	ThemeIdx   int
	SolarHour  float32

	Cols           int
	Rows           int
	CellCount      int
	EdgeCount      int
	WalkableCount  int
	NumberCount    int
	ExitCell       int
	ExitDir        int
	ShownStartCell int // >= 0 on guided levels, -1 on Start-free levels

	CellSize     float32
	BoardOriginX float32
	BoardOriginZ float32
	BoardHalfW   float32
	BoardHalfH   float32

	Cells [MaxCells]CellState
	Edges [MaxEdges]EdgeState

	// Solver-backed unique solution (used exclusively by ComputeNextHint & tests, never in render_sync!)
	SolutionEdges [MaxEdges]bool
	SolutionPath  [MaxCells]int

	// Runtime interaction state
	AutoCrossoutDisabled bool
	DragActive           bool
	DragCrossMode        bool // true when 260ms hold switches drag into painting × seam marks
	DragCrossTargetState int  // EdgeManualCross or EdgeEmpty
	DragLastCell         int
	DragPrevCell         int
	DragEdgeLast         int
	DragBlockedEdge      int
	DragStrokeOpen       bool
	DragStepCount        int
	DragTargetClue       int
	DragOriginCell       int // Number cell the current active drag originates from (-1 when none/released)
	DragOriginRem        int // Live turns left for DragOriginCell during active drag (-1=none, -2=deadEnd/overshoot, 0..7=rem)
	HoveredCell          int
	HoveredEdge          int
	SelectedCell         int

	// Visual-only Hint & Alert state
	HintEdge       int
	HintAct        int
	HintPulseTimer float32
	HintCount      int
	AlertKind      int
	AlertTimer     float32

	// Progress & animation timers
	ProgressDone   int
	ProgressTotal  int
	ActiveLinks    int
	LastRemCue     int // 0=none, 1..7 => rem=0..6 tiles left on current node, 11..17 => 1..7 steps back from Exit
	PrevErrorCount int
	ShockProgress  float32
	VictoryTimer   float32
	Settled        bool

	// Undo stack
	UndoStack [MaxUndo]UndoSnapshot
	UndoCount int

	// Audio event counters
	AudioPrimarySeq   uint32
	AudioSecondarySeq uint32
	AudioRemoveSeq    uint32
	AudioSatisfySeq   uint32
	AudioBlockedSeq   uint32
	AudioUndoSeq      uint32
	AudioHintSeq      uint32
	AudioVictorySeq   uint32

	// Reusable scratch analysis struct (zero alloc)
	analysis AnalysisResult

	// Flat GPU & telemetry buffers
	Scene         [SceneFloats]float32
	State         [core.StateFloats]float32
	NodeTelemetry [NodeTelemetryFloats]float32
	EdgeTelemetry [EdgeTelemetryFloats]float32
	PropTelemetry [PropTelemetryFloats]float32
}

// Reset initializes the engine to Level 1 at midday.
func (e *Engine) Reset() {
	if e.SolarHour <= 0 {
		e.SolarHour = 14.5
	}
	e.LoadLevel(0)
}

// SetOption sets runtime boolean options (OptionAutoCrossout = 1).
func (e *Engine) SetOption(key, val int) {
	if key == OptionAutoCrossout {
		e.AutoCrossoutDisabled = val == 0
		e.recomputeBoard(false)
		e.syncBuffers()
	}
}

// LoadLevel loads a 0-based sequential Steps level (0..99 curated, 100+ endless).
func (e *Engine) LoadLevel(idx int) {
	if idx < 0 {
		idx = 0
	}
	spec := LevelSpecForIndex(idx)
	e.Mode = core.ModeSequence
	e.LevelIndex = idx
	e.Seed = spec.Seed
	e.MechMask = spec.MechMask

	gen := GeneratePuzzle(spec)
	e.applyGenerated(&gen)
}

// LoadDaily loads the deterministic UTC daily Steps puzzle for YYYYMMDD.
func (e *Engine) LoadDaily(dateKey uint32) {
	spec := DailySpecForDate(dateKey)
	e.Mode = core.ModeDaily
	e.LevelIndex = 0
	e.Seed = spec.Seed
	e.MechMask = spec.MechMask

	gen := GeneratePuzzle(spec)
	e.applyGenerated(&gen)
}

func (e *Engine) applyGenerated(gen *BoardGen) {
	cols, rows := gen.Cols, gen.Rows
	if cols < 2 {
		cols = 2
	}
	if cols > MaxGridDim {
		cols = MaxGridDim
	}
	if rows < 2 {
		rows = 2
	}
	if rows > MaxGridDim {
		rows = MaxGridDim
	}

	e.Cols = cols
	e.Rows = rows
	e.CellCount = cols * rows
	e.EdgeCount = edgeCountFor(cols, rows)
	e.WalkableCount = gen.WalkableCount
	e.NumberCount = gen.NumberCount
	e.ExitCell = gen.ExitCell
	e.ExitDir = gen.ExitDir
	e.ShownStartCell = gen.ShownStartCell
	e.MechMask = gen.MechMask
	e.SolutionEdges = gen.SolutionEdges
	e.SolutionPath = gen.SolutionPath

	// Compute world framing consistent with Bridges/Chambers/Trails camera
	maxSpan := float32(cols)
	if float32(rows) > maxSpan {
		maxSpan = float32(rows)
	}
	e.CellSize = 3.85 / maxSpan
	if e.CellSize > 0.82 {
		e.CellSize = 0.82
	}
	e.BoardHalfW = float32(cols) * e.CellSize * 0.5
	e.BoardHalfH = float32(rows) * e.CellSize * 0.5
	e.BoardOriginX = -e.BoardHalfW
	e.BoardOriginZ = -e.BoardHalfH + 0.04

	// Initialize cells
	for i := 0; i < MaxCells; i++ {
		e.Cells[i] = CellState{}
	}
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			idx := cellIdx(cols, c, r)
			e.Cells[idx] = CellState{
				Col:        c,
				Row:        r,
				Kind:       gen.CellKind[idx],
				Clue:       gen.Clues[idx],
				ChevronDir: gen.Chevrons[idx],
				WorldX:     e.BoardOriginX + (float32(c)+0.5)*e.CellSize,
				WorldZ:     e.BoardOriginZ + (float32(r)+0.5)*e.CellSize,
			}
		}
	}

	// Initialize interior edges
	for i := 0; i < MaxEdges; i++ {
		e.Edges[i] = EdgeState{}
	}
	for r := 0; r < rows; r++ {
		for c := 0; c < cols-1; c++ {
			ei := hEdgeIdx(cols, c, r)
			a := cellIdx(cols, c, r)
			b := cellIdx(cols, c+1, r)
			e.Edges[ei] = EdgeState{
				CellA:      a,
				CellB:      b,
				IsVertical: false,
				Kind:       gen.EdgeKind[ei],
				MidX:       (e.Cells[a].WorldX + e.Cells[b].WorldX) * 0.5,
				MidZ:       (e.Cells[a].WorldZ + e.Cells[b].WorldZ) * 0.5,
			}
		}
	}
	for r := 0; r < rows-1; r++ {
		for c := 0; c < cols; c++ {
			ei := vEdgeIdx(cols, rows, c, r)
			a := cellIdx(cols, c, r)
			b := cellIdx(cols, c, r+1)
			e.Edges[ei] = EdgeState{
				CellA:      a,
				CellB:      b,
				IsVertical: true,
				Kind:       gen.EdgeKind[ei],
				MidX:       (e.Cells[a].WorldX + e.Cells[b].WorldX) * 0.5,
				MidZ:       (e.Cells[a].WorldZ + e.Cells[b].WorldZ) * 0.5,
			}
		}
	}

	e.Phase = core.PhasePlaying
	e.SelectedCell = -1
	e.HoveredCell = -1
	e.HoveredEdge = -1
	e.DragActive = false
	e.DragCrossMode = false
	e.DragLastCell = -1
	e.DragPrevCell = -1
	e.DragEdgeLast = -1
	e.DragBlockedEdge = -1
	e.DragStrokeOpen = false
	e.DragStepCount = 0
	e.DragTargetClue = 0
	e.DragOriginCell = -1
	e.DragOriginRem = -1
	e.HintEdge = -1
	e.HintAct = HintNone
	e.HintPulseTimer = 0
	e.HintCount = 0
	e.AlertKind = AlertNone
	e.AlertTimer = 0
	e.UndoCount = 0
	e.LastRemCue = 0
	e.PrevErrorCount = 0
	e.ShockProgress = 0
	e.VictoryTimer = 0
	e.Settled = false

	e.recomputeBoard(false)
	e.syncBuffers()
}

// RestartLevel clears all player-drawn links and marks on the current board.
func (e *Engine) RestartLevel() {
	if e.EdgeCount == 0 {
		return
	}
	for ei := 0; ei < e.EdgeCount; ei++ {
		e.Edges[ei].State = EdgeEmpty
		e.Edges[ei].AnimProg = 0
		e.Edges[ei].FlashTimer = 0
		e.Edges[ei].OnVictory = false
	}
	for i := 0; i < e.CellCount; i++ {
		e.Cells[i].AnimPop = 0
		e.Cells[i].SatFlashTimer = 0
	}
	e.Phase = core.PhasePlaying
	e.DragActive = false
	e.DragCrossMode = false
	e.DragLastCell = -1
	e.DragPrevCell = -1
	e.DragEdgeLast = -1
	e.DragBlockedEdge = -1
	e.DragStrokeOpen = false
	e.DragStepCount = 0
	e.DragTargetClue = 0
	e.DragOriginCell = -1
	e.DragOriginRem = -1
	e.HintEdge = -1
	e.HintAct = HintNone
	e.HintPulseTimer = 0
	e.HintCount = 0
	e.AlertKind = AlertNone
	e.AlertTimer = 0
	e.UndoCount = 0
	e.LastRemCue = 0
	e.PrevErrorCount = 0
	e.ShockProgress = 0
	e.VictoryTimer = 0
	e.Settled = false

	e.recomputeBoard(false)
	e.syncBuffers()
}

// SetTheme changes the active palette index (0..3).
func (e *Engine) SetTheme(idx int) {
	if idx < 0 || idx >= len(core.ThemePalettes) {
		idx = 0
	}
	e.ThemeIdx = idx
	e.syncBuffers()
}

// SetTimeOfDayHours updates the 24-hour solar lighting curve.
func (e *Engine) SetTimeOfDayHours(hours float32) {
	for hours < 0 {
		hours += 24
	}
	for hours >= 24 {
		hours -= 24
	}
	e.SolarHour = hours
	e.syncBuffers()
}

// ComputeHint requests one visual-only solver hint.
func (e *Engine) ComputeHint() int {
	if e.Phase == core.PhaseComplete {
		return -1
	}
	edgeIdx, action := e.ComputeNextHint()
	if edgeIdx < 0 || action == HintNone {
		return -1
	}
	e.HintEdge = edgeIdx
	e.HintAct = action
	e.HintPulseTimer = 4.2
	e.HintCount++
	e.AudioHintSeq++
	e.Settled = false
	e.syncBuffers()
	return edgeIdx
}

// recomputeBoard evaluates causal board state, auto-crossout, stale cross cleanup,
// satisfaction waves, mistake audio, and victory.
func (e *Engine) recomputeBoard(emitAudio bool) {
	var prevSat [MaxCells]bool
	for i := 0; i < e.CellCount; i++ {
		prevSat[i] = e.Cells[i].Satisfied
	}

	e.analyzeBoard(&e.analysis)
	a := &e.analysis

	// Update per-cell degrees & causal visual state
	for i := 0; i < e.CellCount; i++ {
		e.Cells[i].Degree = 0
	}
	for ei := 0; ei < e.EdgeCount; ei++ {
		if e.Edges[ei].State == EdgePath {
			e.Cells[e.Edges[ei].CellA].Degree++
			e.Cells[e.Edges[ei].CellB].Degree++
		}
		e.Edges[ei].Satisfied = a.EdgeSatisfied[ei]
		e.Edges[ei].ErrorFlag = a.EdgeError[ei]
		e.Edges[ei].FlowCode = a.EdgeFlowCode[ei]
		e.Edges[ei].AutoCross = false
	}

	// Auto-clear any stale manual × marks on seams whose adjacent cell is now at max degree
	// (so stray × crosses never linger on completed or closed-off tiles).
	for ei := 0; ei < e.EdgeCount; ei++ {
		if e.Edges[ei].State == EdgeManualCross {
			ca, cb := e.Edges[ei].CellA, e.Edges[ei].CellB
			if e.cellAtMaxDegree(ca) || e.cellAtMaxDegree(cb) || a.Solved {
				e.Edges[ei].State = EdgeEmpty
			}
		}
	}

	var newlySatNums [MaxCells]bool
	newlySatisfied := false
	for i := 0; i < e.CellCount; i++ {
		e.Cells[i].Satisfied = a.CellSatisfied[i]
		e.Cells[i].ErrorFlag = a.CellError[i]
		e.Cells[i].MatchedSteps = a.CellMatched[i]
		e.Cells[i].DrawnSteps = a.CellDrawnSteps[i]
		e.Cells[i].StepIndex = a.CellStepIdx[i]
		e.Cells[i].TipBadge = a.CellTipBadge[i]
		e.Cells[i].Visited = a.CellVisited[i]
		e.Cells[i].PathOrder = a.CellOrder[i]
		if e.Cells[i].Kind == CellNumber && e.Cells[i].Satisfied && !prevSat[i] {
			e.Cells[i].SatFlashTimer = 0.85
			newlySatNums[i] = true
			newlySatisfied = true
		}
	}

	// Cascading golden flash wave along every edge of any newly completed leg!
	if newlySatisfied {
		for ei := 0; ei < e.EdgeCount; ei++ {
			owner := a.EdgeLegOwner[ei]
			if owner >= 0 && owner < MaxCells && newlySatNums[owner] {
				e.Edges[ei].FlashTimer = 0.85
			}
		}
		e.Settled = false
	}

	// Auto-Crossout: dot unused open seams around cells already at max degree
	// (degree 2 for normal cells, degree 1 for ExitCell or marked ShownStartCell).
	if !e.AutoCrossoutDisabled && e.Phase == core.PhasePlaying {
		for ei := 0; ei < e.EdgeCount; ei++ {
			if e.Edges[ei].Kind != EdgeOpen || e.Edges[ei].State != EdgeEmpty {
				continue
			}
			ca, cb := e.Edges[ei].CellA, e.Edges[ei].CellB
			if e.cellAtMaxDegree(ca) || e.cellAtMaxDegree(cb) {
				e.Edges[ei].AutoCross = true
			}
		}
	}

	e.ProgressDone = a.SatisfiedNums
	e.ProgressTotal = a.TotalNums
	e.ActiveLinks = a.ActiveLinks

	// Refresh live drag step-counter readout and invariant moves-left audio cue
	e.refreshDragStepReadout()
	if e.DragActive && e.DragOriginCell >= 0 && e.DragOriginRem >= 0 && e.DragOriginRem <= 6 {
		e.LastRemCue = e.DragOriginRem + 1
	}

	// Clear active hint once the player follows it
	if e.HintEdge >= 0 {
		if (e.HintAct == HintAddLink && e.Edges[e.HintEdge].State == EdgePath) ||
			(e.HintAct == HintRemoveLink && e.Edges[e.HintEdge].State != EdgePath) {
			e.HintEdge = -1
			e.HintAct = HintNone
			e.HintPulseTimer = 0
		}
	}

	// Emit unmistakable audio + HUD alert whenever a move introduces a rule conflict or dead end
	hasAnyError := a.HasLoop || a.HasChevronErr || a.HasWrongSteps || a.HasDeadEnd
	newErrorTriggered := hasAnyError && a.ErrorCount > e.PrevErrorCount
	e.PrevErrorCount = a.ErrorCount

	if emitAudio {
		if a.HasLoop {
			e.setAlert(AlertClosedLoop)
		} else if a.HasChevronErr {
			e.setAlert(AlertChevron)
		} else if a.HasWrongSteps {
			e.setAlert(AlertWrongSteps)
		} else if a.HasDeadEnd {
			e.setAlert(AlertDeadEnd)
		} else if e.AlertKind >= AlertWrongSteps {
			e.AlertKind = AlertNone
			e.AlertTimer = 0
		}
		if newErrorTriggered {
			e.AudioBlockedSeq++
		}
	}

	// Check victory
	if a.Solved && e.Phase == core.PhasePlaying {
		e.Phase = core.PhaseComplete
		e.DragActive = false
		e.DragCrossMode = false
		e.DragLastCell = -1
		e.HintEdge = -1
		e.HintAct = HintNone
		e.HintPulseTimer = 0
		e.AlertKind = AlertNone
		e.AlertTimer = 0
		e.ShockProgress = 0.001
		e.VictoryTimer = 1.8
		for ei := 0; ei < e.EdgeCount; ei++ {
			e.Edges[ei].OnVictory = e.Edges[ei].State == EdgePath
			e.Edges[ei].AutoCross = false
			if e.Edges[ei].State == EdgePath {
				e.Edges[ei].FlashTimer = 0.95
			}
		}
		if emitAudio {
			e.AudioVictorySeq++
		}
	} else if newlySatisfied && emitAudio {
		e.AudioSatisfySeq++
	}
}

func (e *Engine) cellMaxDegree(cell int) int {
	if cell == e.ExitCell || (e.ShownStartCell >= 0 && cell == e.ShownStartCell) {
		return 1
	}
	return 2
}

func (e *Engine) cellAtMaxDegree(cell int) bool {
	return e.Cells[cell].Degree >= e.cellMaxDegree(cell)
}

func (e *Engine) setAlert(kind int) {
	e.AlertKind = kind
	e.AlertTimer = 2.4
	e.Settled = false
}

// Step advances visual spring animations and timers with zero heap allocations.
// Sets Settled = true once all timers decay so Battery Saver hits true 0-FPS idle.
func (e *Engine) Step(dt float32) {
	if dt < 0 {
		dt = 0
	}
	if dt > 0.05 {
		dt = 0.05
	}

	active := false

	for ei := 0; ei < e.EdgeCount; ei++ {
		ed := &e.Edges[ei]
		var target float32
		if ed.State == EdgePath {
			target = 1.0
		}
		if ed.AnimProg != target {
			if ed.AnimProg < target {
				ed.AnimProg += dt * 9.0
				if ed.AnimProg > target {
					ed.AnimProg = target
				}
			} else {
				ed.AnimProg -= dt * 10.0
				if ed.AnimProg < target {
					ed.AnimProg = target
				}
			}
			if ed.AnimProg != target {
				active = true
			}
		}
		if ed.FlashTimer > 0 {
			ed.FlashTimer -= dt
			if ed.FlashTimer < 0 {
				ed.FlashTimer = 0
			} else {
				active = true
			}
		}
	}

	for i := 0; i < e.CellCount; i++ {
		c := &e.Cells[i]
		var popTarget float32
		if c.Visited || c.Satisfied {
			popTarget = 1.0
		}
		if c.AnimPop != popTarget {
			if c.AnimPop < popTarget {
				c.AnimPop += dt * 8.0
				if c.AnimPop > popTarget {
					c.AnimPop = popTarget
				}
			} else {
				c.AnimPop -= dt * 9.0
				if c.AnimPop < popTarget {
					c.AnimPop = popTarget
				}
			}
			if c.AnimPop != popTarget {
				active = true
			}
		}
		if c.SatFlashTimer > 0 {
			c.SatFlashTimer -= dt
			if c.SatFlashTimer < 0 {
				c.SatFlashTimer = 0
			} else {
				active = true
			}
		}
	}

	if e.HintPulseTimer > 0 {
		e.HintPulseTimer -= dt
		if e.HintPulseTimer <= 0 {
			e.HintPulseTimer = 0
			e.HintEdge = -1
			e.HintAct = HintNone
		} else {
			active = true
		}
	}

	if e.AlertTimer > 0 {
		e.AlertTimer -= dt
		if e.AlertTimer <= 0 {
			e.AlertTimer = 0
			e.AlertKind = AlertNone
		} else {
			active = true
		}
	}

	if e.ShockProgress > 0 && e.ShockProgress < 1.0 {
		e.ShockProgress += dt * 1.15
		if e.ShockProgress >= 1.0 {
			e.ShockProgress = 1.0
		} else {
			active = true
		}
	}

	if e.VictoryTimer > 0 {
		e.VictoryTimer -= dt
		if e.VictoryTimer < 0 {
			e.VictoryTimer = 0
		} else {
			active = true
		}
	}

	e.Settled = !active && !e.DragActive
	e.syncBuffers()
}
