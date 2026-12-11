package bridges

import (
	"testing"

	"logic-hub/sim/core"
)

func TestCurated100SeedsUniqueAndFast(t *testing.T) {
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

		gen, ok, attempt := GeneratePuzzleChecked(spec.Cols, spec.Rows, spec.Seed, spec.MechMask, spec.Difficulty)
		if !ok {
			t.Fatalf("level %d mechanics not load-bearing", i+1)
		}
		if attempt != 0 {
			t.Fatalf("level %d required attempt %d (must be 0 for instant WASM gen)", i+1, attempt)
		}
		count, _, complete := CountSolutions(&gen, 40000)
		if !complete || count != 1 {
			t.Fatalf("level %d not uniquely solvable (count=%d complete=%v)", i+1, count, complete)
		}
		switch {
		case i < 25:
			if spec.MechMask != MechNone || spec.Cols < 4 || spec.Cols > 6 {
				t.Fatalf("tier 1 level %d invalid spec %+v", i+1, spec)
			}
		case i < 50:
			if spec.MechMask != MechRoadblock || spec.Cols < 6 || spec.Cols > 8 {
				t.Fatalf("tier 2 level %d invalid spec %+v", i+1, spec)
			}
		case i < 75:
			if spec.MechMask != MechOverpass || spec.Cols < 7 || spec.Cols > 9 {
				t.Fatalf("tier 3 level %d invalid spec %+v", i+1, spec)
			}
		default:
			if spec.MechMask != MechBoth || spec.Cols < 8 || spec.Cols > 10 {
				t.Fatalf("tier 4 level %d invalid spec %+v", i+1, spec)
			}
		}
	}
}

func TestEndlessAndDailyDeterministicSolvable(t *testing.T) {
	for idx := 100; idx < 116; idx++ {
		specA := LevelSpecForIndex(idx)
		specB := LevelSpecForIndex(idx)
		if specA != specB {
			t.Fatalf("endless spec %d not deterministic", idx)
		}
		gen := GeneratePuzzle(specA.Cols, specA.Rows, specA.Seed, specA.MechMask, specA.Difficulty)
		if SolveHashi(&gen, NoMods(), 15000) != SolveYes {
			t.Fatalf("endless level %d not solvable", idx+1)
		}
	}

	var e1, e2 Engine
	e1.LoadDaily(20261210)
	e2.LoadDaily(20261210)
	if e1.Seed != e2.Seed || e1.NodeCount != e2.NodeCount || e1.EdgeCount != e2.EdgeCount {
		t.Fatal("daily puzzle not deterministic")
	}
	if e1.State[core.StLevelIndex] != 0 {
		t.Fatalf("daily should keep StLevelIndex=0 to avoid float32 precision loss, got %v", e1.State[core.StLevelIndex])
	}
}

func TestGuardrailsAndOverpassComponents(t *testing.T) {
	var e Engine
	// Manual crossing test without overpass
	e.loadLevelData(5, 5, []NodeDef{
		{Col: 0, Row: 2, Target: 1},
		{Col: 4, Row: 2, Target: 1},
		{Col: 2, Row: 0, Target: 1},
		{Col: 2, Row: 4, Target: 1},
	}, nil, nil)

	if !e.CycleEdgeByNodes(0, 1) {
		t.Fatal("expected horizontal bridge to succeed")
	}
	if e.CycleEdgeByNodes(2, 3) {
		t.Fatal("expected illegal crossing without overpass to be blocked")
	}
	if e.AlertKind != AlertCrossing {
		t.Fatalf("expected AlertCrossing, got %d", e.AlertKind)
	}

	// Same layout WITH an Overpass at (2, 2): crossing allowed, yet components stay separate (2 components)!
	e.loadLevelData(5, 5, []NodeDef{
		{Col: 0, Row: 2, Target: 1},
		{Col: 4, Row: 2, Target: 1},
		{Col: 2, Row: 0, Target: 1},
		{Col: 2, Row: 4, Target: 1},
	}, []PropDef{
		{Col: 2, Row: 2, Kind: PropOverpass},
	}, nil)
	if !e.CycleEdgeByNodes(0, 1) || !e.CycleEdgeByNodes(2, 3) {
		t.Fatal("expected overpass crossing to be allowed")
	}
	if e.ComponentCount != 2 || e.Phase == core.PhaseComplete {
		t.Fatalf("overpass must NOT merge components (comp=%d phase=%d)", e.ComponentCount, e.Phase)
	}
}

func TestRoadblockSeversSightline(t *testing.T) {
	var e Engine
	e.loadLevelData(5, 3, []NodeDef{
		{Col: 0, Row: 1, Target: 1},
		{Col: 4, Row: 1, Target: 1},
	}, []PropDef{
		{Col: 2, Row: 1, Kind: PropRoadblock},
	}, nil)
	if e.FindEdge(0, 1) >= 0 {
		t.Fatal("roadblock must sever orthogonal sightline between stations")
	}
}

func TestHintConstructiveCorrectiveUndoAndRestart(t *testing.T) {
	var e Engine
	e.Reset()
	e.LoadLevel(0)

	// Constructive hint
	h := e.ComputeHint()
	if h < 0 || e.HintAction != HintAdd {
		t.Fatalf("expected constructive HintAdd, got edge=%d action=%d", h, e.HintAction)
	}
	if e.HintCount != 1 {
		t.Fatalf("expected HintCount=1, got %d", e.HintCount)
	}

	// Undo does NOT decrement HintCount
	if !e.CycleEdge(h) {
		t.Fatal("expected hinted edge cycle to succeed")
	}
	if !e.Undo() {
		t.Fatal("expected Undo to succeed")
	}
	if e.HintCount != 1 {
		t.Fatalf("Undo must preserve HintCount=1, got %d", e.HintCount)
	}

	// Find a non-solution move (or over-place an edge) and verify corrective HintRemove works
	e.RestartLevel()
	if e.HintCount != 0 {
		t.Fatalf("RestartLevel must reset HintCount to 0, got %d", e.HintCount)
	}
	wrongIdx := -1
	for i := 0; i < e.EdgeCount; i++ {
		if e.Edges[i].SolutionCount == 0 {
			wrongIdx = i
			break
		}
	}
	if wrongIdx >= 0 && e.CycleEdge(wrongIdx) {
		ch := e.ComputeHint()
		if ch != wrongIdx || e.HintAction != HintRemove {
			t.Fatalf("expected corrective HintRemove on wrong edge %d, got edge=%d action=%d", wrongIdx, ch, e.HintAction)
		}
	}

	// Restore preserves bridges and HintCount silently
	e.RestartLevel()
	if e.EdgeCount > 0 {
		e.RestoreEdge(0, 1)
		e.FinishRestore(2)
		if e.Edges[0].Count != 1 || e.HintCount != 2 {
			t.Fatalf("Restore failed: edge0=%d hintCount=%d", e.Edges[0].Count, e.HintCount)
		}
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

	allocs := testing.AllocsPerRun(50, func() {
		e.Step(1.0 / 60.0)
	})
	if allocs != 0 {
		t.Fatalf("Engine.Step allocated %v times (expected 0)", allocs)
	}
}
