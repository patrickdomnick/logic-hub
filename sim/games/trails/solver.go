package trails

// SolverBoard holds public Trails puzzle constraints for zero-alloc deduction & solving.
type SolverBoard struct {
	N           int
	Clues       [MaxCells]int8
	BlockedEdge [MaxEdges]bool
	Beacon      [MaxVerts]bool
}

const (
	dedUnknown uint8 = 0
	dedOn      uint8 = 1
	dedOff     uint8 = 2
)

type dedCtx struct {
	b         *SolverBoard
	val       [MaxEdges]uint8
	firstAdd  int
	maxTier   int
	cellEdges [MaxCells][4]int
	vertEdges [MaxVerts][4]int
	vertDeg   [MaxVerts]int
}

func (c *dedCtx) init(b *SolverBoard, preset *[MaxEdges]uint8) bool {
	c.b = b
	c.firstAdd = -1
	c.maxTier = 1
	n := b.N
	eTotal := edgeCountFor(n)
	vTotal := vertCountFor(n)
	totalCells := n * n
	stride := n + 1

	for i := 0; i < eTotal; i++ {
		c.val[i] = dedUnknown
	}
	for r := 0; r < n; r++ {
		for col := 0; col < n; col++ {
			c.cellEdges[r*n+col] = cellEdges(n, r, col)
		}
	}
	for v := 0; v < vTotal; v++ {
		vr, vc := v/stride, v%stride
		ve, cnt := vertEdges(n, vr, vc)
		c.vertEdges[v] = ve
		c.vertDeg[v] = cnt
	}
	for e := 0; e < eTotal; e++ {
		if b.BlockedEdge[e] {
			c.val[e] = dedOff
		}
	}
	if preset != nil {
		for e := 0; e < eTotal; e++ {
			if preset[e] == EdgeTrail {
				if c.val[e] == dedOff {
					return false
				}
				c.val[e] = dedOn
			}
		}
	}
	_ = totalCells
	return true
}

func (c *dedCtx) setEdge(e int, v uint8, trackFirst bool) bool {
	if c.val[e] == v {
		return true
	}
	if c.val[e] != dedUnknown {
		return false
	}
	c.val[e] = v
	if v == dedOn && trackFirst && c.firstAdd < 0 {
		c.firstAdd = e
	}
	return true
}

func (c *dedCtx) checkSolvedState() (done bool, valid bool) {
	n := c.b.N
	eTotal := edgeCountFor(n)
	var on [MaxEdges]bool
	hasOn := false
	for e := 0; e < eTotal; e++ {
		if c.val[e] == dedOn {
			on[e] = true
			hasOn = true
		}
	}
	if !hasOn {
		return false, true
	}

	topo := analyzeLoops(n, &on)
	if topo.HasBranch {
		return true, false
	}

	// If any closed loop already exists among dedOn edges:
	if topo.ClosedLoopCount > 0 {
		if !topo.SingleLoop {
			// Either multiple loops or a closed loop plus loose active edges -> invalid.
			return true, false
		}
		// Single closed loop exists: it can be the solution ONLY if it satisfies all clues & beacons.
		totalCells := n * n
		for i := 0; i < totalCells; i++ {
			clue := int(c.b.Clues[i])
			if clue <= 0 {
				continue
			}
			cnt := 0
			ce := c.cellEdges[i]
			for k := 0; k < 4; k++ {
				if on[ce[k]] {
					cnt++
				}
			}
			if cnt != clue {
				return true, false
			}
		}
		vTotal := vertCountFor(n)
		for v := 0; v < vTotal; v++ {
			if !c.b.Beacon[v] {
				continue
			}
			cnt := 0
			for k := 0; k < c.vertDeg[v]; k++ {
				if on[c.vertEdges[v][k]] {
					cnt++
				}
			}
			if cnt != 2 {
				return true, false
			}
		}
		return true, true
	}

	return false, true
}

