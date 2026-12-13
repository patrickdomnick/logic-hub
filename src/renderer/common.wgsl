// Shared Logic Hub WebGPU WGSL Prelude (camera, linear color, SDFs, solar lighting)
// Prepended to every game's self-contained shader.wgsl.

struct RenderUniforms {
  resolution : vec2<f32>,
  timeSec    : f32, // ambient motion clock (frozen while Battery Saver is on)
  motion     : f32, // ambient motion intensity 0..1 (0 = still, 0-FPS idle)
  tempoSec   : f32, // tempo clock: integrates eased board energy, so speed changes never jump
  energy     : f32, // eased board progress 0..1 (drives density / brightness smoothly)
  celebrate  : f32, // eased solved glow 0..1
  pad0       : f32,
};

struct VsOut {
  @builtin(position) clipPos : vec4<f32>,
  @location(0) uv : vec2<f32>,
};

@vertex
fn vs_main(@builtin(vertex_index) vid : u32) -> VsOut {
  var positions = array<vec2<f32>, 3>(
    vec2<f32>(-1.0, -1.0),
    vec2<f32>( 3.0, -1.0),
    vec2<f32>(-1.0,  3.0),
  );
  let p = positions[vid];
  var out : VsOut;
  out.clipPos = vec4<f32>(p, 0.0, 1.0);
  out.uv = p * 0.5 + vec2<f32>(0.5, 0.5);
  return out;
}

const PI : f32 = 3.14159265;
const TWO_PI : f32 = 6.28318530;

fn toLinear(c : vec3<f32>) -> vec3<f32> {
  return c * c;
}

fn acesToneMap(x : vec3<f32>) -> vec3<f32> {
  let a = 2.51;
  let b = 0.03;
  let c = 2.43;
  let d = 0.59;
  let e = 0.14;
  return clamp((x * (a * x + b)) / (x * (c * x + d) + e), vec3<f32>(0.0), vec3<f32>(1.0));
}

fn finalizeColor(col : vec3<f32>) -> vec4<f32> {
  let mapped = acesToneMap(col);
  return vec4<f32>(sqrt(clamp(mapped, vec3<f32>(0.0), vec3<f32>(1.0))), 1.0);
}

fn hash21(p : vec2<f32>) -> f32 {
  let h = dot(p, vec2<f32>(127.1, 311.7));
  return fract(sin(h) * 43758.5453);
}

fn valueNoise(p : vec2<f32>) -> f32 {
  let i = floor(p);
  let f = fract(p);
  let u = f * f * (3.0 - 2.0 * f);
  let a = hash21(i + vec2<f32>(0.0, 0.0));
  let b = hash21(i + vec2<f32>(1.0, 0.0));
  let c = hash21(i + vec2<f32>(0.0, 1.0));
  let d = hash21(i + vec2<f32>(1.0, 1.0));
  return mix(mix(a, b, u.x), mix(c, d, u.x), u.y);
}

fn sdSegment(p : vec2<f32>, a : vec2<f32>, b : vec2<f32>) -> f32 {
  let pa = p - a;
  let ba = b - a;
  let h = clamp(dot(pa, ba) / max(dot(ba, ba), 1e-5), 0.0, 1.0);
  return length(pa - ba * h);
}

fn sdBox2(p : vec2<f32>, b : vec2<f32>) -> f32 {
  let d = abs(p) - b;
  return length(max(d, vec2<f32>(0.0))) + min(max(d.x, d.y), 0.0);
}

fn intersectAABB(ro : vec3<f32>, invRd : vec3<f32>, bmin : vec3<f32>, bmax : vec3<f32>) -> vec2<f32> {
  let t0 = (bmin - ro) * invRd;
  let t1 = (bmax - ro) * invRd;
  let tmin = min(t0, t1);
  let tmax = max(t0, t1);
  return vec2<f32>(max(max(tmin.x, tmin.y), tmin.z), min(min(tmax.x, tmax.y), tmax.z));
}

