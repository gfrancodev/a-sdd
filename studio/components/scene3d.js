// scene3d: the one 3D engine of the stage. No dependency. It draws five kinds of things in one
// perspective space: particles (round, soft, sized by depth), lines (screen-space ribbons sized in
// device pixels, so a 1 px line is one real pixel of the display, that can carry a dash and draw
// themselves from their start), orbs (glass spheres drawn as one quad each: a rim lit by fresnel,
// a halo and, around them, a dial of ticks, arcs and a pointer computed in the shader), markers
// (hollow or solid diamonds and dots of a fixed size on screen) and simple meshes (boxes, discs,
// rings) lit by one light. Particles keep their identity: a new layout gives every particle a target
// and the move happens on the GPU, staggered and eased, so one record flies from one picture to the
// next. Only particles and pulses add their light; lines, orbs, markers and meshes blend normally.
//
// WebGL2 is asked for and used when it is there. When it is not, or the context cannot be made,
// or it is lost, the same scene draws through a Canvas 2D projection: the same matrices, painter
// order for meshes, squares for particles, gradients for orbs, paths for dials and markers. The
// mode is reported, never assumed.

const MAX_RATIO = 2;
const MORPH_MS = 900;
const REVEAL_MS = 800;
const FADE_MS = 600;
const REFERENCE = 6;
const EXTENT = 1.95;
const TAU = Math.PI * 2;
const SHAPES = { diamond: 0, 'diamond-solid': 1, ring: 2, dot: 3, 'diamond-dot': 4 };
const SWAY_PERIOD = [26000, 33000];

/* Matrices, column-major. */
function perspective(fov, aspect, near, far) {
  const f = 1 / Math.tan(fov / 2);
  const range = 1 / (near - far);
  return new Float32Array([f / aspect, 0, 0, 0, 0, f, 0, 0, 0, 0, (far + near) * range, -1, 0, 0, 2 * far * near * range, 0]);
}

function lookAt(eye, target) {
  let zx = eye[0] - target[0];
  let zy = eye[1] - target[1];
  let zz = eye[2] - target[2];
  const zl = Math.hypot(zx, zy, zz) || 1;
  zx /= zl; zy /= zl; zz /= zl;
  let xx = zz;
  let xy = 0;
  let xz = -zx;
  const xl = Math.hypot(xx, xy, xz) || 1;
  xx /= xl; xy /= xl; xz /= xl;
  const yx = zy * xz - zz * xy;
  const yy = zz * xx - zx * xz;
  const yz = zx * xy - zy * xx;
  return new Float32Array([
    xx, yx, zx, 0, xy, yy, zy, 0, xz, yz, zz, 0,
    -(xx * eye[0] + xy * eye[1] + xz * eye[2]), -(yx * eye[0] + yy * eye[1] + yz * eye[2]), -(zx * eye[0] + zy * eye[1] + zz * eye[2]), 1,
  ]);
}

function multiply(a, b) {
  const out = new Float32Array(16);
  for (let column = 0; column < 4; column += 1) {
    for (let row = 0; row < 4; row += 1) {
      let sum = 0;
      for (let k = 0; k < 4; k += 1) sum += a[k * 4 + row] * b[column * 4 + k];
      out[column * 4 + row] = sum;
    }
  }
  return out;
}

function invert(m) {
  const [a00, a01, a02, a03, a10, a11, a12, a13, a20, a21, a22, a23, a30, a31, a32, a33] = m;
  const b00 = a00 * a11 - a01 * a10;
  const b01 = a00 * a12 - a02 * a10;
  const b02 = a00 * a13 - a03 * a10;
  const b03 = a01 * a12 - a02 * a11;
  const b04 = a01 * a13 - a03 * a11;
  const b05 = a02 * a13 - a03 * a12;
  const b06 = a20 * a31 - a21 * a30;
  const b07 = a20 * a32 - a22 * a30;
  const b08 = a20 * a33 - a23 * a30;
  const b09 = a21 * a32 - a22 * a31;
  const b10 = a21 * a33 - a23 * a31;
  const b11 = a22 * a33 - a23 * a32;
  const det = b00 * b11 - b01 * b10 + b02 * b09 + b03 * b08 - b04 * b07 + b05 * b06;
  if (!det) return null;
  const d = 1 / det;
  return new Float32Array([
    (a11 * b11 - a12 * b10 + a13 * b09) * d, (a02 * b10 - a01 * b11 - a03 * b09) * d, (a31 * b05 - a32 * b04 + a33 * b03) * d, (a22 * b04 - a21 * b05 - a23 * b03) * d,
    (a12 * b08 - a10 * b11 - a13 * b07) * d, (a00 * b11 - a02 * b08 + a03 * b07) * d, (a32 * b02 - a30 * b05 - a33 * b01) * d, (a20 * b05 - a22 * b02 + a23 * b01) * d,
    (a10 * b10 - a11 * b08 + a13 * b06) * d, (a01 * b08 - a00 * b10 - a03 * b06) * d, (a30 * b04 - a31 * b02 + a33 * b00) * d, (a21 * b02 - a20 * b04 - a23 * b00) * d,
    (a11 * b07 - a10 * b09 - a12 * b06) * d, (a00 * b09 - a01 * b07 + a02 * b06) * d, (a31 * b01 - a30 * b03 - a32 * b00) * d, (a20 * b03 - a21 * b01 + a22 * b00) * d,
  ]);
}

const ease = (t) => (t < 0.5 ? 4 * t * t * t : 1 - ((-2 * t + 2) ** 3) / 2);
const clamp01 = (value) => Math.min(1, Math.max(0, value));

/* Geometry for meshes: flat triangles with normals. */
function quad(out, a, b, c, d) {
  const ux = b[0] - a[0]; const uy = b[1] - a[1]; const uz = b[2] - a[2];
  const vx = d[0] - a[0]; const vy = d[1] - a[1]; const vz = d[2] - a[2];
  let nx = uy * vz - uz * vy; let ny = uz * vx - ux * vz; let nz = ux * vy - uy * vx;
  const length = Math.hypot(nx, ny, nz) || 1;
  nx /= length; ny /= length; nz /= length;
  for (const point of [a, b, c, a, c, d]) out.push(point[0], point[1], point[2], nx, ny, nz);
}

/** A box standing on centre, turned by angle around the vertical. */
export function box(centre, [width, height, depth], angle = 0) {
  const out = [];
  const cos = Math.cos(angle);
  const sin = Math.sin(angle);
  const at = (x, y, z) => [centre[0] + x * cos - z * sin, centre[1] + y, centre[2] + x * sin + z * cos];
  const w = width / 2; const d = depth / 2;
  const p = [at(-w, 0, -d), at(w, 0, -d), at(w, 0, d), at(-w, 0, d), at(-w, height, -d), at(w, height, -d), at(w, height, d), at(-w, height, d)];
  quad(out, p[4], p[7], p[6], p[5]);
  quad(out, p[3], p[2], p[6], p[7]);
  quad(out, p[1], p[0], p[4], p[5]);
  quad(out, p[0], p[3], p[7], p[4]);
  quad(out, p[2], p[1], p[5], p[6]);
  return out;
}

/** A flat ring between two radii at height y, facing up; inner 0 makes a disc. */
export function ring(centre, inner, outer, y, segments = 96, from = 0, to = TAU) {
  const out = [];
  for (let index = 0; index < segments; index += 1) {
    const a0 = from + ((to - from) * index) / segments;
    const a1 = from + ((to - from) * (index + 1)) / segments;
    const point = (radius, angle) => [centre[0] + radius * Math.cos(angle), y, centre[2] + radius * Math.sin(angle)];
    quad(out, point(inner, a0), point(inner, a1), point(outer, a1), point(outer, a0));
  }
  return out;
}

/** The outer wall of a cylinder between two heights. */
export function wall(centre, radius, bottom, top, segments = 96) {
  const out = [];
  for (let index = 0; index < segments; index += 1) {
    const a0 = (index / segments) * TAU;
    const a1 = ((index + 1) / segments) * TAU;
    const point = (angle, y) => [centre[0] + radius * Math.cos(angle), y, centre[2] + radius * Math.sin(angle)];
    quad(out, point(a0, bottom), point(a0, top), point(a1, top), point(a1, bottom));
  }
  return out;
}

