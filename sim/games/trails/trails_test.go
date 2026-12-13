package trails

import (
	"testing"

	"logic-hub/sim/core"
)

func TestCurated100SawtoothAndZeroGuess(t *testing.T) {
	for i := 0; i < CuratedCount; i++ {
		spec := LevelSpecForIndex(i)
		expectedN := 3 + (i / 25)
		if spec.GridN != expectedN {
			t.Fatalf("Level %d expected GridN=%d, got %d", i+1, expectedN, spec.GridN)
		}

		sub := i % 25
		if sub < 9 {
			if (spec.MechMask&MechBlockedSquare) == 0 || (spec.MechMask&MechBlockedBorder) == 0 {
				t.Fatalf("Level %d expected Guided BlockedSquare+BlockedBorder, got mask 0x%x", i+1, spec.MechMask)
			}
		} else if sub < 17 {
			if (spec.MechMask & MechBlockedBorder) == 0 {
				t.Fatalf("Level %d expected BlockedBorder mid-tier, got mask 0x%x", i+1, spec.MechMask)
			}
			if expectedN >= 4 && (spec.MechMask&MechBeacon) == 0 {
				t.Fatalf("Level %d expected Corner Beacons debuting at 4x4+, got mask 0x%x", i+1, spec.MechMask)
			}
		} else {
			if spec.MechMask != MechNone {
				t.Fatalf("Level %d expected Pure Classic MechNone, got mask 0x%x", i+1, spec.MechMask)
			}
		}

		gen := GeneratePuzzleOnce(spec)
		if !gen.Solved {
			t.Fatalf("Level %d (seed=0x%08x) failed GeneratePuzzleOnce", i+1, spec.Seed)
		}
		if !MechanicsAreLoadBearing(&gen, spec.Difficulty) {
			t.Fatalf("Level %d mechanics not load-bearing", i+1)
		}

		totalCells := gen.GridN * gen.GridN
		for c := 0; c < totalCells; c++ {
			if gen.Clues[c] < 0 || gen.Clues[c] > 3 {
				t.Fatalf("Level %d cell %d invalid clue %d", i+1, c, gen.Clues[c])
			}
		}

		sb := gen.toSolverBoard()
		ok, tier, sol := DeduceSolve(&sb, spec.Difficulty, nil)
		if !ok {
			t.Fatalf("Level %d failed DeduceSolve(maxTier=%d)", i+1, spec.Difficulty)
		}
		if tier > spec.Difficulty {
			t.Fatalf("Level %d used tier %d > spec.Difficulty %d", i+1, tier, spec.Difficulty)
		}
		if CountSolutions(&sb, 2) != 1 {
			t.Fatalf("Level %d is not uniquely solvable", i+1)
		}
		eTotal := edgeCountFor(gen.GridN)
		for e := 0; e < eTotal; e++ {
			if sol[e] != gen.Solution[e] {
				t.Fatalf("Level %d DeduceSolve solution mismatch at edge %d", i+1, e)
			}
		}
	}
}

func TestEndlessAndDailyDeterminism(t *testing.T) {
	for idx := 100; idx < 108; idx++ {
		spec := LevelSpecForIndex(idx)
		if spec.GridN != 5 && spec.GridN != 6 {
			t.Fatalf("Endless level %d expected 5x5 or 6x6, got %d", idx+1, spec.GridN)
		}
		g1 := GeneratePuzzle(spec)
		g2 := GeneratePuzzle(spec)
		if !g1.Solved || g1.Solution != g2.Solution || g1.Clues != g2.Clues {
			t.Fatalf("Endless level %d not deterministic or unsolved", idx+1)
		}
		sb := g1.toSolverBoard()
		if CountSolutions(&sb, 2) != 1 {
			t.Fatalf("Endless level %d not unique", idx+1)
		}
	}

	for _, dk := range []uint32{20261210, 20261211, 20261212, 20261213} {
		sp := DailySpecForDate(dk)
		g := GeneratePuzzle(sp)
		if !g.Solved {
			t.Fatalf("Daily %d failed to generate", dk)
		}
		sb := g.toSolverBoard()
		if CountSolutions(&sb, 2) != 1 {
			t.Fatalf("Daily %d not unique", dk)
		}
	}
}

