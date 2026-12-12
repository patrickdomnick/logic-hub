package trails

import "logic-hub/sim/core"

// LevelSpecForIndex returns the deterministic LevelSpec for 0-based level idx.
// Levels 0..99 use curated sawtooth seeds across 4 tiers (3x3 -> 6x6); 100+ rotate 5x5-6x6 deterministically.
func LevelSpecForIndex(idx int) LevelSpec {
	if idx < 0 {
		idx = 0
	}
	if idx < CuratedCount {
		return CuratedSpecs[idx]
	}

	step := idx - CuratedCount
	sizes := [4]int{5, 6, 5, 6}
	n := sizes[step%4]
	seed := core.MixSeed(0x54524149, uint32(idx+1)*2654435761)
	if seed == 0 {
		seed = 1
	}

	switch step % 4 {
	case 0:
		// Pure 5x5 Classic
		return LevelSpec{
			GridN:      n,
			Seed:       seed,
			MechMask:   MechNone,
			Difficulty: 3,
			MinClues:   8,
		}
	case 1:
		// 6x6 Barriers + Corner Beacons
		return LevelSpec{
			GridN:          n,
			Seed:           seed,
			MechMask:       MechBlockedBorder | MechBeacon,
			Difficulty:     3,
			BlockedBorders: 2,
			Beacons:        3,
			MinClues:       10,
		}
	case 2:
		// 5x5 Blocked Squares + Blocked Borders
		return LevelSpec{
			GridN:          n,
			Seed:           seed,
			MechMask:       MechBlockedSquare | MechBlockedBorder,
			Difficulty:     3,
			BlockedSquares: 2,
			BlockedBorders: 2,
			MinClues:       8,
		}
	default:
		// 6x6 Pure Classic
		return LevelSpec{
			GridN:      n,
			Seed:       seed,
			MechMask:   MechNone,
			Difficulty: 3,
			MinClues:   11,
		}
	}
}

// DailySpecForDate returns a shared UTC YYYYMMDD puzzle rotating 5x5-6x6 Pure Classic and Barriers/Beacons.
func DailySpecForDate(dateKey uint32) LevelSpec {
	if dateKey == 0 {
		dateKey = 20261211
	}
	seed := core.DailySeed(dateKey^0x54524C53, 3)
	roll := int(seed % 4)
	switch roll {
	case 0:
		return LevelSpec{
			GridN:      5,
			Seed:       seed,
			MechMask:   MechNone,
			Difficulty: 3,
			MinClues:   8,
		}
	case 1:
		return LevelSpec{
			GridN:          5,
			Seed:           seed,
			MechMask:       MechBlockedBorder | MechBeacon,
			Difficulty:     3,
			BlockedBorders: 2,
			Beacons:        2,
			MinClues:       8,
		}
	case 2:
		return LevelSpec{
			GridN:          6,
			Seed:           seed,
			MechMask:       MechBlockedSquare | MechBlockedBorder | MechBeacon,
			Difficulty:     3,
			BlockedSquares: 2,
			BlockedBorders: 2,
			Beacons:        2,
			MinClues:       10,
		}
	default:
		return LevelSpec{
			GridN:      6,
			Seed:       seed,
			MechMask:   MechNone,
			Difficulty: 3,
			MinClues:   11,
		}
	}
}
