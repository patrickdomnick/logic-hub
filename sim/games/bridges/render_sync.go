package bridges

import (
	"math"

	"logic-hub/sim/core"
)

// syncBuffers packs all Bridges state into flat linear-memory float32 buffers.
// Zero heap allocations, zero solver/solution spoilers on resting tiles.
func (e *Engine) syncBuffers() {
	solar := core.ComputeSolarState(e.SolarHour)

	// --- 1. Header (32 floats = 8 x vec4) ---
	e.Scene[0] = e.ElapsedSec
	e.Scene[1] = float32(e.GridCols)
	e.Scene[2] = float32(e.GridRows)
	e.Scene[3] = e.CellSize

	e.Scene[4] = float32(e.HintEdge)
	e.Scene[5] = e.BoardOffZ
	e.Scene[6] = float32(e.NodeCount)
	e.Scene[7] = float32(e.EdgeCount)

	e.Scene[8] = float32(e.SelectedNode)
	e.Scene[9] = float32(e.Phase)
	e.Scene[10] = float32(e.ThemeIdx)
	e.Scene[11] = e.VictoryT

	e.Scene[12] = solar.DirX
	e.Scene[13] = solar.DirY
	e.Scene[14] = solar.DirZ
	e.Scene[15] = solar.Intensity

	e.Scene[16] = solar.Warmth
	e.Scene[17] = solar.Twilight
	e.Scene[18] = e.VictoryT * 4.8
	e.Scene[19] = float32(e.PropCount)

	if e.DragActive && e.DragFromNode >= 0 {
		e.Scene[20] = 1.0
		e.Scene[21] = e.Nodes[e.DragFromNode].WorldX
		e.Scene[22] = e.Nodes[e.DragFromNode].WorldZ
		if e.DragTargetIdx >= 0 {
			e.Scene[23] = e.Nodes[e.DragTargetIdx].WorldX
			e.Scene[24] = e.Nodes[e.DragTargetIdx].WorldZ
		} else {
			e.Scene[23] = e.DragWorldX
			e.Scene[24] = e.DragWorldZ
		}
	} else {
		e.Scene[20] = 0
		e.Scene[21] = 0
		e.Scene[22] = 0
		e.Scene[23] = 0
		e.Scene[24] = 0
	}
	if e.DragValid {
		e.Scene[25] = 1.0
	} else {
		e.Scene[25] = 0.0
	}
	e.Scene[26] = float32(e.DragTargetIdx)
	if e.NodeCount > 0 {
		e.Scene[27] = float32(e.SatisfiedCount) / float32(e.NodeCount)
	} else {
		e.Scene[27] = 0
	}

	e.Scene[28] = e.BoardHalfW
	e.Scene[29] = e.BoardHalfH
	e.Scene[30] = float32(e.HoveredNode)
	e.Scene[31] = float32(e.HoveredEdge)

	// --- 2. Unified Theme Palette (24 floats = 6 x vec4) ---
	pal := core.ThemePalettes[e.ThemeIdx%core.NumThemes]
	for c := 0; c < core.NumPaletteColors; c++ {
		off := SceneHeaderFloats + c*4
		e.Scene[off+0] = pal[c][0]
		e.Scene[off+1] = pal[c][1]
		e.Scene[off+2] = pal[c][2]
		e.Scene[off+3] = pal[c][3]
	}

	// --- 3. Nodes (MaxNodes * 8) ---
	plateRadius := e.CellSize * 0.415
	for i := 0; i < MaxNodes; i++ {
		off := SceneNodesOffset + i*8
		toff := i * 8
		if i >= e.NodeCount {
			for k := 0; k < 8; k++ {
				e.Scene[off+k] = 0
				e.NodeTelemetry[toff+k] = 0
			}
			continue
		}
		nd := e.Nodes[i]
		flags := 0
		if i == e.SelectedNode {
			flags |= NodeFlagSelected
		}
		if e.nodeSatisfied(i) {
			flags |= NodeFlagSatisfied
		}
		if nd.Isolated {
			flags |= NodeFlagIsolated
		}
		if nd.ErrorTimer > 0 {
			flags |= NodeFlagError
		}
		if i == e.HoveredNode {
			flags |= NodeFlagHovered
		}
		if e.SelectedNode >= 0 && e.SelectedNode != i {
			if ei := e.FindEdge(e.SelectedNode, i); ei >= 0 {
				flags |= NodeFlagValidNeighbor
			}
		}

		lift := float32(0.0)
		if i == e.SelectedNode {
			lift = 0.025
		} else if i == e.HoveredNode {
			lift = 0.014
		} else if nd.PulseTimer > 0 {
			lift = 0.022 * float32(math.Sin(float64(nd.PulseTimer*12.0)))
			if lift < 0 {
				lift = 0
			}
		}

		shakeX := float32(0.0)
		if nd.ErrorTimer > 0 {
			shakeX = 0.028 * nd.ErrorTimer * float32(math.Sin(float64(nd.ErrorTimer*55.0)))
		}

		e.Scene[off+0] = nd.WorldX + shakeX
		e.Scene[off+1] = lift
		e.Scene[off+2] = nd.WorldZ
		e.Scene[off+3] = plateRadius
		e.Scene[off+4] = float32(nd.Target)
		e.Scene[off+5] = float32(nd.Connected)
		e.Scene[off+6] = float32(flags)
		if nd.ErrorTimer > 0 {
			e.Scene[off+7] = nd.ErrorTimer
		} else {
			e.Scene[off+7] = nd.PulseTimer
		}

		e.NodeTelemetry[toff+0] = float32(nd.Col)
		e.NodeTelemetry[toff+1] = float32(nd.Row)
		e.NodeTelemetry[toff+2] = float32(nd.Target)
		e.NodeTelemetry[toff+3] = float32(nd.Connected)
		e.NodeTelemetry[toff+4] = nd.WorldX
		e.NodeTelemetry[toff+5] = nd.WorldZ
		e.NodeTelemetry[toff+6] = float32(flags)
		e.NodeTelemetry[toff+7] = lift
	}

	// --- 4. Edges (MaxEdges * 8) ---
	for i := 0; i < MaxEdges; i++ {
		off := SceneEdgesOffset + i*8
		toff := i * 8
		if i >= e.EdgeCount {
			for k := 0; k < 8; k++ {
				e.Scene[off+k] = 0
				e.EdgeTelemetry[toff+k] = 0
			}
			continue
		}
		ed := e.Edges[i]
		na, nb := e.Nodes[ed.A], e.Nodes[ed.B]
		eflags := 0
		if i == e.HoveredEdge {
			eflags |= EdgeFlagHovered
		}
		if ed.HasOverpass {
			eflags |= EdgeFlagOverpass
		}
		if e.HintEdge == i {
			if e.HintAction == HintAdd {
				eflags |= EdgeFlagHintAdd
			} else if e.HintAction == HintRemove {
				eflags |= EdgeFlagHintRemove
			}
		}

		e.Scene[off+0] = na.WorldX
		e.Scene[off+1] = na.WorldZ
		e.Scene[off+2] = nb.WorldX
		e.Scene[off+3] = nb.WorldZ
		e.Scene[off+4] = float32(ed.Count)
		e.Scene[off+5] = ed.AnimProgress
		if e.HintEdge == i {
			e.Scene[off+6] = e.HintPulseTimer
		} else {
			e.Scene[off+6] = ed.FlashTimer
		}
		e.Scene[off+7] = float32(eflags)

		e.EdgeTelemetry[toff+0] = float32(ed.A)
		e.EdgeTelemetry[toff+1] = float32(ed.B)
		e.EdgeTelemetry[toff+2] = float32(ed.Count)
		if ed.IsHorizontal {
			e.EdgeTelemetry[toff+3] = 0
		} else {
			e.EdgeTelemetry[toff+3] = 1
		}
		e.EdgeTelemetry[toff+4] = (na.WorldX + nb.WorldX) * 0.5
		e.EdgeTelemetry[toff+5] = (na.WorldZ + nb.WorldZ) * 0.5
		if ed.HasOverpass {
			e.EdgeTelemetry[toff+6] = 1
		} else {
			e.EdgeTelemetry[toff+6] = 0
		}
		e.EdgeTelemetry[toff+7] = float32(eflags)
	}

	// --- 5. Props: Roadblocks & Overpasses (MaxProps * 8) ---
	for i := 0; i < MaxProps; i++ {
		off := ScenePropsOffset + i*8
		toff := i * 8
		if i >= e.PropCount {
			for k := 0; k < 8; k++ {
				e.Scene[off+k] = 0
				e.PropTelemetry[toff+k] = 0
			}
			continue
		}
		pr := e.Props[i]
		pflags := 0
		if pr.HasH {
			pflags |= 1
		}
		if pr.HasV {
			pflags |= 2
		}
		e.Scene[off+0] = pr.WorldX
		e.Scene[off+1] = 0.0
		e.Scene[off+2] = pr.WorldZ
		e.Scene[off+3] = e.CellSize
		e.Scene[off+4] = float32(pr.Kind)
		e.Scene[off+5] = float32(pflags)
		e.Scene[off+6] = 0
		e.Scene[off+7] = pr.Seed

		e.PropTelemetry[toff+0] = float32(pr.Col)
		e.PropTelemetry[toff+1] = float32(pr.Row)
		e.PropTelemetry[toff+2] = float32(pr.Kind)
		e.PropTelemetry[toff+3] = float32(pflags)
		e.PropTelemetry[toff+4] = pr.WorldX
		e.PropTelemetry[toff+5] = pr.WorldZ
		e.PropTelemetry[toff+6] = 0
		e.PropTelemetry[toff+7] = float32(i)
	}

	// --- 6. Universal State Snapshot (32 floats) ---
	e.State[core.StPhase] = float32(e.Phase)
	e.State[core.StMode] = float32(e.Mode)
	e.State[core.StLevelIndex] = float32(e.LevelIndex)
	e.State[core.StGridCols] = float32(e.GridCols)
	e.State[core.StGridRows] = float32(e.GridRows)
	e.State[core.StProgressDone] = float32(e.SatisfiedCount)
	e.State[core.StProgressTotal] = float32(e.NodeCount)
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

	e.State[StSelectedNode] = float32(e.SelectedNode)
	e.State[StHoveredNode] = float32(e.HoveredNode)
	e.State[StHoveredEdge] = float32(e.HoveredEdge)
	e.State[StHintEdge] = float32(e.HintEdge)
	e.State[StHintAction] = float32(e.HintAction)
	e.State[StAlertKind] = float32(e.AlertKind)
	e.State[StActiveEdges] = float32(e.ActiveEdges)
	e.State[StComponents] = float32(e.ComponentCount)
}