func (c *dedCtx) propagateTier1(trackFirst bool) (ok bool, changed bool) {
	n := c.b.N
	totalCells := n * n
	vTotal := vertCountFor(n)

	for {
		loopChanged := false

		// 1. Clued cell count bounds
		for i := 0; i < totalCells; i++ {
			clue := int(c.b.Clues[i])
			if clue <= 0 {
				continue
			}
			ce := c.cellEdges[i]
			onCnt, unkCnt := 0, 0
			for k := 0; k < 4; k++ {
				st := c.val[ce[k]]
				if st == dedOn {
					onCnt++
				} else if st == dedUnknown {
					unkCnt++
				}
			}
			if onCnt > clue || onCnt+unkCnt < clue {
				return false, false
			}
			if unkCnt == 0 {
				continue
			}
			if onCnt == clue {
				for k := 0; k < 4; k++ {
					if c.val[ce[k]] == dedUnknown {
						if !c.setEdge(ce[k], dedOff, trackFirst) {
							return false, false
						}
						loopChanged = true
						changed = true
					}
				}
			} else if onCnt+unkCnt == clue {
				for k := 0; k < 4; k++ {
					if c.val[ce[k]] == dedUnknown {
						if !c.setEdge(ce[k], dedOn, trackFirst) {
							return false, false
						}
						loopChanged = true
						changed = true
					}
				}
			}
		}

		// 2. Vertex degree (0 or 2; beacons require exactly 2)
		for v := 0; v < vTotal; v++ {
			deg := c.vertDeg[v]
			ve := c.vertEdges[v]
			onCnt, unkCnt := 0, 0
			for k := 0; k < deg; k++ {
				st := c.val[ve[k]]
				if st == dedOn {
					onCnt++
				} else if st == dedUnknown {
					unkCnt++
				}
			}
			if onCnt > 2 || (onCnt == 1 && unkCnt == 0) {
				return false, false
			}
			if c.b.Beacon[v] && onCnt+unkCnt < 2 {
				return false, false
			}
			if unkCnt == 0 {
				continue
			}
			if onCnt == 2 {
				for k := 0; k < deg; k++ {
					if c.val[ve[k]] == dedUnknown {
						if !c.setEdge(ve[k], dedOff, trackFirst) {
							return false, false
						}
						loopChanged = true
						changed = true
					}
				}
			} else if onCnt == 1 && unkCnt == 1 {
				for k := 0; k < deg; k++ {
					if c.val[ve[k]] == dedUnknown {
						if !c.setEdge(ve[k], dedOn, trackFirst) {
							return false, false
						}
						loopChanged = true
						changed = true
					}
				}
			} else if onCnt == 0 && unkCnt == 1 {
				if c.b.Beacon[v] {
					return false, false
				}
				for k := 0; k < deg; k++ {
					if c.val[ve[k]] == dedUnknown {
						if !c.setEdge(ve[k], dedOff, trackFirst) {
							return false, false
						}
						loopChanged = true
						changed = true
					}
				}
			} else if c.b.Beacon[v] && onCnt+unkCnt == 2 {
				for k := 0; k < deg; k++ {
					if c.val[ve[k]] == dedUnknown {
						if !c.setEdge(ve[k], dedOn, trackFirst) {
							return false, false
						}
						loopChanged = true
						changed = true
					}
				}
			}
		}

		if !loopChanged {
			break
		}
	}
	return true, changed
}

