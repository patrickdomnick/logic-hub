// Bridges — Self-Contained WebGPU WGSL Analytical Raytracer
// Appended to src/renderer/common.wgsl. Exact 1304-float ABI parity with sim/games/bridges.

struct NodeItem {
  pos  : vec4<f32>, // wx, liftY, wz, radius
  info : vec4<f32>, // target, connected, flags, timer
};

struct EdgeItem {
  geom : vec4<f32>, // x0, z0, x1, z1
  info : vec4<f32>, // count (0/1/2), animProgress, timer, eflags
};

struct PropItem {
  pos  : vec4<f32>, // wx, wy, wz, cellSize
  info : vec4<f32>, // kind (1=roadblock, 2=overpass), pflags, pad, seed
};

struct SceneData {
  h0    : vec4<f32>, // elapsedSec, gridCols, gridRows, cellSize
  h1    : vec4<f32>, // hintEdgeIdx, boardOffZ, nodeCount, edgeCount
  h2    : vec4<f32>, // selectedNodeIdx, phase, themeIdx, victoryT
  h3    : vec4<f32>, // sunDirX, sunDirY, sunDirZ, sunIntensity
  h4    : vec4<f32>, // solarWarmth, solarTwilight, victoryWaveRadius, propCount
  h5    : vec4<f32>, // dragActive, dragFromX, dragFromZ, dragToX
  h6    : vec4<f32>, // dragToZ, dragValid, dragTargetIdx, satisfiedRatio
  h7    : vec4<f32>, // boardHalfW, boardHalfH, hoveredNodeIdx, hoveredEdgeIdx
  pal   : array<vec4<f32>, 6>,
  nodes : array<NodeItem, 48>,
  edges : array<EdgeItem, 84>,
  props : array<PropItem, 24>,
};

@group(0) @binding(0) var<uniform> uRender : RenderUniforms;
@group(0) @binding(1) var<storage, read> scene : SceneData;

// Courier orbs bouncing between connected stations (kinematics mirrored in src/motion.ts)
const ORB_CELLS_PER_SEC : f32 = 1.15;
const STATION_RADIUS_CELLS : f32 = 0.415;

fn orbPhase(edgeIdx : i32, lane : i32) -> f32 {
  return fract(f32(edgeIdx) * 0.61803399 + f32(lane) * 0.5);
}

fn sdDigit(p : vec2<f32>, digit : i32) -> f32 {
  let w : f32 = 0.24;
  let h : f32 = 0.36;
  let tl = vec2<f32>(-w,  h);
  let tr = vec2<f32>( w,  h);
  let ml = vec2<f32>(-w,  0.0);
  let mr = vec2<f32>( w,  0.0);
  let bl = vec2<f32>(-w, -h);
  let br = vec2<f32>( w, -h);

  if (digit <= 0) {
    let d1 = sdSegment(p, vec2<f32>(-0.26, -0.02), vec2<f32>(-0.05, -0.24));
    let d2 = sdSegment(p, vec2<f32>(-0.05, -0.24), vec2<f32>( 0.30,  0.24));
    return min(d1, d2);
  }
  if (digit == 1) {
    let stem = sdSegment(p, vec2<f32>(0.03, -h), vec2<f32>(0.03, h));
    let serif = sdSegment(p, vec2<f32>(-0.14, 0.22), vec2<f32>(0.03, h));
    let base = sdSegment(p, vec2<f32>(-0.16, -h), vec2<f32>(0.20, -h));
    return min(stem, min(serif, base));
  }
  if (digit == 2) {
    return min(min(sdSegment(p, tl, tr), sdSegment(p, tr, mr)), min(sdSegment(p, mr, ml), min(sdSegment(p, ml, bl), sdSegment(p, bl, br))));
  }
  if (digit == 3) {
    return min(min(sdSegment(p, tl, tr), sdSegment(p, tr, br)), min(sdSegment(p, vec2<f32>(-0.16, 0.0), mr), sdSegment(p, bl, br)));
  }
  if (digit == 4) {
    return min(sdSegment(p, tl, ml), min(sdSegment(p, ml, mr), sdSegment(p, tr, br)));
  }
  if (digit == 5) {
    return min(min(sdSegment(p, tr, tl), sdSegment(p, tl, ml)), min(sdSegment(p, ml, mr), min(sdSegment(p, mr, br), sdSegment(p, br, bl))));
  }
  if (digit == 6) {
    return min(min(sdSegment(p, tr, tl), sdSegment(p, tl, bl)), min(sdSegment(p, bl, br), min(sdSegment(p, br, mr), sdSegment(p, mr, ml))));
  }
  if (digit == 7) {
    return min(sdSegment(p, tl, tr), sdSegment(p, tr, vec2<f32>(-0.04, -h)));
  }
  return min(min(sdSegment(p, tl, tr), sdSegment(p, tr, br)), min(min(sdSegment(p, br, bl), sdSegment(p, bl, tl)), sdSegment(p, ml, mr)));
}