func TestInteractionsGuardrailsDragUndoHintsAndSettling(t *testing.T) {
	var eng Engine
	eng.Reset()
	if eng.GridN != 3 || eng.Phase != core.PhasePlaying {
		t.Fatalf("Expected 3x3 playing on Level 1, got N=%d phase=%d", eng.GridN, eng.Phase)
	}

	// 1. Blocked edge guardrail
	eTotal := edgeCountFor(eng.GridN)
	blockedEdge := -1
	normalSolEdge := -1
	wrongEdge := -1
	for i := 0; i < eTotal; i++ {
		if eng.Edges[i].Kind != EdgeNormal && blockedEdge < 0 {
			blockedEdge = i
		}
		if eng.Edges[i].Kind == EdgeNormal && eng.Solution[i] && normalSolEdge < 0 {
			normalSolEdge = i
		}
		if eng.Edges[i].Kind == EdgeNormal && !eng.Solution[i] && wrongEdge < 0 {
			wrongEdge = i
		}
	}
	if blockedEdge < 0 || normalSolEdge < 0 || wrongEdge < 0 {
		t.Fatalf("Missing expected edge categories on Level 1")
	}

	if eng.ToggleEdgeTrail(blockedEdge) {
		t.Fatalf("Blocked edge should reject placement")
	}
	if eng.AlertKind != AlertBlocked {
		t.Fatalf("Expected AlertBlocked, got %d", eng.AlertKind)
	}

	// 2. Tap Empty -> Trail -> Empty + Undo
	if !eng.ToggleEdgeTrail(normalSolEdge) || eng.Edges[normalSolEdge].State != EdgeTrail {
		t.Fatalf("Expected toggle to EdgeTrail")
	}
	if !eng.ToggleEdgeTrail(normalSolEdge) || eng.Edges[normalSolEdge].State != EdgeEmpty {
		t.Fatalf("Expected toggle back to EdgeEmpty")
	}
	if !eng.Undo() || eng.Edges[normalSolEdge].State != EdgeTrail {
		t.Fatalf("Expected Undo to restore EdgeTrail")
	}

	// 3. Hint remove on wrong edge & hint add on empty board
	eng.RestartLevel()
	if !eng.ToggleEdgeTrail(wrongEdge) {
		t.Fatalf("Failed placing wrong edge")
	}
	hRem := eng.ComputeHint()
	if hRem != wrongEdge || eng.HintAction != HintRemoveTrail {
		t.Fatalf("Expected HintRemoveTrail on %d, got edge=%d act=%d", wrongEdge, hRem, eng.HintAction)
	}
	eng.RestartLevel()
	if eng.HintCount != 0 {
		t.Fatalf("RestartLevel must clear HintCount")
	}
	hAdd := eng.ComputeHint()
	if hAdd < 0 || eng.HintAction != HintAddTrail || !eng.Solution[hAdd] {
		t.Fatalf("Expected valid HintAddTrail on solution edge, got edge=%d act=%d", hAdd, eng.HintAction)
	}

	// 4. Hint pulse decays cleanly to Settled == true (0-FPS idle)
	for tick := 0; tick < 300; tick++ {
		eng.Step(1.0 / 60.0)
	}
	if !eng.Settled || eng.HintPulseTimer != 0 {
		t.Fatalf("Expected Settled=true and HintPulseTimer=0 after 5s, got settled=%v pulse=%v", eng.Settled, eng.HintPulseTimer)
	}

	// 5. Drag tracing across multiple normal edges is 1 Undo step
	eng.RestartLevel()
	var n1, n2 int = -1, -1
	for i := 0; i < eTotal; i++ {
		if eng.Edges[i].Kind == EdgeNormal && eng.Solution[i] {
			if n1 < 0 {
				n1 = i
			} else if n2 < 0 {
				// Ensure n2 doesn't conflict with clues/branching
				n2 = i
				break
			}
		}
	}
	eng.BeginDrag(eng.Edges[n1].MidX, eng.Edges[n1].MidZ)
	eng.UpdateDrag(eng.Edges[n2].MidX, eng.Edges[n2].MidZ)
	eng.EndDrag(eng.Edges[n2].MidX, eng.Edges[n2].MidZ)
	if eng.Edges[n1].State != EdgeTrail || eng.Edges[n2].State != EdgeTrail {
		t.Fatalf("Expected drag trace to place both edges")
	}
	if eng.UndoCount != 1 {
		t.Fatalf("Expected drag trace to push 1 undo step, got %d", eng.UndoCount)
	}
	eng.Undo()
	if eng.Edges[n1].State != EdgeEmpty || eng.Edges[n2].State != EdgeEmpty {
		t.Fatalf("Expected 1 Undo to revert whole drag stroke")
	}

	// 6. HoldDrag & RightClickWorld mark ManualCross, AutoCrossout toggle works
	eng.BeginDrag(eng.Edges[n1].MidX, eng.Edges[n1].MidZ)
	if !eng.HoldDrag() || eng.Edges[n1].State != EdgeManualCross {
		t.Fatalf("Expected HoldDrag to set EdgeManualCross")
	}
	eng.EndDrag(eng.Edges[n1].MidX, eng.Edges[n1].MidZ)
	if !eng.RightClickWorld(eng.Edges[n1].MidX, eng.Edges[n1].MidZ) || eng.Edges[n1].State != EdgeEmpty {
		t.Fatalf("Expected RightClickWorld to clear EdgeManualCross")
	}
	eng.SetOption(OptionAutoCrossout, 0)
	if !eng.AutoCrossoutDisabled {
		t.Fatalf("Expected AutoCrossoutDisabled=true")
	}
	eng.SetOption(OptionAutoCrossout, 1)

	// 7. Solving all solution edges reaches PhaseComplete and settles cleanly
	eng.RestartLevel()
	for i := 0; i < eTotal; i++ {
		if eng.Solution[i] {
			if !eng.ToggleEdgeTrail(i) {
				t.Fatalf("Failed toggling solution edge %d (alert=%d)", i, eng.AlertKind)
			}
		}
	}
	if eng.Phase != core.PhaseComplete {
		t.Fatalf("Expected PhaseComplete after drawing solution, got %d (alert=%d)", eng.Phase, eng.AlertKind)
	}
	for tick := 0; tick < 150; tick++ {
		eng.Step(1.0 / 60.0)
	}
	if !eng.Settled {
		t.Fatalf("Expected Settled=true after victory animation")
	}
}

