import fs from 'node:fs';
import path from 'node:path';
import { expect, test } from '@playwright/test';
import { projectWorldToScreen } from '../../src/camera';
import { analyzePngPixels, diffPngPct } from './pixel-audit';
import { solvePublicBoard, solvePublicChambers } from './solve-public';

const REPORT_DIR = path.resolve(process.cwd(), 'test-results');
const SHOT_DIR = path.join(REPORT_DIR, 'ai-playtest');

interface LevelReport {
  label: string;
  mode: string;
  grid: string;
  edgesPlaced: number;
  attemptedTaps: number;
  successfulTaps: number;
  settledAfterWin: boolean;
}

interface ThemeAudit {
  themeIdx: number;
  meanLuma: number;
  contrastP95P05: number;
  meanSaturation: number;
  diffFromPrevPct: number;
}

interface SolarAudit {
  hour: number;
  meanLuma: number;
  contrastP95P05: number;
  diffFromMiddayPct: number;
}

test.describe.configure({ mode: 'serial' });

const sharedLevels: LevelReport[] = [];
const sharedThemes: ThemeAudit[] = [];
const sharedSolar: SolarAudit[] = [];
const sharedErrors: string[] = [];
let sharedIdleWakeFrames = 0;
let sharedDiag: Awaited<ReturnType<NonNullable<Window['__GAME_TEST__']>['getRendererDiagnostics']>> = null;

