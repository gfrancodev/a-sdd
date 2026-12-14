// <asdd-orbit-field>: the floor of a project drawn as light. Each demand is an orb whose dots
// are its tasks, coloured by state and sized by how many there are; a ring of ticks around it
// fills with the share done, with a longer tick every 10%; thin rays inside the ring are its
// open tasks and coloured markers on the ring are what waits on a person. Thin arcs carry the
// order of the demands from one orb to the next.
//
// The canvas is a picture only (role img, with a label). The orbs themselves are buttons in an
// ordered list laid over the picture, so every demand is reachable with the keyboard and read
// by a screen reader with its figures. Motion is gentle, stops under reduced motion, pauses
// when the tab is hidden or the field is off screen, and never reads layout inside a frame.

import { h } from '../core/dom.js';

const TICKS = 50;
const MAX_RATIO = 2;
const FRAME_MS = 33;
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

/** Where each orb sits, as a share of the field, and how large it is in pixels. */
export function placeOrbs(nodes, width, height) {
  const narrow = width < NARROW;
  const count = nodes.length;
  const largest = Math.max(1, ...nodes.map((node) => node.tasks.total));
  const base = narrow ? 30 : Math.max(34, Math.min(84, Math.min(width, height) * 0.14));
  return nodes.map((node, index) => {
    const step = count === 1 ? 0.5 : index / (count - 1);
    const wave = Math.sin(index * 2.2 + 0.9);
    // Labels sit to the right of every orb, so the orbs keep to the left two thirds.
    const x = narrow ? 0.2 + 0.06 * wave : 0.09 + 0.54 * step;
    const y = narrow ? (index + 0.5) / count : 0.48 + 0.22 * wave;
    const radius = base * (0.5 + 0.5 * Math.sqrt(node.tasks.total / largest));
    return { x, y, radius, side: 'right' };
  });
}

/** The dots of one orb: a point in a unit ball and the tone of the task it stands for. */
function particles(node) {
  const random = seeded(node.id);
  const { total, done = 0, failed = 0, blocked = 0 } = node.tasks;
  const count = Math.max(60, Math.min(380, 48 + total * 12));
  const tones = [];
  const share = (value) => (total ? value / total : 0);
  for (let index = 0; index < count; index += 1) {
    const position = index / count;
    const tone = position < share(done) ? 'positive'
      : position < share(done + failed) ? 'negative'
        : position < share(done + failed + blocked) ? 'hold' : 'core';
    const theta = random() * Math.PI * 2;
    const cosine = random() * 2 - 1;
    const depth = Math.cbrt(random());
    const ring = Math.sqrt(1 - cosine * cosine);
    tones.push({ x: ring * Math.cos(theta) * depth, y: cosine * depth, z: ring * Math.sin(theta) * depth, tone, size: 0.8 + random() * 1.4 });
  }
  return { dots: tones, spin: random() * Math.PI * 2, rays: Array.from({ length: Math.min(36, node.open ?? 0) }, () => ({ angle: random() * Math.PI * 2, reach: 0.25 + random() * 0.7 })) };
}

const COLOURS = ['--orb-core', '--orb-rim', '--orb-fill', '--arc', '--signal', '--accent-glow', '--positive', '--negative', '--hold', '--attention', '--line-strong'];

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

    // Range rings: the floor reads as one instrument, not a blank page.
    context.strokeStyle = colour.arc;
    context.lineWidth = 1;
    context.globalAlpha = 0.9;
    context.setLineDash([1, 4]);
    for (const reach of [0.16, 0.3, 0.44]) {
      context.beginPath();
      context.ellipse(width * 0.38, height * 0.5, width * reach, height * reach * 1.3, 0, 0, Math.PI * 2);
      context.stroke();
    }
    context.setLineDash([]);
    context.globalAlpha = 1;

    // Arcs between demands in order, each with a mote of light running along it.
    context.lineWidth = 1;
    for (let index = 0; index < points.length - 1; index += 1) {
      const from = points[index];
      const to = points[index + 1];
      const bend = (index % 2 ? 1 : -1) * 0.22;
      const control = { x: (from.x + to.x) / 2 - (to.y - from.y) * bend, y: (from.y + to.y) / 2 + (to.x - from.x) * bend };
      context.strokeStyle = colour.arc;
      context.beginPath();
      context.moveTo(from.x, from.y);
      context.quadraticCurveTo(control.x, control.y, to.x, to.y);
      context.stroke();
      if (!still) {
        const along = ((clock / 7000) + index * 0.37) % 1;
        const inverse = 1 - along;
        const x = inverse * inverse * from.x + 2 * inverse * along * control.x + along * along * to.x;
        const y = inverse * inverse * from.y + 2 * inverse * along * control.y + along * along * to.y;
        context.fillStyle = colour['accent-glow'];
        context.beginPath();
        context.arc(x, y, 4, 0, Math.PI * 2);
        context.fill();
        context.fillStyle = colour.signal;
        context.beginPath();
        context.arc(x, y, 1.4, 0, Math.PI * 2);
        context.fill();
      }
    }

    this.#nodes.forEach((node, index) => this.#orb(context, node, this.#shapes[index], points[index], clock, index));
  }

  #orb(context, node, shape, point, clock, index) {
    const colour = this.#colours;
    const { x, y, r } = point;
    const ring = r * 1.42;
    const selected = node.id === this.#selected;

    // Halo
    const halo = context.createRadialGradient(x, y, r * 0.4, x, y, r * 2.6);
    halo.addColorStop(0, colour['accent-glow']);
    halo.addColorStop(1, 'transparent');
    context.globalAlpha = selected ? 0.9 : 0.5;
    context.fillStyle = halo;
    context.beginPath();
    context.arc(x, y, r * 2.6, 0, Math.PI * 2);
    context.fill();
    context.globalAlpha = 1;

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

    // The glass of the orb.
    const glass = context.createRadialGradient(x - r * 0.3, y - r * 0.35, r * 0.05, x, y, r);
    glass.addColorStop(0, colour['accent-glow']);
    glass.addColorStop(0.55, colour['orb-fill']);
    glass.addColorStop(1, colour['orb-fill']);
    context.fillStyle = glass;
    context.beginPath();
    context.arc(x, y, r, 0, Math.PI * 2);
    context.fill();
    context.strokeStyle = colour['orb-rim'];
    context.lineWidth = selected ? 1.6 : 1;
    context.stroke();

    // Dots: the tasks, turning slowly.
    const spin = shape.spin + clock * 0.00016 * (index % 2 ? 1 : -1);
    const cosine = Math.cos(spin);
    const sine = Math.sin(spin);
    const tones = { core: colour['orb-core'], positive: colour.positive, negative: colour.negative, hold: colour.hold };
    for (const dot of shape.dots) {
      const depth = dot.x * sine + dot.z * cosine;
      const px = x + (dot.x * cosine - dot.z * sine) * r * 0.9;
      const py = y + dot.y * r * 0.9;
      context.globalAlpha = 0.35 + 0.65 * ((depth + 1) / 2);
      context.fillStyle = tones[dot.tone];
      const size = dot.size * (0.8 + 0.35 * (depth + 1) / 2);
      context.fillRect(px - size / 2, py - size / 2, size, size);
    }
    context.globalAlpha = 1;

    if (selected) {
      context.strokeStyle = colour.signal;
      context.lineWidth = 1;
      context.setLineDash([2, 4]);
      context.beginPath();
      context.arc(x, y, ring + 22, 0, Math.PI * 2);
      context.stroke();
      context.setLineDash([]);
    }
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