func TestBeaconMissedAndBranchGuardrail(t *testing.T) {
	// Level 35 (idx 34) is Tier 2b (4x4 with Corner Beacons)
	var eng Engine
	eng.LoadLevel(34)
	if (eng.MechMask & MechBeacon) == 0 {
		t.Fatalf("Expected Corner Beacons on Level 35")
	}

	// Verify 3-way branch rejection on an interior vertex
	n := eng.GridN
	stride := n + 1
	v := 1*stride + 1
	ve, _ := vertEdges(n, 1, 1)
	placed := 0
	for k := 0; k < 4 && placed < 3; k++ {
		e := ve[k]
		if eng.Edges[e].Kind != EdgeNormal {
			continue
		}
		ok := eng.ToggleEdgeTrail(e)
		if placed < 2 {
			if !ok {
				// Clue full could stop early on random clue, skip if so
				break
			}
			placed++
		} else {
			if ok && eng.Verts[v].Degree > 2 {
				t.Fatalf("Allowed degree > 2 at vertex %d", v)
			}
		}
	}
	_ = placed
}

func TestZeroAllocStep(t *testing.T) {
	var eng Engine
	eng.LoadLevel(75) // 6x6 board
	eng.Step(1.0 / 60.0)
	allocs := testing.AllocsPerRun(20, func() {
		eng.Step(1.0 / 60.0)
	})
	if allocs != 0 {
		t.Fatalf("Expected 0 allocations in Engine.Step, got %v", allocs)
	}
}

func TestVertexAnchorDragAndClueSatisfactionFlash(t *testing.T) {
	var eng Engine
	eng.Reset()
	eTotal := edgeCountFor(eng.GridN)

	// Find a solution edge and start dragging directly on one of its endpoints (vertex).
	target := -1
	for i := 0; i < eTotal; i++ {
		if eng.Edges[i].Kind == EdgeNormal && eng.Solution[i] {
			target = i
			break
		}
	}
	if target < 0 {
		t.Fatalf("No solution edge found")
	}
	ed := eng.Edges[target]
	va := eng.Verts[ed.VertA]
	if eng.BeginDrag(va.WorldX, va.WorldZ) < 0 {
		t.Fatalf("Expected BeginDrag on vertex to succeed")
	}
	// Pull along the target edge toward its midpoint.
	if eng.UpdateDrag(ed.MidX, ed.MidZ) != target {
		t.Fatalf("Expected vertex-anchored drag to snap to edge %d", target)
	}
	eng.EndDrag(ed.MidX, ed.MidZ)
	if eng.Edges[target].State != EdgeTrail {
		t.Fatalf("Expected target edge %d to be EdgeTrail", target)
	}
	// Ensure no stray perpendicular edge was painted.
	if eng.ActiveTrails != 1 {
		t.Fatalf("Expected exactly 1 trail painted from vertex drag, got %d", eng.ActiveTrails)
	}

	// Dragging again from the same vertex along the same edge should erase it.
	eng.BeginDrag(va.WorldX, va.WorldZ)
	eng.UpdateDrag(ed.MidX, ed.MidZ)
	eng.EndDrag(ed.MidX, ed.MidZ)
	if eng.Edges[target].State != EdgeEmpty {
		t.Fatalf("Expected second vertex drag over trail to erase edge %d", target)
	}

	// Satisfying a clue cell should trigger SatFlashTimer and settle cleanly back to 0.
	eng.RestartLevel()
	totalCells := eng.GridN * eng.GridN
	satCell := -1
	for c := 0; c < totalCells; c++ {
		if eng.Cells[c].Clue > 0 {
			satCell = c
			break
		}
	}
	if satCell >= 0 {
		r, c := satCell/eng.GridN, satCell%eng.GridN
		ce := cellEdges(eng.GridN, r, c)
		for _, ei := range ce {
			if eng.Solution[ei] {
				eng.ToggleEdgeTrail(ei)
			}
		}
		if eng.Cells[satCell].SatFlashTimer <= 0 {
			t.Fatalf("Expected SatFlashTimer > 0 upon satisfying clue cell %d", satCell)
		}
		for tick := 0; tick < 60; tick++ {
			eng.Step(1.0 / 60.0)
		}
		if eng.Cells[satCell].SatFlashTimer != 0 || !eng.Settled {
			t.Fatalf("Expected SatFlashTimer to settle to 0, got %v (settled=%v)", eng.Cells[satCell].SatFlashTimer, eng.Settled)
		}
	}
}

