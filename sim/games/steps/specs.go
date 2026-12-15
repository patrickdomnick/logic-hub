package steps

import "logic-hub/sim/core"

// ProfileForIndex returns the sawtooth 4-tier difficulty blueprint for levels 0..99.
//
// Tier 1 (0..24  · Narrow Strips 2×6 → 3×6, numbers 1–5):
//   0..8   Guided (Start badge + guiding roadblocks)
//   9..16  Start-free narrow + roadblocks
//   17..24 Pure narrow 3×6 & first notched silhouettes
//
// Tier 2 (25..49 · Rooms & Courtyards 4×5 → 5×5, numbers 1–6):
//   25..32 Guided (Start badge returns briefly for wider rooms + Partition Walls)
//   33..41 Start-free Hollow Courtyards & Partition Walls
//   42..49 Pure/sculpted 5×5
//
// Tier 3 (50..74 · Directed Halls 5×5 → 5×6, numbers 1–7):
//   50..57 Guided (Start badge + One-Way Chevrons debut)
//   58..66 Start-free One-Way Chevrons + Partition Walls + Courtyards
//   67..74 Pure/sculpted 5×6
//
// Tier 4 (75..99 · Master Blueprints 5×6 → 6×6 & sculpted 7×7 courtyards, numbers 1–7):
//   75..81 Guided size ease-in on 6×6 / sculpted 7×7
//   82..91 Start-free full mechanic mix (Courtyards + Walls + Chevrons)
//   92..99 Start-free Master 6×6 & grand sculpted 7×7 finales
func ProfileForIndex(idx int) LevelSpec {
	if idx < 0 {
		idx = 0
	}
	// Tier 1: Levels 1–25 (Narrow Strips)
	if idx < 25 {
		if idx < 4 {
			return LevelSpec{Cols: 2, Rows: 5 + idx/2, MechMask: MechStart, ShapeKind: ShapeRect, ShowStart: true, MaxClue: 4, Difficulty: 1}
		}
		if idx < 9 {
			return LevelSpec{Cols: 3, Rows: 5, MechMask: MechStart | MechRoadblock, ShapeKind: ShapeRect, ShowStart: true, MaxClue: 5, Roadblocks: 1, Difficulty: 1}
		}
		if idx < 17 {
			rows := 5
			if idx >= 13 {
				rows = 6
			}
			return LevelSpec{Cols: 3, Rows: rows, MechMask: MechRoadblock, ShapeKind: ShapeRect, ShowStart: false, MaxClue: 5, Roadblocks: 1, Difficulty: 2}
		}
		if idx < 21 {
			return LevelSpec{Cols: 3, Rows: 6, MechMask: MechNone, ShapeKind: ShapeRect, ShowStart: false, MaxClue: 5, Difficulty: 2}
		}
		return LevelSpec{Cols: 4, Rows: 5, MechMask: MechCutout, ShapeKind: ShapeNotch, ShowStart: false, MaxClue: 5, Difficulty: 2}
	}

	// Tier 2: Levels 26–50 (Rooms & Courtyards + Partition Walls)
	if idx < 50 {
		sub := idx - 25
		if sub < 4 {
			return LevelSpec{Cols: 4, Rows: 5, MechMask: MechStart | MechWall, ShapeKind: ShapeRect, ShowStart: true, MaxClue: 5, Walls: 3, Difficulty: 2}
		}
		if sub < 8 {
			return LevelSpec{Cols: 4, Rows: 5, MechMask: MechStart | MechCutout | MechWall, ShapeKind: ShapeNotch, ShowStart: true, MaxClue: 6, Walls: 3, Difficulty: 2}
		}
		if sub < 13 {
			return LevelSpec{Cols: 5, Rows: 5, MechMask: MechCutout | MechWall, ShapeKind: ShapeCourtyard, ShowStart: false, MaxClue: 6, Walls: 4, Difficulty: 3}
		}
		if sub < 17 {
			return LevelSpec{Cols: 5, Rows: 5, MechMask: MechRoadblock | MechWall, ShapeKind: ShapeRect, ShowStart: false, MaxClue: 6, Roadblocks: 1, Walls: 4, Difficulty: 3}
		}
		if sub < 21 {
			return LevelSpec{Cols: 5, Rows: 5, MechMask: MechCutout, ShapeKind: ShapeCourtyard, ShowStart: false, MaxClue: 6, Difficulty: 3}
		}
		return LevelSpec{Cols: 5, Rows: 5, MechMask: MechNone, ShapeKind: ShapeRect, ShowStart: false, MaxClue: 6, Difficulty: 3}
	}

	// Tier 3: Levels 51–75 (Directed Halls + One-Way Chevrons)
	if idx < 75 {
		sub := idx - 50
		if sub < 4 {
			return LevelSpec{Cols: 4, Rows: 5, MechMask: MechStart | MechChevron, ShapeKind: ShapeRect, ShowStart: true, MaxClue: 6, Chevrons: 2, Difficulty: 3}
		}
		if sub < 8 {
			return LevelSpec{Cols: 5, Rows: 5, MechMask: MechStart | MechCutout | MechChevron, ShapeKind: ShapeCourtyard, ShowStart: true, MaxClue: 6, Chevrons: 3, Difficulty: 3}
		}
		if sub < 13 {
			return LevelSpec{Cols: 5, Rows: 5, MechMask: MechWall | MechChevron, ShapeKind: ShapeRect, ShowStart: false, MaxClue: 7, Walls: 3, Chevrons: 3, Difficulty: 3}
		}
		if sub < 17 {
			return LevelSpec{Cols: 5, Rows: 6, MechMask: MechCutout | MechWall | MechChevron, ShapeKind: ShapeCourtyard, ShowStart: false, MaxClue: 7, Walls: 4, Chevrons: 3, Difficulty: 4}
		}
		if sub < 21 {
			return LevelSpec{Cols: 5, Rows: 6, MechMask: MechCutout | MechRoadblock, ShapeKind: ShapeNotch, ShowStart: false, MaxClue: 7, Roadblocks: 1, Difficulty: 4}
		}
		return LevelSpec{Cols: 5, Rows: 6, MechMask: MechWall, ShapeKind: ShapeRect, ShowStart: false, MaxClue: 7, Walls: 3, Difficulty: 4}
	}

	// Tier 4: Levels 76–100 (Master Blueprints: 6×6 & Sculpted 7×7 Courtyards)
	if idx < 100 {
		sub := idx - 75
		if sub < 4 {
			return LevelSpec{Cols: 6, Rows: 6, MechMask: MechStart | MechCutout | MechWall, ShapeKind: ShapeCourtyard, ShowStart: true, MaxClue: 7, Walls: 5, Difficulty: 4}
		}
		if sub < 7 {
			return LevelSpec{Cols: 6, Rows: 6, MechMask: MechStart | MechWall | MechChevron, ShapeKind: ShapeRect, ShowStart: true, MaxClue: 7, Walls: 5, Chevrons: 3, Difficulty: 4}
		}
		if sub < 12 {
			return LevelSpec{Cols: 6, Rows: 6, MechMask: MechCutout | MechWall | MechChevron, ShapeKind: ShapeCourtyard, ShowStart: false, MaxClue: 7, Walls: 5, Chevrons: 3, Difficulty: 4}
		}
		if sub < 17 {
			return LevelSpec{Cols: 7, Rows: 7, MechMask: MechCutout | MechWall | MechChevron, ShapeKind: ShapeCourtyard, ShowStart: false, MaxClue: 7, Walls: 6, Chevrons: 4, Difficulty: 5}
		}
		if sub < 21 {
			return LevelSpec{Cols: 6, Rows: 6, MechMask: MechCutout | MechRoadblock | MechWall, ShapeKind: ShapeNotch, ShowStart: false, MaxClue: 7, Roadblocks: 2, Walls: 4, Difficulty: 5}
		}
		if sub < 23 {
			return LevelSpec{Cols: 6, Rows: 6, MechMask: MechWall, ShapeKind: ShapeRect, ShowStart: false, MaxClue: 7, Walls: 4, Difficulty: 5}
		}
		return LevelSpec{Cols: 7, Rows: 7, MechMask: MechCutout | MechWall | MechChevron, ShapeKind: ShapeCourtyard, ShowStart: false, MaxClue: 7, Walls: 6, Chevrons: 3, Difficulty: 5}
	}

	return endlessSpecForIndex(idx)
}