// propagateTier2 applies Slitherlink vertex-cell coupling, adjacent/diagonal 3-3 patterns, and subloop avoidance.
func (c *dedCtx) propagateTier2(trackFirst bool) (ok bool, changed bool) {
	n := c.b.N
	totalCells := n * n
	eTotal := edgeCountFor(n)
	vTotal := vertCountFor(n)
	stride := n + 1

	// A. Corner vertex coupling inside clued cells
	for r := 0; r < n; r++ {
		for col := 0; col < n; col++ {
			idx := r*n + col
			clue := int(c.b.Clues[idx])
			if clue <= 0 {
				continue
			}
			ce := c.cellEdges[idx] // [Top, Right, Bottom, Left]
			// 4 corners of cell (r,col):
			// 0: TL vertex (r, col), inside edges Left(3), Top(0), opposite Right(1), Bottom(2)
			// 1: TR vertex (r, col+1), inside edges Top(0), Right(1), opposite Bottom(2), Left(3)
			// 2: BR vertex (r+1, col+1), inside edges Right(1), Bottom(2), opposite Left(3), Top(0)
			// 3: BL vertex (r+1, col), inside edges Bottom(2), Left(3), opposite Top(0), Right(1)
			corners := [4]struct {
				v    int
				inA  int
				inB  int
				oppA int
				oppB int
			}{
				{r*stride + col, ce[3], ce[0], ce[1], ce[2]},
				{r*stride + col + 1, ce[0], ce[1], ce[2], ce[3]},
				{(r+1)*stride + col + 1, ce[1], ce[2], ce[3], ce[0]},
				{(r+1)*stride + col, ce[2], ce[3], ce[0], ce[1]},
			}

			for ci, cr := range corners {
				v := cr.v
				outOn, outUnk := 0, 0
				for k := 0; k < c.vertDeg[v]; k++ {
					ve := c.vertEdges[v][k]
					if ve == cr.inA || ve == cr.inB {
						continue
					}
					if c.val[ve] == dedOn {
						outOn++
					} else if c.val[ve] == dedUnknown {
						outUnk++
					}
				}

				if outOn == 0 && outUnk == 0 {
					// Inside edges inA and inB are coupled: inA == inB.
					if c.val[cr.inA] != dedUnknown && c.val[cr.inB] == dedUnknown {
						if !c.setEdge(cr.inB, c.val[cr.inA], trackFirst) {
							return false, false
						}
						changed = true
					} else if c.val[cr.inB] != dedUnknown && c.val[cr.inA] == dedUnknown {
						if !c.setEdge(cr.inA, c.val[cr.inB], trackFirst) {
							return false, false
						}
						changed = true
					}

					if clue == 3 {
						if c.val[cr.inA] == dedUnknown {
							if !c.setEdge(cr.inA, dedOn, trackFirst) {
								return false, false
							}
							changed = true
						} else if c.val[cr.inA] != dedOn {
							return false, false
						}
						if c.val[cr.inB] == dedUnknown {
							if !c.setEdge(cr.inB, dedOn, trackFirst) {
								return false, false
							}
							changed = true
						} else if c.val[cr.inB] != dedOn {
							return false, false
						}
					} else if clue == 1 {
						if c.val[cr.inA] == dedUnknown {
							if !c.setEdge(cr.inA, dedOff, trackFirst) {
								return false, false
							}
							changed = true
						} else if c.val[cr.inA] != dedOff {
							return false, false
						}
						if c.val[cr.inB] == dedUnknown {
							if !c.setEdge(cr.inB, dedOff, trackFirst) {
								return false, false
							}
							changed = true
						} else if c.val[cr.inB] != dedOff {
							return false, false
						}
					} else if clue == 2 {
						if c.val[cr.oppA] == dedOn || c.val[cr.oppB] == dedOn {
							for _, e := range [2]int{cr.oppA, cr.oppB} {
								if c.val[e] == dedUnknown {
									if !c.setEdge(e, dedOn, trackFirst) {
										return false, false
									}
									changed = true
								} else if c.val[e] != dedOn {
									return false, false
								}
							}
							for _, e := range [2]int{cr.inA, cr.inB} {
								if c.val[e] == dedUnknown {
									if !c.setEdge(e, dedOff, trackFirst) {
										return false, false
									}
									changed = true
								} else if c.val[e] != dedOff {
									return false, false
								}
							}
						} else if c.val[cr.oppA] == dedOff || c.val[cr.oppB] == dedOff {
							for _, e := range [2]int{cr.oppA, cr.oppB} {
								if c.val[e] == dedUnknown {
									if !c.setEdge(e, dedOff, trackFirst) {
										return false, false
									}
									changed = true
								} else if c.val[e] != dedOff {
									return false, false
								}
							}
							for _, e := range [2]int{cr.inA, cr.inB} {
								if c.val[e] == dedUnknown {
									if !c.setEdge(e, dedOn, trackFirst) {
										return false, false
									}
									changed = true
								} else if c.val[e] != dedOn {
									return false, false
								}
							}
						}
					}
				} else if outOn == 1 && outUnk == 0 {
					// Exactly one of (inA, inB) MUST be On!
					if clue == 1 {
						if c.val[cr.oppA] == dedUnknown {
							if !c.setEdge(cr.oppA, dedOff, trackFirst) {
								return false, false
							}
							changed = true
						}
						if c.val[cr.oppB] == dedUnknown {
							if !c.setEdge(cr.oppB, dedOff, trackFirst) {
								return false, false
							}
							changed = true
						}
					} else if clue == 3 {
						if c.val[cr.oppA] == dedUnknown {
							if !c.setEdge(cr.oppA, dedOn, trackFirst) {
								return false, false
							}
							changed = true
						}
						if c.val[cr.oppB] == dedUnknown {
							if !c.setEdge(cr.oppB, dedOn, trackFirst) {
								return false, false
							}
							changed = true
						}
					} else if clue == 2 {
						// oppA + oppB == 1 -> opposite corner vertex must exit via exactly 1 outside edge
						oppCornerIdx := (ci + 2) % 4
						ov := corners[oppCornerIdx].v
						oInA := corners[oppCornerIdx].inA
						oInB := corners[oppCornerIdx].inB
						ovOn, ovUnk, ovUnkEdge := 0, 0, -1
						for k := 0; k < c.vertDeg[ov]; k++ {
							ve := c.vertEdges[ov][k]
							if ve == oInA || ve == oInB {
								continue
							}
							if c.val[ve] == dedOn {
								ovOn++
							} else if c.val[ve] == dedUnknown {
								ovUnk++
								ovUnkEdge = ve
							}
						}
						if ovOn > 1 || (ovOn == 0 && ovUnk == 0) {
							return false, false
						}
						if ovOn == 0 && ovUnk == 1 && ovUnkEdge >= 0 {
							if !c.setEdge(ovUnkEdge, dedOn, trackFirst) {
								return false, false
							}
							changed = true
						} else if ovOn == 1 && ovUnk > 0 {
							for k := 0; k < c.vertDeg[ov]; k++ {
								ve := c.vertEdges[ov][k]
								if ve != oInA && ve != oInB && c.val[ve] == dedUnknown {
									if !c.setEdge(ve, dedOff, trackFirst) {
										return false, false
									}
									changed = true
								}
							}
						}
					}
				}
			}
		}
	}

	// B. Classic Adjacent 3-3 & Diagonal 3-3 patterns
	for r := 0; r < n; r++ {
		for col := 0; col < n; col++ {
			if c.b.Clues[r*n+col] != 3 {
				continue
			}
			ce1 := c.cellEdges[r*n+col]
			// Horizontal adjacent 3-3
			if col+1 < n && c.b.Clues[r*n+col+1] == 3 {
				ce2 := c.cellEdges[r*n+col+1]
				for _, e := range [3]int{ce1[3], ce1[1], ce2[1]} {
					if c.val[e] == dedUnknown {
						if !c.setEdge(e, dedOn, trackFirst) {
							return false, false
						}
						changed = true
					}
				}
			}
			// Vertical adjacent 3-3
			if r+1 < n && c.b.Clues[(r+1)*n+col] == 3 {
				ce2 := c.cellEdges[(r+1)*n+col]
				for _, e := range [3]int{ce1[0], ce1[2], ce2[2]} {
					if c.val[e] == dedUnknown {
						if !c.setEdge(e, dedOn, trackFirst) {
							return false, false
						}
						changed = true
					}
				}
			}
			// Diagonal 3-3 (down-right)
			if r+1 < n && col+1 < n && c.b.Clues[(r+1)*n+col+1] == 3 {
				ce2 := c.cellEdges[(r+1)*n+col+1]
				for _, e := range [4]int{ce1[0], ce1[3], ce2[1], ce2[2]} {
					if c.val[e] == dedUnknown {
						if !c.setEdge(e, dedOn, trackFirst) {
							return false, false
						}
						changed = true
					}
				}
			}
			// Diagonal 3-3 (down-left)
			if r+1 < n && col-1 >= 0 && c.b.Clues[(r+1)*n+col-1] == 3 {
				ce2 := c.cellEdges[(r+1)*n+col-1]
				for _, e := range [4]int{ce1[0], ce1[1], ce2[2], ce2[3]} {
					if c.val[e] == dedUnknown {
						if !c.setEdge(e, dedOn, trackFirst) {
							return false, false
						}
						changed = true
					}
				}
			}
		}
	}

	// C. Subloop avoidance: do not close a cycle if other dedOn edges, unsatisfied clues, or unvisited beacons remain outside it.
	var on [MaxEdges]bool
	totalOn := 0
	for e := 0; e < eTotal; e++ {
		if c.val[e] == dedOn {
			on[e] = true
			totalOn++
		}
	}
	if totalOn >= 3 {
		var uf [MaxVerts]int
		var compEdges [MaxVerts]int
		var vDegOn [MaxVerts]int
		for v := 0; v < vTotal; v++ {
			uf[v] = v
		}
		var find func(int) int
		find = func(x int) int {
			for uf[x] != x {
				uf[x] = uf[uf[x]]
				x = uf[x]
			}
			return x
		}
		for e := 0; e < eTotal; e++ {
			if !on[e] {
				continue
			}
			va, vb := edgeVerts(n, e)
			vDegOn[va]++
			vDegOn[vb]++
			ra, rb := find(va), find(vb)
			if ra != rb {
				uf[ra] = rb
			}
		}
		for e := 0; e < eTotal; e++ {
			if on[e] {
				va, _ := edgeVerts(n, e)
				compEdges[find(va)]++
			}
		}

		// Precompute unsatisfied clued cells count & beacon count on board
		var cellOn [MaxCells]int
		unsatClues := 0
		for i := 0; i < totalCells; i++ {
			clue := int(c.b.Clues[i])
			if clue <= 0 {
				continue
			}
			ce := c.cellEdges[i]
			cnt := 0
			for k := 0; k < 4; k++ {
				if on[ce[k]] {
					cnt++
				}
			}
			cellOn[i] = cnt
			if cnt != clue {
				unsatClues++
			}
		}
		totalBeacons := 0
		for v := 0; v < vTotal; v++ {
			if c.b.Beacon[v] {
				totalBeacons++
			}
		}

		for e := 0; e < eTotal; e++ {
			if c.val[e] != dedUnknown {
				continue
			}
			va, vb := edgeVerts(n, e)
			if vDegOn[va] != 1 || vDegOn[vb] != 1 {
				continue
			}
			ra, rb := find(va), find(vb)
			if ra != rb {
				continue
			}
			// Closing e connects va-vb into a cycle of size compEdges[ra]+1.
			wouldFail := false
			if compEdges[ra] < totalOn {
				wouldFail = true
			}
			if !wouldFail && totalBeacons > 0 {
				for v := 0; v < vTotal; v++ {
					if c.b.Beacon[v] && find(v) != ra {
						wouldFail = true
						break
					}
				}
			}
			if !wouldFail && unsatClues > 0 {
				cA, cB := edgeCells(n, e)
				fixedViaE := 0
				if cA >= 0 && c.b.Clues[cA] > 0 {
					if cellOn[cA]+1 == int(c.b.Clues[cA]) {
						fixedViaE++
					} else {
						wouldFail = true
					}
				}
				if !wouldFail && cB >= 0 && c.b.Clues[cB] > 0 {
					if cellOn[cB]+1 == int(c.b.Clues[cB]) {
						fixedViaE++
					} else {
						wouldFail = true
					}
				}
				// Also ensure neither cell was ALREADY satisfied before adding e!
				if !wouldFail && unsatClues != fixedViaE {
					wouldFail = true
				}
			} else if !wouldFail && unsatClues == 0 {
				cA, cB := edgeCells(n, e)
				if (cA >= 0 && c.b.Clues[cA] > 0) || (cB >= 0 && c.b.Clues[cB] > 0) {
					wouldFail = true
				}
			}
			if wouldFail {
				if !c.setEdge(e, dedOff, trackFirst) {
					return false, false
				}
				changed = true
			}
		}
	}

	return true, changed
}

