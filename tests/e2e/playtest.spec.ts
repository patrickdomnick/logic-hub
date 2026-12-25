import { expect, test, type Page } from '@playwright/test';
import { projectWorldToScreen } from '../../src/camera';
import { analyzePngPixels, diffPngPct } from './pixel-audit';
import { solvePublicBoard, solvePublicChambers, solvePublicTrails } from './solve-public';

function attachRuntimeGuards(page: Page) {
  const errors: string[] = [];
  page.on('console', (msg) => {
    if (msg.type() === 'error') errors.push(`console.error: ${msg.text()}`);
  });
  page.on('pageerror', (err) => errors.push(`pageerror: ${err.message}`));
  page.on('response', (res) => {
    if (res.status() >= 400) errors.push(`http ${res.status()}: ${res.url()}`);
  });
  return errors;
}

async function touchNodeAt(page: Page, nodeIdx: number): Promise<void> {
  const info = await page.evaluate((idx) => {
    const n = window.__GAME_TEST__!.getNodes()[idx];
    const rect = document.getElementById('game-canvas')!.getBoundingClientRect();
    return { wx: n.wx, wy: n.wy, wz: n.wz, left: rect.left, top: rect.top, width: rect.width, height: rect.height };
  }, nodeIdx);
  const proj = projectWorldToScreen(info.wx, info.wy, info.wz, info.width / info.height);
  await page.touchscreen.tap(info.left + proj.screenX * info.width, info.top + proj.screenY * info.height);
}

async function touchEdgeAt(page: Page, edgeIdx: number): Promise<void> {
  const info = await page.evaluate((idx) => {
    const e = window.__GAME_TEST__!.getEdges()[idx];
    const rect = document.getElementById('game-canvas')!.getBoundingClientRect();
    return { wx: e.midX, wy: 0.04, wz: e.midZ, left: rect.left, top: rect.top, width: rect.width, height: rect.height };
  }, edgeIdx);
  const proj = projectWorldToScreen(info.wx, info.wy, info.wz, info.width / info.height);
  await page.touchscreen.tap(info.left + proj.screenX * info.width, info.top + proj.screenY * info.height);
}

async function solveBoardWithRealTaps(page: Page): Promise<void> {
  const { nodes, edges, props } = await page.evaluate(() => ({
    nodes: window.__GAME_TEST__!.getNodes(),
    edges: window.__GAME_TEST__!.getEdges(),
    props: window.__GAME_TEST__!.getProps(),
  }));
  const sol = solvePublicBoard(nodes, edges, props);
  for (let ei = 0; ei < edges.length; ei++) {
    const needed = sol[ei];
    const current = edges[ei].count;
    for (let k = current; k < needed; k++) {
      await touchNodeAt(page, edges[ei].a);
      await touchNodeAt(page, edges[ei].b);
    }
  }
}