fn boxNormal(hitP : vec3<f32>, bmin : vec3<f32>, bmax : vec3<f32>) -> vec3<f32> {
  let dMin = abs(hitP - bmin);
  let dMax = abs(bmax - hitP);
  let dx = min(dMin.x, dMax.x);
  let dy = min(dMin.y, dMax.y);
  let dz = min(dMin.z, dMax.z);
  if (dy <= dx && dy <= dz) {
    return vec3<f32>(0.0, select(-1.0, 1.0, dMax.y < dMin.y), 0.0);
  }
  if (dx <= dz) {
    return vec3<f32>(select(-1.0, 1.0, dMax.x < dMin.x), 0.0, 0.0);
  }
  return vec3<f32>(0.0, 0.0, select(-1.0, 1.0, dMax.z < dMin.z));
}

fn intersectCylinderY(ro : vec3<f32>, rd : vec3<f32>, cx : f32, cz : f32, y0 : f32, y1 : f32, rad : f32) -> vec2<f32> {
  var bestT : f32 = 1e9;
  var isTop : f32 = 0.0;

  if (abs(rd.y) > 1e-5) {
    let tCap = (y1 - ro.y) / rd.y;
    if (tCap > 0.0 && tCap < bestT) {
      let px = ro.x + rd.x * tCap - cx;
      let pz = ro.z + rd.z * tCap - cz;
      if (px * px + pz * pz <= rad * rad) {
        bestT = tCap;
        isTop = 1.0;
      }
    }
  }

  let ox = ro.x - cx;
  let oz = ro.z - cz;
  let a = rd.x * rd.x + rd.z * rd.z;
  let b = 2.0 * (ox * rd.x + oz * rd.z);
  let c = ox * ox + oz * oz - rad * rad;
  let disc = b * b - 4.0 * a * c;
  if (disc >= 0.0 && a > 1e-6) {
    let tSide = (-b - sqrt(disc)) / (2.0 * a);
    if (tSide > 0.0 && tSide < bestT) {
      let hy = ro.y + rd.y * tSide;
      if (hy >= y0 && hy <= y1) {
        bestT = tSide;
        isTop = 0.0;
      }
    }
  }

  return vec2<f32>(bestT, isTop);
}

fn intersectPlaneY(ro : vec3<f32>, rd : vec3<f32>, planeY : f32) -> f32 {
  if (abs(rd.y) < 1e-5) {
    return -1.0;
  }
  let t = (planeY - ro.y) / rd.y;
  if (t > 0.0) {
    return t;
  }
  return -1.0;
}

struct CameraRay {
  ro : vec3<f32>,
  rd : vec3<f32>,
};

fn getCameraPos(aspect : f32) -> vec3<f32> {
  let tLand = clamp((aspect - 0.62) / 0.72, 0.0, 1.0);
  let camY = mix(13.2, 7.5, tLand);
  let camZ = mix(2.15, 1.35, tLand);
  return vec3<f32>(0.0, camY, camZ);
}

fn computeCameraRay(ndc : vec2<f32>, aspect : f32) -> CameraRay {
  let ro = getCameraPos(aspect);
  let camTarget = vec3<f32>(0.0, 0.0, 0.04);
  let fwd = normalize(camTarget - ro);
  let right = normalize(cross(fwd, vec3<f32>(0.0, 1.0, 0.0)));
  let up = cross(right, fwd);
  let tanHalf = tan(0.72 * 0.5);
  let rd = normalize(fwd + right * (ndc.x * aspect * tanHalf) + up * (ndc.y * tanHalf));
  return CameraRay(ro, rd);
}

fn evalSolarSky(ndc : vec2<f32>, cSkyTop : vec3<f32>, cHorizon : vec3<f32>, warmth : f32, twilight : f32) -> vec3<f32> {
  let skyMix = clamp(ndc.y * 0.5 + 0.5, 0.0, 1.0);
  let nightTint = toLinear(vec3<f32>(0.04, 0.06, 0.14));
  let duskGlow = toLinear(vec3<f32>(0.55, 0.28, 0.18)) * warmth * 0.22;
  let baseSky = mix(cHorizon, cSkyTop, skyMix);
  return mix(baseSky + duskGlow * (1.0 - skyMix), nightTint, twilight * 0.55);
}

fn computeSolarKeyColor(warmth : f32, twilight : f32, intensity : f32) -> vec3<f32> {
  let dayKey = vec3<f32>(1.28, 1.26, 1.22);
  let warmKey = vec3<f32>(1.42, 1.14, 0.84);
  let moonKey = vec3<f32>(0.78, 0.92, 1.24);
  let litKey = mix(dayKey, warmKey, warmth * 0.65);
  return mix(litKey, moonKey, twilight) * (0.72 + 1.05 * intensity);
}

