package trails

import "logic-hub/sim/core"

// Engine owns the deterministic, zero-allocation Trails simulation.
type Engine struct {
	Mode       int
	LevelIndex int
	Seed       uint32
	MechMask   uint32
	GridN      int
	CellSize   float32
	BoardHalfW float32
	BoardHalfH float32
	BoardOffZ  float32
	ThemeIdx   int
	SolarHour  float32

	AutoCrossoutDisabled bool

	Phase      int
	FrameCount int
	ElapsedSec float32
	VictoryT   float32
	Settled    bool

	Cells [MaxCells]CellState
	Verts [MaxVerts]VertState
	Edges [MaxEdges]EdgeState

	Prob     SolverBoard
	Solution [MaxEdges]bool

	UndoCount int
	UndoStack [MaxUndo]UndoSnapshot

	HintCount      int
	HintEdge       int
	HintAction     int
	HintPulseTimer float32

	SelectedEdge  int
	HoveredCell   int
	HoveredEdge   int
	ProgressDone  int
	ProgressTotal int
	ActiveTrails  int
	ActiveMarks   int

	AlertKind  int
	AlertTimer float32

	DragActive        bool
	DragStartEdge     int
	DragLastEdge      int
	DragAnchorVert    int
	DragStartX        float32
	DragStartZ        float32
	DragPrevX         float32
	DragPrevZ         float32
	DragTracing       bool
	DragHolding       bool
	DragPaintState    int
	DragHoldState     int
	DragHasPaintState bool
	DragPushedUndo    bool

	// Monotonic audio counters (slots 16..23)
	PrimaryEvents   int
	SecondaryEvents int
	RemoveEvents    int
	SatisfyEvents   int
	BlockedEvents   int
	UndoEvents      int
	HintEvents      int
	CompleteEvents  int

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

// SetOption sets runtime boolean options (e.g. Auto-Crossout).
func (e *Engine) SetOption(key, val int) {
	if key == OptionAutoCrossout {
		e.AutoCrossoutDisabled = val == 0
		e.recomputeBoard(false)
		e.syncBuffers()
	}
}

// LoadLevel loads a 0-based sequential Trails level (0..99 curated, 100+ endless).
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

// LoadDaily loads the deterministic UTC daily Trails puzzle for YYYYMMDD.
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
	n := gen.GridN
	if n < 3 {
		n = 3
	}
	if n > MaxGridDim {
		n = MaxGridDim
	}
	e.GridN = n
	e.Prob = gen.toSolverBoard()
	e.Solution = gen.Solution

	e.CellSize = 3.84 / float32(n)
	if e.CellSize > 1.05 {
		e.CellSize = 1.05
	}
	e.BoardHalfW = float32(n) * e.CellSize * 0.5
	e.BoardHalfH = float32(n) * e.CellSize * 0.5
	e.BoardOffZ = 0.04

	e.Phase = core.PhasePlaying
	e.FrameCount = 0
	e.ElapsedSec = 0
	e.VictoryT = 0
	e.UndoCount = 0
	e.HintCount = 0
	e.HintEdge = -1
	e.HintAction = HintNone
	e.HintPulseTimer = 0
	e.SelectedEdge = -1
	e.HoveredCell = -1
	e.HoveredEdge = -1
	e.AlertKind = AlertNone
	e.AlertTimer = 0
	e.DragActive = false
	e.DragStartEdge = -1
	e.DragLastEdge = -1
	e.DragAnchorVert = -1
	e.DragTracing = false
	e.DragHolding = false
	e.DragHasPaintState = false
	e.DragPushedUndo = false

	totalCells := n * n
	for i := 0; i < MaxCells; i++ {
		e.Cells[i] = CellState{}
	}
	for i := 0; i < totalCells; i++ {
		r, c := i/n, i%n
		wx := (float32(c) - float32(n-1)*0.5) * e.CellSize
		wz := (float32(r)-float32(n-1)*0.5)*e.CellSize + e.BoardOffZ
		e.Cells[i] = CellState{
			Col:    c,
			Row:    r,
			Clue:   gen.Clues[i],
			Kind:   gen.CellKind[i],
			WorldX: wx,
			WorldZ: wz,
		}
	}

	vTotal := vertCountFor(n)
	stride := n + 1
	for i := 0; i < MaxVerts; i++ {
		e.Verts[i] = VertState{}
	}
	for v := 0; v < vTotal; v++ {
		vr, vc := v/stride, v%stride
		wx := (float32(vc) - float32(n)*0.5) * e.CellSize
		wz := (float32(vr)-float32(n)*0.5)*e.CellSize + e.BoardOffZ
		e.Verts[v] = VertState{
			Col:    vc,
			Row:    vr,
			Kind:   gen.VertKind[v],
			WorldX: wx,
			WorldZ: wz,
		}
	}

	eTotal := edgeCountFor(n)
	hCount := n * (n + 1)
	for i := 0; i < MaxEdges; i++ {
		e.Edges[i] = EdgeState{}
	}
	for ei := 0; ei < eTotal; ei++ {
		va, vb := edgeVerts(n, ei)
		ca, cb := edgeCells(n, ei)
		midX := (e.Verts[va].WorldX + e.Verts[vb].WorldX) * 0.5
		midZ := (e.Verts[va].WorldZ + e.Verts[vb].WorldZ) * 0.5
		e.Edges[ei] = EdgeState{
			VertA:      va,
			VertB:      vb,
			CellA:      ca,
			CellB:      cb,
			IsVertical: ei >= hCount,
			Kind:       gen.EdgeKind[ei],
			State:      EdgeEmpty,
			MidX:       midX,
			MidZ:       midZ,
		}
	}

	e.recomputeBoard(false)
	e.Settled = !e.isAnimating()
	e.syncBuffers()
}