test('Mobile iPhone 16 portrait: direct resume, PWA assets, touch raycast, 0-FPS idle, hint-free leaderboards & sheets', async ({ page, request }, testInfo) => {
  test.setTimeout(240_000);
  const errors = attachRuntimeGuards(page);

  for (const asset of [
    '/manifest.webmanifest',
    '/sw.js',
    '/apple-touch-icon.png',
    '/icon-512.png',
    '/icon.svg',
    '/config.json',
    '/version.json',
    '/games/bridges.wasm',
    '/games/chambers.wasm',
    '/games/trails.wasm',
    '/games/steps.wasm',
  ]) {
    expect((await request.get(asset)).status(), `Asset ${asset} status`).toBe(200);
  }

  await page.goto('/');
  await page.waitForFunction(() => Boolean(window.__GAME_TEST__), null, { timeout: 25_000 });
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(6));

  // First load spawns players on the Hub with inline Name Selection & zero horizontal overflow
  const firstLoadState = await page.evaluate(() => ({
    screen: window.__GAME_TEST__!.getScreen(),
    overflowX: document.documentElement.scrollWidth - window.innerWidth,
  }));
  expect(firstLoadState.screen).toBe('menu');
  expect(firstLoadState.overflowX).toBeLessThanOrEqual(1);
  await expect(page.locator('#sheet-menu')).toBeVisible();
  await expect(page.locator('#input-hub-name')).toBeVisible();
  await expect(page.locator('#btn-close-menu')).toBeHidden();
  await page.screenshot({ path: testInfo.outputPath('hub-first-load-mobile.png') });

  await page.fill('#input-hub-name', 'Nova');
  await page.click('#hub-avatar-swatches .swatch-btn >> nth=1');
  await page.click('#btn-hub-save-name');
  await expect(page.locator('#hub-profile-panel')).toContainText('Nova');
  await expect(page.locator('#btn-close-menu')).toBeVisible();
  await page.click('#btn-hub-continue-bridges');
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(6));

  const bootState = await page.evaluate(() => ({
    screen: window.__GAME_TEST__!.getScreen(),
    snap: window.__GAME_TEST__!.getSnapshot(),
    store: window.__GAME_TEST__!.getStoreSnapshot(),
  }));
  expect(bootState.screen).toBe('none');
  expect(bootState.snap.mode).toBe('sequence');
  expect(bootState.snap.levelIndex).toBe(0);
  expect(bootState.store.auth.displayName).toBe('Nova');
  expect(bootState.store.auth.onboarded).toBe(true);

  const beforeTapPng = await page.screenshot({ path: testInfo.outputPath('gameplay-mobile.png') });
  const beforeMetrics = analyzePngPixels(beforeTapPng);
  expect(beforeMetrics.contrastP95P05).toBeGreaterThan(0.15);
  expect(beforeMetrics.meanSaturation).toBeGreaterThan(0.05);

  // Zero overflow and accessible touch target sizes on HUD buttons
  const layoutCheck = await page.evaluate(() => {
    const doc = document.documentElement;
    const btns = Array.from(document.querySelectorAll('#hud-bar button, #hud-actions button'))
      .filter((b) => !(b as HTMLElement).hidden && window.getComputedStyle(b).display !== 'none')
      .map((b) => {
        const r = b.getBoundingClientRect();
        return { id: b.id, width: r.width, height: r.height };
      });
    return {
      overflowX: doc.scrollWidth - window.innerWidth,
      overflowY: doc.scrollHeight - window.innerHeight,
      btns,
    };
  });
  expect(layoutCheck.overflowX).toBeLessThanOrEqual(1);
  expect(layoutCheck.overflowY).toBeLessThanOrEqual(1);
  for (const b of layoutCheck.btns) {
    expect(b.height, `HUD button ${b.id} height`).toBeGreaterThanOrEqual(36);
  }

  // Real camera-projected touch taps on two connected stations
  const firstEdge = await page.evaluate(() => window.__GAME_TEST__!.getEdges()[0]);
  await touchNodeAt(page, firstEdge.a);
  await touchNodeAt(page, firstEdge.b);
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(10));

  const afterTapPng = await page.screenshot();
  expect(diffPngPct(beforeTapPng, afterTapPng)).toBeGreaterThan(0.2);
  expect((await page.evaluate(() => window.__GAME_TEST__!.getSnapshot())).activeEdges).toBeGreaterThan(0);

  // Ambient motion is alive by default at a capped frame rate (living backdrop, courier orbs)
  const motionStart = await page.evaluate(() => ({
    frames: window.__GAME_TEST__!.getRendererDiagnostics()!.renderedFrames,
    motion: window.__GAME_TEST__!.getMotionDiagnostics(),
  }));
  expect(motionStart.motion.enabled).toBe(true);
  // Software rendering on a busy CI runner can take longer than 600 ms for 3 frames, so wait for them.
  const motionStartedAt = Date.now();
  await page.waitForTimeout(600);
  await page.waitForFunction(
    (from) => window.__GAME_TEST__!.getRendererDiagnostics()!.renderedFrames - from > 2,
    motionStart.frames,
    { timeout: 10_000 },
  );
  const motionEnd = await page.evaluate(() => ({
    frames: window.__GAME_TEST__!.getRendererDiagnostics()!.renderedFrames,
    motion: window.__GAME_TEST__!.getMotionDiagnostics(),
  }));
  expect(motionEnd.motion.active).toBe(true);
  expect(motionEnd.motion.clock).toBeGreaterThan(motionStart.motion.clock);
  expect(motionEnd.frames - motionStart.frames).toBeGreaterThan(2);
  // Capped frame rate: fewer than 40 frames per 600 ms.
  expect(motionEnd.frames - motionStart.frames).toBeLessThan((40 * (Date.now() - motionStartedAt)) / 600);

  // Battery Saver: Undo & Hint pulse settles cleanly to true 0-FPS idle after 4s
  await page.evaluate(() => window.__GAME_TEST__!.setBatterySaver(true));
  await page.click('#btn-hud-undo');
  expect((await page.evaluate(() => window.__GAME_TEST__!.getSnapshot())).activeEdges).toBe(0);
  await page.click('#btn-hud-hint');
  const settledHintSnap = await page.evaluate(() => window.__GAME_TEST__!.stepTicks(240));
  expect(settledHintSnap.isSettled).toBe(true);
  expect(settledHintSnap.hintCount).toBe(1);

  const framesBeforeIdle = await page.evaluate(() => window.__GAME_TEST__!.getRendererDiagnostics()!.renderedFrames);
  await page.waitForTimeout(400);
  const framesAfterIdle = await page.evaluate(() => window.__GAME_TEST__!.getRendererDiagnostics()!.renderedFrames);
  expect(framesAfterIdle).toBe(framesBeforeIdle);

  // Reset cleanly (clears hintCount) and solve Level 1 without hints -> counts on Progress leaderboard
  await page.click('#btn-hud-reset');
  expect((await page.evaluate(() => window.__GAME_TEST__!.getSnapshot())).hintCount).toBe(0);
  await solveBoardWithRealTaps(page);

  const settledComplete = await page.evaluate(() => window.__GAME_TEST__!.stepTicks(120));
  expect(settledComplete.phase).toBe('complete');
  expect(settledComplete.hintCount).toBe(0);
  await expect(page.locator('#sheet-complete')).toBeVisible();
  await expect(page.locator('#complete-badge')).toContainText('CLEAN');
  await page.screenshot({ path: testInfo.outputPath('complete-mobile.png') });

  // Open Progress Leaderboard -> Level 1 counted cleanly
  await page.waitForTimeout(420); // satisfy 400ms touch ghost-click guard
  await page.click('#btn-complete-ranks');
  await expect(page.locator('#sheet-leaderboard')).toBeVisible();
  await expect(page.locator('#leaderboard-rows')).toContainText('1 clean');

  // Advance to Level 2, request a Hint, then solve -> Level 3 unlocks, Progress leaderboard stays at 1 clean!
  await page.evaluate(() => window.__GAME_TEST__!.startLevel(1));
  await page.click('#btn-hud-hint');
  await solveBoardWithRealTaps(page);
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(120));
  await expect(page.locator('#complete-badge')).toContainText('HINT');

  const storeAfterLv2 = await page.evaluate(() => window.__GAME_TEST__!.getStoreSnapshot());
  expect(storeAfterLv2.games.bridges.highestUnlocked).toBe(2);
  expect(storeAfterLv2.games.bridges.levels[1].noHints).toBe(false);

  await page.waitForTimeout(420);
  await page.click('#btn-complete-ranks');
  await expect(page.locator('#leaderboard-rows')).toContainText('1 clean');

  // Daily leaderboard tab starts empty, then records 1 daily clean after clean Daily solve
  await page.click('#btn-lb-tab-daily');
  await expect(page.locator('#leaderboard-rows')).toContainText('No hint-free completions');

  await page.evaluate(() => window.__GAME_TEST__!.startDaily(20261210));
  await solveBoardWithRealTaps(page);
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(120));
  await page.waitForTimeout(420);
  await page.click('#btn-complete-ranks');
  expect(await page.evaluate(() => window.__GAME_TEST__!.getLeaderboardTab())).toBe('daily');
  await expect(page.locator('#leaderboard-rows')).toContainText('1 daily clean');

  // Verify theme & solar hour visually change rendered canvas
  await page.evaluate(() => {
    window.__GAME_TEST__!.openSheet('none');
    window.__GAME_TEST__!.setTheme(1);
    window.__GAME_TEST__!.setSolarHour(22);
    return window.__GAME_TEST__!.stepTicks(4);
  });
  const nightThemePng = await page.screenshot();
  expect(diffPngPct(beforeTapPng, nightThemePng)).toBeGreaterThan(5);

  // Verify Hub, Levels, Rules, Settings, Sync Profile & Feedback sheets + PWA update banner
  await page.evaluate(() => window.__GAME_TEST__!.openSheet('menu'));
  await expect(page.locator('#sheet-menu')).toBeVisible();
  await page.screenshot({ path: testInfo.outputPath('hub-menu.png') });
  await page.evaluate(() => window.__GAME_TEST__!.openSheet('levels'));
  await expect(page.locator('#sheet-levels')).toBeVisible();
  await page.evaluate(() => window.__GAME_TEST__!.openSheet('rules'));
  await expect(page.locator('#sheet-rules')).toBeVisible();
  await page.evaluate(() => window.__GAME_TEST__!.openSheet('settings'));
  await expect(page.locator('#sheet-settings')).toBeVisible();
  await page.evaluate(() => window.__GAME_TEST__!.openSheet('profile'));
  await expect(page.locator('#sheet-profile')).toBeVisible();
  await expect(page.locator('#input-sync-code')).toHaveAttribute('placeholder', 'LH-XXXX-XX');
  await page.evaluate(() => window.__GAME_TEST__!.openSheet('feedback'));
  await expect(page.locator('#sheet-feedback')).toBeVisible();
  await page.evaluate(() => window.__GAME_TEST__!.simulatePwaUpdate());
  await expect(page.locator('#update-banner')).toBeVisible();

  // Direct zero-tap resume on reload lands on Level 3 (index 2)
  await page.reload();
  await page.waitForFunction(() => Boolean(window.__GAME_TEST__), null, { timeout: 25_000 });
  const reloadedState = await page.evaluate(() => ({
    screen: window.__GAME_TEST__!.getScreen(),
    snap: window.__GAME_TEST__!.getSnapshot(),
    store: window.__GAME_TEST__!.getStoreSnapshot(),
  }));
  expect(reloadedState.screen).toBe('none');
  expect(reloadedState.snap.levelIndex).toBe(2);
  expect(reloadedState.store.auth.displayName).toBe('Nova');
  expect(reloadedState.store.auth.onboarded).toBe(true);

  const diag = await page.evaluate(() => window.__GAME_TEST__!.getRendererDiagnostics());
  expect(diag?.validationErrors.length ?? 0).toBe(0);
  expect(errors).toEqual([]);
});

