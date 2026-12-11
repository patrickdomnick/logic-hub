package bridges

import "logic-hub/sim/core"

type genProfile struct {
	targetNodes int
	maxNodeDeg  int
	doublePct   int
	maxLoops    int
	rbQuota     int
	passQuota   int
}

func profileFor(cols, rows, difficulty int) genProfile {
	area := cols * rows
	if difficulty < 0 {
		difficulty = 0
	}
	if difficulty > 5 {
		difficulty = 5
	}

	switch difficulty {
	case 0: // 4x4 warmup: 4-5 stations, pure tree
		nodes := area * 28 / 100
		if nodes < 4 {
			nodes = 4
		}
		if nodes > 5 {
			nodes = 5
		}
		return genProfile{targetNodes: nodes, maxNodeDeg: 3, doublePct: 12, maxLoops: 0, rbQuota: 1, passQuota: 1}
	case 1: // 5x5 early: 6-7 stations, 0-1 loop
		nodes := area * 26 / 100
		if nodes < 6 {
			nodes = 6
		}
		if nodes > 7 {
			nodes = 7
		}
		return genProfile{targetNodes: nodes, maxNodeDeg: 4, doublePct: 18, maxLoops: 1, rbQuota: 1, passQuota: 1}
	case 2: // 5x5-6x6: 8-12 stations
		nodes := area*28/100 + 1
		if nodes < 8 {
			nodes = 8
		}
		if nodes > 12 {
			nodes = 12
		}
		maxDeg, loops, dbl := 4, 1, 24
		if cols >= 6 || rows >= 6 {
			maxDeg, loops, dbl = 5, 2, 28
		}
		return genProfile{targetNodes: nodes, maxNodeDeg: maxDeg, doublePct: dbl, maxLoops: loops, rbQuota: 2, passQuota: 1}
	case 3: // 7x7: 12-16 stations
		nodes := area * 29 / 100
		if nodes < 12 {
			nodes = 12
		}
		if nodes > 16 {
			nodes = 16
		}
		return genProfile{targetNodes: nodes, maxNodeDeg: 6, doublePct: 35, maxLoops: 3, rbQuota: 2, passQuota: 2}
	case 4: // 8x8: 16-21 stations
		nodes := area * 30 / 100
		if nodes < 16 {
			nodes = 16
		}
		if nodes > 21 {
			nodes = 21
		}
		return genProfile{targetNodes: nodes, maxNodeDeg: 7, doublePct: 40, maxLoops: 5, rbQuota: 3, passQuota: 2}
	default: // 9x9-10x10: 20-28 stations
		nodes := area * 29 / 100
		if cols >= 10 || rows >= 10 {
			nodes = 26
		}
		if nodes < 20 {
			nodes = 20
		}
		if nodes > 28 {
			nodes = 28
		}
		loops, dbl := 6, 42
		if cols >= 10 || rows >= 10 {
			loops, dbl = 7, 46
		}
		return genProfile{targetNodes: nodes, maxNodeDeg: 8, doublePct: dbl, maxLoops: loops, rbQuota: 3, passQuota: 2}
	}
}

// LevelSpecForIndex returns the deterministic spec for 0-based sequence index idx.
// Indices 0..99 return the 100 handpicked curated seeds; 100+ rotate varied deterministic 7x7..10x10 boards.
func LevelSpecForIndex(idx int) LevelSpec {
	if idx < 0 {
		idx = 0
	}
	if idx < CuratedCount {
		return CuratedSpecs[idx]
	}
	sizes := [6]int{7, 8, 9, 8, 10, 9}
	mechs := [4]uint32{MechNone, MechRoadblock, MechOverpass, MechBoth}
	sz := sizes[(idx-CuratedCount)%len(sizes)]
	mech := mechs[(idx-CuratedCount)%len(mechs)]
	diff := 3
	if sz >= 10 || sz == 9 {
		diff = 5
	} else if sz == 8 {
		diff = 4
	}
	return LevelSpec{
		Cols:       sz,
		Rows:       sz,
		Seed:       core.MixSeed(0x42524944, uint32(idx)),
		MechMask:   mech,
		Difficulty: diff,
	}
}

// DailySpecForDate derives a deterministic daily Bridges spec from UTC YYYYMMDD.
func DailySpecForDate(dateKey uint32) LevelSpec {
	if dateKey == 0 {
		dateKey = 20261210
	}
	seed := core.DailySeed(0x42524944, dateKey)
	sizes := [4]int{6, 7, 8, 9}
	sz := sizes[(seed>>4)%4]
	mechs := [4]uint32{MechNone, MechRoadblock, MechOverpass, MechBoth}
	mech := mechs[(seed>>8)%4]
	diff := 2
	if sz == 7 {
		diff = 3
	} else if sz == 8 {
		diff = 4
	} else if sz >= 9 {
		diff = 5
	}
	return LevelSpec{
		Cols:       sz,
		Rows:       sz,
		Seed:       seed,
		MechMask:   mech,
		Difficulty: diff,
	}
}
