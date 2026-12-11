package chambers

import "math/bits"

// BoardProblem holds puzzle constraints passed to the zero-alloc deductive & uniqueness solvers.
type BoardProblem struct {
	GridN       int
	RoomCount   int
	CellRoom    [MaxCells]int
	RoomQuota   [MaxRooms]int
	CellKind    [MaxCells]int
	LinkPartner [MaxCells]int
	FixedPrisms [MaxCells]bool
}

const (
	dUnk   uint8 = 0
	dEmpty uint8 = 1
	dPrism uint8 = 2
)

type deduceCtx struct {
	prob       *BoardProblem
	val        [MaxCells]uint8
	steps      int
	maxRule    int
	firstCell  int
	firstAct   int
	trackPrism bool
}

func (c *deduceCtx) init(prob *BoardProblem, trackFirstPrism bool) {
	c.prob = prob
	c.steps = 0
	c.maxRule = 0
	c.firstCell = -1
	c.firstAct = HintNone
	c.trackPrism = trackFirstPrism
	total := prob.GridN * prob.GridN
	for i := 0; i < total; i++ {
		c.val[i] = dUnk
	}
	for i := 0; i < total; i++ {
		if prob.CellKind[i] == CellPillar {
			c.val[i] = dEmpty
		}
	}
	for i := 0; i < total; i++ {
		if prob.FixedPrisms[i] {
			_ = c.setVal(i, dPrism, HintNone)
		}
	}
}

func (c *deduceCtx) recordPrismAction(idx, act int) {
	if c.trackPrism && c.firstCell < 0 && act != HintNone && !c.prob.FixedPrisms[idx] {
		c.firstCell = idx
		c.firstAct = act
	}
}

func (c *deduceCtx) setVal(idx int, v uint8, act int) bool {
	if c.val[idx] == v {
		return true
	}
	if c.val[idx] != dUnk {
		return false
	}
	if v == dPrism && c.prob.CellKind[idx] == CellPillar {
		return false
	}
	c.val[idx] = v
	c.steps++
	if v == dPrism {
		c.recordPrismAction(idx, act)
		n := c.prob.GridN
		r := idx / n
		col := idx % n
		for dr := -1; dr <= 1; dr++ {
			rr := r + dr
			if rr < 0 || rr >= n {
				continue
			}
			for dc := -1; dc <= 1; dc++ {
				if dr == 0 && dc == 0 {
					continue
				}
				cc := col + dc
				if cc < 0 || cc >= n {
					continue
				}
				nb := rr*n + cc
				if !c.setVal(nb, dEmpty, HintNone) {
					return false
				}
			}
		}
	}
	partner := c.prob.LinkPartner[idx]
	if partner >= 0 {
		pAct := act
		if v == dPrism && c.firstCell >= 0 {
			pAct = HintLinkedForced
		} else if v == dPrism {
			pAct = HintLinkedForced
		}
		if !c.setVal(partner, v, pAct) {
			return false
		}
	}
	return true
}

