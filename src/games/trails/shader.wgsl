// Trails — Self-Contained WebGPU WGSL Analytical O(1) Raytracer
// Appended to src/renderer/common.wgsl. Exact 1068-float ABI parity with sim/games/trails.

struct EdgeItem {
  a : vec4<f32>, // edgeKind (0=norm,1=blockedBorder,2=blockedBySquare), state (0=empty,1=trail,2=cross), isVertical (0/1), packed trail path (see decodeTrailPath)
  b : vec4<f32>, // flags (1=autoCross,2=hover,4=error,8=hintAdd,16=hintRem,32=victoryLoop), animProg, flashTimer, liftY
};

struct SceneData {
  h0    : vec4<f32>, // elapsedSec, gridN, cellSize, boardOffZ
  h1    : vec4<f32>, // hintEdgeIdx, hintPulseTimer, phase, themeIdx
  h2    : vec4<f32>, // victoryT, victoryWaveRadius, boardHalfW, boardHalfH
  h3    : vec4<f32>, // sunDirX, sunDirY, sunDirZ, sunIntensity
  h4    : vec4<f32>, // solarWarmth, solarTwilight, hoveredEdgeIdx, dragActive
  h5    : vec4<f32>, // selectedEdgeIdx, autoCrossout, progressRatio, hintAction
  h6    : vec4<f32>, // hoveredCellIdx, alertKind, alertTimer, pad
  h7    : vec4<f32>,
  pal   : array<vec4<f32>, 6>,
  cells : array<vec4<f32>, 36>,  // clue (0..3), cellKind (0=norm,1=blockedSq), flags (1=sat,2=err,4=insideVic), flashTimer
  verts : array<vec4<f32>, 49>,  // vertKind (0=norm,1=beacon), degree (0..2), flags (1=lit,2=err,4=hover), flashTimer
  edges : array<EdgeItem, 84>,
};

@group(0) @binding(0) var<uniform> uRender : RenderUniforms;
@group(0) @binding(1) var<storage, read> scene : SceneData;