fn evalStudioBackdrop(
  lp : vec2<f32>,
  ndc : vec2<f32>,
  halfW : f32,
  halfH : f32,
  cSkyTop : vec3<f32>,
  cFrame : vec3<f32>,
  cGold : vec3<f32>,
  cAccent : vec3<f32>,
  warmth : f32,
  twilight : f32,
) -> vec3<f32> {
  let skyBg = evalSolarSky(ndc, cSkyTop, cFrame, warmth, twilight);
  let ap = abs(lp);
  let rSq = dot(lp, lp);
  let rBoard = sqrt(rSq);
  let radial = 1.0 / (1.0 + 0.11 * rSq);
  let dOuter = sdBox2(lp, vec2<f32>(halfW + 0.23, halfH + 0.23));
  let dropShad = mix(0.42, 1.0, smoothstep(0.0, 0.38, max(dOuter, 0.0)));

  var col = mix(skyBg * 0.62, mix(cFrame * 0.76, toLinear(vec3<f32>(0.09, 0.11, 0.15)), 0.26), radial * 0.72);

  let gridStep : f32 = 0.62;
  let gp = abs(fract(lp / gridStep - 0.5) - 0.5) * gridStep;
  let gridLine = 1.0 - smoothstep(0.0, 0.012, min(gp.x, gp.y));
  let gridMask = radial * smoothstep(0.10, 0.56, max(dOuter, 0.0));

  let ringR1 = max(halfW, halfH) + 0.62;
  let ringR2 = ringR1 + 0.56;
  let compass1 = 1.0 - smoothstep(0.0, 0.014, abs(rBoard - ringR1));
  let compass2 = 1.0 - smoothstep(0.0, 0.012, abs(rBoard - ringR2));
  let diagLine = (1.0 - smoothstep(0.0, 0.012, abs(ap.x - ap.y)))
    * smoothstep(ringR1 - 0.12, ringR1 + 0.05, rBoard)
    * (1.0 - smoothstep(ringR2 + 0.06, ringR2 + 0.26, rBoard));
  let ringMask = smoothstep(0.12, 0.54, max(dOuter, 0.0)) / (1.0 + 0.42 * max(rBoard - ringR1, 0.0));

  let inkTint = mix(cGold * 0.88, cAccent * 0.74, 0.34);
  col = mix(col, mix(cFrame * 1.18, inkTint, 0.34), gridLine * 0.11 * gridMask);
  col = mix(col, inkTint, (compass1 * 0.18 + compass2 * 0.11 + diagLine * 0.13) * ringMask);
  return col * dropShad;
}