func (c *deduceCtx) propagateBasic(ruleHintMode int) (ok bool, changed bool) {
	n := c.prob.GridN
	total := n * n
	for {
		loopChanged := false

		// Linked partner sync
		for i := 0; i < total; i++ {
			p := c.prob.LinkPartner[i]
			if p < 0 {
				continue
			}
			if c.val[i] != dUnk && c.val[p] != dUnk && c.val[i] != c.val[p] {
				return false, false
			}
			if c.val[i] != dUnk && c.val[p] == dUnk {
				if !c.setVal(p, c.val[i], HintLinkedForced) {
					return false, false
				}
				loopChanged = true
				changed = true
			}
		}

		// Rooms
		for rm := 0; rm < c.prob.RoomCount; rm++ {
			quota := c.prob.RoomQuota[rm]
			pCnt, uCnt := 0, 0
			for i := 0; i < total; i++ {
				if c.prob.CellRoom[i] != rm {
					continue
				}
				if c.val[i] == dPrism {
					pCnt++
				} else if c.val[i] == dUnk {
					uCnt++
				}
			}
			if pCnt > quota || pCnt+uCnt < quota {
				return false, false
			}
			if pCnt == quota && uCnt > 0 {
				for i := 0; i < total; i++ {
					if c.prob.CellRoom[i] == rm && c.val[i] == dUnk {
						if !c.setVal(i, dEmpty, HintNone) {
							return false, false
						}
						loopChanged = true
						changed = true
					}
				}
			} else if pCnt+uCnt == quota && uCnt > 0 {
				act := HintRoomForced
				if ruleHintMode != HintNone {
					act = ruleHintMode
				}
				for i := 0; i < total; i++ {
					if c.prob.CellRoom[i] == rm && c.val[i] == dUnk {
						if !c.setVal(i, dPrism, act) {
							return false, false
						}
						loopChanged = true
						changed = true
					}
				}
			}
		}

		// Rows
		for r := 0; r < n; r++ {
			pCnt, uCnt := 0, 0
			rowBase := r * n
			for col := 0; col < n; col++ {
				v := c.val[rowBase+col]
				if v == dPrism {
					pCnt++
				} else if v == dUnk {
					uCnt++
				}
			}
			if pCnt > 2 || pCnt+uCnt < 2 {
				return false, false
			}
			if pCnt == 2 && uCnt > 0 {
				for col := 0; col < n; col++ {
					idx := rowBase + col
					if c.val[idx] == dUnk {
						if !c.setVal(idx, dEmpty, HintNone) {
							return false, false
						}
						loopChanged = true
						changed = true
					}
				}
			} else if pCnt+uCnt == 2 && uCnt > 0 {
				act := HintLineForced
				if ruleHintMode != HintNone {
					act = ruleHintMode
				}
				for col := 0; col < n; col++ {
					idx := rowBase + col
					if c.val[idx] == dUnk {
						if !c.setVal(idx, dPrism, act) {
							return false, false
						}
						loopChanged = true
						changed = true
					}
				}
			}
		}

		// Columns
		for col := 0; col < n; col++ {
			pCnt, uCnt := 0, 0
			for r := 0; r < n; r++ {
				v := c.val[r*n+col]
				if v == dPrism {
					pCnt++
				} else if v == dUnk {
					uCnt++
				}
			}
			if pCnt > 2 || pCnt+uCnt < 2 {
				return false, false
			}
			if pCnt == 2 && uCnt > 0 {
				for r := 0; r < n; r++ {
					idx := r*n + col
					if c.val[idx] == dUnk {
						if !c.setVal(idx, dEmpty, HintNone) {
							return false, false
						}
						loopChanged = true
						changed = true
					}
				}
			} else if pCnt+uCnt == 2 && uCnt > 0 {
				act := HintLineForced
				if ruleHintMode != HintNone {
					act = ruleHintMode
				}
				for r := 0; r < n; r++ {
					idx := r*n + col
					if c.val[idx] == dUnk {
						if !c.setVal(idx, dPrism, act) {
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

func adjacentCells(idxA, idxB, n int) bool {
	if idxA == idxB {
		return true
	}
	dr := idxA/n - idxB/n
	dc := idxA%n - idxB%n
	return dr >= -1 && dr <= 1 && dc >= -1 && dc <= 1
}

// propagateUnitPackings analyzes small units (<= 16 unknown cells for quota <= 2, <= 14 for quota 3)
// using zero-alloc 100-bit masks to find forced/excluded cells and external touched eliminations.
func (c *deduceCtx) propagateUnitPackings() (ok bool, changed bool) {
	n := c.prob.GridN
	total := n * n

	var adjLo, adjHi [MaxCells]uint64
	var rowLo, rowHi [MaxGridDim]uint64
	var colLo, colHi [MaxGridDim]uint64
	var unkLo, unkHi uint64

	setBit := func(lo, hi *uint64, idx int) {
		if idx < 64 {
			*lo |= uint64(1) << uint(idx)
		} else {
			*hi |= uint64(1) << uint(idx-64)
		}
	}

	for i := 0; i < total; i++ {
		r, col := i/n, i%n
		setBit(&rowLo[r], &rowHi[r], i)
		setBit(&colLo[col], &colHi[col], i)
		if c.val[i] == dUnk {
			setBit(&unkLo, &unkHi, i)
		}
		var lo, hi uint64
		for dr := -1; dr <= 1; dr++ {
			rr := r + dr
			if rr < 0 || rr >= n {
				continue
			}
			for dc := -1; dc <= 1; dc++ {
				cc := col + dc
				if cc >= 0 && cc < n {
					setBit(&lo, &hi, rr*n+cc)
				}
			}
		}
		if p := c.prob.LinkPartner[i]; p >= 0 {
			pr, pc := p/n, p%n
			for dr := -1; dr <= 1; dr++ {
				rr := pr + dr
				if rr < 0 || rr >= n {
					continue
				}
				for dc := -1; dc <= 1; dc++ {
					cc := pc + dc
					if cc >= 0 && cc < n {
						setBit(&lo, &hi, rr*n+cc)
					}
				}
			}
		}
		adjLo[i] = lo
		adjHi[i] = hi
	}

	analyzeUnit := func(cands []int, needed int, isRoom bool) (bool, bool) {
		m := len(cands)
		if needed <= 0 || m == 0 || needed > 3 || (needed == 3 && m > 14) || m > 16 {
			return true, false
		}
		var candLo, candHi [16]uint64
		var unitLo, unitHi uint64
		for i := 0; i < m; i++ {
			setBit(&candLo[i], &candHi[i], cands[i])
			unitLo |= candLo[i]
			unitHi |= candHi[i]
		}
		extLo := unkLo &^ unitLo
		extHi := unkHi &^ unitHi

		mustLo, mustHi := ^uint64(0), ^uint64(0)
		var canLo, canHi uint64
		allExtLo, allExtHi := extLo, extHi
		validPackings := 0
		earlyStop := false

		var pack [3]int
		var dfsPack func(start, depth int, curLo, curHi, touchLo, touchHi uint64)
		dfsPack = func(start, depth int, curLo, curHi, touchLo, touchHi uint64) {
			if earlyStop {
				return
			}
			if depth == needed {
				if isRoom && needed == 2 {
					c0, c1 := cands[pack[0]], cands[pack[1]]
					r0, col0 := c0/n, c0%n
					r1, col1 := c1/n, c1%n
					if r0 == r1 {
						touchLo |= rowLo[r0]
						touchHi |= rowHi[r0]
					}
					if col0 == col1 {
						touchLo |= colLo[col0]
						touchHi |= colHi[col0]
					}
				}
				validPackings++
				mustLo &= curLo
				mustHi &= curHi
				canLo |= curLo
				canHi |= curHi
				allExtLo &= touchLo
				allExtHi &= touchHi
				if mustLo == 0 && mustHi == 0 && allExtLo == 0 && allExtHi == 0 && canLo == unitLo && canHi == unitHi {
					earlyStop = true
				}
				return
			}
			limit := m - (needed - depth)
			for idx := start; idx <= limit; idx++ {
				if earlyStop {
					return
				}
				cell := cands[idx]
				conflict := false
				for prev := 0; prev < depth; prev++ {
					if adjacentCells(cell, cands[pack[prev]], n) {
						conflict = true
						break
					}
				}
				if conflict {
					continue
				}
				pack[depth] = idx
				dfsPack(idx+1, depth+1, curLo|candLo[idx], curHi|candHi[idx], touchLo|adjLo[cell], touchHi|adjHi[cell])
			}
		}
		dfsPack(0, 0, 0, 0, 0, 0)

		if validPackings == 0 {
			return false, false
		}
		unitChanged := false
		for i := 0; i < m; i++ {
			bLo, bHi := candLo[i], candHi[i]
			if (mustLo&bLo) != 0 || (mustHi&bHi) != 0 {
				act := HintLineForced
				if isRoom {
					act = HintRoomForced
				}
				if !c.setVal(cands[i], dPrism, act) {
					return false, false
				}
				unitChanged = true
			} else if (canLo&bLo) == 0 && (canHi&bHi) == 0 {
				if !c.setVal(cands[i], dEmpty, HintNone) {
					return false, false
				}
				unitChanged = true
			}
		}
		for allExtLo != 0 {
			bit := bits.TrailingZeros64(allExtLo)
			allExtLo &= allExtLo - 1
			if c.val[bit] == dUnk {
				if !c.setVal(bit, dEmpty, HintNone) {
					return false, false
				}
				unitChanged = true
			}
		}
		for allExtHi != 0 {
			bit := bits.TrailingZeros64(allExtHi)
			allExtHi &= allExtHi - 1
			idx := 64 + bit
			if c.val[idx] == dUnk {
				if !c.setVal(idx, dEmpty, HintNone) {
					return false, false
				}
				unitChanged = true
			}
		}
		return true, unitChanged
	}

	var buf [MaxCells]int
	// Check rooms
	for rm := 0; rm < c.prob.RoomCount; rm++ {
		pCnt, bLen := 0, 0
		for i := 0; i < total; i++ {
			if c.prob.CellRoom[i] != rm {
				continue
			}
			if c.val[i] == dPrism {
				pCnt++
			} else if c.val[i] == dUnk {
				buf[bLen] = i
				bLen++
			}
		}
		uOk, uCh := analyzeUnit(buf[:bLen], c.prob.RoomQuota[rm]-pCnt, true)
		if !uOk {
			return false, false
		}
		if uCh {
			changed = true
		}
	}
	// Check rows & cols
	for r := 0; r < n; r++ {
		pCnt, bLen := 0, 0
		for col := 0; col < n; col++ {
			idx := r*n + col
			if c.val[idx] == dPrism {
				pCnt++
			} else if c.val[idx] == dUnk {
				buf[bLen] = idx
				bLen++
			}
		}
		uOk, uCh := analyzeUnit(buf[:bLen], 2-pCnt, false)
		if !uOk {
			return false, false
		}
		if uCh {
			changed = true
		}
	}
	for col := 0; col < n; col++ {
		pCnt, bLen := 0, 0
		for r := 0; r < n; r++ {
			idx := r*n + col
			if c.val[idx] == dPrism {
				pCnt++
			} else if c.val[idx] == dUnk {
				buf[bLen] = idx
				bLen++
			}
		}
		uOk, uCh := analyzeUnit(buf[:bLen], 2-pCnt, false)
		if !uOk {
			return false, false
		}
		if uCh {
			changed = true
		}
	}

	// Linked pair incompatibility: if placing u=2 makes v invalid (adjacent or overfills shared line/room)
	for i := 0; i < total; i++ {
		p := c.prob.LinkPartner[i]
		if p < 0 || p < i || c.val[i] != dUnk {
			continue
		}
		bad := adjacentCells(i, p, n)
		if !bad {
			ri, ci := i/n, i%n
			rp, cp := p/n, p%n
			if ri == rp {
				rPrisms := 0
				for col := 0; col < n; col++ {
					if c.val[ri*n+col] == dPrism {
						rPrisms++
					}
				}
				if rPrisms+2 > 2 {
					bad = true
				}
			}
			if ci == cp {
				cPrisms := 0
				for r := 0; r < n; r++ {
					if c.val[r*n+ci] == dPrism {
						cPrisms++
					}
				}
				if cPrisms+2 > 2 {
					bad = true
				}
			}
			if c.prob.CellRoom[i] == c.prob.CellRoom[p] {
				rm := c.prob.CellRoom[i]
				rmPrisms := 0
				for k := 0; k < total; k++ {
					if c.prob.CellRoom[k] == rm && c.val[k] == dPrism {
						rmPrisms++
					}
				}
				if rmPrisms+2 > c.prob.RoomQuota[rm] {
					bad = true
				}
			}
		}
		if bad {
			if !c.setVal(i, dEmpty, HintNone) {
				return false, false
			}
			changed = true
		}
	}

	return true, changed
}

// propagatePigeonhole applies Under/Over region-line quota subsets across rows & columns (K=1..3).
func (c *deduceCtx) propagatePigeonhole() (ok bool, changed bool) {
	n := c.prob.GridN
	total := n * n

	checkLineSet := func(inLine [MaxGridDim]bool, byRow bool) (bool, bool) {
		linesNeeded := 0
		for l := 0; l < n; l++ {
			if !inLine[l] {
				continue
			}
			pCnt := 0
			for k := 0; k < n; k++ {
				idx := l*n + k
				if !byRow {
					idx = k*n + l
				}
				if c.val[idx] == dPrism {
					pCnt++
				}
			}
			linesNeeded += 2 - pCnt
		}
		if linesNeeded <= 0 {
			return true, false
		}

		// Case A: rooms strictly inside inLine
		var rmInside [MaxRooms]bool
		var rmAnyInside [MaxRooms]bool
		roomsInsideNeeded := 0
		for rm := 0; rm < c.prob.RoomCount; rm++ {
			allIn := true
			anyIn := false
			pCnt, uCnt := 0, 0
			for i := 0; i < total; i++ {
				if c.prob.CellRoom[i] != rm {
					continue
				}
				if c.val[i] == dPrism {
					pCnt++
				} else if c.val[i] == dUnk {
					uCnt++
					line := i / n
					if !byRow {
						line = i % n
					}
					if inLine[line] {
						anyIn = true
					} else {
						allIn = false
					}
				}
			}
			need := c.prob.RoomQuota[rm] - pCnt
			if uCnt > 0 && need > 0 {
				rmAnyInside[rm] = anyIn
				if allIn && anyIn {
					rmInside[rm] = true
					roomsInsideNeeded += need
				}
			}
		}

		localChanged := false
		if roomsInsideNeeded > linesNeeded {
			return false, false
		}
		if roomsInsideNeeded == linesNeeded && roomsInsideNeeded > 0 {
			for i := 0; i < total; i++ {
				if c.val[i] != dUnk {
					continue
				}
				line := i / n
				if !byRow {
					line = i % n
				}
				if inLine[line] && !rmInside[c.prob.CellRoom[i]] {
					if !c.setVal(i, dEmpty, HintNone) {
						return false, false
					}
					localChanged = true
				}
			}
		}

		// Case B: sum of needed in rooms touching inLine == linesNeeded -> those rooms' cells outside inLine must be empty
		roomsTouchNeeded := 0
		for rm := 0; rm < c.prob.RoomCount; rm++ {
			if !rmAnyInside[rm] {
				continue
			}
			pCnt := 0
			for i := 0; i < total; i++ {
				if c.prob.CellRoom[i] == rm && c.val[i] == dPrism {
					pCnt++
				}
			}
			roomsTouchNeeded += c.prob.RoomQuota[rm] - pCnt
		}
		if roomsTouchNeeded < linesNeeded {
			return false, false
		}
		if roomsTouchNeeded == linesNeeded && roomsTouchNeeded > 0 {
			for i := 0; i < total; i++ {
				if c.val[i] != dUnk {
					continue
				}
				line := i / n
				if !byRow {
					line = i % n
				}
				if !inLine[line] && rmAnyInside[c.prob.CellRoom[i]] {
					if !c.setVal(i, dEmpty, HintNone) {
						return false, false
					}
					localChanged = true
				}
			}
		}

		return true, localChanged
	}

	// Test contiguous bands (k=1..3) plus arbitrary pairs along both axes
	for _, byRow := range [2]bool{true, false} {
		for k := 1; k <= 3; k++ {
			for start := 0; start+k <= n; start++ {
				var mask [MaxGridDim]bool
				for l := start; l < start+k; l++ {
					mask[l] = true
				}
				pOk, pCh := checkLineSet(mask, byRow)
				if !pOk {
					return false, false
				}
				if pCh {
					changed = true
				}
			}
		}
		for a := 0; a < n; a++ {
			for b := a + 2; b < n; b++ {
				var mask [MaxGridDim]bool
				mask[a] = true
				mask[b] = true
				pOk, pCh := checkLineSet(mask, byRow)
				if !pOk {
					return false, false
				}
				if pCh {
					changed = true
				}
			}
		}
	}
	return true, changed
}

func (c *deduceCtx) isComplete() bool {
	n := c.prob.GridN
	total := n * n
	for i := 0; i < total; i++ {
		if c.val[i] == dUnk {
			return false
		}
	}
	return true
}

func (c *deduceCtx) propagateLookahead(allowEmptyProof bool) (ok bool, changed bool) {
	total := c.prob.GridN * c.prob.GridN
	for i := 0; i < total; i++ {
		if c.val[i] != dUnk {
			continue
		}
		// Assume prism at i
		branch := *c
		branch.trackPrism = false
		if !branch.setVal(i, dPrism, HintNone) {
			if !c.setVal(i, dEmpty, HintNone) {
				return false, false
			}
			return true, true
		}
		bOk, _ := branch.propagateBasic(HintNone)
		if bOk {
			bOk, _ = branch.propagateUnitPackings()
		}
		if bOk {
			bOk, _ = branch.propagateBasic(HintNone)
		}
		if !bOk {
			if !c.setVal(i, dEmpty, HintNone) {
				return false, false
			}
			return true, true
		}

		if allowEmptyProof {
			branchEmpty := *c
			branchEmpty.trackPrism = false
			if !branchEmpty.setVal(i, dEmpty, HintNone) {
				if !c.setVal(i, dPrism, HintDeductionForced) {
					return false, false
				}
				return true, true
			}
			eOk, _ := branchEmpty.propagateBasic(HintNone)
			if eOk {
				eOk, _ = branchEmpty.propagateUnitPackings()
			}
			if eOk {
				eOk, _ = branchEmpty.propagateBasic(HintNone)
			}
			if !eOk {
				if !c.setVal(i, dPrism, HintDeductionForced) {
					return false, false
				}
				return true, true
			}
		}
	}
	return true, false
}

// DeduceSolve attempts a zero-guessing human-logic solve.
// Returns solved=true when every cell is resolved without backtracking, along with a weighted difficulty score.
func DeduceSolve(prob *BoardProblem, allowLookahead bool) (solved bool, diffScore int, maxRule int, sol [MaxCells]bool) {
	var ctx deduceCtx
	ctx.init(prob, false)
	total := prob.GridN * prob.GridN
	var r1, r2, r3, r4 int

	scoreNow := func() int {
		return r1*4 + r2*22 + r3*55 + r4*110 + maxRule*35 + prob.GridN*15
	}

	for {
		bOk, bCh := ctx.propagateBasic(HintNone)
		if !bOk {
			return false, 0, 4, sol
		}
		if bCh {
			r1++
			if maxRule < 1 {
				maxRule = 1
			}
		}
		if ctx.isComplete() {
			for i := 0; i < total; i++ {
				sol[i] = ctx.val[i] == dPrism
			}
			return true, scoreNow(), maxRule, sol
		}
		if bCh {
			continue
		}

		sOk, sCh := ctx.propagateUnitPackings()
		if !sOk {
			return false, 0, 4, sol
		}
		if sCh {
			r2++
			if maxRule < 2 {
				maxRule = 2
			}
			continue
		}

		pOk, pCh := ctx.propagatePigeonhole()
		if !pOk {
			return false, 0, 4, sol
		}
		if pCh {
			r3++
			if maxRule < 3 {
				maxRule = 3
			}
			continue
		}

		if allowLookahead {
			lOk, lCh := ctx.propagateLookahead(true)
			if !lOk {
				return false, 0, 4, sol
			}
			if lCh {
				r4++
				if maxRule < 4 {
					maxRule = 4
				}
				continue
			}
		}
		break
	}

	if ctx.isComplete() {
		for i := 0; i < total; i++ {
			sol[i] = ctx.val[i] == dPrism
		}
		return true, scoreNow(), maxRule, sol
	}
	return false, 0, maxRule, sol
}

func pickBranchCell(state *deduceCtx, prob *BoardProblem, total int) int {
	bestCell := -1
	bestScore := 999
	for i := 0; i < total; i++ {
		if state.val[i] != dUnk {
			continue
		}
		rm := prob.CellRoom[i]
		r, col := i/prob.GridN, i%prob.GridN
		uRm, uR, uC := 0, 0, 0
		for k := 0; k < total; k++ {
			if state.val[k] == dUnk {
				if prob.CellRoom[k] == rm {
					uRm++
				}
				if k/prob.GridN == r {
					uR++
				}
				if k%prob.GridN == col {
					uC++
				}
			}
		}
		score := uRm
		if uR < score {
			score = uR
		}
		if uC < score {
			score = uC
		}
		if prob.LinkPartner[i] >= 0 {
			score -= 2
		}
		if score < bestScore {
			bestScore = score
			bestCell = i
		}
	}
	return bestCell
}

// CountSolutions counts distinct valid assignments up to `limit` within a search node budget.
func CountSolutions(prob *BoardProblem, limit, maxNodes int, solOut *[MaxCells]bool) (count int, complete bool) {
	var ctx deduceCtx
	ctx.init(prob, false)
	total := prob.GridN * prob.GridN
	nodes := 0
	complete = true

	var search func(state deduceCtx) int
	search = func(state deduceCtx) int {
		nodes++
		if maxNodes > 0 && nodes > maxNodes {
			complete = false
			return 0
		}
		for {
			bOk, _ := state.propagateBasic(HintNone)
			if !bOk {
				return 0
			}
			if state.isComplete() {
				if solOut != nil {
					for i := 0; i < total; i++ {
						solOut[i] = state.val[i] == dPrism
					}
				}
				return 1
			}
			sOk, sCh := state.propagateUnitPackings()
			if !sOk {
				return 0
			}
			if !sCh {
				break
			}
		}

		bestCell := pickBranchCell(&state, prob, total)
		if bestCell < 0 {
			return 0
		}

		found := 0
		withPrism := state
		if withPrism.setVal(bestCell, dPrism, HintNone) {
			found += search(withPrism)
			if found >= limit || !complete {
				return found
			}
		}

		withEmpty := state
		if withEmpty.setVal(bestCell, dEmpty, HintNone) {
			found += search(withEmpty)
		}
		return found
	}

	return search(ctx), complete
}

// FindAlternateSolution returns the first valid solution differing from `avoid` within `maxNodes`.
func FindAlternateSolution(prob *BoardProblem, avoid [MaxCells]bool, maxNodes int) (alt [MaxCells]bool, found bool, complete bool) {
	var ctx deduceCtx
	ctx.init(prob, false)
	total := prob.GridN * prob.GridN
	nodes := 0
	complete = true

	var search func(state deduceCtx, differs bool) bool
	search = func(state deduceCtx, differs bool) bool {
		nodes++
		if maxNodes > 0 && nodes > maxNodes {
			complete = false
			return false
		}
		for {
			bOk, _ := state.propagateBasic(HintNone)
			if !bOk {
				return false
			}
			if state.isComplete() {
				same := true
				for i := 0; i < total; i++ {
					p := state.val[i] == dPrism
					alt[i] = p
					if p != avoid[i] {
						same = false
					}
				}
				return !same
			}
			sOk, sCh := state.propagateUnitPackings()
			if !sOk {
				return false
			}
			if !sCh {
				break
			}
		}

		bestCell := pickBranchCell(&state, prob, total)
		if bestCell < 0 {
			return false
		}

		// Try the value OPPOSITE `avoid[bestCell]` first to find counterexamples fast
		firstV, secondV := dPrism, dEmpty
		if avoid[bestCell] {
			firstV, secondV = dEmpty, dPrism
		}
		b1 := state
		if b1.setVal(bestCell, firstV, HintNone) {
			if search(b1, true) {
				return true
			}
			if !complete {
				return false
			}
		}
		b2 := state
		if b2.setVal(bestCell, secondV, HintNone) {
			return search(b2, differs)
		}
		return false
	}

	found = search(ctx, false)
	return alt, found, complete
}

// ComputeNextHint analyzes the player's current board state cleanly using human deduction:
// returns (cellIdx, HintAction). If a misplaced Prism blocks any valid completion, returns (cellIdx, HintRemoveConflict).
func ComputeNextHint(prob *BoardProblem, playerMarks [MaxCells]int, solution [MaxCells]bool) (int, int) {
	total := prob.GridN * prob.GridN

	// 1. Check if current player Prisms remain compatible with a valid completion.
	part := *prob
	hasWrong := false
	wrongCell := -1
	for i := 0; i < total; i++ {
		if playerMarks[i] == MarkPrism && !prob.FixedPrisms[i] {
			part.FixedPrisms[i] = true
			if !solution[i] && wrongCell < 0 {
				wrongCell = i
				hasWrong = true
			}
		}
	}
	cnt, _ := CountSolutions(&part, 1, 8000, nil)
	if cnt == 0 || hasWrong {
		if wrongCell >= 0 {
			return wrongCell, HintRemoveConflict
		}
		for i := 0; i < total; i++ {
			if playerMarks[i] == MarkPrism && !prob.FixedPrisms[i] {
				return i, HintRemoveConflict
			}
		}
	}

	// 2. Run deductive steps from currently placed Prisms to find the next clear forced Star Prism.
	var ctx deduceCtx
	ctx.init(&part, true)

	for {
		bOk, bCh := ctx.propagateBasic(HintNone)
		if !bOk {
			break
		}
		if ctx.firstCell >= 0 {
			return ctx.firstCell, ctx.firstAct
		}
		if ctx.isComplete() {
			break
		}
		if bCh {
			continue
		}

		sOk, sCh := ctx.propagateUnitPackings()
		if !sOk {
			break
		}
		if ctx.firstCell >= 0 {
			return ctx.firstCell, ctx.firstAct
		}
		if sCh {
			continue
		}

		pOk, pCh := ctx.propagatePigeonhole()
		if !pOk {
			break
		}
		if ctx.firstCell >= 0 {
			return ctx.firstCell, ctx.firstAct
		}
		if pCh {
			continue
		}

		lOk, lCh := ctx.propagateLookahead(true)
		if !lOk {
			break
		}
		if ctx.firstCell >= 0 {
			return ctx.firstCell, ctx.firstAct
		}
		if lCh {
			continue
		}
		break
	}

	// Fallback if an unknown solution prism wasn't already surfaced
	for i := 0; i < total; i++ {
		if solution[i] && playerMarks[i] != MarkPrism {
			return i, HintDeductionForced
		}
	}
	return -1, HintNone
}