func (c *dedCtx) propagateUpTo(maxTier int, trackFirst bool) (ok bool, done bool, valid bool, tierUsed int) {
	tierUsed = 1
	for {
		ok1, ch1 := c.propagateTier1(trackFirst)
		if !ok1 {
			return false, true, false, tierUsed
		}
		doneCheck, validCheck := c.checkSolvedState()
		if doneCheck {
			return validCheck, true, validCheck, tierUsed
		}
		if maxTier < 2 {
			return true, false, false, tierUsed
		}
		ok2, ch2 := c.propagateTier2(trackFirst)
		if !ok2 {
			return false, true, false, tierUsed
		}
		if ch2 && tierUsed < 2 {
			tierUsed = 2
		}
		doneCheck, validCheck = c.checkSolvedState()
		if doneCheck {
			return validCheck, true, validCheck, tierUsed
		}
		if !ch1 && !ch2 {
			break
		}
	}
	return true, false, false, tierUsed
}

// DeduceSolve attempts pure human-logic deduction up to maxTier (1=basic, 2=patterns+subloop, 3=1-step lookahead).
func DeduceSolve(b *SolverBoard, maxTier int, preset *[MaxEdges]uint8) (solved bool, diffTier int, sol [MaxEdges]bool) {
	var ctx dedCtx
	if !ctx.init(b, preset) {
		return false, 0, sol
	}
	diffTier = 1
	eTotal := edgeCountFor(b.N)

	for {
		ok, done, valid, used := ctx.propagateUpTo(maxTier, false)
		if used > diffTier {
			diffTier = used
		}
		if !ok {
			return false, diffTier, sol
		}
		if done {
			if !valid {
				return false, diffTier, sol
			}
			for e := 0; e < eTotal; e++ {
				sol[e] = ctx.val[e] == dedOn
			}
			return true, diffTier, sol
		}
		if maxTier < 3 {
			return false, diffTier, sol
		}

		// Tier 3: 1-step single-edge contradiction lookahead
		forced := false
		for e := 0; e < eTotal; e++ {
			if ctx.val[e] != dedUnknown {
				continue
			}
			tryOn := ctx
			tryOn.val[e] = dedOn
			okOn, _, _, _ := tryOn.propagateUpTo(2, false)
			if !okOn {
				if !ctx.setEdge(e, dedOff, false) {
					return false, diffTier, sol
				}
				diffTier = 3
				forced = true
				break
			}
			tryOff := ctx
			tryOff.val[e] = dedOff
			okOff, _, _, _ := tryOff.propagateUpTo(2, false)
			if !okOff {
				if !ctx.setEdge(e, dedOn, false) {
					return false, diffTier, sol
				}
				diffTier = 3
				forced = true
				break
			}
		}
		if !forced {
			return false, diffTier, sol
		}
	}
}