fn computeTableShadow(p : vec3<f32>, sunDir : vec3<f32>, halfW : f32, halfH : f32, boardOffZ : f32) -> f32 {
  if (abs(p.x) > halfW + 0.30 || abs(p.z - boardOffZ) > halfH + 0.30) {
    return 1.0;
  }
  let cellSize = max(scene.h0.w, 0.2);
  let nodeCount = i32(scene.h1.z + 0.5);
  let edgeCount = i32(scene.h1.w + 0.5);
  let propCount = i32(scene.h4.w + 0.5);
  let sunRatio = vec2<f32>(sunDir.x, sunDir.z) / max(sunDir.y, 0.25);
  var occ : f32 = 1.0;

  for (var i : i32 = 0; i < nodeCount; i = i + 1) {
    let nd = scene.nodes[i];
    let shPos = p.xz + sunRatio * (0.042 + nd.pos.y * 0.5);
    let d = length(shPos - nd.pos.xz) - nd.pos.w * 0.94;
    occ = min(occ, smoothstep(-0.02, 0.08, d));
  }
  for (var i : i32 = 0; i < edgeCount; i = i + 1) {
    let ed = scene.edges[i];
    let cnt = i32(ed.info.x + 0.5);
    if (cnt <= 0) {
      continue;
    }
    let shPos = p.xz + sunRatio * 0.028;
    let rad = cellSize * select(0.10, 0.16, cnt == 2);
    let d = sdSegment(shPos, ed.geom.xy, ed.geom.zw) - rad;
    occ = min(occ, mix(0.45, 1.0, smoothstep(-0.015, 0.075, d)));
  }
  for (var i : i32 = 0; i < propCount; i = i + 1) {
    let pr = scene.props[i];
    let shPos = p.xz + sunRatio * 0.05;
    let d = sdBox2(shPos - pr.pos.xz, vec2<f32>(pr.pos.w * 0.34));
    occ = min(occ, smoothstep(-0.02, 0.08, d));
  }
  return mix(0.42, 1.0, occ);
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
  let cellSize  = max(scene.h0.w, 0.2);
  let hintEdge  = i32(floor(scene.h1.x + 0.5));
  let boardOffZ = scene.h1.y;
  let nodeCount = i32(scene.h1.z + 0.5);
  let edgeCount = i32(scene.h1.w + 0.5);
  let selNode   = i32(floor(scene.h2.x + 0.5));
  let phase     = i32(scene.h2.y + 0.5);
  let victoryT  = scene.h2.w;
  let sunDir    = normalize(scene.h3.xyz);
  let sunInt    = scene.h3.w;
  let warmth    = scene.h4.x;
  let twilight  = scene.h4.y;
  let waveRad   = scene.h4.z;
  let propCount = i32(scene.h4.w + 0.5);
  let halfW     = scene.h7.x;
  let halfH     = scene.h7.y;
  let hovNode   = i32(floor(scene.h7.z + 0.5));
  let hovEdge   = i32(floor(scene.h7.w + 0.5));
  let themeIdx  = i32(scene.h2.z + 0.5);
  let satRatio  = scene.h6.w;
  let motion    = clamp(uRender.motion, 0.0, 1.0);
  let mTime     = uRender.timeSec;
  var orbGlow   = vec3<f32>(0.0);

  let cSkyTop  = toLinear(scene.pal[0].rgb);
  let cFrame   = toLinear(scene.pal[1].rgb);
  let cDeck    = toLinear(scene.pal[2].rgb);
  let cPlate   = toLinear(scene.pal[3].rgb);
  let cAccent  = toLinear(scene.pal[4].rgb);
  let cGold    = toLinear(scene.pal[5].rgb);
  let cCrimson = toLinear(vec3<f32>(0.96, 0.24, 0.30));
  let cIvory   = mix(toLinear(vec3<f32>(0.92, 0.93, 0.96)), cPlate, 0.16);

  var bestT : f32 = 1e9;
  var hitN  = vec3<f32>(0.0, 1.0, 0.0);
  var hitAlbedo = evalSolarSky(ndc, cSkyTop, cFrame, warmth, twilight);
  var hitRough : f32 = 0.55;
  var hitMetal : f32 = 0.05;
  var hitEmissive = vec3<f32>(0.0);
  var hitKind : i32 = 0;

  // 1. Board Surface Plane (y = 0)
  let tPlane = intersectPlaneY(ro, rd, 0.0);
  if (tPlane > 0.0) {
    bestT = tPlane;
    let p = ro + rd * tPlane;
    let lp = vec2<f32>(p.x, p.z - boardOffZ);
    let dBoard = sdBox2(lp, vec2<f32>(halfW + 0.06, halfH + 0.06));
    let dFrame = sdBox2(lp, vec2<f32>(halfW + 0.25, halfH + 0.25));

    if (dBoard <= 0.0) {
      let localX = (lp.x + halfW) / cellSize;
      let localZ = (lp.y + halfH) / cellSize;
      let cellEdgeX = abs(fract(localX) - 0.5);
      let cellEdgeZ = abs(fract(localZ) - 0.5);
      let gridLine = smoothstep(0.46, 0.50, max(cellEdgeX, cellEdgeZ));
      let centerDot = smoothstep(0.055, 0.085, length(vec2<f32>(cellEdgeX, cellEdgeZ)));
      let grain = valueNoise(lp * 18.0);
      var col = mix(cDeck * 1.45, cPlate * 1.15, 0.38) * (0.94 + 0.12 * grain);
      col = mix(col, cFrame * 0.82, gridLine * 0.36);
      col = mix(col * 0.88, col, 0.72 + 0.28 * centerDot);
      let innerShade = smoothstep(-0.10, 0.0, dBoard);
      hitAlbedo = col * mix(1.0, 0.72, innerShade);
      hitRough = 0.42;
      hitMetal = 0.08;

      if (phase == 1 && victoryT < 0.98) {
        let ring = 1.0 - smoothstep(0.0, 0.34, abs(length(lp) - waveRad));
        hitEmissive += mix(cAccent, cGold, 0.45) * ring * (1.0 - victoryT) * 0.52;
      }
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

    // Hover guide rail for empty orthogonal corridor
    if (hovEdge >= 0 && hovEdge < edgeCount && scene.h5.x < 0.5) {
      let he = scene.edges[hovEdge];
      if (i32(he.info.x + 0.5) == 0) {
        let dHov = sdSegment(p.xz, he.geom.xy, he.geom.zw);
        if (dHov < cellSize * 0.13) {
          let mask = 1.0 - smoothstep(cellSize * 0.04, cellSize * 0.13, dHov);
          hitEmissive += cGold * mask * 0.38;
        }
      }
    }

    // O(1) Hint floor corridor rail (covers empty corridors cleanly)
    if (hintEdge >= 0 && hintEdge < edgeCount) {
      let hEdge = scene.edges[hintEdge];
      let dHint = sdSegment(p.xz, hEdge.geom.xy, hEdge.geom.zw);
      if (dHint < cellSize * 0.15) {
        let eflags = i32(hEdge.info.w + 0.5);
        let isRem = (eflags & 8) != 0;
        let pulse = select(0.55, 0.65 + 0.35 * sin(hEdge.info.z * 7.0), hEdge.info.z > 0.01);
        let hCol = select(cGold, cCrimson, isRem);
        let mask = 1.0 - smoothstep(cellSize * 0.04, cellSize * 0.15, dHint);
        hitEmissive += hCol * mask * 0.62 * pulse;
      }
    }

    // Live drag rubber-band preview
    if (scene.h5.x > 0.5) {
      let dDrag = sdSegment(p.xz, scene.h5.yz, vec2<f32>(scene.h5.w, scene.h6.x));
      if (dDrag < cellSize * 0.14) {
        let dragCol = select(cCrimson, cGold, scene.h6.y > 0.5);
        let pulse = 0.65 + 0.35 * sin(elapsed * 12.0);
        let mask = 1.0 - smoothstep(cellSize * 0.05, cellSize * 0.14, dDrag);
        hitEmissive += dragCol * mask * 0.58 * pulse;
      }
    }
  }

  let volHit = intersectAABB(
    ro,
    invRd,
    vec3<f32>(-halfW - 0.25, -0.02, boardOffZ - halfH - 0.25),
    vec3<f32>( halfW + 0.25, 0.20, boardOffZ + halfH + 0.25),
  );
  if (volHit.x <= volHit.y && volHit.y > 0.0) {

  // 2. Raised 3D Architectural Mitered Frame Rails
  {
    let outerX = halfW + 0.22;
    let outerZ = halfH + 0.22;
    let innerX = halfW + 0.06;
    let innerZ = halfH + 0.06;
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
      }
    }
  }

  // 3. 3D Bridges (single or twin parallel rails)
  let laneOffset = cellSize * 0.115;
  let laneHalfW = cellSize * 0.072;
  for (var i : i32 = 0; i < edgeCount; i = i + 1) {
    let ed = scene.edges[i];
    let cnt = i32(ed.info.x + 0.5);
    if (cnt <= 0) {
      continue;
    }
    let anim = clamp(ed.info.y, 0.08, 1.0);
    let timer = ed.info.z;
    let eflags = i32(ed.info.w + 0.5);
    let isHoveredEdge = (eflags & 1) != 0;
    let isOverpassEdge = (eflags & 2) != 0;
    let isHintAdd = (eflags & 4) != 0;
    let isHintRem = (eflags & 8) != 0;

    let a = ed.geom.xy;
    let b = ed.geom.zw;
    let mid = (a + b) * 0.5;
    let halfSpan = (b - a) * 0.5 * anim;
    let p0 = mid - halfSpan;
    let p1 = mid + halfSpan;
    let isHoriz = abs(b.x - a.x) >= abs(b.y - a.y);
    let bridgeTop = select(0.044, 0.062, isOverpassEdge && isHoriz);
    let bridgeBot = select(-0.015, 0.018, isOverpassEdge && isHoriz);

    for (var lane : i32 = 0; lane < cnt; lane = lane + 1) {
      var off : f32 = 0.0;
      if (cnt == 2) {
        off = select(laneOffset, -laneOffset, lane == 0);
      }
      var bmin : vec3<f32>;
      var bmax : vec3<f32>;
      if (isHoriz) {
        let cz = a.y + off;
        bmin = vec3<f32>(min(p0.x, p1.x), bridgeBot, cz - laneHalfW);
        bmax = vec3<f32>(max(p0.x, p1.x), bridgeTop, cz + laneHalfW);
      } else {
        let cx = a.x + off;
        bmin = vec3<f32>(cx - laneHalfW, bridgeBot, min(p0.y, p1.y));
        bmax = vec3<f32>(cx + laneHalfW, bridgeTop, max(p0.y, p1.y));
      }
      let tB = intersectAABB(ro, invRd, bmin, bmax);
      if (tB.x > 0.0 && tB.x <= tB.y && tB.x < bestT) {
        bestT = tB.x;
        let hp = ro + rd * tB.x;
        hitN = boxNormal(hp, bmin, bmax);
        hitKind = 2;
        hitEmissive = vec3<f32>(0.0);

        let across = select(abs(hp.x - (a.x + off)), abs(hp.z - (a.y + off)), isHoriz) / laneHalfW;
        let along = select(hp.z, hp.x, isHoriz);
        let plank = smoothstep(0.10, 0.30, abs(fract(along * 12.0) - 0.5));
        if (across > 0.72) {
          hitAlbedo = mix(cPlate * 1.15, cGold, 0.25);
          hitMetal = 0.65;
          hitRough = 0.22;
        } else {
          hitAlbedo = mix(cPlate * 0.85, cIvory * 0.72, 0.35 + 0.25 * plank);
          hitMetal = 0.12;
          hitRough = 0.38;
        }
        if (isHoveredEdge) {
          hitEmissive += cGold * 0.22;
        }
        if (isHintAdd) {
          let pScale = select(0.45, 0.65 + 0.35 * sin(timer * 7.0), timer > 0.01);
          hitEmissive += cGold * 0.55 * pScale;
        } else if (isHintRem) {
          let pScale = select(0.50, 0.65 + 0.35 * sin(timer * 8.0), timer > 0.01);
          hitEmissive += cCrimson * 0.65 * pScale;
        } else if (timer > 0.01) {
          hitEmissive += cCrimson * clamp(timer * 1.4, 0.0, 1.0) * 0.75;
        }
      }
    }
  }

  // 3b. Courier orbs hopping along every built bridge lane (ambient motion only)
  if (motion > 0.001) {
    let orbR = cellSize * 0.062;
    let orbCol = mix(mix(cAccent, cIvory, 0.35), mix(cGold, cIvory, 0.25), clamp(uRender.energy, 0.0, 1.0));
    for (var i : i32 = 0; i < edgeCount; i = i + 1) {
      let ed = scene.edges[i];
      let cnt = i32(ed.info.x + 0.5);
      if (cnt <= 0 || ed.info.y < 0.98) {
        continue;
      }
      let a = ed.geom.xy;
      let b = ed.geom.zw;
      let isHoriz = abs(b.x - a.x) >= abs(b.y - a.y);
      let isOverpassEdge = (i32(ed.info.w + 0.5) & 2) != 0;
      let spanCells = max(length(b - a) / cellSize, 1.0);
      let period = 2.0 * spanCells / ORB_CELLS_PER_SEC;
      for (var lane : i32 = 0; lane < cnt; lane = lane + 1) {
        var off : f32 = 0.0;
        if (cnt == 2) {
          off = select(laneOffset, -laneOffset, lane == 0);
        }
        let f = fract(mTime / period + orbPhase(i, lane));
        let sLin = 1.0 - abs(2.0 * f - 1.0);
        let s = sLin * sLin * (3.0 - 2.0 * sLin);
        // Turn back at each station's rim (plate radius 0.415 * cellSize, matching render_sync.go),
        // never travelling across the station face.
        let rimAlong = sqrt(max(STATION_RADIUS_CELLS * STATION_RADIUS_CELLS * cellSize * cellSize - off * off, 0.0));
        let inset = rimAlong + orbR * 1.15;
        let edgeLen = length(b - a);
        let dirAB = (b - a) / max(edgeLen, 1e-4);
        let pA = a + dirAB * inset;
        let pB = b - dirAB * inset;
        let runCells = max(edgeLen - 2.0 * inset, 0.0) / cellSize;
        let hops = max(1.0, round(runCells));
        let hop = abs(sin(s * hops * PI)) * cellSize * 0.16;
        let deckY = select(0.044, 0.062, isOverpassEdge && isHoriz);
        var c2 = mix(pA, pB, s);
        if (isHoriz) { c2.y = c2.y + off; } else { c2.x = c2.x + off; }
        let c = vec3<f32>(c2.x, deckY + orbR + hop, c2.y);
        let oc = ro - c;
        let bq = dot(oc, rd);
        let cq = dot(oc, oc) - orbR * orbR;
        let disc = bq * bq - cq;
        let along = max(-bq, 0.0);
        let dRay = length(oc + rd * along);
        if (dRay < orbR * 5.0) {
          // Soft additive halo, occluded by nearer geometry
          if (along < bestT + 0.02) {
            let halo = exp(-pow(dRay / (orbR * 2.2), 2.0));
            orbGlow += orbCol * halo * 0.55;
          }
          if (disc > 0.0) {
            let tS = -bq - sqrt(disc);
            if (tS > 0.0 && tS < bestT) {
              bestT = tS;
              let hp = ro + rd * tS;
              hitN = normalize(hp - c);
              hitKind = 6;
              hitAlbedo = mix(orbCol, cIvory, 0.4);
              hitRough = 0.12;
              hitMetal = 0.10;
              hitEmissive = orbCol * (0.9 + 0.5 * max(dot(hitN, -rd), 0.0));
            }
          }
        }
      }
    }
  }

  // 4. Spatial Props: Roadblocks (kind=1) & Overpasses (kind=2)
  let approxP = ro + rd * bestT;
  for (var i : i32 = 0; i < propCount; i = i + 1) {
    let pr = scene.props[i];
    let px = pr.pos.x;
    let pz = pr.pos.z;
    let cs = pr.pos.w;
    let kind = i32(pr.info.x + 0.5);
    let pflags = i32(pr.info.y + 0.5);
    if (abs(approxP.x - px) > cs * 0.64 || abs(approxP.z - pz) > cs * 0.64) {
      continue;
    }
    if (kind == 1) {
      let hs = cs * 0.34;
      let bmin = vec3<f32>(px - hs, -0.015, pz - hs);
      let bmax = vec3<f32>(px + hs, 0.095, pz + hs);
      let tRb = intersectAABB(ro, invRd, bmin, bmax);
      if (tRb.x > 0.0 && tRb.x <= tRb.y && tRb.x < bestT) {
        bestT = tRb.x;
        let hp = ro + rd * tRb.x;
        hitN = boxNormal(hp, bmin, bmax);
        hitKind = 5;
        hitEmissive = vec3<f32>(0.0);
        let lx = (hp.x - px) / hs;
        let lz = (hp.z - pz) / hs;
        let xMark = min(abs(lx - lz), abs(lx + lz));
        let border = max(abs(lx), abs(lz));
        let rimSheen = smoothstep(0.72, 0.86, border);
        let xInlay = 1.0 - smoothstep(0.10, 0.20, xMark);
        let rib = max(rimSheen, xInlay * (1.0 - rimSheen * 0.4));
        hitAlbedo = mix(cFrame * 0.42, mix(cPlate * 0.68, cGold, rimSheen * 0.18), clamp(rib, 0.0, 1.0));
        hitRough = mix(0.40, 0.26, rimSheen);
        hitMetal = mix(0.26, 0.48, rimSheen);
      }
    } else if (kind == 2) {
      let bridgeW = cs * 0.48;
      let bridgeD = cs * 0.24;
      let bmin = vec3<f32>(px - bridgeW, 0.044, pz - bridgeD);
      let bmax = vec3<f32>(px + bridgeW, 0.092, pz + bridgeD);
      let tBr = intersectAABB(ro, invRd, bmin, bmax);
      if (tBr.x > 0.0 && tBr.x <= tBr.y && tBr.x < bestT) {
        bestT = tBr.x;
        let hp = ro + rd * tBr.x;
        hitN = boxNormal(hp, bmin, bmax);
        hitKind = 5;
        let along = abs(hp.x - px);
        let across = abs(hp.z - pz) / bridgeD;
        let hasCross = (pflags & 3) == 3;
        let isEndBracket = along > bridgeW * 0.78;
        if (across > 0.74 || isEndBracket) {
          hitAlbedo = cGold;
          hitMetal = 0.78;
          hitRough = 0.20;
          hitEmissive = cGold * select(0.14, 0.34, hasCross);
        } else {
          let centerStripe = 1.0 - smoothstep(0.12, 0.24, across);
          let slats = smoothstep(0.2, 0.8, sin((hp.x - px) * 55.0) * 0.5 + 0.5);
          var deckCol = mix(cFrame * 0.88, cIvory * 0.80, slats * 0.35);
          deckCol = mix(deckCol, cIvory * 0.96, centerStripe * 0.55);
          hitAlbedo = deckCol;
          hitMetal = 0.28;
          hitRough = 0.32;
          hitEmissive = select(vec3<f32>(0.0), cAccent * 0.16, hasCross);
        }
      }
    }
  }

  // 5. Island Stations (Segmented Capacity Ring + Remaining Count / Checkmark)
  let approxN = ro + rd * bestT;
  for (var i : i32 = 0; i < nodeCount; i = i + 1) {
    let nd = scene.nodes[i];
    let cx = nd.pos.x;
    let liftY = nd.pos.y;
    let cz = nd.pos.z;
    let r = nd.pos.w;
    if (abs(approxN.x - cx) > r + 0.09 || abs(approxN.z - cz) > r + 0.09) {
      continue;
    }
    let y0 = liftY;
    let y1 = liftY + 0.082;
    let cylHit = intersectCylinderY(ro, rd, cx, cz, y0, y1, r);
    if (cylHit.x < bestT) {
      bestT = cylHit.x;
      let hp = ro + rd * cylHit.x;
      let localX = hp.x - cx;
      let localZ = hp.z - cz;
      let radN = length(vec2<f32>(localX, localZ)) / r;

      let capCount  = i32(nd.info.x + 0.5);
      let connected = i32(nd.info.y + 0.5);
      let remaining = max(0, capCount - connected);
      let flags     = i32(nd.info.z + 0.5);
      let timer     = nd.info.w;

      let isSelected  = (flags & 1) != 0;
      let isSatisfied = (flags & 2) != 0;
      let isIsolated  = (flags & 4) != 0;
      let isError     = (flags & 8) != 0;
      let isNeighbor  = (flags & 16) != 0;
      let isHovered   = (flags & 32) != 0;

      hitKind = 3;
      hitEmissive = vec3<f32>(0.0);

      if (cylHit.y > 0.5) {
        let rimSlope = smoothstep(0.55, 0.96, radN) * 0.22;
        let radialDir = normalize(vec2<f32>(localX, localZ) + vec2<f32>(1e-5, 0.0));
        hitN = normalize(vec3<f32>(-radialDir.x * rimSlope, 1.0, -radialDir.y * rimSlope));

        var col = cIvory;
        hitRough = 0.20;
        hitMetal = 0.05;
        if (radN > 0.91) {
          col = mix(col, cPlate * 0.85, smoothstep(0.91, 1.0, radN));
        }

        let ang = atan2(localX, -localZ);
        let normAng = fract(ang / TWO_PI + 1.0);
        if (radN >= 0.64 && radN <= 0.87) {
          let radialFade = smoothstep(0.64, 0.67, radN) * smoothstep(0.87, 0.84, radN);
          let segF = normAng * f32(max(capCount, 1));
          let segIdx = i32(floor(segF));
          let segLocal = fract(segF);
          let gapFrac = select(0.11, 0.15, capCount <= 2);
          let edgeFade = smoothstep(gapFrac * 0.45, gapFrac * 0.72, segLocal) *
                         smoothstep(1.0 - gapFrac * 0.45, 1.0 - gapFrac * 0.72, segLocal);
          let segMask = edgeFade * radialFade;
          let isFilled = segIdx < connected;
          var segCol : vec3<f32>;
          if (isFilled) {
            segCol = select(cAccent * 0.88, cAccent, isSatisfied);
            if (isIsolated) {
              segCol = mix(cGold, cCrimson, 0.55);
            }
            hitEmissive += segCol * segMask * select(0.16, 0.30, isSatisfied);
          } else {
            segCol = cFrame * 0.62;
          }
          col = mix(col, segCol, segMask);
          hitRough = mix(hitRough, select(0.45, 0.20, isFilled), segMask);
        }

        let q = vec2<f32>(localX / (r * 0.64), -localZ / (r * 0.64));
        let dGlyph = sdDigit(q, remaining);
        let glyphMask = 1.0 - smoothstep(0.063, 0.113, dGlyph);
        if (glyphMask > 0.01) {
          var inkCol = toLinear(vec3<f32>(0.10, 0.12, 0.16));
          if (isSatisfied) {
            inkCol = cAccent;
            hitEmissive += cAccent * glyphMask * 0.22;
          }
          if (isIsolated) {
            inkCol = cCrimson;
          }
          col = mix(col, inkCol, glyphMask);
          hitRough = mix(hitRough, 0.28, glyphMask);
        }

        if (isSelected && radN > 0.87) {
          let rimGlow = smoothstep(0.87, 0.95, radN);
          col = mix(col, cGold, rimGlow * 0.90);
          hitEmissive += cGold * rimGlow * 0.55;
        } else if (isHovered && radN > 0.87) {
          let rimGlow = smoothstep(0.87, 0.95, radN);
          hitEmissive += cGold * rimGlow * 0.38;
        } else if (isNeighbor && radN > 0.88) {
          hitEmissive += cGold * smoothstep(0.88, 0.96, radN) * 0.26;
        }

        if (isError) {
          hitEmissive += cCrimson * smoothstep(0.55, 0.95, radN) * clamp(timer * 1.8, 0.0, 1.0) * 0.75;
        }
        if (phase == 1) {
          let wave = 0.5 + 0.5 * sin(elapsed * 4.5 - (cx + cz) * 1.4);
          hitEmissive += cAccent * 0.09 * wave;
        }
        hitAlbedo = col;
      } else {
        hitN = normalize(vec3<f32>(localX, 0.15, localZ));
        let hFrac = (hp.y - y0) / max(y1 - y0, 1e-4);
        var wallCol = mix(cFrame * 0.85, cPlate * 0.90, smoothstep(0.22, 0.38, hFrac));
        if (isSelected || isHovered) {
          wallCol = mix(wallCol, cGold, 0.42);
          hitEmissive += cGold * 0.22;
        } else if (isSatisfied) {
          wallCol = mix(wallCol, cAccent, 0.24);
        }
        if (isError) {
          hitEmissive += cCrimson * clamp(timer * 1.6, 0.0, 1.0) * 0.55;
        }
        hitAlbedo = wallCol;
        hitRough = 0.24;
        hitMetal = 0.08;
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
    shadow = computeTableShadow(hitPos, sunDir, halfW, halfH, boardOffZ);
  }

  let keyCol = computeSolarKeyColor(warmth, twilight, sunInt);
  let fillCol = mix(cSkyTop * 0.85, cFrame * 0.45, 0.55) + vec3<f32>(0.10, 0.12, 0.16);
  let bounce = cDeck * 0.14;

  let f0 = mix(vec3<f32>(0.04), hitAlbedo, hitMetal);
  let fresnel = f0 + (vec3<f32>(1.0) - f0) * pow(1.0 - NdotV, 5.0);
  let shininess = mix(110.0, 12.0, hitRough * hitRough);
  let specNorm = (shininess + 8.0) / (8.0 * PI);
  let spec = fresnel * pow(NdotH, shininess) * specNorm * NdotL * shadow;

  let diffWeight = (1.0 - hitMetal) * (1.0 - fresnel * 0.5);
  let direct = (hitAlbedo * diffWeight * NdotL * shadow + spec) * keyCol;
  let ambient = hitAlbedo * (fillCol * (0.55 + 0.45 * hitN.y) + bounce) * (0.45 + 0.55 * shadow);

  var color = direct + ambient + hitEmissive + orbGlow * motion;
  let vig = 1.0 - dot(ndc * vec2<f32>(0.36, 0.26), ndc * vec2<f32>(0.36, 0.26));
  color *= clamp(vig, 0.74, 1.05);
  return finalizeColor(color);
}
