#!/usr/bin/env node
/**
 * Fast fail-early contract & pitfall guard (< 100ms).
 * Catches ABI drift across Go/TS/WGSL plugins, WGSL reserved keywords,
 * double-gamma regressions, accidental visual spoilers, broken relative PWA paths,
 * i18n key drift, curated seed count parity, Release Please version parity, and file sizes.
 */
import fs from 'node:fs';
import path from 'node:path';

const ROOT = process.cwd();
const errors = [];

function readText(relPath) {
  return fs.readFileSync(path.join(ROOT, relPath), 'utf8');
}

function extractConst(src, name) {
  const m = src.match(new RegExp(`\\b${name}\\s*=\\s*(\\d+)`));
  return m ? Number(m[1]) : null;
}

// 1. Go <-> TypeScript <-> WGSL SceneData Float Count ABI Parity (per game plugin)
const commonWgsl = readText('src/renderer/common.wgsl');
const bridgesTypes = readText('sim/games/bridges/types.go');
const bridgesIndex = readText('src/games/bridges/index.ts');
const bridgesWgsl = readText('src/games/bridges/shader.wgsl');

function checkWgslStructFloats(wgslSrc, relPath, expectedFloats, structPattern) {
  const structMatch = wgslSrc.match(/struct\s+SceneData\s*\{([\s\S]*?)\};/);
  if (!structMatch) {
    errors.push(`ABI check failed: struct SceneData not found in ${relPath}.`);
    return;
  }
  let wgslFloats = 0;
  for (const rawLine of structMatch[1].split('\n')) {
    const line = rawLine.replace(/\/\/.*$/, '').trim();
    if (!line) continue;
    if (/:\s*vec4<f32>/.test(line)) {
      wgslFloats += 4;
    } else {
      const arrVec4 = line.match(/:\s*array<vec4<f32>,\s*(\d+)>/);
      const arrStruct = line.match(structPattern);
      if (arrVec4) wgslFloats += 4 * Number(arrVec4[1]);
      else if (arrStruct) wgslFloats += 8 * Number(arrStruct[1]);
    }
  }
  if (wgslFloats !== expectedFloats) {
    errors.push(`ABI mismatch: Go/TS expects ${expectedFloats} floats, ${relPath} SceneData sums to ${wgslFloats}.`);
  }
}

const goHeader = extractConst(bridgesTypes, 'SceneHeaderFloats');
const goMaxNodes = extractConst(bridgesTypes, 'MaxNodes');
const goMaxEdges = extractConst(bridgesTypes, 'MaxEdges');
const goMaxProps = extractConst(bridgesTypes, 'MaxProps');

if ([goHeader, goMaxNodes, goMaxEdges, goMaxProps].some((v) => v === null)) {
  errors.push('ABI check failed: missing Go scene layout constants in sim/games/bridges/types.go.');
} else {
  const goSceneFloats = goHeader + 6 * 4 + goMaxNodes * 8 + goMaxEdges * 8 + goMaxProps * 8;
  const tsFloats = extractConst(bridgesIndex, 'BRIDGES_SCENE_FLOATS');
  if (tsFloats !== goSceneFloats) {
    errors.push(`ABI mismatch: sim/games/bridges/types.go packs ${goSceneFloats} floats, src/games/bridges/index.ts declares ${tsFloats}.`);
  }
  checkWgslStructFloats(bridgesWgsl, 'src/games/bridges/shader.wgsl', goSceneFloats, /:\s*array<(?:NodeItem|EdgeItem|PropItem),\s*(\d+)>/);
}

const chambersTypes = readText('sim/games/chambers/types.go');
const chambersIndex = readText('src/games/chambers/index.ts');
const chambersWgsl = readText('src/games/chambers/shader.wgsl');
const chHeader = extractConst(chambersTypes, 'SceneHeaderFloats');
const chMaxRooms = extractConst(chambersTypes, 'MaxRooms');
const chMaxGridDim = extractConst(chambersTypes, 'MaxGridDim');
const chMaxCells = chMaxGridDim !== null ? chMaxGridDim * chMaxGridDim : null;
if ([chHeader, chMaxRooms, chMaxCells].some((v) => v === null)) {
  errors.push('ABI check failed: missing Go scene layout constants in sim/games/chambers/types.go.');
} else {
  const chSceneFloats = chHeader + 6 * 4 + 6 * 4 + chMaxRooms * 4 + chMaxCells * 8;
  const chTsFloats = extractConst(chambersIndex, 'CHAMBERS_SCENE_FLOATS');
  if (chTsFloats !== chSceneFloats) {
    errors.push(`ABI mismatch: sim/games/chambers/types.go packs ${chSceneFloats} floats, src/games/chambers/index.ts declares ${chTsFloats}.`);
  }
  checkWgslStructFloats(chambersWgsl, 'src/games/chambers/shader.wgsl', chSceneFloats, /:\s*array<CellItem,\s*(\d+)>/);
}

