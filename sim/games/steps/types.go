package steps

import "logic-hub/sim/core"

// Scene buffer dimensions (ABI contract shared with src/games/steps/index.ts & shader.wgsl).
const (
	SceneHeaderFloats = 32
	ScenePaletteBase  = SceneHeaderFloats
	SceneCellsOffset  = ScenePaletteBase + core.NumPaletteColors*4 // 32 + 24 = 56
	SceneEdgesOffset  = SceneCellsOffset + MaxCells*8              // 56 + 392 = 448

	MaxGridDim   = 7
	MaxCells     = MaxGridDim * MaxGridDim               // 49
	MaxEdges     = 2 * MaxGridDim * (MaxGridDim - 1)     // 84
	MaxClue      = 7
	CuratedCount = 100
	MaxUndo      = 512

	SceneFloats         = SceneEdgesOffset + MaxEdges*8     // 448 + 672 = 1120
	NodeTelemetryFloats = MaxCells * 8                      // col, row, targetClue, matchedSteps, wx, wz, flags, cellKind
	EdgeTelemetryFloats = MaxEdges * 8                      // cellA, cellB, stateOrBlocked, isVertical, midX, midZ, kind, flags
	PropTelemetryFloats = (MaxCells + MaxEdges) * 8         // Block(1), Wall(2), Chevron(3), Exit(4), Start(5)
)

// CellKind constants packed in CellItem.a.x and NodeTelemetry[7].
const (
	CellEmpty  = 0
	CellNumber = 1
	CellBlock  = 2 // Isolated basalt monolith pillar inside the floor
	CellVoid   = 3 // Carved room silhouette notch or hollow courtyard
)

// Orthogonal directions (used for ExitDir and ChevronDir).
const (
	DirNone  = 0
	DirNorth = 1 // row - 1 (-Z)
	DirEast  = 2 // col + 1 (+X)
	DirSouth = 3 // row + 1 (+Z)
	DirWest  = 4 // col - 1 (-X)
)

// EdgeKind constants packed in EdgeItem.a.x and EdgeTelemetry[6].
const (
	EdgeOpen    = 0
	EdgeWall    = 1 // Raised obsidian Partition Wall between two walkable cells
	EdgeBlocked = 2 // Adjacent to CellBlock or CellVoid
)

// Edge player state packed in EdgeItem.a.y.
const (
	EdgeEmpty       = 0
	EdgePath        = 1
	EdgeManualCross = 2
)

// Cell visual flags packed in CellItem.a.z and NodeTelemetry[6] (zero solver spoilers!).
const (
	CellFlagStart     = 1 << 0
	CellFlagExit      = 1 << 1
	CellFlagSatisfied = 1 << 2
	CellFlagError     = 1 << 3
	CellFlagVisited   = 1 << 4
	CellFlagHovered   = 1 << 5
	CellFlagDragTip   = 1 << 6
	CellFlagVictory   = 1 << 7
)

// Edge visual flags packed in EdgeItem.a.z and EdgeTelemetry[7] (zero solver spoilers!).
const (
	EdgeFlagAutoCross = 1 << 0
	EdgeFlagHovered   = 1 << 1
	EdgeFlagError     = 1 << 2
	EdgeFlagHintAdd   = 1 << 3
	EdgeFlagHintRem   = 1 << 4
	EdgeFlagSatisfied = 1 << 5
	EdgeFlagVictory   = 1 << 6
)

// Mechanics bitmask stored in StMechMask.
const (
	MechNone      uint32 = 0
	MechStart     uint32 = 1 << 0 // Guided Start badge shown
	MechRoadblock uint32 = 1 << 1 // Interior basalt roadblocks
	MechCutout    uint32 = 1 << 2 // Sculpted room notches / hollow courtyards
	MechWall      uint32 = 1 << 3 // Partition Walls
	MechChevron   uint32 = 1 << 4 // One-Way Chevrons
)