// Living backdrop: drifting light motes, rotating compass glints, grid energy
// pulses and slow cloud-light that mirror board progress, palette and solar mood.
// Returns rgb = additive emission, a = albedo multiplier. Zero cost when motion == 0.
// t = steady ambient clock (twinkle, wobble); tt = tempo clock (drift, spin, pulses), which
// speeds up with progress by integrating rate in JS rather than scaling time here (no jumps).
fn evalAmbientBackdrop(
  lp : vec2<f32>,
  halfW : f32,
  halfH : f32,
  t : f32,
  tt : f32,
  motion : f32,
  progress : f32,
  celebrate : f32,
  themeIdx : i32,
  cGold : vec3<f32>,
  cAccent : vec3<f32>,
  warmth : f32,
  twilight : f32,
) -> vec4<f32> {
  if (motion <= 0.001) {
    return vec4<f32>(0.0, 0.0, 0.0, 1.0);
  }
  let prog = clamp(progress, 0.0, 1.0);
  let solvedF = clamp(celebrate, 0.0, 1.0);
  let dOuter = sdBox2(lp, vec2<f32>(halfW + 0.23, halfH + 0.23));
  let away = smoothstep(0.05, 0.55, max(dOuter, 0.0));
  let rBoard = length(lp);
  let fade = away / (1.0 + 0.10 * rBoard * rBoard);

  // Theme flavor weights: 0 Jewel (balanced), 1 Cyber (grid energy), 2 Sunlit (dust & clouds), 3 Cathedral (ring glints)
  let isCyber = select(0.0, 1.0, themeIdx == 1);
  let isSunlit = select(0.0, 1.0, themeIdx == 2);
  let isGlass = select(0.0, 1.0, themeIdx == 3);

  var emit = vec3<f32>(0.0);

  // 1. Drifting light motes: sunlit dust by day, slow fireflies at night
  let moteCol = mix(mix(cGold, vec3<f32>(1.0, 0.92, 0.78), 0.45), mix(cAccent, vec3<f32>(0.75, 1.0, 0.85), 0.25), twilight);
  let rise : f32 = 0.06;
  for (var k : i32 = 0; k < 2; k = k + 1) {
    let kf = f32(k);
    let scale = 1.35 + kf * 0.95;
    let q = lp * scale + vec2<f32>(sin(t * 0.07 + kf * 2.1) * 0.6 + tt * 0.018 * (kf + 1.0), tt * rise * (1.0 + kf * 0.6));
    let cell = floor(q);
    let f = fract(q);
    let h = hash21(cell + vec2<f32>(kf * 17.0, kf * 5.0));
    let density = 0.34 + 0.30 * prog + 0.20 * isSunlit + 0.25 * solvedF;
    let presence = smoothstep(density, density - 0.06, h);
    if (presence > 0.0) {
      let jitter = vec2<f32>(hash21(cell + vec2<f32>(1.3, 7.7)), hash21(cell + vec2<f32>(9.1, 3.3))) * 0.7 + vec2<f32>(0.15);
      let wob = vec2<f32>(sin(t * 0.9 + h * 31.0), cos(t * 0.7 + h * 17.0)) * 0.08;
      let dm = length(f - jitter - wob);
      let size = mix(0.045, 0.075, hash21(cell + vec2<f32>(4.4, 2.2))) * (1.0 - kf * 0.25);
      let twinkle = 0.45 + 0.55 * sin(t * (0.8 + h * 1.9) + h * 40.0);
      let core = 1.0 - smoothstep(0.0, size, dm);
      let halo = (1.0 - smoothstep(0.0, size * 3.2, dm)) * 0.25;
      emit += moteCol * (core * 0.9 + halo) * max(twinkle, 0.0) * presence * (0.22 + 0.22 * twilight) * (1.0 - kf * 0.3);
    }
  }

  // 2. Compass ring glints orbiting the board (faster as the board fills in)
  let ringR1 = max(halfW, halfH) + 0.62;
  let ringR2 = ringR1 + 0.56;
  let ang = atan2(lp.y, lp.x);
  let spin = tt * 0.10;
  let ring1 = 1.0 - smoothstep(0.0, 0.03, abs(rBoard - ringR1));
  let ring2 = 1.0 - smoothstep(0.0, 0.026, abs(rBoard - ringR2));
  let glint1 = pow(0.5 + 0.5 * cos(ang - spin), 28.0) + pow(0.5 + 0.5 * cos(ang - spin + PI), 28.0) * 0.6;
  let glint2 = pow(0.5 + 0.5 * cos(ang + spin * 0.7 + 1.3), 22.0);
  let ringCol = mix(cGold, cAccent, 0.35 + 0.4 * isGlass);
  emit += ringCol * (ring1 * glint1 + ring2 * glint2 * 0.8) * (0.55 + 0.6 * isGlass + 0.4 * prog) * away;

  // 3. Grid energy pulses flowing outward along the drafting grid
  let gridStep : f32 = 0.62;
  let gp = abs(fract(lp / gridStep - 0.5) - 0.5) * gridStep;
  let gridLine = 1.0 - smoothstep(0.0, 0.016, min(gp.x, gp.y));
  let wave = fract(rBoard * 0.42 - tt * (0.07 + 0.08 * isCyber));
  let pulse = smoothstep(0.0, 0.08, wave) * (1.0 - smoothstep(0.08, 0.30, wave));
  emit += mix(cAccent, cGold, 0.3) * gridLine * pulse * fade * (0.10 + 0.16 * isCyber + 0.12 * prog + 0.12 * solvedF);

  // 4. Slow drifting cloud light (daylight only)
  let cloud = valueNoise(lp * 0.32 + vec2<f32>(t * 0.022, t * 0.013));
  let cloudMul = 1.0 + (cloud - 0.5) * (0.16 + 0.10 * isSunlit) * (1.0 - twilight) * away;

  return vec4<f32>(emit * motion, mix(1.0, cloudMul, motion));
}

