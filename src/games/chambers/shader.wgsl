// Chambers — Self-Contained WebGPU WGSL Analytical O(1) Raytracer
// Appended to src/renderer/common.wgsl. Exact 944-float ABI parity with sim/games/chambers.

struct CellItem {
  a : vec4<f32>, // roomId, cellKind (0=norm,1=pillar,2=given,3=link1,4=link2), markState (0=empty,1=cross,2=prism), wallMask
  b : vec4<f32>, // flags, animProgress, flashTimer, liftY
};

struct SceneData {
  h0    : vec4<f32>, // elapsedSec, gridN, cellSize, boardOffZ
  h1    : vec4<f32>, // hintCellIdx, roomCount, phase, themeIdx
  h2    : vec4<f32>, // victoryT, victoryWaveRadius, boardHalfW, boardHalfH
  h3    : vec4<f32>, // sunDirX, sunDirY, sunDirZ, sunIntensity
  h4    : vec4<f32>, // solarWarmth, solarTwilight, hoveredCellIdx, dragActive
  h5    : vec4<f32>, // selectedCellIdx, autoCrossout, satisfiedRatio, hintAction
  h6    : vec4<f32>,
  h7    : vec4<f32>,
  pal   : array<vec4<f32>, 6>,
  lines : array<vec4<f32>, 6>, // [0..2]=rowPlaced[0..9], [3..5]=colPlaced[0..9]
  rooms : array<vec4<f32>, 16>, // quota, placed, tintSeed, badgeCell
  cells : array<CellItem, 100>,
};

@group(0) @binding(0) var<uniform> uRender : RenderUniforms;
@group(0) @binding(1) var<storage, read> scene : SceneData;

fn getLineRaw(baseVec : i32, idx : i32) -> f32 {
  let v = scene.lines[baseVec + (idx / 4)];
  let slot = idx % 4;
  if (slot == 1) { return v.y; }
  if (slot == 2) { return v.z; }
  if (slot == 3) { return v.w; }
  return v.x;
}

fn getLineCount(baseVec : i32, idx : i32) -> i32 {
  return i32(floor(getLineRaw(baseVec, idx) + 0.001));
}

fn getLineFlash(baseVec : i32, idx : i32) -> f32 {
  let f = getLineRaw(baseVec, idx);
  let cnt = floor(f + 0.001);
  return clamp((f - cnt) * 2.0833333, 0.0, 1.0);
}

fn roomTintColor(
  colorIdx : i32,
  themeIdx : i32,
  cDeck : vec3<f32>,
  cPlate : vec3<f32>,
) -> vec3<f32> {
  var srgb = vec3<f32>(0.42, 0.56, 0.72); // 0: Mineral Slate Blue
  if (colorIdx == 1) {
    srgb = vec3<f32>(0.74, 0.45, 0.39);    // 1: Warm Terracotta Rose
  } else if (colorIdx == 2) {
    srgb = vec3<f32>(0.40, 0.62, 0.49);    // 2: Celadon Sage
  } else if (colorIdx == 3) {
    srgb = vec3<f32>(0.71, 0.60, 0.36);    // 3: Amber Limestone
  } else if (colorIdx == 4) {
    srgb = vec3<f32>(0.58, 0.45, 0.68);    // 4: Plum Quartz
  } else if (colorIdx == 5) {
    srgb = vec3<f32>(0.34, 0.60, 0.65);    // 5: Deep Verdigris Teal
  }
  let pigment = toLinear(srgb);
  let deckLuma = dot(cDeck, vec3<f32>(0.2126, 0.7152, 0.0722));
  let isDarkTheme = deckLuma < 0.12 || themeIdx == 1;
  let themeBase = mix(cDeck * 1.28, cPlate * 1.04, 0.36);
  let scaledPigment = select(pigment * 0.90, pigment * 0.56, isDarkTheme);
  let strength = select(0.62, 0.60, isDarkTheme);
  return mix(themeBase, scaledPigment, strength);
}

fn evalHintStarSdf(q : vec2<f32>) -> f32 {
  let ax = abs(q.x);
  let ay = abs(q.y);
  let rx = abs(q.x * 0.70710678 + q.y * 0.70710678);
  let ry = abs(-q.x * 0.70710678 + q.y * 0.70710678);
  let tA = clamp(1.0 - ax / 0.35, 0.0, 1.0);
  let tB = clamp(1.0 - ay / 0.35, 0.0, 1.0);
  let tC = clamp(1.0 - rx / 0.29, 0.0, 1.0);
  let tD = clamp(1.0 - ry / 0.29, 0.0, 1.0);
  let dA = max(ax - 0.33, ay - (0.012 + 0.054 * tA));
  let dB = max(ay - 0.33, ax - (0.012 + 0.054 * tB));
  let dC = max(rx - 0.27, ry - (0.010 + 0.044 * tC));
  let dD = max(ry - 0.27, rx - (0.010 + 0.044 * tD));
  return min(min(dA, dB), min(dC, dD));
}

fn sdChamberDigit(p : vec2<f32>, digit : i32) -> f32 {
  if (digit == 1) {
    let stem = sdSegment(p, vec2<f32>(0.03, -0.34), vec2<f32>(0.03, 0.34));
    let serif = sdSegment(p, vec2<f32>(-0.14, 0.20), vec2<f32>(0.03, 0.34));
    let base = sdSegment(p, vec2<f32>(-0.15, -0.34), vec2<f32>(0.19, -0.34));
    return min(stem, min(serif, base));
  }
  let tl = vec2<f32>(-0.22, 0.34);
  let tr = vec2<f32>( 0.22, 0.34);
  let ml = vec2<f32>(-0.12, 0.0);
  let mr = vec2<f32>( 0.22, 0.0);
  let bl = vec2<f32>(-0.22, -0.34);
  let br = vec2<f32>( 0.22, -0.34);
  return min(min(sdSegment(p, tl, tr), sdSegment(p, tr, br)), min(sdSegment(p, ml, mr), sdSegment(p, bl, br)));
}

