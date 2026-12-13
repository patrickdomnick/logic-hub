package trails

import "logic-hub/sim/core"

// Scene buffer dimensions (ABI contract shared with src/games/trails/index.ts & shader.wgsl).
const (
	SceneHeaderFloats = 32
	ScenePaletteBase  = SceneHeaderFloats
	SceneCellsOffset  = ScenePaletteBase + core.NumPaletteColors*4 // 32 + 24 = 56
	SceneVertsOffset  = SceneCellsOffset + MaxCells*4             // 56 + 144 = 200
	SceneEdgesOffset  = SceneVertsOffset + MaxVerts*4             // 200 + 196 = 396

	MaxGridDim   = 6
	MaxCells     = MaxGridDim * MaxGridDim               // 36
	MaxVerts     = (MaxGridDim + 1) * (MaxGridDim + 1)   // 49
	MaxEdges     = 2 * MaxGridDim * (MaxGridDim + 1)     // 84
	CuratedCount = 100
	MaxUndo      = 512

	SceneFloats         = SceneEdgesOffset + MaxEdges*8         // 396 + 672 = 1068
	NodeTelemetryFloats = MaxCells * 8                          // col, row, clue, surroundingTrails, wx, wz, flags, cellKind
	EdgeTelemetryFloats = MaxEdges * 8                          // vA, vB, stateOrBlocked, isVertical, midX, midZ, kind, flags
	PropTelemetryFloats = (MaxCells + MaxEdges + MaxVerts) * 8  // BlockedSquare(1), BlockedBorder(2), CornerBeacon(3)
)

// CellKind constants packed in CellItem.y and NodeTelemetry[7].
const (
	CellNormal        = 0
	CellBlockedSquare = 1
)

// VertKind constants packed in VertItem.x.
const (
	VertNormal = 0
	VertBeacon = 1
)

// EdgeKind constants packed in EdgeItem.a.x and EdgeTelemetry[6].
const (
	EdgeNormal          = 0
	EdgeBlockedBorder   = 1
	EdgeBlockedBySquare = 2
)

// Edge player state packed in EdgeItem.a.y.
const (
	EdgeEmpty       = 0
	EdgeTrail       = 1
	EdgeManualCross = 2
)

// Cell visual flags packed in CellItem.z and NodeTelemetry[6] (zero solver spoilers!).
const (
	CellFlagSatisfied     = 1 << 0
	CellFlagError         = 1 << 1
	CellFlagInsideVictory = 1 << 2
	CellFlagSatFlash      = 1 << 3
)

// Vertex visual flags packed in VertItem.z.
const (
	VertFlagBeaconLit = 1 << 0
	VertFlagError     = 1 << 1
	VertFlagHovered   = 1 << 2
)

// Edge visual flags packed in EdgeItem.b.x and EdgeTelemetry[7] (zero solver spoilers!).
const (
	EdgeFlagAutoCross   = 1 << 0
	EdgeFlagHovered     = 1 << 1
	EdgeFlagError       = 1 << 2
	EdgeFlagHintAdd     = 1 << 3
	EdgeFlagHintRemove  = 1 << 4
	EdgeFlagVictoryLoop = 1 << 5
)

// Mechanics bitmask stored in StMechMask.
const (
	MechNone          uint32 = 0
	MechBlockedSquare uint32 = 1 << 0
	MechBlockedBorder uint32 = 1 << 1
	MechBeacon        uint32 = 1 << 2
)

// AlertKind stored in State[StAlertKind].
const (
	AlertNone         = 0
	AlertBlocked      = 1
	AlertBranch       = 2
	AlertClueFull     = 3
	AlertSplitLoop    = 4
	AlertBeaconMissed = 5
)

// HintAction stored in State[StHintAction].
const (
	HintNone        = 0
	HintAddTrail    = 1
	HintRemoveTrail = 2
)

// Trails game-specific State slots [24..31].
const (
	StSelectedEdge = core.StGameBase + 0
	StHoveredCell  = core.StGameBase + 1
	StHoveredEdge  = core.StGameBase + 2
	StHintEdge     = core.StGameBase + 3
	StHintAction   = core.StGameBase + 4
	StAlertKind    = core.StGameBase + 5
	StActiveMarks  = core.StGameBase + 6
	StAutoCrossout = core.StGameBase + 7
)

// WASM option keys for sim_set_option.
const (
	OptionAutoCrossout = 1
)

type CellState struct {
	Col           int
	Row           int
	Clue          int8 // 0 = unclued, 1..3 = required adjacent trails
	Kind          int  // CellNormal or CellBlockedSquare
	TrailCount    int
	InsideVictory bool
	FlashTimer    float32
	SatFlashTimer float32
	WorldX        float32
	WorldZ        float32
}

type VertState struct {
	Col        int
	Row        int
	Kind       int // VertNormal or VertBeacon
	Degree     int
	FlashTimer float32
	WorldX     float32
	WorldZ     float32
}

type EdgeState struct {
	VertA      int
	VertB      int
	CellA      int // -1 on outer border
	CellB      int // -1 on outer border
	IsVertical bool
	Kind       int // EdgeNormal, EdgeBlockedBorder, EdgeBlockedBySquare
	State      int // EdgeEmpty, EdgeTrail, EdgeManualCross
	AutoCross  bool
	LoopOrder  float32
	OnVictory  bool
	AnimProg   float32
	FlashTimer float32
	LiftY      float32
	MidX       float32
	MidZ       float32
}

type LevelSpec struct {
	GridN          int
	Seed           uint32
	MechMask       uint32
	Difficulty     int
	BlockedSquares int
	BlockedBorders int
	Beacons        int
	MinClues       int
}

type UndoSnapshot struct {
	EdgeStates [MaxEdges]uint8
	HintEdge   int
	HintAct    int
	HintTimer  float32
}

type BoardGen struct {
	GridN       int
	MechMask    uint32
	Clues       [MaxCells]int8
	CellKind    [MaxCells]int
	EdgeKind    [MaxEdges]int
	VertKind    [MaxVerts]int
	Solution    [MaxEdges]bool
	Solved      bool
	DiffScore   int
	Attempt     int
	ClueCount   int
	LoopLen     int
	MaxDiffUsed int
}
