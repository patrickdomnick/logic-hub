import fs from 'node:fs';
import path from 'node:path';
import { expect, test } from '@playwright/test';
import { projectWorldToScreen } from '../../src/camera';
import { analyzePngPixels, diffPngPct } from './pixel-audit';
import { solvePublicBoard } from './solve-public';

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

test('Autonomous AI Playtest & Feedback Report (all tiers, endless, daily, themes, solar, 0-FPS idle)', async ({ page }) => {
  test.setTimeout(300_000);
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

  const levels: LevelReport[] = [];
  for (const [label, idx] of [
    ['Tier 1 (Lv 1)', 0],
    ['Tier 2 Roadblocks (Lv 26)', 25],
    ['Tier 3 Overpasses (Lv 51)', 50],
    ['Tier 4 Combined (Lv 76)', 75],
    ['Endless (Lv 101)', 100],
  ] as const) {
    await page.evaluate((i) => {
      window.__GAME_TEST__!.startLevel(i);
      return window.__GAME_TEST__!.stepTicks(6);
    }, idx);
    levels.push(await playBoardToCompletion(label));
  }

  await page.evaluate(() => {
    window.__GAME_TEST__!.startDaily(20261210);
    return window.__GAME_TEST__!.stepTicks(6);
  });
  levels.push(await playBoardToCompletion('Daily 20261210'));

  // Audit all 4 visual palettes
  const themeAudits: ThemeAudit[] = [];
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
    themeAudits.push({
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
  const solarAudits: SolarAudit[] = [];
  for (const hr of [6, 13, 19, 23]) {
    await page.evaluate((h) => {
      window.__GAME_TEST__!.setSolarHour(h);
      return window.__GAME_TEST__!.stepTicks(4);
    }, hr);
    const png = await page.screenshot({ path: path.join(SHOT_DIR, `solar-${hr}.png`) });
    const metrics = analyzePngPixels(png);
    solarAudits.push({
      hour: hr,
      meanLuma: Number(metrics.meanLuma.toFixed(3)),
      contrastP95P05: Number(metrics.contrastP95P05.toFixed(3)),
      diffFromMiddayPct: Number(diffPngPct(middayPng, png).toFixed(2)),
    });
  }

  // Idle battery audit after Hint pulse settles
  await page.evaluate(() => {
    window.__GAME_TEST__!.startLevel(0);
    window.__GAME_TEST__!.hint();
    return window.__GAME_TEST__!.stepTicks(240);
  });
  const beforeIdleFrames = await page.evaluate(() => window.__GAME_TEST__!.getRendererDiagnostics()!.renderedFrames);
  await page.waitForTimeout(500);
  const afterIdleFrames = await page.evaluate(() => window.__GAME_TEST__!.getRendererDiagnostics()!.renderedFrames);
  const idleWakeFrames = afterIdleFrames - beforeIdleFrames;

  const diag = await page.evaluate(() => window.__GAME_TEST__!.getRendererDiagnostics());
  const findings: string[] = [];
  for (const lvl of levels) {
    if (lvl.successfulTaps < lvl.attemptedTaps) {
      findings.push(`[Raycast] ${lvl.label}: ${lvl.attemptedTaps - lvl.successfulTaps}/${lvl.attemptedTaps} touch taps missed.`);
    }
    if (!lvl.settledAfterWin) {
      findings.push(`[Battery] ${lvl.label}: simulation did not settle after completion.`);
    }
  }
  for (const th of themeAudits) {
    if (th.contrastP95P05 < 0.14) {
      findings.push(`[Visuals] Theme ${th.themeIdx} contrast is low (${th.contrastP95P05}).`);
    }
  }
  if (idleWakeFrames > 0) {
    findings.push(`[Battery] Renderer drew ${idleWakeFrames} extra frame(s) during 500ms idle window.`);
  }
  if (runtimeErrors.length > 0) {
    findings.push(`[Stability] ${runtimeErrors.length} runtime error(s): ${runtimeErrors.join('; ')}`);
  }

  const report = {
    generatedAt: new Date().toISOString(),
    renderer: diag,
    levels,
    themeAudits,
    solarAudits,
    idleWakeFrames,
    runtimeErrors,
    findings,
  };
  fs.writeFileSync(path.join(REPORT_DIR, 'ai-playtest-report.json'), JSON.stringify(report, null, 2));

  const mdLines = [
    '# AI Autonomous Playtest & Feedback Report (Logic Hub · Bridges)',
    '',
    `- **Generated**: ${report.generatedAt}`,
    `- **Renderer**: ${diag?.width}×${diag?.height} (DPR ${diag?.dpr}, lastFrame ${diag?.lastFrameMs.toFixed(2)} ms, validationErrors=${diag?.validationErrors.length ?? 0})`,
    `- **Idle 0-FPS Check (500ms)**: ${idleWakeFrames} extra frames`,
    `- **Runtime Errors**: ${runtimeErrors.length}`,
    '',
    '## Gameplay & Raycast Tap Accuracy',
    '',
    '| Board | Grid | Bridges Placed | Touch Hit Rate | Settled |',
    '| :--- | :---: | :---: | :---: | :---: |',
    ...levels.map(
      (l) => `| ${l.label} | ${l.grid} | ${l.edgesPlaced} | ${l.successfulTaps}/${l.attemptedTaps} | ${l.settledAfterWin ? 'Yes' : 'No'} |`,
    ),
    '',
    '## Visual Themes Audit',
    '',
    '| Theme | Mean Luma | Contrast (P95-P05) | Saturation | Diff vs Prev |',
    '| :--- | ---: | ---: | ---: | ---: |',
    ...themeAudits.map(
      (t) => `| Theme ${t.themeIdx} | ${t.meanLuma} | ${t.contrastP95P05} | ${t.meanSaturation} | ${t.diffFromPrevPct}% |`,
    ),
    '',
    '## Solar Lighting Drift Audit',
    '',
    '| Hour | Mean Luma | Contrast | Diff vs 13:00 |',
    '| :---: | ---: | ---: | ---: |',
    ...solarAudits.map((s) => `| ${String(s.hour).padStart(2, '0')}:00 | ${s.meanLuma} | ${s.contrastP95P05} | ${s.diffFromMiddayPct}% |`),
    '',
    '## Actionable Feedback & Findings',
    '',
    ...(findings.length === 0 ? ['- No issues flagged! All boards solved with 100% raycast accuracy, crisp contrast, and 0 idle frames.'] : findings.map((f) => `- ${f}`)),
    '',
  ];
  fs.writeFileSync(path.join(REPORT_DIR, 'ai-playtest-report.md'), mdLines.join('\n'));

  expect(runtimeErrors).toEqual([]);
  expect(idleWakeFrames).toBe(0);
  expect(levels.every((l) => l.successfulTaps === l.attemptedTaps)).toBe(true);
});
