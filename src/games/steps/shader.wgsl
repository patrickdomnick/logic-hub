// Steps — Self-Contained WebGPU WGSL Analytical O(1) Raytracer
// Appended to src/renderer/common.wgsl. Exact 1120-float ABI parity with sim/games/steps.

struct CellItem {
  a : vec4<f32>, // kind (0=empty,1=num,2=block,3=void), clueOrChevronDir, flags, satFlash
  b : vec4<f32>, // stepIndex, degree, pathOrder, animPop
};

struct EdgeItem {
  a : vec4<f32>, // kind (0=open,1=wall,2=blocked), state (0=empty,1=path,2=cross), flags, animProg
  b : vec4<f32>, // flowCode, flashTimer, midX, midZ
};

struct SceneData {
  h0    : vec4<f32>, // cols, rows, cellSize, boardOriginX
  h1    : vec4<f32>, // boardOriginZ, exitCellIdx, exitDir, startCellIdx
  h2    : vec4<f32>, // sunX, sunY, sunZ, sunIntensity
  h3    : vec4<f32>, // solarWarmth, solarTwilight, shockProgress, phase
  h4    : vec4<f32>, // dragActive, dragStepCount, dragTargetClue, hoveredCellIdx
  h5    : vec4<f32>, // dragTipCellIdx, hoveredEdgeIdx, hintEdgeIdx, hintAction
  h6    : vec4<f32>, // boardHalfW, boardHalfH, walkableCount, activeLinks
  h7    : vec4<f32>, // hintPulseNorm, victoryTimer, themeIdx, pad
  pal   : array<vec4<f32>, 6>,
  cells : array<CellItem, 49>,
  edges : array<EdgeItem, 84>,
};

@group(0) @binding(0) var<uniform> uRender : RenderUniforms;
@group(0) @binding(1) var<storage, read> scene : SceneData;

// Clean geometric SDF digits 1..7 (p in [-0.5, 0.5]^2, +Y is up).
fn sdStepsDigit(p : vec2<f32>, d : i32) -> f32 {
  if (d == 1) {
    let s0 = sdSegment(p, vec2<f32>(0.04, -0.34), vec2<f32>(0.04, 0.34));
    let s1 = sdSegment(p, vec2<f32>(-0.14, 0.19), vec2<f32>(0.04, 0.34));
    let s2 = sdSegment(p, vec2<f32>(-0.16, -0.34), vec2<f32>(0.21, -0.34));
    return min(s0, min(s1, s2));
  }
  if (d == 2) {
    let s0 = sdSegment(p, vec2<f32>(-0.19, 0.21), vec2<f32>(-0.07, 0.34));
    let s1 = sdSegment(p, vec2<f32>(-0.07, 0.34), vec2<f32>(0.11, 0.34));
    let s2 = sdSegment(p, vec2<f32>(0.11, 0.34), vec2<f32>(0.20, 0.21));
    let s3 = sdSegment(p, vec2<f32>(0.20, 0.21), vec2<f32>(0.20, 0.08));
    let s4 = sdSegment(p, vec2<f32>(0.20, 0.08), vec2<f32>(-0.20, -0.34));
    let s5 = sdSegment(p, vec2<f32>(-0.20, -0.34), vec2<f32>(0.21, -0.34));
    return min(min(s0, s1), min(min(s2, s3), min(s4, s5)));
  }
  if (d == 3) {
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
    return min(w0, min(min(min(t0, t1), min(t2, min(t3, t4))), min(min(b0, b1), min(b2, min(b3, b4)))));
  }
  if (d == 4) {
    let s0 = sdSegment(p, vec2<f32>(0.12, -0.34), vec2<f32>(0.12, 0.34));
    let s1 = sdSegment(p, vec2<f32>(0.12, 0.34), vec2<f32>(-0.22, -0.06));
    let s2 = sdSegment(p, vec2<f32>(-0.22, -0.06), vec2<f32>(0.24, -0.06));
    return min(s0, min(s1, s2));
  }
  if (d == 5) {
    let s0 = sdSegment(p, vec2<f32>(0.19, 0.34), vec2<f32>(-0.17, 0.34));
    let s1 = sdSegment(p, vec2<f32>(-0.17, 0.34), vec2<f32>(-0.18, 0.04));
    let s2 = sdSegment(p, vec2<f32>(-0.18, 0.04), vec2<f32>(0.08, 0.04));
    let s3 = sdSegment(p, vec2<f32>(0.08, 0.04), vec2<f32>(0.20, -0.07));
    let s4 = sdSegment(p, vec2<f32>(0.20, -0.07), vec2<f32>(0.20, -0.22));
    let s5 = sdSegment(p, vec2<f32>(0.20, -0.22), vec2<f32>(0.09, -0.34));
    let s6 = sdSegment(p, vec2<f32>(0.09, -0.34), vec2<f32>(-0.10, -0.34));
    let s7 = sdSegment(p, vec2<f32>(-0.10, -0.34), vec2<f32>(-0.20, -0.24));
    return min(min(min(s0, s1), min(s2, s3)), min(min(s4, s5), min(s6, s7)));
  }
  if (d == 6) {
    let s0 = sdSegment(p, vec2<f32>(0.14, 0.34), vec2<f32>(-0.07, 0.34));
    let s1 = sdSegment(p, vec2<f32>(-0.07, 0.34), vec2<f32>(-0.20, 0.14));
    let s2 = sdSegment(p, vec2<f32>(-0.20, 0.14), vec2<f32>(-0.20, -0.20));
    let s3 = sdSegment(p, vec2<f32>(-0.20, -0.20), vec2<f32>(-0.07, -0.34));
    let s4 = sdSegment(p, vec2<f32>(-0.07, -0.34), vec2<f32>(0.10, -0.34));
    let s5 = sdSegment(p, vec2<f32>(0.10, -0.34), vec2<f32>(0.21, -0.20));
    let s6 = sdSegment(p, vec2<f32>(0.21, -0.20), vec2<f32>(0.21, -0.07));
    let s7 = sdSegment(p, vec2<f32>(0.21, -0.07), vec2<f32>(0.09, 0.04));
    let s8 = sdSegment(p, vec2<f32>(0.09, 0.04), vec2<f32>(-0.18, 0.04));
    return min(min(min(s0, s1), min(s2, s3)), min(min(s4, s5), min(min(s6, s7), s8)));
  }
  // d == 7
  let s0 = sdSegment(p, vec2<f32>(-0.20, 0.34), vec2<f32>(0.21, 0.34));
  let s1 = sdSegment(p, vec2<f32>(0.21, 0.34), vec2<f32>(-0.06, -0.34));
  return min(s0, s1);
}

