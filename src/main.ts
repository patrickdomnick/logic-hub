import { Soundscape } from './audio/soundscape';
import { BridgesOrbAudio } from './games/bridges/orbAudio';
import { AmbientMotion } from './motion';
import { createBackendClient, type LeaderboardKind } from './backend';
import { projectWorldToScreen } from './camera';
import { dateKeyToNumber, formatDateKey, resolveTrustedDateKey } from './clock';
import { DEFAULT_CONFIG, loadLiveConfig, type LiveConfig } from './config';
import { initErrorReporter, installGlobalErrorListeners, reportClientError } from './errorReporter';
import { getGamePlugin } from './games/registry';
import type { GamePlugin } from './games/types';
import { getLocale, hydrateI18n, setLanguagePref, t } from './i18n';
import { attachGameInputHandlers } from './input';
import { isStandalonePwa, isTouchDevice, setupInstallPrompt, setupPwaUpdateManager } from './pwa';
import { WebGPURaytracer } from './renderer/webgpu';
import {
  getGameProgress,
  loadStore,
  recordDailyCompletion,
  recordLevelCompletion,
  saveStore,
  setActiveRun,
  type AppStore,
} from './store';
import { installTestBridge } from './testBridge';
import { spawnCallout } from './ui/fx';
import { byId, createSheetsController } from './ui/sheets';
import { type SimSnapshot, WasmSimulation } from './wasmBridge';
import './style.css';

declare const __APP_VERSION__: string | undefined;

function getLocalSolarHours(): number {
  const now = new Date();
  return now.getHours() + now.getMinutes() / 60;
}

function attachHapticOverlays(buttonIds: readonly string[]): void {
  if (!isTouchDevice()) return;
  const boardOverlay = document.getElementById('board-haptic-overlay');
  if (boardOverlay) boardOverlay.hidden = false;

  for (const id of buttonIds) {
    const btn = document.getElementById(id);
    if (!btn || btn.querySelector('.btn-haptic-overlay')) continue;
    btn.classList.add('has-haptic-overlay');
    const overlay = document.createElement('label');
    overlay.className = 'btn-haptic-overlay';
    overlay.htmlFor = 'ios-haptic-switch';
    overlay.setAttribute('aria-hidden', 'true');
    btn.append(overlay);
  }
}

