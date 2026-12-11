package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"logic-hub/sim/games/bridges"
)

type bandSpec struct {
	label      string
	count      int
	cols       int
	rows       int
	mechMask   uint32
	difficulty int
	seedBase   uint32
}

type candidate struct {
	spec  bridges.LevelSpec
	score int
	fp    uint64
}

func fingerprint(res *bridges.GenResult, cols, rows int) uint64 {
	var h uint64 = 14695981039346656037
	mix := func(v uint64) {
		h ^= v
		h *= 1099511628211
	}
	mix(uint64(cols))
	mix(uint64(rows))
	var coords []int
	for i := 0; i < res.NodeCnt; i++ {
		coords = append(coords, res.Nodes[i].Row*1000+res.Nodes[i].Col*10+res.Nodes[i].Target)
	}
	sort.Ints(coords)
	for _, c := range coords {
		mix(uint64(c))
	}
	var pcoords []int
	for i := 0; i < res.PropCnt; i++ {
		pcoords = append(pcoords, res.Props[i].Row*100+res.Props[i].Col*10+res.Props[i].Kind)
	}
	sort.Ints(pcoords)
	for _, p := range pcoords {
		mix(uint64(p))
	}
	return h
}

func difficultyScore(res *bridges.GenResult, solverSteps int) int {
	doubles := 0
	for i := 0; i < res.SolCnt; i++ {
		if res.SolEdges[i].Count == 2 {
			doubles++
		}
	}
	loops := res.SolCnt - (res.NodeCnt - 1)
	if loops < 0 {
		loops = 0
	}
	return solverSteps*10 + res.NodeCnt*12 + doubles*6 + loops*18 + res.PropCnt*15
}

