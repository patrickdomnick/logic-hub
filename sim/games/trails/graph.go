package trails

// Edge indexing for an N x N cell grid:
//   - Total cells: N*N
//   - Total vertices: (N+1)*(N+1)
//   - Horizontal edges [0 .. N*(N+1)-1]: edge = vr*N + c, connecting (vr, c) <-> (vr, c+1)
//   - Vertical edges   [N*(N+1) .. 2*N*(N+1)-1]: edge = N*(N+1) + r*(N+1) + vc, connecting (r, vc) <-> (r+1, vc)

func edgeCountFor(n int) int {
	return 2 * n * (n + 1)
}

func vertCountFor(n int) int {
	return (n + 1) * (n + 1)
}

func edgeVerts(n, eIdx int) (int, int) {
	hCount := n * (n + 1)
	stride := n + 1
	if eIdx < hCount {
		vr := eIdx / n
		c := eIdx % n
		vA := vr*stride + c
		return vA, vA + 1
	}
	vOff := eIdx - hCount
	r := vOff / stride
	vc := vOff % stride
	vA := r*stride + vc
	return vA, vA + stride
}

func edgeCells(n, eIdx int) (int, int) {
	hCount := n * (n + 1)
	stride := n + 1
	if eIdx < hCount {
		vr := eIdx / n
		c := eIdx % n
		cA := -1
		cB := -1
		if vr > 0 {
			cA = (vr-1)*n + c
		}
		if vr < n {
			cB = vr*n + c
		}
		return cA, cB
	}
	vOff := eIdx - hCount
	r := vOff / stride
	vc := vOff % stride
	cA := -1
	cB := -1
	if vc > 0 {
		cA = r*n + (vc - 1)
	}
	if vc < n {
		cB = r*n + vc
	}
	return cA, cB
}

// cellEdges returns [Top, Right, Bottom, Left] edge indices around cell (r, c).
func cellEdges(n, r, c int) [4]int {
	hCount := n * (n + 1)
	stride := n + 1
	top := r*n + c
	bottom := (r+1)*n + c
	left := hCount + r*stride + c
	right := hCount + r*stride + (c + 1)
	return [4]int{top, right, bottom, left}
}

// vertEdges returns incident edge indices around vertex (vr, vc) and the count (2..4).
func vertEdges(n, vr, vc int) ([4]int, int) {
	var out [4]int
	cnt := 0
	hCount := n * (n + 1)
	stride := n + 1
	if vr > 0 {
		out[cnt] = hCount + (vr-1)*stride + vc // North
		cnt++
	}
	if vc < n {
		out[cnt] = vr*n + vc // East
		cnt++
	}
	if vr < n {
		out[cnt] = hCount + vr*stride + vc // South
		cnt++
	}
	if vc > 0 {
		out[cnt] = vr*n + (vc - 1) // West
		cnt++
	}
	return out, cnt
}

type loopAnalysis struct {
	ActiveEdges     int
	AllDegreeTwo    bool
	HasBranch       bool
	ClosedLoopCount int
	TotalComponents int
	SingleLoop      bool
	EdgeComponent   [MaxEdges]int
	LoopOrder       [MaxEdges]float32
	Inside          [MaxCells]bool
}