async function boot(): Promise<void> {
  installGlobalErrorListeners();
  const appVersion = typeof __APP_VERSION__ === 'string' ? __APP_VERSION__ : '0.1.0';
  document.documentElement.classList.toggle('is-standalone', isStandalonePwa());

  const store: AppStore = loadStore();
  setLanguagePref(store.settings.language);
  document.documentElement.lang = getLocale();
  hydrateI18n();

  const appShell = byId('app-shell');
  appShell.dataset.haptics = store.settings.hapticsEnabled ? 'on' : 'off';

  const boardStage = byId('board-stage');
  const canvas = byId<HTMLCanvasElement>('game-canvas');
  const sound = new Soundscape(store.settings.muted, store.settings.musicEnabled);
  const motion = new AmbientMotion();
  motion.setEnabled(!store.settings.batterySaver);
  const orbAudio = new BridgesOrbAudio();
  attachHapticOverlays([
    'btn-hud-menu',
    'hud-mode',
    'btn-hud-ranks',
    'btn-hud-undo',
    'btn-hud-reset',
    'btn-hud-hint',
    'btn-hud-levels',
    'btn-next-level',
    'btn-replay-level',
    'btn-complete-ranks',
    'btn-complete-menu',
    'btn-close-menu',
  ]);

  let currentDateKey = formatDateKey(new Date());
  let activePlugin: GamePlugin = getGamePlugin(store.activeGameId);
  store.activeGameId = activePlugin.id;

  let completionRecorded = false;
  let completionPresented = false;
  const prevSatisfiedNodes = new Set<number>();

  const wasmCache = new Map<string, WasmSimulation>();
  let config: LiveConfig = DEFAULT_CONFIG;
  let sim: WasmSimulation;
  let gpu: WebGPURaytracer;

  try {
    const [loadedCfg, loadedSim, loadedGpu] = await Promise.all([
      loadLiveConfig(),
      WasmSimulation.load(activePlugin.wasmUrl),
      WebGPURaytracer.create(
        canvas,
        activePlugin.id,
        activePlugin.shaderCode,
        activePlugin.sceneFloats * 4,
      ),
    ]);
    config = loadedCfg;
    sim = loadedSim;
    wasmCache.set(activePlugin.id, loadedSim);
    gpu = loadedGpu;
  } catch (err) {
    reportClientError('boot', err);
    byId('unsupported-overlay').hidden = false;
    appShell.hidden = true;
    return;
  }

  let sheets: ReturnType<typeof createSheetsController>;
  initErrorReporter({
    apiBaseUrl: config.leaderboard.apiBaseUrl,
    appVersion,
    enabled: config.leaderboard.mode === 'cloudflare',
    getScreen: () => sheets?.getActiveSheet() ?? 'boot',
  });

  const pwaUpdater = setupPwaUpdateManager(() => {
    byId('update-banner').hidden = false;
  });
  const backend = createBackendClient(config, {
    appVersion,
    onUpgradeRequired: () => void pwaUpdater.checkForUpdate(true),
  });

  let needsRender = true;
  let frameInFlight = false;
  let rafId = 0;
  let lastFrameMs = performance.now();
  let lastAmbientMs = performance.now();
  let switchingGame = false;
  let lastMoodKey = '';

  const syncMood = (snap: SimSnapshot): void => {
    const hour = store.settings.solarAuto ? getLocalSolarHours() : store.settings.solarHour;
    const fromNoon = Math.abs(hour - 13);
    const twilight = Math.min(1, Math.max(0, (fromNoon - 5) / 2.5));
    const progress = snap.progressTotal > 0 ? snap.progressDone / snap.progressTotal : 0;
    const solved = snap.phase === 'complete';
    const key = `${activePlugin.id}|${progress.toFixed(2)}|${twilight.toFixed(2)}|${solved}`;
    motion.setBoardMood(progress, solved);
    if (key === lastMoodKey) return;
    lastMoodKey = key;
    sound.setMood({ gameId: activePlugin.id, progress, twilight, solved });
  };

  const markDirty = (): void => {
    needsRender = true;
    scheduleFrame();
  };

  const applySolarAndTheme = (): void => {
    const hour = store.settings.solarAuto ? getLocalSolarHours() : store.settings.solarHour;
    sim.setTimeOfDayHours(hour);
    sim.setTheme(store.settings.themeIdx);
    sim.setOption(1, store.settings.autoCrossout ? 1 : 0);
    gpu.resize(store.settings.batterySaver ? 1.25 : 2.0);
    motion.setEnabled(!store.settings.batterySaver);
    appShell.dataset.motion = store.settings.batterySaver ? 'off' : 'on';
    motion.noteInput();
    syncMood(sim.getSnapshot());
    markDirty();
  };

  gpu.setOnDeviceRecovered(() => markDirty());
  const installCtrl = setupInstallPrompt(() => sheets.renderMenuSheet());

  const getBoardKey = (snap: SimSnapshot): string =>
    snap.mode === 'daily' ? `daily:${currentDateKey}` : `level:${snap.levelIndex}`;

  const persistActiveRun = (snap: SimSnapshot): void => {
    if (snap.phase === 'complete') {
      setActiveRun(store, activePlugin.id, null);
    } else {
      const edgeCounts = sim.getSaveValues();
      setActiveRun(store, activePlugin.id, {
        mode: snap.mode,
        levelIndex: snap.levelIndex,
        dateKey: currentDateKey,
        edgeCounts,
        hintCount: snap.hintCount,
      });
    }
    saveStore(store);
  };

  const renderHud = (snap: SimSnapshot): void => {
    byId('hud-mode').textContent =
      snap.mode === 'daily' ? t('hud.daily') : t('hud.level', { n: snap.levelIndex + 1 });
    byId('hud-progress').textContent = t('hud.progress', {
      done: snap.progressDone,
      total: snap.progressTotal,
    });
    byId('hud-hinted').hidden = snap.hintCount === 0;
    byId<HTMLButtonElement>('btn-hud-undo').disabled = snap.undoCount === 0;
    byId<HTMLButtonElement>('btn-hud-reset').disabled = snap.activeEdges === 0 && snap.hintCount === 0;

    const alertEl = byId('hud-alert');
    let alertText = '';
    const alertKey = activePlugin.alertKeys[snap.alertKind];
    if (alertKey) {
      alertText = t(alertKey);
    } else if (snap.hintEdge >= 0) {
      const hintKey = activePlugin.hintKeys[snap.hintAction];
      if (hintKey) alertText = t(hintKey);
    }

    alertEl.textContent = alertText;
    alertEl.hidden = alertText.length === 0;
  };

  const isNodeSatisfied = (nd: { target: number; connected: number }): boolean =>
    activePlugin.id === 'chambers' ? nd.connected === 2 : nd.target > 0 && nd.connected === nd.target;

  const syncSatisfiedBaseline = (): void => {
    prevSatisfiedNodes.clear();
    for (const nd of sim.getNodes()) {
      if (isNodeSatisfied(nd)) {
        prevSatisfiedNodes.add(nd.index);
      }
    }
  };

  const syncStationCallouts = (snap: SimSnapshot): void => {
    const nodes = sim.getNodes();
    const rect = canvas.getBoundingClientRect();
    const fxLayer = byId('fx-layer');
    const aspect = rect.width / Math.max(1, rect.height);
    for (const nd of nodes) {
      const sat = isNodeSatisfied(nd);
      const wasSat = prevSatisfiedNodes.has(nd.index);
      if (sat && !wasSat) {
        prevSatisfiedNodes.add(nd.index);
        if (snap.phase === 'playing' && rect.width > 0 && rect.height > 0) {
          const proj = projectWorldToScreen(nd.wx, nd.wy + 0.08, nd.wz, aspect);
          if (proj.screenX >= 0 && proj.screenX <= 1 && proj.screenY >= 0 && proj.screenY <= 1) {
            spawnCallout(fxLayer, '✓', proj.screenX * rect.width, proj.screenY * rect.height, true);
          }
        }
      } else if (!sat && wasSat) {
        prevSatisfiedNodes.delete(nd.index);
      }
    }
  };

  const recordCompletion = (snap: SimSnapshot): void => {
    const noHints = snap.hintCount === 0;
    if (snap.mode === 'sequence') {
      recordLevelCompletion(store, activePlugin.id, snap.levelIndex, noHints);
    } else {
      recordDailyCompletion(store, activePlugin.id, currentDateKey, noHints);
    }
    setActiveRun(store, activePlugin.id, null);
    saveStore(store);
    void backend.submitCompletion(store, {
      gameId: activePlugin.id,
      boardKey: getBoardKey(snap),
      noHints,
      completedAt: Date.now(),
    });
    void pwaUpdater.checkForUpdate(false);
  };

  const runSimStep = (dt: number): SimSnapshot => {
    sim.step(dt);
    const snap = sim.getSnapshot();
    const stepCue = activePlugin.id === 'steps' ? Math.round(sim.getSceneView()[31] ?? 0) : 0;
    sound.syncEvents(snap.audio, snap.progressDone, store.settings.hapticsEnabled, stepCue);
    if (dt === 0) {
      syncStationCallouts(snap);
      orbAudio.invalidate();
    }
    syncMood(snap);
    renderHud(snap);
    if (snap.phase === 'complete') {
      if (!completionRecorded) {
        completionRecorded = true;
        recordCompletion(snap);
      }
      if (!completionPresented && (snap.shockProgress >= 0.65 || snap.isSettled)) {
        completionPresented = true;
        sheets.showCompleteSheet(snap);
      }
    }
    return snap;
  };

  const renderFrame = (): void => {
    if (switchingGame) return;
    const snap = sim.getSnapshot();
    gpu.setIdleThrottled(snap.isSettled && !needsRender && motion.level <= 0);
    gpu.render(sim.getSceneView(), motion.clock, motion.level, motion.tempoClock, motion.energy, motion.celebrate);
    needsRender = false;
  };

  /** Advance the ambient clock and let Bridges courier orbs chime at stations. */
  const advanceAmbient = (now: number): void => {
    const dt = Math.min(0.1, Math.max(0, (now - lastAmbientMs) * 0.001));
    lastAmbientMs = now;
    const prevClock = motion.clock;
    const applied = motion.advance(dt, now);
    if (applied > 0 && activePlugin.id === 'bridges' && sheets.getActiveSheet() === 'none') {
      orbAudio.update(sim, sound, prevClock, motion.clock, applied);
    }
  };

  function scheduleFrame(): void {
    if (rafId !== 0) return;
    rafId = requestAnimationFrame((now) => {
      rafId = 0;
      if (frameInFlight) {
        scheduleFrame();
        return;
      }
      frameInFlight = true;
      try {
        const settledBefore = sim.getSnapshot().isSettled;
        const ambientActive = motion.isActive(now);
        if (settledBefore && !needsRender && ambientActive) {
          // Ambient-only frame: leave the settled sim untouched, redraw at a capped rate.
          if (motion.shouldDrawAmbientFrame(now, sheets.getActiveSheet() !== 'none')) {
            advanceAmbient(now);
            renderFrame();
          }
          lastFrameMs = now;
          scheduleFrame();
          return;
        }
        const dt = Math.min(0.05, Math.max(0.001, (now - lastFrameMs) * 0.001));
        lastFrameMs = now;
        advanceAmbient(now);
        const snap = runSimStep(dt);
        if (!snap.isSettled || needsRender || motion.level > 0) renderFrame();
        if (!snap.isSettled || needsRender || motion.isActive(now)) scheduleFrame();
        else gpu.setIdleThrottled(true);
      } finally {
        frameInFlight = false;
      }
    });
  }

  const resetRunFlags = (): void => {
    completionRecorded = false;
    completionPresented = false;
    prevSatisfiedNodes.clear();
  };

  const activateGame = async (gameId: string): Promise<void> => {
    const plugin = getGamePlugin(gameId);
    store.activeGameId = plugin.id;
    saveStore(store);
    if (plugin.id === activePlugin.id && wasmCache.has(plugin.id)) {
      return;
    }
    let nextSim = wasmCache.get(plugin.id);
    if (!nextSim) {
      nextSim = await WasmSimulation.load(plugin.wasmUrl);
      wasmCache.set(plugin.id, nextSim);
    }
    // Ambient frames keep drawing while we switch: hold them until sim, pipeline & buffer agree.
    switchingGame = true;
    try {
      await gpu.setGameShader(plugin.id, plugin.shaderCode, plugin.sceneFloats * 4);
      activePlugin = plugin;
      sim = nextSim;
    } finally {
      switchingGame = false;
    }
    orbAudio.invalidate();
    sound.resetSyncBaseline(sim.getSnapshot().audio);
  };

  const commitHubOnboarding = (): void => {
    const hubInput = document.getElementById('input-hub-name') as HTMLInputElement | null;
    let typed = '';
    if (hubInput && document.contains(hubInput)) {
      typed = hubInput.value.trim().slice(0, 24);
      if (typed) store.auth.displayName = typed;
    }
    store.auth.onboarded = true;
    saveStore(store);
    if (typed) {
      void backend.updateProfile(store, typed, store.auth.avatarColor);
    }
  };

  const startGameLevel = async (gameId = activePlugin.id, idx?: number): Promise<void> => {
    commitHubOnboarding();
    await activateGame(gameId);
    const prog = getGameProgress(store, activePlugin.id);
    const clampedIdx = Math.max(0, Math.min(prog.highestUnlocked, idx ?? prog.highestUnlocked));
    resetRunFlags();
    sim.loadLevel(clampedIdx);
    applySolarAndTheme();
    const snap = sim.getSnapshot();
    sound.resetSyncBaseline(snap.audio);
    syncSatisfiedBaseline();
    renderHud(snap);
    persistActiveRun(snap);
    sheets.setSheet('none');
  };

  const startGameDaily = async (gameId = activePlugin.id, dateKeyNum?: number): Promise<void> => {
    commitHubOnboarding();
    await activateGame(gameId);
    resetRunFlags();
    sim.loadDaily(dateKeyNum ?? dateKeyToNumber(currentDateKey));
    applySolarAndTheme();
    const snap = sim.getSnapshot();
    sound.resetSyncBaseline(snap.audio);
    syncSatisfiedBaseline();
    renderHud(snap);
    persistActiveRun(snap);
    sheets.setSheet('none');
  };

  const restartCurrent = (): void => {
    resetRunFlags();
    sim.restart();
    const snap = sim.getSnapshot();
    sound.resetSyncBaseline(snap.audio);
    syncSatisfiedBaseline();
    renderHud(snap);
    persistActiveRun(snap);
    markDirty();
  };

  sheets = createSheetsController({
    appVersion,
    store,
    appShell,
    sound,
    backend,
    gpu,
    installCtrl,
    getActiveGameId: () => activePlugin.id,
    getDateKey: () => currentDateKey,
    getSnapshot: () => sim.getSnapshot(),
    getLocalSolarHours,
    applySolarAndTheme,
    onLanguageChange: () => renderHud(sim.getSnapshot()),
    startGameLevel,
    startGameDaily,
    restartCurrent,
  });

  attachGameInputHandlers({
    boardStage,
    canvas,
    sound,
    store,
    getSim: () => sim,
    getActiveGameId: () => activePlugin.id,
    getActiveSheet: () => sheets.getActiveSheet(),
    toggleMenuSheet: () => sheets.setSheet(sheets.getActiveSheet() === 'none' ? 'menu' : 'none'),
    runSimStep,
    persistActiveRun,
    restartCurrent,
    markDirty,
  });

  window.addEventListener('resize', () => {
    gpu.resize(store.settings.batterySaver ? 1.25 : 2.0);
    markDirty();
  });
  window.addEventListener('online', () => {
    backend.resetCircuit();
    void backend.flushOutbox(store);
    void backend.syncProgress(store).then((ok) => {
      if (ok && sheets.getActiveSheet() === 'menu') sheets.renderMenuSheet();
    });
  });
  const wakeAmbient = (): void => {
    const wasActive = motion.isActive();
    motion.noteInput();
    if (!wasActive && motion.isActive()) {
      lastAmbientMs = performance.now();
      scheduleFrame();
    }
  };
  window.addEventListener('pointerdown', wakeAmbient, { capture: true, passive: true });
  window.addEventListener('keydown', wakeAmbient, { capture: true, passive: true });

  document.addEventListener('visibilitychange', () => {
    const hidden = document.visibilityState === 'hidden';
    sound.setVisibilityHidden(hidden);
    motion.setHidden(hidden);
    lastAmbientMs = performance.now();
    if (!hidden) {
      gpu.resize(store.settings.batterySaver ? 1.25 : 2.0);
      if (store.settings.solarAuto) applySolarAndTheme();
      void backend.flushOutbox(store);
      void backend.syncProgress(store);
      void pwaUpdater.checkForUpdate(false);
      markDirty();
    }
  });
  window.addEventListener('pageshow', () => {
    gpu.resize(store.settings.batterySaver ? 1.25 : 2.0);
    if (store.settings.solarAuto) applySolarAndTheme();
    markDirty();
  });

  byId('btn-apply-update').addEventListener('click', () => void pwaUpdater.applyUpdate());
  byId('btn-hud-menu').addEventListener('click', () => sheets.setSheet('menu'));
  byId('btn-hud-ranks').addEventListener('click', () => {
    sheets.setReturnSheet('none');
    const snap = sim.getSnapshot();
    void sheets.openLeaderboardSheet(snap.mode === 'daily' ? 'daily' : 'progress');
  });
  byId('hud-mode').addEventListener('click', () => {
    sheets.setReturnSheet('none');
    sheets.openLevelsSheet(activePlugin.id);
  });
  byId('btn-hud-levels').addEventListener('click', () => {
    sheets.setReturnSheet('none');
    sheets.openLevelsSheet(activePlugin.id);
  });
  byId('btn-hud-undo').addEventListener('click', () => {
    sound.unlock();
    if (sim.undo()) {
      const snap = runSimStep(0);
      persistActiveRun(snap);
      markDirty();
    }
  });
  byId('btn-hud-reset').addEventListener('click', () => {
    sound.unlock();
    restartCurrent();
  });
  byId('btn-hud-hint').addEventListener('click', () => {
    sound.unlock();
    if (sim.hint() >= 0) {
      const snap = runSimStep(0);
      persistActiveRun(snap);
      markDirty();
    }
  });

  installTestBridge({
    version: appVersion,
    getActiveGameId: () => activePlugin.id,
    selectGame: async (gameId) => {
      await startGameLevel(gameId);
    },
    getSnapshot: () => sim.getSnapshot(),
    getCells: () => sim.getCells(),
    getNodes: () => sim.getNodes(),
    getEdges: () => sim.getEdges(),
    getProps: () => sim.getProps(),
    getScreen: () => sheets.getActiveSheet(),
    getStoreSnapshot: () => structuredClone(store),
    getRendererDiagnostics: () => gpu.getDiagnostics(),
    getAudioDiagnostics: () => sound.getDiagnostics(),
    async stepTicks(ticks: number): Promise<SimSnapshot> {
      while (frameInFlight) await new Promise((r) => setTimeout(r, 8));
      frameInFlight = true;
      try {
        for (let i = 0; i < ticks; i++) runSimStep(1 / 60);
        renderFrame();
        await gpu.flush();
        return sim.getSnapshot();
      } finally {
        frameInFlight = false;
      }
    },
    startLevel(idx?: number): void {
      commitHubOnboarding();
      const prog = getGameProgress(store, activePlugin.id);
      const target = idx !== undefined ? Math.max(0, Math.floor(idx)) : prog.highestUnlocked;
      resetRunFlags();
      sim.loadLevel(target);
      applySolarAndTheme();
      const snap = sim.getSnapshot();
      sound.resetSyncBaseline(snap.audio);
      syncSatisfiedBaseline();
      renderHud(snap);
      persistActiveRun(snap);
      sheets.setSheet('none');
    },
    startCampaign(idx?: number): void {
      commitHubOnboarding();
      const prog = getGameProgress(store, activePlugin.id);
      const target = idx !== undefined ? Math.max(0, Math.floor(idx)) : prog.highestUnlocked;
      resetRunFlags();
      sim.loadLevel(target);
      applySolarAndTheme();
      const snap = sim.getSnapshot();
      sound.resetSyncBaseline(snap.audio);
      syncSatisfiedBaseline();
      renderHud(snap);
      persistActiveRun(snap);
      sheets.setSheet('none');
    },
    startDaily(dateKeyNum?: number): void {
      commitHubOnboarding();
      resetRunFlags();
      sim.loadDaily(dateKeyNum ?? dateKeyToNumber(currentDateKey));
      applySolarAndTheme();
      const snap = sim.getSnapshot();
      sound.resetSyncBaseline(snap.audio);
      syncSatisfiedBaseline();
      renderHud(snap);
      persistActiveRun(snap);
      sheets.setSheet('none');
    },
    restart(): void {
      restartCurrent();
    },
    tapCell(idx: number): boolean {
      const ok = sim.tapNode(idx);
      if (ok) {
        const snap = runSimStep(0);
        persistActiveRun(snap);
        markDirty();
      }
      return ok;
    },
    tapNode(idx: number): boolean {
      const ok = sim.tapNode(idx);
      if (ok) {
        const snap = runSimStep(0);
        persistActiveRun(snap);
        markDirty();
      }
      return ok;
    },
    cycleEdge(edgeIdx: number): boolean {
      const ok = sim.cycleEdge(edgeIdx);
      if (ok) {
        const snap = runSimStep(0);
        persistActiveRun(snap);
        markDirty();
      }
      return ok;
    },
    cycleEdgeByNodes(a: number, b: number): boolean {
      const ok = sim.cycleEdgeByNodes(a, b);
      if (ok) {
        const snap = runSimStep(0);
        persistActiveRun(snap);
        markDirty();
      }
      return ok;
    },
    undo(): boolean {
      const ok = sim.undo();
      if (ok) {
        const snap = runSimStep(0);
        persistActiveRun(snap);
        markDirty();
      }
      return ok;
    },
    hint(): number {
      const h = sim.hint();
      if (h >= 0) {
        const snap = runSimStep(0);
        persistActiveRun(snap);
        markDirty();
      }
      return h;
    },
    setSolarHour(hour: number): void {
      store.settings.solarAuto = false;
      store.settings.solarHour = hour;
      applySolarAndTheme();
    },
    setTheme(themeIdx: number): void {
      store.settings.themeIdx = themeIdx % 4;
      applySolarAndTheme();
    },
    simulatePwaUpdate(): void {
      pwaUpdater.simulateUpdateAvailable();
    },
    getLeaderboardTab: () => sheets.getLeaderboardTab(),
    async setLeaderboardTab(kind: LeaderboardKind): Promise<void> {
      sheets.setReturnSheet('none');
      await sheets.openLeaderboardSheet(kind);
    },
    setBatterySaver(on: boolean): void {
      store.settings.batterySaver = on;
      saveStore(store);
      applySolarAndTheme();
    },
    getMotionDiagnostics: () => ({
      enabled: !store.settings.batterySaver,
      active: motion.isActive(),
      level: motion.level,
      clock: motion.clock,
    }),
    openSheet(name): void {
      if (name === 'settings') sheets.renderSettingsSheet();
      if (name === 'levels') {
        sheets.openLevelsSheet(activePlugin.id);
        return;
      }
      if (name === 'rules') {
        sheets.openRulesSheet(activePlugin.id);
        return;
      }
      if (name === 'profile') {
        sheets.openProfileSheet();
        return;
      }
      if (name === 'leaderboard') {
        void sheets.openLeaderboardSheet();
        return;
      }
      sheets.setSheet(name);
    },
  });

  // Direct zero-tap resume into saved activeRun or highest unlocked sequential level
  const initialProg = getGameProgress(store, activePlugin.id);
  const savedRun = initialProg.activeRun;
  if (savedRun && savedRun.mode === 'daily' && savedRun.dateKey === currentDateKey) {
    sim.loadDaily(dateKeyToNumber(currentDateKey));
    sim.restoreBoard(savedRun.edgeCounts, savedRun.hintCount);
  } else if (savedRun && savedRun.mode === 'sequence') {
    const lv = Math.max(0, Math.min(initialProg.highestUnlocked, savedRun.levelIndex));
    sim.loadLevel(lv);
    sim.restoreBoard(savedRun.edgeCounts, savedRun.hintCount);
  } else {
    sim.loadLevel(initialProg.highestUnlocked);
  }

  applySolarAndTheme();
  const bootSnap = sim.getSnapshot();
  sound.resetSyncBaseline(bootSnap.audio);
  syncSatisfiedBaseline();
  renderHud(bootSnap);
  if (!store.auth.onboarded) {
    sheets.renderMenuSheet();
    sheets.setSheet('menu');
  } else {
    sheets.setSheet('none');
  }
  renderFrame();
  scheduleFrame();

  if (config.leaderboard.mode === 'cloudflare' && config.leaderboard.apiBaseUrl) {
    void resolveTrustedDateKey(config.leaderboard.apiBaseUrl, config.leaderboard.requestTimeoutMs).then((key) => {
      if (key !== currentDateKey) {
        currentDateKey = key;
        if (sheets.getActiveSheet() === 'menu') sheets.renderMenuSheet();
      }
    });
    void backend.flushOutbox(store);
    void backend.syncProgress(store).then((ok) => {
      if (ok && sheets.getActiveSheet() === 'menu') sheets.renderMenuSheet();
    });
  }
}

void boot();
