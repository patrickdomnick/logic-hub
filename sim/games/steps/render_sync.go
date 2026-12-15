package steps

import "logic-hub/sim/core"

// syncBuffers packs strictly spoiler-free visual state into flat float32 arrays for WebGPU and telemetry.
func (e *Engine) syncBuffers() {
	solar := core.ComputeSolarState(e.SolarHour)

	// 1. Universal State header [0..23] + Steps slots [24..31]
	e.State[core.StPhase] = float32(e.Phase)
	e.State[core.StMode] = float32(e.Mode)
	e.State[core.StLevelIndex] = float32(e.LevelIndex)
	e.State[core.StGridCols] = float32(e.Cols)
	e.State[core.StGridRows] = float32(e.Rows)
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
	e.State[core.StShockProgress] = e.ShockProgress
	e.State[core.StSeedLo] = float32(e.Seed & 0xFFFF)
	e.State[core.StSeedHi] = float32((e.Seed >> 16) & 0xFFFF)
	e.State[core.StMechMask] = float32(e.MechMask)

	e.State[core.StAudioPrimarySeq] = float32(e.AudioPrimarySeq)
	e.State[core.StAudioSecondarySeq] = float32(e.AudioSecondarySeq)
	e.State[core.StAudioRemoveSeq] = float32(e.AudioRemoveSeq)
	e.State[core.StAudioSatisfySeq] = float32(e.AudioSatisfySeq)
	e.State[core.StAudioBlockedSeq] = float32(e.AudioBlockedSeq)
	e.State[core.StAudioUndoSeq] = float32(e.AudioUndoSeq)
	e.State[core.StAudioHintSeq] = float32(e.AudioHintSeq)
	e.State[core.StAudioVictorySeq] = float32(e.AudioVictorySeq)

	e.State[StSelectedCell] = float32(e.SelectedCell)
	e.State[StHoveredCell] = float32(e.HoveredCell)
	e.State[StHoveredEdge] = float32(e.HoveredEdge)
	e.State[StHintEdge] = float32(e.HintEdge)
	e.State[StHintAction] = float32(e.HintAct)
	e.State[StAlertKind] = float32(e.AlertKind)
	e.State[StActiveLinks] = float32(e.ActiveLinks)
	if e.AutoCrossoutDisabled {
		e.State[StAutoCrossout] = 0
	} else {
		e.State[StAutoCrossout] = 1
	}

	// 2. Scene Header [0..31] (8 vec4<f32>)
	// hdr0
	e.Scene[0] = float32(e.Cols)
	e.Scene[1] = float32(e.Rows)
	e.Scene[2] = e.CellSize
	e.Scene[3] = e.BoardOriginX
	// hdr1
	e.Scene[4] = e.BoardOriginZ
	e.Scene[5] = float32(e.ExitCell)
	e.Scene[6] = float32(e.ExitDir)
	e.Scene[7] = float32(e.ShownStartCell)
	// hdr2
	e.Scene[8] = solar.DirX
	e.Scene[9] = solar.DirY
	e.Scene[10] = solar.DirZ
	e.Scene[11] = solar.Intensity
	// hdr3
	e.Scene[12] = solar.Warmth
	e.Scene[13] = solar.Twilight
	e.Scene[14] = e.ShockProgress
	e.Scene[15] = float32(e.Phase)
	// hdr4: dragActive, dragOriginRem (-1=none, -2=err, 0..7=rem), dragOriginCell (-1=none), hoveredCell
	if e.DragActive {
		e.Scene[16] = 1
	} else {
		e.Scene[16] = 0
	}
	e.Scene[17] = float32(e.DragOriginRem)
	e.Scene[18] = float32(e.DragOriginCell)
	e.Scene[19] = float32(e.HoveredCell)
	// hdr5
	e.Scene[20] = float32(e.DragLastCell)
	e.Scene[21] = float32(e.HoveredEdge)
	e.Scene[22] = float32(e.HintEdge)
	e.Scene[23] = float32(e.HintAct)
	// hdr6
	e.Scene[24] = e.BoardHalfW
	e.Scene[25] = e.BoardHalfH
	e.Scene[26] = float32(e.WalkableCount)
	e.Scene[27] = float32(e.ActiveLinks)
	// hdr7
	var hintPulse float32
	if e.HintPulseTimer > 0 {
		hintPulse = e.HintPulseTimer / 4.2
	}
	e.Scene[28] = hintPulse
	e.Scene[29] = e.VictoryTimer
	e.Scene[30] = float32(e.ThemeIdx)
	e.Scene[31] = float32(((e.LastStepTarget & 0xF) << 4) | (e.LastStepNum & 0xF))

	// 3. Theme Palette [32..55]
	palIdx := e.ThemeIdx
	if palIdx < 0 || palIdx >= len(core.ThemePalettes) {
		palIdx = 0
	}
	pal := core.ThemePalettes[palIdx]
	for i := 0; i < core.NumPaletteColors; i++ {
		off := ScenePaletteBase + i*4
		e.Scene[off+0] = pal[i][0]
		e.Scene[off+1] = pal[i][1]
		e.Scene[off+2] = pal[i][2]
		e.Scene[off+3] = 1.0
	}

	// 4. Cells [56..447] (MaxCells * 8) + NodeTelemetry
	for i := 0; i < MaxCells; i++ {
		sOff := SceneCellsOffset + i*8
		nOff := i * 8
		if i >= e.CellCount {
			for k := 0; k < 8; k++ {
				e.Scene[sOff+k] = 0
				e.NodeTelemetry[nOff+k] = 0
			}
			continue
		}
		c := &e.Cells[i]
		flags := 0
		if e.ShownStartCell >= 0 && i == e.ShownStartCell {
			flags |= CellFlagStart
		}
		if i == e.ExitCell {
			flags |= CellFlagExit
		}
		if c.Satisfied {
			flags |= CellFlagSatisfied
		}
		if c.ErrorFlag {
			flags |= CellFlagError
		}
		if c.Visited {
			flags |= CellFlagVisited
		}
		if i == e.HoveredCell {
			flags |= CellFlagHovered
		}
		if e.DragActive && i == e.DragLastCell {
			flags |= CellFlagDragTip
		}
		if e.Phase == core.PhaseComplete && isWalkableKind(c.Kind) {
			flags |= CellFlagVictory
		}

		clueOrDir := float32(c.ChevronDir)
		stepOrDrawn := float32(c.StepIndex)
		// Safe tagged encoding (>= 100) so stale 0..1 PathOrder floats never create false badges!
		var badgeOrOrder float32
		if c.Kind == CellNumber {
			clueOrDir = float32(c.Clue)
			stepOrDrawn = float32(c.DrawnSteps)
			badgeOrOrder = c.PathOrder
		} else if c.TipBadge > 0 {
			badgeOrOrder = float32(100 + c.TipBadge) // 101..107=rem, 110=0 ready, 111=! dead end
		} else if c.TipBadge < 0 {
			badgeOrOrder = float32(200 - c.TipBadge) // 201..207=steps back from Exit
		}

		// CellItem.a
		e.Scene[sOff+0] = float32(c.Kind)
		e.Scene[sOff+1] = clueOrDir
		e.Scene[sOff+2] = float32(flags)
		e.Scene[sOff+3] = c.SatFlashTimer
		// CellItem.b
		e.Scene[sOff+4] = stepOrDrawn
		e.Scene[sOff+5] = float32(c.Degree)
		e.Scene[sOff+6] = badgeOrOrder
		e.Scene[sOff+7] = c.AnimPop

		// NodeTelemetry: col, row, targetClue, matchedSteps, wx, wz, flags, cellKind
		e.NodeTelemetry[nOff+0] = float32(c.Col)
		e.NodeTelemetry[nOff+1] = float32(c.Row)
		e.NodeTelemetry[nOff+2] = float32(c.Clue)
		e.NodeTelemetry[nOff+3] = float32(c.MatchedSteps)
		e.NodeTelemetry[nOff+4] = c.WorldX
		e.NodeTelemetry[nOff+5] = c.WorldZ
		e.NodeTelemetry[nOff+6] = float32(flags)
		e.NodeTelemetry[nOff+7] = float32(c.Kind)
	}

	// 5. Edges [448..1119] (MaxEdges * 8) + EdgeTelemetry
	for ei := 0; ei < MaxEdges; ei++ {
		sOff := SceneEdgesOffset + ei*8
		eOff := ei * 8
		if ei >= e.EdgeCount {
			for k := 0; k < 8; k++ {
				e.Scene[sOff+k] = 0
				e.EdgeTelemetry[eOff+k] = 0
			}
			continue
		}
		ed := &e.Edges[ei]
		flags := 0
		if ed.AutoCross {
			flags |= EdgeFlagAutoCross
		}
		if ei == e.HoveredEdge {
			flags |= EdgeFlagHovered
		}
		if ed.ErrorFlag {
			flags |= EdgeFlagError
		}
		if ei == e.HintEdge && e.HintPulseTimer > 0 {
			if e.HintAct == HintAddLink {
				flags |= EdgeFlagHintAdd
			} else if e.HintAct == HintRemoveLink {
				flags |= EdgeFlagHintRem
			}
		}
		if ed.Satisfied {
			flags |= EdgeFlagSatisfied
		}
		if ed.OnVictory {
			flags |= EdgeFlagVictory
		}

		// EdgeItem.a
		e.Scene[sOff+0] = float32(ed.Kind)
		e.Scene[sOff+1] = float32(ed.State)
		e.Scene[sOff+2] = float32(flags)
		e.Scene[sOff+3] = ed.AnimProg
		// EdgeItem.b
		e.Scene[sOff+4] = ed.FlowCode
		e.Scene[sOff+5] = ed.FlashTimer
		e.Scene[sOff+6] = ed.MidX
		e.Scene[sOff+7] = ed.MidZ

		// EdgeTelemetry: cellA, cellB, stateOrBlocked, isVertical, midX, midZ, kind, flags
		e.EdgeTelemetry[eOff+0] = float32(ed.CellA)
		e.EdgeTelemetry[eOff+1] = float32(ed.CellB)
		if ed.Kind != EdgeOpen {
			e.EdgeTelemetry[eOff+2] = -1
		} else {
			e.EdgeTelemetry[eOff+2] = float32(ed.State)
		}
		if ed.IsVertical {
			e.EdgeTelemetry[eOff+3] = 1
		} else {
			e.EdgeTelemetry[eOff+3] = 0
		}
		e.EdgeTelemetry[eOff+4] = ed.MidX
		e.EdgeTelemetry[eOff+5] = ed.MidZ
		e.EdgeTelemetry[eOff+6] = float32(ed.Kind)
		e.EdgeTelemetry[eOff+7] = float32(flags)
	}

	// 6. PropTelemetry: Block(1), Wall(2), Chevron(3), Exit(4), Start(5)
	for i := 0; i < PropTelemetryFloats; i++ {
		e.PropTelemetry[i] = 0
	}
	pIdx := 0
	maxProps := PropTelemetryFloats / 8
	for i := 0; i < e.CellCount && pIdx < maxProps; i++ {
		c := &e.Cells[i]
		kind := 0
		pflag := 0
		if c.Kind == CellBlock {
			kind = 1
		} else if c.Kind == CellEmpty && c.ChevronDir != DirNone {
			kind = 3
			pflag = c.ChevronDir
		} else if i == e.ExitCell {
			kind = 4
			pflag = e.ExitDir
		} else if e.ShownStartCell >= 0 && i == e.ShownStartCell {
			kind = 5
		}
		if kind > 0 {
			off := pIdx * 8
			e.PropTelemetry[off+0] = float32(c.Col)
			e.PropTelemetry[off+1] = float32(c.Row)
			e.PropTelemetry[off+2] = float32(kind)
			e.PropTelemetry[off+3] = float32(pflag)
			e.PropTelemetry[off+4] = c.WorldX
			e.PropTelemetry[off+5] = c.WorldZ
			pIdx++
		}
	}
	for ei := 0; ei < e.EdgeCount && pIdx < maxProps; ei++ {
		ed := &e.Edges[ei]
		if ed.Kind == EdgeWall {
			off := pIdx * 8
			e.PropTelemetry[off+0] = float32(e.Cells[ed.CellA].Col)
			e.PropTelemetry[off+1] = float32(e.Cells[ed.CellA].Row)
			e.PropTelemetry[off+2] = 2
			if ed.IsVertical {
				e.PropTelemetry[off+3] = 1
			}
			e.PropTelemetry[off+4] = ed.MidX
			e.PropTelemetry[off+5] = ed.MidZ
			pIdx++
		}
	}
}