const trailsTypes = readText('sim/games/trails/types.go');
const trailsIndex = readText('src/games/trails/index.ts');
const trailsWgsl = readText('src/games/trails/shader.wgsl');
const trHeader = extractConst(trailsTypes, 'SceneHeaderFloats');
const trMaxGridDim = extractConst(trailsTypes, 'MaxGridDim');
const trMaxCells = trMaxGridDim !== null ? trMaxGridDim * trMaxGridDim : null;
const trMaxVerts = trMaxGridDim !== null ? (trMaxGridDim + 1) * (trMaxGridDim + 1) : null;
const trMaxEdges = trMaxGridDim !== null ? 2 * trMaxGridDim * (trMaxGridDim + 1) : null;
if ([trHeader, trMaxCells, trMaxVerts, trMaxEdges].some((v) => v === null)) {
  errors.push('ABI check failed: missing Go scene layout constants in sim/games/trails/types.go.');
} else {
  const trSceneFloats = trHeader + 6 * 4 + trMaxCells * 4 + trMaxVerts * 4 + trMaxEdges * 8;
  const trTsFloats = extractConst(trailsIndex, 'TRAILS_SCENE_FLOATS');
  if (trTsFloats !== trSceneFloats) {
    errors.push(`ABI mismatch: sim/games/trails/types.go packs ${trSceneFloats} floats, src/games/trails/index.ts declares ${trTsFloats}.`);
  }
  checkWgslStructFloats(trailsWgsl, 'src/games/trails/shader.wgsl', trSceneFloats, /:\s*array<EdgeItem,\s*(\d+)>/);
}

const stepsTypes = readText('sim/games/steps/types.go');
const stepsIndex = readText('src/games/steps/index.ts');
const stepsWgsl = readText('src/games/steps/shader.wgsl');
const stHeader = extractConst(stepsTypes, 'SceneHeaderFloats');
const stMaxGridDim = extractConst(stepsTypes, 'MaxGridDim');
const stMaxCells = stMaxGridDim !== null ? stMaxGridDim * stMaxGridDim : null;
const stMaxEdges = stMaxGridDim !== null ? 2 * stMaxGridDim * (stMaxGridDim - 1) : null;
if ([stHeader, stMaxCells, stMaxEdges].some((v) => v === null)) {
  errors.push('ABI check failed: missing Go scene layout constants in sim/games/steps/types.go.');
} else {
  const stSceneFloats = stHeader + 6 * 4 + stMaxCells * 8 + stMaxEdges * 8;
  const stTsFloats = extractConst(stepsIndex, 'STEPS_SCENE_FLOATS');
  if (stTsFloats !== stSceneFloats) {
    errors.push(`ABI mismatch: sim/games/steps/types.go packs ${stSceneFloats} floats, src/games/steps/index.ts declares ${stTsFloats}.`);
  }
  checkWgslStructFloats(stepsWgsl, 'src/games/steps/shader.wgsl', stSceneFloats, /:\s*array<(?:CellItem|EdgeItem),\s*(\d+)>/);
}

// 2. WGSL Reserved Keywords & Color-Space Pitfall Guard (common.wgsl + every game shader.wgsl)
const reservedKeywords = [
  'meta', 'ref', 'self', 'target', 'type', 'using', 'virtual', 'yield',
  'abstract', 'async', 'await', 'class', 'final', 'namespace',
  'null', 'private', 'protected', 'public', 'static', 'super', 'this',
];

const wgslFiles = ['src/renderer/common.wgsl'];
const gameShaderFiles = [];
for (const entry of fs.readdirSync(path.join(ROOT, 'src/games'), { withFileTypes: true })) {
  if (entry.isDirectory()) {
    const p = path.join('src/games', entry.name, 'shader.wgsl');
    if (fs.existsSync(path.join(ROOT, p))) {
      wgslFiles.push(p);
      gameShaderFiles.push(p);
    }
  }
}