/** A point on a cubic curve. */
export function bezier(p0, p1, p2, p3, t) {
  const u = 1 - t;
  return [0, 1, 2].map((axis) => u * u * u * p0[axis] + 3 * u * u * t * p1[axis] + 3 * u * t * t * p2[axis] + t * t * t * p3[axis]);
}

export function curve(p0, p1, p2, p3, steps = 24) {
  return Array.from({ length: steps + 1 }, (_, index) => bezier(p0, p1, p2, p3, index / steps));
}

/* Shaders. */
const POINT_VERTEX = `#version 300 es
in vec3 a_from; in vec3 a_to; in vec4 a_fromColour; in vec4 a_toColour; in vec2 a_size; in float a_delay; in float a_group;
uniform mat4 u_matrix; uniform float u_elapsed; uniform float u_duration; uniform float u_ratio; uniform float u_time;
uniform float u_drift; uniform vec2 u_fog; uniform vec2 u_lit;
out vec4 v_colour; out float v_size;
float ease(float t) { return t < 0.5 ? 4.0 * t * t * t : 1.0 - pow(-2.0 * t + 2.0, 3.0) / 2.0; }
void main() {
  float t = u_duration > 0.0 ? clamp((u_elapsed - a_delay) / u_duration, 0.0, 1.0) : 1.0;
  float e = ease(t);
  vec3 p = mix(a_from, a_to, e);
  p.y += sin(e * 3.14159) * 0.08 * length(a_to - a_from);
  float seed = float(gl_VertexID);
  p += u_drift * vec3(sin(u_time * 0.0004 + seed * 1.7), sin(u_time * 0.00033 + seed * 2.3), cos(u_time * 0.00037 + seed * 0.9));
  vec4 clip = u_matrix * vec4(p, 1.0);
  // A sprite has one depth: lifted a little towards the eye, it is not cut by the floor it sits on.
  gl_Position = clip - vec4(0.0, 0.0, 0.0006 * clip.w, 0.0);
  float size = mix(a_size.x, a_size.y, e) * ${REFERENCE.toFixed(1)} / max(clip.w, 0.05);
  vec4 colour = mix(a_fromColour, a_toColour, e);
  float alpha = size < 1.0 ? colour.a * max(size, 0.0) : colour.a;
  float fog = 1.0 - smoothstep(u_fog.x, u_fog.y, clip.w) * 0.8;
  float dim = (u_lit.x > -0.5 && a_group > -1.5 && (a_group < u_lit.x || a_group > u_lit.y)) ? 0.22 : 1.0;
  gl_PointSize = max(1.0, size) * u_ratio + 1.0;
  v_size = max(1.0, size) * u_ratio + 1.0;
  v_colour = vec4(colour.rgb, alpha * fog * dim);
}`;

// A particle is a disc with a one pixel soft edge: small ones read as crisp sparks, large ones
// soften into lit beads with a hot centre.
const POINT_FRAGMENT = `#version 300 es
precision mediump float;
in vec4 v_colour; in float v_size; out vec4 colour;
void main() {
  vec2 c = gl_PointCoord * 2.0 - 1.0;
  float d = dot(c, c);
  if (d > 1.0) discard;
  float edge = clamp((1.0 - sqrt(d)) * v_size * 0.5 + 0.25, 0.0, 1.0);
  float body = mix(0.95, 0.4, smoothstep(3.0, 9.0, v_size));
  float a = v_colour.a * min(1.0, edge * body + exp(-d * 5.0) * 0.45);
  colour = vec4(v_colour.rgb * a, a);
}`;

// Lines are ribbons in device pixels: the core is the width of the line, one more pixel on each
// side carries the antialiasing, so a 1 px line covers one pixel of the display and no more.
const LINE_VERTEX = `#version 300 es
in vec3 a_a; in vec3 a_b; in vec2 a_side; in vec4 a_colour; in float a_width; in vec2 a_along; in float a_dash;
uniform mat4 u_matrix; uniform vec2 u_viewport; uniform float u_ratio; uniform vec2 u_fog;
out vec4 v_colour; out float v_along; out float v_dash; out float v_edge; out float v_core;
void main() {
  vec4 ca = u_matrix * vec4(a_a, 1.0);
  vec4 cb = u_matrix * vec4(a_b, 1.0);
  vec2 sa = ca.xy / max(ca.w, 0.01) * u_viewport;
  vec2 sb = cb.xy / max(cb.w, 0.01) * u_viewport;
  vec2 dir = sb - sa;
  dir = length(dir) > 0.0001 ? normalize(dir) : vec2(1.0, 0.0);
  vec2 normal = vec2(-dir.y, dir.x);
  vec4 clip = a_side.y < 0.5 ? ca : cb;
  float core = max(a_width * u_ratio, 1.0);
  float reach = core * 0.5 + 1.0;
  gl_Position = clip + vec4(normal * a_side.x * reach / u_viewport * clip.w, 0.0, 0.0);
  float fog = 1.0 - smoothstep(u_fog.x, u_fog.y, clip.w) * 0.8;
  v_colour = vec4(a_colour.rgb, a_colour.a * fog * min(1.0, a_width * u_ratio));
  v_along = mix(a_along.x, a_along.y, a_side.y);
  v_dash = a_dash;
  v_edge = a_side.x * reach;
  v_core = core * 0.5;
}`;

const LINE_FRAGMENT = `#version 300 es
precision mediump float;
in vec4 v_colour; in float v_along; in float v_dash; in float v_edge; in float v_core;
uniform float u_reveal; uniform float u_alpha;
out vec4 colour;
void main() {
  if (v_along > u_reveal) discard;
  if (v_dash > 0.0 && fract(v_along * v_dash) > 0.62) discard;
  float a = v_colour.a * u_alpha * clamp(v_core + 0.5 - abs(v_edge), 0.0, 1.0);
  if (a < 0.002) discard;
  colour = vec4(v_colour.rgb * a, a);
}`;

const MESH_VERTEX = `#version 300 es
in vec3 a_position; in vec3 a_normal; in vec4 a_colour;
uniform mat4 u_matrix; uniform float u_rise; uniform vec2 u_fog;
out vec4 v_colour; out float v_light;
void main() {
  vec4 clip = u_matrix * vec4(a_position + vec3(0.0, u_rise, 0.0), 1.0);
  gl_Position = clip;
  vec3 light = normalize(vec3(-0.35, 0.9, 0.4));
  v_light = 0.55 + 0.45 * max(dot(normalize(a_normal), light), 0.0);
  float fog = 1.0 - smoothstep(u_fog.x, u_fog.y, clip.w) * 0.7;
  v_colour = vec4(a_colour.rgb, a_colour.a * fog);
}`;

const MESH_FRAGMENT = `#version 300 es
precision mediump float;
in vec4 v_colour; in float v_light; uniform float u_alpha; out vec4 colour;
void main() {
  float a = v_colour.a * u_alpha;
  colour = vec4(v_colour.rgb * v_light * a, a);
}`;

// An orb is one quad facing the camera, EXTENT radii wide, so the halo and the dial fit in it.
const ORB_VERTEX = `#version 300 es
in vec2 a_corner; in vec3 a_centre; in float a_radius; in vec4 a_tone; in vec4 a_accent; in vec4 a_warn; in vec4 a_dial; in float a_group;
uniform mat4 u_matrix; uniform vec2 u_focal; uniform vec2 u_fog; uniform vec2 u_lit; uniform float u_alpha;
out vec2 v_uv; out vec4 v_tone; out vec4 v_accent; out vec4 v_warn; out vec4 v_dial; out float v_alpha;
void main() {
  vec4 clip = u_matrix * vec4(a_centre, 1.0);
  gl_Position = clip.w > 0.05 ? clip + vec4(a_corner * ${EXTENT.toFixed(2)} * a_radius * u_focal, 0.0, 0.0) : vec4(2.0, 2.0, 2.0, 1.0);
  v_uv = a_corner * ${EXTENT.toFixed(2)};
  float fog = 1.0 - smoothstep(u_fog.x, u_fog.y, clip.w) * 0.7;
  float dim = (u_lit.x > -0.5 && (a_group < u_lit.x || a_group > u_lit.y)) ? 0.32 : 1.0;
  v_alpha = fog * dim * u_alpha;
  v_tone = a_tone; v_accent = a_accent; v_warn = a_warn; v_dial = a_dial;
}`;

