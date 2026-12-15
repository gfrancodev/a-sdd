// scene3d: the one 3D engine of the stage. No dependency. It draws three kinds of things in one
// perspective space: particles (round, soft, sized by depth), lines (screen-space ribbons that can
// run a dash and draw themselves from their start) and simple meshes (boxes, discs, rings) lit by
// one light. Particles keep their identity: a new layout gives every particle a target and the
// move happens on the GPU, staggered and eased, so one record flies from one picture to the next.
//
// WebGL2 is asked for and used when it is there. When it is not, or the context cannot be made,
// or it is lost, the same scene draws through a Canvas 2D projection: the same matrices, painter
// order for meshes, squares for particles. The mode is reported, never assumed.

const MAX_RATIO = 2;
const MORPH_MS = 900;
const REVEAL_MS = 800;
const REFERENCE = 6;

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
export function ring(centre, inner, outer, y, segments = 96, from = 0, to = Math.PI * 2) {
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
    const a0 = (index / segments) * Math.PI * 2;
    const a1 = ((index + 1) / segments) * Math.PI * 2;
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
out vec4 v_colour;
float ease(float t) { return t < 0.5 ? 4.0 * t * t * t : 1.0 - pow(-2.0 * t + 2.0, 3.0) / 2.0; }
void main() {
  float t = u_duration > 0.0 ? clamp((u_elapsed - a_delay) / u_duration, 0.0, 1.0) : 1.0;
  float e = ease(t);
  vec3 p = mix(a_from, a_to, e);
  p.y += sin(e * 3.14159) * 0.08 * length(a_to - a_from);
  float seed = float(gl_VertexID);
  p += u_drift * vec3(sin(u_time * 0.0004 + seed * 1.7), sin(u_time * 0.00033 + seed * 2.3), cos(u_time * 0.00037 + seed * 0.9));
  vec4 clip = u_matrix * vec4(p, 1.0);
  gl_Position = clip;
  float size = mix(a_size.x, a_size.y, e) * ${REFERENCE.toFixed(1)} / max(clip.w, 0.05);
  vec4 colour = mix(a_fromColour, a_toColour, e);
  float alpha = size < 1.0 ? colour.a * max(size, 0.0) : colour.a;
  float fog = 1.0 - smoothstep(u_fog.x, u_fog.y, clip.w) * 0.8;
  float dim = (u_lit.x > -0.5 && a_group > -1.5 && (a_group < u_lit.x || a_group > u_lit.y)) ? 0.22 : 1.0;
  gl_PointSize = max(1.0, size) * u_ratio;
  v_colour = vec4(colour.rgb, alpha * fog * dim);
}`;

const POINT_FRAGMENT = `#version 300 es
precision mediump float;
in vec4 v_colour; out vec4 colour;
void main() {
  vec2 c = gl_PointCoord * 2.0 - 1.0;
  float d = dot(c, c);
  if (d > 1.0) discard;
  float a = v_colour.a * (smoothstep(1.0, 0.3, d) * 0.85 + exp(-d * 3.0) * 0.3);
  colour = vec4(v_colour.rgb * a, a);
}`;

const LINE_VERTEX = `#version 300 es
in vec3 a_a; in vec3 a_b; in vec2 a_side; in vec4 a_colour; in float a_width; in vec2 a_along; in float a_dash;
uniform mat4 u_matrix; uniform vec2 u_viewport; uniform float u_ratio; uniform vec2 u_fog;
out vec4 v_colour; out float v_along; out float v_dash; out float v_edge;
void main() {
  vec4 ca = u_matrix * vec4(a_a, 1.0);
  vec4 cb = u_matrix * vec4(a_b, 1.0);
  vec2 sa = ca.xy / max(ca.w, 0.01) * u_viewport;
  vec2 sb = cb.xy / max(cb.w, 0.01) * u_viewport;
  vec2 dir = sb - sa;
  dir = length(dir) > 0.0001 ? normalize(dir) : vec2(1.0, 0.0);
  vec2 normal = vec2(-dir.y, dir.x);
  vec4 clip = a_side.y < 0.5 ? ca : cb;
  float width = max(a_width, 1.2) + 1.0;
  gl_Position = clip + vec4(normal * a_side.x * width * u_ratio / u_viewport * clip.w, 0.0, 0.0);
  float fog = 1.0 - smoothstep(u_fog.x, u_fog.y, clip.w) * 0.8;
  v_colour = vec4(a_colour.rgb, a_colour.a * fog * min(1.0, a_width / 1.2));
  v_along = mix(a_along.x, a_along.y, a_side.y);
  v_dash = a_dash;
  v_edge = a_side.x * width / max(a_width, 1.2);
}`;

const LINE_FRAGMENT = `#version 300 es
precision mediump float;
in vec4 v_colour; in float v_along; in float v_dash; in float v_edge;
uniform float u_reveal; uniform float u_time; uniform float u_alpha;
out vec4 colour;
void main() {
  if (v_along > u_reveal) discard;
  if (v_dash > 0.0 && fract(v_along * v_dash - u_time * 0.0009) > 0.58) discard;
  float a = v_colour.a * u_alpha * (1.0 - smoothstep(0.55, 1.0, abs(v_edge)));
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

function attribute(gl, program, vao, name, data, size) {
  const location = gl.getAttribLocation(program, name);
  const buffer = gl.createBuffer();
  gl.bindVertexArray(vao);
  gl.bindBuffer(gl.ARRAY_BUFFER, buffer);
  gl.bufferData(gl.ARRAY_BUFFER, data, gl.DYNAMIC_DRAW);
  if (location >= 0) {
    gl.enableVertexAttribArray(location);
    gl.vertexAttribPointer(location, size, gl.FLOAT, false, 0, 0);
  }
  return buffer;
}

/**
 * The scene. createScene(canvas) returns it; scene.mode is "webgl2" or "canvas2d".
 * Particles: setParticles([{ key, p, c, s, group, spawn }]). Lines: setLines([{ points, c, w, dash }]).
 * Meshes: setMeshes([{ triangles, c }]). Camera: fly(goal, { cut }). frame(now) draws once and
 * says whether something still moves.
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
    this.still = false;
    this.lit = [-1, -1];
    this.keys = [];
    this.index = new Map();
    this.count = 0;
    this.morphStart = 0;
    this.morphDuration = 0;
    this.revealStart = 0;
    this.meshStart = 0;
    this.linesAlpha = 1;
    this.lines = [];
    this.meshes = [];
    this.sparks = [];
    this.matrix = new Float32Array(16);
    this.inverse = null;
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
    this.pointVao = gl.createVertexArray();
    this.sparkVao = gl.createVertexArray();
    this.lineVao = gl.createVertexArray();
    this.meshVao = gl.createVertexArray();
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
    const data = { a_from: this.from, a_to: this.to, a_fromColour: this.fromColour, a_toColour: this.toColour, a_size: this.sizes, a_delay: this.delays, a_group: this.groups };
    for (const [name, array] of Object.entries(data)) {
      gl.bindBuffer(gl.ARRAY_BUFFER, this.pointBuffers[name]);
      gl.bufferData(gl.ARRAY_BUFFER, array, gl.DYNAMIC_DRAW);
    }
  }

  /** Lines: [{ points: [[x, y, z]...], c: [r, g, b, a], w (px), dash (dashes along the whole line, 0 for none) }]. */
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
    const colour = new Float32Array(segments * 16);
    const width = new Float32Array(segments * 4);
    const along = new Float32Array(segments * 8);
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
          colour.set(line.c, vertex * 4);
          width[vertex] = line.w ?? 1;
          along[vertex * 2] = step / total;
          along[vertex * 2 + 1] = (step + 1) / total;
          dash[vertex] = line.dash ?? 0;
        }
        const base = segment * 4;
        indices.set([base, base + 1, base + 2, base + 1, base + 3, base + 2], segment * 6);
        segment += 1;
      }
    }
    const data = { a_a: a, a_b: b, a_side: side, a_colour: colour, a_width: width, a_along: along, a_dash: dash };
    for (const [name, array] of Object.entries(data)) {
      gl.bindBuffer(gl.ARRAY_BUFFER, this.lineBuffers[name]);
      gl.bufferData(gl.ARRAY_BUFFER, array, gl.DYNAMIC_DRAW);
    }
    gl.bindVertexArray(this.lineVao);
    gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, this.lineIndex);
    gl.bufferData(gl.ELEMENT_ARRAY_BUFFER, indices, gl.DYNAMIC_DRAW);
    gl.bindVertexArray(null);
    this.lineIndexCount = indices.length;
  }

  /** Change only the colour of the lines, for a highlight. */
  recolourLines(colours) {
    colours.forEach((c, index) => { this.lines[index].c = c; });
    const gl = this.gl;
    if (!gl) return;
    let segments = 0;
    for (const line of this.lines) segments += Math.max(0, line.points.length - 1);
    const colour = new Float32Array(segments * 16);
    let vertex = 0;
    for (const line of this.lines) {
      for (let step = 0; step < line.points.length - 1; step += 1) {
        for (let corner = 0; corner < 4; corner += 1) colour.set(line.c, (vertex++) * 4);
      }
    }
    gl.bindBuffer(gl.ARRAY_BUFFER, this.lineBuffers.a_colour);
    gl.bufferData(gl.ARRAY_BUFFER, colour, gl.DYNAMIC_DRAW);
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
    for (const [name, array] of Object.entries({ a_position: position, a_normal: normal, a_colour: colour })) {
      gl.bindBuffer(gl.ARRAY_BUFFER, this.meshBuffers[name]);
      gl.bufferData(gl.ARRAY_BUFFER, array, gl.DYNAMIC_DRAW);
    }
    this.meshCount = vertices;
  }

  /** A bright point that runs along a polyline once. */
  spark(points, c, duration = 1400) {
    const path = Array.isArray(points) ? points.filter((point) => Array.isArray(point) && point.length >= 3 && point.every(Number.isFinite)) : [];
    if (path.length < 2 || !(duration > 0)) return;
    this.sparks.push({ points: path, c, duration, start: performance.now() });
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
    return moving;
  }

  #computeMatrix() {
    const { yaw, pitch, distance, target, fov } = this.camera;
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
    const rising = now - this.meshStart < 700;
    const reveal = Math.min(1, Math.max(0, (now - this.revealStart - 250) / REVEAL_MS));
    const rise = ease(Math.min(1, Math.max(0, (now - this.meshStart) / 700)));
    if (this.gl) this.#drawGl(now, time, reveal, rise);
    if (!this.gl && this.context) this.#draw2d(now, time, reveal, rise);
    return camera || morphing || revealing || rising || this.sparks.length > 0 || (!this.still && (this.idle !== 0 || this.drift > 0 || this.lines.some((line) => line.dash)));
  }

  // The frame time of requestAnimationFrame can be a little earlier than the moment a spark was
  // made, so the share is clamped: a spark is drawn only between the ends of its own line.
  #sparkPoints(now) {
    return this.sparks.filter((spark) => spark.points.length >= 2).map((spark) => {
      const share = Math.min(1, Math.max(0, (now - spark.start) / spark.duration));
      const position = share * (spark.points.length - 1);
      const index = Math.max(0, Math.min(spark.points.length - 2, Math.floor(position)));
      const local = position - index;
      const a = spark.points[index];
      const b = spark.points[index + 1];
      return { p: [a[0] + (b[0] - a[0]) * local, a[1] + (b[1] - a[1]) * local, a[2] + (b[2] - a[2]) * local], c: [...spark.c.slice(0, 3), spark.c[3] * (1 - share * 0.5)] };
    });
  }

  #blend(gl, additive) {
    gl.enable(gl.BLEND);
    if (additive) gl.blendFunc(gl.ONE, gl.ONE);
    if (!additive) gl.blendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA);
  }

  #drawGl(now, time, reveal, rise) {
    const gl = this.gl;
    const { ratio } = this.size;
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
      gl.uniform1f(u.u_time, time);
      gl.uniform1f(u.u_alpha, this.linesAlpha);
      this.#blend(gl, this.additive);
      gl.bindVertexArray(this.lineVao);
      gl.drawElements(gl.TRIANGLES, this.lineIndexCount, gl.UNSIGNED_INT, 0);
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
      const data = {
        a_from: position, a_to: position, a_fromColour: colour, a_toColour: colour,
        a_size: new Float32Array(sparks.flatMap(() => [7, 7])), a_delay: new Float32Array(sparks.length).fill(-1e9), a_group: new Float32Array(sparks.length).fill(-2),
      };
      for (const [name, array] of Object.entries(data)) {
        gl.bindBuffer(gl.ARRAY_BUFFER, this.sparkBuffers[name]);
        gl.bufferData(gl.ARRAY_BUFFER, array, gl.DYNAMIC_DRAW);
      }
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

  #fog(depth) {
    return 1 - Math.min(1, Math.max(0, (depth - this.fog[0]) / (this.fog[1] - this.fog[0]))) * 0.8;
  }

  #draw2d(now, time, reveal, rise) {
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
      context.fillStyle = this.#rgba([triangle.c[0] * triangle.light, triangle.c[1] * triangle.light, triangle.c[2] * triangle.light, triangle.c[3]], rise * this.#fog(triangle.depth));
      context.beginPath();
      context.moveTo(a.x, a.y);
      context.lineTo(b.x, b.y);
      context.lineTo(c.x, c.y);
      context.closePath();
      context.fill();
    }
    context.globalCompositeOperation = this.additive ? 'lighter' : 'source-over';
    for (const line of this.lines) {
      if (reveal <= 0) continue;
      const shown = Math.max(1, Math.floor((line.points.length - 1) * reveal));
      const projected = line.points.slice(0, shown + 1).map((point) => this.project(point));
      const depth = projected[Math.floor(projected.length / 2)].depth;
      context.strokeStyle = this.#rgba(line.c, this.linesAlpha * this.#fog(depth));
      context.lineWidth = Math.max(0.75, line.w ?? 1);
      context.setLineDash(line.dash ? [6, 5] : []);
      context.lineDashOffset = line.dash ? -(time / 40) % 11 : 0;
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
      const group = this.groups[index];
      const dim = this.lit[0] > -0.5 && group > -1.5 && (group < this.lit[0] || group > this.lit[1]) ? 0.22 : 1;
      const size = Math.max(1, (value[7] * REFERENCE) / point.depth);
      context.fillStyle = this.#rgba([value[3], value[4], value[5], value[6]], this.#fog(point.depth) * dim);
      context.fillRect(point.x - size / 2, point.y - size / 2, size, size);
    }
    for (const spark of this.#sparkPoints(now)) {
      const point = this.project(spark.p);
      if (point.depth <= 0.05) continue;
      context.fillStyle = this.#rgba(spark.c);
      context.beginPath();
      context.arc(point.x, point.y, 3.5, 0, Math.PI * 2);
      context.fill();
    }
    context.globalCompositeOperation = 'source-over';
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