// Rotate local tile coords so dir (1=N,2=E,3=S,4=W) maps to +X.
fn rotToDir(q : vec2<f32>, dir : i32) -> vec2<f32> {
  if (dir == 1) { return vec2<f32>(-q.y, q.x); }  // North (-Z -> +X)
  if (dir == 2) { return vec2<f32>(q.x, q.y); }   // East  (+X -> +X)
  if (dir == 3) { return vec2<f32>(q.y, -q.x); }  // South (+Z -> +X)
  return vec2<f32>(-q.x, -q.y);                   // West  (-X -> +X)
}

fn isSolidCell(cols : i32, rows : i32, c : i32, r : i32) -> bool {
  if (c < 0 || c >= cols || r < 0 || r >= rows) {
    return false;
  }
  let k = i32(scene.cells[r * cols + c].a.x + 0.5);
  return k != 3; // Anything except CellVoid is part of the room slab
}

fn edgeIdxBetween(cols : i32, rows : i32, c : i32, r : i32, dir : i32) -> i32 {
  let hCount = (cols - 1) * rows;
  if (dir == 1) {
    if (r <= 0) { return -1; }
    return hCount + (r - 1) * cols + c;
  }
  if (dir == 2) {
    if (c >= cols - 1) { return -1; }
    return r * (cols - 1) + c;
  }
  if (dir == 3) {
    if (r >= rows - 1) { return -1; }
    return hCount + r * cols + c;
  }
  if (c <= 0) { return -1; }
  return r * (cols - 1) + (c - 1);
}

// Decode packed flow pulse: dir * ((len*2)*128 + step + 1)
fn decodeFlowCode(v : f32) -> vec3<f32> {
  let mag = i32(abs(v) + 0.5);
  if (mag <= 0) {
    return vec3<f32>(0.0);
  }
  let stepI = (mag % 128) - 1;
  let hi = mag / 128;
  return vec3<f32>(f32(stepI), f32(max(hi / 2, 1)), sign(v));
}

fn stepFlowPulse(code : vec3<f32>, tAlong : f32, tSec : f32) -> f32 {
  if (code.y < 0.5) {
    return 0.0;
  }
  let along = select(1.0 - tAlong, tAlong, code.z > 0.0);
  let pos = code.x + clamp(along, 0.0, 1.0);
  let spacing : f32 = 4.5;
  let w = fract((pos - tSec * 1.45) / spacing);
  let d = min(w, 1.0 - w) * spacing;
  return exp(-d * d / 0.24);
}

fn sdChevronArrow(rq : vec2<f32>) -> f32 {
  // Outgoing directional brass chevron nudged toward +X edge
  let tip = vec2<f32>(0.26, 0.0);
  let armTop = vec2<f32>(0.04, -0.17);
  let armBot = vec2<f32>(0.04, 0.17);
  let d1 = sdSegment(rq, armTop, tip);
  let d2 = sdSegment(rq, armBot, tip);
  let tail = sdSegment(rq, vec2<f32>(-0.15, 0.0), vec2<f32>(0.21, 0.0));
  return min(min(d1, d2), tail);
}