func endlessSpecForIndex(idx int) LevelSpec {
	rot := (idx - CuratedCount) % 6
	seed := core.MixSeed(0x57E95001, uint32(idx+1)*0x9E3779B9)
	switch rot {
	case 0:
		return LevelSpec{Cols: 5, Rows: 5, Seed: seed, MechMask: MechWall | MechChevron, ShapeKind: ShapeRect, MaxClue: 7, Walls: 3, Chevrons: 3, Difficulty: 4}
	case 1:
		return LevelSpec{Cols: 5, Rows: 6, Seed: seed, MechMask: MechCutout | MechWall, ShapeKind: ShapeCourtyard, MaxClue: 7, Walls: 4, Difficulty: 4}
	case 2:
		return LevelSpec{Cols: 6, Rows: 6, Seed: seed, MechMask: MechCutout | MechWall | MechChevron, ShapeKind: ShapeCourtyard, MaxClue: 7, Walls: 5, Chevrons: 3, Difficulty: 4}
	case 3:
		return LevelSpec{Cols: 5, Rows: 6, Seed: seed, MechMask: MechRoadblock | MechChevron, ShapeKind: ShapeNotch, MaxClue: 7, Roadblocks: 1, Chevrons: 3, Difficulty: 4}
	case 4:
		return LevelSpec{Cols: 6, Rows: 6, Seed: seed, MechMask: MechWall, ShapeKind: ShapeRect, MaxClue: 7, Walls: 5, Difficulty: 5}
	default:
		return LevelSpec{Cols: 7, Rows: 7, Seed: seed, MechMask: MechCutout | MechWall | MechChevron, ShapeKind: ShapeCourtyard, MaxClue: 7, Walls: 6, Chevrons: 3, Difficulty: 5}
	}
}

