import { unprojectScreenToPlane } from './camera';
import type { Soundscape } from './audio/soundscape';
import { saveStore, type AppStore } from './store';
import type { SheetName } from './testBridge';
import type { SimSnapshot, WasmSimulation } from './wasmBridge';

export interface InputHandlersDeps {
  boardStage: HTMLElement;
  canvas: HTMLCanvasElement;
  sound: Soundscape;
  store: AppStore;
  getSim: () => WasmSimulation;
  getActiveGameId: () => string;
  getActiveSheet: () => SheetName;
  toggleMenuSheet: () => void;
  runSimStep: (dt: number) => SimSnapshot;
  persistActiveRun: (snap: SimSnapshot) => void;
  restartCurrent: () => void;
  markDirty: () => void;
}

export function attachGameInputHandlers(deps: InputHandlersDeps): void {
  const { boardStage, canvas, sound, store } = deps;
  let dragPointerId: number | null = null;
  let draggingNode = false;
  let holdTimer: number | null = null;
  let downClientX = 0;
  let downClientY = 0;

  const clearHoldTimer = (): void => {
    if (holdTimer !== null) {
      window.clearTimeout(holdTimer);
      holdTimer = null;
    }
  };

  const pointerToWorld = (clientX: number, clientY: number): { wx: number; wz: number } | null => {
    const rect = canvas.getBoundingClientRect();
    const u = (clientX - rect.left) / Math.max(1, rect.width);
    const v = (clientY - rect.top) / Math.max(1, rect.height);
    const aspect = rect.width / Math.max(1, rect.height);
    return unprojectScreenToPlane(u, v, aspect, 0.04);
  };

  boardStage.addEventListener('pointerdown', (e) => {
    if (deps.getActiveSheet() !== 'none' || e.button === 2) return;
    sound.unlock();
    const hit = pointerToWorld(e.clientX, e.clientY);
    if (!hit) return;

    clearHoldTimer();
    dragPointerId = e.pointerId;
    downClientX = e.clientX;
    downClientY = e.clientY;
    try {
      boardStage.setPointerCapture(e.pointerId);
    } catch {
      // Synthetic pointer events in tests may omit capture
    }

    const nodeIdx = deps.getSim().beginDrag(hit.wx, hit.wz);
    draggingNode = nodeIdx >= 0;
    if (draggingNode) {
      const activeId = deps.getActiveGameId();
      const isHoldGame = activeId === 'chambers' || activeId === 'trails';
      if (isHoldGame) {
        const pid = e.pointerId;
        holdTimer = window.setTimeout(() => {
          holdTimer = null;
          if (dragPointerId === pid && draggingNode && deps.getSim().holdDrag()) {
            const snap = deps.runSimStep(0);
            deps.persistActiveRun(snap);
            deps.markDirty();
          }
        }, 260);
      } else {
        deps.markDirty();
      }
    }
  });

  boardStage.addEventListener('pointermove', (e) => {
    if (deps.getActiveSheet() !== 'none') return;
    const hit = pointerToWorld(e.clientX, e.clientY);
    if (!hit) return;
    const sim = deps.getSim();

    if (dragPointerId === e.pointerId && draggingNode) {
      if (holdTimer !== null && Math.hypot(e.clientX - downClientX, e.clientY - downClientY) >= 7) {
        clearHoldTimer();
      }
      const gameId = deps.getActiveGameId();
      const isHoldGame = gameId === 'chambers' || gameId === 'trails';
      const samples =
        (gameId === 'trails' || gameId === 'steps') && typeof e.getCoalescedEvents === 'function'
          ? e.getCoalescedEvents()
          : [];
      const events = samples.length > 0 ? samples : [e];
      let updated = false;
      const prevBlockedSeq = sim.getSnapshot().audio.blockedSeq;
      for (const sample of events) {
        const sHit = sample === e ? hit : pointerToWorld(sample.clientX, sample.clientY);
        if (sHit && sim.updateDrag(sHit.wx, sHit.wz) >= 0) {
          updated = true;
        }
      }
      const blockedFired = sim.getSnapshot().audio.blockedSeq > prevBlockedSeq;
      if (updated || blockedFired) {
        clearHoldTimer();
        const snap = deps.runSimStep(0);
        if (updated) deps.persistActiveRun(snap);
        deps.markDirty();
      } else if (!isHoldGame) {
        deps.markDirty();
      }
      return;
    }

    if (e.pointerType === 'mouse' && dragPointerId === null) {
      const prev = sim.getSnapshot();
      const interactive = sim.hoverWorld(hit.wx, hit.wz);
      boardStage.style.cursor = interactive ? 'pointer' : 'default';
      const next = sim.getSnapshot();
      if (next.hoveredNode !== prev.hoveredNode || next.hoveredEdge !== prev.hoveredEdge) {
        deps.markDirty();
      }
    }
  });

  const finishPointer = (e: PointerEvent, commit: boolean): void => {
    if (dragPointerId !== e.pointerId) return;
    clearHoldTimer();
    const wasDraggingNode = draggingNode;
    dragPointerId = null;
    draggingNode = false;
    try {
      if (boardStage.hasPointerCapture(e.pointerId)) {
        boardStage.releasePointerCapture(e.pointerId);
      }
    } catch {
      // Ignore synthetic pointer release
    }

    const hit = pointerToWorld(e.clientX, e.clientY);
    const sim = deps.getSim();
    if (!hit || !commit) {
      if (wasDraggingNode) {
        sim.endDrag(hit?.wx ?? -999, hit?.wz ?? -999);
        deps.runSimStep(0);
      }
      deps.markDirty();
      return;
    }
    const changed = wasDraggingNode ? sim.endDrag(hit.wx, hit.wz) : sim.tapWorld(hit.wx, hit.wz);
    const snap = deps.runSimStep(0);
    if (changed) deps.persistActiveRun(snap);
    deps.markDirty();
  };

  boardStage.addEventListener('pointerup', (e) => finishPointer(e, true));
  boardStage.addEventListener('pointercancel', (e) => finishPointer(e, false));

  boardStage.addEventListener('contextmenu', (e) => {
    e.preventDefault();
    if (deps.getActiveSheet() !== 'none') return;
    sound.unlock();
    const hit = pointerToWorld(e.clientX, e.clientY);
    if (!hit) return;
    if (deps.getSim().rightClickWorld(hit.wx, hit.wz)) {
      const snap = deps.runSimStep(0);
      deps.persistActiveRun(snap);
      deps.markDirty();
    }
  });

  window.addEventListener('keydown', (e) => {
    if (e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement || e.target instanceof HTMLSelectElement) {
      return;
    }
    const sim = deps.getSim();
    if (e.key === 'Escape') {
      deps.toggleMenuSheet();
    } else if (e.key === 'm' || e.key === 'M') {
      store.settings.muted = !store.settings.muted;
      sound.setMuted(store.settings.muted);
      saveStore(store);
    } else if (deps.getActiveSheet() === 'none' && (e.key === 'u' || e.key === 'U' || (e.key === 'z' && (e.ctrlKey || e.metaKey || !e.shiftKey)))) {
      if (sim.undo()) {
        const snap = deps.runSimStep(0);
        deps.persistActiveRun(snap);
        deps.markDirty();
      }
    } else if (deps.getActiveSheet() === 'none' && (e.key === 'h' || e.key === 'H')) {
      if (sim.hint() >= 0) {
        const snap = deps.runSimStep(0);
        deps.persistActiveRun(snap);
        deps.markDirty();
      }
    } else if (deps.getActiveSheet() === 'none' && (e.key === 'r' || e.key === 'R')) {
      deps.restartCurrent();
    }
  });
}