// CountSolutions counts valid single-loop solutions up to limit using propagation + MRV branching.
func CountSolutions(b *SolverBoard, limit int) int {
	var root dedCtx
	if !root.init(b, nil) {
		return 0
	}
	eTotal := edgeCountFor(b.N)
	vTotal := vertCountFor(b.N)
	totalCells := b.N * b.N
	count := 0
	nodes := 0
	const maxNodes = 80000

	var dfs func(ctx dedCtx)
	dfs = func(ctx dedCtx) {
		if count >= limit || nodes >= maxNodes {
			return
		}
		nodes++
		ok, done, valid, _ := ctx.propagateUpTo(2, false)
		if !ok {
			return
		}
		if done {
			if valid {
				count++
			}
			return
		}

		// Pick most constrained Unknown edge (prefer edges adjacent to degree-1 endpoints or tightest clued cell)
		bestE := -1
		bestScore := -1
		for e := 0; e < eTotal; e++ {
			if ctx.val[e] != dedUnknown {
				continue
			}
			score := 0
			va, vb := edgeVerts(b.N, e)
			for _, v := range [2]int{va, vb} {
				onV := 0
				for k := 0; k < ctx.vertDeg[v]; k++ {
					if ctx.val[ctx.vertEdges[v][k]] == dedOn {
						onV++
					}
				}
				if onV == 1 {
					score += 40
				}
				if b.Beacon[v] {
					score += 15
				}
			}
			cA, cB := edgeCells(b.N, e)
			for _, ci := range [2]int{cA, cB} {
				if ci >= 0 && ci < totalCells && b.Clues[ci] > 0 {
					score += int(b.Clues[ci]) * 4
				}
			}
			if score > bestScore {
				bestScore = score
				bestE = e
			}
		}
		if bestE < 0 {
			_ = vTotal
			return
		}

		bOn := ctx
		bOn.val[bestE] = dedOn
		dfs(bOn)
		if count >= limit {
			return
		}

		bOff := ctx
		bOff.val[bestE] = dedOff
		dfs(bOff)
	}

	dfs(root)
	return count
}