// RestartLevel clears player edge marks while keeping puzzle barriers and resets HintCount = 0.
func (e *Engine) RestartLevel() {
	eTotal := edgeCountFor(e.GridN)
	for i := 0; i < eTotal; i++ {
		e.Edges[i].State = EdgeEmpty
		e.Edges[i].AutoCross = false
		e.Edges[i].LoopOrder = 0
		e.Edges[i].OnVictory = false
		e.Edges[i].AnimProg = 0
		e.Edges[i].FlashTimer = 0
		e.Edges[i].LiftY = 0
	}
	totalCells := e.GridN * e.GridN
	for i := 0; i < totalCells; i++ {
		e.Cells[i].InsideVictory = false
		e.Cells[i].FlashTimer = 0
		e.Cells[i].SatFlashTimer = 0
	}
	vTotal := vertCountFor(e.GridN)
	for i := 0; i < vTotal; i++ {
		e.Verts[i].FlashTimer = 0
	}

	e.Phase = core.PhasePlaying
	e.VictoryT = 0
	e.UndoCount = 0
	e.HintCount = 0
	e.HintEdge = -1
	e.HintAction = HintNone
	e.HintPulseTimer = 0
	e.SelectedEdge = -1
	e.AlertKind = AlertNone
	e.AlertTimer = 0
	e.DragActive = false
	e.DragStartEdge = -1
	e.DragLastEdge = -1
	e.DragAnchorVert = -1
	e.DragTracing = false
	e.DragHolding = false
	e.DragHasPaintState = false
	e.DragPushedUndo = false

	e.recomputeBoard(false)
	e.Settled = !e.isAnimating()
	e.syncBuffers()
}

func (e *Engine) SetTheme(idx int) {
	if idx < 0 {
		idx = 0
	}
	e.ThemeIdx = idx % core.NumThemes
	e.syncBuffers()
}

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

func (e *Engine) edgeTargetLift(i int) float32 {
	if (i == e.HoveredEdge && e.Edges[i].State == EdgeTrail) || (e.DragActive && i == e.DragLastEdge && e.Edges[i].State == EdgeTrail) || (i == e.HintEdge && e.HintPulseTimer > 0) {
		return 0.014
	}
	return 0
}

func (e *Engine) isAnimating() bool {
	if e.Phase == core.PhaseComplete && e.VictoryT < 1.0 {
		return true
	}
	if e.AlertTimer > 0 || e.HintPulseTimer > 0 {
		return true
	}
	totalCells := e.GridN * e.GridN
	for i := 0; i < totalCells; i++ {
		if e.Cells[i].FlashTimer > 0 || e.Cells[i].SatFlashTimer > 0 {
			return true
		}
	}
	vTotal := vertCountFor(e.GridN)
	for i := 0; i < vTotal; i++ {
		if e.Verts[i].FlashTimer > 0 {
			return true
		}
	}
	eTotal := edgeCountFor(e.GridN)
	for i := 0; i < eTotal; i++ {
		ed := e.Edges[i]
		target := float32(0)
		if ed.State != EdgeEmpty {
			target = 1
		}
		diffLift := e.edgeTargetLift(i) - ed.LiftY
		if ed.AnimProg != target || ed.FlashTimer > 0 || diffLift > 0.0005 || diffLift < -0.0005 {
			return true
		}
	}
	return false
}

