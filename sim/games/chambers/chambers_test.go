package chambers

import (
	"testing"

	"logic-hub/sim/core"
)

func TestCurated100SeedsUniqueAndDeductive(t *testing.T) {
	seen := make(map[uint32]bool)
	for i := 0; i < CuratedCount; i++ {
		spec := CuratedSpecs[i]
		if spec.Seed == 0 {
			t.Fatalf("curated level %d has zero seed", i+1)
		}
		if seen[spec.Seed] {
			t.Fatalf("duplicate seed %d at level %d", spec.Seed, i+1)
		}
		seen[spec.Seed] = true

		gen := GeneratePuzzle(spec)
		if !gen.Solved {
			t.Fatalf("curated level %d failed to generate", i+1)
		}
		if gen.Attempt != 0 {
			t.Fatalf("curated level %d required attempt %d (must be 0)", i+1, gen.Attempt)
		}
		if !MechanicsAreLoadBearing(&gen) {
			t.Fatalf("curated level %d mechanics not load-bearing", i+1)
		}

		prob := gen.toProblem()
		cnt, complete := CountSolutions(&prob, 2, 12000, nil)
		if !complete || cnt != 1 {
			t.Fatalf("curated level %d not uniquely solvable (count=%d complete=%v)", i+1, cnt, complete)
		}

		allowLook := spec.Difficulty >= 2 || (spec.MechMask&(MechSpecialQuota|MechLinked)) != 0
		dedOk, _, _, dSol := DeduceSolve(&prob, allowLook)
		if !dedOk {
			t.Fatalf("curated level %d not solvable by human deductive solver", i+1)
		}

		n := gen.GridN
		total := n * n
		var rowCnt, colCnt [MaxGridDim]int
		var roomCnt [MaxRooms]int
		quotaSum := 0
		for rm := 0; rm < gen.RoomCount; rm++ {
			quotaSum += gen.RoomQuota[rm]
			if !isRoomConnected(n, rm, &gen.CellRoom, &gen.CellKind) {
				t.Fatalf("curated level %d room %d not 4-connected", i+1, rm)
			}
		}
		if quotaSum != 2*n {
			t.Fatalf("curated level %d quota sum %d != %d", i+1, quotaSum, 2*n)
		}

		for idx := 0; idx < total; idx++ {
			if dSol[idx] != gen.Solution[idx] {
				t.Fatalf("curated level %d deduced solution mismatch at cell %d", i+1, idx)
			}
			if gen.Solution[idx] {
				r, c := idx/n, idx%n
				rowCnt[r]++
				colCnt[c]++
				roomCnt[gen.CellRoom[idx]]++
				for j := idx + 1; j < total; j++ {
					if gen.Solution[j] && adjacentCells(idx, j, n) {
						t.Fatalf("curated level %d touching stars at %d and %d", i+1, idx, j)
					}
				}
			}
		}
		for rc := 0; rc < n; rc++ {
			if rowCnt[rc] != 2 || colCnt[rc] != 2 {
				t.Fatalf("curated level %d row/col %d star count invalid (%d, %d)", i+1, rc, rowCnt[rc], colCnt[rc])
			}
		}
		for rm := 0; rm < gen.RoomCount; rm++ {
			if roomCnt[rm] != gen.RoomQuota[rm] {
				t.Fatalf("curated level %d room %d star count %d != quota %d", i+1, rm, roomCnt[rm], gen.RoomQuota[rm])
			}
		}

		var ce Engine
		ce.applyGenerated(&gen)
		for r := 0; r < n; r++ {
			for c := 0; c < n; c++ {
				id := r*n + c
				rmA := ce.Cells[id].RoomID
				if c+1 < n {
					rmB := ce.Cells[id+1].RoomID
					if rmA != rmB && ce.Rooms[rmA].TintSeed == ce.Rooms[rmB].TintSeed {
						t.Fatalf("curated level %d adjacent rooms %d and %d share color %.0f", i+1, rmA, rmB, ce.Rooms[rmA].TintSeed)
					}
				}
				if r+1 < n {
					rmB := ce.Cells[id+n].RoomID
					if rmA != rmB && ce.Rooms[rmA].TintSeed == ce.Rooms[rmB].TintSeed {
						t.Fatalf("curated level %d adjacent rooms %d and %d share color %.0f", i+1, rmA, rmB, ce.Rooms[rmA].TintSeed)
					}
				}
			}
		}

		switch {
		case i < 25:
			if spec.MechMask != MechPillar || spec.GridN != 8 || spec.GivenCount < 1 || spec.MinPillars < 3 || spec.Difficulty > 1 {
				t.Fatalf("tier 1 level %d invalid spec %+v", i+1, spec)
			}
		case i < 50:
			if spec.MechMask != MechPillar || spec.GridN < 8 || spec.GridN > 9 || spec.GivenCount != 0 {
				t.Fatalf("tier 2 level %d invalid spec %+v", i+1, spec)
			}
		case i < 75:
			if spec.MechMask != (MechPillar|MechSpecialQuota) || spec.GridN < 9 || spec.GridN > 10 {
				t.Fatalf("tier 3 level %d invalid spec %+v", i+1, spec)
			}
		default:
			if spec.MechMask != (MechPillar|MechSpecialQuota|MechLinked) || spec.GridN != 10 {
				t.Fatalf("tier 4 level %d invalid spec %+v", i+1, spec)
			}
		}
	}
}

