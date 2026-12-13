package trails

import "testing"

func decodePath(v float32) (step, length, closed int, dir float32) {
	mag := int(v)
	dir = 1
	if v < 0 {
		mag = -mag
		dir = -1
	}
	step = mag%TrailPathStride - 1
	hi := mag / TrailPathStride
	return step, hi / 2, hi % 2, dir
}

func TestTracePathOrderOpenPathAndLoop(t *testing.T) {
	n := 3
	var on [MaxEdges]bool
	// Open path along the top border: edges (0,0)-(0,1)-(0,2)-(0,3)
	on[0], on[1], on[2] = true, true, true
	var out [MaxEdges]float32
	tracePathOrder(n, &on, &out)
	for i := 0; i < 3; i++ {
		step, length, closed, dir := decodePath(out[i])
		if step != i || length != 3 || closed != 0 || dir != 1 {
			t.Fatalf("open edge %d: step=%d len=%d closed=%d dir=%v", i, step, length, closed, dir)
		}
	}

	// Closed unit loop around cell (0,0)
	var loop [MaxEdges]bool
	ce := cellEdges(n, 0, 0)
	for _, e := range ce {
		loop[e] = true
	}
	tracePathOrder(n, &loop, &out)
	seen := map[int]bool{}
	for _, e := range ce {
		step, length, closed, _ := decodePath(out[e])
		if length != 4 || closed != 1 || step < 0 || step > 3 || seen[step] {
			t.Fatalf("loop edge %d: step=%d len=%d closed=%d", e, step, length, closed)
		}
		seen[step] = true
	}
	for e := 0; e < edgeCountFor(n); e++ {
		if !loop[e] && out[e] != 0 {
			t.Fatalf("inactive edge %d got path code %v", e, out[e])
		}
	}
}

func TestTracePathOrderZeroAlloc(t *testing.T) {
	var on [MaxEdges]bool
	on[0], on[1] = true, true
	var out [MaxEdges]float32
	allocs := testing.AllocsPerRun(50, func() { tracePathOrder(4, &on, &out) })
	if allocs != 0 {
		t.Fatalf("tracePathOrder allocated %v times", allocs)
	}
}