fn computeStepsShadow(
  p : vec3<f32>,
  sunDir : vec3<f32>,
  cols : i32,
  rows : i32,
  cs : f32,
  origX : f32,
  origZ : f32,
) -> f32 {
  let shOff = vec2<f32>(sunDir.x, sunDir.z) / max(sunDir.y, 0.28);
  let col0 = clamp(i32(floor((p.x - origX) / cs)), 0, cols - 1);
  let row0 = clamp(i32(floor((p.z - origZ) / cs)), 0, rows - 1);
  var occ : f32 = 1.0;

  for (var dr : i32 = -1; dr <= 1; dr = dr + 1) {
    let rr = row0 + dr;
    if (rr < 0 || rr >= rows) { continue; }
    for (var dc : i32 = -1; dc <= 1; dc = dc + 1) {
      let cc = col0 + dc;
      if (cc < 0 || cc >= cols) { continue; }
      let idx = rr * cols + cc;
      let cell = scene.cells[idx];
      let k = i32(cell.a.x + 0.5);
      let cx = origX + (f32(cc) + 0.5) * cs;
      let cz = origZ + (f32(rr) + 0.5) * cs;

      // Basalt monolith roadblock shadow
      if (k == 2) {
        let sp = p.xz + shOff * 0.075;
        let d = sdBox2(sp - vec2<f32>(cx, cz), vec2<f32>(cs * 0.39));
        occ = min(occ, smoothstep(-0.02, 0.085, d));
      }

      // Partition Wall shadows on East and South seams
      if (cc + 1 < cols) {
        let ei = edgeIdxBetween(cols, rows, cc, rr, 2);
        if (ei >= 0 && i32(scene.edges[ei].a.x + 0.5) == 1) {
          let sp = p.xz + shOff * 0.056;
          let d = sdBox2(sp - vec2<f32>(cx + cs * 0.5, cz), vec2<f32>(cs * 0.08, cs * 0.46));
          occ = min(occ, smoothstep(-0.015, 0.065, d));
        }
      }
      if (rr + 1 < rows) {
        let ei = edgeIdxBetween(cols, rows, cc, rr, 3);
        if (ei >= 0 && i32(scene.edges[ei].a.x + 0.5) == 1) {
          let sp = p.xz + shOff * 0.056;
          let d = sdBox2(sp - vec2<f32>(cx, cz + cs * 0.5), vec2<f32>(cs * 0.46, cs * 0.08));
          occ = min(occ, smoothstep(-0.015, 0.065, d));
        }
      }
    }
  }
  return mix(0.48, 1.0, occ);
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

  let cols       = max(i32(scene.h0.x + 0.5), 2);
  let rows       = max(i32(scene.h0.y + 0.5), 2);
  let cs         = max(scene.h0.z, 0.25);
  let origX      = scene.h0.w;
  let origZ      = scene.h1.x;
  let exitCell   = i32(scene.h1.y + 0.5);
  let exitDir    = i32(scene.h1.z + 0.5);
  let sunDir     = normalize(scene.h2.xyz);
  let sunInt     = scene.h2.w;
  let warmth     = scene.h3.x;
  let twilight   = scene.h3.y;
  let shockProg  = scene.h3.z;
  let phase      = i32(scene.h3.w + 0.5);
  let dragActive = scene.h4.x > 0.5;
  let dragSteps  = i32(scene.h4.y + 0.5);
  let halfW      = scene.h6.x;
  let halfH      = scene.h6.y;
  let hintPulse  = scene.h7.x;
  let themeIdx   = i32(scene.h7.z + 0.5);
  let boardOffZ  = origZ + halfH;
  let motion     = clamp(uRender.motion, 0.0, 1.0);
  let mTime      = uRender.timeSec;

  let cSkyTop  = toLinear(scene.pal[0].rgb);
  let cFrame   = toLinear(scene.pal[1].rgb);
  let cDeck    = toLinear(scene.pal[2].rgb);
  let cPlate   = toLinear(scene.pal[3].rgb);
  let cAccent  = toLinear(scene.pal[4].rgb);
  let cGold    = toLinear(scene.pal[5].rgb);
  let cCrimson = toLinear(vec3<f32>(0.96, 0.12, 0.16));
  let cEmerald = toLinear(vec3<f32>(0.14, 0.88, 0.54));
  let cIvory   = mix(toLinear(vec3<f32>(0.95, 0.95, 0.97)), cPlate, 0.10);
  let cCopper  = toLinear(vec3<f32>(0.78, 0.44, 0.24));

  var bestT : f32 = 1e9;
  var hitN  = vec3<f32>(0.0, 1.0, 0.0);
  var hitAlbedo = evalSolarSky(ndc, cSkyTop, cFrame, warmth, twilight);
  var hitRough : f32 = 0.55;
  var hitMetal : f32 = 0.08;
  var hitEmissive = vec3<f32>(0.0);
  var isBackdrop : bool = true;

  // 1. Floor & Studio Backdrop Plane (y = 0)
  let tPlane = intersectPlaneY(ro, rd, 0.0);
  var pCol0 : i32 = 0;
  var pRow0 : i32 = 0;
  if (tPlane > 0.0) {
    bestT = tPlane;
    let p = ro + rd * tPlane;
    let lp = vec2<f32>(p.x, p.z - boardOffZ);
    let gx = (p.x - origX) / cs;
    let gz = (p.z - origZ) / cs;
    let cc = i32(floor(gx));
    let rr = i32(floor(gz));
    pCol0 = clamp(cc, 0, cols - 1);
    pRow0 = clamp(rr, 0, rows - 1);

    let inSolid = isSolidCell(cols, rows, cc, rr);
    if (inSolid) {
      isBackdrop = false;
      let cellIdx = rr * cols + cc;
      let cell = scene.cells[cellIdx];
      let cKind = i32(cell.a.x + 0.5);
      let cVal = i32(cell.a.y + 0.5);
      let cFlags = i32(cell.a.z + 0.5);
      let satFlash = cell.a.w;
      let stepIdx = i32(cell.b.x + 0.5);
      let deg = i32(cell.b.y + 0.5);

      let cx = origX + (f32(cc) + 0.5) * cs;
      let cz = origZ + (f32(rr) + 0.5) * cs;
      let q = (p.xz - vec2<f32>(cx, cz)) / cs; // [-0.5, 0.5]^2

      let borderD = max(abs(q.x), abs(q.y));
      let grout = smoothstep(0.455, 0.495, borderD);
      let grain = valueNoise(lp * 18.0);
      let checkTint = select(0.965, 1.035, ((cc + rr) & 1) == 0);

      let stoneBase = mix(cPlate * 1.44, toLinear(vec3<f32>(0.42, 0.46, 0.54)), 0.34);
      var floorCol = mix(cDeck * 1.24, stoneBase, 0.64) * checkTint * (0.95 + 0.08 * grain);

      // Visited empty tile soft sheen
      if ((cFlags & 16) != 0 && cKind == 0) {
        let visTint = select(cAccent, mix(cAccent, cGold, 0.45), (cFlags & 4) != 0);
        floorCol = mix(floorCol, visTint * 0.65, 0.14);
      }
      // Hover tint
      if ((cFlags & 32) != 0 && cKind <= 1) {
        floorCol = mix(floorCol, cPlate * 1.18, 0.14);
      }
      // Tile grout seam
      floorCol = mix(floorCol, cFrame * 0.28, grout * 0.72);

      // Exit doorway floor light spill
      if ((cFlags & 2) != 0 && exitDir >= 1 && exitDir <= 4) {
        let rq = rotToDir(q, exitDir);
        let doorDist = length(rq - vec2<f32>(0.50, 0.0));
        let spill = exp(-doorDist * doorDist * 5.2);
        let breathe = 0.85 + 0.15 * sin(mTime * 2.1 * motion);
        floorCol = mix(floorCol, cEmerald * 0.95, spill * 0.36);
        hitEmissive += cEmerald * spill * 0.36 * breathe;
        // Crisp outward exit threshold chevron near doorway rim
        let exArrow = sdChevronArrow((rq - vec2<f32>(0.18, 0.0)) * 1.35);
        let exMask = 1.0 - smoothstep(0.032, 0.062, exArrow);
        floorCol = mix(floorCol, cIvory, exMask * 0.92);
        hitEmissive += cEmerald * exMask * 0.55;
      }

      // Celebratory satisfaction ripple on Number tiles
      if (satFlash > 0.01) {
        let prog = 1.0 - clamp(satFlash / 0.65, 0.0, 1.0);
        let rad = mix(0.08, 0.54, prog);
        let ring = 1.0 - smoothstep(0.0, 0.15, abs(length(q) - rad));
        let fade = (1.0 - prog) * (1.0 - prog);
        hitEmissive += mix(cAccent, cGold, 0.52) * ring * fade * 0.72;
      }

      // Inlaid Path Channels connecting center -> open seams (for the 4 directions)
      var dirs = array<vec2<f32>, 4>(
        vec2<f32>(0.0, -0.5),
        vec2<f32>(0.5, 0.0),
        vec2<f32>(0.0, 0.5),
        vec2<f32>(-0.5, 0.0),
      );
      var anyPath : bool = false;
      var anySatPath : bool = false;
      var anyErrPath : bool = false;
      var maxPulse : f32 = 0.0;

      for (var d : i32 = 0; d < 4; d = d + 1) {
        let ei = edgeIdxBetween(cols, rows, cc, rr, d + 1);
        if (ei < 0) { continue; }
        let ed = scene.edges[ei];
        let eKind = i32(ed.a.x + 0.5);
        let eState = i32(ed.a.y + 0.5);
        let eFlags = i32(ed.a.z + 0.5);
        let eAnim = ed.a.w;
        let flow = decodeFlowCode(ed.b.x);
        let eFlash = ed.b.y;

        let endPt = dirs[d];
        // Active drawn path channel segment from center (0,0) toward seam endPt
        if (eState == 1 && eAnim > 0.02) {
          anyPath = true;
          let segEnd = endPt * clamp(eAnim, 0.0, 1.0);
          let dSeg = sdSegment(q, vec2<f32>(0.0, 0.0), segEnd);
          let outerCh = 1.0 - smoothstep(0.088, 0.125, dSeg);
          let innerCh = 1.0 - smoothstep(0.048, 0.082, dSeg);
          let glowCh = 1.0 - smoothstep(0.06, 0.21, dSeg);

          var chCol = cAccent;
          if ((eFlags & 4) != 0) {
            chCol = cCrimson;
            anyErrPath = true;
          } else if ((eFlags & 64) != 0 || (eFlags & 32) != 0) {
            chCol = mix(cAccent, cGold, 0.55);
            anySatPath = true;
          }

          // Travelling footstep pulse along edge
          let isCellA = (d == 1 || d == 2); // East or South means this cell is CellA
          let alongHalf = clamp(dot(q, endPt) / 0.25, 0.0, 1.0) * 0.5;
          let tAlong = select(1.0 - alongHalf, alongHalf, isCellA);
          let pulse = stepFlowPulse(flow, tAlong, mTime) * motion;
          maxPulse = max(maxPulse, pulse);

          floorCol = mix(floorCol, cFrame * 0.22, outerCh * 0.85);
          floorCol = mix(floorCol, chCol, innerCh * 0.96);
          hitEmissive += chCol * (innerCh * 0.36 + glowCh * 0.16 + eFlash * innerCh * 0.45);
          hitEmissive += mix(cIvory, cGold, 0.45) * innerCh * pulse * 0.72;
        }

        // Exit outward channel stub when Exit cell has its incoming link connected
        if ((cFlags & 2) != 0 && d + 1 == exitDir && deg >= 1) {
          let dStub = sdSegment(q, vec2<f32>(0.0, 0.0), endPt);
          let outS = 1.0 - smoothstep(0.085, 0.12, dStub);
          let inS = 1.0 - smoothstep(0.048, 0.08, dStub);
          let stubCol = select(mix(cEmerald, cGold, 0.35), cCrimson, (cFlags & 8) != 0);
          floorCol = mix(floorCol, cFrame * 0.22, outS * 0.85);
          floorCol = mix(floorCol, stubCol, inS * 0.96);
          hitEmissive += stubCol * inS * 0.45;
        }

        // Visual-only Hint bridge, Hover seam, Manual X, and Auto-Crossout dot
        let eq = q - endPt;
        let dMid = length(eq);
        if (eKind == 0) {
          if ((eFlags & 8) != 0 || (eFlags & 16) != 0) {
            let dHint = sdSegment(q, endPt * 0.35, endPt);
            let hMask = 1.0 - smoothstep(0.055, 0.105, dHint);
            let hCol = select(cCrimson, cGold, (eFlags & 8) != 0);
            let hBoost = 0.75 + 0.45 * sin(hintPulse * 24.0);
            floorCol = mix(floorCol, hCol, hMask * 0.72);
            hitEmissive += hCol * hMask * 0.85 * hBoost;
          } else if ((eFlags & 2) != 0 && eState != 1 && dMid < 0.22) {
            let hovM = 1.0 - smoothstep(0.06, 0.14, dMid);
            floorCol = mix(floorCol, cGold, hovM * 0.45);
            hitEmissive += cGold * hovM * 0.24;
          }

          if (dMid < 0.18) {
            if (eState == 2) {
              // Crisp manual X seam mark
              let arm : f32 = 0.085;
              let dx1 = sdSegment(eq, vec2<f32>(-arm, -arm), vec2<f32>(arm, arm));
              let dx2 = sdSegment(eq, vec2<f32>(-arm, arm), vec2<f32>(arm, -arm));
              let dX = min(dx1, dx2);
              let outM = 1.0 - smoothstep(0.024, 0.042, dX);
              let inM = 1.0 - smoothstep(0.013, 0.025, dX);
              floorCol = mix(floorCol, cFrame * 0.18, outM * 0.82);
              floorCol = mix(floorCol, cIvory, inM * 0.94);
            } else if (eState == 0 && (eFlags & 1) != 0) {
              // Subtle Auto-Crossout pin dot
              let dotM = 1.0 - smoothstep(0.028, 0.048, dMid);
              floorCol = mix(floorCol, cFrame * 0.24, dotM * 0.72);
            }
          }
        }
      }

      // Luminous center stepping pip on visited empty cells
      if (cKind == 0 && anyPath) {
        let dPip = length(q);
        let pipOut = 1.0 - smoothstep(0.115, 0.155, dPip);
        let pipIn = 1.0 - smoothstep(0.055, 0.095, dPip);
        var pipCol = mix(cIvory, cAccent, 0.35);
        if (anyErrPath || (cFlags & 8) != 0) {
          pipCol = cCrimson;
        } else if (anySatPath || (cFlags & 4) != 0) {
          pipCol = mix(cGold, cIvory, 0.35);
        }
        floorCol = mix(floorCol, cFrame * 0.22, pipOut * 0.82);
        floorCol = mix(floorCol, pipCol, pipIn * 0.96);
        hitEmissive += pipCol * pipIn * (0.38 + maxPulse * 0.55);
      }

      // One-Way Chevron inlay on empty cell
      if (cKind == 0 && cVal >= 1 && cVal <= 4) {
        let rq = rotToDir(q, cVal);
        let dChev = sdChevronArrow(rq);
        let chevOut = 1.0 - smoothstep(0.046, 0.074, dChev);
        let chevIn = 1.0 - smoothstep(0.022, 0.044, dChev);
        var chTint = mix(cGold, cCopper, 0.28);
        var chGlow = cGold * 0.22;
        if ((cFlags & 8) != 0) {
          chTint = cCrimson;
          chGlow = cCrimson * 0.65;
        } else if ((cFlags & 4) != 0) {
          chTint = mix(cGold, cIvory, 0.35);
          chGlow = cGold * 0.48;
        }
        // Subtle outgoing rim notch on the pointed edge
        let notchD = sdBox2(rq - vec2<f32>(0.44, 0.0), vec2<f32>(0.035, 0.11));
        let notchM = 1.0 - smoothstep(0.0, 0.022, notchD);
        floorCol = mix(floorCol, cFrame * 0.16, chevOut * 0.84);
        floorCol = mix(floorCol, chTint, max(chevIn, notchM * 0.85) * 0.96);
        hitEmissive += chGlow * max(chevIn, notchM * 0.7);
      }

      // Numbered Relay Medallion (1..7) + optional Guided Start Emblem
      if (cKind == 1 && cVal >= 1 && cVal <= 7) {
        let rDisk = length(q);
        let isStart = (cFlags & 1) != 0;
        let isSat = (cFlags & 4) != 0;
        let isErr = (cFlags & 8) != 0;

        // Medallion disk base + metallic ring
        let outerShadow = 1.0 - smoothstep(0.34, 0.40, rDisk);
        let diskMask = 1.0 - smoothstep(0.32, 0.355, rDisk);
        let rimMask = (1.0 - smoothstep(0.285, 0.325, rDisk)) * (1.0 - smoothstep(0.255, 0.285, 0.56 - rDisk));
        let ringDist = abs(rDisk - 0.31);
        let ringMask = 1.0 - smoothstep(0.020, 0.038, ringDist);

        var diskCol = mix(cPlate * 1.12, cDeck * 0.78, 0.45);
        var ringCol = mix(cGold, cCopper, 0.30);
        var digCol = cIvory;
        var medGlow = vec3<f32>(0.0);

        if (isErr) {
          ringCol = cCrimson;
          digCol = cCrimson;
          medGlow = cCrimson * 0.48;
        } else if (isSat) {
          diskCol = mix(diskCol, mix(cAccent, cGold, 0.40) * 0.65, 0.34);
          ringCol = mix(cGold, cAccent, 0.38);
          digCol = mix(cGold, cIvory, 0.45);
          medGlow = ringCol * 0.42;
        } else if (isStart) {
          diskCol = mix(diskCol, cGold * 0.55, 0.22);
          ringCol = mix(cGold, cIvory, 0.25);
          medGlow = cGold * 0.26;
        }

        floorCol = mix(floorCol, cFrame * 0.14, outerShadow * 0.62);
        floorCol = mix(floorCol, diskCol, diskMask * 0.96);
        floorCol = mix(floorCol, ringCol, max(ringMask, rimMask * 0.2) * 0.94);
        hitEmissive += medGlow * ringMask;

        // Guided Start double outer collar + cardinal brass diamonds
        if (isStart) {
          let collar = 1.0 - smoothstep(0.015, 0.030, abs(rDisk - 0.395));
          let dDiam = min(
            min(length(q - vec2<f32>(0.0, -0.395)), length(q - vec2<f32>(0.0, 0.395))),
            min(length(q - vec2<f32>(-0.395, 0.0)), length(q - vec2<f32>(0.395, 0.0))),
          );
          let diamM = 1.0 - smoothstep(0.028, 0.048, dDiam);
          floorCol = mix(floorCol, cGold, max(collar * 0.82, diamM) * 0.95);
          hitEmissive += cGold * max(collar * 0.42, diamM * 0.65);
        }

        // Crisp SDF numeral 1..7
        let dq = vec2<f32>(q.x, -q.y) * 2.55;
        let dDig = sdStepsDigit(dq, cVal);
        let dHalo = 1.0 - smoothstep(0.072, 0.125, dDig);
        let dFill = 1.0 - smoothstep(0.038, 0.072, dDig);
        floorCol = mix(floorCol, cFrame * 0.12, dHalo * 0.85);
        floorCol = mix(floorCol, digCol, dFill * 0.98);
        hitEmissive += medGlow * dFill * 0.85;
      }

      // Active drag tip live step-count badge (1..7) — purely causal!
      if (dragActive && (cFlags & 64) != 0 && cKind == 0) {
        let tipRing = 1.0 - smoothstep(0.018, 0.036, abs(length(q) - 0.24));
        floorCol = mix(floorCol, cGold, tipRing * 0.85);
        hitEmissive += cGold * tipRing * 0.55;
        let liveStep = select(stepIdx, dragSteps, dragSteps > 0);
        if (liveStep >= 1 && liveStep <= 7) {
          let bq = vec2<f32>(q.x - 0.23, -(q.y + 0.23)) * 5.2;
          let bDisk = 1.0 - smoothstep(0.46, 0.58, length(bq));
          let dS = sdStepsDigit(bq, liveStep);
          let sFill = 1.0 - smoothstep(0.055, 0.105, dS);
          floorCol = mix(floorCol, cFrame * 0.16, bDisk * 0.90);
          floorCol = mix(floorCol, cGold, sFill * 0.98);
          hitEmissive += cGold * sFill * 0.60;
        }
      }

      // Victory radial wave
      if (phase == 1 && shockProg > 0.001 && shockProg < 0.99) {
        let waveRad = shockProg * (max(halfW, halfH) * 2.4);
        let ring = 1.0 - smoothstep(0.0, 0.36, abs(length(lp) - waveRad));
        hitEmissive += mix(cAccent, cGold, 0.45) * ring * (1.0 - shockProg) * 0.52;
      }

      hitAlbedo = floorCol;
      hitRough = 0.40;
      hitMetal = 0.08;
    } else {
      // Sculpted void / hollow courtyard / exterior studio drafting backdrop!
      hitAlbedo = evalStudioBackdrop(lp, ndc, halfW, halfH, cSkyTop, cFrame, cGold, cAccent, warmth, twilight);
      let amb = evalAmbientBackdrop(lp, halfW, halfH, mTime, uRender.tempoSec, motion, uRender.energy, uRender.celebrate, themeIdx, cGold, cAccent, warmth, twilight);
      hitAlbedo *= amb.w;
      hitEmissive += amb.rgb;
      hitRough = 0.68;
      hitMetal = 0.04;
    }
  }

  // 2. 3D Analytical Raytraced Architecture inside Board Bounding Volume
  let volHit = intersectAABB(
    ro,
    invRd,
    vec3<f32>(origX - 0.34, -0.02, origZ - 0.34),
    vec3<f32>(origX + f32(cols) * cs + 0.34, 0.28, origZ + f32(rows) * cs + 0.34),
  );
  if (volHit.x <= volHit.y && volHit.y > 0.0) {
    let rMin = max(0, pRow0 - 1);
    let rMax = min(rows - 1, pRow0 + 1);
    let cMin = max(0, pCol0 - 1);
    let cMax = min(cols - 1, pCol0 + 1);

    let trimW = cs * 0.115;
    let trimH : f32 = 0.056;
    let wallThk = cs * 0.078;
    let wallH : f32 = 0.105;

    for (var rr : i32 = rMin; rr <= rMax; rr = rr + 1) {
      for (var cc : i32 = cMin; cc <= cMax; cc = cc + 1) {
        if (!isSolidCell(cols, rows, cc, rr)) {
          continue;
        }
        let cellIdx = rr * cols + cc;
        let cell = scene.cells[cellIdx];
        let cKind = i32(cell.a.x + 0.5);
        let cx = origX + (f32(cc) + 0.5) * cs;
        let cz = origZ + (f32(rr) + 0.5) * cs;
        let hs = cs * 0.5;

        // 2a. Sculpted Room Perimeter Brass-Trimmed Frame Rails (wherever a solid cell borders void/outside)
        let nSolid = isSolidCell(cols, rows, cc, rr - 1);
        let eSolid = isSolidCell(cols, rows, cc + 1, rr);
        let sSolid = isSolidCell(cols, rows, cc, rr + 1);
        let wSolid = isSolidCell(cols, rows, cc - 1, rr);

        let extW = select(0.0, trimW, !wSolid);
        let extE = select(0.0, trimW, !eSolid);
        let extN = select(0.0, trimW, !nSolid);
        let extS = select(0.0, trimW, !sSolid);

        var sideOpen = array<bool, 4>(!nSolid, !eSolid, !sSolid, !wSolid);
        var bmins = array<vec3<f32>, 4>(
          vec3<f32>(cx - hs - extW, -0.012, cz - hs - trimW),
          vec3<f32>(cx + hs,        -0.012, cz - hs - extN),
          vec3<f32>(cx - hs - extW, -0.012, cz + hs),
          vec3<f32>(cx - hs - trimW, -0.012, cz - hs - extN),
        );
        var bmaxs = array<vec3<f32>, 4>(
          vec3<f32>(cx + hs + extE, trimH, cz - hs),
          vec3<f32>(cx + hs + trimW, trimH, cz + hs + extS),
          vec3<f32>(cx + hs + extE, trimH, cz + hs + trimW),
          vec3<f32>(cx - hs,        trimH, cz + hs + extS),
        );

        for (var sd : i32 = 0; sd < 4; sd = sd + 1) {
          if (!sideOpen[sd]) { continue; }
          let isExitWall = (cellIdx == exitCell && sd + 1 == exitDir);
          let tB = intersectAABB(ro, invRd, bmins[sd], bmaxs[sd]);
          if (tB.x > 0.0 && tB.x <= tB.y && tB.x < bestT) {
            let hp = ro + rd * tB.x;
            // Carve luminous Exit doorway gap in the middle of the Exit perimeter rail!
            if (isExitWall) {
              let along = select(abs(hp.z - cz), abs(hp.x - cx), sd == 0 || sd == 2);
              if (along < cs * 0.25) {
                // Glowing emerald-gold Exit threshold sill
                let sillMax = vec3<f32>(bmaxs[sd].x, 0.018, bmaxs[sd].z);
                let tSill = intersectAABB(ro, invRd, bmins[sd], sillMax);
                if (tSill.x > 0.0 && tSill.x <= tSill.y && tSill.x < bestT) {
                  bestT = tSill.x;
                  hitN = vec3<f32>(0.0, 1.0, 0.0);
                  hitAlbedo = mix(cEmerald, cGold, 0.30);
                  hitEmissive = cEmerald * 0.85;
                  hitRough = 0.20;
                  hitMetal = 0.35;
                  isBackdrop = false;
                }
                continue;
              }
            }
            bestT = tB.x;
            let rawN = boxNormal(hp, bmins[sd], bmaxs[sd]);
            let isSide = abs(rawN.y) < 0.5;
            hitN = select(rawN, normalize(vec3<f32>(rawN.x * 0.45, 0.89, rawN.z * 0.45)), isSide);
            // Architectural dark obsidian frame with inner brass fillet
            let distInner = select(
              min(abs(hp.x - (cx + hs)), abs(hp.x - (cx - hs))),
              min(abs(hp.z - (cz - hs)), abs(hp.z - (cz + hs))),
              sd == 0 || sd == 2,
            );
            let fillet = 1.0 - smoothstep(0.008, 0.024, distInner);
            var fCol = mix(cFrame * 0.72, cGold * 0.92, fillet * 0.85);
            if (isExitWall) {
              // Illuminated emerald-gold door jambs flanking the Exit doorway
              let along = select(abs(hp.z - cz), abs(hp.x - cx), sd == 0 || sd == 2);
              let jamb = 1.0 - smoothstep(cs * 0.25, cs * 0.34, along);
              fCol = mix(fCol, mix(cGold, cEmerald, 0.45), jamb * 0.92);
              hitEmissive = cEmerald * jamb * 0.45;
            } else {
              hitEmissive = vec3<f32>(0.0);
            }
            hitAlbedo = fCol;
            hitRough = mix(0.32, 0.18, fillet);
            hitMetal = mix(0.18, 0.82, fillet);
            isBackdrop = false;
          }
        }

        // 2b. Raised Basalt Monolith Roadblock Pillar (CellBlock == 2)
        if (cKind == 2) {
          let ph = cs * 0.405;
          let bmin = vec3<f32>(cx - ph, 0.0, cz - ph);
          let bmax = vec3<f32>(cx + ph, 0.135, cz + ph);
          let tM = intersectAABB(ro, invRd, bmin, bmax);
          if (tM.x > 0.0 && tM.x <= tM.y && tM.x < bestT) {
            bestT = tM.x;
            let hp = ro + rd * tM.x;
            let rawN = boxNormal(hp, bmin, bmax);
            hitN = rawN;
            let mq = (hp.xz - vec2<f32>(cx, cz)) / ph;
            let edgeRim = smoothstep(0.76, 0.96, max(abs(mq.x), abs(mq.y)));
            var mCol = toLinear(vec3<f32>(0.10, 0.12, 0.16)) * (0.92 + 0.14 * valueNoise(hp.xz * 26.0));
            if (rawN.y > 0.5) {
              // Forged-copper chamfer border & subtle carved X capstone
              let x1 = sdSegment(mq, vec2<f32>(-0.36, -0.36), vec2<f32>(0.36, 0.36));
              let x2 = sdSegment(mq, vec2<f32>(-0.36, 0.36), vec2<f32>(0.36, -0.36));
              let xMask = 1.0 - smoothstep(0.055, 0.105, min(x1, x2));
              mCol = mix(mCol, cCopper * 0.72, edgeRim * 0.70);
              mCol = mix(mCol, cCopper * 0.95, xMask * 0.75);
            } else {
              mCol = mix(mCol, cFrame * 0.42, 0.45);
            }
            hitAlbedo = mCol;
            hitRough = mix(0.46, 0.24, edgeRim);
            hitMetal = mix(0.14, 0.68, edgeRim);
            hitEmissive = vec3<f32>(0.0);
            isBackdrop = false;
          }
        }

        // 2c. Raised Obsidian Partition Walls (East & South seams)
        if (cc + 1 < cols) {
          let ei = edgeIdxBetween(cols, rows, cc, rr, 2);
          if (ei >= 0 && i32(scene.edges[ei].a.x + 0.5) == 1) {
            let wmin = vec3<f32>(cx + hs - wallThk, 0.0, cz - hs * 0.92);
            let wmax = vec3<f32>(cx + hs + wallThk, wallH, cz + hs * 0.92);
            let tW = intersectAABB(ro, invRd, wmin, wmax);
            if (tW.x > 0.0 && tW.x <= tW.y && tW.x < bestT) {
              bestT = tW.x;
              let hp = ro + rd * tW.x;
              hitN = boxNormal(hp, wmin, wmax);
              let ridge = 1.0 - smoothstep(0.01, wallThk * 0.55, abs(hp.x - (cx + hs)));
              hitAlbedo = mix(toLinear(vec3<f32>(0.08, 0.09, 0.13)), cCopper * 0.85, ridge * select(0.15, 0.62, hitN.y > 0.5));
              hitRough = 0.28;
              hitMetal = mix(0.22, 0.72, ridge);
              hitEmissive = vec3<f32>(0.0);
              isBackdrop = false;
            }
          }
        }
        if (rr + 1 < rows) {
          let ei = edgeIdxBetween(cols, rows, cc, rr, 3);
          if (ei >= 0 && i32(scene.edges[ei].a.x + 0.5) == 1) {
            let wmin = vec3<f32>(cx - hs * 0.92, 0.0, cz + hs - wallThk);
            let wmax = vec3<f32>(cx + hs * 0.92, wallH, cz + hs + wallThk);
            let tW = intersectAABB(ro, invRd, wmin, wmax);
            if (tW.x > 0.0 && tW.x <= tW.y && tW.x < bestT) {
              bestT = tW.x;
              let hp = ro + rd * tW.x;
              hitN = boxNormal(hp, wmin, wmax);
              let ridge = 1.0 - smoothstep(0.01, wallThk * 0.55, abs(hp.z - (cz + hs)));
              hitAlbedo = mix(toLinear(vec3<f32>(0.08, 0.09, 0.13)), cCopper * 0.85, ridge * select(0.15, 0.62, hitN.y > 0.5));
              hitRough = 0.28;
              hitMetal = mix(0.22, 0.72, ridge);
              hitEmissive = vec3<f32>(0.0);
              isBackdrop = false;
            }
          }
        }
      }
    }
  }

  // 3. Physically Inspired Solar Lighting + Soft Shadows
  var col = hitAlbedo;
  if (bestT < 1e8) {
    let hitP = ro + rd * bestT;
    let N = normalize(hitN);
    let V = normalize(-rd);
    let L = sunDir;
    let H = normalize(L + V);

    let ndl = max(dot(N, L), 0.0);
    let ndh = max(dot(N, H), 0.0);
    let keyCol = computeSolarKeyColor(warmth, twilight, sunInt);
    let ambCol = mix(cSkyTop * 0.42 + vec3<f32>(0.18), vec3<f32>(0.14, 0.18, 0.26), twilight * 0.55);

    var shadow : f32 = 1.0;
    if (!isBackdrop && hitP.y < 0.01) {
      shadow = computeStepsShadow(hitP, sunDir, cols, rows, cs, origX, origZ);
    }

    let specExp = mix(48.0, 8.0, clamp(hitRough, 0.05, 0.95));
    let spec = pow(ndh, specExp) * mix(0.12, 0.65, hitMetal) * shadow;
    let diff = hitAlbedo * (ambCol + keyCol * ndl * shadow * 0.92);
    col = diff + keyCol * spec + hitEmissive;
  }

  return finalizeColor(col);
}