func TestEndlessAndDailyDeterministicUnique(t *testing.T) {
	for idx := 100; idx <= 115; idx++ {
		specA := LevelSpecForIndex(idx)
		specB := LevelSpecForIndex(idx)
		if specA != specB {
			t.Fatalf("endless spec %d not deterministic", idx)
		}
		gen := GeneratePuzzle(specA)
		if !gen.Solved {
			t.Fatalf("endless level %d failed to generate", idx+1)
		}
		prob := gen.toProblem()
		cnt, complete := CountSolutions(&prob, 2, 12000, nil)
		if !complete || cnt != 1 {
			t.Fatalf("endless level %d not unique (count=%d complete=%v)", idx+1, cnt, complete)
		}
	}

	var e1, e2 Engine
	e1.LoadDaily(20261210)
	e2.LoadDaily(20261210)
	if e1.Seed != e2.Seed || e1.GridN != e2.GridN || e1.RoomCount != e2.RoomCount {
		t.Fatal("daily puzzle not deterministic")
	}
	if e1.State[core.StMode] != core.ModeDaily {
		t.Fatalf("daily expected StMode=%d, got %v", core.ModeDaily, e1.State[core.StMode])
	}
	if e1.State[core.StLevelIndex] != 0 {
		t.Fatalf("daily expected StLevelIndex=0, got %v", e1.State[core.StLevelIndex])
	}
	cnt, complete := CountSolutions(&e1.Prob, 2, 12000, nil)
	if !complete || cnt != 1 {
		t.Fatalf("daily puzzle not unique (count=%d complete=%v)", cnt, complete)
	}
}

