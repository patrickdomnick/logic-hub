package core

// Universal game phases shared by every Logic Hub game.
const (
	PhasePlaying  = 0
	PhaseComplete = 1
)

// Universal game modes shared by every Logic Hub game.
const (
	ModeSequence = 0
	ModeDaily    = 1
)

// Universal state buffer layout (32 float32 slots).
// Slots 0..23 are shared across all games; slots 24..31 are game-specific.
const (
	StateFloats = 32

	StPhase         = 0
	StMode          = 1
	StLevelIndex    = 2 // 0-based for ModeSequence; 0 for ModeDaily (never pack YYYYMMDD in float32!)
	StGridCols      = 3
	StGridRows      = 4
	StProgressDone  = 5
	StProgressTotal = 6
	StUndoCount     = 7
	StHintCount     = 8
	StThemeIdx      = 9
	StSolarHour     = 10
	StIsSettled     = 11
	StShockProgress = 12
	StSeedLo        = 13
	StSeedHi        = 14
	StMechMask      = 15

	// Monotonic audio event counters [16..23]
	StAudioPrimarySeq   = 16
	StAudioSecondarySeq = 17
	StAudioRemoveSeq    = 18
	StAudioSatisfySeq   = 19
	StAudioBlockedSeq   = 20
	StAudioUndoSeq      = 21
	StAudioHintSeq      = 22
	StAudioVictorySeq   = 23

	// Game-specific state region starts at slot 24.
	StGameBase = 24
)
