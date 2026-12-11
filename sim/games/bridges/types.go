package bridges

import "logic-hub/sim/core"

const (
	MaxNodes     = 48
	MaxEdges     = 84
	MaxProps     = 24
	MaxUndo      = 512
	CuratedCount = 100
)

// Spatial mechanic bitmask flags for Bridges.
const (
	MechNone      uint32 = 0
	MechRoadblock uint32 = 1 << 0
	MechOverpass  uint32 = 1 << 1
	MechBoth      uint32 = MechRoadblock | MechOverpass
)

// Prop kinds on non-station grid cells.
const (
	PropNone      = 0
	PropRoadblock = 1
	PropOverpass  = 2
)

// Guardrail alert kinds.
const (
	AlertNone         = 0
	AlertCrossing     = 1
	AlertCapacity     = 2
	AlertDisconnected = 3
)

// Hint action kinds.
const (
	HintNone   = 0
	HintAdd    = 1
	HintRemove = 2
)

// Scene ABI constants — must match src/games/bridges/index.ts & shader.wgsl.
const (
	SceneHeaderFloats  = 32
	ScenePaletteFloats = core.NumPaletteColors * 4
	SceneNodesOffset   = SceneHeaderFloats + ScenePaletteFloats // 56
	SceneEdgesOffset   = SceneNodesOffset + MaxNodes*8         // 440
	ScenePropsOffset   = SceneEdgesOffset + MaxEdges*8         // 1112
	SceneFloats        = ScenePropsOffset + MaxProps*8         // 1304 (5216 bytes)

	NodeTelemetryFloats = MaxNodes * 8
	EdgeTelemetryFloats = MaxEdges * 8
	PropTelemetryFloats = MaxProps * 8
)

// Packed NodeItem.info.z flags (safe integer bits in float32).
const (
	NodeFlagSelected      = 1 << 0
	NodeFlagSatisfied     = 1 << 1
	NodeFlagIsolated      = 1 << 2
	NodeFlagError         = 1 << 3
	NodeFlagValidNeighbor = 1 << 4
	NodeFlagHovered       = 1 << 5
)

// Packed EdgeItem.info.w flags.
const (
	EdgeFlagHovered    = 1 << 0
	EdgeFlagOverpass   = 1 << 1
	EdgeFlagHintAdd    = 1 << 2
	EdgeFlagHintRemove = 1 << 3
)

// Game-specific state buffer indices (slots 24..31).
const (
	StSelectedNode = core.StGameBase + 0
	StHoveredNode  = core.StGameBase + 1
	StHoveredEdge  = core.StGameBase + 2
	StHintEdge     = core.StGameBase + 3
	StHintAction   = core.StGameBase + 4
	StAlertKind    = core.StGameBase + 5
	StActiveEdges  = core.StGameBase + 6
	StComponents   = core.StGameBase + 7
)

// LevelSpec defines a deterministic Bridges puzzle specification.
type LevelSpec struct {
	Cols       int
	Rows       int
	Seed       uint32
	MechMask   uint32
	Difficulty int
}

// NodeDef defines one island station on the puzzle grid.
type NodeDef struct {
	Col    int
	Row    int
	Target int // 1..8
}

// PropDef defines a non-station cell obstacle or overpass.
type PropDef struct {
	Col  int
	Row  int
	Kind int // PropRoadblock or PropOverpass
}

// SolEdgeDef stores a verified solution edge (internal / tests / hint fallback only).
type SolEdgeDef struct {
	C0, R0 int
	C1, R1 int
	Count  int
}

type NodeState struct {
	Col        int
	Row        int
	Target     int
	Connected  int
	WorldX     float32
	WorldZ     float32
	PulseTimer float32
	ErrorTimer float32
	Isolated   bool
}

type EdgeState struct {
	A             int
	B             int
	Count         int // 0, 1, or 2
	SolutionCount int // internal verified solution weight; NEVER packed into render/telemetry buffers
	IsHorizontal  bool
	HasOverpass   bool
	AnimProgress  float32
	FlashTimer    float32
}

type PropState struct {
	Col    int
	Row    int
	Kind   int
	WorldX float32
	WorldZ float32
	HasH   bool
	HasV   bool
	Seed   float32
}

type UndoEntry struct {
	EdgeIdx   int
	PrevCount int
	NewCount  int
}