// The glass: dark at the core, brighter towards the rim (fresnel), a sheen where the light of the
// room falls, a one pixel edge and a soft halo outside. The dial, when the orb has one: a ring, the
// share of verified tasks as an arc from the top, the held share after it, one tick per task (lit
// when verified, in the held colour when held) and a short pointer at the end of the verified arc.
const ORB_FRAGMENT = `#version 300 es
precision highp float;
in vec2 v_uv; in vec4 v_tone; in vec4 v_accent; in vec4 v_warn; in vec4 v_dial; in float v_alpha;
uniform float u_glow;
out vec4 colour;
const float TAU = 6.28318530718;
vec4 acc = vec4(0.0);
void lay(vec3 rgb, float a) { acc += vec4(rgb * a, a); }
float hair(float distance, float width, float px) { return clamp(width * 0.5 + 0.5 - abs(distance) / px, 0.0, 1.0); }
float band(float d, float inner, float outer, float px) { return clamp((d - inner) / px + 0.5, 0.0, 1.0) * clamp((outer - d) / px + 0.5, 0.0, 1.0); }
void main() {
  float d = length(v_uv);
  float px = max(fwidth(d), 1e-5);
  float inside = 1.0 - smoothstep(1.0 - px, 1.0 + px, d);
  float halo = exp(-max(d - 1.0, 0.0) * 3.2) * (1.0 - smoothstep(1.5, ${EXTENT.toFixed(2)}, d)) * (1.0 - inside);
  lay(v_tone.rgb, halo * 0.3 * u_glow * v_tone.a);
  vec3 glass = mix(v_accent.rgb, v_tone.rgb, 0.35);
  float fresnel = pow(clamp(d, 0.0, 1.0), 3.0);
  lay(glass, inside * (0.045 + 0.2 * fresnel + 0.3 * exp(-(1.0 - d) * 18.0)) * v_tone.a * mix(0.5, 1.0, step(0.9, u_glow)));
  vec2 sheen = v_uv - vec2(-0.34, 0.46);
  lay(vec3(1.0), inside * exp(-dot(sheen, sheen) * 9.0) * 0.06 * u_glow);
  lay(mix(v_tone.rgb, v_accent.rgb, 0.6), hair(d - 1.0, 1.0, px) * 0.9 * v_tone.a);
  if (v_dial.w > 0.5) {
    float count = max(v_dial.x, 1.0);
    float angle = atan(v_uv.x, v_uv.y);
    float t = angle < 0.0 ? angle / TAU + 1.0 : angle / TAU;
    float verified = v_dial.y / count;
    float held = v_dial.z / count;
    lay(v_accent.rgb, hair(d - 1.13, 1.0, px) * 0.3 * v_accent.a);
    float arc = hair(d - 1.13, 2.0, px);
    lay(v_accent.rgb, arc * step(t, verified) * step(0.0001, verified) * v_accent.a);
    lay(v_warn.rgb, arc * step(verified, t) * step(t, verified + held) * step(0.0001, held) * v_warn.a);
    float slot = t * count;
    float index = floor(slot + 0.5);
    float along = (slot - index) / count * TAU * d;
    float which = mod(index, count);
    vec4 tick = which < v_dial.y ? v_accent : (which < v_dial.y + v_dial.z ? v_warn : vec4(v_accent.rgb, 0.38 * v_accent.a));
    lay(tick.rgb, hair(along, 1.0, px) * band(d, 1.2, 1.31, px) * tick.a);
    float turn = verified * TAU;
    vec2 direction = vec2(sin(turn), cos(turn));
    float outward = dot(v_uv, direction);
    float across = abs(dot(v_uv, vec2(direction.y, -direction.x)));
    lay(v_accent.rgb, hair(across, 1.5, px) * band(outward, 1.04, 1.38, px) * v_accent.a);
  }
  float a = clamp(acc.a, 0.0, 1.0) * v_alpha;
  if (a < 0.002) discard;
  colour = vec4(acc.rgb * v_alpha, a);
}`;

const MARKER_VERTEX = `#version 300 es
in vec3 a_position; in vec4 a_colour; in float a_size; in float a_shape; in float a_group;
uniform mat4 u_matrix; uniform float u_ratio; uniform vec2 u_fog; uniform vec2 u_lit; uniform float u_alpha;
out vec4 v_colour; flat out float v_shape; out float v_px;
void main() {
  vec4 clip = u_matrix * vec4(a_position, 1.0);
  gl_Position = clip.w > 0.05 ? clip - vec4(0.0, 0.0, 0.0006 * clip.w, 0.0) : vec4(2.0, 2.0, 2.0, 1.0);
  float size = a_size * u_ratio + 2.0;
  gl_PointSize = size;
  v_px = 2.0 / size;
  float fog = 1.0 - smoothstep(u_fog.x, u_fog.y, clip.w) * 0.6;
  float dim = (u_lit.x > -0.5 && a_group > -1.5 && (a_group < u_lit.x || a_group > u_lit.y)) ? 0.3 : 1.0;
  v_colour = vec4(a_colour.rgb, a_colour.a * fog * dim * u_alpha);
  v_shape = a_shape;
}`;

// Shapes on screen: 0 hollow diamond, 1 solid diamond, 2 hollow circle, 3 solid dot, 4 hollow
// diamond with a dot in the middle. Edges are one device pixel wide.
const MARKER_FRAGMENT = `#version 300 es
precision mediump float;
in vec4 v_colour; flat in float v_shape; in float v_px; out vec4 colour;
float hair(float distance) { return clamp(1.1 - abs(distance), 0.0, 1.0); }
void main() {
  vec2 c = gl_PointCoord * 2.0 - 1.0;
  float diamond = (abs(c.x) + abs(c.y) - 0.78) * 0.70710678 / v_px;
  float circle = (length(c) - 0.72) / v_px;
  float a = 0.0;
  if (v_shape < 0.5) a = hair(diamond);
  else if (v_shape < 1.5) a = clamp(0.5 - diamond, 0.0, 1.0);
  else if (v_shape < 2.5) a = hair(circle);
  else if (v_shape < 3.5) a = clamp(0.5 - circle, 0.0, 1.0);
  else a = max(hair(diamond), clamp(0.5 - (length(c) - 0.2) / v_px, 0.0, 1.0));
  a *= v_colour.a;
  if (a < 0.003) discard;
  colour = vec4(v_colour.rgb * a, a);
}`;

function compile(gl, vertex, fragment) {
  const program = gl.createProgram();
  for (const [type, source] of [[gl.VERTEX_SHADER, vertex], [gl.FRAGMENT_SHADER, fragment]]) {
    const shader = gl.createShader(type);
    gl.shaderSource(shader, source);
    gl.compileShader(shader);
    if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS)) throw new Error(gl.getShaderInfoLog(shader) ?? 'shader');
    gl.attachShader(program, shader);
  }
  gl.linkProgram(program);
  if (!gl.getProgramParameter(program, gl.LINK_STATUS)) throw new Error(gl.getProgramInfoLog(program) ?? 'program');
  const uniforms = {};
  const count = gl.getProgramParameter(program, gl.ACTIVE_UNIFORMS);
  for (let index = 0; index < count; index += 1) {
    const name = gl.getActiveUniform(program, index).name;
    uniforms[name] = gl.getUniformLocation(program, name);
  }
  return { program, uniforms };
}

function attribute(gl, program, vao, name, data, size, divisor = 0) {
  const location = gl.getAttribLocation(program, name);
  const buffer = gl.createBuffer();
  gl.bindVertexArray(vao);
  gl.bindBuffer(gl.ARRAY_BUFFER, buffer);
  gl.bufferData(gl.ARRAY_BUFFER, data, gl.DYNAMIC_DRAW);
  if (location >= 0) {
    gl.enableVertexAttribArray(location);
    gl.vertexAttribPointer(location, size, gl.FLOAT, false, 0, 0);
    gl.vertexAttribDivisor(location, divisor);
  }
  return buffer;
}

function upload(gl, buffers, data) {
  for (const [name, array] of Object.entries(data)) {
    gl.bindBuffer(gl.ARRAY_BUFFER, buffers[name]);
    gl.bufferData(gl.ARRAY_BUFFER, array, gl.DYNAMIC_DRAW);
  }
}

