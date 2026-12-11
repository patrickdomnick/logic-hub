package chambers

import "logic-hub/sim/core"

// Scene buffer dimensions (ABI contract shared with src/games/chambers/index.ts & shader.wgsl).
const (
	SceneHeaderFloats = 32
	ScenePaletteBase  = SceneHeaderFloats
	SceneLinesOffset  = ScenePaletteBase + core.NumPaletteColors*4 // +24 = 56
	SceneRoomsOffset  = SceneLinesOffset + 6*4                    // +24 = 80
	SceneCellsOffset  = SceneRoomsOffset + MaxRooms*4             // +64 = 144

	MaxGridDim   = 10
	MaxCells     = MaxGridDim * MaxGridDim // 100
	MaxRooms     = 16
	MaxLinkPairs = 2
	CuratedCount = 100
	MaxUndo      = 512

	SceneFloats         = SceneCellsOffset + MaxCells*8 // 144 + 800 = 944
	NodeTelemetryFloats = MaxCells * 8                  // col, row, roomId, markState, wx, wz, flags, cellKind
	EdgeTelemetryFloats = 8                             // minimal stub for shared bridge telemetry interface
	PropTelemetryFloats = (MaxRooms + MaxCells) * 8     // rooms + pillars/linked props for public tests
)

// CellKind constants packed in CellItem.a.y and NodeTelemetry[7].
const (
	CellNormal    = 0
	CellPillar    = 1
	CellGiven     = 2
	CellLinkPair1 = 3
	CellLinkPair2 = 4
)

// MarkState constants packed in CellItem.a.z and NodeTelemetry[3].
const (
	MarkEmpty       = 0
	MarkManualCross = 1
	MarkPrism       = 2
)

// WallMask bits packed in CellItem.a.w (borders facing another room).
const (
	WallN = 1 << 0
	WallE = 1 << 1
	WallS = 1 << 2
	WallW = 1 << 3
)

// Cell visual flags packed in CellItem.b.x and NodeTelemetry[6] (zero solver spoilers!).
const (
	CellFlagAutoCross     = 1 << 0
	CellFlagRoomSatisfied = 1 << 1
	CellFlagError         = 1 << 2
	CellFlagHovered       = 1 << 3
	CellFlagHintPlace     = 1 << 4
	CellFlagHintRemove    = 1 << 5
	CellFlagBadgeCell     = 1 << 6
)

// Mechanics bitmask stored in StMechMask.
const (
	MechNone         uint32 = 0
	MechPillar       uint32 = 1 << 0
	MechSpecialQuota uint32 = 1 << 1
	MechLinked       uint32 = 1 << 2
)

// AlertKind stored in State[StAlertKind].
const (
	AlertNone          = 0
	AlertTouching      = 1
	AlertRowFull       = 2
	AlertColFull       = 3
	AlertRoomFull      = 4
	AlertLockedCell    = 5
	AlertLinkedBlocked = 6
)

// HintAction stored in State[StHintAction].
const (
	HintNone            = 0
	HintRoomForced      = 1
	HintRemoveConflict  = 2
	HintLineForced      = 3
	HintSqueezeForced   = 4
	HintLinkedForced    = 5
	HintDeductionForced = 6
)

// Chambers game-specific State slots [24..31].
const (
	StSelectedCell = core.StGameBase + 0
	StHoveredCell  = core.StGameBase + 1
	StHoveredRoom  = core.StGameBase + 2
	StHintCell     = core.StGameBase + 3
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
	Col         int
	Row         int
	RoomID      int
	Kind        int
	Mark        int
	LinkPartner int // -1 when unlinked
	WallMask    int
	AutoCross   bool
	AnimProg    float32
	FlashTimer  float32
	LiftY       float32
	WorldX      float32
	WorldZ      float32
}

type RoomState struct {
	Quota     int
	Placed    int
	Size      int
	BadgeCell int
	TintSeed  float32
}

type LinkPair struct {
	A    int
	B    int
	Kind int // CellLinkPair1 or CellLinkPair2
}

type LevelSpec struct {
	GridN      int
	Seed       uint32
	MechMask   uint32
	Difficulty int
	GivenCount int
	MinPillars int
}

type UndoSnapshot struct {
	Marks     [MaxCells]uint8
	HintCell  int
	HintAct   int
	HintTimer float32
}

type BoardGen struct {
	GridN       int
	RoomCount   int
	MechMask    uint32
	CellRoom    [MaxCells]int
	RoomQuota   [MaxRooms]int
	CellKind    [MaxCells]int
	LinkPartner [MaxCells]int
	FixedPrisms [MaxCells]bool
	Solution    [MaxCells]bool
	PairCount   int
	Pairs       [MaxLinkPairs]LinkPair
	Solved      bool
	DiffScore   int
	Attempt     int
	PillarCount int
}