// ComputeNextHint recommends either removing a wrong drawn trail or drawing the next forced segment.
func ComputeNextHint(b *SolverBoard, current [MaxEdges]uint8, solution [MaxEdges]bool) (edgeIdx int, action int) {
	eTotal := edgeCountFor(b.N)

	// 1. Wrong player-drawn trail -> highlight to remove
	for e := 0; e < eTotal; e++ {
		if current[e] == EdgeTrail && !solution[e] {
			return e, HintRemoveTrail
		}
	}

	// 2. Run human deduction starting from player's valid trails fixed ON
	var ctx dedCtx
	if ctx.init(b, &current) {
		// Tier 1 & 2 first step
		ok, done, _, _ := ctx.propagateUpTo(2, true)
		if ok && ctx.firstAdd >= 0 && !done {
			return ctx.firstAdd, HintAddTrail
		}
		if ok && ctx.firstAdd >= 0 && done {
			return ctx.firstAdd, HintAddTrail
		}
		// Tier 3 lookahead if needed
		if ok && !done {
			for e := 0; e < eTotal; e++ {
				if ctx.val[e] != dedUnknown || !solution[e] {
					continue
				}
				tryOff := ctx
				tryOff.val[e] = dedOff
				okOff, _, _, _ := tryOff.propagateUpTo(2, false)
				if !okOff {
					return e, HintAddTrail
				}
			}
		}
	}

	// 3. Fallback: pick an unplaced solution edge adjacent to existing trails or highest clue
	bestE := -1
	bestScore := -1
	for e := 0; e < eTotal; e++ {
		if !solution[e] || current[e] == EdgeTrail {
			continue
		}
		score := 1
		va, vb := edgeVerts(b.N, e)
		for _, v := range [2]int{va, vb} {
			ve, cnt := vertEdges(b.N, v/(b.N+1), v%(b.N+1))
			for k := 0; k < cnt; k++ {
				if current[ve[k]] == EdgeTrail {
					score += 20
				}
			}
			if b.Beacon[v] {
				score += 10
			}
		}
		cA, cB := edgeCells(b.N, e)
		if cA >= 0 && b.Clues[cA] > 0 {
			score += int(b.Clues[cA]) * 3
		}
		if cB >= 0 && b.Clues[cB] > 0 {
			score += int(b.Clues[cB]) * 3
		}
		if score > bestScore {
			bestScore = score
			bestE = e
		}
	}
	if bestE >= 0 {
		return bestE, HintAddTrail
	}
	return -1, HintNone
}
