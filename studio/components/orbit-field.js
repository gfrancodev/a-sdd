// <asdd-orbit-field>: the floor of a project drawn as light. Each demand is a sphere of dots that
// are its tasks, coloured by state and sized by how many there are, turning slowly on its
// vertical axis: dots on the far side are smaller and dimmer, the rim catches the light and a
// soft shadow lies on the floor under it. A ring of ticks around it fills with the share done,
// with a longer tick every 10%; thin rays inside the ring are its open tasks and coloured
// markers on the ring are what waits on a person. Arcs carry the order of the demands from one
// orb to the next, thinner and dimmer where they pass behind. The chosen orb wears a tilted
// orbit ring in perspective.
//
// The canvas is a picture only (role img, with a label). The orbs themselves are buttons in an
// ordered list laid over the picture, so every demand is reachable with the keyboard and read
// by a screen reader with its figures. Motion is gentle, stops under reduced motion, pauses
// when the tab is hidden or the field is off screen, and never reads layout inside a frame.

import { h } from '../core/dom.js';

const TICKS = 50;
const MAX_RATIO = 2;
const FRAME_MS = 15;
// The camera looks a little down on the floor: the tilt of every sphere and orbit ring.
const TILT = 0.32;
const PERSPECTIVE = 0.2;
const NARROW = 640;

function seeded(text) {
  let state = 0;
  for (const char of String(text)) state = (Math.imul(state, 31) + char.charCodeAt(0)) >>> 0;
  return () => {
    state = (state + 0x6d2b79f5) >>> 0;
    let value = state;
    value = Math.imul(value ^ (value >>> 15), value | 1);
    value ^= value + Math.imul(value ^ (value >>> 7), value | 61);
    return ((value ^ (value >>> 14)) >>> 0) / 4294967296;
  };
}

const LABEL_ROOM = 232;

/** Where each orb sits, as a share of the field, and how large it is in pixels. */
export function placeOrbs(nodes, width, height) {
  const narrow = width < NARROW;
  const count = nodes.length;
  const largest = Math.max(1, ...nodes.map((node) => node.tasks.total));
  const base = narrow ? 30 : Math.max(32, Math.min(84, Math.min(width, height) * (width < 900 ? 0.11 : 0.14)));
  // Labels sit to the right of every orb, so the last orb keeps room for a whole label (about
  // 14rem) and its own ring; the others spread over what is left.
  const reach = Math.max(0.3, Math.min(0.63, (width - LABEL_ROOM - base * 1.42 - 24) / Math.max(width, 1)));
  return nodes.map((node, index) => {
    const step = count === 1 ? 0.5 : index / (count - 1);
    const wave = Math.sin(index * 2.2 + 0.9);
    const x = narrow ? 0.2 + 0.06 * wave : 0.09 + (reach - 0.09) * step;
    const y = narrow ? (index + 0.5) / count : 0.48 + 0.27 * wave;
    const radius = base * (0.5 + 0.5 * Math.sqrt(node.tasks.total / largest));
    return { x, y, radius, side: 'right' };
  });
}

/** The dots of one orb: most on the shell of a unit sphere, a few inside, each with the tone of the task it stands for. */
function particles(node) {
  const random = seeded(node.id);
  const { total, done = 0, failed = 0, blocked = 0 } = node.tasks;
  const count = Math.max(90, Math.min(420, 60 + total * 12));
  const dots = [];
  const share = (value) => (total ? value / total : 0);
  for (let index = 0; index < count; index += 1) {
    const position = index / count;
    const tone = position < share(done) ? 'positive'
      : position < share(done + failed) ? 'negative'
        : position < share(done + failed + blocked) ? 'hold' : 'core';
    const theta = random() * Math.PI * 2;
    const cosine = random() * 2 - 1;
    const depth = random() < 0.78 ? 0.9 + random() * 0.1 : Math.cbrt(random()) * 0.85;
    const ring = Math.sqrt(1 - cosine * cosine);
    dots.push({ x: ring * Math.cos(theta) * depth, y: cosine * depth, z: ring * Math.sin(theta) * depth, tone, size: 0.7 + random() * 1.2 });
  }
  return { dots, spin: random() * Math.PI * 2, rays: Array.from({ length: Math.min(36, node.open ?? 0) }, () => ({ angle: random() * Math.PI * 2, reach: 0.25 + random() * 0.7 })) };
}

