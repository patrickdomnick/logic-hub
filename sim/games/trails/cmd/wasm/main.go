package main

import (
	"unsafe"

	"logic-hub/sim/core"
	"logic-hub/sim/games/trails"
)

var eng trails.Engine

func boolToI32(v bool) int32 {
	if v {
		return 1
	}
	return 0
}

//go:wasmexport sim_reset
func simReset() {
	eng.Reset()
}

//go:wasmexport sim_load_level
func simLoadLevel(idx int32) {
	eng.LoadLevel(int(idx))
}

//go:wasmexport sim_load_daily
func simLoadDaily(dateKey uint32) {
	eng.LoadDaily(dateKey)
}

//go:wasmexport sim_restart
func simRestart() {
	eng.RestartLevel()
}

//go:wasmexport sim_step
func simStep(dt float32) {
	eng.Step(dt)
}

//go:wasmexport sim_set_time_of_day
func simSetTimeOfDay(hours float32) {
	eng.SetTimeOfDayHours(hours)
}

//go:wasmexport sim_set_theme
func simSetTheme(idx int32) {
	eng.SetTheme(int(idx))
}

//go:wasmexport sim_set_option
func simSetOption(key, val int32) {
	eng.SetOption(int(key), int(val))
}

//go:wasmexport sim_undo
func simUndo() int32 {
	return boolToI32(eng.Undo())
}

//go:wasmexport sim_hint
func simHint() int32 {
	return int32(eng.ComputeHint())
}

//go:wasmexport sim_tap_world
func simTapWorld(wx, wz float32) int32 {
	return boolToI32(eng.TapWorld(wx, wz))
}

//go:wasmexport sim_right_click_world
func simRightClickWorld(wx, wz float32) int32 {
	return boolToI32(eng.RightClickWorld(wx, wz))
}

//go:wasmexport sim_hover_world
func simHoverWorld(wx, wz float32) int32 {
	interactive, _ := eng.HoverWorld(wx, wz)
	return int32(interactive)
}

//go:wasmexport sim_begin_drag
func simBeginDrag(wx, wz float32) int32 {
	return int32(eng.BeginDrag(wx, wz))
}

//go:wasmexport sim_hold_drag
func simHoldDrag() int32 {
	return boolToI32(eng.HoldDrag())
}

//go:wasmexport sim_update_drag
func simUpdateDrag(wx, wz float32) int32 {
	return int32(eng.UpdateDrag(wx, wz))
}

//go:wasmexport sim_end_drag
func simEndDrag(wx, wz float32) int32 {
	return boolToI32(eng.EndDrag(wx, wz))
}

//go:wasmexport sim_tap_node
func simTapNode(idx int32) int32 {
	return boolToI32(eng.ToggleEdgeTrail(int(idx)))
}

//go:wasmexport sim_cycle_edge
func simCycleEdge(idx int32) int32 {
	return boolToI32(eng.ToggleEdgeTrail(int(idx)))
}

//go:wasmexport sim_cycle_edge_by_nodes
func simCycleEdgeByNodes(a, b int32) int32 {
	return boolToI32(eng.CycleEdgeByVerts(int(a), int(b)))
}

//go:wasmexport sim_restore_edge
func simRestoreEdge(idx, count int32) {
	eng.RestoreEdge(int(idx), int(count))
}

//go:wasmexport sim_finish_restore
func simFinishRestore(hintCount int32) {
	eng.FinishRestore(int(hintCount))
}

//go:wasmexport sim_node_count
func simNodeCount() int32 {
	return int32(eng.GridN * eng.GridN)
}

//go:wasmexport sim_save_len
func simSaveLen() int32 {
	return int32(2 * eng.GridN * (eng.GridN + 1))
}

//go:wasmexport sim_save_get
func simSaveGet(idx int32) int32 {
	i := int(idx)
	eTotal := 2 * eng.GridN * (eng.GridN + 1)
	if i < 0 || i >= eTotal {
		return 0
	}
	return int32(eng.Edges[i].State)
}

//go:wasmexport sim_scene_ptr
func simScenePtr() uint32 {
	return uint32(uintptr(unsafe.Pointer(&eng.Scene[0])))
}

//go:wasmexport sim_scene_len
func simSceneLen() uint32 {
	return trails.SceneFloats
}

//go:wasmexport sim_state_ptr
func simStatePtr() uint32 {
	return uint32(uintptr(unsafe.Pointer(&eng.State[0])))
}

//go:wasmexport sim_state_len
func simStateLen() uint32 {
	return core.StateFloats
}

//go:wasmexport sim_nodes_ptr
func simNodesPtr() uint32 {
	return uint32(uintptr(unsafe.Pointer(&eng.NodeTelemetry[0])))
}

//go:wasmexport sim_nodes_len
func simNodesLen() uint32 {
	return trails.NodeTelemetryFloats
}

//go:wasmexport sim_edges_ptr
func simEdgesPtr() uint32 {
	return uint32(uintptr(unsafe.Pointer(&eng.EdgeTelemetry[0])))
}

//go:wasmexport sim_edges_len
func simEdgesLen() uint32 {
	return trails.EdgeTelemetryFloats
}

//go:wasmexport sim_props_ptr
func simPropsPtr() uint32 {
	return uint32(uintptr(unsafe.Pointer(&eng.PropTelemetry[0])))
}

//go:wasmexport sim_props_len
func simPropsLen() uint32 {
	return trails.PropTelemetryFloats
}

func main() {}