/** Where along a polyline a share of its length falls, as a point. */
function along(points, share) {
  const position = clamp01(share) * (points.length - 1);
  const index = Math.max(0, Math.min(points.length - 2, Math.floor(position)));
  const local = position - index;
  const a = points[index];
  const b = points[index + 1];
  return [a[0] + (b[0] - a[0]) * local, a[1] + (b[1] - a[1]) * local, a[2] + (b[2] - a[2]) * local];
}

/**
 * The scene. new Scene(canvas); scene.mode is "webgl2" or "canvas2d".
 * Particles: setParticles([{ key, p, c, s, group, spawn }]). Lines: setLines([{ points, c, w, dash, alphas }]).
 * Orbs: setOrbs([{ p, r, tone, accent, warn, dial: { ticks, verified, held } | null, group }]).
 * Markers: setMarkers([{ p, c, size, shape, group }]). Meshes: setMeshes([{ triangles, c }]).
 * Camera: fly(goal, { cut }), lean ([yaw, pitch] towards the pointer), sway (radians of breathing).
 * frame(now) draws once and says whether something still moves.
 */
export class Scene {
  constructor(canvas, { additive = true } = {}) {
    this.canvas = canvas;
    this.additive = additive;
    this.mode = 'canvas2d';
    this.gl = null;
    this.context = null;
    this.size = { width: 1, height: 1, ratio: 1 };
    this.camera = { yaw: 0, pitch: 0.3, distance: 9, target: [0, 1, 0], fov: 0.75 };
    this.goal = { ...this.camera, target: [...this.camera.target] };
    this.offset = [0, 0];
    this.idle = 0;
    this.drift = 0;
    this.sway = 0;
    this.lean = [0, 0];
    this.leaning = [0, 0];
    this.still = false;
    this.lit = [-1, -1];
    this.keys = [];
    this.index = new Map();
    this.count = 0;
    this.morphStart = 0;
    this.morphDuration = 0;
    this.revealStart = 0;
    this.meshStart = 0;
    this.orbStart = 0;
    this.markerStart = 0;
    this.linesAlpha = 1;
    this.lines = [];
    this.meshes = [];
    this.orbs = [];
    this.markers = [];
    this.sparks = [];
    this.matrix = new Float32Array(16);
    this.inverse = null;
    this.view = { yaw: 0, pitch: 0 };
    this.last = 0;
    this.#allocate(0);
    this.#start();
  }

