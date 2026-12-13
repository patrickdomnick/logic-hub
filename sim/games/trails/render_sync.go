package trails

import "logic-hub/sim/core"

// syncBuffers packs all public Trails state into flat float32 buffers.
// Zero heap allocations, zero solver/solution spoilers on resting boards.
func (e *Engine) syncBuffers() {
	solar := core.ComputeSolarState(e.SolarHour)
	n := e.GridN
	totalCells := n * n
	vTotal := vertCountFor(n)
	eTotal := edgeCountFor(n)

	// --- 1. Header (32 floats = 8 x vec4) ---
	e.Scene[0] = e.ElapsedSec
	e.Scene[1] = float32(n)
	e.Scene[2] = e.CellSize
	e.Scene[3] = e.BoardOffZ

	e.Scene[4] = float32(e.HintEdge)
	e.Scene[5] = e.HintPulseTimer
	e.Scene[6] = float32(e.Phase)
	e.Scene[7] = float32(e.ThemeIdx)

	e.Scene[8] = e.VictoryT
	e.Scene[9] = e.VictoryT * 5.2
	e.Scene[10] = e.BoardHalfW
	e.Scene[11] = e.BoardHalfH

	e.Scene[12] = solar.DirX
	e.Scene[13] = solar.DirY
	e.Scene[14] = solar.DirZ
	e.Scene[15] = solar.Intensity

	e.Scene[16] = solar.Warmth
	e.Scene[17] = solar.Twilight
	e.Scene[18] = float32(e.HoveredEdge)
	if e.DragActive {
		e.Scene[19] = 1
	} else {
		e.Scene[19] = 0
	}

	e.Scene[20] = float32(e.SelectedEdge)
	if e.AutoCrossoutDisabled {
		e.Scene[21] = 0
	} else {
		e.Scene[21] = 1
	}
	if e.ProgressTotal > 0 {
		e.Scene[22] = float32(e.ProgressDone) / float32(e.ProgressTotal)
	} else {
		e.Scene[22] = 0
	}
	e.Scene[23] = float32(e.HintAction)

	e.Scene[24] = float32(e.HoveredCell)
	e.Scene[25] = float32(e.AlertKind)
	e.Scene[26] = e.AlertTimer
	for k := 27; k < SceneHeaderFloats; k++ {
		e.Scene[k] = 0
	}

	// --- 2. Palette (24 floats) ---
	pal := core.ThemePalettes[e.ThemeIdx%core.NumThemes]
	for c := 0; c < core.NumPaletteColors; c++ {
		off := ScenePaletteBase + c*4
		e.Scene[off+0] = pal[c][0]
		e.Scene[off+1] = pal[c][1]
		e.Scene[off+2] = pal[c][2]
		e.Scene[off+3] = pal[c][3]
	}

	// --- 3. Cells (MaxCells * 4 = 144 floats) + NodeTelemetry (MaxCells * 8) ---
	for i := 0; i < MaxCells; i++ {
		off := SceneCellsOffset + i*4
		toff := i * 8
		if i >= totalCells {
			for k := 0; k < 4; k++ {
				e.Scene[off+k] = 0
			}
			for k := 0; k < 8; k++ {
				e.NodeTelemetry[toff+k] = 0
			}
			continue
		}
		cl := e.Cells[i]
		flags := 0
		if cl.Clue > 0 && cl.TrailCount == int(cl.Clue) {
			flags |= CellFlagSatisfied
		}
		if cl.FlashTimer > 0 {
			flags |= CellFlagError
		}
		if e.Phase == core.PhaseComplete && cl.InsideVictory {
			flags |= CellFlagInsideVictory
		}
		flashOut := cl.FlashTimer
		if cl.SatFlashTimer > 0 && cl.FlashTimer <= 0 {
			flags |= CellFlagSatFlash
			flashOut = cl.SatFlashTimer
		}

		e.Scene[off+0] = float32(cl.Clue)
		e.Scene[off+1] = float32(cl.Kind)
		e.Scene[off+2] = float32(flags)
		e.Scene[off+3] = flashOut

		e.NodeTelemetry[toff+0] = float32(cl.Col)
		e.NodeTelemetry[toff+1] = float32(cl.Row)
		e.NodeTelemetry[toff+2] = float32(cl.Clue)
		e.NodeTelemetry[toff+3] = float32(cl.TrailCount)
		e.NodeTelemetry[toff+4] = cl.WorldX
		e.NodeTelemetry[toff+5] = cl.WorldZ
		e.NodeTelemetry[toff+6] = float32(flags)
		e.NodeTelemetry[toff+7] = float32(cl.Kind)
	}

	// --- 4. Verts (MaxVerts * 4 = 196 floats) ---
	for v := 0; v < MaxVerts; v++ {
		off := SceneVertsOffset + v*4
		if v >= vTotal {
			for k := 0; k < 4; k++ {
				e.Scene[off+k] = 0
			}
			continue
		}
		vt := e.Verts[v]
		vflags := 0
		if vt.Kind == VertBeacon && vt.Degree == 2 {
			vflags |= VertFlagBeaconLit
		}
		if vt.FlashTimer > 0 {
			vflags |= VertFlagError
		}
		if e.HoveredEdge >= 0 && (e.Edges[e.HoveredEdge].VertA == v || e.Edges[e.HoveredEdge].VertB == v) {
			vflags |= VertFlagHovered
		}
		e.Scene[off+0] = float32(vt.Kind)
		e.Scene[off+1] = float32(vt.Degree)
		e.Scene[off+2] = float32(vflags)
		e.Scene[off+3] = vt.FlashTimer
	}

	// --- 5. Edges (MaxEdges * 8 = 672 floats) + EdgeTelemetry (MaxEdges * 8) ---
	for i := 0; i < MaxEdges; i++ {
		off := SceneEdgesOffset + i*8
		toff := i * 8
		if i >= eTotal {
			for k := 0; k < 8; k++ {
				e.Scene[off+k] = 0
				e.EdgeTelemetry[toff+k] = 0
			}
			continue
		}
		ed := e.Edges[i]
		eflags := 0
		if ed.AutoCross {
			eflags |= EdgeFlagAutoCross
		}
		if i == e.HoveredEdge || (e.DragActive && e.DragTracing && i == e.DragLastEdge) {
			eflags |= EdgeFlagHovered
		}
		if ed.FlashTimer > 0 && i != e.HintEdge {
			eflags |= EdgeFlagError
		}
		if i == e.HintEdge {
			if e.HintAction == HintAddTrail {
				eflags |= EdgeFlagHintAdd
			} else if e.HintAction == HintRemoveTrail {
				eflags |= EdgeFlagHintRemove
			}
		}
		if e.Phase == core.PhaseComplete && ed.OnVictory {
			eflags |= EdgeFlagVictoryLoop
		}

		isVert := float32(0)
		if ed.IsVertical {
			isVert = 1
		}

		e.Scene[off+0] = float32(ed.Kind)
		e.Scene[off+1] = float32(ed.State)
		e.Scene[off+2] = isVert
		e.Scene[off+3] = ed.LoopOrder
		e.Scene[off+4] = float32(eflags)
		e.Scene[off+5] = ed.AnimProg
		e.Scene[off+6] = ed.FlashTimer
		e.Scene[off+7] = ed.LiftY

		e.EdgeTelemetry[toff+0] = float32(ed.VertA)
		e.EdgeTelemetry[toff+1] = float32(ed.VertB)
		e.EdgeTelemetry[toff+2] = float32(ed.State)
		e.EdgeTelemetry[toff+3] = isVert
		e.EdgeTelemetry[toff+4] = ed.MidX
		e.EdgeTelemetry[toff+5] = ed.MidZ
		e.EdgeTelemetry[toff+6] = float32(ed.Kind)
		e.EdgeTelemetry[toff+7] = float32(eflags)
	}

	// --- 6. Public PropTelemetry (BlockedSquares=1, BlockedBorders=2, CornerBeacons=3) ---
	maxProps := MaxCells + MaxEdges + MaxVerts
	for i := 0; i < maxProps; i++ {
		toff := i * 8
		for k := 0; k < 8; k++ {
			e.PropTelemetry[toff+k] = 0
		}
	}
	propIdx := 0
	for i := 0; i < totalCells && propIdx < maxProps; i++ {
		if e.Cells[i].Kind == CellBlockedSquare {
			toff := propIdx * 8
			propIdx++
			e.PropTelemetry[toff+0] = float32(e.Cells[i].Col)
			e.PropTelemetry[toff+1] = float32(e.Cells[i].Row)
			e.PropTelemetry[toff+2] = 1
			e.PropTelemetry[toff+3] = float32(i)
			e.PropTelemetry[toff+4] = e.Cells[i].WorldX
			e.PropTelemetry[toff+5] = e.Cells[i].WorldZ
		}
	}
	for i := 0; i < eTotal && propIdx < maxProps; i++ {
		if e.Edges[i].Kind == EdgeBlockedBorder {
			toff := propIdx * 8
			propIdx++
			e.PropTelemetry[toff+0] = float32(e.Edges[i].VertA)
			e.PropTelemetry[toff+1] = float32(e.Edges[i].VertB)
			e.PropTelemetry[toff+2] = 2
			e.PropTelemetry[toff+3] = float32(i)
			e.PropTelemetry[toff+4] = e.Edges[i].MidX
			e.PropTelemetry[toff+5] = e.Edges[i].MidZ
		}
	}
	for v := 0; v < vTotal && propIdx < maxProps; v++ {
		if e.Verts[v].Kind == VertBeacon {
			toff := propIdx * 8
			propIdx++
			e.PropTelemetry[toff+0] = float32(e.Verts[v].Col)
			e.PropTelemetry[toff+1] = float32(e.Verts[v].Row)
			e.PropTelemetry[toff+2] = 3
			e.PropTelemetry[toff+3] = float32(v)
			e.PropTelemetry[toff+4] = e.Verts[v].WorldX
			e.PropTelemetry[toff+5] = e.Verts[v].WorldZ
		}
	}

	// --- 7. Universal State Snapshot (32 floats) ---
	e.State[core.StPhase] = float32(e.Phase)
	e.State[core.StMode] = float32(e.Mode)
	e.State[core.StLevelIndex] = float32(e.LevelIndex)
	e.State[core.StGridCols] = float32(n)
	e.State[core.StGridRows] = float32(n)
	e.State[core.StProgressDone] = float32(e.ProgressDone)
	e.State[core.StProgressTotal] = float32(e.ProgressTotal)
	e.State[core.StUndoCount] = float32(e.UndoCount)
	e.State[core.StHintCount] = float32(e.HintCount)
	e.State[core.StThemeIdx] = float32(e.ThemeIdx)
	e.State[core.StSolarHour] = e.SolarHour
	if e.Settled {
		e.State[core.StIsSettled] = 1
	} else {
		e.State[core.StIsSettled] = 0
	}
	e.State[core.StShockProgress] = e.VictoryT
	e.State[core.StSeedLo] = float32(e.Seed & 0xffff)
	e.State[core.StSeedHi] = float32((e.Seed >> 16) & 0xffff)
	e.State[core.StMechMask] = float32(e.MechMask)

	e.State[core.StAudioPrimarySeq] = float32(e.PrimaryEvents)
	e.State[core.StAudioSecondarySeq] = float32(e.SecondaryEvents)
	e.State[core.StAudioRemoveSeq] = float32(e.RemoveEvents)
	e.State[core.StAudioSatisfySeq] = float32(e.SatisfyEvents)
	e.State[core.StAudioBlockedSeq] = float32(e.BlockedEvents)
	e.State[core.StAudioUndoSeq] = float32(e.UndoEvents)
	e.State[core.StAudioHintSeq] = float32(e.HintEvents)
	e.State[core.StAudioVictorySeq] = float32(e.CompleteEvents)

	e.State[StSelectedEdge] = float32(e.SelectedEdge)
	e.State[StHoveredCell] = float32(e.HoveredCell)
	e.State[StHoveredEdge] = float32(e.HoveredEdge)
	e.State[StHintEdge] = float32(e.HintEdge)
	e.State[StHintAction] = float32(e.HintAction)
	e.State[StAlertKind] = float32(e.AlertKind)
	e.State[StActiveMarks] = float32(e.ActiveMarks)
	if e.AutoCrossoutDisabled {
		e.State[StAutoCrossout] = 0
	} else {
		e.State[StAutoCrossout] = 1
	}
}