// ShapeKind selects room silhouette archetypes.
const (
	ShapeRect      = 0
	ShapeNotch     = 1 // Carved outer notches (L / U / stepped rooms)
	ShapeCourtyard = 2 // Hollow center courtyard
)

// AlertKind stored in State[StAlertKind].
const (
	AlertNone       = 0
	AlertBlocked    = 1 // Wall, monolith, or void blocks this step
	AlertBranch     = 2 // Path cannot branch three ways (or exceed Exit/Start degree 1)
	AlertWrongSteps = 3 // Connected leg does not match the number's step count
	AlertChevron    = 4 // Path violates a One-Way Chevron direction
	AlertClosedLoop = 5 // Path cannot form a closed loop
	AlertDeadEnd    = 6 // Out of steps — no Number or Exit adjacent
	AlertNeedAnchor = 7 // Paths must connect from or to a Number, Exit, or active strand
)

// HintAction stored in State[StHintAction].
const (
	HintNone       = 0
	HintAddLink    = 1
	HintRemoveLink = 2
)

// Steps game-specific State slots [24..31].
const (
	StSelectedCell = core.StGameBase + 0
	StHoveredCell  = core.StGameBase + 1
	StHoveredEdge  = core.StGameBase + 2
	StHintEdge     = core.StGameBase + 3
	StHintAction   = core.StGameBase + 4
	StAlertKind    = core.StGameBase + 5
	StActiveLinks  = core.StGameBase + 6
	StAutoCrossout = core.StGameBase + 7
)

// WASM option keys for sim_set_option.
const (
	OptionAutoCrossout = 1
)

type CellState struct {
	Col           int
	Row           int
	Kind          int // CellEmpty, CellNumber, CellBlock, CellVoid
	Clue          int // 1..7 for CellNumber, 0 otherwise
	ChevronDir    int // DirNone..DirWest for CellEmpty
	Degree        int // Active interior links touching this cell
	MatchedSteps  int // For CellNumber: matched clue count when satisfied (for HUD/callouts)
	DrawnSteps    int // For CellNumber: current outgoing empty steps drawn (0..7)
	StepIndex     int // Live causal empty-step ordinal (1..7) along an active strand
	TipBadge      int // Open tip badge: 1..7=rem moves, 10=0 left (ready!), 11=0 left (dead end!), -1..-7=from Exit
	Satisfied     bool
	ErrorFlag     bool
	Visited       bool
	PathOrder     float32
	AnimPop       float32
	SatFlashTimer float32
	WorldX        float32
	WorldZ        float32
}

type EdgeState struct {
	CellA      int
	CellB      int
	IsVertical bool
	Kind       int // EdgeOpen, EdgeWall, EdgeBlocked
	State      int // EdgeEmpty, EdgePath, EdgeManualCross
	AutoCross  bool
	Satisfied  bool
	ErrorFlag  bool
	OnVictory  bool
	FlowCode   float32
	AnimProg   float32
	FlashTimer float32
	MidX       float32
	MidZ       float32
}

type LevelSpec struct {
	Cols       int
	Rows       int
	Seed       uint32
	MechMask   uint32
	ShapeKind  int
	ShowStart  bool
	MaxClue    int
	Roadblocks int
	Walls      int
	Chevrons   int
	Difficulty int
}

type UndoSnapshot struct {
	EdgeStates [MaxEdges]uint8
	HintEdge   int
	HintAct    int
	HintTimer  float32
}

type BoardGen struct {
	Cols           int
	Rows           int
	MechMask       uint32
	CellKind       [MaxCells]int
	Clues          [MaxCells]int
	Chevrons       [MaxCells]int
	EdgeKind       [MaxEdges]int
	ExitCell       int
	ExitDir        int
	StartCell      int // True start cell (internal to solver/generator; never exposed in render_sync!)
	ShownStartCell int // >= 0 only when LevelSpec.ShowStart is true, else -1
	WalkableCount  int
	NumberCount    int
	SolutionPath   [MaxCells]int
	SolutionEdges  [MaxEdges]bool
	Solved         bool
	Attempt        int
}