test('Desktop viewport (1280x800): adaptive framing, Daily mode, corridor click, right-click & keyboard', async ({ browser }, testInfo) => {
  const context = await browser.newContext({
    viewport: { width: 1280, height: 800 },
    deviceScaleFactor: 1,
    isMobile: false,
    hasTouch: false,
  });
  const page = await context.newPage();
  const errors = attachRuntimeGuards(page);

  await page.goto('/');
  await page.waitForFunction(() => Boolean(window.__GAME_TEST__), null, { timeout: 25_000 });
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(6));
  expect(await page.evaluate(() => window.__GAME_TEST__!.getScreen())).toBe('menu');
  expect(await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)).toBeLessThanOrEqual(1);
  await page.screenshot({ path: testInfo.outputPath('hub-desktop.png') });

  await page.evaluate(() => {
    window.__GAME_TEST__!.startDaily(20261210);
    return window.__GAME_TEST__!.stepTicks(6);
  });
  const deskPng = await page.screenshot({ path: testInfo.outputPath('gameplay-desktop.png') });
  expect(analyzePngPixels(deskPng).contrastP95P05).toBeGreaterThan(0.15);

  // Direct empty-corridor left click lays bridge, right-click decrements/removes it
  const corridor = await page.evaluate(() => {
    const e = window.__GAME_TEST__!.getEdges()[0];
    const r = document.getElementById('game-canvas')!.getBoundingClientRect();
    return { wx: e.midX, wz: e.midZ, left: r.left, top: r.top, width: r.width, height: r.height };
  });
  const proj = projectWorldToScreen(corridor.wx, 0.04, corridor.wz, corridor.width / corridor.height);
  const px = corridor.left + proj.screenX * corridor.width;
  const py = corridor.top + proj.screenY * corridor.height;
  await page.mouse.move(px, py);
  await page.mouse.click(px, py);
  expect((await page.evaluate(() => window.__GAME_TEST__!.getSnapshot())).activeEdges).toBe(1);

  await page.mouse.click(px, py, { button: 'right' });
  expect((await page.evaluate(() => window.__GAME_TEST__!.getSnapshot())).activeEdges).toBe(0);

  // Keyboard shortcuts: H hint, Z undo, R restart, Esc toggles Hub menu
  await page.keyboard.press('h');
  expect((await page.evaluate(() => window.__GAME_TEST__!.getSnapshot())).hintEdge).toBeGreaterThanOrEqual(0);
  await page.keyboard.press('r');
  expect((await page.evaluate(() => window.__GAME_TEST__!.getSnapshot())).hintCount).toBe(0);
  await page.keyboard.press('Escape');
  await expect(page.locator('#sheet-menu')).toBeVisible();

  expect(errors).toEqual([]);
  await context.close();
});

test('Unsupported WebGPU browser shows graceful fallback overlay without uncaught errors', async ({ page }) => {
  const errors = attachRuntimeGuards(page);
  await page.addInitScript(() => {
    Object.defineProperty(navigator, 'gpu', { value: undefined, configurable: true });
  });
  await page.goto('/');
  await expect(page.locator('#unsupported-overlay')).toBeVisible();
  expect(errors).toEqual([]);
});

test('Offline / dead backend resilience: boots and plays cleanly when network API is unreachable', async ({ page }) => {
  const errors = attachRuntimeGuards(page);
  await page.route('**/api/**', (route) => route.abort('connectionrefused'));
  await page.goto('/');
  await page.waitForFunction(() => Boolean(window.__GAME_TEST__), null, { timeout: 25_000 });
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(6));
  expect((await page.evaluate(() => window.__GAME_TEST__!.getSnapshot())).phase).toBe('playing');
  expect(errors).toEqual([]);
});