  #start() {
    let gl = null;
    try {
      gl = this.canvas.getContext('webgl2', { antialias: true, alpha: true, premultipliedAlpha: true, depth: true });
    } catch {
      gl = null;
    }
    if (gl) {
      try {
        this.#setup(gl);
        this.gl = gl;
        this.mode = 'webgl2';
        this.canvas.addEventListener('webglcontextlost', (event) => {
          event.preventDefault();
          this.onLost?.();
        });
        return;
      } catch {
        this.gl = null;
      }
    }
    this.context = this.canvas.getContext('2d');
    this.mode = 'canvas2d';
  }

  #setup(gl) {
    this.points = compile(gl, POINT_VERTEX, POINT_FRAGMENT);
    this.linesProgram = compile(gl, LINE_VERTEX, LINE_FRAGMENT);
    this.meshProgram = compile(gl, MESH_VERTEX, MESH_FRAGMENT);
    this.orbProgram = compile(gl, ORB_VERTEX, ORB_FRAGMENT);
    this.markerProgram = compile(gl, MARKER_VERTEX, MARKER_FRAGMENT);
    this.pointVao = gl.createVertexArray();
    this.sparkVao = gl.createVertexArray();
    this.lineVao = gl.createVertexArray();
    this.meshVao = gl.createVertexArray();
    this.orbVao = gl.createVertexArray();
    this.markerVao = gl.createVertexArray();
    this.pointBuffers = {};
    this.sparkBuffers = {};
    const layout = [['a_from', 3], ['a_to', 3], ['a_fromColour', 4], ['a_toColour', 4], ['a_size', 2], ['a_delay', 1], ['a_group', 1]];
    for (const [name, size] of layout) {
      this.pointBuffers[name] = attribute(gl, this.points.program, this.pointVao, name, new Float32Array(size), size);
      this.sparkBuffers[name] = attribute(gl, this.points.program, this.sparkVao, name, new Float32Array(size), size);
    }
    this.lineBuffers = {};
    for (const [name, size] of [['a_a', 3], ['a_b', 3], ['a_side', 2], ['a_colour', 4], ['a_width', 1], ['a_along', 2], ['a_dash', 1]]) {
      this.lineBuffers[name] = attribute(gl, this.linesProgram.program, this.lineVao, name, new Float32Array(size), size);
    }
    gl.bindVertexArray(this.lineVao);
    this.lineIndex = gl.createBuffer();
    gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, this.lineIndex);
    this.meshBuffers = {};
    for (const [name, size] of [['a_position', 3], ['a_normal', 3], ['a_colour', 4]]) {
      this.meshBuffers[name] = attribute(gl, this.meshProgram.program, this.meshVao, name, new Float32Array(size), size);
    }
    attribute(gl, this.orbProgram.program, this.orbVao, 'a_corner', new Float32Array([-1, -1, 1, -1, -1, 1, 1, 1]), 2);
    this.orbBuffers = {};
    for (const [name, size] of [['a_centre', 3], ['a_radius', 1], ['a_tone', 4], ['a_accent', 4], ['a_warn', 4], ['a_dial', 4], ['a_group', 1]]) {
      this.orbBuffers[name] = attribute(gl, this.orbProgram.program, this.orbVao, name, new Float32Array(size), size, 1);
    }
    this.markerBuffers = {};
    for (const [name, size] of [['a_position', 3], ['a_colour', 4], ['a_size', 1], ['a_shape', 1], ['a_group', 1]]) {
      this.markerBuffers[name] = attribute(gl, this.markerProgram.program, this.markerVao, name, new Float32Array(size), size);
    }
    gl.bindVertexArray(null);
    this.lineIndexCount = 0;
    this.meshCount = 0;
  }

  #allocate(count) {
    this.count = count;
    this.from = new Float32Array(count * 3);
    this.to = new Float32Array(count * 3);
    this.fromColour = new Float32Array(count * 4);
    this.toColour = new Float32Array(count * 4);
    this.sizes = new Float32Array(count * 2);
    this.delays = new Float32Array(count);
    this.groups = new Float32Array(count);
  }

  resize(width, height) {
    const ratio = Math.min(globalThis.devicePixelRatio || 1, MAX_RATIO);
    this.size = { width: Math.max(1, width), height: Math.max(1, height), ratio };
    this.canvas.width = Math.round(this.size.width * ratio);
    this.canvas.height = Math.round(this.size.height * ratio);
  }

  /** Where particle index is at elapsed milliseconds of the current move, written into out. */
  #at(index, elapsed, out) {
    const t = this.morphDuration > 0 ? Math.min(1, Math.max(0, (elapsed - this.delays[index]) / this.morphDuration)) : 1;
    const e = ease(t);
    const base = index * 3;
    const dx = this.to[base] - this.from[base];
    const dy = this.to[base + 1] - this.from[base + 1];
    const dz = this.to[base + 2] - this.from[base + 2];
    out[0] = this.from[base] + dx * e;
    out[1] = this.from[base + 1] + dy * e + Math.sin(e * Math.PI) * 0.08 * Math.hypot(dx, dy, dz);
    out[2] = this.from[base + 2] + dz * e;
    const colour = index * 4;
    for (let channel = 0; channel < 4; channel += 1) out[3 + channel] = this.fromColour[colour + channel] + (this.toColour[colour + channel] - this.fromColour[colour + channel]) * e;
    out[7] = this.sizes[index * 2] + (this.sizes[index * 2 + 1] - this.sizes[index * 2]) * e;
    return out;
  }

  /** A new layout: every particle gets a target; those already on screen fly there from where they are. */
  setParticles(items, { now = performance.now(), cut = false, stagger = 380 } = {}) {
    const elapsed = now - this.morphStart;
    const old = { keys: this.keys, index: this.index, count: this.count };
    const snapshot = new Float32Array(old.count * 8);
    const scratch = new Float32Array(8);
    for (let index = 0; index < old.count; index += 1) snapshot.set(this.#at(index, elapsed, scratch), index * 8);
    this.#allocate(items.length);
    this.keys = items.map((item) => item.key);
    this.index = new Map(this.keys.map((key, index) => [key, index]));
    items.forEach((item, index) => {
      const before = old.index.get(item.key);
      const p = item.p;
      this.to.set(p, index * 3);
      this.toColour.set(item.c, index * 4);
      this.sizes[index * 2 + 1] = item.s;
      this.groups[index] = item.group ?? -1;
      this.from.set(cut ? p : item.spawn ?? p, index * 3);
      this.fromColour.set(cut ? item.c : [item.c[0], item.c[1], item.c[2], 0], index * 4);
      this.sizes[index * 2] = cut ? item.s : 0;
      if (before !== undefined && !cut) {
        const base = before * 8;
        this.from.set(snapshot.subarray(base, base + 3), index * 3);
        this.fromColour.set(snapshot.subarray(base + 3, base + 7), index * 4);
        this.sizes[index * 2] = snapshot[base + 7];
      }
      this.delays[index] = cut ? 0 : (item.order ?? index / Math.max(1, items.length)) * stagger;
    });
    this.morphStart = now;
    this.morphDuration = cut ? 0 : MORPH_MS;
    this.#uploadParticles();
  }

  #uploadParticles() {
    const gl = this.gl;
    if (!gl) return;
    upload(gl, this.pointBuffers, { a_from: this.from, a_to: this.to, a_fromColour: this.fromColour, a_toColour: this.toColour, a_size: this.sizes, a_delay: this.delays, a_group: this.groups });
  }

  /**
   * Lines: [{ points: [[x, y, z]...], c: [r, g, b, a], w (px), dash (dashes along the whole line,
   * 0 for none), alphas (optional, one factor per point, for a line that fades along its length) }].
   */
  setLines(lines, { now = performance.now(), cut = false } = {}) {
    this.lines = lines;
    this.revealStart = cut ? -1e9 : now;
    const gl = this.gl;
    if (!gl) return;
    let segments = 0;
    for (const line of lines) segments += Math.max(0, line.points.length - 1);
    const a = new Float32Array(segments * 12);
    const b = new Float32Array(segments * 12);
    const side = new Float32Array(segments * 8);
    const width = new Float32Array(segments * 4);
    const progress = new Float32Array(segments * 8);
    const dash = new Float32Array(segments * 4);
    const indices = new Uint32Array(segments * 6);
    let segment = 0;
    for (const line of lines) {
      const total = line.points.length - 1;
      for (let step = 0; step < total; step += 1) {
        const start = line.points[step];
        const end = line.points[step + 1];
        for (let corner = 0; corner < 4; corner += 1) {
          const vertex = segment * 4 + corner;
          a.set(start, vertex * 3);
          b.set(end, vertex * 3);
          side[vertex * 2] = corner % 2 ? 1 : -1;
          side[vertex * 2 + 1] = corner < 2 ? 0 : 1;
          width[vertex] = line.w ?? 1;
          progress[vertex * 2] = step / total;
          progress[vertex * 2 + 1] = (step + 1) / total;
          dash[vertex] = line.dash ?? 0;
        }
        const base = segment * 4;
        indices.set([base, base + 1, base + 2, base + 1, base + 3, base + 2], segment * 6);
        segment += 1;
      }
    }
    upload(gl, this.lineBuffers, { a_a: a, a_b: b, a_side: side, a_colour: this.#lineColours(), a_width: width, a_along: progress, a_dash: dash });
    gl.bindVertexArray(this.lineVao);
    gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, this.lineIndex);
    gl.bufferData(gl.ELEMENT_ARRAY_BUFFER, indices, gl.DYNAMIC_DRAW);
    gl.bindVertexArray(null);
    this.lineIndexCount = indices.length;
  }

  // Colours per vertex: the two corners at the start of a segment take the factor of its first
  // point, the two at its end the factor of the next.
  #lineColours() {
    let segments = 0;
    for (const line of this.lines) segments += Math.max(0, line.points.length - 1);
    const colour = new Float32Array(segments * 16);
    let vertex = 0;
    for (const line of this.lines) {
      for (let step = 0; step < line.points.length - 1; step += 1) {
        for (let corner = 0; corner < 4; corner += 1) {
          const factor = line.alphas ? line.alphas[step + (corner < 2 ? 0 : 1)] ?? 1 : 1;
          colour.set([line.c[0], line.c[1], line.c[2], line.c[3] * factor], vertex * 4);
          vertex += 1;
        }
      }
    }
    return colour;
  }

  /** Change only the colour of the lines, for a highlight. */
  recolourLines(colours) {
    colours.forEach((c, index) => { this.lines[index].c = c; });
    const gl = this.gl;
    if (!gl) return;
    gl.bindBuffer(gl.ARRAY_BUFFER, this.lineBuffers.a_colour);
    gl.bufferData(gl.ARRAY_BUFFER, this.#lineColours(), gl.DYNAMIC_DRAW);
  }

  /** Meshes: [{ triangles: [x, y, z, nx, ny, nz, ...], c: [r, g, b, a] }]. */
  setMeshes(meshes, { now = performance.now(), cut = false } = {}) {
    this.meshes = meshes;
    this.meshStart = cut ? -1e9 : now;
    const gl = this.gl;
    if (!gl) return;
    let vertices = 0;
    for (const mesh of meshes) vertices += mesh.triangles.length / 6;
    const position = new Float32Array(vertices * 3);
    const normal = new Float32Array(vertices * 3);
    const colour = new Float32Array(vertices * 4);
    let vertex = 0;
    for (const mesh of meshes) {
      for (let offset = 0; offset < mesh.triangles.length; offset += 6) {
        position.set(mesh.triangles.slice(offset, offset + 3), vertex * 3);
        normal.set(mesh.triangles.slice(offset + 3, offset + 6), vertex * 3);
        colour.set(mesh.c, vertex * 4);
        vertex += 1;
      }
    }
    upload(gl, this.meshBuffers, { a_position: position, a_normal: normal, a_colour: colour });
    this.meshCount = vertices;
  }

  /** Orbs: glass spheres with an optional dial. Colours are [r, g, b, a] from 0 to 1. */
  setOrbs(orbs, { now = performance.now(), cut = false } = {}) {
    this.orbs = orbs;
    this.orbStart = cut ? -1e9 : now;
    const gl = this.gl;
    if (!gl) return;
    const count = orbs.length;
    const data = {
      a_centre: new Float32Array(count * 3), a_radius: new Float32Array(count), a_tone: new Float32Array(count * 4), a_accent: new Float32Array(count * 4),
      a_warn: new Float32Array(count * 4), a_dial: new Float32Array(count * 4), a_group: new Float32Array(count),
    };
    orbs.forEach((orb, index) => {
      data.a_centre.set(orb.p, index * 3);
      data.a_radius[index] = orb.r;
      data.a_tone.set(orb.tone, index * 4);
      data.a_accent.set(orb.accent ?? orb.tone, index * 4);
      data.a_warn.set(orb.warn ?? orb.tone, index * 4);
      data.a_dial.set(orb.dial ? [orb.dial.ticks, orb.dial.verified, orb.dial.held, 1] : [0, 0, 0, 0], index * 4);
      data.a_group[index] = orb.group ?? -1;
    });
    upload(gl, this.orbBuffers, data);
  }

  /** Markers: diamonds and dots of a fixed size on screen. */
  setMarkers(markers, { now = performance.now(), cut = false } = {}) {
    this.markers = markers;
    this.markerStart = cut ? -1e9 : now;
    const gl = this.gl;
    if (!gl) return;
    const count = markers.length;
    const data = { a_position: new Float32Array(count * 3), a_colour: new Float32Array(count * 4), a_size: new Float32Array(count), a_shape: new Float32Array(count), a_group: new Float32Array(count) };
    markers.forEach((marker, index) => {
      data.a_position.set(marker.p, index * 3);
      data.a_colour.set(marker.c, index * 4);
      data.a_size[index] = marker.size ?? 9;
      data.a_shape[index] = SHAPES[marker.shape] ?? 0;
      data.a_group[index] = marker.group ?? -1;
    });
    upload(gl, this.markerBuffers, data);
  }

  /** A short bright pulse that runs along a polyline once, with a tail that fades behind it. */
  spark(points, c, duration = 1400, { size = 5, tail = 0.09 } = {}) {
    const path = Array.isArray(points) ? points.filter((point) => Array.isArray(point) && point.length >= 3 && point.every(Number.isFinite)) : [];
    if (path.length < 2 || !(duration > 0)) return;
    this.sparks.push({ points: path, c, duration, size, tail, start: performance.now() });
  }

  fly(goal, { cut = false } = {}) {
    Object.assign(this.goal, goal, { target: [...(goal.target ?? this.goal.target)] });
    if (cut) this.camera = { ...this.goal, target: [...this.goal.target] };
  }

  #updateCamera(now) {
    const step = Math.min(0.05, Math.max(0, (now - (this.last || now)) / 1000));
    this.last = now;
    this.goal.yaw += this.idle * step;
    const k = 1 - Math.exp(-step * 5);
    let moving = false;
    for (const name of ['yaw', 'pitch', 'distance', 'fov']) {
      const delta = this.goal[name] - this.camera[name];
      if (Math.abs(delta) > 0.0005) moving = true;
      this.camera[name] += delta * (Math.abs(delta) > 0.0005 ? k : 1);
    }
    for (let axis = 0; axis < 3; axis += 1) {
      const delta = this.goal.target[axis] - this.camera.target[axis];
      if (Math.abs(delta) > 0.0005) moving = true;
      this.camera.target[axis] += delta * (Math.abs(delta) > 0.0005 ? k : 1);
    }
    // The lean follows the pointer slowly; the sway breathes on its own. Neither is part of the
    // camera the readout reports, and both are zero when the scene must hold still.
    const lean = this.still ? [0, 0] : this.lean;
    const soft = 1 - Math.exp(-step * 2.5);
    for (let axis = 0; axis < 2; axis += 1) {
      const delta = lean[axis] - this.leaning[axis];
      if (Math.abs(delta) > 0.0002) moving = true;
      this.leaning[axis] += delta * (Math.abs(delta) > 0.0002 ? soft : 1);
    }
    const sway = this.still ? 0 : this.sway;
    this.view = {
      yaw: this.leaning[0] + sway * Math.sin((now / SWAY_PERIOD[0]) * TAU),
      pitch: this.leaning[1] + sway * 0.3 * Math.sin((now / SWAY_PERIOD[1]) * TAU),
    };
    return moving;
  }

  #computeMatrix() {
    const { distance, target, fov } = this.camera;
    const yaw = this.camera.yaw + this.view.yaw;
    const pitch = Math.max(0.02, Math.min(1.56, this.camera.pitch + this.view.pitch));
    const eye = [
      target[0] + distance * Math.cos(pitch) * Math.sin(yaw),
      target[1] + distance * Math.sin(pitch),
      target[2] + distance * Math.cos(pitch) * Math.cos(yaw),
    ];
    const { width, height } = this.size;
    const matrix = multiply(perspective(fov, width / height, 0.1, 200), lookAt(eye, target));
    const dx = (2 * this.offset[0]) / width;
    const dy = (-2 * this.offset[1]) / height;
    for (let column = 0; column < 4; column += 1) {
      matrix[column * 4] += dx * matrix[column * 4 + 3];
      matrix[column * 4 + 1] += dy * matrix[column * 4 + 3];
    }
    this.matrix = matrix;
    this.inverse = invert(matrix);
    this.focal = 1 / Math.tan(fov / 2);
    this.fog = [distance * 0.55, distance * 2.2];
  }

  /** Screen position of a world point: { x, y, depth, visible }. */
  project(point) {
    const m = this.matrix;
    const [x, y, z] = point;
    const w = m[3] * x + m[7] * y + m[11] * z + m[15];
    if (w <= 0.05) return { x: 0, y: 0, depth: w, visible: false };
    const cx = (m[0] * x + m[4] * y + m[8] * z + m[12]) / w;
    const cy = (m[1] * x + m[5] * y + m[9] * z + m[13]) / w;
    return { x: ((cx + 1) / 2) * this.size.width, y: ((1 - cy) / 2) * this.size.height, depth: w, visible: Math.abs(cx) < 1.2 && Math.abs(cy) < 1.2 };
  }

  /** A sphere on screen: its centre and its radius in pixels. */
  projectSphere(centre, radius) {
    const at = this.project(centre);
    const r = at.depth > 0.05 ? ((radius * (this.focal ?? 1)) / at.depth) * (this.size.height / 2) : 0;
    return { ...at, r };
  }

  /** Where a screen point meets the horizontal plane at height y, or null. */
  onPlane(x, y, height = 0) {
    if (!this.inverse) return null;
    const nx = (x / this.size.width) * 2 - 1;
    const ny = 1 - (y / this.size.height) * 2;
    const unproject = (z) => {
      const m = this.inverse;
      const w = m[3] * nx + m[7] * ny + m[11] * z + m[15];
      return [(m[0] * nx + m[4] * ny + m[8] * z + m[12]) / w, (m[1] * nx + m[5] * ny + m[9] * z + m[13]) / w, (m[2] * nx + m[6] * ny + m[10] * z + m[14]) / w];
    };
    const near = unproject(-1);
    const far = unproject(1);
    const dy = far[1] - near[1];
    if (Math.abs(dy) < 1e-6) return null;
    const t = (height - near[1]) / dy;
    if (t < 0) return null;
    return [near[0] + (far[0] - near[0]) * t, height, near[2] + (far[2] - near[2]) * t];
  }

  /** Progress of the current move for a delay, eased, 0 to 1. */
  progress(now, delay = 0) {
    if (!this.morphDuration) return 1;
    return ease(Math.min(1, Math.max(0, (now - this.morphStart - delay) / this.morphDuration)));
  }

  /** Draw once. Returns true while something still moves. */
  frame(now, time = now) {
    const camera = this.#updateCamera(now);
    this.#computeMatrix();
    this.sparks = this.sparks.filter((spark) => spark.points.length >= 2 && now - spark.start < spark.duration);
    const morphing = now - this.morphStart < this.morphDuration + 500;
    const revealing = now - this.revealStart < REVEAL_MS + 400;
    const rising = now - this.meshStart < 700 || now - this.orbStart < FADE_MS + 100 || now - this.markerStart < FADE_MS + 100;
    const reveal = Math.min(1, Math.max(0, (now - this.revealStart - 250) / REVEAL_MS));
    const rise = ease(Math.min(1, Math.max(0, (now - this.meshStart) / 700)));
    const fades = { orbs: ease(clamp01((now - this.orbStart) / FADE_MS)), markers: ease(clamp01((now - this.markerStart - 200) / FADE_MS)) };
    if (this.gl) this.#drawGl(now, time, reveal, rise, fades);
    if (!this.gl && this.context) this.#draw2d(now, time, reveal, rise, fades);
    return camera || morphing || revealing || rising || this.sparks.length > 0 || (!this.still && (this.idle !== 0 || this.drift > 0 || this.sway > 0));
  }

  // The frame time of requestAnimationFrame can be a little earlier than the moment a spark was
  // made, so the share is clamped: a pulse is drawn only between the ends of its own line. Each
  // pulse is a head and a tail of points that shrink and fade behind it.
  #sparkPoints(now) {
    const out = [];
    for (const spark of this.sparks) {
      if (spark.points.length < 2) continue;
      const share = clamp01((now - spark.start) / spark.duration);
      const fade = share < 0.12 ? share / 0.12 : share > 0.85 ? (1 - share) / 0.15 : 1;
      const steps = 9;
      for (let step = 0; step < steps; step += 1) {
        const behind = (step / (steps - 1)) * spark.tail;
        if (share - behind < 0) break;
        const weight = 1 - step / steps;
        out.push({ p: along(spark.points, share - behind), c: [spark.c[0], spark.c[1], spark.c[2], spark.c[3] * fade * weight * weight], s: spark.size * (0.35 + 0.65 * weight) });
      }
    }
    return out;
  }

  #blend(gl, additive) {
    gl.enable(gl.BLEND);
    if (additive) gl.blendFunc(gl.ONE, gl.ONE);
    if (!additive) gl.blendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA);
  }

  #drawGl(now, time, reveal, rise, fades) {
    const gl = this.gl;
    const { ratio, width, height } = this.size;
    gl.viewport(0, 0, this.canvas.width, this.canvas.height);
    gl.clearColor(0, 0, 0, 0);
    gl.clearDepth(1);
    gl.clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT);
    gl.enable(gl.DEPTH_TEST);
    gl.depthFunc(gl.LEQUAL);
    if (this.meshCount) {
      gl.useProgram(this.meshProgram.program);
      const u = this.meshProgram.uniforms;
      gl.uniformMatrix4fv(u.u_matrix, false, this.matrix);
      gl.uniform1f(u.u_rise, (rise - 1) * 0.35);
      gl.uniform2f(u.u_fog, this.fog[0], this.fog[1]);
      gl.uniform1f(u.u_alpha, rise);
      gl.depthMask(true);
      this.#blend(gl, false);
      gl.bindVertexArray(this.meshVao);
      gl.drawArrays(gl.TRIANGLES, 0, this.meshCount);
    }
    gl.depthMask(false);
    if (this.lineIndexCount) {
      gl.useProgram(this.linesProgram.program);
      const u = this.linesProgram.uniforms;
      gl.uniformMatrix4fv(u.u_matrix, false, this.matrix);
      gl.uniform2f(u.u_viewport, this.canvas.width / 2, this.canvas.height / 2);
      gl.uniform1f(u.u_ratio, ratio);
      gl.uniform2f(u.u_fog, this.fog[0], this.fog[1]);
      gl.uniform1f(u.u_reveal, reveal);
      gl.uniform1f(u.u_alpha, this.linesAlpha);
      this.#blend(gl, false);
      gl.bindVertexArray(this.lineVao);
      gl.drawElements(gl.TRIANGLES, this.lineIndexCount, gl.UNSIGNED_INT, 0);
    }
    if (this.orbs.length) {
      gl.useProgram(this.orbProgram.program);
      const u = this.orbProgram.uniforms;
      gl.uniformMatrix4fv(u.u_matrix, false, this.matrix);
      gl.uniform2f(u.u_focal, this.focal / (width / height), this.focal);
      gl.uniform2f(u.u_fog, this.fog[0], this.fog[1]);
      gl.uniform2f(u.u_lit, this.lit[0], this.lit[1]);
      gl.uniform1f(u.u_alpha, fades.orbs);
      gl.uniform1f(u.u_glow, this.additive ? 1 : 0.55);
      this.#blend(gl, false);
      gl.bindVertexArray(this.orbVao);
      gl.drawArraysInstanced(gl.TRIANGLE_STRIP, 0, 4, this.orbs.length);
    }
    if (this.markers.length) {
      gl.useProgram(this.markerProgram.program);
      const u = this.markerProgram.uniforms;
      gl.uniformMatrix4fv(u.u_matrix, false, this.matrix);
      gl.uniform1f(u.u_ratio, ratio);
      gl.uniform2f(u.u_fog, this.fog[0], this.fog[1]);
      gl.uniform2f(u.u_lit, this.lit[0], this.lit[1]);
      gl.uniform1f(u.u_alpha, fades.markers);
      this.#blend(gl, false);
      gl.bindVertexArray(this.markerVao);
      gl.drawArrays(gl.POINTS, 0, this.markers.length);
    }
    gl.useProgram(this.points.program);
    const u = this.points.uniforms;
    gl.uniformMatrix4fv(u.u_matrix, false, this.matrix);
    gl.uniform1f(u.u_elapsed, now - this.morphStart);
    gl.uniform1f(u.u_duration, this.morphDuration);
    gl.uniform1f(u.u_ratio, ratio);
    gl.uniform1f(u.u_time, time);
    gl.uniform1f(u.u_drift, this.drift);
    gl.uniform2f(u.u_fog, this.fog[0], this.fog[1]);
    gl.uniform2f(u.u_lit, this.lit[0], this.lit[1]);
    this.#blend(gl, this.additive);
    if (this.count) {
      gl.bindVertexArray(this.pointVao);
      gl.drawArrays(gl.POINTS, 0, this.count);
    }
    const sparks = this.#sparkPoints(now);
    if (sparks.length) {
      const position = new Float32Array(sparks.flatMap((spark) => spark.p));
      const colour = new Float32Array(sparks.flatMap((spark) => spark.c));
      upload(gl, this.sparkBuffers, {
        a_from: position, a_to: position, a_fromColour: colour, a_toColour: colour,
        a_size: new Float32Array(sparks.flatMap((spark) => [spark.s, spark.s])), a_delay: new Float32Array(sparks.length).fill(-1e9), a_group: new Float32Array(sparks.length).fill(-2),
      });
      gl.uniform1f(u.u_drift, 0);
      gl.bindVertexArray(this.sparkVao);
      gl.drawArrays(gl.POINTS, 0, sparks.length);
    }
    gl.bindVertexArray(null);
    gl.depthMask(true);
  }

  #rgba(c, alpha = 1) {
    return `rgb(${Math.round(c[0] * 255)} ${Math.round(c[1] * 255)} ${Math.round(c[2] * 255)} / ${Math.max(0, Math.min(1, c[3] * alpha)).toFixed(3)})`;
  }

  #fog(depth, strength = 0.8) {
    return 1 - Math.min(1, Math.max(0, (depth - this.fog[0]) / (this.fog[1] - this.fog[0]))) * strength;
  }

  #dim(group) {
    return this.lit[0] > -0.5 && group > -1.5 && (group < this.lit[0] || group > this.lit[1]);
  }

  #draw2d(now, time, reveal, rise, fades) {
    const context = this.context;
    const { width, height, ratio } = this.size;
    context.setTransform(ratio, 0, 0, ratio, 0, 0);
    context.clearRect(0, 0, width, height);
    context.globalCompositeOperation = 'source-over';
    // Meshes, far triangles first.
    const triangles = [];
    const lift = (rise - 1) * 0.35;
    for (const mesh of this.meshes) {
      for (let offset = 0; offset < mesh.triangles.length; offset += 18) {
        const corners = [0, 6, 12].map((step) => this.project([mesh.triangles[offset + step], mesh.triangles[offset + step + 1] + lift, mesh.triangles[offset + step + 2]]));
        if (corners.some((corner) => corner.depth <= 0.05)) continue;
        const normal = mesh.triangles.slice(offset + 3, offset + 6);
        const light = 0.55 + 0.45 * Math.max(0, normal[0] * -0.33 + normal[1] * 0.85 + normal[2] * 0.38);
        triangles.push({ corners, depth: (corners[0].depth + corners[1].depth + corners[2].depth) / 3, c: mesh.c, light });
      }
    }
    triangles.sort((left, right) => right.depth - left.depth);
    for (const triangle of triangles) {
      const [a, b, c] = triangle.corners;
      context.fillStyle = this.#rgba([triangle.c[0] * triangle.light, triangle.c[1] * triangle.light, triangle.c[2] * triangle.light, triangle.c[3]], rise * this.#fog(triangle.depth, 0.7));
      context.beginPath();
      context.moveTo(a.x, a.y);
      context.lineTo(b.x, b.y);
      context.lineTo(c.x, c.y);
      context.closePath();
      context.fill();
    }
    this.#lines2d(context, reveal);
    this.#orbs2d(context, fades.orbs);
    this.#markers2d(context, fades.markers);
    context.globalCompositeOperation = this.additive ? 'lighter' : 'source-over';
    const elapsed = now - this.morphStart;
    const scratch = new Float32Array(8);
    const drift = this.drift;
    for (let index = 0; index < this.count; index += 1) {
      const value = this.#at(index, elapsed, scratch);
      if (value[6] <= 0.004 || value[7] <= 0) continue;
      if (drift) {
        value[0] += drift * Math.sin(time * 0.0004 + index * 1.7);
        value[1] += drift * Math.sin(time * 0.00033 + index * 2.3);
        value[2] += drift * Math.cos(time * 0.00037 + index * 0.9);
      }
      const point = this.project(value);
      if (point.depth <= 0.05) continue;
      const dim = this.#dim(this.groups[index]) ? 0.22 : 1;
      const size = Math.max(1, (value[7] * REFERENCE) / point.depth);
      context.fillStyle = this.#rgba([value[3], value[4], value[5], value[6]], this.#fog(point.depth) * dim);
      context.fillRect(point.x - size / 2, point.y - size / 2, size, size);
    }
    for (const spark of this.#sparkPoints(now)) {
      const point = this.project(spark.p);
      if (point.depth <= 0.05) continue;
      context.fillStyle = this.#rgba(spark.c);
      context.beginPath();
      context.arc(point.x, point.y, Math.max(0.75, spark.s / 2), 0, TAU);
      context.fill();
    }
    context.globalCompositeOperation = 'source-over';
  }

  // A line with a factor per point is drawn segment by segment, so it can fade along its length.
  #lines2d(context, reveal) {
    if (reveal <= 0) return;
    for (const line of this.lines) {
      const shown = Math.max(1, Math.floor((line.points.length - 1) * reveal));
      const projected = line.points.slice(0, shown + 1).map((point) => this.project(point));
      const depth = projected[Math.floor(projected.length / 2)].depth;
      context.lineWidth = Math.max(1 / this.size.ratio, line.w ?? 1);
      context.setLineDash(line.dash ? [5, 4] : []);
      if (line.alphas) {
        for (let step = 0; step < projected.length - 1; step += 1) {
          const a = projected[step];
          const b = projected[step + 1];
          if (a.depth <= 0.05 || b.depth <= 0.05) continue;
          const factor = ((line.alphas[step] ?? 1) + (line.alphas[step + 1] ?? 1)) / 2;
          context.strokeStyle = this.#rgba(line.c, this.linesAlpha * factor * this.#fog(a.depth));
          context.beginPath();
          context.moveTo(a.x, a.y);
          context.lineTo(b.x, b.y);
          context.stroke();
        }
        continue;
      }
      context.strokeStyle = this.#rgba(line.c, this.linesAlpha * this.#fog(depth));
      context.beginPath();
      // A part behind the camera breaks the line instead of folding it over the screen.
      let open = false;
      for (const point of projected) {
        if (point.depth <= 0.05) {
          open = false;
          continue;
        }
        if (open) context.lineTo(point.x, point.y);
        if (!open) context.moveTo(point.x, point.y);
        open = true;
      }
      context.stroke();
    }
    context.setLineDash([]);
  }

  // The same glass as the shader: halo, body, sheen, edge, then the dial.
  #orbs2d(context, fade) {
    if (fade <= 0) return;
    const glow = this.additive ? 1 : 0.55;
    for (const orb of this.orbs) {
      const at = this.projectSphere(orb.p, orb.r);
      if (at.depth <= 0.05 || at.r < 0.5) continue;
      const alpha = fade * this.#fog(at.depth, 0.7) * (this.#dim(orb.group ?? -1) ? 0.32 : 1);
      const { x, y, r } = at;
      const tone = orb.tone;
      const accent = orb.accent ?? tone;
      const mix = (a, b, t) => [a[0] + (b[0] - a[0]) * t, a[1] + (b[1] - a[1]) * t, a[2] + (b[2] - a[2]) * t, a[3]];
      const glass = mix(accent, tone, 0.35);
      const halo = context.createRadialGradient(x, y, r, x, y, r * EXTENT);
      halo.addColorStop(0, this.#rgba(tone, 0.3 * glow * alpha));
      halo.addColorStop(0.5, this.#rgba(tone, 0.07 * glow * alpha));
      halo.addColorStop(1, this.#rgba(tone, 0));
      context.fillStyle = halo;
      context.beginPath();
      context.arc(x, y, r * EXTENT, 0, TAU);
      context.arc(x, y, r, 0, TAU, true);
      context.fill();
      const body = context.createRadialGradient(x, y, 0, x, y, r);
      const tint = this.additive ? 1 : 0.5;
      body.addColorStop(0, this.#rgba(glass, 0.045 * alpha * tint));
      body.addColorStop(0.7, this.#rgba(glass, 0.1 * alpha * tint));
      body.addColorStop(0.94, this.#rgba(glass, 0.24 * alpha * tint));
      body.addColorStop(1, this.#rgba(glass, 0.5 * alpha * tint));
      context.fillStyle = body;
      context.beginPath();
      context.arc(x, y, r, 0, TAU);
      context.fill();
      context.lineWidth = 1;
      context.strokeStyle = this.#rgba(mix(tone, accent, 0.6), 0.9 * alpha);
      context.stroke();
      if (!orb.dial) continue;
      const count = Math.max(1, orb.dial.ticks);
      const verified = orb.dial.verified / count;
      const held = orb.dial.held / count;
      const top = -Math.PI / 2;
      context.strokeStyle = this.#rgba(accent, 0.3 * alpha);
      context.beginPath();
      context.arc(x, y, r * 1.13, 0, TAU);
      context.stroke();
      context.lineWidth = 2;
      if (verified > 0) {
        context.strokeStyle = this.#rgba(orb.accent ?? tone, alpha);
        context.beginPath();
        context.arc(x, y, r * 1.13, top, top + verified * TAU);
        context.stroke();
      }
      if (held > 0) {
        context.strokeStyle = this.#rgba(orb.warn ?? tone, alpha);
        context.beginPath();
        context.arc(x, y, r * 1.13, top + verified * TAU, top + (verified + held) * TAU);
        context.stroke();
      }
      context.lineWidth = 1;
      for (let index = 0; index < orb.dial.ticks; index += 1) {
        const angle = top + (index / count) * TAU;
        const colour = index < orb.dial.verified ? accent : index < orb.dial.verified + orb.dial.held ? orb.warn ?? tone : [accent[0], accent[1], accent[2], accent[3] * 0.38];
        context.strokeStyle = this.#rgba(colour, alpha);
        context.beginPath();
        context.moveTo(x + Math.cos(angle) * r * 1.2, y + Math.sin(angle) * r * 1.2);
        context.lineTo(x + Math.cos(angle) * r * 1.31, y + Math.sin(angle) * r * 1.31);
        context.stroke();
      }
      const pointer = top + verified * TAU;
      context.lineWidth = 1.5;
      context.strokeStyle = this.#rgba(orb.accent ?? tone, alpha);
      context.beginPath();
      context.moveTo(x + Math.cos(pointer) * r * 1.04, y + Math.sin(pointer) * r * 1.04);
      context.lineTo(x + Math.cos(pointer) * r * 1.38, y + Math.sin(pointer) * r * 1.38);
      context.stroke();
    }
    context.lineWidth = 1;
  }

  #markers2d(context, fade) {
    if (fade <= 0) return;
    context.lineWidth = 1;
    for (const marker of this.markers) {
      const at = this.project(marker.p);
      if (at.depth <= 0.05) continue;
      const alpha = fade * this.#fog(at.depth, 0.6) * (this.#dim(marker.group ?? -1) ? 0.3 : 1);
      const half = ((marker.size ?? 9) / 2) * 0.78;
      const shape = marker.shape ?? 'diamond';
      context.beginPath();
      if (shape.startsWith('diamond')) {
        context.moveTo(at.x, at.y - half);
        context.lineTo(at.x + half, at.y);
        context.lineTo(at.x, at.y + half);
        context.lineTo(at.x - half, at.y);
        context.closePath();
      }
      if (!shape.startsWith('diamond')) context.arc(at.x, at.y, half * 0.92, 0, TAU);
      const solid = shape === 'diamond-solid' || shape === 'dot';
      context.fillStyle = this.#rgba(marker.c, alpha);
      context.strokeStyle = this.#rgba(marker.c, alpha);
      if (solid) context.fill();
      if (!solid) context.stroke();
      if (shape === 'diamond-dot') {
        context.beginPath();
        context.arc(at.x, at.y, Math.max(1, half * 0.25), 0, TAU);
        context.fill();
      }
    }
  }
}

/** A colour from CSS as [r, g, b, a] in 0 to 1, whatever notation the token uses. */
const swatch = typeof document !== 'undefined' ? document.createElement('canvas').getContext('2d', { willReadFrequently: true }) : null;
const known = new Map();
export function rgba(css, alpha = 1) {
  const key = css.trim();
  if (!known.has(key) && swatch) {
    swatch.canvas.width = 1;
    swatch.canvas.height = 1;
    swatch.clearRect(0, 0, 1, 1);
    swatch.fillStyle = '#000';
    swatch.fillStyle = key || '#888';
    swatch.fillRect(0, 0, 1, 1);
    const [r, g, b, a] = swatch.getImageData(0, 0, 1, 1).data;
    known.set(key, [r / 255, g / 255, b / 255, a / 255]);
  }
  const value = known.get(key) ?? [0.6, 0.6, 0.6, 1];
  return [value[0], value[1], value[2], value[3] * alpha];
}
