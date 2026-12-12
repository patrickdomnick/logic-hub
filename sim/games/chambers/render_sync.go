package chambers

import "logic-hub/sim/core"

// syncBuffers packs all public Chambers state into flat float32 buffers.
// Zero heap allocations, zero solver/solution spoilers on resting tiles.
func (e *Engine) syncBuffers() {
	solar := core.ComputeSolarState(e.SolarHour)
	n := e.GridN
	total := n * n

	// --- 1. Header (32 floats = 8 x vec4) ---
	e.Scene[0] = e.ElapsedSec
	e.Scene[1] = float32(n)
	e.Scene[2] = e.CellSize
	e.Scene[3] = e.BoardOffZ

	e.Scene[4] = float32(e.HintCell)
	e.Scene[5] = float32(e.RoomCount)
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
	e.Scene[18] = float32(e.HoveredCell)
	if e.DragActive {
		e.Scene[19] = 1
	} else {
		e.Scene[19] = 0
	}

	e.Scene[20] = float32(e.SelectedCell)
	if e.AutoCrossoutDisabled {
		e.Scene[21] = 0
	} else {
		e.Scene[21] = 1
	}
	if n > 0 {
		e.Scene[22] = float32(e.PlacedTotal) / float32(2*n)
	} else {
		e.Scene[22] = 0
	}
	e.Scene[23] = float32(e.HintAction)

	for k := 24; k < SceneHeaderFloats; k++ {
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

	// --- 3. Row & Column placed Prism counts (24 floats = 6 vec4) ---
	for k := 0; k < 24; k++ {
		e.Scene[SceneLinesOffset+k] = 0
	}
	for r := 0; r < n && r < MaxGridDim; r++ {
		rf := e.RowFlash[r] / 0.65
		if rf < 0 {
			rf = 0
		} else if rf > 0.96 {
			rf = 0.96
		}
		e.Scene[SceneLinesOffset+r] = float32(e.RowPlaced[r]) + rf*0.5
	}
	for c := 0; c < n && c < MaxGridDim; c++ {
		cf := e.ColFlash[c] / 0.65
		if cf < 0 {
			cf = 0
		} else if cf > 0.96 {
			cf = 0.96
		}
		e.Scene[SceneLinesOffset+12+c] = float32(e.ColPlaced[c]) + cf*0.5
	}

	// --- 4. Rooms (MaxRooms * 4 = 64 floats) ---
	for rm := 0; rm < MaxRooms; rm++ {
		off := SceneRoomsOffset + rm*4
		if rm >= e.RoomCount {
			e.Scene[off+0] = 0
			e.Scene[off+1] = 0
			e.Scene[off+2] = 0
			e.Scene[off+3] = -1
			continue
		}
		r := e.Rooms[rm]
		rf := e.RoomFlash[rm] / 0.75
		if rf < 0 {
			rf = 0
		} else if rf > 0.96 {
			rf = 0.96
		}
		e.Scene[off+0] = float32(r.Quota)
		e.Scene[off+1] = float32(r.Placed) + rf*0.5
		e.Scene[off+2] = r.TintSeed
		e.Scene[off+3] = float32(r.BadgeCell)
	}

	// --- 5. Flat 100-Cell LUT + Node Telemetry (MaxCells * 8 = 800 floats) ---
	for i := 0; i < MaxCells; i++ {
		off := SceneCellsOffset + i*8
		toff := i * 8
		if i >= total {
			for k := 0; k < 8; k++ {
				e.Scene[off+k] = 0
				e.NodeTelemetry[toff+k] = 0
			}
			continue
		}
		cl := e.Cells[i]
		rm := e.Rooms[cl.RoomID]
		flags := 0
		if cl.AutoCross {
			flags |= CellFlagAutoCross
		}
		if rm.Placed == rm.Quota {
			flags |= CellFlagRoomSatisfied
		}
		if cl.FlashTimer > 0 && i != e.HintCell {
			flags |= CellFlagError
		}
		if i == e.HoveredCell {
			flags |= CellFlagHovered
		}
		if i == e.HintCell {
			if e.HintAction == HintRemoveConflict {
				flags |= CellFlagHintRemove
			} else if e.HintAction != HintNone {
				flags |= CellFlagHintPlace
			}
		}
		if rm.BadgeCell == i {
			flags |= CellFlagBadgeCell
		}

		e.Scene[off+0] = float32(cl.RoomID)
		e.Scene[off+1] = float32(cl.Kind)
		e.Scene[off+2] = float32(cl.Mark)
		e.Scene[off+3] = float32(cl.WallMask)
		e.Scene[off+4] = float32(flags)
		e.Scene[off+5] = cl.AnimProg
		e.Scene[off+6] = cl.FlashTimer
		e.Scene[off+7] = cl.LiftY

		e.NodeTelemetry[toff+0] = float32(cl.Col)
		e.NodeTelemetry[toff+1] = float32(cl.Row)
		e.NodeTelemetry[toff+2] = float32(cl.RoomID)
		e.NodeTelemetry[toff+3] = float32(cl.Mark)
		e.NodeTelemetry[toff+4] = cl.WorldX
		e.NodeTelemetry[toff+5] = cl.WorldZ
		e.NodeTelemetry[toff+6] = float32(flags)
		e.NodeTelemetry[toff+7] = float32(cl.Kind)
	}

	// --- 6. Public Prop Telemetry (Room quotas + Linked Pair specs) ---
	for i := 0; i < (MaxRooms + MaxCells); i++ {
		toff := i * 8
		for k := 0; k < 8; k++ {
			e.PropTelemetry[toff+k] = 0
		}
	}
	propIdx := 0
	for rm := 0; rm < e.RoomCount && propIdx < MaxRooms+MaxCells; rm++ {
		toff := propIdx * 8
		propIdx++
		e.PropTelemetry[toff+0] = float32(rm)
		e.PropTelemetry[toff+1] = float32(e.Rooms[rm].Quota)
		e.PropTelemetry[toff+2] = float32(10 + e.Rooms[rm].Quota) // 11=1-room, 12=2-room, 13=3-room
		e.PropTelemetry[toff+3] = float32(e.Rooms[rm].Placed)
		e.PropTelemetry[toff+4] = float32(e.Rooms[rm].BadgeCell)
		e.PropTelemetry[toff+5] = float32(e.Rooms[rm].Size)
	}
	for pi := 0; pi < e.PairCount && propIdx < MaxRooms+MaxCells; pi++ {
		toff := propIdx * 8
		propIdx++
		pr := e.Pairs[pi]
		e.PropTelemetry[toff+0] = float32(pr.A % n)
		e.PropTelemetry[toff+1] = float32(pr.A / n)
		e.PropTelemetry[toff+2] = float32(pr.Kind) // 3 or 4
		e.PropTelemetry[toff+3] = float32(pr.B)    // partner linear idx
		e.PropTelemetry[toff+4] = float32(pr.A)    // primary linear idx
	}

	// --- 7. Universal State Snapshot (32 floats) ---
	e.State[core.StPhase] = float32(e.Phase)
	e.State[core.StMode] = float32(e.Mode)
	e.State[core.StLevelIndex] = float32(e.LevelIndex)
	e.State[core.StGridCols] = float32(n)
	e.State[core.StGridRows] = float32(n)
	e.State[core.StProgressDone] = float32(e.PlacedTotal)
	e.State[core.StProgressTotal] = float32(2 * n)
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

	e.State[StSelectedCell] = float32(e.SelectedCell)
	e.State[StHoveredCell] = float32(e.HoveredCell)
	e.State[StHoveredRoom] = float32(e.HoveredRoom)
	e.State[StHintCell] = float32(e.HintCell)
	e.State[StHintAction] = float32(e.HintAction)
	e.State[StAlertKind] = float32(e.AlertKind)
	e.State[StActiveMarks] = float32(e.ActiveMarks)
	if e.AutoCrossoutDisabled {
		e.State[StAutoCrossout] = 0
	} else {
		e.State[StAutoCrossout] = 1
	}
}