test('Autonomous AI Playtest · Game #1 Bridges (tiers 1-4, endless, daily, themes, solar, 0-FPS idle)', async ({ page }) => {
  test.setTimeout(480_000);
  fs.mkdirSync(SHOT_DIR, { recursive: true });
  const runtimeErrors: string[] = [];
  page.on('console', (msg) => {
    if (msg.type() === 'error') runtimeErrors.push(`console.error: ${msg.text()}`);
  });
  page.on('pageerror', (err) => runtimeErrors.push(`pageerror: ${err.message}`));

  await page.goto('/');
  await page.waitForFunction(() => Boolean(window.__GAME_TEST__), null, { timeout: 25_000 });
  await page.evaluate(() => window.__GAME_TEST__!.stepTicks(6));

  async function realTouchNode(nodeIdx: number): Promise<void> {
    const info = await page.evaluate((idx) => {
      const n = window.__GAME_TEST__!.getNodes()[idx];
      const r = document.getElementById('game-canvas')!.getBoundingClientRect();
      return { wx: n.wx, wy: n.wy, wz: n.wz, left: r.left, top: r.top, width: r.width, height: r.height };
    }, nodeIdx);
    const proj = projectWorldToScreen(info.wx, info.wy, info.wz, info.width / info.height);
    await page.touchscreen.tap(info.left + proj.screenX * info.width, info.top + proj.screenY * info.height);
  }

  async function playBoardToCompletion(label: string): Promise<LevelReport> {
    const { nodes, edges, props } = await page.evaluate(() => ({
      nodes: window.__GAME_TEST__!.getNodes(),
      edges: window.__GAME_TEST__!.getEdges(),
      props: window.__GAME_TEST__!.getProps(),
    }));
    const sol = solvePublicBoard(nodes, edges, props);
    let attemptedTaps = 0;
    let successfulTaps = 0;

    for (let ei = 0; ei < edges.length; ei++) {
      const targetCnt = sol[ei];
      for (let k = 0; k < targetCnt; k++) {
        attemptedTaps++;
        const before = (await page.evaluate(() => window.__GAME_TEST__!.getSnapshot())).activeEdges;
        await realTouchNode(edges[ei].a);
        await realTouchNode(edges[ei].b);
        const after = (await page.evaluate(() => window.__GAME_TEST__!.getSnapshot())).activeEdges;
        if (after > before) {
          successfulTaps++;
        } else {
          await page.evaluate(({ a, b }) => window.__GAME_TEST__!.cycleEdgeByNodes(a, b), {
            a: edges[ei].a,
            b: edges[ei].b,
          });
        }
      }
    }

    const endSnap = await page.evaluate(() => window.__GAME_TEST__!.stepTicks(160));
    return {
      label,
      mode: endSnap.mode,
      grid: `${endSnap.gridCols}×${endSnap.gridRows}`,
      edgesPlaced: endSnap.activeEdges,
      attemptedTaps,
      successfulTaps,
      settledAfterWin: endSnap.isSettled,
    };
  }

  for (const [label, idx] of [
    ['Bridges Tier 1 (Lv 1)', 0],
    ['Bridges Tier 2 Roadblocks (Lv 26)', 25],
    ['Bridges Tier 3 Overpasses (Lv 51)', 50],
    ['Bridges Tier 4 Combined (Lv 76)', 75],
    ['Bridges Endless (Lv 101)', 100],
  ] as const) {
    await page.evaluate((i) => {
      window.__GAME_TEST__!.startLevel(i);
      return window.__GAME_TEST__!.stepTicks(6);
    }, idx);
    sharedLevels.push(await playBoardToCompletion(label));
  }

  await page.evaluate(() => {
    window.__GAME_TEST__!.startDaily(20261210);
    return window.__GAME_TEST__!.stepTicks(6);
  });
  sharedLevels.push(await playBoardToCompletion('Bridges Daily 20261210'));

  // Audit all 4 visual palettes
  let prevThemePng: Buffer | null = null;
  await page.evaluate(() => {
    window.__GAME_TEST__!.startLevel(25);
    window.__GAME_TEST__!.setSolarHour(13);
    return window.__GAME_TEST__!.stepTicks(6);
  });
  for (let tIdx = 0; tIdx < 4; tIdx++) {
    await page.evaluate((ti) => {
      window.__GAME_TEST__!.setTheme(ti);
      return window.__GAME_TEST__!.stepTicks(4);
    }, tIdx);
    const png = await page.screenshot({ path: path.join(SHOT_DIR, `theme-${tIdx}.png`) });
    const metrics = analyzePngPixels(png);
    sharedThemes.push({
      themeIdx: tIdx,
      meanLuma: Number(metrics.meanLuma.toFixed(3)),
      contrastP95P05: Number(metrics.contrastP95P05.toFixed(3)),
      meanSaturation: Number(metrics.meanSaturation.toFixed(3)),
      diffFromPrevPct: prevThemePng ? Number(diffPngPct(prevThemePng, png).toFixed(2)) : 0,
    });
    prevThemePng = png;
  }

  // Audit 24h Solar Lighting mood transitions
  await page.evaluate(() => {
    window.__GAME_TEST__!.setTheme(0);
    window.__GAME_TEST__!.setSolarHour(13);
    return window.__GAME_TEST__!.stepTicks(4);
  });
  const middayPng = await page.screenshot({ path: path.join(SHOT_DIR, 'solar-13.png') });
  for (const hr of [6, 13, 19, 23]) {
    await page.evaluate((h) => {
      window.__GAME_TEST__!.setSolarHour(h);
      return window.__GAME_TEST__!.stepTicks(4);
    }, hr);
    const png = await page.screenshot({ path: path.join(SHOT_DIR, `solar-${hr}.png`) });
    const metrics = analyzePngPixels(png);
    sharedSolar.push({
      hour: hr,
      meanLuma: Number(metrics.meanLuma.toFixed(3)),
      contrastP95P05: Number(metrics.contrastP95P05.toFixed(3)),
      diffFromMiddayPct: Number(diffPngPct(middayPng, png).toFixed(2)),
    });
  }

  await page.evaluate(() => {
    window.__GAME_TEST__!.setBatterySaver(true);
    window.__GAME_TEST__!.startLevel(0);
    window.__GAME_TEST__!.hint();
    return window.__GAME_TEST__!.stepTicks(240);
  });
  const beforeIdleFrames = await page.evaluate(() => window.__GAME_TEST__!.getRendererDiagnostics()!.renderedFrames);
  await page.waitForTimeout(500);
  const afterIdleFrames = await page.evaluate(() => window.__GAME_TEST__!.getRendererDiagnostics()!.renderedFrames);
  sharedIdleWakeFrames += afterIdleFrames - beforeIdleFrames;
  sharedErrors.push(...runtimeErrors);
  expect(runtimeErrors).toEqual([]);
});