// Step advances animation springs cleanly with zero heap allocations.
func (e *Engine) Step(dt float32) {
	if dt < 0 {
		dt = 0
	}
	if dt > 0.05 {
		dt = 0.05
	}
	e.FrameCount++
	e.ElapsedSec += dt

	if e.AlertTimer > 0 {
		e.AlertTimer -= dt
		if e.AlertTimer <= 0 {
			e.AlertTimer = 0
			e.AlertKind = AlertNone
		}
	}
	if e.HintPulseTimer > 0 {
		e.HintPulseTimer -= dt
		if e.HintPulseTimer <= 0 {
			e.HintPulseTimer = 0
		}
	}
	if e.Phase == core.PhaseComplete && e.VictoryT < 1.0 {
		e.VictoryT += dt / 1.6
		if e.VictoryT > 1.0 {
			e.VictoryT = 1.0
		}
	}

	totalCells := e.GridN * e.GridN
	for i := 0; i < totalCells; i++ {
		if e.Cells[i].FlashTimer > 0 {
			e.Cells[i].FlashTimer -= dt
			if e.Cells[i].FlashTimer < 0 {
				e.Cells[i].FlashTimer = 0
			}
		}
		if e.Cells[i].SatFlashTimer > 0 {
			e.Cells[i].SatFlashTimer -= dt
			if e.Cells[i].SatFlashTimer < 0 {
				e.Cells[i].SatFlashTimer = 0
			}
		}
	}
	vTotal := vertCountFor(e.GridN)
	for i := 0; i < vTotal; i++ {
		if e.Verts[i].FlashTimer > 0 {
			e.Verts[i].FlashTimer -= dt
			if e.Verts[i].FlashTimer < 0 {
				e.Verts[i].FlashTimer = 0
			}
		}
	}

	eTotal := edgeCountFor(e.GridN)
	for i := 0; i < eTotal; i++ {
		ed := &e.Edges[i]
		targetAnim := float32(0)
		if ed.State != EdgeEmpty {
			targetAnim = 1
		}
		if ed.AnimProg < targetAnim {
			ed.AnimProg += dt * 7.5
			if ed.AnimProg > 1 {
				ed.AnimProg = 1
			}
		} else if ed.AnimProg > targetAnim {
			ed.AnimProg -= dt * 8.5
			if ed.AnimProg < 0 {
				ed.AnimProg = 0
			}
		}
		if ed.FlashTimer > 0 {
			ed.FlashTimer -= dt
			if ed.FlashTimer < 0 {
				ed.FlashTimer = 0
			}
		}
		targetLift := e.edgeTargetLift(i)
		diffLift := targetLift - ed.LiftY
		if diffLift > 0.0005 || diffLift < -0.0005 {
			rate := dt * 14.0
			if rate > 1 {
				rate = 1
			}
			ed.LiftY += diffLift * rate
		} else {
			ed.LiftY = targetLift
		}
	}

	e.Settled = !e.isAnimating()
	e.syncBuffers()
}

// ComputeHint evaluates the next human-deductive trail step or misplaced player edge to remove.
func (e *Engine) ComputeHint() int {
	if e.Phase != core.PhasePlaying {
		return -1
	}
	eTotal := edgeCountFor(e.GridN)
	var cur [MaxEdges]uint8
	for i := 0; i < eTotal; i++ {
		cur[i] = uint8(e.Edges[i].State)
	}
	edgeIdx, act := ComputeNextHint(&e.Prob, cur, e.Solution)
	if edgeIdx < 0 {
		return -1
	}
	e.HintEdge = edgeIdx
	e.HintAction = act
	e.HintPulseTimer = 4.0
	e.HintCount++
	e.HintEvents++
	e.AlertKind = AlertNone
	e.AlertTimer = 0
	e.Edges[edgeIdx].FlashTimer = 4.0
	e.Settled = false
	e.syncBuffers()
	return edgeIdx
}