func main() {
	bands := []bandSpec{
		// Tier 1: Classic (Levels 1..25)
		{label: "Tier 1a: Classic 4x4", count: 5, cols: 4, rows: 4, mechMask: bridges.MechNone, difficulty: 0, seedBase: 10000},
		{label: "Tier 1b: Classic 5x5", count: 8, cols: 5, rows: 5, mechMask: bridges.MechNone, difficulty: 1, seedBase: 20000},
		{label: "Tier 1c: Classic 6x6", count: 12, cols: 6, rows: 6, mechMask: bridges.MechNone, difficulty: 2, seedBase: 30000},

		// Tier 2: + Roadblocks (Levels 26..50)
		{label: "Tier 2a: Roadblocks 6x6", count: 8, cols: 6, rows: 6, mechMask: bridges.MechRoadblock, difficulty: 2, seedBase: 110000},
		{label: "Tier 2b: Roadblocks 7x7", count: 9, cols: 7, rows: 7, mechMask: bridges.MechRoadblock, difficulty: 3, seedBase: 120000},
		{label: "Tier 2c: Roadblocks 8x8", count: 8, cols: 8, rows: 8, mechMask: bridges.MechRoadblock, difficulty: 4, seedBase: 130000},

		// Tier 3: + Overpasses (Levels 51..75)
		{label: "Tier 3a: Overpasses 7x7", count: 8, cols: 7, rows: 7, mechMask: bridges.MechOverpass, difficulty: 3, seedBase: 210000},
		{label: "Tier 3b: Overpasses 8x8", count: 9, cols: 8, rows: 8, mechMask: bridges.MechOverpass, difficulty: 4, seedBase: 220000},
		{label: "Tier 3c: Overpasses 9x9", count: 8, cols: 9, rows: 9, mechMask: bridges.MechOverpass, difficulty: 5, seedBase: 230000},

		// Tier 4: Roadblocks + Overpasses (Levels 76..100)
		{label: "Tier 4a: Both 8x8", count: 10, cols: 8, rows: 8, mechMask: bridges.MechBoth, difficulty: 4, seedBase: 310000},
		{label: "Tier 4b: Both 9x9", count: 8, cols: 9, rows: 9, mechMask: bridges.MechBoth, difficulty: 5, seedBase: 320000},
		{label: "Tier 4c: Both 10x10", count: 7, cols: 10, rows: 10, mechMask: bridges.MechBoth, difficulty: 5, seedBase: 330000},
	}

	seenFP := make(map[uint64]bool)
	var all [bridges.CuratedCount]bridges.LevelSpec
	outIdx := 0

	for _, b := range bands {
		poolTarget := b.count * 3
		var pool []candidate
		for step := uint32(1); step <= 400000 && len(pool) < poolTarget; step++ {
			seed := b.seedBase + step*13 + 7
			cand := bridges.GeneratePuzzleOnce(b.cols, b.rows, seed, b.mechMask, b.difficulty, 0, true)
			if !bridges.HasRequestedMechanics(&cand, b.mechMask) {
				continue
			}
			if (b.mechMask&bridges.MechRoadblock) != 0 && cand.RbProven < 1 {
				continue
			}
			if !bridges.MechanicsAreLoadBearing(&cand) {
				continue
			}
			count, steps, complete := bridges.CountSolutions(&cand, 40000)
			if !complete || count != 1 {
				continue
			}
			fp := fingerprint(&cand, b.cols, b.rows)
			if seenFP[fp] {
				continue
			}
			seenFP[fp] = true
			pool = append(pool, candidate{
				spec: bridges.LevelSpec{
					Cols:       b.cols,
					Rows:       b.rows,
					Seed:       seed,
					MechMask:   b.mechMask,
					Difficulty: b.difficulty,
				},
				score: difficultyScore(&cand, steps),
				fp:    fp,
			})
		}

		if len(pool) < b.count {
			fmt.Fprintf(os.Stderr, "ERROR: band %s found only %d/%d unique seeds\n", b.label, len(pool), b.count)
			os.Exit(1)
		}

		sort.Slice(pool, func(i, j int) bool {
			if pool[i].score != pool[j].score {
				return pool[i].score < pool[j].score
			}
			return pool[i].spec.Seed < pool[j].spec.Seed
		})

		// Pick evenly across the sorted difficulty pool (ensuring ascending progression across the band)
		for i := 0; i < b.count; i++ {
			pickIdx := i
			if b.count > 1 && len(pool) > b.count {
				pickIdx = (i * (len(pool) - 1)) / (b.count - 1)
			}
			all[outIdx] = pool[pickIdx].spec
			outIdx++
		}
		fmt.Printf("%-26s curated=%2d (pool=%2d, score=%d..%d)\n", b.label, b.count, len(pool), pool[0].score, pool[len(pool)-1].score)
	}

	if outIdx != bridges.CuratedCount {
		fmt.Fprintf(os.Stderr, "ERROR: curated count %d != %d\n", outIdx, bridges.CuratedCount)
		os.Exit(1)
	}

	var sb strings.Builder
	sb.WriteString("package bridges\n\n")
	sb.WriteString("// Code generated by `go run ./cmd/curate-seeds`; DO NOT EDIT BY HAND.\n")
	sb.WriteString("// All 100 seeds are verified unique-solution, attempt-0 deterministic, and sorted in ascending difficulty.\n")
	sb.WriteString("var CuratedSpecs = [CuratedCount]LevelSpec{\n")

	mechExpr := func(m uint32) string {
		switch m {
		case bridges.MechNone:
			return "MechNone"
		case bridges.MechRoadblock:
			return "MechRoadblock"
		case bridges.MechOverpass:
			return "MechOverpass"
		default:
			return "MechBoth"
		}
	}

	for i, s := range all {
		if i == 0 {
			sb.WriteString("\t// Tier 1 (Levels 1-25): Classic 4x4 -> 6x6\n")
		} else if i == 25 {
			sb.WriteString("\n\t// Tier 2 (Levels 26-50): + Roadblocks 6x6 -> 8x8\n")
		} else if i == 50 {
			sb.WriteString("\n\t// Tier 3 (Levels 51-75): + Overpasses 7x7 -> 9x9\n")
		} else if i == 75 {
			sb.WriteString("\n\t// Tier 4 (Levels 76-100): Roadblocks + Overpasses 8x8 -> 10x10\n")
		}
		sb.WriteString(fmt.Sprintf("\t{Cols: %d, Rows: %d, Seed: %d, MechMask: %s, Difficulty: %d}, // Level %d\n",
			s.Cols, s.Rows, s.Seed, mechExpr(s.MechMask), s.Difficulty, i+1))
	}
	sb.WriteString("}\n")

	outPath := filepath.Join("games", "bridges", "seeds.go")
	if err := os.WriteFile(outPath, []byte(sb.String()), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR writing %s: %v\n", outPath, err)
		os.Exit(1)
	}
	fmt.Printf("Wrote %d curated seeds to sim/%s\n", outIdx, outPath)
}