test('Chambers: mobile portrait & desktop framing, tap cycle, Auto-Crossout toggle, Hint/Undo/Restart, Tiers 1-4 & Daily', async ({
  page,
  browser,
}, testInfo) => {
  test.setTimeout(120_000);
  const errors = attachRuntimeGuards(page);

  await page.goto('/');
  await page.waitForFunction(() => Boolean(window.__GAME_TEST__), null, { timeout: 25_000 });
  await page.evaluate(async () => {
    await window.__GAME_TEST__!.selectGame('chambers');
    window.__GAME_TEST__!.startLevel(0);
    await window.__GAME_TEST__!.stepTicks(6);
  });

  const initSnap = await page.evaluate(() => window.__GAME_TEST__!.getSnapshot());
  expect(await page.evaluate(() => window.__GAME_TEST__!.getActiveGameId())).toBe('chambers');
  expect(initSnap.gridCols).toBe(8);
  expect(initSnap.progressTotal).toBe(16);
  expect(initSnap.phase).toBe('playing');

  // Verify 0-FPS idle at rest (Battery Saver pauses ambient motion)
  await page.evaluate(() => {
    window.__GAME_TEST__!.setBatterySaver(true);
    return window.__GAME_TEST__!.stepTicks(2);
  });
  await page.waitForTimeout(60);
  const f0 = await page.evaluate(() => window.__GAME_TEST__!.getRendererDiagnostics()!.renderedFrames);
  await page.waitForTimeout(450);
  const f1 = await page.evaluate(() => window.__GAME_TEST__!.getRendererDiagnostics()!.renderedFrames);
  expect(f1 - f0).toBe(0);

  const chMobPng = await page.screenshot({ path: testInfo.outputPath('chambers-mobile.png') });
  expect(analyzePngPixels(chMobPng).contrastP95P05).toBeGreaterThan(0.15);

  // Solve telemetry for Level 1 & verify 1-tap Empty <-> Prism toggle + hold-to-mark X
  const { nodes: lv1Nodes, props: lv1Props } = await page.evaluate(() => ({
    nodes: window.__GAME_TEST__!.getNodes(),
    props: window.__GAME_TEST__!.getProps(),
  }));
  const lv1Sol = solvePublicChambers(lv1Nodes, lv1Props, initSnap.gridCols);
  const tapTargetIdx = lv1Nodes.findIndex((n, idx) => n.kind === 0 && lv1Sol[idx]);
  expect(tapTargetIdx).toBeGreaterThanOrEqual(0);

  await touchNodeAt(page, tapTargetIdx);
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(12));
  expect((await page.evaluate((i) => window.__GAME_TEST__!.getNodes()[i].connected, tapTargetIdx))).toBe(2);
  await page.screenshot({ path: testInfo.outputPath('chambers-player-prism.png') });

  await touchNodeAt(page, tapTargetIdx);
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(4));
  expect((await page.evaluate((i) => window.__GAME_TEST__!.getNodes()[i].connected, tapTargetIdx))).toBe(0);

  // Real pointer hold (>=260ms) paints × marker (1), single tap clears back to Empty (0)
  const holdInfo = await page.evaluate((idx) => {
    const n = window.__GAME_TEST__!.getNodes()[idx];
    const rect = document.getElementById('game-canvas')!.getBoundingClientRect();
    return { wx: n.wx, wy: n.wy, wz: n.wz, left: rect.left, top: rect.top, width: rect.width, height: rect.height };
  }, tapTargetIdx);
  const hProj = projectWorldToScreen(holdInfo.wx, holdInfo.wy, holdInfo.wz, holdInfo.width / holdInfo.height);
  const hx = holdInfo.left + hProj.screenX * holdInfo.width;
  const hy = holdInfo.top + hProj.screenY * holdInfo.height;
  await page.mouse.move(hx, hy);
  await page.mouse.down();
  await page.waitForTimeout(320);
  await page.mouse.up();
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(4));
  expect((await page.evaluate((i) => window.__GAME_TEST__!.getNodes()[i].connected, tapTargetIdx))).toBe(1);

  await touchNodeAt(page, tapTargetIdx);
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(4));
  expect((await page.evaluate((i) => window.__GAME_TEST__!.getNodes()[i].connected, tapTargetIdx))).toBe(0);

  // Auto-Crossout setting toggle persists & updates simulation
  await page.evaluate(() => window.__GAME_TEST__!.openSheet('settings'));
  await expect(page.locator('#val-auto-crossout')).toHaveText('On');
  await page.click('#btn-toggle-auto-crossout');
  await expect(page.locator('#val-auto-crossout')).toHaveText('Off');
  expect((await page.evaluate(() => window.__GAME_TEST__!.getStoreSnapshot())).settings.autoCrossout).toBe(false);
  await page.click('#btn-toggle-auto-crossout');
  await expect(page.locator('#val-auto-crossout')).toHaveText('On');
  await page.evaluate(() => window.__GAME_TEST__!.openSheet('none'));

  // Visual-only Hint (place target gold star + remove wrong crimson prism), no hint banner text
  await page.click('#btn-hud-hint');
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(6));
  const afterHintSnap = await page.evaluate(() => window.__GAME_TEST__!.getSnapshot());
  expect(afterHintSnap.hintCount).toBe(1);
  expect(afterHintSnap.hintEdge).toBeGreaterThanOrEqual(0);
  await expect(page.locator('#hud-alert')).toBeHidden();
  const chHintPng = await page.screenshot({ path: testInfo.outputPath('chambers-hint.png') });
  expect(analyzePngPixels(chHintPng).contrastP95P05).toBeGreaterThan(0.15);
  expect(diffPngPct(chMobPng, chHintPng)).toBeGreaterThan(0.1);

  await page.click('#btn-hud-reset');
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(4));
  expect((await page.evaluate(() => window.__GAME_TEST__!.getSnapshot())).hintCount).toBe(0);
  await expect(page.locator('#hud-hinted')).toBeHidden();

  // Wrong-Prism crimson hint check (also clears HUD alert)
  let wrongCell = -1;
  for (let i = 0; i < lv1Nodes.length; i++) {
    if (lv1Nodes[i].kind === 0 && !lv1Sol[i]) {
      await page.evaluate((idx) => window.__GAME_TEST__!.tapNode(idx), i);
      if ((await page.evaluate((idx) => window.__GAME_TEST__!.getNodes()[idx].connected, i)) === 2) {
        wrongCell = i;
        break;
      }
    }
  }
  expect(wrongCell).toBeGreaterThanOrEqual(0);
  await page.click('#btn-hud-hint');
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(6));
  const wrongHintSnap = await page.evaluate(() => window.__GAME_TEST__!.getSnapshot());
  expect(wrongHintSnap.hintAction).toBe(2);
  expect(wrongHintSnap.hintEdge).toBe(wrongCell);
  await expect(page.locator('#hud-alert')).toBeHidden();
  await page.screenshot({ path: testInfo.outputPath('chambers-hint-wrong.png') });

  await page.click('#btn-hud-reset');
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(4));
  expect((await page.evaluate(() => window.__GAME_TEST__!.getSnapshot())).hintCount).toBe(0);
  await expect(page.locator('#hud-hinted')).toBeHidden();

  // Verify Rules sheet shows Chambers Deduction Guidelines (4 core deduction tips)
  await page.evaluate(() => window.__GAME_TEST__!.openSheet('rules'));
  await expect(page.locator('#sheet-rules')).toBeVisible();
  await expect(page.locator('#rules-tips-box')).toBeVisible();
  await expect(page.locator('#rules-tips-list li')).toHaveCount(4);
  await page.evaluate(() => window.__GAME_TEST__!.openSheet('none'));

  // Solve Level 1 cleanly with real 1-tap touch taps -> capture newly completed room highlight -> Next Level
  const initSatisfied = lv1Nodes.filter((n) => (n.flags & 2) !== 0).map((n) => n.index);
  let capturedRoomComplete = false;
  for (let i = 0; i < lv1Nodes.length; i++) {
    if (!lv1Sol[i]) continue;
    const mark = await page.evaluate((idx) => window.__GAME_TEST__!.getNodes()[idx].connected, i);
    if (mark === 2) continue;
    if (mark === 1) {
      await touchNodeAt(page, i);
    }
    await touchNodeAt(page, i);
    if (!capturedRoomComplete) {
      const roomDone = await page.evaluate((prev) => {
        const prevSet = new Set(prev);
        return window.__GAME_TEST__!.getNodes().some((n) => !prevSet.has(n.index) && (n.flags & 2) !== 0);
      }, initSatisfied);
      if (roomDone) {
        capturedRoomComplete = true;
        await page.evaluate(() => window.__GAME_TEST__!.stepTicks(4));
        await page.screenshot({ path: testInfo.outputPath('chambers-room-complete.png') });
      }
    }
  }
  expect(capturedRoomComplete).toBe(true);
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(120));
  expect((await page.evaluate(() => window.__GAME_TEST__!.getSnapshot())).phase).toBe('complete');
  await expect(page.locator('#sheet-complete')).toBeVisible();
  await expect(page.locator('#complete-badge')).toContainText('CLEAN SOLVE');
  await page.waitForTimeout(420);
  await page.click('#btn-next-level');
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(6));
  expect((await page.evaluate(() => window.__GAME_TEST__!.getSnapshot())).levelIndex).toBe(1);

  // Verify Tier 2 (Lv 26), Tier 3 (Lv 51), Tier 4 (Lv 76), and Daily (20261211)
  for (const [lvlIdx, minGrid] of [
    [25, 8],
    [50, 9],
    [75, 10],
  ] as const) {
    const tSnap = await page.evaluate((idx) => {
      window.__GAME_TEST__!.startLevel(idx);
      return window.__GAME_TEST__!.stepTicks(6);
    }, lvlIdx);
    expect(tSnap.gridCols).toBeGreaterThanOrEqual(minGrid);
    const props = await page.evaluate(() => window.__GAME_TEST__!.getProps());
    expect(props.length).toBeGreaterThan(0);
  }
  const dSnap = await page.evaluate(() => {
    window.__GAME_TEST__!.startDaily(20261211);
    return window.__GAME_TEST__!.stepTicks(6);
  });
  expect(dSnap.mode).toBe('daily');

  const mobDiag = await page.evaluate(() => window.__GAME_TEST__!.getRendererDiagnostics());
  expect(mobDiag?.validationErrors ?? []).toEqual([]);
  expect(errors).toEqual([]);

  // Desktop viewport (1280x800): Tier 4 framing, right-click ManualCross & keyboard shortcuts
  const dCtx = await browser.newContext({
    viewport: { width: 1280, height: 800 },
    deviceScaleFactor: 1,
    isMobile: false,
    hasTouch: false,
  });
  const dPage = await dCtx.newPage();
  const dErrors = attachRuntimeGuards(dPage);
  await dPage.goto('/');
  await dPage.waitForFunction(() => Boolean(window.__GAME_TEST__), null, { timeout: 25_000 });
  await dPage.evaluate(async () => {
    await window.__GAME_TEST__!.selectGame('chambers');
    window.__GAME_TEST__!.startLevel(75);
    await window.__GAME_TEST__!.stepTicks(6);
  });
  const chDeskPng = await dPage.screenshot({ path: testInfo.outputPath('chambers-desktop.png') });
  expect(analyzePngPixels(chDeskPng).contrastP95P05).toBeGreaterThan(0.15);

  const deskCell = await dPage.evaluate(() => {
    const nd = window.__GAME_TEST__!.getNodes().find((n) => n.kind === 0)!;
    const r = document.getElementById('game-canvas')!.getBoundingClientRect();
    return { index: nd.index, wx: nd.wx, wz: nd.wz, left: r.left, top: r.top, width: r.width, height: r.height };
  });
  const dProj = projectWorldToScreen(deskCell.wx, 0.04, deskCell.wz, deskCell.width / deskCell.height);
  const rx = deskCell.left + dProj.screenX * deskCell.width;
  const ry = deskCell.top + dProj.screenY * deskCell.height;
  await dPage.mouse.click(rx, ry, { button: 'right' });
  expect((await dPage.evaluate((i) => window.__GAME_TEST__!.getNodes()[i].connected, deskCell.index))).toBe(1);
  await dPage.mouse.click(rx, ry, { button: 'right' });
  expect((await dPage.evaluate((i) => window.__GAME_TEST__!.getNodes()[i].connected, deskCell.index))).toBe(0);

  await dPage.keyboard.press('h');
  expect((await dPage.evaluate(() => window.__GAME_TEST__!.getSnapshot())).hintCount).toBe(1);
  await dPage.keyboard.press('r');
  expect((await dPage.evaluate(() => window.__GAME_TEST__!.getSnapshot())).hintCount).toBe(0);

  expect(dErrors).toEqual([]);
  await dCtx.close();
});