// analyzeLoops inspects the current edge set without heap allocations.
func analyzeLoops(n int, on *[MaxEdges]bool) loopAnalysis {
	var res loopAnalysis
	res.AllDegreeTwo = true
	eTotal := edgeCountFor(n)
	vTotal := vertCountFor(n)

	var deg [MaxVerts]int
	for e := 0; e < eTotal; e++ {
		res.EdgeComponent[e] = -1
		if !on[e] {
			continue
		}
		res.ActiveEdges++
		a, b := edgeVerts(n, e)
		deg[a]++
		deg[b]++
	}

	if res.ActiveEdges == 0 {
		res.AllDegreeTwo = false
		return res
	}

	for v := 0; v < vTotal; v++ {
		if deg[v] > 2 {
			res.HasBranch = true
			res.AllDegreeTwo = false
		} else if deg[v] == 1 {
			res.AllDegreeTwo = false
		}
	}

	// Build vertex-edge adjacency table for fast zero-alloc BFS across components.
	stride := n + 1
	var visE [MaxEdges]bool
	var queue [MaxVerts]int
	var compEdges [MaxEdges]int

	for startE := 0; startE < eTotal; startE++ {
		if !on[startE] || visE[startE] {
			continue
		}
		compID := res.TotalComponents
		res.TotalComponents++
		compECount := 0
		isClosed := true

		qHead, qTail := 0, 0
		va, vb := edgeVerts(n, startE)
		visE[startE] = true
		res.EdgeComponent[startE] = compID
		compEdges[compECount] = startE
		compECount++
		queue[qTail] = va
		qTail++
		queue[qTail] = vb
		qTail++

		var visV [MaxVerts]bool
		visV[va] = true
		visV[vb] = true

		for qHead < qTail {
			v := queue[qHead]
			qHead++
			if deg[v] != 2 {
				isClosed = false
			}
			vr := v / stride
			vc := v % stride
			inc, incCnt := vertEdges(n, vr, vc)
			for k := 0; k < incCnt; k++ {
				ne := inc[k]
				if !on[ne] || visE[ne] {
					continue
				}
				visE[ne] = true
				res.EdgeComponent[ne] = compID
				compEdges[compECount] = ne
				compECount++
				na, nb := edgeVerts(n, ne)
				if !visV[na] {
					visV[na] = true
					queue[qTail] = na
					qTail++
				}
				if !visV[nb] {
					visV[nb] = true
					queue[qTail] = nb
					qTail++
				}
			}
		}

		if isClosed && compECount >= 4 {
			res.ClosedLoopCount++
		}
		_ = compEdges
	}

	if res.AllDegreeTwo && res.TotalComponents == 1 && res.ClosedLoopCount == 1 {
		res.SingleLoop = true
		// Trace perimeter order [0..1) starting from lowest-index active edge.
		startE := -1
		for e := 0; e < eTotal; e++ {
			if on[e] {
				startE = e
				break
			}
		}
		if startE >= 0 {
			curE := startE
			_, curV := edgeVerts(n, curE)
			for step := 0; step < res.ActiveEdges; step++ {
				res.LoopOrder[curE] = float32(step) / float32(res.ActiveEdges)
				vr := curV / stride
				vc := curV % stride
				inc, incCnt := vertEdges(n, vr, vc)
				nextE := -1
				for k := 0; k < incCnt; k++ {
					cand := inc[k]
					if on[cand] && cand != curE {
						nextE = cand
						break
					}
				}
				if nextE < 0 {
					break
				}
				na, nb := edgeVerts(n, nextE)
				if na == curV {
					curV = nb
				} else {
					curV = na
				}
				curE = nextE
			}
		}

		// Compute enclosed interior cells via horizontal ray parity across vertical loop edges.
		hCount := n * (n + 1)
		for r := 0; r < n; r++ {
			inside := false
			for c := 0; c < n; c++ {
				leftVertEdge := hCount + r*stride + c
				if on[leftVertEdge] {
					inside = !inside
				}
				res.Inside[r*n+c] = inside
			}
		}
	}

	return res
}

// Trail path packing for the ambient light pulse (decoded in src/games/trails/shader.wgsl):
//
//	value = dir * ((len*2 + closed)*TrailPathStride + step + 1)
//
// dir = +1 when the path flows VertA -> VertB, -1 otherwise; 0 = not part of a trail.
const TrailPathStride = 128

// walkTrail follows a degree<=2 trail component starting at startE entered from startV.
// It marks visited edges and, when assign is true, writes the packed path code. Zero heap allocations.
func walkTrail(n int, on *[MaxEdges]bool, visited *[MaxEdges]bool, startE, startV int, assign bool, length, closed int, out *[MaxEdges]float32) (int, int) {
	stride := n + 1
	curE := startE
	curV := startV
	steps := 0
	for curE >= 0 && !visited[curE] {
		visited[curE] = true
		a, b := edgeVerts(n, curE)
		dir := float32(1)
		nextV := b
		if curV == b {
			dir = -1
			nextV = a
		}
		if assign {
			out[curE] = dir * float32((length*2+closed)*TrailPathStride+steps+1)
		}
		steps++
		inc, incCnt := vertEdges(n, nextV/stride, nextV%stride)
		nextE := -1
		for k := 0; k < incCnt; k++ {
			cand := inc[k]
			if on[cand] && !visited[cand] {
				nextE = cand
				break
			}
		}
		curE = nextE
		curV = nextV
	}
	return steps, curV
}

// tracePathOrder assigns every active trail edge its direction and step along its
// component (open paths start at their lowest-index endpoint, loops at their lowest edge).
func tracePathOrder(n int, on *[MaxEdges]bool, out *[MaxEdges]float32) {
	eTotal := edgeCountFor(n)
	var deg [MaxVerts]int
	for e := 0; e < MaxEdges; e++ {
		out[e] = 0
	}
	for e := 0; e < eTotal; e++ {
		if on[e] {
			a, b := edgeVerts(n, e)
			deg[a]++
			deg[b]++
		}
	}
	var visited [MaxEdges]bool
	for pass := 0; pass < 2; pass++ {
		for e := 0; e < eTotal; e++ {
			if !on[e] || visited[e] {
				continue
			}
			a, b := edgeVerts(n, e)
			startV := a
			if pass == 0 {
				if deg[a] == 1 {
					startV = a
				} else if deg[b] == 1 {
					startV = b
				} else {
					continue
				}
			}
			probe := visited
			length, endV := walkTrail(n, on, &probe, e, startV, false, 0, 0, out)
			closed := 0
			if pass == 1 && endV == startV && length >= 4 {
				closed = 1
			}
			walkTrail(n, on, &visited, e, startV, true, length, closed, out)
		}
	}
}