// Per-prism ambient spin angle (radians); alternating direction for a lively but calm field
fn prismSpin(idx : i32, t : f32) -> f32 {
  let dir = select(-1.0, 1.0, (idx & 1) == 0);
  return dir * t * 0.42 + f32(idx) * 0.37;
}

fn evalLinkColor(kind : i32, cGold : vec3<f32>, cAccent : vec3<f32>) -> vec3<f32> {
  if (kind == 4) {
    return cAccent;
  }
  return cGold;
}

fn intersectRotatedBox(
  ro : vec3<f32>,
  rd : vec3<f32>,
  cx : f32,
  cz : f32,
  y0 : f32,
  y1 : f32,
  hx : f32,
  hz : f32,
  cosA : f32,
  sinA : f32,
) -> vec4<f32> {
  let ox = ro.x - cx;
  let oz = ro.z - cz;
  let lro = vec3<f32>(ox * cosA + oz * sinA, ro.y, -ox * sinA + oz * cosA);
  let lrd = vec3<f32>(rd.x * cosA + rd.z * sinA, rd.y, -rd.x * sinA + rd.z * cosA);
  let inv = 1.0 / select(lrd, vec3<f32>(1e-5), abs(lrd) < vec3<f32>(1e-5));
  let bmin = vec3<f32>(-hx, y0, -hz);
  let bmax = vec3<f32>(hx, y1, hz);
  let tB = intersectAABB(lro, inv, bmin, bmax);
  if (tB.x <= 0.0 || tB.x > tB.y) {
    return vec4<f32>(1e9, 0.0, 1.0, 0.0);
  }
  let hp = lro + lrd * tB.x;
  let ln = boxNormal(hp, bmin, bmax);
  let wn = vec3<f32>(ln.x * cosA - ln.z * sinA, ln.y, ln.x * sinA + ln.z * cosA);
  return vec4<f32>(tB.x, wn);
}

fn computeChamberShadow(
  p : vec3<f32>,
  sunDir : vec3<f32>,
  n : i32,
  cs : f32,
  halfW : f32,
  halfH : f32,
  boardOffZ : f32,
) -> f32 {
  if (abs(p.x) > halfW + 0.05 || abs(p.z - boardOffZ) > halfH + 0.05) {
    return 1.0;
  }
  let shOff = vec2<f32>(sunDir.x, sunDir.z) / max(sunDir.y, 0.28);
  let col0 = clamp(i32(floor((p.x + halfW) / cs)), 0, n - 1);
  let row0 = clamp(i32(floor((p.z - boardOffZ + halfH) / cs)), 0, n - 1);
  var occ : f32 = 1.0;

  for (var dr : i32 = -1; dr <= 1; dr = dr + 1) {
    let rr = row0 + dr;
    if (rr < 0 || rr >= n) { continue; }
    for (var dc : i32 = -1; dc <= 1; dc = dc + 1) {
      let cc = col0 + dc;
      if (cc < 0 || cc >= n) { continue; }
      let idx = rr * n + cc;
      let cl = scene.cells[idx];
      let cx = (f32(cc) - f32(n - 1) * 0.5) * cs;
      let cz = (f32(rr) - f32(n - 1) * 0.5) * cs + boardOffZ;
      let kind = i32(cl.a.y + 0.5);
      let mark = i32(cl.a.z + 0.5);
      let anim = cl.b.y;
      if (kind == 1 || (kind == 2 && mark == 2)) {
        let sp = p.xz + shOff * select(0.042, 0.048, kind == 1);
        let d = sdBox2(sp - vec2<f32>(cx, cz), vec2<f32>(cs * select(0.32, 0.36, kind == 1)));
        occ = min(occ, smoothstep(-0.02, 0.07, d));
      } else if (mark == 2 && anim > 0.1) {
        let sp = p.xz + shOff * (0.044 + cl.b.w * 0.5);
        let d = length(sp - vec2<f32>(cx, cz)) - cs * 0.28 * anim;
        occ = min(occ, smoothstep(-0.02, 0.075, d));
      }
    }
  }
  return mix(0.46, 1.0, occ);
}