/** A dot of a sphere turned by spin around the vertical axis and seen from a camera tilted by TILT: where it lands and how near it is, from -1 (far) to 1 (near). */
function project(dot, spin) {
  const cosine = Math.cos(spin);
  const sine = Math.sin(spin);
  const x = dot.x * cosine - dot.z * sine;
  const z = dot.x * sine + dot.z * cosine;
  const y = dot.y * Math.cos(TILT) - z * Math.sin(TILT);
  const near = dot.y * Math.sin(TILT) + z * Math.cos(TILT);
  const scale = 1 / (1 - near * PERSPECTIVE);
  return { x: x * scale, y: y * scale, near, scale };
}

const COLOURS = ['--orb-core', '--orb-rim', '--orb-fill', '--orb-shadow', '--arc', '--signal', '--accent-glow', '--positive', '--negative', '--hold', '--attention', '--line-strong'];

class OrbitField extends HTMLElement {
  #nodes = [];
  #selected = '';
  #canvas = null;
  #list = null;
  #shapes = [];
  #places = [];
  #colours = {};
  #size = { width: 0, height: 0, ratio: 1 };
  #frame = 0;
  #last = 0;
  #visible = true;
  #observers = [];
  #reduce = matchMedia('(prefers-reduced-motion: reduce)');
  #onSelect = null;

  configure({ nodes, selected, onSelect, label }) {
    this.#nodes = nodes;
    this.#selected = selected ?? '';
    this.#onSelect = onSelect;
    this.#shapes = nodes.map(particles);
    this.#canvas = h('canvas', { class: 'orbit-canvas', role: 'img', 'aria-label': label });
    this.#list = h('ol', { class: 'orbit-marks', 'aria-label': 'Demands on the floor, in order' }, nodes.map((node, index) => h('li', null,
      h('button', {
        class: 'orbit-mark', type: 'button', id: `orb-${node.id}`, 'aria-pressed': String(node.id === this.#selected),
        data: { id: node.id, tone: node.tone, index },
        on: { click: () => this.#choose(node.id), keydown: (event) => this.#key(event, index) },
      },
      h('span', { class: 'orbit-id' }, node.id),
      h('span', { class: 'orbit-title' }, node.title),
      h('span', { class: 'orbit-stats' }, node.stats.map((item) => h('span', { class: 'orbit-stat' }, h('span', { class: 'orbit-stat-label' }, item.label), h('span', { class: 'orbit-stat-value', data: { tone: item.tone } }, item.value))))))));
    this.style.setProperty('--orbs', String(Math.max(1, nodes.length)));
    this.replaceChildren(this.#canvas, this.#list);
  }