struct BorderShade {
  albedo : vec3<f32>,
  rough : f32,
  metal : f32,
  emissive : vec3<f32>,
};

fn evalOuterBorderShade(
  localXZ : vec2<f32>,
  isSide : bool,
  innerExtent : vec2<f32>,
  outerExtent : vec2<f32>,
  cFrame : vec3<f32>,
  cPlate : vec3<f32>,
  cGold : vec3<f32>,
  cAccent : vec3<f32>,
) -> BorderShade {
  let ap = abs(localXZ);
  let dOutBox = sdBox2(localXZ, outerExtent);
  let dInBox = sdBox2(localXZ, innerExtent);
  let outDist = max(-dOutBox, 0.0);
  let grainCoord = select(vec2<f32>(localXZ.x * 5.0, localXZ.y * 22.0), vec2<f32>(localXZ.x * 22.0, localXZ.y * 5.0), ap.x > ap.y);
  let baseGrain = cFrame * (0.90 + 0.18 * valueNoise(grainCoord));

  var col = select(baseGrain, mix(baseGrain * 0.86, cPlate * 0.80, 0.34), isSide);
  var rough : f32 = select(0.31, 0.28, isSide);
  var metal : f32 = select(0.16, 0.22, isSide);
  var emit = vec3<f32>(0.0);

  let trimCol = mix(cGold, cAccent, 0.16);
  let bronzeCol = mix(cPlate * 0.72, cGold, 0.44);
  let railW = min(outerExtent.x - innerExtent.x, outerExtent.y - innerExtent.y);

  if (!isSide) {
    // Inner brass fillet & fine shadow groove bordering the playing deck
    let innerFillet = 1.0 - smoothstep(0.010, 0.025, max(dInBox, 0.0));
    let innerGroove = 1.0 - smoothstep(0.006, 0.014, abs(dInBox - 0.030));
    col = mix(col, col * 0.56, innerGroove * 0.52);
    col = mix(col, trimCol * 1.08, innerFillet * 0.78);
    metal = mix(metal, 0.78, innerFillet * 0.78);
    rough = mix(rough, 0.20, innerFillet * 0.78);

    // Outer chamfer bevel & subtle recessed bevel groove
    let outerBevel = 1.0 - smoothstep(0.0, 0.020, outDist);
    let outerGroove = 1.0 - smoothstep(0.008, 0.020, abs(outDist - 0.032));
    col = mix(col, col * 0.65, outerBevel * 0.48);
    col = mix(col, col * 0.66, outerGroove * 0.48);

    // 45-degree corner miter joint, architectural bronze corner clasp & domed brass rivet
    let cx = ap.x - innerExtent.x;
    let cz = ap.y - innerExtent.y;
    if (cx > -0.008 && cz > -0.008) {
      let miterSeam = 1.0 - smoothstep(0.002, 0.009, abs(cx - cz));
      col = mix(col, col * 0.48, miterSeam * 0.75);

      let cornerMid = innerExtent + vec2<f32>(railW * 0.50, railW * 0.50);
      let dCorner = sdBox2(ap - cornerMid, vec2<f32>(railW * 0.34, railW * 0.34));
      let claspMask = 1.0 - smoothstep(-0.005, 0.005, dCorner);
      let claspRim = (1.0 - smoothstep(0.0, 0.009, abs(dCorner))) * 0.85;
      col = mix(col, bronzeCol, claspMask * 0.82);
      col = mix(col, trimCol * 1.10, claspRim * 0.55);
      metal = mix(metal, 0.72, claspMask * 0.75);
      rough = mix(rough, 0.24, claspMask * 0.75);

      let rivetDist = length(ap - cornerMid);
      let rivetMask = 1.0 - smoothstep(0.018, 0.028, rivetDist);
      let rivetRim = 1.0 - smoothstep(0.002, 0.009, abs(rivetDist - 0.027));
      col = mix(col, col * 0.45, rivetRim * 0.65);
      col = mix(col, cGold * 1.12, rivetMask);
      metal = mix(metal, 0.88, rivetMask);
      rough = mix(rough, 0.16, rivetMask);
      emit += trimCol * 0.05 * innerFillet;
    }
  } else {
    let bevelAccent = smoothstep(0.035, 0.068, ap.x + ap.y) * 0.08;
    col = mix(col, trimCol * 0.75, bevelAccent);
  }

  return BorderShade(col, rough, metal, emit);
}

