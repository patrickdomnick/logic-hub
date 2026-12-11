package bridges

import "logic-hub/sim/core"

// Engine owns the deterministic, zero-allocation Bridges simulation.
type Engine struct {
	Mode       int
	LevelIndex int
	Seed       uint32
	MechMask   uint32
	GridCols   int
	GridRows   int
	CellSize   float32
	BoardHalfW float32
	BoardHalfH float32
	BoardOffZ  float32
	ThemeIdx   int
	SolarHour  float32

	Phase      int
	FrameCount int
	ElapsedSec float32
	VictoryT   float32
	Settled    bool

	NodeCount int
	Nodes     [MaxNodes]NodeState

	EdgeCount int
	Edges     [MaxEdges]EdgeState

	PropCount int
	Props     [MaxProps]PropState

	UndoCount int
	UndoStack [MaxUndo]UndoEntry

	HintCount      int
	HintEdge       int
	HintAction     int
	HintPulseTimer float32

	SelectedNode   int
	HoveredNode    int
	HoveredEdge    int
	SatisfiedCount int
	ActiveEdges    int
	ComponentCount int

	AlertKind  int
	AlertTimer float32

	DragActive    bool
	DragFromNode  int
	DragWorldX    float32
	DragWorldZ    float32
	DragTargetIdx int
	DragValid     bool

	// Monotonic audio counters (slots 16..23)
	PrimaryEvents   int
	SecondaryEvents int
	RemoveEvents    int
	SatisfyEvents   int
	BlockedEvents   int
	UndoEvents      int
	HintEvents      int
	CompleteEvents  int

	bfsVisited [MaxNodes]bool
	bfsQueue   [MaxNodes]int
	compNodes  [MaxNodes]int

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

// LoadLevel loads a 0-based sequential Bridges level (0..99 curated, 100+ endless).
func (e *Engine) LoadLevel(idx int) {
	if idx < 0 {
		idx = 0
	}
	spec := LevelSpecForIndex(idx)
	e.Mode = core.ModeSequence
	e.LevelIndex = idx
	e.Seed = spec.Seed
	e.MechMask = spec.MechMask

	gen := GeneratePuzzle(spec.Cols, spec.Rows, spec.Seed, spec.MechMask, spec.Difficulty)
	e.loadLevelData(spec.Cols, spec.Rows, gen.Nodes[:gen.NodeCnt], gen.Props[:gen.PropCnt], gen.SolEdges[:gen.SolCnt])
}

// LoadDaily loads the deterministic UTC daily Bridges puzzle for YYYYMMDD.
func (e *Engine) LoadDaily(dateKey uint32) {
	spec := DailySpecForDate(dateKey)
	e.Mode = core.ModeDaily
	e.LevelIndex = 0
	e.Seed = spec.Seed
	e.MechMask = spec.MechMask

	gen := GeneratePuzzle(spec.Cols, spec.Rows, spec.Seed, spec.MechMask, spec.Difficulty)
	e.loadLevelData(spec.Cols, spec.Rows, gen.Nodes[:gen.NodeCnt], gen.Props[:gen.PropCnt], gen.SolEdges[:gen.SolCnt])
}

func (e *Engine) loadLevelData(cols, rows int, nodes []NodeDef, props []PropDef, sol []SolEdgeDef) {
	e.GridCols = cols
	e.GridRows = rows

	maxSpan := float32(cols)
	if float32(rows) > maxSpan {
		maxSpan = float32(rows)
	}
	e.CellSize = 3.90 / maxSpan
	if e.CellSize > 0.86 {
		e.CellSize = 0.86
	}
	e.BoardHalfW = float32(cols) * e.CellSize * 0.5
	e.BoardHalfH = float32(rows) * e.CellSize * 0.5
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
	e.SelectedNode = -1
	e.HoveredNode = -1
	e.HoveredEdge = -1
	e.AlertKind = AlertNone
	e.AlertTimer = 0
	e.DragActive = false
	e.DragFromNode = -1
	e.DragTargetIdx = -1
	e.DragValid = false

	e.NodeCount = len(nodes)
	if e.NodeCount > MaxNodes {
		e.NodeCount = MaxNodes
	}
	for i := 0; i < MaxNodes; i++ {
		e.Nodes[i] = NodeState{}
	}
	for i := 0; i < e.NodeCount; i++ {
		nd := nodes[i]
		wx := (float32(nd.Col) - float32(cols-1)*0.5) * e.CellSize
		wz := (float32(nd.Row)-float32(rows-1)*0.5)*e.CellSize + e.BoardOffZ
		e.Nodes[i] = NodeState{
			Col:    nd.Col,
			Row:    nd.Row,
			Target: nd.Target,
			WorldX: wx,
			WorldZ: wz,
		}
	}

	e.PropCount = len(props)
	if e.PropCount > MaxProps {
		e.PropCount = MaxProps
	}
	for i := 0; i < MaxProps; i++ {
		e.Props[i] = PropState{}
	}
	for i := 0; i < e.PropCount; i++ {
		pr := props[i]
		wx := (float32(pr.Col) - float32(cols-1)*0.5) * e.CellSize
		wz := (float32(pr.Row)-float32(rows-1)*0.5)*e.CellSize + e.BoardOffZ
		e.Props[i] = PropState{
			Col:    pr.Col,
			Row:    pr.Row,
			Kind:   pr.Kind,
			WorldX: wx,
			WorldZ: wz,
			Seed:   float32((pr.Col*7 + pr.Row*13 + i*5) % 7),
		}
	}

	e.buildCandidateEdges()

	for _, se := range sol {
		a := e.findNodeAtCell(se.C0, se.R0)
		b := e.findNodeAtCell(se.C1, se.R1)
		if ei := e.FindEdge(a, b); ei >= 0 {
			e.Edges[ei].SolutionCount = se.Count
		}
	}

	e.recomputeGraph(false)
	e.Settled = !e.isAnimating()
	e.syncBuffers()
}

// RestartLevel clears all player bridges and resets HintCount so a clean replay is eligible for leaderboards.
func (e *Engine) RestartLevel() {
	for i := 0; i < e.EdgeCount; i++ {
		e.Edges[i].Count = 0
		e.Edges[i].AnimProgress = 0
		e.Edges[i].FlashTimer = 0
	}
	for i := 0; i < e.NodeCount; i++ {
		e.Nodes[i].Connected = 0
		e.Nodes[i].PulseTimer = 0
		e.Nodes[i].ErrorTimer = 0
		e.Nodes[i].Isolated = false
	}
	e.Phase = core.PhasePlaying
	e.VictoryT = 0
	e.UndoCount = 0
	e.HintCount = 0
	e.HintEdge = -1
	e.HintAction = HintNone
	e.HintPulseTimer = 0
	e.SelectedNode = -1
	e.HoveredNode = -1
	e.HoveredEdge = -1
	e.AlertKind = AlertNone
	e.AlertTimer = 0
	e.DragActive = false
	e.DragFromNode = -1
	e.DragTargetIdx = -1
	e.DragValid = false
	e.recomputeGraph(false)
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

func (e *Engine) isAnimating() bool {
	if e.Phase == core.PhaseComplete && e.VictoryT < 1.0 {
		return true
	}
	if e.DragActive || e.AlertTimer > 0 || e.HintPulseTimer > 0 {
		return true
	}
	for i := 0; i < e.NodeCount; i++ {
		if e.Nodes[i].PulseTimer > 0 || e.Nodes[i].ErrorTimer > 0 {
			return true
		}
	}
	for i := 0; i < e.EdgeCount; i++ {
		ed := e.Edges[i]
		if ed.FlashTimer > 0 || (ed.Count > 0 && ed.AnimProgress < 0.999) {
			return true
		}
	}
	return false
}

// Step advances springs and timers deterministically with zero heap allocations.
func (e *Engine) Step(dt float32) {
	if dt < 0 {
		dt = 0
	}
	if dt > 0.05 {
		dt = 0.05
	}
	wasAnimating := !e.Settled || e.isAnimating()
	e.FrameCount++
	e.ElapsedSec += dt

	if e.Phase == core.PhaseComplete && e.VictoryT < 1.0 {
		e.VictoryT += dt / 1.35
		if e.VictoryT > 1.0 {
			e.VictoryT = 1.0
		}
	}
	if e.AlertTimer > 0 {
		e.AlertTimer -= dt
		if e.AlertTimer <= 0 {
			e.AlertTimer = 0
			if e.Phase != core.PhaseComplete {
				e.AlertKind = AlertNone
			}
		}
	}
	if e.HintPulseTimer > 0 {
		e.HintPulseTimer -= dt
		if e.HintPulseTimer <= 0 {
			e.HintPulseTimer = 0
		}
	}

	for i := 0; i < e.NodeCount; i++ {
		if e.Nodes[i].PulseTimer > 0 {
			e.Nodes[i].PulseTimer -= dt
			if e.Nodes[i].PulseTimer < 0 {
				e.Nodes[i].PulseTimer = 0
			}
		}
		if e.Nodes[i].ErrorTimer > 0 {
			e.Nodes[i].ErrorTimer -= dt
			if e.Nodes[i].ErrorTimer < 0 {
				e.Nodes[i].ErrorTimer = 0
			}
		}
	}
	for i := 0; i < e.EdgeCount; i++ {
		if e.Edges[i].Count > 0 && e.Edges[i].AnimProgress < 1.0 {
			e.Edges[i].AnimProgress += dt * 7.5
			if e.Edges[i].AnimProgress > 1.0 {
				e.Edges[i].AnimProgress = 1.0
			}
		}
		if e.Edges[i].FlashTimer > 0 {
			e.Edges[i].FlashTimer -= dt
			if e.Edges[i].FlashTimer < 0 {
				e.Edges[i].FlashTimer = 0
			}
		}
	}

	nowAnimating := e.isAnimating()
	e.Settled = !nowAnimating
	if wasAnimating || nowAnimating || dt == 0 {
		e.syncBuffers()
	}
}

// ComputeHint solves from the current board state and highlights one constructive or corrective bridge.
// Never decrements on Undo — only RestartLevel clears HintCount.
func (e *Engine) ComputeHint() int {
	if e.Phase == core.PhaseComplete || e.EdgeCount == 0 {
		return -1
	}
	e.HintCount++
	e.HintEvents++
	e.SelectedNode = -1
	e.DragActive = false
	e.DragFromNode = -1

	var fixedMin [MaxEdges]int
	for i := 0; i < e.EdgeCount; i++ {
		fixedMin[i] = e.Edges[i].Count
	}

	ok, sol := SolveFromPartial(e, &fixedMin, 25000)
	if ok {
		bestEdge := -1
		bestPriority := 1 << 30
		for i := 0; i < e.EdgeCount; i++ {
			if sol[i] <= e.Edges[i].Count {
				continue
			}
			remA := e.Nodes[e.Edges[i].A].Target - e.Nodes[e.Edges[i].A].Connected
			remB := e.Nodes[e.Edges[i].B].Target - e.Nodes[e.Edges[i].B].Connected
			prio := remA
			if remB < prio {
				prio = remB
			}
			if e.Edges[i].Count > 0 {
				prio += 1
			}
			if prio < bestPriority {
				bestPriority = prio
				bestEdge = i
			}
		}
		if bestEdge >= 0 {
			e.HintEdge = bestEdge
			e.HintAction = HintAdd
			e.HintPulseTimer = 3.0
			e.Settled = false
			e.syncBuffers()
			return bestEdge
		}
	}

	for i := 0; i < e.EdgeCount; i++ {
		if e.Edges[i].Count > e.Edges[i].SolutionCount {
			e.HintEdge = i
			e.HintAction = HintRemove
			e.HintPulseTimer = 3.0
			e.Settled = false
			e.syncBuffers()
			return i
		}
	}

	e.syncBuffers()
	return -1
}