func TestInteractionsAlertsAutoCrossDragLinkedHintUndoRestore(t *testing.T) {
	var e Engine
	// Synthetic 8x8 board tailored for testing every rule alert & linked mechanics deterministically
	var gen BoardGen
	gen.GridN = 8
	gen.RoomCount = 8
	for i := 0; i < 64; i++ {
		gen.LinkPartner[i] = -1
		r := i / 8
		gen.CellRoom[i] = r
	}
	// Make room 6 an L-shape across rows 5/6/7 with quota 1 so AlertRoomFull fires cleanly before Row/Col full
	for r := 0; r < 8; r++ {
		gen.RoomQuota[r] = 2
	}
	gen.RoomQuota[5] = 1
	gen.RoomQuota[6] = 3
	// Move (5,6) into room 6? Better: Room 5 has cells (5,0),(5,6) -> put rest of row 5 into room 4
	for c := 0; c < 8; c++ {
		gen.CellRoom[5*8+c] = 4
	}
	gen.CellRoom[5*8+0] = 5
	gen.CellRoom[6*8+6] = 5 // room 5 spans (5,0) and (6,6), quota 1 -> placing at (5,0) lets (6,6) hit AlertRoomFull!

	// Link (7,1) <-> (7,5) (non-adjacent); (6,4) will hold a Prism to trigger AlertLinkedBlocked
	gen.CellKind[7*8+1] = CellLinkPair1
	gen.CellKind[7*8+5] = CellLinkPair1
	gen.LinkPartner[7*8+1] = 7*8 + 5
	gen.LinkPartner[7*8+5] = 7*8 + 1
	gen.PairCount = 1
	gen.Pairs[0] = LinkPair{A: 7*8 + 1, B: 7*8 + 5, Kind: CellLinkPair1}

	gen.CellKind[0*8+7] = CellPillar
	gen.CellKind[0*8+0] = CellGiven
	gen.FixedPrisms[0*8+0] = true

	e.applyGenerated(&gen)

	// 1. Locked Pillar & Given alerts
	if e.TapNode(0*8+7) || e.AlertKind != AlertLockedCell {
		t.Fatalf("expected AlertLockedCell on pillar, got alert=%d", e.AlertKind)
	}
	if e.TapNode(0*8+0) || e.AlertKind != AlertLockedCell {
		t.Fatalf("expected AlertLockedCell on given, got alert=%d", e.AlertKind)
	}

	// 2. 1-tap Prism placement/removal & right-click ManualCross (cleared on single tap)
	target := 2*8 + 1
	if !e.TapNode(target) || e.Cells[target].Mark != MarkPrism {
		t.Fatalf("expected MarkPrism on first tap, got %d", e.Cells[target].Mark)
	}
	if !e.TapNode(target) || e.Cells[target].Mark != MarkEmpty {
		t.Fatalf("expected MarkEmpty on second tap, got %d", e.Cells[target].Mark)
	}
	tCell := e.Cells[target]
	if !e.RightClickWorld(tCell.WorldX, tCell.WorldZ) || e.Cells[target].Mark != MarkManualCross {
		t.Fatalf("expected MarkManualCross on right-click, got %d", e.Cells[target].Mark)
	}
	if !e.TapNode(target) || e.Cells[target].Mark != MarkEmpty {
		t.Fatalf("expected single tap on ManualCross to clear to Empty, got %d", e.Cells[target].Mark)
	}

	// 3. Touching alert against Given (0,0) when tapping (1,1) once
	adjCell := 1*8 + 1
	_ = e.TapNode(adjCell) // Attempts Prism -> reverts to Empty + AlertTouching
	if e.AlertKind != AlertTouching || e.Cells[adjCell].Mark != MarkEmpty {
		t.Fatalf("expected AlertTouching & revert to Empty, got alert=%d mark=%d", e.AlertKind, e.Cells[adjCell].Mark)
	}

	// 4. AutoCrossout toggle preserves ManualCross
	manualCell := 3*8 + 3
	mc := e.Cells[manualCell]
	e.RightClickWorld(mc.WorldX, mc.WorldZ) // ManualCross
	if e.Cells[manualCell].Mark != MarkManualCross || !e.Cells[adjCell].AutoCross {
		t.Fatalf("expected ManualCross on %d and AutoCross on %d", manualCell, adjCell)
	}
	e.SetOption(OptionAutoCrossout, 0)
	if e.Cells[adjCell].AutoCross {
		t.Fatal("expected AutoCrossout=0 to clear AutoCross flags")
	}
	if e.Cells[manualCell].Mark != MarkManualCross {
		t.Fatal("expected AutoCrossout toggle off to preserve ManualCross")
	}
	e.SetOption(OptionAutoCrossout, 1)
	if !e.Cells[adjCell].AutoCross || e.Cells[manualCell].Mark != MarkManualCross {
		t.Fatal("expected AutoCrossout=1 to re-derive AutoCross while preserving ManualCross")
	}
	e.TapNode(manualCell) // clear ManualCross back to empty

	// 5. RowFlash on 2nd Prism & AlertRowFull (place at (1,2) and (1,4), then tap (1,6))
	e.TapNode(1*8 + 2)
	if e.RowFlash[1] != 0 {
		t.Fatalf("expected no RowFlash on 1st Prism in row 1, got %v", e.RowFlash[1])
	}
	e.TapNode(1*8 + 4)
	if e.RowFlash[1] <= 0 {
		t.Fatalf("expected RowFlash > 0 when 2nd Prism completes row 1, got %v", e.RowFlash[1])
	}
	e.TapNode(1*8 + 6)
	if e.AlertKind != AlertRowFull {
		t.Fatalf("expected AlertRowFull, got %d", e.AlertKind)
	}

	// 6. ColFlash on 2nd Prism & AlertColFull (col 2 has (1,2), add (3,2), then tap (6,2))
	if e.ColFlash[2] != 0 {
		t.Fatalf("expected no ColFlash on 1st Prism in col 2, got %v", e.ColFlash[2])
	}
	e.TapNode(3*8 + 2)
	if e.ColFlash[2] <= 0 {
		t.Fatalf("expected ColFlash > 0 when 2nd Prism completes col 2, got %v", e.ColFlash[2])
	}
	e.TapNode(6*8 + 2)
	if e.AlertKind != AlertColFull {
		t.Fatalf("expected AlertColFull, got %d", e.AlertKind)
	}
	for s := 0; s < 60; s++ {
		e.Step(1.0 / 60.0)
	}
	if e.RowFlash[1] != 0 || e.ColFlash[2] != 0 {
		t.Fatalf("expected RowFlash/ColFlash to settle to 0 after ~1s, got (%v, %v)", e.RowFlash[1], e.ColFlash[2])
	}

	// 7. RoomFlash on room completion & AlertRoomFull (room 5 has (5,0) and (6,6) quota 1: place at (5,0), then tap (6,6))
	e.TapNode(5*8 + 0)
	if e.RoomFlash[5] <= 0 {
		t.Fatalf("expected RoomFlash[5] > 0 when room 5 quota is met, got %v", e.RoomFlash[5])
	}
	e.TapNode(6*8 + 6)
	if e.AlertKind != AlertRoomFull {
		t.Fatalf("expected AlertRoomFull, got %d", e.AlertKind)
	}
	for s := 0; s < 60; s++ {
		e.Step(1.0 / 60.0)
	}
	if e.RoomFlash[5] != 0 {
		t.Fatalf("expected RoomFlash[5] to settle to 0 after ~1s, got %v", e.RoomFlash[5])
	}
	// Re-trigger and verify removing the Prism clears RoomFlash immediately
	e.TapNode(5*8 + 0) // remove
	e.TapNode(5*8 + 0) // place again -> triggers RoomFlash[5]
	if e.RoomFlash[5] <= 0 {
		t.Fatalf("expected RoomFlash[5] > 0 on re-completion, got %v", e.RoomFlash[5])
	}
	e.TapNode(5*8 + 0) // remove -> clears RoomFlash[5]
	if e.RoomFlash[5] != 0 {
		t.Fatalf("expected RoomFlash[5] == 0 after removing Prism, got %v", e.RoomFlash[5])
	}
	e.TapNode(5*8 + 0) // restore placed at (5,0) for remaining tests

	// 8. Linked Pad atomicity & AlertLinkedBlocked
	lp0 := e.Cells[7*8+1]
	e.RightClickWorld(lp0.WorldX, lp0.WorldZ) // partner (7,5) also ManualCross
	if e.Cells[7*8+5].Mark != MarkManualCross {
		t.Fatal("linked partner did not mirror ManualCross")
	}
	e.TapNode(7*8 + 1) // Clear both
	if e.Cells[7*8+5].Mark != MarkEmpty {
		t.Fatal("linked partner did not clear atomically")
	}
	e.TapNode(7*8 + 1) // Both become MarkPrism in 1 tap
	if e.Cells[7*8+5].Mark != MarkPrism || e.Cells[7*8+1].Mark != MarkPrism {
		t.Fatal("linked pair did not become MarkPrism atomically")
	}
	e.TapNode(7*8 + 1) // Clear both
	if e.Cells[7*8+5].Mark != MarkEmpty {
		t.Fatal("linked partner did not clear after second tap")
	}
	// Place blocker at (6,4) which touches partner (7,5) diagonally without touching (7,1)
	e.TapNode(6*8 + 4)
	e.TapNode(7*8 + 1) // blocked by partner touching (6,4)
	if e.AlertKind != AlertLinkedBlocked {
		t.Fatalf("expected AlertLinkedBlocked, got %d", e.AlertKind)
	}

	// 9. Hold & Drag painting marks X only (never Prisms) and reverts in 1 Undo step
	e.RestartLevel()
	cA, cB, cC := e.Cells[2*8+0], e.Cells[2*8+1], e.Cells[2*8+2]
	e.BeginDrag(cA.WorldX, cA.WorldZ)
	if !e.HoldDrag() || e.Cells[2*8+0].Mark != MarkManualCross {
		t.Fatalf("expected HoldDrag on single cell to paint MarkManualCross, got %d", e.Cells[2*8+0].Mark)
	}
	e.UpdateDrag(cB.WorldX, cB.WorldZ)
	e.UpdateDrag(cC.WorldX, cC.WorldZ)
	if !e.EndDrag(cC.WorldX, cC.WorldZ) {
		t.Fatal("expected EndDrag after hold+drag painting to return true")
	}
	if e.Cells[2*8+0].Mark != MarkManualCross || e.Cells[2*8+1].Mark != MarkManualCross || e.Cells[2*8+2].Mark != MarkManualCross {
		t.Fatal("expected drag paint to set all 3 cells to ManualCross (and never Prisms)")
	}
	if !e.Undo() {
		t.Fatal("expected Undo of hold/drag stroke to succeed")
	}
	if e.Cells[2*8+0].Mark != MarkEmpty || e.Cells[2*8+1].Mark != MarkEmpty || e.Cells[2*8+2].Mark != MarkEmpty {
		t.Fatal("expected single Undo to revert entire drag stroke")
	}
}