fn sdTrailsDigit(p : vec2<f32>, digit : i32) -> f32 {
  if (digit == 1) {
    let stem = sdSegment(p, vec2<f32>(0.04, -0.34), vec2<f32>(0.04, 0.34));
    let serif = sdSegment(p, vec2<f32>(-0.14, 0.19), vec2<f32>(0.04, 0.34));
    let base = sdSegment(p, vec2<f32>(-0.16, -0.34), vec2<f32>(0.21, -0.34));
    return min(stem, min(serif, base));
  }
  if (digit == 2) {
    let s0 = sdSegment(p, vec2<f32>(-0.19, 0.21), vec2<f32>(-0.07, 0.34));
    let s1 = sdSegment(p, vec2<f32>(-0.07, 0.34), vec2<f32>(0.11, 0.34));
    let s2 = sdSegment(p, vec2<f32>(0.11, 0.34), vec2<f32>(0.20, 0.21));
    let s3 = sdSegment(p, vec2<f32>(0.20, 0.21), vec2<f32>(0.20, 0.08));
    let s4 = sdSegment(p, vec2<f32>(0.20, 0.08), vec2<f32>(-0.20, -0.34));
    let s5 = sdSegment(p, vec2<f32>(-0.20, -0.34), vec2<f32>(0.21, -0.34));
    return min(min(s0, s1), min(min(s2, s3), min(s4, s5)));
  }
  // digit == 3
  let t0 = sdSegment(p, vec2<f32>(-0.18, 0.23), vec2<f32>(-0.06, 0.34));
  let t1 = sdSegment(p, vec2<f32>(-0.06, 0.34), vec2<f32>(0.10, 0.34));
  let t2 = sdSegment(p, vec2<f32>(0.10, 0.34), vec2<f32>(0.20, 0.22));
  let t3 = sdSegment(p, vec2<f32>(0.20, 0.22), vec2<f32>(0.20, 0.11));
  let t4 = sdSegment(p, vec2<f32>(0.20, 0.11), vec2<f32>(0.09, 0.01));
  let w0 = sdSegment(p, vec2<f32>(-0.08, 0.01), vec2<f32>(0.09, 0.01));
  let b0 = sdSegment(p, vec2<f32>(0.09, 0.01), vec2<f32>(0.21, -0.10));
  let b1 = sdSegment(p, vec2<f32>(0.21, -0.10), vec2<f32>(0.21, -0.22));
  let b2 = sdSegment(p, vec2<f32>(0.21, -0.22), vec2<f32>(0.10, -0.34));
  let b3 = sdSegment(p, vec2<f32>(0.10, -0.34), vec2<f32>(-0.08, -0.34));
  let b4 = sdSegment(p, vec2<f32>(-0.08, -0.34), vec2<f32>(-0.19, -0.23));
  let dTop = min(min(t0, t1), min(t2, min(t3, t4)));
  let dBot = min(min(b0, b1), min(b2, min(b3, b4)));
  return min(w0, min(dTop, dBot));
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

// Packed trail path: dir * ((len*2 + closed)*128 + step + 1) — see sim/games/trails/graph.go tracePathOrder.
// Returns (step, len, dir, closed); len == 0 when the edge is not part of a traced trail.
fn decodeTrailPath(v : f32) -> vec4<f32> {
  let mag = i32(abs(v) + 0.5);
  if (mag <= 0) {
    return vec4<f32>(0.0);
  }
  let stepI = (mag % 128) - 1;
  let hi = mag / 128;
  return vec4<f32>(f32(stepI), f32(max(hi / 2, 1)), sign(v), f32(hi % 2));
}

// Soft light pulse flowing along a trail; tA = 0..1 from VertA to VertB.
fn trailPulse(path : vec4<f32>, tA : f32, t : f32) -> f32 {
  if (path.y < 0.5) {
    return 0.0;
  }
  let along = select(1.0 - tA, tA, path.z > 0.0);
  let pos = path.x + clamp(along, 0.0, 1.0);
  var spacing : f32 = 5.0;
  if (path.w > 0.5) {
    spacing = path.y / max(1.0, round(path.y / 5.0));
  }
  let w = fract((pos - t * 1.6) / spacing);
  let d = min(w, 1.0 - w) * spacing;
  return exp(-d * d / 0.30);
}

fn horizEdgeIdx(n : i32, vr : i32, c : i32) -> i32 {
  return vr * n + c;
}

fn vertEdgeIdx(n : i32, r : i32, vc : i32) -> i32 {
  return n * (n + 1) + r * (n + 1) + vc;
}

fn computeTrailsShadow(
  p : vec3<f32>,
  sunDir : vec3<f32>,
  n : i32,
  cs : f32,
  halfW : f32,
  halfH : f32,
  boardOffZ : f32,
) -> f32 {
  if (abs(p.x) > halfW + 0.08 || abs(p.z - boardOffZ) > halfH + 0.08) {
    return 1.0;
  }
  let shOff = vec2<f32>(sunDir.x, sunDir.z) / max(sunDir.y, 0.28);
  let col0 = clamp(i32(floor((p.x + halfW) / cs)), 0, n - 1);
  let row0 = clamp(i32(floor((p.z - boardOffZ + halfH) / cs)), 0, n - 1);
  var occ : f32 = 1.0;

  // Blocked Squares in local 3x3
  for (var dr : i32 = -1; dr <= 1; dr = dr + 1) {
    let rr = row0 + dr;
    if (rr < 0 || rr >= n) { continue; }
    for (var dc : i32 = -1; dc <= 1; dc = dc + 1) {
      let cc = col0 + dc;
      if (cc < 0 || cc >= n) { continue; }
      let cl = scene.cells[rr * n + cc];
      if (i32(cl.y + 0.5) == 1) {
        let cx = (f32(cc) - f32(n - 1) * 0.5) * cs;
        let cz = (f32(rr) - f32(n - 1) * 0.5) * cs + boardOffZ;
        let sp = p.xz + shOff * 0.058;
        let d = sdBox2(sp - vec2<f32>(cx, cz), vec2<f32>(cs * 0.485));
        occ = min(occ, smoothstep(-0.02, 0.085, d));
      }
    }
  }

  // Local trails & blocked borders around center cell
  let rMin = max(0, row0 - 1);
  let rMax = min(n, row0 + 2);
  let cMin = max(0, col0 - 1);
  let cMax = min(n, col0 + 2);

  for (var vr : i32 = rMin; vr <= rMax; vr = vr + 1) {
    let ez = (f32(vr) - f32(n) * 0.5) * cs + boardOffZ;
    for (var cc : i32 = max(0, col0 - 1); cc <= min(n - 1, col0 + 1); cc = cc + 1) {
      let ed = scene.edges[horizEdgeIdx(n, vr, cc)];
      let kind = i32(ed.a.x + 0.5);
      let st = i32(ed.a.y + 0.5);
      let anim = ed.b.y;
      if (kind == 1 || (st == 1 && anim > 0.1)) {
        let ex = (f32(cc) + 0.5 - f32(n) * 0.5) * cs;
        let hLen = select(cs * 0.48 * anim, cs * 0.44, kind == 1);
        let hThk = select(cs * 0.078 * anim, cs * 0.090, kind == 1);
        let sp = p.xz + shOff * select(0.038, 0.048, kind == 1);
        let d = sdBox2(sp - vec2<f32>(ex, ez), vec2<f32>(hLen, hThk));
        occ = min(occ, smoothstep(-0.015, 0.070, d));
      }
    }
  }

  for (var rr : i32 = max(0, row0 - 1); rr <= min(n - 1, row0 + 1); rr = rr + 1) {
    let ez = (f32(rr) + 0.5 - f32(n) * 0.5) * cs + boardOffZ;
    for (var vc : i32 = cMin; vc <= cMax; vc = vc + 1) {
      let ed = scene.edges[vertEdgeIdx(n, rr, vc)];
      let kind = i32(ed.a.x + 0.5);
      let st = i32(ed.a.y + 0.5);
      let anim = ed.b.y;
      if (kind == 1 || (st == 1 && anim > 0.1)) {
        let ex = (f32(vc) - f32(n) * 0.5) * cs;
        let hLen = select(cs * 0.48 * anim, cs * 0.44, kind == 1);
        let hThk = select(cs * 0.078 * anim, cs * 0.090, kind == 1);
        let sp = p.xz + shOff * select(0.038, 0.048, kind == 1);
        let d = sdBox2(sp - vec2<f32>(ex, ez), vec2<f32>(hThk, hLen));
        occ = min(occ, smoothstep(-0.015, 0.070, d));
      }
    }
  }

  // Corner Beacons shadow
  let stride = n + 1;
  for (var vr : i32 = rMin; vr <= rMax; vr = vr + 1) {
    for (var vc : i32 = cMin; vc <= cMax; vc = vc + 1) {
      let vt = scene.verts[vr * stride + vc];
      if (i32(vt.x + 0.5) == 1) {
        let vx = (f32(vc) - f32(n) * 0.5) * cs;
        let vz = (f32(vr) - f32(n) * 0.5) * cs + boardOffZ;
        let sp = p.xz + shOff * 0.056;
        let d = length(sp - vec2<f32>(vx, vz)) - cs * 0.125;
        occ = min(occ, smoothstep(-0.015, 0.065, d));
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
  let hintPulse = scene.h1.y;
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
  let hovCell   = i32(scene.h6.x + 0.5);
  let satRatio  = scene.h5.z;
  let motion    = clamp(uRender.motion, 0.0, 1.0);
  let mTime     = uRender.timeSec;

  let cSkyTop  = toLinear(scene.pal[0].rgb);
  let cFrame   = toLinear(scene.pal[1].rgb);
  let cDeck    = toLinear(scene.pal[2].rgb);
  let cPlate   = toLinear(scene.pal[3].rgb);
  let cAccent  = toLinear(scene.pal[4].rgb);
  let cGold    = toLinear(scene.pal[5].rgb);
  let cCrimson = toLinear(vec3<f32>(0.96, 0.08, 0.14));
  let cIvory   = mix(toLinear(vec3<f32>(0.94, 0.95, 0.98)), cPlate, 0.12);

  var bestT : f32 = 1e9;
  var hitN  = vec3<f32>(0.0, 1.0, 0.0);
  var hitAlbedo = evalSolarSky(ndc, cSkyTop, cFrame, warmth, twilight);
  var hitRough : f32 = 0.55;
  var hitMetal : f32 = 0.05;
  var hitEmissive = vec3<f32>(0.0);
  var hitKind : i32 = 0;

  // 1. Board Surface Plane (y = 0, O(1) cell/edge/vertex overlay)
  let tPlane = intersectPlaneY(ro, rd, 0.0);
  var planeCol0 : i32 = 0;
  var planeRow0 : i32 = 0;
  if (tPlane > 0.0) {
    bestT = tPlane;
    let p = ro + rd * tPlane;
    let lp = vec2<f32>(p.x, p.z - boardOffZ);
    let dBoard = sdBox2(lp, vec2<f32>(halfW + 0.095, halfH + 0.095));
    let dFrame = sdBox2(lp, vec2<f32>(halfW + 0.275, halfH + 0.275));
    planeCol0 = clamp(i32(floor((lp.x + halfW) / cs)), 0, n - 1);
    planeRow0 = clamp(i32(floor((lp.y + halfH) / cs)), 0, n - 1);

    if (dBoard <= 0.0) {
      let cc = planeCol0;
      let rr = planeRow0;
      let cellIdx = rr * n + cc;
      let cl = scene.cells[cellIdx];
      let clue = i32(cl.x + 0.5);
      let cellKind = i32(cl.y + 0.5);
      let cFlags = i32(cl.z + 0.5);
      let cFlash = cl.w;

      let cx = (f32(cc) - f32(n - 1) * 0.5) * cs;
      let cz = (f32(rr) - f32(n - 1) * 0.5) * cs + boardOffZ;
      let q = (p.xz - vec2<f32>(cx, cz)) / cs;

      let cellBorder = max(abs(q.x), abs(q.y));
      let grooveMask = smoothstep(0.415, 0.475, cellBorder);
      let grain = valueNoise(lp * 18.0);
      let checkTint = select(0.97, 1.03, ((cc + rr) & 1) == 0);

      let stoneLift = mix(cPlate * 1.48, toLinear(vec3<f32>(0.42, 0.46, 0.54)), 0.35);
      var floorCol = mix(cDeck * 1.25, stoneLift, 0.65) * checkTint * (0.95 + 0.08 * grain);
      if ((cFlags & 4) != 0) {
        // Warm interior courtyard glow when loop completes
        let fillTint = mix(cGold, cAccent, 0.35);
        floorCol = mix(floorCol, fillTint * 0.85, 0.32);
        hitEmissive += fillTint * 0.18;
      } else if ((cFlags & 1) != 0) {
        let satRim = smoothstep(0.32, 0.45, cellBorder) * (1.0 - smoothstep(0.45, 0.49, cellBorder));
        let satTint = mix(cAccent, cGold, 0.42);
        floorCol = mix(floorCol, satTint * 0.68, 0.14 + satRim * 0.20);
        hitEmissive += satTint * satRim * 0.16;
      }
      if (cellIdx == hovCell && cellKind == 0) {
        floorCol = mix(floorCol, cPlate * 1.15, 0.14);
      }
      // Subtle recessed channel along grid borders
      floorCol = mix(floorCol, cFrame * 0.30, grooveMask * 0.68);

      // Cell error flash or celebratory satisfaction ripple
      if ((cFlags & 2) != 0 && cFlash > 0.01) {
        let eWash = 1.0 - smoothstep(0.28, 0.47, cellBorder);
        hitEmissive += cCrimson * clamp(cFlash * 1.4, 0.0, 1.0) * eWash * 0.55;
      } else if ((cFlags & 8) != 0 && cFlash > 0.01) {
        let satProg = 1.0 - clamp(cFlash / 0.55, 0.0, 1.0);
        let rippleRad = mix(0.06, 0.52, satProg);
        let ripple = 1.0 - smoothstep(0.0, 0.16, abs(length(q) - rippleRad));
        let fade = (1.0 - satProg) * (1.0 - satProg);
        let satCol = mix(cAccent, cGold, 0.52);
        hitEmissive += satCol * (ripple * 0.58 + (1.0 - smoothstep(0.18, 0.48, cellBorder)) * 0.24) * fade;
      }

      // Crisp 1 / 2 / 3 Clue Numeral
      if (cellKind == 0 && clue >= 1 && clue <= 3) {
        let dq = vec2<f32>(q.x, -q.y) * 2.15;
        let dDig = sdTrailsDigit(dq, clue);
        let halo = 1.0 - smoothstep(0.068, 0.125, dDig);
        let fill = 1.0 - smoothstep(0.036, 0.072, dDig);
        var digCol = cIvory;
        var digGlow = vec3<f32>(0.0);
        if ((cFlags & 2) != 0 && cFlash > 0.01) {
          digCol = cCrimson;
          digGlow = cCrimson * 0.52;
        } else if ((cFlags & 1) != 0) {
          digCol = mix(cAccent, cGold, 0.45);
          digGlow = digCol * 0.46;
        }
        floorCol = mix(floorCol, cFrame * 0.14, halo * 0.84);
        floorCol = mix(floorCol, digCol, fill * 0.98);
        hitEmissive += digGlow * fill;
      }

      // Check the 4 edges bordering (cc, rr) for floor markers (Trail Underglow, Sealed Blocked Seam, Manual X, Auto-crossout dot, Hover, Hint, Error)
      var cellEdges = array<i32, 4>(
        horizEdgeIdx(n, rr, cc),
        vertEdgeIdx(n, rr, cc + 1),
        horizEdgeIdx(n, rr + 1, cc),
        vertEdgeIdx(n, rr, cc),
      );
      var edgeMids = array<vec2<f32>, 4>(
        vec2<f32>(0.0, -0.5),
        vec2<f32>(0.5, 0.0),
        vec2<f32>(0.0, 0.5),
        vec2<f32>(-0.5, 0.0),
      );
      let cSealAccent = toLinear(vec3<f32>(0.78, 0.34, 0.22));
      for (var k : i32 = 0; k < 4; k = k + 1) {
        let eIdx = cellEdges[k];
        let ed = scene.edges[eIdx];
        let eKind = i32(ed.a.x + 0.5);
        let eState = i32(ed.a.y + 0.5);
        let eFlags = i32(ed.b.x + 0.5);
        let eAnim = ed.b.y;
        let eFlash = ed.b.z;

        let eq = q - edgeMids[k];
        var dAlong : f32 = 0.0;
        var dPerp : f32 = 0.0;
        if (k == 0 || k == 2) {
          dAlong = abs(eq.x);
          dPerp = abs(eq.y);
        } else {
          dAlong = abs(eq.y);
          dPerp = abs(eq.x);
        }

        let inLane = (1.0 - smoothstep(0.055, 0.115, dPerp)) * (1.0 - smoothstep(0.38, 0.49, dAlong));
        if (eKind != 0) {
          // Off-limits border seam: crisp dark sealed gutter hugging blocked edge
          let sealBand = (1.0 - smoothstep(0.025, 0.062, dPerp)) * (1.0 - smoothstep(0.44, 0.50, dAlong));
          if (sealBand > 0.005) {
            let stripeCoord = select(eq.y, eq.x, k == 0 || k == 2);
            let tick = smoothstep(0.30, 0.70, sin(stripeCoord * 24.0));
            let seamCol = mix(toLinear(vec3<f32>(0.04, 0.05, 0.08)), cSealAccent * 0.42, tick * 0.28);
            floorCol = mix(floorCol, seamCol, sealBand * 0.90);
            if (eFlash > 0.01) {
              hitEmissive += cCrimson * sealBand * clamp(eFlash * 1.4, 0.0, 1.0) * 0.72;
            }
          }
        } else {
          // Soft bounce underglow beside active drawn trails
          if (eState == 1 && eAnim > 0.04) {
            let glowBand = (1.0 - smoothstep(0.04, 0.19, dPerp)) * (1.0 - smoothstep(0.40, 0.52, dAlong));
            let popBoost = 1.0 + sin(clamp(eAnim, 0.0, 1.0) * PI) * 1.15;
            let glowCol = mix(cAccent, cGold, 0.20);
            floorCol = mix(floorCol, glowCol * 0.90, glowBand * 0.34 * eAnim);
            hitEmissive += glowCol * glowBand * 0.28 * eAnim * popBoost;
          }
          if (inLane > 0.005) {
            if ((eFlags & 8) != 0) {
              let pMult = select(0.85, 0.85 + 0.45 * sin(hintPulse * 7.5), hintPulse > 0.01);
              floorCol = mix(floorCol, cGold, inLane * 0.58);
              hitEmissive += cGold * inLane * 0.78 * pMult;
            } else if ((eFlags & 16) != 0) {
              let pMult = select(0.85, 0.85 + 0.45 * sin(hintPulse * 8.0), hintPulse > 0.01);
              floorCol = mix(floorCol, cCrimson, inLane * 0.58);
              hitEmissive += cCrimson * inLane * 0.78 * pMult;
            } else if ((eFlags & 4) != 0 && eFlash > 0.01) {
              hitEmissive += cCrimson * inLane * clamp(eFlash * 1.4, 0.0, 1.0) * 0.75;
            } else if ((eFlags & 2) != 0 && eState != 1) {
              floorCol = mix(floorCol, mix(cGold, cIvory, 0.35), inLane * 0.46);
              hitEmissive += cGold * inLane * 0.32;
            }
          }
        }

        // Midpoint Manual X (state == 2) or Auto-crossout dot (flags & 1)
        let dMid = length(eq);
        if (eKind == 0 && dMid < 0.18) {
          if (eState == 2) {
            let arm = 0.095 * clamp(eAnim, 0.15, 1.0);
            let dx1 = sdSegment(eq, vec2<f32>(-arm, -arm), vec2<f32>(arm, arm));
            let dx2 = sdSegment(eq, vec2<f32>(-arm, arm), vec2<f32>(arm, -arm));
            let dX = min(dx1, dx2);
            let outM = 1.0 - smoothstep(0.026, 0.044, dX);
            let inM = 1.0 - smoothstep(0.015, 0.028, dX);
            floorCol = mix(floorCol, cFrame * 0.20, outM * 0.78);
            floorCol = mix(floorCol, cIvory, inM * 0.94);
          } else if (eState == 0 && (eFlags & 1) != 0) {
            let dotM = 1.0 - smoothstep(0.032, 0.052, dMid);
            floorCol = mix(floorCol, cFrame * 0.24, dotM * 0.72);
          }
        }
      }

      // Grid vertex intersection sockets (crisp pins so path endpoints are easy to spot)
      let vCorner = min(
        min(length(q - vec2<f32>(-0.5, -0.5)), length(q - vec2<f32>(0.5, -0.5))),
        min(length(q - vec2<f32>(-0.5, 0.5)), length(q - vec2<f32>(0.5, 0.5))),
      );
      let pinOuter = 1.0 - smoothstep(0.060, 0.088, vCorner);
      let pinInner = 1.0 - smoothstep(0.028, 0.048, vCorner);
      floorCol = mix(floorCol, cFrame * 0.22, pinOuter * 0.88);
      floorCol = mix(floorCol, mix(cPlate, cGold, 0.22), pinInner * 0.75);

      if (phase == 1 && victoryT < 0.98) {
        let ring = 1.0 - smoothstep(0.0, 0.38, abs(length(lp) - waveRad));
        hitEmissive += mix(cAccent, cGold, 0.45) * ring * (1.0 - victoryT) * 0.48;
      }

      hitAlbedo = floorCol;
      hitRough = 0.42;
      hitMetal = 0.08;
    } else if (dFrame <= 0.0) {
      hitAlbedo = cFrame * (1.04 + 0.14 * valueNoise(lp * 14.0));
      hitRough = 0.32;
      hitMetal = 0.14;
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
    vec3<f32>(-halfW - 0.31, -0.02, boardOffZ - halfH - 0.31),
    vec3<f32>( halfW + 0.31, 0.24, boardOffZ + halfH + 0.31),
  );
  if (volHit.x <= volHit.y && volHit.y > 0.0) {
    // 2. Outer Raised Chamfered Frame Rails
    {
      let outerX = halfW + 0.255;
      let outerZ = halfH + 0.255;
      let innerX = halfW + 0.095;
      let innerZ = halfH + 0.095;
      let fh : f32 = 0.060;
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
        }
      }
    }

    // 3. O(1) Blocked Squares (Full-Bleed Stepped Basalt Monoliths sealing all 4 borders)
    let cBronzeWarn = toLinear(vec3<f32>(0.82, 0.38, 0.24));
    for (var dr : i32 = -1; dr <= 1; dr = dr + 1) {
      let rr = planeRow0 + dr;
      if (rr < 0 || rr >= n) { continue; }
      for (var dc : i32 = -1; dc <= 1; dc = dc + 1) {
        let cc = planeCol0 + dc;
        if (cc < 0 || cc >= n) { continue; }
        let cl = scene.cells[rr * n + cc];
        if (i32(cl.y + 0.5) != 1) { continue; }
        let cx = (f32(cc) - f32(n - 1) * 0.5) * cs;
        let cz = (f32(rr) - f32(n - 1) * 0.5) * cs + boardOffZ;
        let cFlash = cl.w;
        let monolithDark = mix(cFrame * 0.14, toLinear(vec3<f32>(0.045, 0.055, 0.080)), 0.65);

        // 3a. Full-bleed outer plinth physically covering and sealing the 4 border channels
        let hsBase = cs * 0.492;
        let pmin = vec3<f32>(cx - hsBase, -0.015, cz - hsBase);
        let pmax = vec3<f32>(cx + hsBase, 0.066, cz + hsBase);
        let tBase = intersectAABB(ro, invRd, pmin, pmax);
        if (tBase.x > 0.0 && tBase.x <= tBase.y && tBase.x < bestT) {
          bestT = tBase.x;
          let hp = ro + rd * tBase.x;
          let rawN = boxNormal(hp, pmin, pmax);
          let isSide = abs(rawN.y) < 0.5;
          hitN = select(rawN, normalize(vec3<f32>(rawN.x * 0.45, 0.89, rawN.z * 0.45)), isSide);
          hitKind = 2;
          let lx = (hp.x - cx) / hsBase;
          let lz = (hp.z - cz) / hsBase;
          let bEdge = max(abs(lx), abs(lz));
          let flange = smoothstep(0.84, 0.94, bEdge);
          let stripe = smoothstep(0.25, 0.65, sin((lx + lz) * 18.0));
          let cornerBolt = length(vec2<f32>(abs(lx), abs(lz)) - vec2<f32>(0.88, 0.88)) < 0.065;
          var pCol = mix(monolithDark, cBronzeWarn * 0.58, flange * (0.45 + 0.45 * stripe));
          if (cornerBolt && !isSide) {
            pCol = mix(cBronzeWarn, cGold, 0.45);
          }
          hitAlbedo = pCol;
          hitRough = mix(0.38, 0.24, flange);
          hitMetal = mix(0.28, 0.58, flange);
          hitEmissive = select(cBronzeWarn * flange * 0.06, cCrimson * clamp(cFlash * 1.4, 0.0, 1.0) * 0.62, cFlash > 0.01);
        }

        // 3b. Raised beveled capstone with high-contrast carved X emblem
        let hsCap = cs * 0.395;
        let bmin = vec3<f32>(cx - hsCap, 0.062, cz - hsCap);
        let bmax = vec3<f32>(cx + hsCap, 0.116, cz + hsCap);
        let tP = intersectAABB(ro, invRd, bmin, bmax);
        if (tP.x > 0.0 && tP.x <= tP.y && tP.x < bestT) {
          bestT = tP.x;
          let hp = ro + rd * tP.x;
          let rawN = boxNormal(hp, bmin, bmax);
          let isSide = abs(rawN.y) < 0.5;
          hitN = select(rawN, normalize(vec3<f32>(rawN.x * 0.55, 0.84, rawN.z * 0.55)), isSide);
          hitKind = 2;
          let lx = (hp.x - cx) / hsCap;
          let lz = (hp.z - cz) / hsCap;
          let xMark = min(abs(lx - lz), abs(lx + lz));
          let border = max(abs(lx), abs(lz));
          let rim = smoothstep(0.76, 0.90, border);
          let xInlay = (1.0 - smoothstep(0.11, 0.20, xMark)) * (1.0 - smoothstep(0.74, 0.84, border));
          let emblemCol = mix(cBronzeWarn * 0.95, cGold * 0.85, 0.35);
          var capCol = monolithDark * 1.15;
          capCol = mix(capCol, mix(cPlate * 0.55, cBronzeWarn * 0.72, 0.50), rim * 0.82);
          capCol = mix(capCol, emblemCol, select(0.0, xInlay * 0.95, !isSide));
          hitAlbedo = capCol;
          hitRough = mix(0.36, 0.20, max(rim, xInlay));
          hitMetal = mix(0.26, 0.62, max(rim, xInlay));
          hitEmissive = select(emblemCol * xInlay * 0.14, cCrimson * clamp(cFlash * 1.4, 0.0, 1.0) * 0.65, cFlash > 0.01);
        }
      }
    }

    // 4. O(1) Local Edges: Blocked Borders, Active Trails, and Hint Ghost Rails
    let rMin = max(0, planeRow0 - 1);
    let rMax = min(n, planeRow0 + 2);
    let cMin = max(0, planeCol0 - 1);
    let cMax = min(n, planeCol0 + 2);

    // 4a. Horizontal Edges in neighborhood
    for (var vr : i32 = rMin; vr <= rMax; vr = vr + 1) {
      let ez = (f32(vr) - f32(n) * 0.5) * cs + boardOffZ;
      for (var cc : i32 = max(0, planeCol0 - 1); cc <= min(n - 1, planeCol0 + 1); cc = cc + 1) {
        let ed = scene.edges[horizEdgeIdx(n, vr, cc)];
        let eKind = i32(ed.a.x + 0.5);
        let eState = i32(ed.a.y + 0.5);
        let loopOrd = ed.a.w;
        let eFlags = i32(ed.b.x + 0.5);
        let eAnim = ed.b.y;
        let eFlash = ed.b.z;
        let liftY = ed.b.w;
        let ex = (f32(cc) + 0.5 - f32(n) * 0.5) * cs;

        if (eKind == 1) {
          let hx = cs * 0.44;
          let hz = cs * 0.090;
          let bmin = vec3<f32>(ex - hx, -0.012, ez - hz);
          let bmax = vec3<f32>(ex + hx, 0.084, ez + hz);
          let tB = intersectAABB(ro, invRd, bmin, bmax);
          if (tB.x > 0.0 && tB.x <= tB.y && tB.x < bestT) {
            bestT = tB.x;
            let hp = ro + rd * tB.x;
            let rawN = boxNormal(hp, bmin, bmax);
            let isSide = abs(rawN.y) < 0.5;
            hitN = select(rawN, normalize(vec3<f32>(rawN.x * 0.4, 0.90, rawN.z * 0.4)), isSide);
            hitKind = 3;
            let lx = (hp.x - ex) / hx;
            let lz = (hp.z - ez) / hz;
            let stripe = smoothstep(0.22, 0.62, sin((lx * 14.0) + lz * 2.2));
            let endCap = smoothstep(0.80, 0.92, abs(lx));
            let wallCol = mix(cFrame * 0.16, toLinear(vec3<f32>(0.045, 0.055, 0.08)), 0.68);
            hitAlbedo = mix(wallCol, mix(cBronzeWarn, cGold, 0.25), max(stripe * 0.58, endCap * 0.65));
            hitMetal = 0.48;
            hitRough = 0.24;
            hitEmissive = select(cBronzeWarn * stripe * 0.10, cCrimson * clamp(eFlash * 1.4, 0.0, 1.0) * 0.72, eFlash > 0.01);
          }
        } else if (eKind == 0 && eState == 1 && eAnim > 0.04) {
          let sc = clamp(eAnim, 0.05, 1.0);
          let popSin = sin(sc * PI);
          let hx = cs * 0.50 * sc;
          let hz = cs * 0.078 * sc;
          let bmin = vec3<f32>(ex - hx, -0.008, ez - hz);
          let bmax = vec3<f32>(ex + hx, 0.058 * sc + popSin * 0.022 + liftY, ez + hz);
          let tT = intersectAABB(ro, invRd, bmin, bmax);
          if (tT.x > 0.0 && tT.x <= tT.y && tT.x < bestT) {
            bestT = tT.x;
            let hp = ro + rd * tT.x;
            let rawN = boxNormal(hp, bmin, bmax);
            let isSide = abs(rawN.y) < 0.5;
            let across = clamp((hp.z - ez) / max(hz, 0.001), -1.0, 1.0);
            let crownN = normalize(vec3<f32>(0.0, 0.90, across * 0.44));
            hitN = select(crownN, normalize(vec3<f32>(rawN.x * 0.42, 0.88, rawN.z * 0.42)), isSide);
            hitKind = 4;
            let isWrong = (eFlags & 16) != 0;
            let spine = 1.0 - smoothstep(0.16, 0.76, abs(across));
            var trailCol = mix(cAccent, mix(cAccent, cIvory, 0.64), spine);
            if (isWrong) {
              trailCol = cCrimson * 0.92;
            }
            hitAlbedo = trailCol;
            hitMetal = mix(0.52, 0.22, spine);
            hitRough = mix(0.20, 0.12, spine);
            var em = mix(cAccent, cIvory, 0.45) * (0.26 + spine * 0.34) + mix(cGold, cIvory, 0.5) * popSin * 0.55;
            if (isWrong) {
              let pMult = select(0.75, 0.75 + 0.45 * sin(hintPulse * 8.0), hintPulse > 0.01);
              em = cCrimson * (0.38 + 0.38 * pMult);
            } else if ((eFlags & 32) != 0) {
              let loopNorm = (decodeTrailPath(loopOrd).x + 0.5) / max(decodeTrailPath(loopOrd).y, 1.0);
              let waveDist = abs(fract(loopNorm - victoryT * 1.2 + 1.0) - 0.5);
              let waveAmt = smoothstep(0.26, 0.0, waveDist) * (1.0 - victoryT * 0.5);
              hitAlbedo = mix(trailCol, cGold, waveAmt * 0.70);
              em += mix(cGold, cIvory, 0.35) * (0.28 + waveAmt * 1.05);
            } else if ((eFlags & 2) != 0) {
              em += cGold * 0.30;
            }
            if (!isWrong && motion > 0.001) {
              let tA = (hp.x - (ex - cs * 0.5)) / cs;
              let pulse = trailPulse(decodeTrailPath(loopOrd), tA, mTime);
              em += mix(cIvory, cGold, 0.35 + 0.4 * uRender.energy) * pulse * (0.55 + 0.45 * spine) * motion;
            }
            hitEmissive = em;
          }
        } else if (eKind == 0 && (eFlags & 8) != 0) {
          // Hint Add golden rail mesh
          let hx = cs * 0.44;
          let hz = cs * 0.056;
          let bmin = vec3<f32>(ex - hx, -0.004, ez - hz);
          let bmax = vec3<f32>(ex + hx, 0.042, ez + hz);
          let tH = intersectAABB(ro, invRd, bmin, bmax);
          if (tH.x > 0.0 && tH.x <= tH.y && tH.x < bestT) {
            bestT = tH.x;
            let hp = ro + rd * tH.x;
            hitN = boxNormal(hp, bmin, bmax);
            hitKind = 4;
            let pMult = select(0.82, 0.82 + 0.45 * sin(hintPulse * 7.5), hintPulse > 0.01);
            hitAlbedo = mix(cGold, cIvory, 0.30);
            hitMetal = 0.55;
            hitRough = 0.16;
            hitEmissive = cGold * 0.72 * pMult;
          }
        }
      }
    }

    // 4b. Vertical Edges in neighborhood
    for (var rr : i32 = max(0, planeRow0 - 1); rr <= min(n - 1, planeRow0 + 1); rr = rr + 1) {
      let ez = (f32(rr) + 0.5 - f32(n) * 0.5) * cs + boardOffZ;
      for (var vc : i32 = cMin; vc <= cMax; vc = vc + 1) {
        let ed = scene.edges[vertEdgeIdx(n, rr, vc)];
        let eKind = i32(ed.a.x + 0.5);
        let eState = i32(ed.a.y + 0.5);
        let loopOrd = ed.a.w;
        let eFlags = i32(ed.b.x + 0.5);
        let eAnim = ed.b.y;
        let eFlash = ed.b.z;
        let liftY = ed.b.w;
        let ex = (f32(vc) - f32(n) * 0.5) * cs;

        if (eKind == 1) {
          let hx = cs * 0.090;
          let hz = cs * 0.44;
          let bmin = vec3<f32>(ex - hx, -0.012, ez - hz);
          let bmax = vec3<f32>(ex + hx, 0.084, ez + hz);
          let tB = intersectAABB(ro, invRd, bmin, bmax);
          if (tB.x > 0.0 && tB.x <= tB.y && tB.x < bestT) {
            bestT = tB.x;
            let hp = ro + rd * tB.x;
            let rawN = boxNormal(hp, bmin, bmax);
            let isSide = abs(rawN.y) < 0.5;
            hitN = select(rawN, normalize(vec3<f32>(rawN.x * 0.4, 0.90, rawN.z * 0.4)), isSide);
            hitKind = 3;
            let lx = (hp.x - ex) / hx;
            let lz = (hp.z - ez) / hz;
            let stripe = smoothstep(0.22, 0.62, sin((lz * 14.0) + lx * 2.2));
            let endCap = smoothstep(0.80, 0.92, abs(lz));
            let wallCol = mix(cFrame * 0.16, toLinear(vec3<f32>(0.045, 0.055, 0.08)), 0.68);
            hitAlbedo = mix(wallCol, mix(cBronzeWarn, cGold, 0.25), max(stripe * 0.58, endCap * 0.65));
            hitMetal = 0.48;
            hitRough = 0.24;
            hitEmissive = select(cBronzeWarn * stripe * 0.10, cCrimson * clamp(eFlash * 1.4, 0.0, 1.0) * 0.72, eFlash > 0.01);
          }
        } else if (eKind == 0 && eState == 1 && eAnim > 0.04) {
          let sc = clamp(eAnim, 0.05, 1.0);
          let popSin = sin(sc * PI);
          let hx = cs * 0.078 * sc;
          let hz = cs * 0.50 * sc;
          let bmin = vec3<f32>(ex - hx, -0.008, ez - hz);
          let bmax = vec3<f32>(ex + hx, 0.058 * sc + popSin * 0.022 + liftY, ez + hz);
          let tT = intersectAABB(ro, invRd, bmin, bmax);
          if (tT.x > 0.0 && tT.x <= tT.y && tT.x < bestT) {
            bestT = tT.x;
            let hp = ro + rd * tT.x;
            let rawN = boxNormal(hp, bmin, bmax);
            let isSide = abs(rawN.y) < 0.5;
            let across = clamp((hp.x - ex) / max(hx, 0.001), -1.0, 1.0);
            let crownN = normalize(vec3<f32>(across * 0.44, 0.90, 0.0));
            hitN = select(crownN, normalize(vec3<f32>(rawN.x * 0.42, 0.88, rawN.z * 0.42)), isSide);
            hitKind = 4;
            let isWrong = (eFlags & 16) != 0;
            let spine = 1.0 - smoothstep(0.16, 0.76, abs(across));
            var trailCol = mix(cAccent, mix(cAccent, cIvory, 0.64), spine);
            if (isWrong) {
              trailCol = cCrimson * 0.92;
            }
            hitAlbedo = trailCol;
            hitMetal = mix(0.52, 0.22, spine);
            hitRough = mix(0.20, 0.12, spine);
            var em = mix(cAccent, cIvory, 0.45) * (0.26 + spine * 0.34) + mix(cGold, cIvory, 0.5) * popSin * 0.55;
            if (isWrong) {
              let pMult = select(0.75, 0.75 + 0.45 * sin(hintPulse * 8.0), hintPulse > 0.01);
              em = cCrimson * (0.38 + 0.38 * pMult);
            } else if ((eFlags & 32) != 0) {
              let loopNorm = (decodeTrailPath(loopOrd).x + 0.5) / max(decodeTrailPath(loopOrd).y, 1.0);
              let waveDist = abs(fract(loopNorm - victoryT * 1.2 + 1.0) - 0.5);
              let waveAmt = smoothstep(0.26, 0.0, waveDist) * (1.0 - victoryT * 0.5);
              hitAlbedo = mix(trailCol, cGold, waveAmt * 0.70);
              em += mix(cGold, cIvory, 0.35) * (0.28 + waveAmt * 1.05);
            } else if ((eFlags & 2) != 0) {
              em += cGold * 0.30;
            }
            if (!isWrong && motion > 0.001) {
              let tA = (hp.z - (ez - cs * 0.5)) / cs;
              let pulse = trailPulse(decodeTrailPath(loopOrd), tA, mTime);
              em += mix(cIvory, cGold, 0.35 + 0.4 * uRender.energy) * pulse * (0.55 + 0.45 * spine) * motion;
            }
            hitEmissive = em;
          }
        } else if (eKind == 0 && (eFlags & 8) != 0) {
          let hx = cs * 0.056;
          let hz = cs * 0.44;
          let bmin = vec3<f32>(ex - hx, -0.004, ez - hz);
          let bmax = vec3<f32>(ex + hx, 0.042, ez + hz);
          let tH = intersectAABB(ro, invRd, bmin, bmax);
          if (tH.x > 0.0 && tH.x <= tH.y && tH.x < bestT) {
            bestT = tH.x;
            let hp = ro + rd * tH.x;
            hitN = boxNormal(hp, bmin, bmax);
            hitKind = 4;
            let pMult = select(0.82, 0.82 + 0.45 * sin(hintPulse * 7.5), hintPulse > 0.01);
            hitAlbedo = mix(cGold, cIvory, 0.30);
            hitMetal = 0.55;
            hitRough = 0.16;
            hitEmissive = cGold * 0.72 * pMult;
          }
        }
      }
    }

    // 5. O(1) Vertices: Seamless Trail Corner Caps, Bright Open Endpoints & Corner Beacons
    let stride = n + 1;
    for (var vr : i32 = rMin; vr <= rMax; vr = vr + 1) {
      let vz = (f32(vr) - f32(n) * 0.5) * cs + boardOffZ;
      for (var vc : i32 = cMin; vc <= cMax; vc = vc + 1) {
        let vt = scene.verts[vr * stride + vc];
        let vKind = i32(vt.x + 0.5);
        let vDeg = i32(vt.y + 0.5);
        let vFlags = i32(vt.z + 0.5);
        let vFlash = vt.w;
        let vx = (f32(vc) - f32(n) * 0.5) * cs;

        if (vDeg > 0) {
          let isOpenEnd = vDeg == 1 && phase == 0;
          let rad = select(cs * 0.082, cs * 0.094, isOpenEnd);
          let capTop = select(0.060, 0.068, isOpenEnd);
          let cylHit = intersectCylinderY(ro, rd, vx, vz, -0.008, capTop, rad);
          if (cylHit.x < bestT) {
            bestT = cylHit.x;
            let hp = ro + rd * cylHit.x;
            let rFrac = clamp(length(vec2<f32>(hp.x - vx, hp.z - vz)) / max(rad, 0.001), 0.0, 1.0);
            if (cylHit.y > 0.5) {
              hitN = normalize(vec3<f32>((hp.x - vx) * 1.4, 1.0, (hp.z - vz) * 1.4));
            } else {
              hitN = normalize(vec3<f32>(hp.x - vx, 0.24, hp.z - vz));
            }
            hitKind = 4;
            let core = 1.0 - smoothstep(0.18, 0.78, rFrac);
            let baseCol = select(mix(cAccent, cIvory, 0.52 * core), mix(cGold, cIvory, 0.55 * core), isOpenEnd);
            hitAlbedo = baseCol;
            hitMetal = mix(0.48, 0.20, core);
            hitRough = 0.15;
            let baseEm = select(mix(cAccent, cIvory, 0.42) * (0.28 + 0.32 * core), mix(cGold, cIvory, 0.48) * (0.45 + 0.45 * core), isOpenEnd);
            hitEmissive = baseEm * select(1.0, 1.35, phase == 1);
          }
        }

        if (vKind == 1) {
          // Corner Beacon pedestal + rotated faceted crystal lantern cap
          let isLit = (vFlags & 1) != 0;
          let isErr = (vFlags & 2) != 0 && vFlash > 0.01;
          let pedHit = intersectCylinderY(ro, rd, vx, vz, -0.010, 0.058, cs * 0.125);
          if (pedHit.x < bestT) {
            bestT = pedHit.x;
            let hp = ro + rd * pedHit.x;
            if (pedHit.y > 0.5) {
              hitN = vec3<f32>(0.0, 1.0, 0.0);
            } else {
              hitN = normalize(vec3<f32>(hp.x - vx, 0.22, hp.z - vz));
            }
            hitKind = 5;
            hitAlbedo = mix(cFrame * 0.42, cGold * 0.82, 0.45);
            hitMetal = 0.72;
            hitRough = 0.24;
            hitEmissive = select(vec3<f32>(0.0), cCrimson * 0.55, isErr);
          }

          let gemHs = cs * 0.095;
          let gemHit = intersectRotatedBox(ro, rd, vx, vz, 0.054, 0.120, gemHs, gemHs, 0.70710678, 0.70710678);
          if (gemHit.x < bestT) {
            bestT = gemHit.x;
            let sn = gemHit.yzw;
            hitN = normalize(vec3<f32>(sn.x, max(sn.y, 0.30), sn.z));
            hitKind = 5;
            if (isErr) {
              hitAlbedo = cCrimson;
              hitEmissive = cCrimson * 0.85;
            } else if (isLit) {
              hitAlbedo = mix(cGold, cIvory, 0.35);
              hitEmissive = cGold * 0.88;
            } else {
              hitAlbedo = mix(cPlate, cGold, 0.35);
              hitEmissive = cGold * 0.18;
            }
            hitMetal = 0.45;
            hitRough = 0.15;
          }
        }
      }
    }
  } // end volHit

  // 6. Linear Lighting + Solar Mood + Single Gamma Encode
  let hitPos = ro + rd * bestT;
  let V = -rd;
  let L = sunDir;
  let H = normalize(L + V);

  let NdotL = max(dot(hitN, L), 0.0);
  let NdotV = max(dot(hitN, V), 0.001);
  let NdotH = max(dot(hitN, H), 0.0);

  var shadow : f32 = 1.0;
  if (hitKind == 0) {
    shadow = computeTrailsShadow(hitPos, sunDir, n, cs, halfW, halfH, boardOffZ);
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
