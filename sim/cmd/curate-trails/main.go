package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"logic-hub/sim/core"
	"logic-hub/sim/games/trails"
)

type bandSpec struct {
	label          string
	count          int
	gridN          int
	mechMask       uint32
	difficulty     int
	blockedSquares int
	blockedBorders int
	beacons        int
	minClues       int
	seedBase       uint32
}

type candidate struct {
	spec  trails.LevelSpec
	score int
	fp    uint64
}

func boardFingerprint(b *trails.BoardGen) uint64 {
	var h uint64 = 14695981039346656037
	mix := func(v uint64) {
		h ^= v
		h *= 1099511628211
	}
	mix(uint64(b.GridN))
	total := b.GridN * b.GridN
	for i := 0; i < total; i++ {
		mix(uint64(b.Clues[i])*31 + uint64(b.CellKind[i])*7)
	}
	eTotal := 2 * b.GridN * (b.GridN + 1)
	for e := 0; e < eTotal; e++ {
		mix(uint64(b.EdgeKind[e]) + 1)
	}
	vTotal := (b.GridN + 1) * (b.GridN + 1)
	for v := 0; v < vTotal; v++ {
		mix(uint64(b.VertKind[v]) + 3)
	}
	return h
}

func main() {
	bands := []bandSpec{
		// Tier 1 (Lv 1..25): 3x3 Sawtooth (Guided Barriers -> Light Borders -> Pure Classic)
		{label: "Tier 1a: 3x3 Guided (1 BS + 1 BB)", count: 5, gridN: 3, mechMask: trails.MechBlockedSquare | trails.MechBlockedBorder, difficulty: 1, blockedSquares: 1, blockedBorders: 1, minClues: 3, seedBase: 101000},
		{label: "Tier 1b: 3x3 Guided (1 BS + 2 BB)", count: 4, gridN: 3, mechMask: trails.MechBlockedSquare | trails.MechBlockedBorder, difficulty: 1, blockedSquares: 1, blockedBorders: 2, minClues: 3, seedBase: 111000},
		{label: "Tier 1c: 3x3 Light Barriers (1-2 BB)", count: 8, gridN: 3, mechMask: trails.MechBlockedBorder, difficulty: 2, blockedBorders: 1, minClues: 2, seedBase: 121000},
		{label: "Tier 1d: 3x3 Pure Classic", count: 8, gridN: 3, mechMask: trails.MechNone, difficulty: 2, minClues: 3, seedBase: 131000},

		// Tier 2 (Lv 26..50): 4x4 Sawtooth (Guided Barriers -> Borders + Beacons -> Pure Classic)
		{label: "Tier 2a: 4x4 Guided (2 BS + 1-2 BB)", count: 9, gridN: 4, mechMask: trails.MechBlockedSquare | trails.MechBlockedBorder, difficulty: 2, blockedSquares: 2, blockedBorders: 2, minClues: 5, seedBase: 201000},
		{label: "Tier 2b: 4x4 Borders + Beacons (1-2 BB, 2 B)", count: 8, gridN: 4, mechMask: trails.MechBlockedBorder | trails.MechBeacon, difficulty: 2, blockedBorders: 2, beacons: 2, minClues: 4, seedBase: 221000},
		{label: "Tier 2c: 4x4 Pure Classic", count: 8, gridN: 4, mechMask: trails.MechNone, difficulty: 3, minClues: 5, seedBase: 241000},

		// Tier 3 (Lv 51..75): 5x5 Sawtooth (Guided Barriers -> Borders + Beacons -> Pure Classic)
		{label: "Tier 3a: 5x5 Guided (2-3 BS + 2-3 BB)", count: 9, gridN: 5, mechMask: trails.MechBlockedSquare | trails.MechBlockedBorder, difficulty: 2, blockedSquares: 3, blockedBorders: 2, minClues: 7, seedBase: 301000},
		{label: "Tier 3b: 5x5 Borders + Beacons (2 BB, 2 B)", count: 8, gridN: 5, mechMask: trails.MechBlockedBorder | trails.MechBeacon, difficulty: 3, blockedBorders: 2, beacons: 2, minClues: 6, seedBase: 321000},
		{label: "Tier 3c: 5x5 Pure Classic", count: 8, gridN: 5, mechMask: trails.MechNone, difficulty: 3, minClues: 7, seedBase: 341000},

		// Tier 4 (Lv 76..100): 6x6 Sawtooth (Guided Barriers -> Borders + Beacons -> Pure Classic)
		{label: "Tier 4a: 6x6 Guided (3-4 BS + 2-3 BB)", count: 9, gridN: 6, mechMask: trails.MechBlockedSquare | trails.MechBlockedBorder, difficulty: 2, blockedSquares: 3, blockedBorders: 3, minClues: 10, seedBase: 401000},
		{label: "Tier 4b: 6x6 Borders + Beacons (2 BB, 3 B)", count: 8, gridN: 6, mechMask: trails.MechBlockedBorder | trails.MechBeacon, difficulty: 3, blockedBorders: 2, beacons: 3, minClues: 8, seedBase: 421000},
		{label: "Tier 4c: 6x6 Pure Classic", count: 8, gridN: 6, mechMask: trails.MechNone, difficulty: 3, minClues: 10, seedBase: 441000},
	}

	seenFP := make(map[uint64]bool)
	seenSeed := make(map[uint32]bool)
	var all [trails.CuratedCount]trails.LevelSpec
	outIdx := 0

	for _, b := range bands {
		poolTarget := b.count * 2
		var pool []candidate
		for step := uint32(1); step <= 30000 && len(pool) < poolTarget; step++ {
			seed := core.MixSeed(b.seedBase, step*2654435761+17)
			if seed == 0 || seenSeed[seed] {
				continue
			}
			spec := trails.LevelSpec{
				GridN:          b.gridN,
				Seed:           seed,
				MechMask:       b.mechMask,
				Difficulty:     b.difficulty,
				BlockedSquares: b.blockedSquares,
				BlockedBorders: b.blockedBorders,
				Beacons:        b.beacons,
				MinClues:       b.minClues,
			}
			res := trails.GeneratePuzzleOnce(spec)
			if !res.Solved || !trails.MechanicsAreLoadBearing(&res, spec.Difficulty) {
				continue
			}
			fp := boardFingerprint(&res)
			if seenFP[fp] {
				continue
			}
			seenFP[fp] = true
			seenSeed[seed] = true
			pool = append(pool, candidate{spec: spec, score: res.DiffScore, fp: fp})
		}
		if len(pool) < b.count {
			fmt.Fprintf(os.Stderr, "FAILED band %s: found only %d/%d candidates\n", b.label, len(pool), b.count)
			os.Exit(1)
		}
		sort.Slice(pool, func(i, j int) bool {
			if pool[i].score != pool[j].score {
				return pool[i].score < pool[j].score
			}
			return pool[i].spec.Seed < pool[j].spec.Seed
		})
		for i := 0; i < b.count; i++ {
			all[outIdx] = pool[i].spec
			outIdx++
		}
		fmt.Printf("%-46s -> %2d curated (score range %d..%d from pool %d)\n", b.label, b.count, pool[0].score, pool[b.count-1].score, len(pool))
	}

	var sb strings.Builder
	sb.WriteString("package trails\n\n")
	sb.WriteString("// Code generated by sim/cmd/curate-trails/main.go; DO NOT EDIT.\n")
	sb.WriteString("// 100 handpicked solver-verified unique-solution sawtooth seeds across 4 tiers.\n\n")
	sb.WriteString("var CuratedSpecs = [CuratedCount]LevelSpec{\n")
	for i, sp := range all {
		switch i {
		case 0:
			sb.WriteString("\t// Tier 1 (Levels 1..25): 3x3 Sawtooth (Guided Barriers -> Light Borders -> Pure Classic)\n")
		case 25:
			sb.WriteString("\n\t// Tier 2 (Levels 26..50): 4x4 Sawtooth (Guided Barriers -> Borders + Beacons -> Pure Classic)\n")
		case 50:
			sb.WriteString("\n\t// Tier 3 (Levels 51..75): 5x5 Sawtooth (Guided Barriers -> Borders + Beacons -> Pure Classic)\n")
		case 75:
			sb.WriteString("\n\t// Tier 4 (Levels 76..100): 6x6 Sawtooth (Guided Barriers -> Borders + Beacons -> Pure Classic)\n")
		}
		sb.WriteString(fmt.Sprintf(
			"\t{GridN: %d, Seed: 0x%08x, MechMask: 0x%x, Difficulty: %d, BlockedSquares: %d, BlockedBorders: %d, Beacons: %d, MinClues: %d}, // Lv %d\n",
			sp.GridN, sp.Seed, sp.MechMask, sp.Difficulty, sp.BlockedSquares, sp.BlockedBorders, sp.Beacons, sp.MinClues, i+1,
		))
	}
	sb.WriteString("}\n")

	outPath := filepath.Join("games", "trails", "seeds.go")
	if err := os.WriteFile(outPath, []byte(sb.String()), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Wrote %d curated Trails seeds to %s\n", outIdx, outPath)
}