// LevelSpecForIndex returns curated specs for 0..99 and deterministic endless specs for 100+.
func LevelSpecForIndex(idx int) LevelSpec {
	if idx < 0 {
		idx = 0
	}
	if idx < len(CuratedSpecs) {
		return CuratedSpecs[idx]
	}
	return endlessSpecForIndex(idx)
}

// DailySpecForDate returns the deterministic UTC YYYYMMDD Daily Steps puzzle spec.
func DailySpecForDate(dateKey uint32) LevelSpec {
	seed := core.DailySeed(0x57E9DA17, dateKey)
	rot := int(seed % 5)
	switch rot {
	case 0:
		return LevelSpec{Cols: 5, Rows: 5, Seed: seed, MechMask: MechCutout | MechWall, ShapeKind: ShapeCourtyard, MaxClue: 6, Walls: 4, Difficulty: 3}
	case 1:
		return LevelSpec{Cols: 5, Rows: 6, Seed: seed, MechMask: MechWall | MechChevron, ShapeKind: ShapeRect, MaxClue: 7, Walls: 4, Chevrons: 3, Difficulty: 4}
	case 2:
		return LevelSpec{Cols: 6, Rows: 6, Seed: seed, MechMask: MechCutout | MechWall | MechChevron, ShapeKind: ShapeCourtyard, MaxClue: 7, Walls: 5, Chevrons: 3, Difficulty: 4}
	case 3:
		return LevelSpec{Cols: 5, Rows: 6, Seed: seed, MechMask: MechCutout | MechRoadblock | MechChevron, ShapeKind: ShapeNotch, MaxClue: 7, Roadblocks: 1, Chevrons: 3, Difficulty: 4}
	default:
		return LevelSpec{Cols: 6, Rows: 6, Seed: seed, MechMask: MechWall | MechChevron, ShapeKind: ShapeRect, MaxClue: 7, Walls: 5, Chevrons: 3, Difficulty: 4}
	}
}
