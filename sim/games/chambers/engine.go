package chambers

import "logic-hub/sim/core"

// Engine owns the deterministic, zero-allocation Chambers simulation.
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

	RoomCount int
	Rooms     [MaxRooms]RoomState

	Cells [MaxCells]CellState

	PairCount int
	Pairs     [MaxLinkPairs]LinkPair

	RowPlaced [MaxGridDim]int
	ColPlaced [MaxGridDim]int
	RowFlash  [MaxGridDim]float32
	ColFlash  [MaxGridDim]float32
	RoomFlash [MaxRooms]float32

	Prob     BoardProblem
	Solution [MaxCells]bool

	UndoCount int
	UndoStack [MaxUndo]UndoSnapshot

	HintCount      int
	HintCell       int
	HintAction     int
	HintPulseTimer float32

	SelectedCell   int
	HoveredCell    int
	HoveredRoom    int
	PlacedTotal    int
	SatisfiedRooms int
	ActiveMarks    int

	AlertKind  int
	AlertTimer float32

	DragActive     bool
	DragStartCell  int
	DragLastCell   int
	DragPainting   bool
	DragPaintMark  int
	DragPushedUndo bool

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

// LoadLevel loads a 0-based sequential Chambers level (0..99 curated, 100+ endless).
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

// LoadDaily loads the deterministic UTC daily Chambers puzzle for YYYYMMDD.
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
	if n < 8 {
		n = 8
	}
	e.GridN = n
	e.RoomCount = gen.RoomCount
	e.PairCount = gen.PairCount
	e.Pairs = gen.Pairs
	e.Prob = gen.toProblem()
	e.Solution = gen.Solution

	e.CellSize = 3.90 / float32(n)
	if e.CellSize > 0.56 {
		e.CellSize = 0.56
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
	e.HintCell = -1
	e.HintAction = HintNone
	e.HintPulseTimer = 0
	e.SelectedCell = -1
	e.HoveredCell = -1
	e.HoveredRoom = -1
	e.AlertKind = AlertNone
	e.AlertTimer = 0
	e.DragActive = false
	e.DragStartCell = -1
	e.DragLastCell = -1
	e.DragPainting = false
	e.DragPushedUndo = false

	for i := 0; i < MaxGridDim; i++ {
		e.RowFlash[i] = 0
		e.ColFlash[i] = 0
	}
	for rm := 0; rm < MaxRooms; rm++ {
		e.RoomFlash[rm] = 0
	}

	// Compute orthogonal room adjacency and assign a zero-collision 6-coloring (5-degenerate planar guarantee)
	var adj [MaxRooms][MaxRooms]bool
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			rm1 := gen.CellRoom[r*n+c]
			if c+1 < n {
				rm2 := gen.CellRoom[r*n+c+1]
				if rm1 != rm2 {
					adj[rm1][rm2] = true
					adj[rm2][rm1] = true
				}
			}
			if r+1 < n {
				rm2 := gen.CellRoom[(r+1)*n+c]
				if rm1 != rm2 {
					adj[rm1][rm2] = true
					adj[rm2][rm1] = true
				}
			}
		}
	}
	var removed [MaxRooms]bool
	var peelOrder [MaxRooms]int
	for k := 0; k < e.RoomCount; k++ {
		bestRm := -1
		bestDeg := 999
		for rm := 0; rm < e.RoomCount; rm++ {
			if removed[rm] {
				continue
			}
			deg := 0
			for nb := 0; nb < e.RoomCount; nb++ {
				if adj[rm][nb] && !removed[nb] {
					deg++
				}
			}
			if deg < bestDeg {
				bestDeg = deg
				bestRm = rm
			}
		}
		if bestRm >= 0 {
			removed[bestRm] = true
			peelOrder[k] = bestRm
		}
	}
	var roomColor [MaxRooms]int
	for rm := 0; rm < MaxRooms; rm++ {
		roomColor[rm] = -1
	}
	seedColorOff := int(e.Seed % 6)
	for k := e.RoomCount - 1; k >= 0; k-- {
		rm := peelOrder[k]
		var used [6]bool
		for nb := 0; nb < e.RoomCount; nb++ {
			if adj[rm][nb] && roomColor[nb] >= 0 && roomColor[nb] < 6 {
				used[roomColor[nb]] = true
			}
		}
		chosen := (rm*2 + seedColorOff) % 6
		for off := 0; off < 6; off++ {
			cand := (chosen + off) % 6
			if !used[cand] {
				chosen = cand
				break
			}
		}
		roomColor[rm] = chosen
	}

	for rm := 0; rm < MaxRooms; rm++ {
		cIdx := 0
		if rm < e.RoomCount && roomColor[rm] >= 0 {
			cIdx = roomColor[rm]
		}
		e.Rooms[rm] = RoomState{
			Quota:     gen.RoomQuota[rm],
			BadgeCell: -1,
			TintSeed:  float32(cIdx),
		}
	}

	total := n * n
	for i := 0; i < MaxCells; i++ {
		e.Cells[i] = CellState{LinkPartner: -1}
	}
	for i := 0; i < total; i++ {
		r, c := i/n, i%n
		rm := gen.CellRoom[i]
		kind := gen.CellKind[i]
		mark := MarkEmpty
		anim := float32(0)
		if kind == CellGiven {
			mark = MarkPrism
			anim = 1
		}
		wall := 0
		if r == 0 || gen.CellRoom[(r-1)*n+c] != rm {
			wall |= WallN
		}
		if c == n-1 || gen.CellRoom[r*n+c+1] != rm {
			wall |= WallE
		}
		if r == n-1 || gen.CellRoom[(r+1)*n+c] != rm {
			wall |= WallS
		}
		if c == 0 || gen.CellRoom[r*n+c-1] != rm {
			wall |= WallW
		}

		wx := (float32(c) - float32(n-1)*0.5) * e.CellSize
		wz := (float32(r)-float32(n-1)*0.5)*e.CellSize + e.BoardOffZ
		e.Cells[i] = CellState{
			Col:         c,
			Row:         r,
			RoomID:      rm,
			Kind:        kind,
			Mark:        mark,
			LinkPartner: gen.LinkPartner[i],
			WallMask:    wall,
			AnimProg:    anim,
			WorldX:      wx,
			WorldZ:      wz,
		}
		if rm >= 0 && rm < e.RoomCount {
			e.Rooms[rm].Size++
			if (e.Rooms[rm].Quota == 1 || e.Rooms[rm].Quota == 3) && e.Rooms[rm].BadgeCell < 0 && kind == CellNormal {
				e.Rooms[rm].BadgeCell = i
			}
		}
	}
	for rm := 0; rm < e.RoomCount; rm++ {
		if (e.Rooms[rm].Quota == 1 || e.Rooms[rm].Quota == 3) && e.Rooms[rm].BadgeCell < 0 {
			for i := 0; i < total; i++ {
				if e.Cells[i].RoomID == rm && e.Cells[i].Kind != CellPillar {
					e.Rooms[rm].BadgeCell = i
					break
				}
			}
		}
	}

	e.recomputeBoard(false)
	e.Settled = !e.isAnimating()
	e.syncBuffers()
}