test('Trails: mobile portrait & desktop framing, tap/drag/hold controls, visual-only Hint, sawtooth Tiers 1-4 & Daily', async ({
  page,
  browser,
}, testInfo) => {
  test.setTimeout(120_000);
  const errors = attachRuntimeGuards(page);

  await page.goto('/');
  await page.waitForFunction(() => Boolean(window.__GAME_TEST__), null, { timeout: 25_000 });
  await page.evaluate(async () => {
    await window.__GAME_TEST__!.selectGame('trails');
    window.__GAME_TEST__!.startLevel(0);
    await window.__GAME_TEST__!.stepTicks(6);
  });

  const initSnap = await page.evaluate(() => window.__GAME_TEST__!.getSnapshot());
  expect(await page.evaluate(() => window.__GAME_TEST__!.getActiveGameId())).toBe('trails');
  expect(initSnap.gridCols).toBe(3);
  expect(initSnap.phase).toBe('playing');

  // Verify 0-FPS idle at rest (Battery Saver pauses ambient motion)
  await page.evaluate(() => {
    window.__GAME_TEST__!.setBatterySaver(true);
    return window.__GAME_TEST__!.stepTicks(2);
  });
  await page.waitForTimeout(60);
  const f0 = await page.evaluate(() => window.__GAME_TEST__!.getRendererDiagnostics()!.renderedFrames);
  await page.waitForTimeout(450);
  const f1 = await page.evaluate(() => window.__GAME_TEST__!.getRendererDiagnostics()!.renderedFrames);
  expect(f1 - f0).toBe(0);

  const trMobPng = await page.screenshot({ path: testInfo.outputPath('trails-mobile.png') });
  expect(analyzePngPixels(trMobPng).contrastP95P05).toBeGreaterThan(0.15);

  // Solve telemetry for Level 1 & verify 1-tap Empty <-> Trail toggle
  const { nodes: lv1Nodes, edges: lv1Edges, props: lv1Props } = await page.evaluate(() => ({
    nodes: window.__GAME_TEST__!.getNodes(),
    edges: window.__GAME_TEST__!.getEdges(),
    props: window.__GAME_TEST__!.getProps(),
  }));
  const lv1Sol = solvePublicTrails(lv1Nodes, lv1Edges, lv1Props, initSnap.gridCols);
  const solEdgeIndices = lv1Edges.map((_, i) => i).filter((i) => lv1Sol[i]);
  expect(solEdgeIndices.length).toBeGreaterThanOrEqual(4);

  const tapEdgeIdx = solEdgeIndices[0];
  await touchEdgeAt(page, tapEdgeIdx);
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(10));
  expect((await page.evaluate((i) => window.__GAME_TEST__!.getEdges()[i].count, tapEdgeIdx))).toBe(1);

  await touchEdgeAt(page, tapEdgeIdx);
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(6));
  expect((await page.evaluate((i) => window.__GAME_TEST__!.getEdges()[i].count, tapEdgeIdx))).toBe(0);

  // Real pointer drag-to-trace across 2 adjacent solution edges grouped as 1 Undo step
  let dragE1 = -1;
  let dragE2 = -1;
  for (let i = 0; i < solEdgeIndices.length && dragE1 < 0; i++) {
    const ea = lv1Edges[solEdgeIndices[i]];
    for (let j = i + 1; j < solEdgeIndices.length; j++) {
      const eb = lv1Edges[solEdgeIndices[j]];
      if (ea.a === eb.a || ea.a === eb.b || ea.b === eb.a || ea.b === eb.b) {
        dragE1 = solEdgeIndices[i];
        dragE2 = solEdgeIndices[j];
        break;
      }
    }
  }
  expect(dragE1).toBeGreaterThanOrEqual(0);
  const dragCoords = await page.evaluate(
    ({ i1, i2 }) => {
      const e1 = window.__GAME_TEST__!.getEdges()[i1];
      const e2 = window.__GAME_TEST__!.getEdges()[i2];
      const r = document.getElementById('game-canvas')!.getBoundingClientRect();
      return {
        e1,
        e2,
        left: r.left,
        top: r.top,
        width: r.width,
        height: r.height,
        beforeUndos: window.__GAME_TEST__!.getSnapshot().undoCount,
      };
    },
    { i1: dragE1, i2: dragE2 },
  );
  const p1 = projectWorldToScreen(dragCoords.e1.midX, 0.04, dragCoords.e1.midZ, dragCoords.width / dragCoords.height);
  const p2 = projectWorldToScreen(dragCoords.e2.midX, 0.04, dragCoords.e2.midZ, dragCoords.width / dragCoords.height);
  const x1 = dragCoords.left + p1.screenX * dragCoords.width;
  const y1 = dragCoords.top + p1.screenY * dragCoords.height;
  const x2 = dragCoords.left + p2.screenX * dragCoords.width;
  const y2 = dragCoords.top + p2.screenY * dragCoords.height;
  await page.mouse.move(x1, y1);
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(2));
  await page.mouse.down();
  await page.mouse.move((x1 + x2) * 0.5, (y1 + y2) * 0.5, { steps: 2 });
  await page.mouse.move(x2, y2, { steps: 2 });
  await page.mouse.up();
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(6));
  const afterDrag = await page.evaluate(
    ({ i1, i2 }) => ({
      c1: window.__GAME_TEST__!.getEdges()[i1].count,
      c2: window.__GAME_TEST__!.getEdges()[i2].count,
      undos: window.__GAME_TEST__!.getSnapshot().undoCount,
    }),
    { i1: dragE1, i2: dragE2 },
  );
  expect(afterDrag.c1).toBe(1);
  expect(afterDrag.c2).toBe(1);
  expect(afterDrag.undos).toBe(dragCoords.beforeUndos + 1);

  await page.click('#btn-hud-undo');
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(6));
  const afterDragUndo = await page.evaluate(
    ({ i1, i2 }) => ({
      c1: window.__GAME_TEST__!.getEdges()[i1].count,
      c2: window.__GAME_TEST__!.getEdges()[i2].count,
    }),
    { i1: dragE1, i2: dragE2 },
  );
  expect(afterDragUndo.c1).toBe(0);
  expect(afterDragUndo.c2).toBe(0);

  // Real 260ms hold paints ManualCross (2), single tap clears back to Empty (0)
  await page.mouse.move(x1, y1);
  await page.mouse.down();
  await page.waitForTimeout(320);
  await page.mouse.up();
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(4));
  expect((await page.evaluate((i) => window.__GAME_TEST__!.getEdges()[i].count, dragE1))).toBe(2);
  await touchEdgeAt(page, dragE1);
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(4));
  expect((await page.evaluate((i) => window.__GAME_TEST__!.getEdges()[i].count, dragE1))).toBe(0);

  // Visual-only Hint (golden add + crimson wrong trail), no HUD banner text
  await page.click('#btn-hud-hint');
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(6));
  const addHintSnap = await page.evaluate(() => window.__GAME_TEST__!.getSnapshot());
  expect(addHintSnap.hintCount).toBe(1);
  expect(addHintSnap.hintEdge).toBeGreaterThanOrEqual(0);
  expect(addHintSnap.hintAction).toBe(1);
  await expect(page.locator('#hud-alert')).toBeHidden();
  const trHintPng = await page.screenshot({ path: testInfo.outputPath('trails-hint.png') });
  expect(diffPngPct(trMobPng, trHintPng)).toBeGreaterThan(0.05);

  await page.click('#btn-hud-reset');
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(4));
  expect((await page.evaluate(() => window.__GAME_TEST__!.getSnapshot())).hintCount).toBe(0);

  // Wrong-trail crimson hint check
  let wrongEdge = -1;
  for (let i = 0; i < lv1Edges.length; i++) {
    if (!lv1Edges[i].hasOverpass && !lv1Sol[i]) {
      await page.evaluate((idx) => window.__GAME_TEST__!.cycleEdge(idx), i);
      if ((await page.evaluate((idx) => window.__GAME_TEST__!.getEdges()[idx].count, i)) === 1) {
        wrongEdge = i;
        break;
      }
    }
  }
  expect(wrongEdge).toBeGreaterThanOrEqual(0);
  await page.click('#btn-hud-hint');
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(6));
  const remHintSnap = await page.evaluate(() => window.__GAME_TEST__!.getSnapshot());
  expect(remHintSnap.hintAction).toBe(2);
  expect(remHintSnap.hintEdge).toBe(wrongEdge);
  await expect(page.locator('#hud-alert')).toBeHidden();
  await page.screenshot({ path: testInfo.outputPath('trails-hint-wrong.png') });

  await page.click('#btn-hud-reset');
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(4));

  // Solve Level 1 cleanly with real touch taps -> completion modal -> Next Level unlocks Level 2
  for (const ei of solEdgeIndices) {
    await touchEdgeAt(page, ei);
  }
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(150));
  expect((await page.evaluate(() => window.__GAME_TEST__!.getSnapshot())).phase).toBe('complete');
  await expect(page.locator('#sheet-complete')).toBeVisible();
  await expect(page.locator('#complete-badge')).toContainText('CLEAN SOLVE');
  await page.screenshot({ path: testInfo.outputPath('trails-complete.png') });
  await page.waitForTimeout(420);
  await page.click('#btn-next-level');
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(6));
  expect((await page.evaluate(() => window.__GAME_TEST__!.getSnapshot())).levelIndex).toBe(1);

  // Verify sawtooth progression across Tiers 1..4 & Daily
  const lv18 = await page.evaluate(() => {
    window.__GAME_TEST__!.startLevel(17);
    return window.__GAME_TEST__!.stepTicks(6);
  });
  expect(lv18.gridCols).toBe(3);
  expect(lv18.mechMask).toBe(0);

  const lv35 = await page.evaluate(() => {
    window.__GAME_TEST__!.startLevel(34);
    return window.__GAME_TEST__!.stepTicks(6);
  });
  expect(lv35.gridCols).toBe(4);
  const lv35Props = await page.evaluate(() => window.__GAME_TEST__!.getProps());
  expect(lv35Props.some((p) => p.kind === 3)).toBe(true);
  await page.screenshot({ path: testInfo.outputPath('trails-tier2-beacons.png') });

  const lv51 = await page.evaluate(() => {
    window.__GAME_TEST__!.startLevel(50);
    return window.__GAME_TEST__!.stepTicks(6);
  });
  expect(lv51.gridCols).toBe(5);

  const lv76 = await page.evaluate(() => {
    window.__GAME_TEST__!.startLevel(75);
    return window.__GAME_TEST__!.stepTicks(6);
  });
  expect(lv76.gridCols).toBe(6);

  const lv93 = await page.evaluate(() => {
    window.__GAME_TEST__!.startLevel(92);
    return window.__GAME_TEST__!.stepTicks(6);
  });
  expect(lv93.gridCols).toBe(6);
  expect(lv93.mechMask).toBe(0);
  await page.screenshot({ path: testInfo.outputPath('trails-tier4-classic.png') });

  const dSnap = await page.evaluate(() => {
    window.__GAME_TEST__!.startDaily(20261211);
    return window.__GAME_TEST__!.stepTicks(6);
  });
  expect(dSnap.mode).toBe('daily');

  const mobDiag = await page.evaluate(() => window.__GAME_TEST__!.getRendererDiagnostics());
  expect(mobDiag?.validationErrors ?? []).toEqual([]);
  expect(errors).toEqual([]);

  // Desktop viewport (1280x800): Tier 4 6x6 framing, right-click ManualCross & keyboard shortcuts
  const dCtx = await browser.newContext({
    viewport: { width: 1280, height: 800 },
    deviceScaleFactor: 1,
    isMobile: false,
    hasTouch: false,
  });
  const dPage = await dCtx.newPage();
  const dErrors = attachRuntimeGuards(dPage);
  await dPage.goto('/');
  await dPage.waitForFunction(() => Boolean(window.__GAME_TEST__), null, { timeout: 25_000 });
  await dPage.evaluate(async () => {
    await window.__GAME_TEST__!.selectGame('trails');
    window.__GAME_TEST__!.startLevel(75);
    await window.__GAME_TEST__!.stepTicks(6);
  });
  const trDeskPng = await dPage.screenshot({ path: testInfo.outputPath('trails-desktop.png') });
  expect(analyzePngPixels(trDeskPng).contrastP95P05).toBeGreaterThan(0.15);

  const deskEdge = await dPage.evaluate(() => {
    const ed = window.__GAME_TEST__!.getEdges().find((e) => !e.hasOverpass)!;
    const r = document.getElementById('game-canvas')!.getBoundingClientRect();
    return { index: ed.index, wx: ed.midX, wz: ed.midZ, left: r.left, top: r.top, width: r.width, height: r.height };
  });
  const dProj = projectWorldToScreen(deskEdge.wx, 0.04, deskEdge.wz, deskEdge.width / deskEdge.height);
  const rx = deskEdge.left + dProj.screenX * deskEdge.width;
  const ry = deskEdge.top + dProj.screenY * deskEdge.height;
  await dPage.mouse.click(rx, ry, { button: 'right' });
  expect((await dPage.evaluate((i) => window.__GAME_TEST__!.getEdges()[i].count, deskEdge.index))).toBe(2);
  await dPage.mouse.click(rx, ry, { button: 'right' });
  expect((await dPage.evaluate((i) => window.__GAME_TEST__!.getEdges()[i].count, deskEdge.index))).toBe(0);

  await dPage.keyboard.press('h');
  expect((await dPage.evaluate(() => window.__GAME_TEST__!.getSnapshot())).hintCount).toBe(1);
  await dPage.keyboard.press('r');
  expect((await dPage.evaluate(() => window.__GAME_TEST__!.getSnapshot())).hintCount).toBe(0);

  expect(dErrors).toEqual([]);
  await dCtx.close();
});

