package steps

import (
	"testing"

	"logic-hub/sim/core"
)

func TestCurated100SeedsUniqueAndSolvable(t *testing.T) {
	if len(CuratedSpecs) != CuratedCount {
		t.Fatalf("expected %d curated specs, got %d", CuratedCount, len(CuratedSpecs))
	}
	for i := 0; i < CuratedCount; i++ {
		spec := LevelSpecForIndex(i)
		bg := GeneratePuzzle(spec)
		if !bg.Solved {
			t.Fatalf("level %d failed to generate solved board", i+1)
		}
		sols, _, aborted := CountSolutions(&bg, 2, 200000, nil, nil)
		if aborted || sols != 1 {
			t.Fatalf("level %d (%dx%d seed=0x%08X): expected 1 unique solution, got sols=%d aborted=%v",
				i+1, bg.Cols, bg.Rows, spec.Seed, sols, aborted)
		}

		// Verify sum of all numbers == total empty walkable tiles
		emptyCount := 0
		clueSum := 0
		for c := 0; c < bg.Cols*bg.Rows; c++ {
			if bg.CellKind[c] == CellEmpty {
				emptyCount++
			} else if bg.CellKind[c] == CellNumber {
				if bg.Clues[c] < 1 || bg.Clues[c] > MaxClue {
					t.Fatalf("level %d: clue %d out of 1..%d bounds", i+1, bg.Clues[c], MaxClue)
				}
				clueSum += bg.Clues[c]
			}
		}
		if clueSum != emptyCount {
			t.Fatalf("level %d: sum(clues)=%d != emptyCount=%d", i+1, clueSum, emptyCount)
		}

		// Play through the exact unique solution on Engine and verify pure rule-based victory!
		var eng Engine
		eng.LoadLevel(i)
		for ei := 0; ei < eng.EdgeCount; ei++ {
			if eng.SolutionEdges[ei] {
				if !eng.ToggleEdgePath(ei) {
					t.Fatalf("level %d: failed to place solution edge %d", i+1, ei)
				}
			}
		}
		if eng.Phase != core.PhaseComplete {
			t.Fatalf("level %d: placing all solution edges did not complete board (done=%d/%d)",
				i+1, eng.ProgressDone, eng.ProgressTotal)
		}
	}
}

func TestEndlessAndDailyDeterminism(t *testing.T) {
	for _, idx := range []int{100, 101, 102, 103, 104, 105} {
		var e1, e2 Engine
		e1.LoadLevel(idx)
		e2.LoadLevel(idx)
		if e1.Cols != e2.Cols || e1.Rows != e2.Rows || e1.ExitCell != e2.ExitCell || e1.WalkableCount != e2.WalkableCount {
			t.Fatalf("endless level %d not deterministic", idx+1)
		}
		if e1.ShownStartCell != -1 {
			t.Fatalf("endless level %d should be Start-free", idx+1)
		}
	}

	dates := []uint32{20261215, 20261216, 20261217, 20270101}
	for _, d := range dates {
		var d1, d2 Engine
		d1.LoadDaily(d)
		d2.LoadDaily(d)
		if d1.Seed != d2.Seed || d1.ExitCell != d2.ExitCell || d1.EdgeCount != d2.EdgeCount {
			t.Fatalf("daily %d not deterministic", d)
		}
		for ei := 0; ei < d1.EdgeCount; ei++ {
			if d1.SolutionEdges[ei] {
				d1.ToggleEdgePath(ei)
			}
		}
		if d1.Phase != core.PhaseComplete {
			t.Fatalf("daily %d solution did not complete board", d)
		}
	}
}

func TestDragBacktrackUndoCrossAndHints(t *testing.T) {
	var eng Engine
	eng.LoadLevel(0)

	// Pick two adjacent cells along the unique solution path
	a := eng.SolutionPath[0]
	b := eng.SolutionPath[1]
	c := eng.SolutionPath[2]

	// Drag a -> b -> c
	if eng.BeginDrag(eng.Cells[a].WorldX, eng.Cells[a].WorldZ) < 0 {
		t.Fatal("BeginDrag on start cell failed")
	}
	if eng.UpdateDrag(eng.Cells[b].WorldX, eng.Cells[b].WorldZ) < 0 {
		t.Fatal("UpdateDrag a->b failed")
	}
	if eng.UpdateDrag(eng.Cells[c].WorldX, eng.Cells[c].WorldZ) < 0 {
		t.Fatal("UpdateDrag b->c failed")
	}
	// Backtrack c -> b should erase (b,c)
	if eng.UpdateDrag(eng.Cells[b].WorldX, eng.Cells[b].WorldZ) < 0 {
		t.Fatal("Backtrack drag c->b failed")
	}
	if !eng.EndDrag(eng.Cells[b].WorldX, eng.Cells[b].WorldZ) {
		t.Fatal("EndDrag should report stroke changed")
	}
	if eng.ActiveLinks != 1 {
		t.Fatalf("expected 1 active link after backtrack, got %d", eng.ActiveLinks)
	}
	if eng.UndoCount != 1 {
		t.Fatalf("expected 1 grouped Undo step for drag stroke, got %d", eng.UndoCount)
	}

	// Request Hint on valid partial board -> should return HintAddLink
	hEdge := eng.ComputeHint()
	if hEdge < 0 || eng.HintAct != HintAddLink {
		t.Fatalf("expected HintAddLink on valid partial board, got edge=%d act=%d", hEdge, eng.HintAct)
	}

	// Undo removes the stroke
	if !eng.Undo() || eng.ActiveLinks != 0 {
		t.Fatalf("Undo failed, activeLinks=%d", eng.ActiveLinks)
	}

	// Place a wrong link (if an off-solution open edge exists) and verify HintRemoveLink
	for ei := 0; ei < eng.EdgeCount; ei++ {
		if eng.Edges[ei].Kind == EdgeOpen && !eng.SolutionEdges[ei] {
			eng.ToggleEdgePath(ei)
			h := eng.ComputeHint()
			if h != ei || eng.HintAct != HintRemoveLink {
				t.Fatalf("expected HintRemoveLink for wrong edge %d, got edge=%d act=%d", ei, h, eng.HintAct)
			}
			break
		}
	}

	// Right-click cross mark & restore
	eng.RestartLevel()
	for ei := 0; ei < eng.EdgeCount; ei++ {
		if eng.Edges[ei].Kind == EdgeOpen {
			if !eng.RightClickWorld(eng.Edges[ei].MidX, eng.Edges[ei].MidZ) {
				t.Fatal("RightClickWorld failed on open edge")
			}
			if eng.Edges[ei].State != EdgeManualCross {
				t.Fatalf("expected EdgeManualCross, got %d", eng.Edges[ei].State)
			}
			break
		}
	}
}

func TestZeroAllocStepAndIdleSettling(t *testing.T) {
	var eng Engine
	eng.LoadLevel(0)
	eng.ComputeHint()

	// Step until settled
	for i := 0; i < 400; i++ {
		eng.Step(0.016)
	}
	if !eng.Settled {
		t.Fatal("expected engine to settle to 0-FPS idle after hint decays")
	}

	allocs := testing.AllocsPerRun(100, func() {
		eng.Step(0.016)
	})
	if allocs != 0 {
		t.Fatalf("Step() allocated %.2f times per call; must be 0", allocs)
	}
}
