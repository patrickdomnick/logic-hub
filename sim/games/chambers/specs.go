package chambers

import "logic-hub/sim/core"

// LevelSpecForIndex returns the deterministic LevelSpec for 0-based level idx.
// Levels 0..99 use curated ascending seeds across 4 tiers; 100+ continue deterministically.
func LevelSpecForIndex(idx int) LevelSpec {
	if idx < 0 {
		idx = 0
	}
	if idx < CuratedCount {
		return CuratedSpecs[idx]
	}

	step := idx - CuratedCount
	sizes := [4]int{8, 9, 10, 10}
	mechs := [4]uint32{
		MechNone,
		MechPillar,
		MechPillar | MechSpecialQuota,
		MechPillar | MechSpecialQuota | MechLinked,
	}
	n := sizes[(step/2)%4]
	if step%3 == 2 {
		n = 10
	}
	mech := mechs[step%4]
	seed := core.MixSeed(0x6C6F6769, uint32(idx+1)*2654435761)
	if seed == 0 {
		seed = 1
	}
	return LevelSpec{
		GridN:      n,
		Seed:       seed,
		MechMask:   mech,
		Difficulty: 3 + (step % 3),
		GivenCount: 0,
	}
}

// DailySpecForDate returns a shared UTC YYYYMMDD puzzle rotating sizes and mechanics.
func DailySpecForDate(dateKey uint32) LevelSpec {
	if dateKey == 0 {
		dateKey = 20261211
	}
	seed := core.DailySeed(dateKey^0x4348414D, 2)
	roll := int(seed % 6)
	n := 9
	mech := MechPillar | MechSpecialQuota
	switch roll {
	case 0:
		n = 8
		mech = MechPillar
	case 1, 2:
		n = 9
		mech = MechPillar | MechSpecialQuota
	default:
		n = 10
		mech = MechPillar | MechSpecialQuota | MechLinked
	}
	return LevelSpec{
		GridN:      n,
		Seed:       seed,
		MechMask:   mech,
		Difficulty: 4,
		GivenCount: 0,
	}
}