test('Steps game (Mobile & Desktop): sculpted rooms, walls, chevrons, drag, hints, right-click × & 0 errors', async ({ page, browser }, testInfo) => {
  test.setTimeout(180_000);
  const errors = attachRuntimeGuards(page);

  await page.goto('/');
  await page.waitForFunction(() => Boolean(window.__GAME_TEST__), null, { timeout: 25_000 });
  await page.evaluate(async () => {
    await window.__GAME_TEST__!.selectGame('steps');
    window.__GAME_TEST__!.startLevel(0);
    window.__GAME_TEST__!.setBatterySaver(true);
    await window.__GAME_TEST__!.stepTicks(6);
  });
  expect(await page.evaluate(() => window.__GAME_TEST__!.getActiveGameId())).toBe('steps');

  // Tier 1 guided narrow strip: verify Start badge + Exit + contrast audit
  const stLv1 = await page.evaluate(() => ({
    snap: window.__GAME_TEST__!.getSnapshot(),
    props: window.__GAME_TEST__!.getProps(),
  }));
  expect(stLv1.snap.gridCols).toBe(2);
  expect(stLv1.props.some((p) => p.kind === 4)).toBe(true); // Exit doorway
  expect(stLv1.props.some((p) => p.kind === 5)).toBe(true); // Guided Start badge
  const stMobPng = await page.screenshot({ path: testInfo.outputPath('steps-mobile-lv1.png') });
  expect(analyzePngPixels(stMobPng).contrastP95P05).toBeGreaterThan(0.15);

  // Visual-only Hint highlights a forced connection with zero HUD hint text
  const hintSnap = await page.evaluate(() => {
    window.__GAME_TEST__!.hint();
    return window.__GAME_TEST__!.stepTicks(4);
  });
  expect(hintSnap.hintCount).toBe(1);
  expect(hintSnap.hintEdge).toBeGreaterThanOrEqual(0);
  expect(hintSnap.hintAction).toBe(1);
  await page.screenshot({ path: testInfo.outputPath('steps-hint.png') });

  // Tap/connect that hinted edge + one more step to verify remaining-moves tip badge & progress ring, then undo
  const afterEdge = await page.evaluate((eIdx) => {
    window.__GAME_TEST__!.cycleEdge(eIdx);
    return window.__GAME_TEST__!.stepTicks(6);
  }, hintSnap.hintEdge);
  expect(afterEdge.activeEdges).toBe(1);
  await page.screenshot({ path: testInfo.outputPath('steps-midplay.png') });

  const afterUndo = await page.evaluate(() => {
    window.__GAME_TEST__!.undo();
    return window.__GAME_TEST__!.stepTicks(4);
  });
  expect(afterUndo.activeEdges).toBe(0);

  // Tier 2 (Lv 34): Hollow Courtyard + Partition Walls (Start-free)
  const lv34 = await page.evaluate(async () => {
    window.__GAME_TEST__!.startLevel(33);
    return {
      snap: await window.__GAME_TEST__!.stepTicks(6),
      props: window.__GAME_TEST__!.getProps(),
    };
  });
  expect(lv34.snap.gridCols).toBe(5);
  expect(lv34.props.some((p) => p.kind === 2)).toBe(true); // Partition Wall
  expect(lv34.props.some((p) => p.kind === 5)).toBe(false); // Start-free
  await page.screenshot({ path: testInfo.outputPath('steps-tier2-courtyard.png') });

  // Tier 2 (Lv 35): real pointer drag from the `5` tile down 2 empty cells -> verify origin countdown, diamond tip, audio & release reset
  const lv35DragSetup = await page.evaluate(async () => {
    window.__GAME_TEST__!.startLevel(34);
    await window.__GAME_TEST__!.stepTicks(6);
    const nodes = window.__GAME_TEST__!.getNodes();
    const num5 = nodes.find((n) => n.kind === 1 && n.target === 5)!;
    const step1 = nodes.find((n) => n.col === num5.col && n.row === num5.row + 1)!;
    const step2 = nodes.find((n) => n.col === num5.col && n.row === num5.row + 2)!;
    const r = document.getElementById('game-canvas')!.getBoundingClientRect();
    const snap = window.__GAME_TEST__!.getSnapshot();
    return {
      num5,
      step1,
      step2,
      left: r.left,
      top: r.top,
      width: r.width,
      height: r.height,
      beforePrimary: snap.audio.primarySeq,
    };
  });
  const sAspect = lv35DragSetup.width / lv35DragSetup.height;
  const sp0 = projectWorldToScreen(lv35DragSetup.num5.wx, 0.04, lv35DragSetup.num5.wz, sAspect);
  const sp1 = projectWorldToScreen(lv35DragSetup.step1.wx, 0.04, lv35DragSetup.step1.wz, sAspect);
  const sp2 = projectWorldToScreen(lv35DragSetup.step2.wx, 0.04, lv35DragSetup.step2.wz, sAspect);
  await page.mouse.move(lv35DragSetup.left + sp0.screenX * lv35DragSetup.width, lv35DragSetup.top + sp0.screenY * lv35DragSetup.height);
  await page.mouse.down();
  await page.mouse.move(lv35DragSetup.left + sp1.screenX * lv35DragSetup.width, lv35DragSetup.top + sp1.screenY * lv35DragSetup.height, { steps: 3 });
  await page.mouse.move(lv35DragSetup.left + sp2.screenX * lv35DragSetup.width, lv35DragSetup.top + sp2.screenY * lv35DragSetup.height, { steps: 3 });
  const midDragSnap = await page.evaluate(() => window.__GAME_TEST__!.stepTicks(6));
  expect(midDragSnap.activeEdges).toBe(2);
  expect(midDragSnap.audio.primarySeq).toBe(lv35DragSetup.beforePrimary + 2);
  await page.screenshot({ path: testInfo.outputPath('steps-lv35-drag.png') });
  await page.mouse.up();
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(6));
  await page.screenshot({ path: testInfo.outputPath('steps-lv35-released.png') });

  // Tier 3 (Lv 59): Partition Walls + One-Way Chevrons
  const lv59 = await page.evaluate(async () => {
    window.__GAME_TEST__!.startLevel(58);
    return {
      snap: await window.__GAME_TEST__!.stepTicks(6),
      props: window.__GAME_TEST__!.getProps(),
    };
  });
  expect(lv59.props.some((p) => p.kind === 3)).toBe(true); // One-Way Chevron
  await page.screenshot({ path: testInfo.outputPath('steps-tier3-chevrons.png') });

  // Tier 4 (Lv 88): Sculpted 7x7 Master Courtyard
  const lv88 = await page.evaluate(() => {
    window.__GAME_TEST__!.startLevel(87);
    return window.__GAME_TEST__!.stepTicks(6);
  });
  expect(lv88.gridCols).toBe(7);
  expect(lv88.gridRows).toBe(7);
  await page.screenshot({ path: testInfo.outputPath('steps-tier4-master.png') });

  // Daily mode check
  const dSnap = await page.evaluate(() => {
    window.__GAME_TEST__!.startDaily(20261215);
    return window.__GAME_TEST__!.stepTicks(6);
  });
  expect(dSnap.mode).toBe('daily');

  const mobDiag = await page.evaluate(() => window.__GAME_TEST__!.getRendererDiagnostics());
  expect(mobDiag?.validationErrors ?? []).toEqual([]);
  expect(errors).toEqual([]);

  // Desktop viewport (1280x800): sculpted courtyard framing, right-click × mark & keyboard shortcuts
  const dCtx = await browser.newContext({
    viewport: { width: 1280, height: 800 },
    deviceScaleFactor: 1,
    isMobile: false,
    hasTouch: false,
  });
  const dPage = await dCtx.newPage();
  const dErrors = attachRuntimeGuards(dPage);
  await dPage.goto('/');
  await dPage.waitForFunction(() => Boolean(window.__GAME_TEST__), null, { timeout: 25_000 });
  await dPage.evaluate(async () => {
    await window.__GAME_TEST__!.selectGame('steps');
    window.__GAME_TEST__!.startLevel(87);
    await window.__GAME_TEST__!.stepTicks(6);
  });
  const stDeskPng = await dPage.screenshot({ path: testInfo.outputPath('steps-desktop.png') });
  expect(analyzePngPixels(stDeskPng).contrastP95P05).toBeGreaterThan(0.15);

  const deskEdge = await dPage.evaluate(() => {
    const ed = window.__GAME_TEST__!.getEdges().find((e) => e.count === 0)!;
    const r = document.getElementById('game-canvas')!.getBoundingClientRect();
    return { index: ed.index, wx: ed.midX, wz: ed.midZ, left: r.left, top: r.top, width: r.width, height: r.height };
  });
  const dProj = projectWorldToScreen(deskEdge.wx, 0.04, deskEdge.wz, deskEdge.width / deskEdge.height);
  const rx = deskEdge.left + dProj.screenX * deskEdge.width;
  const ry = deskEdge.top + dProj.screenY * deskEdge.height;
  await dPage.mouse.click(rx, ry, { button: 'right' });
  expect((await dPage.evaluate((i) => window.__GAME_TEST__!.getEdges()[i].count, deskEdge.index))).toBe(2);
  await dPage.mouse.click(rx, ry, { button: 'right' });
  expect((await dPage.evaluate((i) => window.__GAME_TEST__!.getEdges()[i].count, deskEdge.index))).toBe(0);

  await dPage.keyboard.press('h');
  expect((await dPage.evaluate(() => window.__GAME_TEST__!.getSnapshot())).hintCount).toBe(1);
  await dPage.keyboard.press('r');
  expect((await dPage.evaluate(() => window.__GAME_TEST__!.getSnapshot())).hintCount).toBe(0);

  expect(dErrors).toEqual([]);
  await dCtx.close();
});