test('Autonomous AI Playtest · Game #2 Chambers (tiers 1-4, endless, daily, 0-FPS idle & report)', async ({ page }) => {
  test.setTimeout(480_000);
  fs.mkdirSync(SHOT_DIR, { recursive: true });
  const runtimeErrors: string[] = [];
  page.on('console', (msg) => {
    if (msg.type() === 'error') runtimeErrors.push(`console.error: ${msg.text()}`);
  });
  page.on('pageerror', (err) => runtimeErrors.push(`pageerror: ${err.message}`));

  await page.goto('/');
  await page.waitForFunction(() => Boolean(window.__GAME_TEST__), null, { timeout: 25_000 });
  await page.evaluate(async () => {
    await window.__GAME_TEST__!.selectGame('chambers');
    await window.__GAME_TEST__!.stepTicks(6);
  });

  async function realTouchNode(nodeIdx: number): Promise<void> {
    const info = await page.evaluate((idx) => {
      const n = window.__GAME_TEST__!.getNodes()[idx];
      const r = document.getElementById('game-canvas')!.getBoundingClientRect();
      return { wx: n.wx, wy: n.wy, wz: n.wz, left: r.left, top: r.top, width: r.width, height: r.height };
    }, nodeIdx);
    const proj = projectWorldToScreen(info.wx, info.wy, info.wz, info.width / info.height);
    await page.touchscreen.tap(info.left + proj.screenX * info.width, info.top + proj.screenY * info.height);
  }

  async function playChambersToCompletion(label: string, shotFile?: string): Promise<LevelReport> {
    const snap0 = await page.evaluate(() => window.__GAME_TEST__!.getSnapshot());
    const { nodes, props } = await page.evaluate(() => ({
      nodes: window.__GAME_TEST__!.getNodes(),
      props: window.__GAME_TEST__!.getProps(),
    }));
    const sol = solvePublicChambers(nodes, props, snap0.gridCols);
    let attemptedTaps = 0;
    let successfulTaps = 0;

    const targetCells = sol.map((v, i) => (v ? i : -1)).filter((i) => i >= 0);
    const shotMidIdx = Math.floor(targetCells.length / 2);

    for (let k = 0; k < targetCells.length; k++) {
      const i = targetCells[k];
      const curMark = await page.evaluate((idx) => window.__GAME_TEST__!.getNodes()[idx].connected, i);
      if (curMark === 1) {
        attemptedTaps++;
        await realTouchNode(i);
      }
      if (curMark !== 2) {
        attemptedTaps++;
        await realTouchNode(i);
        const nextMark = await page.evaluate((idx) => window.__GAME_TEST__!.getNodes()[idx].connected, i);
        if (nextMark === 2) {
          successfulTaps++;
        } else {
          await page.evaluate((idx) => window.__GAME_TEST__!.tapNode(idx), i);
        }
      }
      if (shotFile && k === shotMidIdx) {
        await page.evaluate(() => window.__GAME_TEST__!.stepTicks(14));
        const png = await page.screenshot({ path: path.join(SHOT_DIR, shotFile) });
        if (analyzePngPixels(png).contrastP95P05 < 0.14) {
          runtimeErrors.push(`Low contrast on ${shotFile}`);
        }
      }
    }

    const endSnap = await page.evaluate(() => window.__GAME_TEST__!.stepTicks(160));
    return {
      label,
      mode: endSnap.mode,
      grid: `${endSnap.gridCols}×${endSnap.gridRows}`,
      edgesPlaced: endSnap.progressDone,
      attemptedTaps,
      successfulTaps,
      settledAfterWin: endSnap.isSettled,
    };
  }

  for (const [label, idx, shotFile] of [
    ['Chambers Tier 1 (Lv 1)', 0, undefined],
    ['Chambers Tier 2 Pillars (Lv 26)', 25, 'chambers-tier2.png'],
    ['Chambers Tier 3 Special 1/3 (Lv 51)', 50, 'chambers-tier3.png'],
    ['Chambers Tier 4 Linked Pads (Lv 76)', 75, 'chambers-tier4.png'],
    ['Chambers Endless (Lv 101)', 100, undefined],
  ] as const) {
    await page.evaluate((i) => {
      window.__GAME_TEST__!.startLevel(i);
      return window.__GAME_TEST__!.stepTicks(6);
    }, idx);
    sharedLevels.push(await playChambersToCompletion(label, shotFile));
  }

  await page.evaluate(() => {
    window.__GAME_TEST__!.startDaily(20261210);
    return window.__GAME_TEST__!.stepTicks(6);
  });
  sharedLevels.push(await playChambersToCompletion('Chambers Daily 20261210'));

  await page.evaluate(() => {
    window.__GAME_TEST__!.setBatterySaver(true);
    window.__GAME_TEST__!.startLevel(0);
    window.__GAME_TEST__!.hint();
    return window.__GAME_TEST__!.stepTicks(240);
  });
  const chIdleStart = await page.evaluate(() => window.__GAME_TEST__!.getRendererDiagnostics()!.renderedFrames);
  await page.waitForTimeout(500);
  const chIdleEnd = await page.evaluate(() => window.__GAME_TEST__!.getRendererDiagnostics()!.renderedFrames);
  sharedIdleWakeFrames += chIdleEnd - chIdleStart;
  sharedErrors.push(...runtimeErrors);
  sharedDiag = await page.evaluate(() => window.__GAME_TEST__!.getRendererDiagnostics());

  const findings: string[] = [];
  for (const lvl of sharedLevels) {
    if (lvl.successfulTaps < lvl.attemptedTaps) {
      findings.push(`[Raycast] ${lvl.label}: ${lvl.attemptedTaps - lvl.successfulTaps}/${lvl.attemptedTaps} touch taps missed.`);
    }
    if (!lvl.settledAfterWin) {
      findings.push(`[Battery] ${lvl.label}: simulation did not settle after completion.`);
    }
  }
  for (const th of sharedThemes) {
    if (th.contrastP95P05 < 0.14) {
      findings.push(`[Visuals] Theme ${th.themeIdx} contrast is low (${th.contrastP95P05}).`);
    }
  }
  if (sharedIdleWakeFrames > 0) {
    findings.push(`[Battery] Renderer drew ${sharedIdleWakeFrames} extra frame(s) during 500ms idle window.`);
  }
  if (sharedErrors.length > 0) {
    findings.push(`[Stability] ${sharedErrors.length} runtime error(s): ${sharedErrors.join('; ')}`);
  }

  const report = {
    generatedAt: new Date().toISOString(),
    renderer: sharedDiag,
    levels: sharedLevels,
    themeAudits: sharedThemes,
    solarAudits: sharedSolar,
    idleWakeFrames: sharedIdleWakeFrames,
    runtimeErrors: sharedErrors,
    findings,
  };
  fs.writeFileSync(path.join(REPORT_DIR, 'ai-playtest-report.json'), JSON.stringify(report, null, 2));

  const mdLines = [
    '# AI Autonomous Playtest & Feedback Report (Logic Hub · Bridges & Chambers)',
    '',
    `- **Generated**: ${report.generatedAt}`,
    `- **Renderer**: ${sharedDiag?.width}×${sharedDiag?.height} (DPR ${sharedDiag?.dpr}, lastFrame ${sharedDiag?.lastFrameMs.toFixed(2)} ms, validationErrors=${sharedDiag?.validationErrors.length ?? 0})`,
    `- **Idle 0-FPS Check (500ms per game)**: ${sharedIdleWakeFrames} extra frames`,
    `- **Runtime Errors**: ${sharedErrors.length}`,
    '',
    '## Gameplay & Raycast Tap Accuracy',
    '',
    '| Board | Grid | Placements | Touch Hit Rate | Settled |',
    '| :--- | :---: | :---: | :---: | :---: |',
    ...sharedLevels.map(
      (l) => `| ${l.label} | ${l.grid} | ${l.edgesPlaced} | ${l.successfulTaps}/${l.attemptedTaps} | ${l.settledAfterWin ? 'Yes' : 'No'} |`,
    ),
    '',
    '## Visual Themes Audit',
    '',
    '| Theme | Mean Luma | Contrast (P95-P05) | Saturation | Diff vs Prev |',
    '| :--- | ---: | ---: | ---: | ---: |',
    ...sharedThemes.map(
      (t) => `| Theme ${t.themeIdx} | ${t.meanLuma} | ${t.contrastP95P05} | ${t.meanSaturation} | ${t.diffFromPrevPct}% |`,
    ),
    '',
    '## Solar Lighting Drift Audit',
    '',
    '| Hour | Mean Luma | Contrast | Diff vs 13:00 |',
    '| :---: | ---: | ---: | ---: |',
    ...sharedSolar.map((s) => `| ${String(s.hour).padStart(2, '0')}:00 | ${s.meanLuma} | ${s.contrastP95P05} | ${s.diffFromMiddayPct}% |`),
    '',
    '## Actionable Feedback & Findings',
    '',
    ...(findings.length === 0 ? ['- No issues flagged! All boards solved with 100% raycast accuracy, crisp contrast, and 0 idle frames.'] : findings.map((f) => `- ${f}`)),
    '',
  ];
  fs.writeFileSync(path.join(REPORT_DIR, 'ai-playtest-report.md'), mdLines.join('\n'));

  expect(sharedErrors).toEqual([]);
  expect(sharedIdleWakeFrames).toBe(0);
  expect(sharedLevels.every((l) => l.successfulTaps === l.attemptedTaps)).toBe(true);
});
