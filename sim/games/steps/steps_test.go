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

		// Play through the exact unique solution sequentially from Start -> Exit on Engine and verify pure rule-based victory!
		var eng Engine
		eng.LoadLevel(i)
		for step := 0; step+1 < eng.WalkableCount; step++ {
			ei := edgeBetween(eng.Cols, eng.Rows, eng.SolutionPath[step], eng.SolutionPath[step+1])
			if ei < 0 || !eng.ToggleEdgePath(ei) {
				t.Fatalf("level %d: failed to place anchored solution step %d (edge %d)", i+1, step, ei)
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
		for step := 0; step+1 < d1.WalkableCount; step++ {
			ei := edgeBetween(d1.Cols, d1.Rows, d1.SolutionPath[step], d1.SolutionPath[step+1])
			if ei < 0 || !d1.ToggleEdgePath(ei) {
				t.Fatalf("daily %d: failed anchored solution step %d", d, step)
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

	// Place an anchored wrong link (touching a Number or Exit) and verify HintRemoveLink
	for ei := 0; ei < eng.EdgeCount; ei++ {
		if eng.Edges[ei].Kind == EdgeOpen && !eng.SolutionEdges[ei] &&
			(eng.isAnchoredCell(eng.Edges[ei].CellA) || eng.isAnchoredCell(eng.Edges[ei].CellB)) {
			if eng.ToggleEdgePath(ei) {
				h := eng.ComputeHint()
				if h != ei || eng.HintAct != HintRemoveLink {
					t.Fatalf("expected HintRemoveLink for wrong edge %d, got edge=%d act=%d", ei, h, eng.HintAct)
				}
				break
			}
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

func TestFeedbackRemainingMovesDeadEndAndCrossCleanup(t *testing.T) {
	var eng Engine
	eng.LoadLevel(0)

	// 1. Touch-hold must NEVER spawn stray × crosses in Steps
	a := eng.SolutionPath[0]
	b := eng.SolutionPath[1]
	eng.BeginDrag(eng.Cells[a].WorldX, eng.Cells[a].WorldZ)
	if eng.HoldDrag() {
		t.Fatal("HoldDrag must be disabled in Steps so touch pauses never create × crosses")
	}
	eng.EndDrag(eng.Cells[a].WorldX, eng.Cells[a].WorldZ)

	// 2. Dragging 1 empty cell out of the start Number updates DragOriginCell/DragOriginRem live,
	// updates DrawnSteps and TipBadge (rem = clue - 1), and resets DragOriginCell on EndDrag!
	startClue := eng.Cells[a].Clue
	eng.BeginDrag(eng.Cells[a].WorldX, eng.Cells[a].WorldZ)
	if eng.UpdateDrag(eng.Cells[b].WorldX, eng.Cells[b].WorldZ) < 0 {
		t.Fatal("failed to drag first step out of start Number")
	}
	if eng.DragOriginCell != a {
		t.Fatalf("expected DragOriginCell=%d while dragging, got %d", a, eng.DragOriginCell)
	}
	expectedRem := startClue - 1
	if eng.DragOriginRem != expectedRem {
		t.Fatalf("expected DragOriginRem=%d while dragging, got %d", expectedRem, eng.DragOriginRem)
	}
	if eng.Cells[a].DrawnSteps != 1 {
		t.Fatalf("expected DrawnSteps=1 on start number, got %d", eng.Cells[a].DrawnSteps)
	}
	if expectedRem > 0 && eng.Cells[b].TipBadge != expectedRem {
		t.Fatalf("expected TipBadge=%d remaining moves, got %d", expectedRem, eng.Cells[b].TipBadge)
	}
	// Scene buffer uses safe 100+ tag for TipBadge and invariant rem+1 audio cue in Scene[31]
	bSceneBadge := int(eng.Scene[SceneCellsOffset+b*8+6] + 0.5)
	if expectedRem > 0 && bSceneBadge != 100+expectedRem {
		t.Fatalf("expected safe tagged scene badge %d, got %d", 100+expectedRem, bSceneBadge)
	}
	if int(eng.Scene[31]+0.5) != expectedRem+1 {
		t.Fatalf("expected invariant moves-left audio cue Scene[31]=%d (rem=%d), got %.1f", expectedRem+1, expectedRem, eng.Scene[31])
	}
	// Release resets DragOriginCell/DragOriginRem so source medallion snaps back to its puzzle clue
	eng.EndDrag(eng.Cells[b].WorldX, eng.Cells[b].WorldZ)
	if eng.DragOriginCell != -1 || eng.DragOriginRem != -1 {
		t.Fatalf("expected DragOrigin reset on EndDrag, got cell=%d rem=%d", eng.DragOriginCell, eng.DragOriginRem)
	}

	// 3. Any manual cross on an edge adjacent to a cell at max degree auto-clears cleanly
	for eIdx := 0; eIdx < eng.EdgeCount; eIdx++ {
		if eng.Edges[eIdx].Kind == EdgeOpen && eng.Edges[eIdx].State == EdgeEmpty {
			if eng.Edges[eIdx].CellA == a || eng.Edges[eIdx].CellB == a {
				eng.Edges[eIdx].State = EdgeManualCross
				eng.recomputeBoard(false)
				if eng.Edges[eIdx].State == EdgeManualCross {
					t.Fatal("expected stale manual cross next to max-degree Start cell to auto-clear")
				}
				break
			}
		}
	}

	// 4. Completing the full first leg clears ALL TipBadges along the completed leg (zero stray "1"s!)
	for step := 1; step <= startClue; step++ {
		ei := edgeBetween(eng.Cols, eng.Rows, eng.SolutionPath[step], eng.SolutionPath[step+1])
		if ei >= 0 && eng.Edges[ei].State != EdgePath {
			eng.ToggleEdgePath(ei)
		}
	}
	for step := 1; step <= startClue; step++ {
		cid := eng.SolutionPath[step]
		if eng.Cells[cid].TipBadge != 0 {
			t.Fatalf("expected zero TipBadge on completed leg cell %d, got %d", cid, eng.Cells[cid].TipBadge)
		}
	}

	// 5. Forming a wrong-length or dead-end mistake emits AudioBlockedSeq
	eng.RestartLevel()
	eng.LoadLevel(9) // 3x5 board with multiple numbers and room to create wrong legs/loops
	prevBlocked := eng.AudioBlockedSeq
	// Walk all edges of a 2x2 square if open to trigger closed-loop audio
	triggered := false
	for r := 0; r+1 < eng.Rows && !triggered; r++ {
		for c := 0; c+1 < eng.Cols && !triggered; c++ {
			c00 := cellIdx(eng.Cols, c, r)
			c10 := cellIdx(eng.Cols, c+1, r)
			c11 := cellIdx(eng.Cols, c+1, r+1)
			c01 := cellIdx(eng.Cols, c, r+1)
			e1 := edgeBetween(eng.Cols, eng.Rows, c00, c10)
			e2 := edgeBetween(eng.Cols, eng.Rows, c10, c11)
			e3 := edgeBetween(eng.Cols, eng.Rows, c11, c01)
			e4 := edgeBetween(eng.Cols, eng.Rows, c01, c00)
			if e1 >= 0 && e2 >= 0 && e3 >= 0 && e4 >= 0 &&
				eng.Edges[e1].Kind == EdgeOpen && eng.Edges[e2].Kind == EdgeOpen &&
				eng.Edges[e3].Kind == EdgeOpen && eng.Edges[e4].Kind == EdgeOpen {
				eng.ToggleEdgePath(e1)
				eng.ToggleEdgePath(e2)
				eng.ToggleEdgePath(e3)
				eng.ToggleEdgePath(e4)
				if eng.AudioBlockedSeq > prevBlocked {
					triggered = true
				}
			}
		}
	}
	if !triggered {
		t.Fatal("expected rule conflict / closed loop to emit AudioBlockedSeq error sound")
	}
}

func TestAnchoredTrailsAndOrphanPruning(t *testing.T) {
	var eng Engine
	eng.LoadLevel(9) // 3x5 board with plenty of empty-to-empty seams

	// 1. Attempting to draw an unanchored empty-to-empty edge must be rejected with AlertNeedAnchor
	blockedUnanchored := false
	for ei := 0; ei < eng.EdgeCount; ei++ {
		if eng.Edges[ei].Kind == EdgeOpen &&
			!eng.isAnchoredCell(eng.Edges[ei].CellA) && !eng.isAnchoredCell(eng.Edges[ei].CellB) {
			if eng.ToggleEdgePath(ei) {
				t.Fatalf("expected unanchored empty-to-empty edge %d to be blocked", ei)
			}
			if eng.AlertKind != AlertNeedAnchor {
				t.Fatalf("expected AlertNeedAnchor (%d), got %d", AlertNeedAnchor, eng.AlertKind)
			}
			blockedUnanchored = true
			break
		}
	}
	if !blockedUnanchored {
		t.Fatal("expected at least one unanchored empty-to-empty edge to test")
	}

	// 2. Breaking the anchor edge of a 2-step strand must cleanly prune the detached empty fragment
	eng.RestartLevel()
	e0 := edgeBetween(eng.Cols, eng.Rows, eng.SolutionPath[0], eng.SolutionPath[1])
	e1 := edgeBetween(eng.Cols, eng.Rows, eng.SolutionPath[1], eng.SolutionPath[2])
	if !eng.ToggleEdgePath(e0) || !eng.ToggleEdgePath(e1) {
		t.Fatal("failed to build 2-step anchored strand")
	}
	if eng.ActiveLinks != 2 {
		t.Fatalf("expected 2 active links, got %d", eng.ActiveLinks)
	}
	// Remove e0 (detaching e1 from the Start Number) -> e1 must auto-prune!
	if !eng.ToggleEdgePath(e0) {
		t.Fatal("failed to remove anchor edge e0")
	}
	if eng.ActiveLinks != 0 {
		t.Fatalf("expected detached empty fragment to auto-prune (0 active links), got %d", eng.ActiveLinks)
	}
}

func TestDragBlockedDebounceAndOriginCountdown(t *testing.T) {
	var eng Engine
	eng.LoadLevel(34) // Level 35 (5x5 sculpted courtyard with Partition Wall & Start-free numbers)

	// Verify dragging from a Number cell highlights that exact Number cell (not cellIdx == clue!)
	numCell := -1
	var emptyNbr int = -1
	for i := 0; i < eng.CellCount; i++ {
		if eng.Cells[i].Kind == CellNumber && eng.Cells[i].Clue >= 3 {
			for dir := DirNorth; dir <= DirWest; dir++ {
				nb := neighborInDir(eng.Cols, eng.Rows, i, dir)
				if nb >= 0 && eng.Cells[nb].Kind == CellEmpty {
					ei := edgeBetween(eng.Cols, eng.Rows, i, nb)
					if ei >= 0 && eng.Edges[ei].Kind == EdgeOpen {
						numCell = i
						emptyNbr = nb
						break
					}
				}
			}
			if numCell >= 0 {
				break
			}
		}
	}
	if numCell < 0 {
		t.Fatal("expected a Number >= 3 with an open empty neighbor on Level 35")
	}

	eng.BeginDrag(eng.Cells[numCell].WorldX, eng.Cells[numCell].WorldZ)
	if eng.DragOriginCell != numCell || int(eng.Scene[18]) != numCell {
		t.Fatalf("expected DragOriginCell=%d in Scene[18], got origin=%d scene18=%v", numCell, eng.DragOriginCell, eng.Scene[18])
	}
	if eng.UpdateDrag(eng.Cells[emptyNbr].WorldX, eng.Cells[emptyNbr].WorldZ) < 0 {
		t.Fatal("expected drag from Number to adjacent empty cell to connect")
	}
	wantRem := eng.Cells[numCell].Clue - 1
	if eng.DragOriginCell != numCell || eng.DragOriginRem != wantRem {
		t.Fatalf("expected DragOriginCell=%d DragOriginRem=%d, got cell=%d rem=%d", numCell, wantRem, eng.DragOriginCell, eng.DragOriginRem)
	}
	if int(eng.Scene[31]) != wantRem+1 {
		t.Fatalf("expected Scene[31] LastRemCue=%d, got %v", wantRem+1, eng.Scene[31])
	}
	eng.EndDrag(eng.Cells[emptyNbr].WorldX, eng.Cells[emptyNbr].WorldZ)
	if eng.DragOriginCell != -1 || int(eng.Scene[18]) != -1 {
		t.Fatalf("expected DragOriginCell reset to -1 on release, got %d", eng.DragOriginCell)
	}

	// Verify bumping repeatedly into a blocked Partition Wall during one drag only triggers AudioBlockedSeq once!
	eng.RestartLevel()
	wallEdge := -1
	for ei := 0; ei < eng.EdgeCount; ei++ {
		if eng.Edges[ei].Kind == EdgeWall {
			wallEdge = ei
			break
		}
	}
	if wallEdge >= 0 {
		ca, cb := eng.Edges[wallEdge].CellA, eng.Edges[wallEdge].CellB
		eng.BeginDrag(eng.Cells[ca].WorldX, eng.Cells[ca].WorldZ)
		beforeSeq := eng.AudioBlockedSeq
		eng.UpdateDrag(eng.Cells[cb].WorldX, eng.Cells[cb].WorldZ)
		eng.UpdateDrag(eng.Cells[cb].WorldX, eng.Cells[cb].WorldZ)
		eng.UpdateDrag(eng.Cells[cb].WorldX, eng.Cells[cb].WorldZ)
		if eng.AudioBlockedSeq != beforeSeq+1 {
			t.Fatalf("expected wall bump AudioBlockedSeq debounced to +1, got +%d", eng.AudioBlockedSeq-beforeSeq)
		}
		eng.EndDrag(eng.Cells[ca].WorldX, eng.Cells[ca].WorldZ)
	}
}