test('German localization (de): browser auto-detection, live Settings switch, all sheets & zero mobile overflow', async ({
  browser,
}) => {
  const context = await browser.newContext({
    viewport: { width: 393, height: 852 },
    deviceScaleFactor: 3,
    isMobile: true,
    hasTouch: true,
    locale: 'de-DE',
  });
  const page = await context.newPage();
  const errors = attachRuntimeGuards(page);

  await page.goto('/');
  await page.waitForFunction(() => Boolean(window.__GAME_TEST__), null, { timeout: 25_000 });
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(6));

  // 1. Auto-detected German Hub onboarding & zero horizontal overflow
  expect(await page.evaluate(() => document.documentElement.lang)).toBe('de');
  expect(await page.title()).toContain('Raytracing-Rätsel');
  await expect(page.locator('#hub-profile-panel')).toContainText('Rätsel-Identität');
  await expect(page.locator('#hub-game-tabs')).toContainText('Brücken');
  await expect(page.locator('#hub-game-tabs')).toContainText('Kammern');
  await expect(page.locator('#hub-game-tabs')).toContainText('Pfade');
  await expect(page.locator('#hub-game-tabs')).toContainText('Schritte');
  expect(await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)).toBeLessThanOrEqual(1);

  // 2. Start Bridges and verify German HUD + mobile bounds / touch targets
  await page.click('#btn-hub-continue-bridges');
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(6));
  await expect(page.locator('#btn-hud-undo')).toHaveText('Zurück');
  await expect(page.locator('#btn-hud-reset')).toHaveText('Neustart');
  await expect(page.locator('#btn-hud-hint')).toHaveText('Tipp');
  await expect(page.locator('#btn-hud-levels')).toHaveText('Level');
  await expect(page.locator('#btn-hud-ranks')).toHaveText('Rangliste');
  await expect(page.locator('#hud-progress')).toContainText('fertig');

  const hudLayout = await page.evaluate(() => {
    const doc = document.documentElement;
    const btns = Array.from(document.querySelectorAll('#hud-bar button, #hud-actions button'))
      .filter((b) => !(b as HTMLElement).hidden && window.getComputedStyle(b).display !== 'none')
      .map((b) => {
        const r = b.getBoundingClientRect();
        return { id: b.id, left: r.left, right: r.right, height: r.height };
      });
    return {
      overflowX: doc.scrollWidth - window.innerWidth,
      overflowY: doc.scrollHeight - window.innerHeight,
      vw: window.innerWidth,
      btns,
    };
  });
  expect(hudLayout.overflowX).toBeLessThanOrEqual(1);
  expect(hudLayout.overflowY).toBeLessThanOrEqual(1);
  for (const b of hudLayout.btns) {
    expect(b.height, `German HUD button ${b.id} height`).toBeGreaterThanOrEqual(36);
    expect(b.left, `German HUD button ${b.id} left`).toBeGreaterThanOrEqual(0);
    expect(b.right, `German HUD button ${b.id} right`).toBeLessThanOrEqual(hudLayout.vw + 1);
  }

  // 3. Settings live switch: auto -> en -> de
  await page.evaluate(() => window.__GAME_TEST__!.openSheet('settings'));
  await expect(page.locator('#select-language')).toHaveValue('auto');
  await expect(page.locator('#val-audio')).toHaveText('Ein');

  await page.selectOption('#select-language', 'en');
  expect(await page.evaluate(() => document.documentElement.lang)).toBe('en');
  await expect(page.locator('#val-audio')).toHaveText('On');
  await expect(page.locator('#btn-hud-undo')).toHaveText('Undo');
  await expect(page.locator('#hud-progress')).toContainText('Done');

  await page.selectOption('#select-language', 'de');
  expect(await page.evaluate(() => document.documentElement.lang)).toBe('de');
  await expect(page.locator('#val-audio')).toHaveText('Ein');
  await expect(page.locator('#btn-hud-undo')).toHaveText('Zurück');
  await expect(page.locator('#hud-progress')).toContainText('fertig');
  expect(await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)).toBeLessThanOrEqual(1);

  // 4. Verify Levels, Rules, Profile/Sync, Leaderboard, and Feedback sheets in German
  await page.evaluate(() => window.__GAME_TEST__!.openSheet('levels'));
  await expect(page.locator('#sheet-levels')).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)).toBeLessThanOrEqual(1);

  await page.evaluate(() => window.__GAME_TEST__!.openSheet('rules'));
  await expect(page.locator('#rules-tips-box')).toContainText('Deduktions-Leitfaden');
  expect(await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)).toBeLessThanOrEqual(1);

  await page.evaluate(() => window.__GAME_TEST__!.openSheet('profile'));
  await page.click('#btn-gen-sync');
  await expect(page.locator('#sync-code-display')).toContainText('Offline- / Demo-Modus');
  expect(await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)).toBeLessThanOrEqual(1);

  await page.evaluate(() => window.__GAME_TEST__!.openSheet('leaderboard'));
  await expect(page.locator('#leaderboard-title')).toContainText('Ranglisten');
  expect(await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)).toBeLessThanOrEqual(1);

  await page.evaluate(() => window.__GAME_TEST__!.openSheet('feedback'));
  await expect(page.locator('#sheet-feedback')).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)).toBeLessThanOrEqual(1);

  // 5. Reload persists explicit 'de' preference
  await page.reload();
  await page.waitForFunction(() => Boolean(window.__GAME_TEST__), null, { timeout: 25_000 });
  const reloaded = await page.evaluate(() => ({
    langAttr: document.documentElement.lang,
    storedLang: window.__GAME_TEST__!.getStoreSnapshot().settings.language,
    undoLabel: document.getElementById('btn-hud-undo')?.textContent,
  }));
  expect(reloaded.langAttr).toBe('de');
  expect(reloaded.storedLang).toBe('de');
  expect(reloaded.undoLabel).toBe('Zurück');

  const diag = await page.evaluate(() => window.__GAME_TEST__!.getRendererDiagnostics());
  expect(diag?.validationErrors ?? []).toEqual([]);
  expect(errors).toEqual([]);
  await context.close();
});