for (const relPath of wgslFiles) {
  const srcNoComments = readText(relPath).replace(/\/\/.*$/gm, '').replace(/\/\*[\s\S]*?\*\//g, '');
  for (const kw of reservedKeywords) {
    const re = new RegExp(`(?:\\b(?:let|var|fn)\\s+${kw}\\b|\\b${kw}\\s*:)`);
    if (re.test(srcNoComments)) {
      errors.push(`WGSL reserved keyword "${kw}" used as identifier in ${relPath}.`);
    }
  }
}

const combinedCommon = commonWgsl.replace(/\/\/.*$/gm, '').replace(/\/\*[\s\S]*?\*\//g, '');
if (!/fn\s+toLinear\s*\(/.test(combinedCommon)) {
  errors.push('Shader check failed: toLinear() must be defined in common.wgsl.');
}
for (const shaderRel of gameShaderFiles) {
  const sSrc = readText(shaderRel);
  if (!/toLinear\s*\(/.test(sSrc)) {
    errors.push(`Shader check failed: toLinear() must be applied in ${shaderRel}.`);
  }
  if (!/sqrt\s*\(/.test(combinedCommon) && !/sqrt\s*\(/.test(sSrc)) {
    errors.push(`Shader check failed: final sqrt() gamma encode missing in ${shaderRel}.`);
  }
}

// 3. Zero Visual Spoiler Guard (no solver or SolutionCount in any render_sync.go)
for (const entry of fs.readdirSync(path.join(ROOT, 'sim/games'), { withFileTypes: true })) {
  if (!entry.isDirectory()) continue;
  const rsPath = path.join('sim/games', entry.name, 'render_sync.go');
  if (!fs.existsSync(path.join(ROOT, rsPath))) continue;
  const rsSrc = readText(rsPath);
  if (/SolveHashi|CountSolutions|SolveFromPartial|SolutionCount|DeduceSolve|FindAlternateSolution|ComputeNextHint|\.Solution/.test(rsSrc)) {
    errors.push(`Spoiler guard failed: ${rsPath} must never invoke solver or expose Solution fields.`);
  }
}

// 4. Relative PWA / Vite Portability
const viteConfig = readText('vite.config.ts');
if (!/base:\s*['"]\.\/['"]/.test(viteConfig)) {
  errors.push('Portability check failed: vite.config.ts must keep base: "./".');
}
const indexHtml = readText('index.html');
for (const asset of ['./manifest.webmanifest', './icon.svg', './apple-touch-icon.png']) {
  if (!indexHtml.includes(asset)) {
    errors.push(`Portability check failed: index.html missing relative link to ${asset}.`);
  }
}
const swJs = readText('public/sw.js');
for (const wasmAsset of ['./games/bridges.wasm', './games/chambers.wasm', './games/trails.wasm', './games/steps.wasm']) {
  if (!swJs.includes(`'${wasmAsset}'`) && !swJs.includes(`"${wasmAsset}"`)) {
    errors.push(`Portability check failed: public/sw.js must precache "${wasmAsset}".`);
  }
}
const wasmBridgeTs = readText('src/wasmBridge.ts');
if (!wasmBridgeTs.includes('__APP_BUILD_ID__')) {
  errors.push('Cache safety check failed: src/wasmBridge.ts must pin WASM fetches to __APP_BUILD_ID__.');
}
if (/url\.pathname\.includes\(['"]\/assets\/['"]\)\s*\|\|\s*\/\\\/games\//.test(swJs)) {
  errors.push('Cache safety check failed: public/sw.js must not serve unversioned /games/*.wasm cache-first.');
}

// 5. i18n Locale Key Parity
const i18nSrc = readText('src/i18n.ts');
const enMatch = i18nSrc.match(/const EN_TRANSLATIONS\s*=\s*\{([\s\S]*?)\}\s*as const;/);
if (!enMatch) {
  errors.push('i18n check failed: EN_TRANSLATIONS not found in src/i18n.ts.');
} else {
  const enKeys = new Set(Array.from(enMatch[1].matchAll(/['"]([^'"]+)['"]\s*:/g), (m) => m[1]));
  const dictMatches = i18nSrc.matchAll(/const ([A-Z]{2})_TRANSLATIONS(?:\s*:[^=]*)?\s*=\s*\{([\s\S]*?)\}(?:\s*as const)?;/g);
  for (const dm of dictMatches) {
    const code = dm[1];
    if (code === 'EN') continue;
    const keys = new Set(Array.from(dm[2].matchAll(/['"]([^'"]+)['"]\s*:/g), (m) => m[1]));
    for (const k of enKeys) {
      if (!keys.has(k)) errors.push(`i18n parity failed: ${code}_TRANSLATIONS missing key "${k}".`);
    }
    for (const k of keys) {
      if (!enKeys.has(k)) errors.push(`i18n parity failed: ${code}_TRANSLATIONS has extra key "${k}".`);
    }
  }
}

// 6. Curated Seed Count Parity (100 curated seeds per game)
const seedChecks = [
  { game: 'bridges', typesSrc: bridgesTypes, seedsPath: 'sim/games/bridges/seeds.go', pattern: /\{Cols:\s*\d+/g },
  { game: 'chambers', typesSrc: chambersTypes, seedsPath: 'sim/games/chambers/seeds.go', pattern: /\{GridN:\s*\d+/g },
  { game: 'trails', typesSrc: trailsTypes, seedsPath: 'sim/games/trails/seeds.go', pattern: /\{GridN:\s*\d+/g },
  { game: 'steps', typesSrc: stepsTypes, seedsPath: 'sim/games/steps/seeds.go', pattern: /\{Cols:\s*\d+/g },
];
for (const sc of seedChecks) {
  const curatedCount = extractConst(sc.typesSrc, 'CuratedCount');
  const seedsGo = readText(sc.seedsPath);
  const seedEntries = Array.from(seedsGo.matchAll(sc.pattern));
  if (curatedCount !== 100 || seedEntries.length !== curatedCount) {
    errors.push(`Seed parity failed (${sc.game}): CuratedCount=${curatedCount}, ${sc.seedsPath} has ${seedEntries.length} curated entries.`);
  }
}

// 7. Release Please Cross-File Version Parity
const rootPkg = JSON.parse(readText('package.json'));
const workerPkg = JSON.parse(readText('workers/api/package.json'));
const manifest = JSON.parse(readText('.release-please-manifest.json'));
const rpConfig = JSON.parse(readText('release-please-config.json'));
const swVerMatch = swJs.match(/CACHE_NAME\s*=\s*['"][^'"]+-v(\d+\.\d+\.\d+)['"];\s*\/\/\s*x-release-please-version/);

if (rootPkg.version !== workerPkg.version) {
  errors.push(`Version drift: package.json (${rootPkg.version}) != workers/api/package.json (${workerPkg.version}).`);
}
if (manifest['.'] !== rootPkg.version) {
  errors.push(`Version drift: .release-please-manifest.json (${manifest['.']}) != package.json (${rootPkg.version}).`);
}
if (!swVerMatch) {
  errors.push('Release Please guard: public/sw.js CACHE_NAME missing `// x-release-please-version` marker.');
} else if (swVerMatch[1] !== rootPkg.version) {
  errors.push(`Version drift: public/sw.js (v${swVerMatch[1]}) != package.json (${rootPkg.version}).`);
}
if (!Array.isArray(rpConfig.packages?.['.']?.['extra-files'])) {
  errors.push('Release Please guard: release-please-config.json missing extra-files.');
}

// 8. Client <-> Worker API Route Parity
const backendTs = readText('src/backend.ts');
const reporterTs = readText('src/errorReporter.ts');
const clockTs = readText('src/clock.ts');
const workerTs = readText('workers/api/src/index.ts');
const clientApiPaths = new Set();
for (const src of [backendTs, reporterTs, clockTs]) {
  for (const m of src.matchAll(/['"`](\/api\/[a-z0-9/-]+)/g)) {
    clientApiPaths.add(m[1]);
  }
}
for (const route of clientApiPaths) {
  if (!workerTs.includes(route)) {
    errors.push(`API parity drift: client calls "${route}" which is not handled in workers/api/src/index.ts.`);
  }
}

// 9. Token-Efficiency Guard: large source files (>600 lines) must be documented in docs/REPO_MAP.md
const repoMap = readText('docs/REPO_MAP.md');
function walkFiles(dir, exts) {
  const out = [];
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    if (entry.name === 'node_modules' || entry.name === 'dist' || entry.name === '.wrangler') continue;
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) out.push(...walkFiles(full, exts));
    else if (exts.some((ext) => entry.name.endsWith(ext))) out.push(full);
  }
  return out;
}
for (const rootSub of ['src', 'sim', 'workers/api/src']) {
  for (const file of walkFiles(path.join(ROOT, rootSub), ['.ts', '.go', '.wgsl'])) {
    const lines = fs.readFileSync(file, 'utf8').split('\n').length;
    if (lines > 600) {
      const base = path.basename(file);
      if (!repoMap.includes(base)) {
        errors.push(`Token-efficiency guard: ${path.relative(ROOT, file)} is ${lines} lines (>600) — split it or document it in docs/REPO_MAP.md.`);
      }
    }
  }
}

if (errors.length > 0) {
  console.error('✗ Contract guard failed:\n' + errors.map((e) => `  - ${e}`).join('\n'));
  process.exit(1);
}
console.log('✓ All contracts passed (ABI, WGSL, spoilers, PWA paths, i18n, curated seeds, release parity, API routes, file sizes).');