  connectedCallback() {
    const resize = new ResizeObserver(([entry]) => this.#resize(entry.contentRect));
    resize.observe(this);
    const sight = new IntersectionObserver(([entry]) => {
      this.#visible = entry.isIntersecting;
      this.#schedule();
    });
    sight.observe(this);
    const theme = new MutationObserver(() => this.#readColours());
    theme.observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
    const scheme = matchMedia('(prefers-color-scheme: dark)');
    const onScheme = () => this.#readColours();
    const onVisibility = () => this.#schedule();
    const onMotion = () => this.#schedule();
    scheme.addEventListener('change', onScheme);
    this.#reduce.addEventListener('change', onMotion);
    document.addEventListener('visibilitychange', onVisibility);
    this.#canvas?.addEventListener('click', (event) => this.#pick(event));
    this.#observers = [
      () => resize.disconnect(), () => sight.disconnect(), () => theme.disconnect(),
      () => scheme.removeEventListener('change', onScheme), () => this.#reduce.removeEventListener('change', onMotion),
      () => document.removeEventListener('visibilitychange', onVisibility),
    ];
    this.#readColours();
  }

  disconnectedCallback() {
    cancelAnimationFrame(this.#frame);
    this.#frame = 0;
    for (const stop of this.#observers) stop();
    this.#observers = [];
  }

  #readColours() {
    // The theme switch changes the media of a style sheet; read once it has applied.
    requestAnimationFrame(() => {
      const style = getComputedStyle(this);
      this.#colours = Object.fromEntries(COLOURS.map((name) => [name.slice(2), style.getPropertyValue(name).trim() || '#888']));
      this.#draw(performance.now());
    });
  }

  #resize({ width, height }) {
    const ratio = Math.min(devicePixelRatio || 1, MAX_RATIO);
    this.#size = { width, height, ratio };
    this.#canvas.width = Math.round(width * ratio);
    this.#canvas.height = Math.round(height * ratio);
    this.#places = placeOrbs(this.#nodes, width, height);
    for (const button of this.#list.querySelectorAll('.orbit-mark')) {
      const place = this.#places[Number(button.dataset.index)];
      button.style.setProperty('--x', `${(place.x * 100).toFixed(3)}%`);
      button.style.setProperty('--y', `${(place.y * 100).toFixed(3)}%`);
      button.style.setProperty('--r', `${place.radius.toFixed(1)}px`);
      button.dataset.side = place.side;
    }
    this.#draw(performance.now());
    this.#schedule();
  }

  #schedule() {
    const moving = this.#visible && document.visibilityState === 'visible' && !this.#reduce.matches && this.isConnected;
    if (moving && !this.#frame) this.#frame = requestAnimationFrame((time) => this.#tick(time));
    if (!moving && this.#frame) {
      cancelAnimationFrame(this.#frame);
      this.#frame = 0;
    }
  }

  #tick(time) {
    this.#frame = 0;
    if (time - this.#last >= FRAME_MS) {
      this.#last = time;
      this.#draw(time);
    }
    this.#schedule();
  }

  #choose(id) {
    this.#onSelect?.(id);
  }

