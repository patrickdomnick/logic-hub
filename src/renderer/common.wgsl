// Shared Logic Hub WebGPU WGSL Prelude (camera, linear color, SDFs, solar lighting)
// Prepended to every game's self-contained shader.wgsl.

struct RenderUniforms {
  resolution : vec2<f32>,
  timeSec    : f32,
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
