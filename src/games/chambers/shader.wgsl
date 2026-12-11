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

fn getLineCount(baseVec : i32, idx : i32) -> i32 {
  let v = scene.lines[baseVec + (idx / 4)];
  let slot = idx % 4;
  var f : f32 = v.x;
  if (slot == 1) { f = v.y; }
  else if (slot == 2) { f = v.z; }
  else if (slot == 3) { f = v.w; }
  return i32(f + 0.5);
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
      if (kind == 1) {
        let sp = p.xz + shOff * 0.048;
        let d = sdBox2(sp - vec2<f32>(cx, cz), vec2<f32>(cs * 0.36));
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
  let victoryT  = scene.h2.x;
  let waveRad   = scene.h2.y;
  let halfW     = scene.h2.z;
  let halfH     = scene.h2.w;
  let sunDir    = normalize(scene.h3.xyz);
  let sunInt    = scene.h3.w;
  let warmth    = scene.h4.x;
  let twilight  = scene.h4.y;

  let cSkyTop  = toLinear(scene.pal[0].rgb);
  let cFrame   = toLinear(scene.pal[1].rgb);
  let cDeck    = toLinear(scene.pal[2].rgb);
  let cPlate   = toLinear(scene.pal[3].rgb);
  let cAccent  = toLinear(scene.pal[4].rgb);
  let cGold    = toLinear(scene.pal[5].rgb);
  let cCrimson = toLinear(vec3<f32>(0.96, 0.24, 0.30));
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
    let dFrame = sdBox2(lp, vec2<f32>(halfW + 0.22, halfH + 0.22));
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
      let flags = i32(cl.b.x + 0.5);
      let anim = cl.b.y;
      let flashT = cl.b.z;

      let rm = scene.rooms[rmId];
      let rmQuota = i32(rm.x + 0.5);
      let tintSeed = rm.z;

      let cx = (f32(cc) - f32(n - 1) * 0.5) * cs;
      let cz = (f32(rr) - f32(n - 1) * 0.5) * cs + boardOffZ;
      let q = (p.xz - vec2<f32>(cx, cz)) / cs;

      let cellBorder = max(abs(q.x), abs(q.y));
      let gridLine = smoothstep(0.45, 0.495, cellBorder);
      let grain = valueNoise(lp * 20.0);

      var floorCol = mix(cDeck * 1.38, cPlate * 1.12, 0.24 + 0.16 * tintSeed) * (0.94 + 0.12 * grain);
      if (rmQuota == 1) {
        floorCol = mix(floorCol, cGold * 0.65, 0.12);
      } else if (rmQuota == 3) {
        floorCol = mix(floorCol, cAccent * 0.58, 0.12);
      }
      if ((flags & 2) != 0) {
        floorCol = mix(floorCol, cAccent * 0.50, 0.14);
      }
      floorCol = mix(floorCol, cFrame * 0.72, gridLine * 0.34);

      // Linked Pad floor rune ring inlay
      if (kind == 3 || kind == 4) {
        let linkCol = evalLinkColor(kind, cGold, cAccent);
        let dPad = abs(length(q) - 0.34);
        let sqPad = abs(max(abs(q.x), abs(q.y)) - 0.33);
        let runeMask = max(1.0 - smoothstep(0.028, 0.052, dPad), (1.0 - smoothstep(0.025, 0.048, sqPad)) * 0.6);
        floorCol = mix(floorCol, linkCol * 0.85, runeMask * 0.85);
        hitEmissive += linkCol * runeMask * 0.34;
      }

      // Special 1 / 3 Room carved corner numeral badge
      if ((flags & 64) != 0 && (rmQuota == 1 || rmQuota == 3)) {
        let bq = vec2<f32>((q.x + 0.26) * 4.5, (-q.y - 0.25) * 4.5);
        if (abs(bq.x) < 0.7 && abs(bq.y) < 0.7) {
          let dDig = sdChamberDigit(bq, rmQuota);
          let digMask = 1.0 - smoothstep(0.06, 0.12, dDig);
          let badgeCol = select(cGold, cAccent, rmQuota == 3);
          floorCol = mix(floorCol, badgeCol, digMask * 0.92);
          hitEmissive += badgeCol * digMask * 0.24;
        }
      }

      // Auto-crossout quiet center dot (flags & 1) vs manual X cross (mark == 1)
      if (mark == 1) {
        let sScale = clamp(anim, 0.1, 1.0);
        let arm = 0.23 * sScale;
        let dx1 = sdSegment(q, vec2<f32>(-arm, -arm), vec2<f32>(arm, arm));
        let dx2 = sdSegment(q, vec2<f32>(-arm, arm), vec2<f32>(arm, -arm));
        let xMask = 1.0 - smoothstep(0.036, 0.062, min(dx1, dx2));
        floorCol = mix(floorCol, cPlate * 1.55 + vec3<f32>(0.08), xMask * 0.88);
      } else if (mark == 0 && (flags & 1) != 0) {
        let dotMask = 1.0 - smoothstep(0.055, 0.082, length(q));
        floorCol = mix(floorCol, cFrame * 1.4, dotMask * 0.52);
      }

      // Hover rim highlight
      if ((flags & 8) != 0) {
        let hovMask = smoothstep(0.36, 0.45, cellBorder) * (1.0 - smoothstep(0.45, 0.50, cellBorder));
        hitEmissive += cGold * hovMask * 0.30;
      }
      // Hint ring (16 = place, 32 = remove) & Error flash (4)
      if ((flags & 16) != 0 || (flags & 32) != 0) {
        let isRem = (flags & 32) != 0;
        let hCol = select(cGold, cCrimson, isRem);
        let pulse = select(0.55, 0.65 + 0.35 * sin(flashT * 9.0), flashT > 0.01);
        let ringM = smoothstep(0.30, 0.36, cellBorder) * (1.0 - smoothstep(0.40, 0.46, cellBorder));
        hitEmissive += hCol * ringM * 0.72 * pulse;
      } else if ((flags & 4) != 0 && flashT > 0.01) {
        let eMask = 1.0 - smoothstep(0.28, 0.46, cellBorder);
        hitEmissive += cCrimson * clamp(flashT * 1.4, 0.0, 1.0) * eMask * 0.65;
      }

      if (phase == 1 && victoryT < 0.98) {
        let ring = 1.0 - smoothstep(0.0, 0.36, abs(length(lp) - waveRad));
        hitEmissive += mix(cAccent, cGold, 0.45) * ring * (1.0 - victoryT) * 0.54;
      }

      hitAlbedo = floorCol;
      hitRough = 0.42;
      hitMetal = 0.08;
    } else if (dFrame <= 0.0) {
      hitAlbedo = cFrame * (1.05 + 0.16 * valueNoise(lp * 14.0));
      hitRough = 0.32;
      hitMetal = 0.14;
      hitKind = 1;
    } else {
      let skyBg = evalSolarSky(ndc, cSkyTop, cFrame, warmth, twilight);
      let radialFalloff = exp(-length(lp) * 0.22);
      hitAlbedo = mix(skyBg * 0.75, cFrame * 0.92, radialFalloff * 0.65);
      hitRough = 0.65;
    }
  }

  let volHit = intersectAABB(
    ro,
    invRd,
    vec3<f32>(-halfW - 0.25, -0.02, boardOffZ - halfH - 0.25),
    vec3<f32>( halfW + 0.25, 0.22, boardOffZ + halfH + 0.25),
  );
  if (volHit.x <= volHit.y && volHit.y > 0.0) {

  // 2. Outer Raised Chamfered Frame Rails + 2-Pip Row/Col Quota Pips
  {
    let outerX = halfW + 0.21;
    let outerZ = halfH + 0.21;
    let innerX = halfW + 0.02;
    let innerZ = halfH + 0.02;
    let fh : f32 = 0.064;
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
        hitN = select(rawN, normalize(vec3<f32>(rawN.x * 0.45, 0.89, rawN.z * 0.45)), isSide);
        let baseFrame = cFrame * (0.94 + 0.18 * valueNoise(hp.xz * 14.0));
        hitAlbedo = select(baseFrame, mix(baseFrame * 0.92, cPlate * 0.85, 0.30), isSide);
        hitRough = 0.30;
        hitMetal = 0.16;
        hitEmissive = vec3<f32>(0.0);
        hitKind = 1;

        // Corner brass pins
        let ap = abs(vec2<f32>(hp.x, hp.z - boardOffZ));
        if (ap.x > innerX + 0.01 && ap.y > innerZ + 0.01) {
          if (length(ap - vec2<f32>(innerX + 0.095, innerZ + 0.095)) < 0.026) {
            hitAlbedo = cGold;
            hitMetal = 0.85;
            hitRough = 0.18;
          }
        }
        // Subtle 2-pip indicators along Top (cols) & Left (rows) top faces
        if (!isSide && fi == 0 && abs(hp.x) < halfW) {
          let colF = (hp.x + halfW) / cs;
          let cc = clamp(i32(floor(colF)), 0, n - 1);
          let fx = (fract(colF) - 0.5) * cs;
          let fz = hp.z - (boardOffZ - innerZ - 0.095);
          let cCnt = getLineCount(3, cc);
          let dP0 = length(vec2<f32>(fx + 0.042, fz));
          let dP1 = length(vec2<f32>(fx - 0.042, fz));
          let pipIdx = select(1, 0, dP0 < dP1);
          let dPip = min(dP0, dP1);
          if (dPip < 0.024) {
            let pipGlow = select(cGold, cAccent, cCnt == 2);
            if (pipIdx < cCnt) {
              hitAlbedo = pipGlow;
              hitEmissive = pipGlow * 0.42;
            } else {
              hitAlbedo = cDeck * 0.65;
            }
          }
        } else if (!isSide && fi == 2 && abs(hp.z - boardOffZ) < halfH) {
          let rowF = (hp.z - boardOffZ + halfH) / cs;
          let rr = clamp(i32(floor(rowF)), 0, n - 1);
          let fz = (fract(rowF) - 0.5) * cs;
          let fx = hp.x - (-innerX - 0.095);
          let rCnt = getLineCount(0, rr);
          let dP0 = length(vec2<f32>(fx, fz + 0.042));
          let dP1 = length(vec2<f32>(fx, fz - 0.042));
          let pipIdx = select(1, 0, dP0 < dP1);
          let dPip = min(dP0, dP1);
          if (dPip < 0.024) {
            let pipGlow = select(cGold, cAccent, rCnt == 2);
            if (pipIdx < rCnt) {
              hitAlbedo = pipGlow;
              hitEmissive = pipGlow * 0.42;
            } else {
              hitAlbedo = cDeck * 0.65;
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
      let anim = cl.b.y;
      let flashT = cl.b.z;
      let liftY = cl.b.w;

      // 3a. Interior East Room Wall
      if (cc < n - 1 && (wallMask & 2) != 0) {
        let wx = cx + cs * 0.5;
        let wh : f32 = 0.044;
        let wt : f32 = 0.026;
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
          hitAlbedo = mix(cFrame * 1.12, cGold * 0.72, 0.14);
          hitRough = 0.28;
          hitMetal = 0.24;
          hitEmissive = vec3<f32>(0.0);
          hitKind = 4;
        }
      }

      // 3b. Interior South Room Wall
      if (rr < n - 1 && (wallMask & 4) != 0) {
        let wz = cz + cs * 0.5;
        let wh : f32 = 0.044;
        let wt : f32 = 0.026;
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
          hitAlbedo = mix(cFrame * 1.12, cGold * 0.72, 0.14);
          hitRough = 0.28;
          hitMetal = 0.24;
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

      // 3d. Faceted 3D Star Prism (markState == 2)
      if (mark == 2 && anim > 0.04) {
        let scale = clamp(anim, 0.05, 1.0);
        let radBase = cs * 0.29 * scale;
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
          let isGiven = kind == 2;
          hitAlbedo = select(mix(cPlate, cAccent, 0.35), cGold, isGiven);
          hitMetal = select(0.55, 0.82, isGiven);
          hitRough = 0.22;
          hitEmissive = select(cAccent * 0.12, cGold * 0.16, isGiven);
        }

        // Crossed 8-arm Star Prism rays (0 deg & 45 deg rotated prism bars)
        let starY0 = cylY1 - 0.002;
        let starY1 = cylY1 + 0.068 * scale;
        let armL = cs * 0.31 * scale;
        let armW = cs * 0.13 * scale;
        let hitA = intersectRotatedBox(ro, rd, cx, cz, starY0, starY1, armL, armW, 1.0, 0.0);
        let hitB = intersectRotatedBox(ro, rd, cx, cz, starY0, starY1, armW, armL, 1.0, 0.0);
        let hitC = intersectRotatedBox(ro, rd, cx, cz, starY0, starY1, armL * 0.92, armW * 0.92, 0.70710678, 0.70710678);
        let hitD = intersectRotatedBox(ro, rd, cx, cz, starY0, starY1, armW * 0.92, armL * 0.92, 0.70710678, 0.70710678);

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
          var starCol = mix(cAccent, cIvory, 0.42);
          if (kind == 2) {
            starCol = mix(cGold, cIvory, 0.35);
          } else if (isLink) {
            starCol = mix(evalLinkColor(kind, cGold, cAccent), cIvory, 0.28);
          }
          hitAlbedo = starCol;
          hitMetal = 0.38;
          hitRough = 0.18;
          let prismWave = select(0.24, 0.36 + 0.16 * sin(elapsed * 4.2 - (cx + cz) * 1.4), phase == 1);
          hitEmissive = starCol * prismWave;
          if (flashT > 0.01) {
            let flags = i32(cl.b.x + 0.5);
            let fCol = select(cCrimson, cGold, (flags & 16) != 0);
            hitEmissive += fCol * clamp(flashT * 1.4, 0.0, 1.0) * 0.55;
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