  #key(event, index) {
    const moves = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 };
    if (!(event.key in moves)) return;
    event.preventDefault();
    const buttons = [...this.#list.querySelectorAll('.orbit-mark')];
    buttons[(index + moves[event.key] + buttons.length) % buttons.length]?.focus();
  }

  #pick(event) {
    const box = this.#canvas.getBoundingClientRect();
    const x = event.clientX - box.left;
    const y = event.clientY - box.top;
    const hit = this.#places.findIndex((place) => Math.hypot(place.x * box.width - x, place.y * box.height - y) <= place.radius * 1.5);
    if (hit >= 0) this.#choose(this.#nodes[hit].id);
  }

  #draw(time) {
    const context = this.#canvas?.getContext('2d');
    const { width, height, ratio } = this.#size;
    if (!context || !width || !this.#colours.signal) return;
    const still = this.#reduce.matches;
    const clock = still ? 0 : time;
    const colour = this.#colours;
    context.setTransform(ratio, 0, 0, ratio, 0, 0);
    context.clearRect(0, 0, width, height);
    const points = this.#places.map((place) => ({ x: place.x * width, y: place.y * height, r: place.radius }));

    // Range rings, a floor seen from above at the same tilt as the orbs.
    context.strokeStyle = colour.arc;
    context.lineWidth = 1;
    context.globalAlpha = 0.9;
    context.setLineDash([1, 4]);
    for (const reach of [0.16, 0.3, 0.44]) {
      context.beginPath();
      context.ellipse(width * 0.38, height * 0.52, width * reach, height * reach * 1.1, 0, 0, Math.PI * 2);
      context.stroke();
    }
    context.setLineDash([]);
    context.globalAlpha = 1;

    // Shadows on the floor first, so nothing lies under them.
    points.forEach((point) => this.#shadow(context, point));
    points.forEach((point, index) => this.#arc(context, point, points[index + 1], index, clock, still));
    this.#nodes.forEach((node, index) => this.#orb(context, node, this.#shapes[index], points[index], clock, index));
  }

  // What the orb leaves on the floor under it: a shadow on a light floor, a pool of reflected
  // light on a dark one (the theme decides with --orb-shadow).
  #shadow(context, { x, y, r }) {
    const below = y + r * 1.42 + 12;
    context.save();
    context.translate(x, below);
    context.scale(1, 0.18);
    const shade = context.createRadialGradient(0, 0, 0, 0, 0, r * 0.95);
    shade.addColorStop(0, this.#colours['orb-shadow']);
    shade.addColorStop(1, 'transparent');
    context.fillStyle = shade;
    context.beginPath();
    context.arc(0, 0, r * 0.95, 0, Math.PI * 2);
    context.fill();
    context.restore();
  }

  // An arc from one demand to the next. It rises towards the viewer or sinks behind the floor,
  // one arc in two, and is drawn in short pieces whose width and light follow that depth. A
  // mote of light runs along it.
  #arc(context, from, to, index, clock, still) {
    if (!to) return;
    const colour = this.#colours;
    const bend = (index % 2 ? 1 : -1) * 0.22;
    const side = index % 2 ? 1 : -1;
    const control = { x: (from.x + to.x) / 2 - (to.y - from.y) * bend, y: (from.y + to.y) / 2 + (to.x - from.x) * bend };
    const at = (along) => {
      const inverse = 1 - along;
      return {
        x: inverse * inverse * from.x + 2 * inverse * along * control.x + along * along * to.x,
        y: inverse * inverse * from.y + 2 * inverse * along * control.y + along * along * to.y,
        near: Math.sin(Math.PI * along) * side,
      };
    };
    const pieces = 28;
    context.strokeStyle = colour.arc;
    for (let piece = 0; piece < pieces; piece += 1) {
      const start = at(piece / pieces);
      const end = at((piece + 1) / pieces);
      const light = (start.near + 1) / 2;
      context.globalAlpha = 0.35 + 0.65 * light;
      context.lineWidth = 0.5 + 1.1 * light;
      context.beginPath();
      context.moveTo(start.x, start.y);
      context.lineTo(end.x, end.y);
      context.stroke();
    }
    context.globalAlpha = 1;
    if (still) return;
    const mote = at(((clock / 7000) + index * 0.37) % 1);
    const size = 0.75 + 0.5 * ((mote.near + 1) / 2);
    context.fillStyle = colour['accent-glow'];
    context.beginPath();
    context.arc(mote.x, mote.y, 4 * size, 0, Math.PI * 2);
    context.fill();
    context.fillStyle = colour.signal;
    context.beginPath();
    context.arc(mote.x, mote.y, 1.4 * size, 0, Math.PI * 2);
    context.fill();
  }

  #orb(context, node, shape, point, clock, index) {
    const colour = this.#colours;
    const { x, y, r } = point;
    const ring = r * 1.42;
    const selected = node.id === this.#selected;
    const spin = shape.spin + clock * 0.00016 * (index % 2 ? 1 : -1);
    const dots = shape.dots.map((dot) => ({ dot, at: project(dot, spin) }));

    // Halo
    const halo = context.createRadialGradient(x, y, r * 0.4, x, y, r * 2.4);
    halo.addColorStop(0, colour['accent-glow']);
    halo.addColorStop(1, 'transparent');
    context.globalAlpha = selected ? 0.85 : 0.45;
    context.fillStyle = halo;
    context.beginPath();
    context.arc(x, y, r * 2.4, 0, Math.PI * 2);
    context.fill();
    context.globalAlpha = 1;

    if (selected) this.#orbit(context, x, y, ring, clock, 'back');

    // Rays: one per open task, inside the ring.
    context.strokeStyle = colour.signal;
    context.lineWidth = 0.6;
    context.globalAlpha = 0.5;
    context.beginPath();
    for (const ray of shape.rays) {
      const angle = ray.angle + (clock ? Math.sin(clock / 2400 + ray.angle) * 0.03 : 0);
      context.moveTo(x + Math.cos(angle) * r * 1.02, y + Math.sin(angle) * r * 1.02);
      context.lineTo(x + Math.cos(angle) * (r + (ring - r) * ray.reach), y + Math.sin(angle) * (r + (ring - r) * ray.reach));
    }
    context.stroke();
    context.globalAlpha = 1;

    // Tick ring, a longer tick every 10%.
    context.strokeStyle = colour['line-strong'];
    context.lineWidth = 1;
    context.beginPath();
    for (let tick = 0; tick < TICKS; tick += 1) {
      const angle = -Math.PI / 2 + (tick / TICKS) * Math.PI * 2;
      const outer = ring + (tick % 5 === 0 ? 6 : 3);
      context.moveTo(x + Math.cos(angle) * ring, y + Math.sin(angle) * ring);
      context.lineTo(x + Math.cos(angle) * outer, y + Math.sin(angle) * outer);
    }
    context.stroke();

    // Progress arc: the share of tasks done.
    const share = node.tasks.total ? node.tasks.done / node.tasks.total : 0;
    if (share > 0) {
      context.strokeStyle = share >= 1 ? colour.positive : colour.signal;
      context.lineWidth = 2;
      context.beginPath();
      context.arc(x, y, ring - 3, -Math.PI / 2, -Math.PI / 2 + share * Math.PI * 2);
      context.stroke();
    }

    // Markers: what waits on a person, on the ring, each in its tone.
    node.markers.forEach((marker, order) => {
      const angle = -Math.PI / 4 + order * 0.55;
      const end = ring + 14;
      context.strokeStyle = colour[marker.tone] ?? colour.signal;
      context.fillStyle = colour[marker.tone] ?? colour.signal;
      context.lineWidth = 1;
      context.beginPath();
      context.moveTo(x + Math.cos(angle) * r, y + Math.sin(angle) * r);
      context.lineTo(x + Math.cos(angle) * end, y + Math.sin(angle) * end);
      context.stroke();
      context.beginPath();
      context.arc(x + Math.cos(angle) * (end + 3.5), y + Math.sin(angle) * (end + 3.5), 3.5, 0, Math.PI * 2);
      context.stroke();
      context.beginPath();
      context.arc(x + Math.cos(angle) * (end + 3.5), y + Math.sin(angle) * (end + 3.5), 1.4, 0, Math.PI * 2);
      context.fill();
    });

    // The far half of the sphere, seen through it: small and dim.
    this.#dots(context, dots, x, y, r, (near) => near < 0);

    // The body: a faint inner glow, lit from the upper left.
    const body = context.createRadialGradient(x - r * 0.25, y - r * 0.3, r * 0.05, x, y, r);
    body.addColorStop(0, colour['accent-glow']);
    body.addColorStop(0.6, colour['orb-fill']);
    body.addColorStop(1, colour['orb-fill']);
    context.fillStyle = body;
    context.beginPath();
    context.arc(x, y, r, 0, Math.PI * 2);
    context.fill();

    // The near half, larger and brighter.
    this.#dots(context, dots, x, y, r, (near) => near >= 0);

    // Fresnel: the rim of a sphere catches more light than its face.
    const rim = context.createRadialGradient(x, y, r * 0.68, x, y, r * 1.02);
    rim.addColorStop(0, 'transparent');
    rim.addColorStop(0.82, colour['orb-fill']);
    rim.addColorStop(0.96, colour['orb-rim']);
    rim.addColorStop(1, 'transparent');
    context.fillStyle = rim;
    context.beginPath();
    context.arc(x, y, r * 1.02, 0, Math.PI * 2);
    context.fill();
    context.strokeStyle = colour['orb-rim'];
    context.lineWidth = selected ? 1.4 : 0.8;
    context.beginPath();
    context.arc(x, y, r, 0, Math.PI * 2);
    context.stroke();

    // A soft highlight where the light meets the glass.
    const shine = context.createRadialGradient(x - r * 0.42, y - r * 0.48, 0, x - r * 0.42, y - r * 0.48, r * 0.42);
    shine.addColorStop(0, colour['orb-core']);
    shine.addColorStop(1, 'transparent');
    context.globalAlpha = 0.16;
    context.fillStyle = shine;
    context.beginPath();
    context.arc(x - r * 0.42, y - r * 0.48, r * 0.42, 0, Math.PI * 2);
    context.fill();
    context.globalAlpha = 1;

    if (selected) this.#orbit(context, x, y, ring, clock, 'front');
  }

  #dots(context, dots, x, y, r, side) {
    const colour = this.#colours;
    const tones = { core: colour['orb-core'], positive: colour.positive, negative: colour.negative, hold: colour.hold };
    for (const { dot, at } of dots) {
      if (!side(at.near)) continue;
      const light = (at.near + 1) / 2;
      context.globalAlpha = at.near < 0 ? 0.1 + 0.4 * light : 0.5 + 0.5 * light;
      context.fillStyle = tones[dot.tone];
      const size = dot.size * (0.55 + 0.75 * light) * at.scale;
      context.fillRect(x + at.x * r * 0.94 - size / 2, y + at.y * r * 0.94 - size / 2, size, size);
    }
    context.globalAlpha = 1;
  }

  // The orbit ring of the chosen orb: an ellipse tilted in perspective, its far half drawn
  // before the sphere and dim, its near half after it and bright, with one satellite on it.
  #orbit(context, x, y, ring, clock, half) {
    const colour = this.#colours;
    const radiusX = ring * 1.12;
    const radiusY = ring * 0.26;
    const turn = -0.2;
    const far = half === 'back';
    context.strokeStyle = colour.signal;
    context.lineWidth = far ? 0.8 : 1.3;
    context.globalAlpha = far ? 0.35 : 0.9;
    context.beginPath();
    context.ellipse(x, y, radiusX, radiusY, turn, far ? Math.PI : 0, far ? Math.PI * 2 : Math.PI);
    context.stroke();
    const angle = (clock / 5200) % (Math.PI * 2);
    const behind = angle > Math.PI;
    if (behind === far) {
      const px = x + radiusX * Math.cos(angle) * Math.cos(turn) - radiusY * Math.sin(angle) * Math.sin(turn);
      const py = y + radiusX * Math.cos(angle) * Math.sin(turn) + radiusY * Math.sin(angle) * Math.cos(turn);
      context.fillStyle = colour.signal;
      context.beginPath();
      context.arc(px, py, far ? 1.8 : 2.8, 0, Math.PI * 2);
      context.fill();
    }
    context.globalAlpha = 1;
  }
}

if (!customElements.get('asdd-orbit-field')) customElements.define('asdd-orbit-field', OrbitField);

/**
 * nodes: [{ id, title, tone, tasks: { total, done, failed, blocked }, open, markers: [{ tone }],
 * stats: [{ label, value, tone }] }]. onSelect receives the id of the orb chosen.
 */
export function orbitField({ nodes, selected, onSelect, label }) {
  const element = document.createElement('asdd-orbit-field');
  element.configure({ nodes, selected, onSelect, label });
  return element;
}