func TestHintsUndoPreservesHintCountRestartResetsAndRestore(t *testing.T) {
	var e Engine
	e.Reset()
	e.LoadLevel(0)

	h := e.ComputeHint()
	if h < 0 || e.HintAction == HintNone || e.HintAction == HintRemoveConflict {
		t.Fatalf("expected constructive hint on fresh level 1, got cell=%d act=%d", h, e.HintAction)
	}
	if e.HintCount != 1 {
		t.Fatalf("expected HintCount=1, got %d", e.HintCount)
	}

	// Apply hinted move and undo -> HintCount stays 1
	if !e.TapNode(h) || e.Cells[h].Mark != MarkPrism {
		t.Fatalf("expected 1-tap hinted placement on %d to place MarkPrism, got %d", h, e.Cells[h].Mark)
	}
	if !e.Undo() {
		t.Fatal("expected Undo to succeed")
	}
	if e.HintCount != 1 {
		t.Fatalf("Undo must preserve HintCount=1, got %d", e.HintCount)
	}

	// Place a non-solution Prism cleanly -> ComputeHint suggests HintRemoveConflict
	e.RestartLevel()
	if e.HintCount != 0 {
		t.Fatalf("RestartLevel must reset HintCount to 0, got %d", e.HintCount)
	}
	wrong := -1
	total := e.GridN * e.GridN
	for i := 0; i < total; i++ {
		if e.Cells[i].Kind == CellNormal && !e.Solution[i] {
			if ok, _, _ := e.canPlaceWithLink(i); ok {
				wrong = i
				break
			}
		}
	}
	if wrong < 0 {
		t.Fatal("expected to find at least one legal-looking non-solution cell on Level 1")
	}
	if !e.TapNode(wrong) || e.Cells[wrong].Mark != MarkPrism {
		t.Fatalf("expected 1-tap wrong placement on %d to place MarkPrism, got %d", wrong, e.Cells[wrong].Mark)
	}
	ch := e.ComputeHint()
	if ch != wrong || e.HintAction != HintRemoveConflict {
		t.Fatalf("expected HintRemoveConflict on wrong cell %d, got cell=%d act=%d", wrong, ch, e.HintAction)
	}

	// RestoreEdge / FinishRestore parity
	e.RestartLevel()
	e.RestoreEdge(wrong, MarkManualCross)
	e.FinishRestore(4)
	if e.Cells[wrong].Mark != MarkManualCross || e.HintCount != 4 {
		t.Fatalf("restore failed: mark=%d hintCount=%d", e.Cells[wrong].Mark, e.HintCount)
	}

	// Tier 4 win test via direct Solution placement
	e.LoadLevel(75)
	for i := 0; i < e.GridN*e.GridN; i++ {
		if e.Solution[i] && e.Cells[i].Mark != MarkPrism {
			e.TapNode(i)
		}
	}
	if e.Phase != core.PhaseComplete {
		t.Fatalf("expected Tier 4 puzzle to complete when Solution prisms are placed (placed=%d/%d)", e.PlacedTotal, 2*e.GridN)
	}
}

func TestStepZeroAllocAndSettlesToIdle(t *testing.T) {
	var e Engine
	e.Reset()
	if !e.Settled {
		t.Fatal("freshly loaded board should start settled")
	}
	e.ComputeHint()
	if e.Settled {
		t.Fatal("hint pulse should wake simulation briefly")
	}
	for i := 0; i < 240; i++ {
		e.Step(1.0 / 60.0)
	}
	if !e.Settled {
		t.Fatal("simulation must return to settled=true (0-FPS idle) after hint pulse settles")
	}

	allocs := testing.AllocsPerRun(100, func() {
		e.Step(1.0 / 60.0)
	})
	if allocs != 0 {
		t.Fatalf("Engine.Step allocated %v times (expected 0)", allocs)
	}
}