@fragment
fn fs_main(in : VsOut) -> @location(0) vec4<f32> {
  let res = max(uRender.resolution, vec2<f32>(1.0, 1.0));
  let aspect = res.x / res.y;
  let ndc = in.uv * 2.0 - vec2<f32>(1.0, 1.0);
  let ray = computeCameraRay(ndc, aspect);
  let ro = ray.ro;
  let rd = ray.rd;
  let invRd = 1.0 / select(rd, vec3<f32>(1e-5), abs(rd) < vec3<f32>(1e-5));

  let elapsed   = scene.h0.x;
  let n         = max(i32(scene.h0.y + 0.5), 1);
  let cs        = max(scene.h0.z, 0.2);
  let boardOffZ = scene.h0.w;
  let phase     = i32(scene.h1.z + 0.5);
  let themeIdx  = i32(scene.h1.w + 0.5);
  let victoryT  = scene.h2.x;
  let waveRad   = scene.h2.y;
  let halfW     = scene.h2.z;
  let halfH     = scene.h2.w;
  let sunDir    = normalize(scene.h3.xyz);
  let sunInt    = scene.h3.w;
  let warmth    = scene.h4.x;
  let twilight  = scene.h4.y;
  let satRatio  = scene.h5.z;
  let motion    = clamp(uRender.motion, 0.0, 1.0);
  let mTime     = uRender.timeSec;

  let cSkyTop  = toLinear(scene.pal[0].rgb);
  let cFrame   = toLinear(scene.pal[1].rgb);
  let cDeck    = toLinear(scene.pal[2].rgb);
  let cPlate   = toLinear(scene.pal[3].rgb);
  let cAccent  = toLinear(scene.pal[4].rgb);
  let cGold    = toLinear(scene.pal[5].rgb);
  let cCrimson = toLinear(vec3<f32>(0.95, 0.08, 0.12));
  let cIvory   = mix(toLinear(vec3<f32>(0.93, 0.94, 0.97)), cPlate, 0.14);

  var bestT : f32 = 1e9;
  var hitN  = vec3<f32>(0.0, 1.0, 0.0);
  var hitAlbedo = evalSolarSky(ndc, cSkyTop, cFrame, warmth, twilight);
  var hitRough : f32 = 0.55;
  var hitMetal : f32 = 0.05;
  var hitEmissive = vec3<f32>(0.0);
  var hitKind : i32 = 0;

  // 1. Board Surface Plane (y = 0, O(1) direct LUT cell lookup)
  let tPlane = intersectPlaneY(ro, rd, 0.0);
  var planeCol0 : i32 = 0;
  var planeRow0 : i32 = 0;
  if (tPlane > 0.0) {
    bestT = tPlane;
    let p = ro + rd * tPlane;
    let lp = vec2<f32>(p.x, p.z - boardOffZ);
    let dBoard = sdBox2(lp, vec2<f32>(halfW + 0.02, halfH + 0.02));
    let dFrame = sdBox2(lp, vec2<f32>(halfW + 0.27, halfH + 0.27));
    planeCol0 = clamp(i32(floor((lp.x + halfW) / cs)), 0, n - 1);
    planeRow0 = clamp(i32(floor((lp.y + halfH) / cs)), 0, n - 1);

    if (dBoard <= 0.0) {
      let cc = planeCol0;
      let rr = planeRow0;
      let idx = rr * n + cc;
      let cl = scene.cells[idx];
      let rmId = clamp(i32(cl.a.x + 0.5), 0, 15);
      let kind = i32(cl.a.y + 0.5);
      let mark = i32(cl.a.z + 0.5);
      let wallMask = i32(cl.a.w + 0.5);
      let flags = i32(cl.b.x + 0.5);
      let anim = cl.b.y;
      let flashT = cl.b.z;

      let rm = scene.rooms[rmId];
      let rmQuota = i32(rm.x + 0.5);
      let rmFlash = clamp((rm.y - floor(rm.y + 0.001)) * 2.0833333, 0.0, 1.0);
      let colorIdx = clamp(i32(rm.z + 0.5), 0, 5);

      let cx = (f32(cc) - f32(n - 1) * 0.5) * cs;
      let cz = (f32(rr) - f32(n - 1) * 0.5) * cs + boardOffZ;
      let q = (p.xz - vec2<f32>(cx, cz)) / cs;

      let cellBorder = max(abs(q.x), abs(q.y));
      let gridLine = smoothstep(0.45, 0.495, cellBorder);
      let grain = valueNoise(lp * 20.0);

      var roomEdge : f32 = 0.0;
      if ((wallMask & 1) != 0 && q.y < -0.26) { roomEdge = max(roomEdge, smoothstep(-0.26, -0.45, q.y)); }
      if ((wallMask & 2) != 0 && q.x >  0.26) { roomEdge = max(roomEdge, smoothstep( 0.26,  0.45, q.x)); }
      if ((wallMask & 4) != 0 && q.y >  0.26) { roomEdge = max(roomEdge, smoothstep( 0.26,  0.45, q.y)); }
      if ((wallMask & 8) != 0 && q.x < -0.26) { roomEdge = max(roomEdge, smoothstep(-0.26, -0.45, q.x)); }

      var floorCol = roomTintColor(colorIdx, themeIdx, cDeck, cPlate) * (0.94 + 0.12 * grain);
      if ((flags & 2) != 0) {
        floorCol = mix(floorCol, mix(cGold, cIvory, 0.32), 0.07 + 0.14 * roomEdge);
        hitEmissive += mix(cAccent, cGold, 0.52) * (0.035 + 0.17 * roomEdge);
      }
      floorCol = mix(floorCol, cFrame * 0.60, gridLine * 0.32);

      // Room boundary contact shadow groove next to interior walls
      var wallGroove : f32 = 0.0;
      if ((wallMask & 1) != 0 && q.y < -0.35) { wallGroove = max(wallGroove, smoothstep(-0.35, -0.49, q.y)); }
      if ((wallMask & 2) != 0 && q.x >  0.35) { wallGroove = max(wallGroove, smoothstep( 0.35,  0.49, q.x)); }
      if ((wallMask & 4) != 0 && q.y >  0.35) { wallGroove = max(wallGroove, smoothstep( 0.35,  0.49, q.y)); }
      if ((wallMask & 8) != 0 && q.x < -0.35) { wallGroove = max(wallGroove, smoothstep(-0.35, -0.49, q.x)); }
      if (wallGroove > 0.0) {
        floorCol = mix(floorCol, cFrame * 0.22, wallGroove * 0.42);
      }

      // Linked Pad floor rune ring inlay
      if (kind == 3 || kind == 4) {
        let linkCol = evalLinkColor(kind, cGold, cAccent);
        let dPad = abs(length(q) - 0.34);
        let sqPad = abs(max(abs(q.x), abs(q.y)) - 0.33);
        let runeMask = max(1.0 - smoothstep(0.028, 0.052, dPad), (1.0 - smoothstep(0.025, 0.048, sqPad)) * 0.6);
        floorCol = mix(floorCol, linkCol * 0.85, runeMask * 0.85);
        hitEmissive += linkCol * runeMask * 0.34;
      }

      // Special 1 / 3 Room dark slate medallion + crisp numeral badge
      if ((flags & 64) != 0 && (rmQuota == 1 || rmQuota == 3)) {
        let bq = vec2<f32>((q.x + 0.23) * 3.25, (-q.y - 0.23) * 3.25);
        let coinD = length(bq);
        if (coinD < 0.68) {
          let coinBody = 1.0 - smoothstep(0.56, 0.66, coinD);
          let coinRim = (1.0 - smoothstep(0.0, 0.08, abs(coinD - 0.55))) * coinBody;
          let badgeCol = select(cGold * 1.12, mix(cAccent, cIvory, 0.42), rmQuota == 3);
          let slateCol = mix(cFrame * 0.26, toLinear(vec3<f32>(0.08, 0.10, 0.14)), 0.55);
          floorCol = mix(floorCol, slateCol, coinBody * 0.90);
          floorCol = mix(floorCol, badgeCol, coinRim * 0.72);
          let dDig = sdChamberDigit(bq, rmQuota);
          let digMask = 1.0 - smoothstep(0.075, 0.135, dDig);
          floorCol = mix(floorCol, badgeCol, digMask * 0.96);
          hitEmissive += badgeCol * (digMask * 0.32 + coinRim * 0.14);
        }
      }

      // Auto-crossout quiet center dot (flags & 1) vs manual X cross (mark == 1)
      if (mark == 1) {
        let sScale = clamp(anim, 0.1, 1.0);
        let arm = 0.23 * sScale;
        let dx1 = sdSegment(q, vec2<f32>(-arm, -arm), vec2<f32>(arm, arm));
        let dx2 = sdSegment(q, vec2<f32>(-arm, arm), vec2<f32>(arm, -arm));
        let dCross = min(dx1, dx2);
        let outlineMask = 1.0 - smoothstep(0.056, 0.084, dCross);
        let xMask = 1.0 - smoothstep(0.036, 0.060, dCross);
        floorCol = mix(floorCol, cFrame * 0.24, outlineMask * 0.45);
        floorCol = mix(floorCol, mix(cIvory, cPlate * 1.3, 0.35), xMask * 0.92);
      } else if (mark == 0 && (flags & 1) != 0) {
        let dotMask = 1.0 - smoothstep(0.055, 0.082, length(q));
        floorCol = mix(floorCol, cFrame * 0.38, dotMask * 0.56);
      }

      // Hover rim highlight
      if ((flags & 8) != 0) {
        let hovMask = smoothstep(0.36, 0.45, cellBorder) * (1.0 - smoothstep(0.45, 0.50, cellBorder));
        hitEmissive += cGold * hovMask * 0.30;
      }

      // Row / Column 2nd-Prism completion sweep (0.65s short flash)
      let rFlash = getLineFlash(0, rr);
      let cFlash = getLineFlash(3, cc);
      if (rFlash > 0.005) {
        let sweepX = clamp(1.0 - rFlash, 0.0, 1.0) * 2.0 - 1.0;
        let bandR = exp(-pow(lp.x / max(halfW, 0.2) - sweepX, 2.0) * 6.5) * rFlash;
        let bandMaskY = 1.0 - smoothstep(0.32, 0.50, abs(q.y));
        let rGlow = (0.34 * rFlash + 0.52 * bandR) * smoothstep(0.0, 0.14, rFlash) * bandMaskY;
        hitEmissive += mix(cGold, cAccent, 0.35) * rGlow;
        floorCol = mix(floorCol, mix(cGold, cIvory, 0.40), clamp(rGlow * 0.45, 0.0, 0.55));
      }
      if (cFlash > 0.005) {
        let sweepZ = clamp(1.0 - cFlash, 0.0, 1.0) * 2.0 - 1.0;
        let bandC = exp(-pow(lp.y / max(halfH, 0.2) - sweepZ, 2.0) * 6.5) * cFlash;
        let bandMaskX = 1.0 - smoothstep(0.32, 0.50, abs(q.x));
        let cGlow = (0.34 * cFlash + 0.52 * bandC) * smoothstep(0.0, 0.14, cFlash) * bandMaskX;
        hitEmissive += mix(cGold, cAccent, 0.35) * cGlow;
        floorCol = mix(floorCol, mix(cGold, cIvory, 0.40), clamp(cGlow * 0.45, 0.0, 0.55));
      }
      if (rmFlash > 0.005) {
        let rmEnv = smoothstep(0.0, 0.18, rmFlash) * (0.42 + 0.58 * rmFlash);
        let rmSweep = 0.72 + 0.28 * cos((lp.x + lp.y) * 3.8 + rmFlash * 7.5);
        let rmGlow = (0.34 + 0.68 * roomEdge) * rmEnv * rmSweep;
        floorCol = mix(floorCol, mix(cGold, cIvory, 0.45), clamp(rmGlow * 0.48, 0.0, 0.58));
        hitEmissive += mix(cGold, cAccent, 0.30) * rmGlow * 0.92;
      }

      // Unmistakable Visual Hint Overlay (16 = golden place target + 8-point star, 32 = crimson wrong-prism halo)
      if ((flags & 16) != 0) {
        let pulse = select(1.0, 1.0 + 0.42 * sin(flashT * 7.5), flashT > 0.01);
        let frameMask = smoothstep(0.28, 0.34, cellBorder) * (1.0 - smoothstep(0.45, 0.495, cellBorder));
        let dStar = evalHintStarSdf(q);
        let starMask = 1.0 - smoothstep(-0.008, 0.016, dStar);
        let starOutline = (1.0 - smoothstep(0.016, 0.044, dStar)) * (1.0 - starMask);
        floorCol = mix(floorCol, cGold * 1.05, 0.36);
        floorCol = mix(floorCol, cFrame * 0.20, starOutline * 0.85);
        floorCol = mix(floorCol, mix(cGold, cIvory, 0.42), starMask * 0.96);
        hitEmissive += cGold * (0.18 + 0.68 * frameMask + 0.92 * starMask) * pulse;
      } else if ((flags & 32) != 0) {
        let pulse = select(1.0, 1.0 + 0.45 * sin(flashT * 8.0), flashT > 0.01);
        let ringM = smoothstep(0.24, 0.30, cellBorder) * (1.0 - smoothstep(0.44, 0.49, cellBorder));
        floorCol = mix(floorCol, cCrimson * 0.80, 0.36);
        hitEmissive += cCrimson * (0.18 + 0.46 * ringM) * pulse;
      } else if ((flags & 4) != 0 && flashT > 0.01) {
        let eMask = 1.0 - smoothstep(0.28, 0.46, cellBorder);
        hitEmissive += cCrimson * clamp(flashT * 1.4, 0.0, 1.0) * eMask * 0.65;
      }

      // Rotating light fan cast by a placed Star Prism onto its own floor tile
      if (motion > 0.001 && mark == 2 && kind != 2 && (flags & 32) == 0 && anim > 0.5) {
        let rot = prismSpin(idx, mTime);
        let qa = atan2(q.y, q.x);
        let rq = length(q);
        let rays = pow(abs(cos(4.0 * (qa - rot))), 14.0);
        let fanFade = smoothstep(0.50, 0.16, rq) * smoothstep(0.10, 0.20, rq);
        let breathe = 0.65 + 0.35 * sin(mTime * 1.3 + f32(idx) * 1.7);
        var fanCol = mix(cAccent, cIvory, 0.5);
        if (kind == 3 || kind == 4) {
          fanCol = mix(evalLinkColor(kind, cGold, cAccent), cIvory, 0.35);
        }
        hitEmissive += fanCol * rays * fanFade * breathe * 0.42 * motion;
      }

      if (phase == 1 && victoryT < 0.98) {
        let ring = 1.0 - smoothstep(0.0, 0.36, abs(length(lp) - waveRad));
        hitEmissive += mix(cAccent, cGold, 0.45) * ring * (1.0 - victoryT) * 0.54;
      }

      hitAlbedo = floorCol;
      hitRough = 0.42;
      hitMetal = 0.08;
    } else if (dFrame <= 0.0) {
      hitAlbedo = cFrame * (0.58 + 0.10 * valueNoise(lp * 14.0));
      hitRough = 0.34;
      hitMetal = 0.22;
      hitKind = 1;
    } else {
      hitAlbedo = evalStudioBackdrop(lp, ndc, halfW, halfH, cSkyTop, cFrame, cGold, cAccent, warmth, twilight);
      let amb = evalAmbientBackdrop(lp, halfW, halfH, mTime, uRender.tempoSec, motion, uRender.energy, uRender.celebrate, themeIdx, cGold, cAccent, warmth, twilight);
      hitAlbedo *= amb.w;
      hitEmissive += amb.rgb;
      hitRough = 0.68;
    }
  }

  let volHit = intersectAABB(
    ro,
    invRd,
    vec3<f32>(-halfW - 0.27, -0.02, boardOffZ - halfH - 0.27),
    vec3<f32>( halfW + 0.27, 0.22, boardOffZ + halfH + 0.27),
  );
  if (volHit.x <= volHit.y && volHit.y > 0.0) {

  // 2. Outer Raised Architectural Mitered Frame + Recessed 2-Pip Row/Col Sockets
  {
    let outerX = halfW + 0.24;
    let outerZ = halfH + 0.24;
    let innerX = halfW + 0.02;
    let innerZ = halfH + 0.02;
    let fh : f32 = 0.056;
    var fmins = array<vec3<f32>, 4>(
      vec3<f32>(-outerX, -0.015, boardOffZ - outerZ),
      vec3<f32>(-outerX, -0.015, boardOffZ + innerZ),
      vec3<f32>(-outerX, -0.015, boardOffZ - innerZ),
      vec3<f32>( innerX, -0.015, boardOffZ - innerZ),
    );
    var fmaxs = array<vec3<f32>, 4>(
      vec3<f32>( outerX, fh, boardOffZ - innerZ),
      vec3<f32>( outerX, fh, boardOffZ + outerZ),
      vec3<f32>(-innerX, fh, boardOffZ + innerZ),
      vec3<f32>( outerX, fh, boardOffZ + innerZ),
    );
    for (var fi : i32 = 0; fi < 4; fi = fi + 1) {
      let tBox = intersectAABB(ro, invRd, fmins[fi], fmaxs[fi]);
      if (tBox.x > 0.0 && tBox.x <= tBox.y && tBox.x < bestT) {
        bestT = tBox.x;
        let hp = ro + rd * tBox.x;
        let rawN = boxNormal(hp, fmins[fi], fmaxs[fi]);
        let isSide = abs(rawN.y) < 0.5;
        hitN = select(rawN, normalize(vec3<f32>(rawN.x * 0.25, 0.97, rawN.z * 0.25)), isSide);
        let bShade = evalOuterBorderShade(
          vec2<f32>(hp.x, hp.z - boardOffZ),
          isSide,
          vec2<f32>(innerX, innerZ),
          vec2<f32>(outerX, outerZ),
          cFrame,
          cPlate,
          cGold,
          cAccent,
        );
        hitAlbedo = bShade.albedo;
        hitRough = bShade.rough;
        hitMetal = bShade.metal;
        hitEmissive = bShade.emissive;
        hitKind = 1;

        // Permanent 2-pip indicators along Top (cols) & Left (rows) in recessed bezel sockets
        if (!isSide && fi == 0 && abs(hp.x) < halfW) {
          let colF = (hp.x + halfW) / cs;
          let cc = clamp(i32(floor(colF)), 0, n - 1);
          let fx = (fract(colF) - 0.5) * cs;
          let fz = hp.z - (boardOffZ - innerZ - 0.110);
          let cCnt = getLineCount(3, cc);
          let cFlash = getLineFlash(3, cc);
          let dP0 = length(vec2<f32>(fx + 0.044, fz));
          let dP1 = length(vec2<f32>(fx - 0.044, fz));
          let pipIdx = select(1, 0, dP0 < dP1);
          let dPip = min(dP0, dP1);
          if (dPip < 0.036) {
            if (dPip >= 0.025) {
              let rim = 1.0 - smoothstep(0.025, 0.034, dPip);
              hitAlbedo = mix(cDeck * 0.34, cGold * 0.72, rim * 0.45);
              hitRough = 0.46;
              hitMetal = 0.25;
              hitEmissive = vec3<f32>(0.0);
            } else {
              let pipGlow = select(cGold, cAccent, cCnt == 2);
              if (pipIdx < cCnt) {
                hitAlbedo = mix(pipGlow, cIvory, cFlash * 0.45);
                hitEmissive = pipGlow * (0.44 + cFlash * 0.74);
              } else {
                hitAlbedo = cDeck * 0.48;
                hitEmissive = vec3<f32>(0.0);
              }
            }
          }
        } else if (!isSide && fi == 2 && abs(hp.z - boardOffZ) < halfH) {
          let rowF = (hp.z - boardOffZ + halfH) / cs;
          let rr = clamp(i32(floor(rowF)), 0, n - 1);
          let fz = (fract(rowF) - 0.5) * cs;
          let fx = hp.x - (-innerX - 0.110);
          let rCnt = getLineCount(0, rr);
          let rFlash = getLineFlash(0, rr);
          let dP0 = length(vec2<f32>(fx, fz + 0.044));
          let dP1 = length(vec2<f32>(fx, fz - 0.044));
          let pipIdx = select(1, 0, dP0 < dP1);
          let dPip = min(dP0, dP1);
          if (dPip < 0.036) {
            if (dPip >= 0.025) {
              let rim = 1.0 - smoothstep(0.025, 0.034, dPip);
              hitAlbedo = mix(cDeck * 0.34, cGold * 0.72, rim * 0.45);
              hitRough = 0.46;
              hitMetal = 0.25;
              hitEmissive = vec3<f32>(0.0);
            } else {
              let pipGlow = select(cGold, cAccent, rCnt == 2);
              if (pipIdx < rCnt) {
                hitAlbedo = mix(pipGlow, cIvory, rFlash * 0.45);
                hitEmissive = pipGlow * (0.44 + rFlash * 0.74);
              } else {
                hitAlbedo = cDeck * 0.48;
                hitEmissive = vec3<f32>(0.0);
              }
            }
          }
        }
      }
    }
  }

  // 3. O(1) 3x3 Cell Neighborhood: Sculpted Room Walls, Blocked Pillars & Star Prisms
  for (var dr : i32 = -1; dr <= 1; dr = dr + 1) {
    let rr = planeRow0 + dr;
    if (rr < 0 || rr >= n) { continue; }
    for (var dc : i32 = -1; dc <= 1; dc = dc + 1) {
      let cc = planeCol0 + dc;
      if (cc < 0 || cc >= n) { continue; }
      let idx = rr * n + cc;
      let cl = scene.cells[idx];
      let cx = (f32(cc) - f32(n - 1) * 0.5) * cs;
      let cz = (f32(rr) - f32(n - 1) * 0.5) * cs + boardOffZ;
      let kind = i32(cl.a.y + 0.5);
      let mark = i32(cl.a.z + 0.5);
      let wallMask = i32(cl.a.w + 0.5);
      let flags = i32(cl.b.x + 0.5);
      let anim = cl.b.y;
      let flashT = cl.b.z;
      let liftY = cl.b.w;

      // 3a. Interior East Room Wall
      if (cc < n - 1 && (wallMask & 2) != 0) {
        let wx = cx + cs * 0.5;
        let wh : f32 = 0.054;
        let wt : f32 = 0.032;
        let wl = cs * 0.5 + wt;
        let wmin = vec3<f32>(wx - wt, -0.015, cz - wl);
        let wmax = vec3<f32>(wx + wt, wh, cz + wl);
        let tW = intersectAABB(ro, invRd, wmin, wmax);
        if (tW.x > 0.0 && tW.x <= tW.y && tW.x < bestT) {
          bestT = tW.x;
          let hp = ro + rd * tW.x;
          let rawN = boxNormal(hp, wmin, wmax);
          let isSide = abs(rawN.y) < 0.5;
          hitN = select(rawN, normalize(vec3<f32>(rawN.x * 0.5, 0.86, rawN.z * 0.5)), isSide);
          let wallBase = mix(cFrame * 0.24, toLinear(vec3<f32>(0.08, 0.10, 0.15)), 0.55);
          let wallTop = mix(wallBase, cPlate * 0.34, 0.34);
          let wallSide = wallBase * 0.72;
          hitAlbedo = select(wallTop, wallSide, isSide);
          hitRough = 0.34;
          hitMetal = select(0.28, 0.18, isSide);
          hitEmissive = vec3<f32>(0.0);
          hitKind = 4;
        }
      }

      // 3b. Interior South Room Wall
      if (rr < n - 1 && (wallMask & 4) != 0) {
        let wz = cz + cs * 0.5;
        let wh : f32 = 0.054;
        let wt : f32 = 0.032;
        let wl = cs * 0.5 + wt;
        let wmin = vec3<f32>(cx - wl, -0.015, wz - wt);
        let wmax = vec3<f32>(cx + wl, wh, wz + wt);
        let tW = intersectAABB(ro, invRd, wmin, wmax);
        if (tW.x > 0.0 && tW.x <= tW.y && tW.x < bestT) {
          bestT = tW.x;
          let hp = ro + rd * tW.x;
          let rawN = boxNormal(hp, wmin, wmax);
          let isSide = abs(rawN.y) < 0.5;
          hitN = select(rawN, normalize(vec3<f32>(rawN.x * 0.5, 0.86, rawN.z * 0.5)), isSide);
          let wallBase = mix(cFrame * 0.24, toLinear(vec3<f32>(0.08, 0.10, 0.15)), 0.55);
          let wallTop = mix(wallBase, cPlate * 0.34, 0.34);
          let wallSide = wallBase * 0.72;
          hitAlbedo = select(wallTop, wallSide, isSide);
          hitRough = 0.34;
          hitMetal = select(0.28, 0.18, isSide);
          hitEmissive = vec3<f32>(0.0);
          hitKind = 4;
        }
      }

      // 3c. Blocked Pillar Monolith (kind == 1)
      if (kind == 1) {
        let hs = cs * 0.34;
        let bmin = vec3<f32>(cx - hs, -0.015, cz - hs);
        let bmax = vec3<f32>(cx + hs, 0.092, cz + hs);
        let tP = intersectAABB(ro, invRd, bmin, bmax);
        if (tP.x > 0.0 && tP.x <= tP.y && tP.x < bestT) {
          bestT = tP.x;
          let hp = ro + rd * tP.x;
          hitN = boxNormal(hp, bmin, bmax);
          hitKind = 5;
          hitEmissive = select(vec3<f32>(0.0), cCrimson * clamp(flashT * 1.4, 0.0, 1.0) * 0.55, flashT > 0.01);
          let lx = (hp.x - cx) / hs;
          let lz = (hp.z - cz) / hs;
          let xMark = min(abs(lx - lz), abs(lx + lz));
          let border = max(abs(lx), abs(lz));
          let rim = smoothstep(0.72, 0.86, border);
          let xInlay = 1.0 - smoothstep(0.10, 0.20, xMark);
          let rib = max(rim, xInlay * (1.0 - rim * 0.4));
          hitAlbedo = mix(cFrame * 0.42, mix(cPlate * 0.68, cGold, rim * 0.18), clamp(rib, 0.0, 1.0));
          hitRough = mix(0.40, 0.26, rim);
          hitMetal = mix(0.26, 0.48, rim);
        }
      }

      // 3d. Starting Bolted Lock Block (kind == 2) vs Player Crystalline Star Prism (mark == 2 && kind != 2)
      if (mark == 2 && anim > 0.04) {
        let scale = clamp(anim, 0.05, 1.0);
        if (kind == 2) {
          // Bolted 4-rivet square bronze-steel anchor plate
          let hsPlate = cs * 0.33 * scale;
          let pmin = vec3<f32>(cx - hsPlate, -0.005, cz - hsPlate);
          let pmax = vec3<f32>(cx + hsPlate, 0.024 * scale, cz + hsPlate);
          let tPlate = intersectAABB(ro, invRd, pmin, pmax);
          if (tPlate.x > 0.0 && tPlate.x <= tPlate.y && tPlate.x < bestT) {
            bestT = tPlate.x;
            let hp = ro + rd * tPlate.x;
            hitN = boxNormal(hp, pmin, pmax);
            hitKind = 3;
            let lx = (hp.x - cx) / max(hsPlate, 1e-4);
            let lz = (hp.z - cz) / max(hsPlate, 1e-4);
            let isBolt = abs(hitN.y) > 0.5 && length(vec2<f32>(abs(lx), abs(lz)) - vec2<f32>(0.70, 0.70)) < 0.14;
            let border = max(abs(lx), abs(lz));
            let rim = smoothstep(0.80, 0.94, border);
            let steel = mix(cFrame * 0.34, cGold * 0.55, rim * 0.32);
            hitAlbedo = select(steel, cGold, isBolt);
            hitMetal = select(0.55, 0.88, isBolt);
            hitRough = select(0.32, 0.18, isBolt);
            hitEmissive = vec3<f32>(0.0);
          }

          // Heavy dark-bronze beveled anchor plinth
          let hsPlinth = cs * 0.21 * scale;
          let bmin = vec3<f32>(cx - hsPlinth, 0.022 * scale, cz - hsPlinth);
          let bmax = vec3<f32>(cx + hsPlinth, 0.062 * scale, cz + hsPlinth);
          let tPlinth = intersectAABB(ro, invRd, bmin, bmax);
          if (tPlinth.x > 0.0 && tPlinth.x <= tPlinth.y && tPlinth.x < bestT) {
            bestT = tPlinth.x;
            let hp = ro + rd * tPlinth.x;
            let rawN = boxNormal(hp, bmin, bmax);
            let isSide = abs(rawN.y) < 0.5;
            hitN = select(rawN, normalize(vec3<f32>(rawN.x * 0.45, 0.89, rawN.z * 0.45)), isSide);
            hitKind = 3;
            hitAlbedo = mix(cFrame * 0.44, cGold * 0.62, 0.36);
            hitMetal = 0.72;
            hitRough = 0.26;
            hitEmissive = vec3<f32>(0.0);
          }

          // Antique-gold 45-deg rotated Diamond Lock Crest
          let hsCrest = cs * 0.165 * scale;
          let crestHit = intersectRotatedBox(
            ro, rd, cx, cz, 0.060 * scale, 0.088 * scale, hsCrest, hsCrest, 0.70710678, 0.70710678
          );
          if (crestHit.x < bestT) {
            bestT = crestHit.x;
            let sn = crestHit.yzw;
            hitN = normalize(vec3<f32>(sn.x, max(sn.y, 0.30), sn.z));
            hitKind = 3;
            let hp = ro + rd * crestHit.x;
            let dx = (hp.x - cx) / max(hsCrest, 1e-4);
            let dz = (hp.z - cz) / max(hsCrest, 1e-4);
            let keySlot = max(abs(dx), abs(dz)) < 0.32;
            hitAlbedo = select(mix(cGold * 0.92, cIvory * 0.78, 0.20), cFrame * 0.30, keySlot);
            hitMetal = select(0.86, 0.45, keySlot);
            hitRough = select(0.18, 0.34, keySlot);
            hitEmissive = select(cGold * 0.14, vec3<f32>(0.0), keySlot);
          }
        } else {
          // Player-Placed Crystalline 8-Ray Star Prism
          let isWrong = (flags & 32) != 0;
          let remPulse = select(0.58, 0.75 + 0.35 * sin(flashT * 8.0), flashT > 0.01);
          let radBase = cs * 0.19 * scale;
          let cylY0 = liftY - 0.005;
          let cylY1 = liftY + 0.022 * scale;
          let cylHit = intersectCylinderY(ro, rd, cx, cz, cylY0, cylY1, radBase);
          if (cylHit.x < bestT) {
            bestT = cylHit.x;
            let hp = ro + rd * cylHit.x;
            if (cylHit.y > 0.5) {
              hitN = vec3<f32>(0.0, 1.0, 0.0);
            } else {
              hitN = normalize(vec3<f32>(hp.x - cx, 0.18, hp.z - cz));
            }
            hitKind = 3;
            let baseCol = mix(cPlate, cAccent, 0.42);
            hitAlbedo = select(baseCol, cCrimson * 0.92, isWrong);
            hitMetal = 0.58;
            hitRough = 0.20;
            hitEmissive = select(cAccent * 0.14, cCrimson * (0.24 + 0.30 * remPulse), isWrong);
          }

          // Crossed 8-arm Star Prism rays (0 deg & 45 deg crisp compass crystal bars)
          let starY0 = cylY1 - 0.002;
          let starY1 = cylY1 + 0.072 * scale;
          let armL = cs * 0.35 * scale;
          let armW = cs * 0.068 * scale;
          // Slow ambient spin (frozen at rest orientation while Battery Saver is on)
          let spin = select(0.0, prismSpin(idx, mTime), motion > 0.001 && !isWrong);
          let cs0 = cos(spin);
          let sn0 = sin(spin);
          let cs45 = cos(spin + 0.78539816);
          let sn45 = sin(spin + 0.78539816);
          let hitA = intersectRotatedBox(ro, rd, cx, cz, starY0, starY1, armL, armW, cs0, sn0);
          let hitB = intersectRotatedBox(ro, rd, cx, cz, starY0, starY1, armW, armL, cs0, sn0);
          let hitC = intersectRotatedBox(ro, rd, cx, cz, starY0, starY1, armL * 0.84, armW * 0.84, cs45, sn45);
          let hitD = intersectRotatedBox(ro, rd, cx, cz, starY0, starY1, armW * 0.84, armL * 0.84, cs45, sn45);

          var bestStar = hitA;
          if (hitB.x < bestStar.x) { bestStar = hitB; }
          if (hitC.x < bestStar.x) { bestStar = hitC; }
          if (hitD.x < bestStar.x) { bestStar = hitD; }

          if (bestStar.x < bestT) {
            bestT = bestStar.x;
            let sn = bestStar.yzw;
            hitN = normalize(vec3<f32>(sn.x, max(sn.y, 0.28), sn.z));
            hitKind = 3;
            let isLink = kind == 3 || kind == 4;
            var starCol = mix(cAccent, cIvory, 0.44);
            if (isLink) {
              starCol = mix(evalLinkColor(kind, cGold, cAccent), cIvory, 0.30);
            }
            if (isWrong) {
              starCol = cCrimson * 0.92;
            }
            hitAlbedo = starCol;
            hitMetal = 0.36;
            hitRough = 0.16;
            let prismWave = select(0.26, 0.38 + 0.16 * sin(elapsed * 4.2 - (cx + cz) * 1.4), phase == 1);
            // Occasional crystalline twinkle + glint as a facet turns toward the viewer
            let twinkle = pow(max(sin(mTime * 0.9 + f32(idx) * 2.39), 0.0), 24.0);
            let facetGlint = pow(max(dot(reflect(rd, hitN), normalize(vec3<f32>(0.3, 1.0, 0.4))), 0.0), 18.0);
            hitEmissive = starCol * (prismWave + (twinkle * 0.9 + facetGlint * 0.35) * motion);
            if (isWrong) {
              hitEmissive = cCrimson * (0.28 + 0.34 * remPulse);
            } else if (flashT > 0.01) {
              let fCol = select(cCrimson, cGold, (flags & 16) != 0);
              hitEmissive += fCol * clamp(flashT * 1.4, 0.0, 1.0) * 0.55;
            }
          }
        }
      }
    }
  }
  } // end volHit

  // 4. Linear Lighting + Solar Mood + Single Gamma Encode
  let hitPos = ro + rd * bestT;
  let V = -rd;
  let L = sunDir;
  let H = normalize(L + V);

  let NdotL = max(dot(hitN, L), 0.0);
  let NdotV = max(dot(hitN, V), 0.001);
  let NdotH = max(dot(hitN, H), 0.0);

  var shadow : f32 = 1.0;
  if (hitKind == 0) {
    shadow = computeChamberShadow(hitPos, sunDir, n, cs, halfW, halfH, boardOffZ);
  }

  let keyCol = computeSolarKeyColor(warmth, twilight, sunInt);
  let fillCol = mix(cSkyTop * 0.85, cFrame * 0.45, 0.55) + vec3<f32>(0.10, 0.12, 0.16);
  let bounce = cDeck * 0.14;

  let f0 = mix(vec3<f32>(0.04), hitAlbedo, hitMetal);
  let fresnel = f0 + (vec3<f32>(1.0) - f0) * pow(1.0 - NdotV, 5.0);
  let shininess = mix(110.0, 14.0, hitRough * hitRough);
  let specNorm = (shininess + 8.0) / (8.0 * PI);
  let spec = fresnel * pow(NdotH, shininess) * specNorm * NdotL * shadow;

  let diffWeight = (1.0 - hitMetal) * (1.0 - fresnel * 0.5);
  let direct = (hitAlbedo * diffWeight * NdotL * shadow + spec) * keyCol;
  let ambient = hitAlbedo * (fillCol * (0.55 + 0.45 * hitN.y) + bounce) * (0.45 + 0.55 * shadow);

  var color = direct + ambient + hitEmissive;
  let vig = 1.0 - dot(ndc * vec2<f32>(0.36, 0.26), ndc * vec2<f32>(0.36, 0.26));
  color *= clamp(vig, 0.74, 1.05);
  return finalizeColor(color);
}