// RestartLevel resets player marks while keeping starter givens and resets HintCount = 0.
func (e *Engine) RestartLevel() {
	total := e.GridN * e.GridN
	for i := 0; i < total; i++ {
		if e.Cells[i].Kind == CellGiven {
			e.Cells[i].Mark = MarkPrism
			e.Cells[i].AnimProg = 1
		} else {
			e.Cells[i].Mark = MarkEmpty
			e.Cells[i].AnimProg = 0
		}
		e.Cells[i].FlashTimer = 0
		e.Cells[i].LiftY = 0
	}
	for i := 0; i < MaxGridDim; i++ {
		e.RowFlash[i] = 0
		e.ColFlash[i] = 0
	}
	for rm := 0; rm < MaxRooms; rm++ {
		e.RoomFlash[rm] = 0
	}
	e.Phase = core.PhasePlaying
	e.VictoryT = 0
	e.UndoCount = 0
	e.HintCount = 0
	e.HintCell = -1
	e.HintAction = HintNone
	e.HintPulseTimer = 0
	e.SelectedCell = -1
	e.AlertKind = AlertNone
	e.AlertTimer = 0
	e.DragActive = false
	e.DragStartCell = -1
	e.DragLastCell = -1
	e.DragPainting = false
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

func (e *Engine) cellTargetLift(i int) float32 {
	if i == e.HoveredCell || (i == e.HintCell && e.HintPulseTimer > 0) {
		return 0.012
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
	for i := 0; i < e.GridN; i++ {
		if e.RowFlash[i] > 0 || e.ColFlash[i] > 0 {
			return true
		}
	}
	for rm := 0; rm < e.RoomCount; rm++ {
		if e.RoomFlash[rm] > 0 {
			return true
		}
	}
	total := e.GridN * e.GridN
	for i := 0; i < total; i++ {
		c := e.Cells[i]
		target := float32(0)
		if c.Mark != MarkEmpty {
			target = 1
		}
		diffLift := e.cellTargetLift(i) - c.LiftY
		if c.AnimProg != target || c.FlashTimer > 0 || diffLift > 0.0005 || diffLift < -0.0005 {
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
	for i := 0; i < e.GridN; i++ {
		if e.RowFlash[i] > 0 {
			e.RowFlash[i] -= dt
			if e.RowFlash[i] < 0 {
				e.RowFlash[i] = 0
			}
		}
		if e.ColFlash[i] > 0 {
			e.ColFlash[i] -= dt
			if e.ColFlash[i] < 0 {
				e.ColFlash[i] = 0
			}
		}
	}
	for rm := 0; rm < e.RoomCount; rm++ {
		if e.RoomFlash[rm] > 0 {
			e.RoomFlash[rm] -= dt
			if e.RoomFlash[rm] < 0 {
				e.RoomFlash[rm] = 0
			}
		}
	}
	if e.Phase == core.PhaseComplete && e.VictoryT < 1.0 {
		e.VictoryT += dt * 1.15
		if e.VictoryT > 1.0 {
			e.VictoryT = 1.0
		}
	}

	total := e.GridN * e.GridN
	for i := 0; i < total; i++ {
		cl := &e.Cells[i]
		targetAnim := float32(0)
		if cl.Mark != MarkEmpty {
			targetAnim = 1
		}
		if cl.AnimProg < targetAnim {
			cl.AnimProg += dt * 7.0
			if cl.AnimProg > 1 {
				cl.AnimProg = 1
			}
		} else if cl.AnimProg > targetAnim {
			cl.AnimProg -= dt * 8.0
			if cl.AnimProg < 0 {
				cl.AnimProg = 0
			}
		}
		if cl.FlashTimer > 0 {
			cl.FlashTimer -= dt
			if cl.FlashTimer < 0 {
				cl.FlashTimer = 0
			}
		}
		targetLift := e.cellTargetLift(i)
		diffLift := targetLift - cl.LiftY
		if diffLift > 0.0005 || diffLift < -0.0005 {
			rate := dt * 14.0
			if rate > 1 {
				rate = 1
			}
			cl.LiftY += diffLift * rate
		} else {
			cl.LiftY = targetLift
		}
	}

	e.Settled = !e.isAnimating()
	e.syncBuffers()
}

// ComputeHint evaluates the next human-deductive step or misplaced Prism to remove.
func (e *Engine) ComputeHint() int {
	if e.Phase != core.PhasePlaying {
		return -1
	}
	total := e.GridN * e.GridN
	var marks [MaxCells]int
	for i := 0; i < total; i++ {
		marks[i] = e.Cells[i].Mark
	}
	cellIdx, act := ComputeNextHint(&e.Prob, marks, e.Solution)
	if cellIdx < 0 {
		return -1
	}
	e.HintCell = cellIdx
	e.HintAction = act
	e.HintPulseTimer = 3.5
	e.HintCount++
	e.HintEvents++
	e.AlertKind = AlertNone
	e.AlertTimer = 0
	e.Cells[cellIdx].FlashTimer = 3.5
	e.Settled = false
	e.syncBuffers()
	return cellIdx
}
