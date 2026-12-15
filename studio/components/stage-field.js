// <asdd-stage-field>: the 3D stage of the overview. It owns one scene (scene3d.js), lays the
// model out as one of the five pictures (pictures.js) and keeps the same particles when the
// picture changes, so records fly to their new places while the camera moves to the new framing.
// Labels and cards are DOM, projected from 3D anchors every frame: crisp text that hides behind
// the camera, outside the free part of the stage or where it would cover another label or a
// sphere. A card tries the places around what it names, keeps the one it had while it still fits,
// and is tied to it by a short leader line drawn in an SVG layer over the scene.
//
// The stage is one tab stop (role application). Arrow keys move to the nearest anchor in that
// direction and turn the camera towards it, Home goes to the first, Enter opens, Escape steps out
// of a demand, plus and minus zoom. A live region says what is focused; the overview renders the
// words of the picture as a list of links beside it. Drag turns, a pinch or Ctrl and the wheel
// zoom, a double click resets, the pointer leans the camera a little. Under reduced motion nothing
// turns, leans, sways or pulses on its own and every change is a cut. Pulses run along the links
// on their own clock and whenever a live event reaches a demand. The element survives renders of
// the overview: it is moved, not rebuilt.

import { h, s } from '../core/dom.js';
import { onEvents } from '../core/events.js';
import { Scene, rgba } from './scene3d.js';
import { LAYOUTS } from './pictures.js';

const PALETTE = {
  core: '--orb-core', positive: '--positive', signal: '--signal', attention: '--attention', hold: '--hold', negative: '--negative',
  grid: '--stage-grid', rim: '--orb-rim', flow: '--flow', waiting: '--flow-waiting', blocking: '--flow-blocking', failed: '--flow-failed',
  disc: '--stage-solid', 'disc-high': '--stage-solid-high',
  'area-demand': '--area-demand', 'area-controls': '--area-controls', 'area-memory': '--area-memory',
};
const IDLE = { cloud: 0, graph: 0, bipartite: 0, rings: 0, brain: 0.04 };
const SWAY = { cloud: 0.035, graph: 0.025, bipartite: 0.02, rings: 0.03, brain: 0 };
const DRIFT = { cloud: 0.008, graph: 0, bipartite: 0.006, rings: 0, brain: 0.004 };
const LEAN = [0.06, 0.03];
const PRIORITY = { centre: -1, cause: 0, demand: 1, sector: 1.2, source: 2, view: 3, port: 4, lobe: 5 };
const PULSE_TONE = { blocking: 'blocking', failed: 'failed', waiting: 'waiting' };
const ORBIT = [-45, -135, 45, 135, -90, 90, 0, 180];
const REACH = [18, 52, 96];
const FLAT = { pitch: 1.5, fov: 0.42 };
const EVENT_AXONS = [
  [/fail/, ['evidence', 'gates'], 'blocking'],
  [/^evidence\.|verif/, ['tasks', 'evidence'], 'signal'],
  [/^gate\./, ['evidence', 'gates'], 'signal'],
  [/^task\./, ['specifications', 'tasks'], 'signal'],
  [/^decision\./, ['decisions', 'specifications'], 'attention'],
  [/^debug\./, ['debugging', 'network'], 'signal'],
  [/^delivery\./, ['gates', 'delivery'], 'signal'],
];

const overlap = (a, b, gap = 0) => Math.max(0, Math.min(a.x + a.width + gap, b.x + b.width + gap) - Math.max(a.x, b.x)) * Math.max(0, Math.min(a.y + a.height + gap, b.y + b.height + gap) - Math.max(a.y, b.y));
const within = (box, bounds) => box.x >= bounds.left && box.y >= bounds.top && box.x + box.width <= bounds.right && box.y + box.height <= bounds.bottom;
const intoDisc = (box, disc) => {
  const x = Math.max(box.x, Math.min(disc.x, box.x + box.width));
  const y = Math.max(box.y, Math.min(disc.y, box.y + box.height));
  return Math.max(0, disc.r - Math.hypot(x - disc.x, y - disc.y));
};
const radians = (degrees) => (degrees * Math.PI) / 180;
// Whether a segment passes through an ellipse: the point of the segment closest to its centre, in
// the space where the ellipse is a unit circle, lies inside it.
const crosses = ([from, to], ellipse) => {
  const ax = (from.x - ellipse.x) / ellipse.rx;
  const ay = (from.y - ellipse.y) / ellipse.ry;
  const bx = (to.x - ellipse.x) / ellipse.rx;
  const by = (to.y - ellipse.y) / ellipse.ry;
  const dx = bx - ax;
  const dy = by - ay;
  const t = Math.max(0, Math.min(1, -(ax * dx + ay * dy) / (dx * dx + dy * dy || 1)));
  return (ax + dx * t) ** 2 + (ay + dy * t) ** 2 < 1;
};
// Whether a segment runs across a box, sampled every few pixels.
const cuts = ([from, to], box) => {
  const steps = Math.max(2, Math.ceil(Math.hypot(to.x - from.x, to.y - from.y) / 4));
  for (let step = 1; step < steps; step += 1) {
    const x = from.x + ((to.x - from.x) * step) / steps;
    const y = from.y + ((to.y - from.y) * step) / steps;
    if (x > box.x && x < box.x + box.width && y > box.y && y < box.y + box.height) return true;
  }
  return false;
};
// Whether a box touches an ellipse: in the space where the ellipse is a unit circle, the point of
// the box closest to its centre lies inside it.
const touches = (box, ellipse) => {
  const x = Math.max((box.x - ellipse.x) / ellipse.rx, Math.min(0, (box.x + box.width - ellipse.x) / ellipse.rx));
  const y = Math.max((box.y - ellipse.y) / ellipse.ry, Math.min(0, (box.y + box.height - ellipse.y) / ellipse.ry));
  return x * x + y * y < 1;
};

class StageField extends HTMLElement {
  #scene = null;
  #canvas = null;
  #viewport = null;
  #labels = null;
  #leaders = null;
  #card = null;
  #ring = null;
  #live = null;
  #layout = null;
  #model = null;
  #options = { picture: 'cloud', held: false };
  #nodes = new Map();
  #paths = new Map();
  #sizes = new Map();
  #targets = new Map();
  #choices = new Map();
  #written = new Map();
  #handlers = {};
  #palette = null;
  #hover = '';
  #focus = '';
  #frame = 0;
  #visible = true;
  #observers = [];
  #reduce = matchMedia('(prefers-reduced-motion: reduce)');
  #drag = null;
  #home = null;
  #flat = false;
  #zoom = 1;
  #reading = '';
  #frameError = false;
  #pulses = [];
  #signature = '';
  #free = { left: 0, right: 0, top: 0, bottom: 0 };
  #meta = [];
  #corner = null;

  #built = false;
  #deferred = null;
  #words = [];
  #sized = '';
  #paletteKey = '';

  // A custom element made by createElement may not have children or attributes when its
  // constructor ends, so the stage builds itself on first use.
  #build() {
    if (this.#built) return;
    this.#built = true;
    this.#canvas = h('canvas', { class: 'scene-canvas', 'aria-hidden': 'true' });
    this.#scene = new Scene(this.#canvas);
    this.#scene.onLost = () => this.#fallback();
    this.#leaders = s('svg', { class: 'scene-leaders', 'aria-hidden': 'true', focusable: 'false' });
    this.#labels = h('div', { class: 'scene-labels', 'aria-hidden': 'true', on: { click: (event) => this.#labelClick(event) } });
    this.#card = h('div', { class: 'scene-card', 'aria-hidden': 'true', hidden: true });
    this.#ring = h('div', { class: 'scene-ring', 'aria-hidden': 'true', hidden: true });
    this.#live = h('p', { class: 'sr-only', 'aria-live': 'polite' });
    this.#viewport = h('div', {
      class: 'scene-viewport', id: 'stage-surface', tabindex: '0', role: 'application', 'aria-roledescription': '3D map',
      'aria-describedby': 'stage-keys',
      on: {
        keydown: (event) => this.#key(event), focus: () => this.#focusIn(), blur: () => this.#focusOut(),
        pointerdown: (event) => this.#press(event), pointermove: (event) => this.#move(event), pointerup: (event) => this.#release(event),
        pointerleave: () => this.#leave(), dblclick: () => this.reset(), wheel: (event) => this.#wheel(event),
      },
    }, this.#canvas);
    this.append(this.#viewport, this.#leaders, this.#labels, this.#ring, this.#card, this.#live,
      h('p', { class: 'sr-only', id: 'stage-keys' }, 'Arrow keys move between the things on the map, Enter opens one, Escape leaves a demand, plus and minus zoom. Keys 1 to 5 change the picture. The same things follow as a list of links.'));
    this.dataset.renderer = this.#scene.mode;
    document.fonts?.ready?.then(() => this.#measure());
  }

  /** Handlers: onDrill(demand), onOpen(view, params), onEscape(), onCamera(reading). */
  configure(handlers, label) {
    this.#build();
    this.#handlers = handlers;
    this.#viewport.setAttribute('aria-label', label);
  }

  connectedCallback() {
    this.#build();
    if (this.#observers.length) return;
    const resize = new ResizeObserver(() => this.#resize());
    resize.observe(this.#viewport);
    const sight = new IntersectionObserver(([entry]) => {
      this.#visible = entry.isIntersecting;
      this.#schedule();
    });
    sight.observe(this);
    const theme = new MutationObserver(() => this.#retheme());
    theme.observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
    const scheme = matchMedia('(prefers-color-scheme: dark)');
    const onScheme = () => this.#retheme();
    const onVisibility = () => this.#schedule();
    const onMotion = () => this.#apply({ cut: true });
    scheme.addEventListener('change', onScheme);
    this.#reduce.addEventListener('change', onMotion);
    document.addEventListener('visibilitychange', onVisibility);
    const stop = onEvents((kind, payload) => { if (kind === 'event') this.#pulse(payload); });
    this.#observers = [
      () => resize.disconnect(), () => sight.disconnect(), () => theme.disconnect(), stop,
      () => scheme.removeEventListener('change', onScheme), () => this.#reduce.removeEventListener('change', onMotion),
      () => document.removeEventListener('visibilitychange', onVisibility),
    ];
    const before = this.#paletteKey;
    this.#resize();
    this.#readPalette();
    // A stage laid out while it was away from the page read no colours, or old ones: lay it out again.
    if (this.#model && (this.#deferred || before !== this.#paletteKey)) this.#apply(this.#deferred ?? {});
  }

  disconnectedCallback() {
    cancelAnimationFrame(this.#frame);
    this.#frame = 0;
    for (const stop of this.#observers) stop();
    this.#observers = [];
  }

  get renderer() {
    return this.#scene?.mode ?? '';
  }

  get flat() {
    return this.#flat;
  }

  /** Two short lines on what the picture holds, for the corner of the stage. */
  get meta() {
    return this.#meta;
  }

  /** Lay the model out as a picture. Returns the words of the picture for its list. */
  show(model, options) {
    const before = this.#options;
    const changed = !this.#layout || before.picture !== options.picture || this.#model?.scope !== model.scope;
    this.#model = model;
    this.#options = { ...options };
    this.#apply({ changed: changed || Boolean(this.#deferred?.changed), cut: !this.#layout });
    return this.#words;
  }

  // Colours and reserves come from CSS, which a stage away from the page does not have. The last
  // reading stays until the stage is back; without one, the layout waits for it.
  #readPalette() {
    if (!this.isConnected) return Boolean(this.#palette);
    const style = getComputedStyle(this);
    const colours = Object.fromEntries(Object.entries(PALETTE).map(([name, variable]) => [name, style.getPropertyValue(variable).trim()]));
    this.#scene.additive = style.getPropertyValue('--field-blend').trim() !== 'source-over';
    for (const side of ['left', 'right', 'top', 'bottom']) this.#free[side] = Number.parseFloat(style.getPropertyValue(`--reserve-${side}`)) || 0;
    this.#palette = (tone, alpha = 1) => rgba(colours[tone] || colours.core || '#ccc', alpha);
    this.#paletteKey = `${Object.values(colours).join()}|${this.#scene.additive}|${Object.values(this.#free).join()}`;
    return true;
  }

  #retheme() {
    requestAnimationFrame(() => this.#apply({}));
  }

  #apply({ changed = false, cut = false }) {
    if (!this.#model) return;
    const picture = this.#options.picture;
    if (!this.#readPalette()) {
      this.#deferred = { changed: changed || Boolean(this.#deferred?.changed), cut: cut || Boolean(this.#deferred?.cut) };
      const words = LAYOUTS[picture](this.#model, { palette: () => [0, 0, 0, 0], held: this.#options.held });
      this.#words = words.words;
      this.#meta = words.meta ?? [];
      return;
    }
    this.#deferred = null;
    const reduce = this.#reduce.matches;
    const layout = LAYOUTS[picture](this.#model, { palette: this.#palette, held: this.#options.held });
    this.#words = layout.words;
    this.#meta = layout.meta ?? [];
    const now = performance.now();
    const items = [];
    const next = new Map();
    for (const item of layout.particles) {
      const p = item.p ?? this.#targets.get(item.key)?.p ?? [((item.key.length * 37) % 9) - 4.5, -1.6, ((item.key.length * 53) % 7) - 3.5];
      const placed = { ...item, p };
      items.push(placed);
      next.set(item.key, placed);
    }
    // Structure that leaves fades where it stands instead of vanishing.
    for (const [key, item] of this.#targets) {
      if (!next.has(key) && item.c[3] > 0) items.push({ ...item, c: [item.c[0], item.c[1], item.c[2], 0], s: 0 });
    }
    this.#targets = next;
    const signature = `${picture}|${this.#model.scope}|${layout.lines.length}|${layout.meshes.length}|${layout.orbs.length}|${layout.markers.length}`;
    const redraw = changed || signature !== this.#signature;
    this.#signature = signature;
    const still = cut || reduce || !redraw;
    this.#scene.setParticles(items, { now, cut: cut || reduce });
    this.#scene.setLines(layout.lines, { now, cut: still });
    this.#scene.setMeshes(layout.meshes, { now, cut: still });
    this.#scene.setOrbs(layout.orbs, { now, cut: still });
    this.#scene.setMarkers(layout.markers, { now, cut: still });
    this.#scene.idle = reduce || this.#flat ? 0 : IDLE[picture];
    this.#scene.drift = reduce ? 0 : DRIFT[picture];
    this.#scene.sway = reduce || this.#flat ? 0 : SWAY[picture];
    this.#scene.still = reduce;
    if (reduce) this.#scene.sparks = [];
    this.#pulses = layout.lines.map((line) => (line.pulse ? now + 900 + line.pulse.phase : Infinity));
    this.#layout = layout;
    this.#home = layout.camera;
    if (changed || cut) {
      this.#frameCamera({ cut: cut || reduce, keepYaw: false });
      this.#choices.clear();
    }
    this.#buildLabels();
    if (this.#focus && !layout.anchors.some((anchor) => anchor.key === this.#focus)) this.#focus = '';
    this.dataset.picture = picture;
    this.dataset.records = String(layout.particles.filter((item) => !item.key.startsWith('~')).length);
    this.dataset.shown = String(layout.particles.filter((item) => !item.key.startsWith('~') && item.c[3] > 0.1).length);
    this.dataset.flat = String(this.#flat);
    this.dataset.renderer = this.#scene.mode;
    this.#draw(now);
    this.#schedule();
  }

  /** Fly to the framing of the picture, for the free part of the stage and the current zoom. */
  #frameCamera({ cut = false, keepYaw = true } = {}) {
    const home = this.#home;
    if (!home) return;
    const { width, height } = this.#scene.size;
    const free = this.#free;
    const freeWidth = Math.max(200, width - free.left - free.right);
    const freeHeight = Math.max(200, height - free.top - free.bottom);
    // The picture and the labels around it fit the free part of the stage, labels included. A
    // picture whose labels stand on both sides of it asks for more room.
    const fit = Math.max(1, (freeWidth < 700 ? home.narrow ?? 820 : home.room ?? 1180) / freeWidth, 700 / freeHeight);
    this.#scene.offset = [(free.left - free.right) / 2, (free.top - free.bottom) / 2];
    const goal = {
      yaw: keepYaw ? this.#scene.goal.yaw : home.yaw,
      pitch: this.#flat ? FLAT.pitch : home.pitch,
      fov: this.#flat ? FLAT.fov : home.fov,
      distance: (home.distance * fit * (this.#flat ? 1.75 : 1)) / this.#zoom,
      target: home.target,
    };
    this.#scene.fly(goal, { cut });
  }

  setFlat(flat) {
    this.#flat = flat;
    this.dataset.flat = String(flat);
    this.#scene.idle = this.#reduce.matches || flat ? 0 : IDLE[this.#options.picture];
    this.#scene.sway = this.#reduce.matches || flat ? 0 : SWAY[this.#options.picture];
    if (flat) this.#scene.lean = [0, 0];
    this.#frameCamera({ cut: this.#reduce.matches });
    this.#emitCamera(true);
    this.#schedule();
  }

  zoomBy(factor) {
    this.#zoom = Math.max(0.6, Math.min(2.4, this.#zoom * factor));
    this.#frameCamera({ cut: this.#reduce.matches });
    this.#emitCamera(true);
    this.#schedule();
  }

  reset() {
    this.#zoom = 1;
    this.#frameCamera({ cut: this.#reduce.matches, keepYaw: false });
    this.#emitCamera(true);
    this.#schedule();
  }

  get zoom() {
    return this.#zoom;
  }

  #resize() {
    const box = this.#viewport.getBoundingClientRect();
    if (!box.width || !box.height) return;
    const size = `${Math.round(box.width)}x${Math.round(box.height)}`;
    if (size === this.#sized) return;
    const first = !this.#sized;
    this.#sized = size;
    this.#scene.resize(box.width, box.height);
    this.#leaders.setAttribute('viewBox', `0 0 ${Math.round(box.width)} ${Math.round(box.height)}`);
    this.#readPalette();
    this.#frameCamera({ cut: first || this.#reduce.matches });
    this.#choices.clear();
    this.#measure();
    this.#draw(performance.now());
    this.#schedule();
  }

  #fallback() {
    const canvas = h('canvas', { class: 'scene-canvas', 'aria-hidden': 'true' });
    this.#canvas.replaceWith(canvas);
    this.#canvas = canvas;
    const old = this.#scene;
    this.#scene = new Scene(canvas, { additive: old.additive });
    this.#scene.camera = old.camera;
    this.#scene.goal = old.goal;
    this.#sized = '';
    this.#resize();
    this.#apply({ cut: true });
  }

  #schedule() {
    const running = this.#visible && document.visibilityState === 'visible' && this.isConnected;
    if (running && !this.#frame) this.#frame = requestAnimationFrame((time) => this.#tick(time));
    if (!running && this.#frame) {
      cancelAnimationFrame(this.#frame);
      this.#frame = 0;
    }
  }

  #tick(now) {
    this.#frame = 0;
    const busy = this.#draw(now);
    if (busy || this.#drag) this.#schedule();
  }

  // Every link with a pulse sends one on its own clock; a pulse runs from the source to the demand.
  #sendPulses(now) {
    if (this.#reduce.matches || !this.#palette) return;
    this.#layout.lines.forEach((line, index) => {
      if (!line.pulse || now < (this.#pulses[index] ?? Infinity)) return;
      const late = now - this.#pulses[index] > line.pulse.every;
      this.#pulses[index] = now + (late ? line.pulse.phase % line.pulse.every : line.pulse.every);
      // Back from a hidden tab, the clocks start again apart instead of firing every line at once.
      if (!late) this.#firePulse(line);
    });
  }

  #firePulse(line) {
    const path = line.pulse?.reverse ? [...line.points].reverse() : line.points;
    const blocking = line.state === 'blocking';
    this.#scene.spark(path, this.#palette(PULSE_TONE[line.state] ?? 'flow', 1), blocking ? 1500 : 1900, { size: blocking ? 6 : 5, tail: 0.1 });
  }

  #draw(now) {
    if (!this.#layout) return false;
    const reduce = this.#reduce.matches;
    this.#sendPulses(now);
    // One bad frame never takes the view down: the last good frame stays on screen, the stage says
    // it is degraded, and the error is logged once.
    try {
      const busy = this.#scene.frame(now, reduce ? 0 : now);
      this.#place();
      this.#emitCamera();
      if (this.dataset.render === 'degraded') delete this.dataset.render;
      return busy || this.#pulses.some((time) => time !== Infinity && !reduce);
    } catch (error) {
      this.#scene.sparks = [];
      this.dataset.render = 'degraded';
      if (!this.#frameError) console.warn('The stage skipped a frame:', error);
      this.#frameError = true;
      return false;
    }
  }

  #emitCamera(force = false) {
    const camera = this.#scene.camera;
    const yaw = Math.round((((camera.yaw * 180) / Math.PI) % 360 + 360) % 360);
    const pitch = Math.round((camera.pitch * 180) / Math.PI);
    const reading = `${yaw}|${pitch}|${Math.round(this.#zoom * 100)}|${this.#flat}`;
    if (reading === this.#reading && !force) return;
    this.#reading = reading;
    this.dataset.yaw = String(yaw);
    this.dataset.pitch = String(pitch);
    this.#handlers.onCamera?.({ yaw, pitch, zoom: Math.round(this.#zoom * 100), flat: this.#flat });
  }

  /* Labels. */
  #buildLabels() {
    const keep = new Set();
    for (const anchor of this.#layout.anchors) {
      if (!anchor.label && anchor.kind !== 'cause') continue;
      keep.add(anchor.key);
      const node = this.#labelFor(anchor);
      const old = this.#nodes.get(anchor.key);
      if (old) old.replaceWith(node);
      if (!old) this.#labels.append(node);
      this.#nodes.set(anchor.key, node);
      this.#written.delete(anchor.key);
    }
    for (const [key, node] of this.#nodes) {
      if (keep.has(key)) continue;
      node.remove();
      this.#nodes.delete(key);
      this.#written.delete(key);
    }
    for (const [key, path] of this.#paths) {
      if (keep.has(key)) continue;
      path.remove();
      this.#paths.delete(key);
    }
    this.#measure();
  }

  #labelFor(anchor) {
    const label = anchor.label ?? {};
    const facts = (items, layout) => h('dl', { class: 'scene-facts', data: { layout } }, items.map(([term, value, tone]) => h('div', null, h('dt', null, term), h('dd', { data: { tone } }, value))));
    const kicker = (tone, head, state) => h('span', { class: 'scene-kicker' }, h('span', { class: 'scene-dot', data: { tone } }), head, state ? h('span', { class: 'scene-state', data: { tone } }, state) : null);
    const figure = (text) => {
      const match = /^(\d+(?:\.\d+)?)(%)$/.exec(String(text ?? ''));
      return h('span', { class: 'scene-figure' }, match ? [match[1], h('span', { class: 'scene-figure-unit' }, match[2])] : text);
    };
    const kinds = {
      demand: () => [kicker(label.tone, label.id, label.phase), h('span', { class: 'scene-title' }, label.title), facts(label.stats ?? [], 'columns')],
      source: () => [kicker(label.tone, label.head, label.tag), h('span', { class: 'scene-caption' }, label.caption)],
      port: () => [h('span', { class: 'scene-port', data: { tone: label.tone } }, label.text, h('span', { class: 'scene-port-count' }, label.count))],
      sector: () => {
        const card = anchor.card;
        return [
          kicker(card.tone, card.kicker, card.state), h('span', { class: 'scene-title' }, card.title), facts(card.facts ?? [], 'columns'),
          card.item ? h('span', { class: 'scene-item' }, h('span', { class: 'scene-dot', data: { tone: card.item.tone } }), h('span', { class: 'scene-item-name' }, card.item.text), h('span', { class: 'scene-item-rule', 'aria-hidden': 'true' }), h('span', { class: 'scene-state', data: { tone: card.item.tone } }, card.item.state)) : null,
        ];
      },
      view: () => [h('span', { class: 'scene-name' }, label.text, label.waits ? h('span', { class: 'scene-waits', data: { tone: label.tone } }, String(label.waits)) : null)],
      lobe: () => [h('span', { class: 'scene-lobe' }, label.text)],
      centre: () => [figure(label.figure), h('span', { class: 'scene-kicker' }, label.caption), label.sub ? h('span', { class: 'scene-caption' }, label.sub) : null],
      cause: () => [h('span', { class: 'scene-kicker', data: { tone: 'blocking' } }, anchor.card?.kicker ?? 'Blocking'), h('span', { class: 'scene-title' }, anchor.card?.title ?? ''), facts(anchor.card?.facts ?? [], 'rows')],
    };
    return h('div', { class: 'scene-label', data: { kind: anchor.kind, key: anchor.key, here: label.here ? 'true' : null } }, (kinds[anchor.kind] ?? (() => []))());
  }

  #measure() {
    for (const [key, node] of this.#nodes) {
      const hidden = node.hidden;
      node.hidden = false;
      this.#sizes.set(key, { width: node.offsetWidth, height: node.offsetHeight });
      node.hidden = hidden;
    }
  }

  // The places a label can take, best first, each with the leader that ties it to what it names.
  #placesFor(anchor, screen, size, context) {
    const { width, height } = size;
    const kind = anchor.kind;
    if (kind === 'centre') return [{ box: { x: screen.x - width / 2, y: screen.y - height / 2, width, height }, free: true }];
    if (anchor.place === 'outside' && context.ellipse) return this.#outside(anchor, screen, size, context.ellipse);
    if (kind === 'lobe') return [{ box: { x: screen.x - width / 2, y: screen.y - height - 4, width, height } }];
    if (kind === 'view') return [{ box: { x: screen.x + 10, y: screen.y - height / 2, width, height } }, { box: { x: screen.x - 10 - width, y: screen.y - height / 2, width, height } }];
    if (anchor.place === 'orbit' && anchor.centre) return this.#orbit(anchor, size);
    const away = anchor.centre ? this.#scene.project(anchor.centre) : null;
    const right = !away || screen.x >= away.x;
    const below = away && screen.y > away.y + 4;
    const sides = {
      right: { box: { x: screen.x + 11, y: screen.y - height / 2, width, height }, side: 'right' },
      left: { box: { x: screen.x - 11 - width, y: screen.y - height / 2, width, height }, side: 'left' },
      above: { box: { x: screen.x - width / 2, y: screen.y - 10 - height, width, height } },
      below: { box: { x: screen.x - width / 2, y: screen.y + 10, width, height } },
      // A second row under the first, tied by a leader, for cards that share a line of anchors.
      lower: { box: { x: screen.x - 12, y: screen.y + 26 + height, width, height }, leader: [{ x: screen.x, y: screen.y + 6 }, { x: screen.x, y: screen.y + 22 + height }] },
      // The two rows below again, ending at the anchor, for a card near the right edge of the stage.
      belowEnd: { box: { x: screen.x + 12 - width, y: screen.y + 10, width, height }, side: 'left' },
      lowerEnd: { box: { x: screen.x + 12 - width, y: screen.y + 26 + height, width, height }, leader: [{ x: screen.x, y: screen.y + 6 }, { x: screen.x, y: screen.y + 22 + height }], side: 'left' },
      // The same above: a second row over the first, for labels that share a line of anchors.
      upper: { box: { x: screen.x - 12, y: screen.y - 26 - height * 2, width, height }, leader: [{ x: screen.x, y: screen.y - 6 }, { x: screen.x, y: screen.y - 22 - height }] },
    };
    const order = anchor.prefer ?? (right ? ['right', 'left'] : ['left', 'right']).concat(below ? ['below', 'above'] : ['above', 'below']);
    return [...new Set([...order, 'right', 'left', 'above', 'below'])].map((name) => sides[name]).filter(Boolean);
  }

  #orbit(anchor, { width, height }) {
    const sphere = this.#scene.projectSphere(anchor.centre, anchor.radius);
    const orb = this.#layout.orbs?.find((item) => item.key === `orb:${anchor.key.split(':').slice(1).join(':')}`);
    const ring = sphere.r * (orb?.dial ? 1.4 : 1.12) + 3;
    const options = [];
    for (const reach of anchor.reach ?? REACH) {
      for (const degrees of anchor.prefer ?? ORBIT) {
        const angle = radians(degrees);
        const cos = Math.cos(angle);
        const sin = Math.sin(angle);
        const start = { x: sphere.x + cos * ring, y: sphere.y + sin * ring };
        const end = { x: start.x + cos * reach, y: start.y + sin * reach };
        const x = cos > 0.35 ? end.x : cos < -0.35 ? end.x - width : end.x - 10;
        const y = sin < -0.35 ? end.y - height : sin > 0.35 ? end.y : end.y - height / 2;
        options.push({ box: { x, y, width, height }, leader: [start, end], side: cos < -0.35 ? 'left' : 'right' });
      }
    }
    return options;
  }

  // Around the arena every label stands outside the slab, its wall included, and a leader ties it
  // to the post, the diamond or the stretch of rim it names. Places are tried straight out from the
  // anchor, then in a column beside the arena, then in a band above or below it.
  #outside(anchor, screen, { width, height }, ellipse) {
    let dx = screen.x - ellipse.x;
    let dy = screen.y - ellipse.y;
    if (Math.hypot(dx / ellipse.rx, dy / ellipse.ry) < 1e-3) [dx, dy] = [1, 0];
    const length = Math.hypot(dx, dy);
    const ux = dx / length;
    const uy = dy / length;
    const reach = 1 / Math.hypot(ux / ellipse.rx, uy / ellipse.ry);
    const edge = { x: ellipse.x + ux * reach, y: ellipse.y + uy * reach };
    const place = (x, y) => {
      const box = { x, y, width, height };
      const end = { x: Math.max(x, Math.min(x + width, screen.x)), y: Math.max(y + 6, Math.min(y + height - 6, screen.y)) };
      return { box, leader: [{ x: screen.x, y: screen.y }, end], side: x + width / 2 < screen.x ? 'left' : 'right', outside: true };
    };
    const options = [14, 44, 84].map((step) => {
      const at = { x: edge.x + ux * step, y: edge.y + uy * step };
      return place(ux >= 0 ? at.x : at.x - width, uy < -0.45 ? at.y - height : uy > 0.45 ? at.y : at.y - height / 2);
    });
    for (const left of [ux < 0, ux >= 0]) {
      const x = left ? ellipse.x - ellipse.rx - 24 - width : ellipse.x + ellipse.rx + 24;
      for (const shift of [0, -1, 1, -2, 2, -3, 3]) options.push(place(x, screen.y - height / 2 + shift * (height + 12)));
    }
    for (const above of [uy < 0, uy >= 0]) {
      const y = above ? ellipse.y - ellipse.ry - 18 - height : ellipse.y + ellipse.ry + 18;
      for (const shift of [0, -1, 1, -2, 2]) options.push(place(screen.x - width / 2 + shift * (width * 0.6 + 12), y));
    }
    return options;
  }

  // What the overview puts over the stage (the rail of time on the left, the corner with what the
  // picture holds) keeps labels off. Measured once per render and size, not every frame.
  #overlays() {
    const nodes = [...(this.parentElement?.querySelectorAll(':scope > .stage-rail, :scope > .stage-corner') ?? [])];
    if (!nodes.length) return [];
    if (this.#corner && this.#corner.size === this.#sized && nodes.every((node, index) => this.#corner.nodes[index] === node)) return this.#corner.boxes;
    const outer = this.#viewport.getBoundingClientRect();
    // The tick labels of the rail hang past its box, so each overlay counts with everything inside it.
    const extent = (node) => [node, ...node.querySelectorAll('*')].map((part) => part.getBoundingClientRect()).filter((box) => box.width && box.height)
      .reduce((all, box) => (all ? { left: Math.min(all.left, box.left), top: Math.min(all.top, box.top), right: Math.max(all.right, box.right), bottom: Math.max(all.bottom, box.bottom) } : box), null);
    const boxes = nodes.map(extent).filter(Boolean)
      .map((box) => ({ x: box.left - outer.left - 6, y: box.top - outer.top - 6, width: box.right - box.left + 12, height: box.bottom - box.top + 12 }));
    this.#corner = { nodes, size: this.#sized, boxes };
    return boxes;
  }

  // The arena on screen: the ellipse around the top of the slab, its foot and its tallest wall,
  // with a margin, so a label outside it covers nothing of the arena.
  #arenaOnScreen() {
    const disc = this.#layout.disc;
    if (!disc) return null;
    const points = [];
    for (const y of [0, disc.y, disc.y + disc.wall]) {
      for (let step = 0; step < 36; step += 1) {
        const angle = (step / 36) * Math.PI * 2;
        const point = this.#scene.project([disc.radius * Math.cos(angle), y, disc.radius * Math.sin(angle)]);
        if (point.depth > 0.05) points.push(point);
      }
    }
    if (!points.length) return null;
    const around = (list, margin) => {
      const xs = list.map((point) => point.x);
      const ys = list.map((point) => point.y);
      const [left, right, top, bottom] = [Math.min(...xs), Math.max(...xs), Math.min(...ys), Math.max(...ys)];
      return { x: (left + right) / 2, y: (top + bottom) / 2, rx: (right - left) / 2 + margin, ry: (bottom - top) / 2 + margin };
    };
    const plate = Array.from({ length: 24 }, (_, step) => this.#scene.project([disc.plate * Math.cos((step / 24) * Math.PI * 2), disc.y, disc.plate * Math.sin((step / 24) * Math.PI * 2)]))
      .filter((point) => point.depth > 0.05);
    return { ...around(points, 10), plate: plate.length ? around(plate, 8) : null };
  }

  #place() {
    const { width, height } = this.#scene.size;
    const free = this.#free;
    const bounds = { left: free.left + 2, top: free.top + 2, right: width - free.right - 2, bottom: height - free.bottom - 2 };
    const placed = [];
    const spheres = (this.#layout.orbs ?? []).map((orb) => {
      const sphere = this.#scene.projectSphere(orb.p, orb.r);
      return { key: orb.key, x: sphere.x, y: sphere.y, r: sphere.r * (orb.dial ? 1.36 : 1.1) + 2, show: sphere.depth > 0.05 && sphere.r > 3 };
    }).filter((sphere) => sphere.show);
    const ellipse = this.#arenaOnScreen();
    const context = { ellipse, bounds };
    const gap = ellipse ? 10 : 4;
    placed.push(...this.#overlays());
    // Cards stay off the diamonds of the sources, so a marker never shows through a card.
    const hubs = this.#layout.anchors.filter((anchor) => anchor.kind === 'source').map((anchor) => ({ key: anchor.key, point: this.#scene.project(anchor.p) }))
      .filter((hub) => hub.point.visible).map((hub) => ({ key: hub.key, x: hub.point.x - 9, y: hub.point.y - 9, width: 18, height: 18 }));
    const anchors = this.#layout.anchors
      .map((anchor) => ({ anchor, screen: this.#scene.project(this.#anchorPoint(anchor)) }))
      .sort((left, right) => this.#rank(left.anchor) - this.#rank(right.anchor));
    const shown = new Set();
    for (const { anchor, screen } of anchors) {
      anchor.screen = screen;
      const node = this.#nodes.get(anchor.key);
      if (!node) continue;
      const size = this.#sizes.get(anchor.key) ?? { width: 120, height: 32 };
      const options = screen.visible ? this.#placesFor(anchor, screen, size, context) : [];
      const cost = (option) => {
        if (option.free) return 0;
        if (!within(option.box, bounds)) return Infinity;
        if (placed.some((other) => overlap(option.box, other, gap) > 0)) return Infinity;
        if (hubs.some((other) => other.key !== anchor.key && overlap(option.box, other) > 0)) return Infinity;
        if (option.outside && touches(option.box, ellipse)) return Infinity;
        // A leader never runs over the centre of the arena or across another label.
        if (option.leader && ellipse?.plate && crosses(option.leader, ellipse.plate)) return Infinity;
        if (option.leader && option.outside && placed.some((other) => cuts(option.leader, other))) return Infinity;
        const near = anchor.kind === 'port' || anchor.kind === 'source' || anchor.kind === 'view';
        return spheres.reduce((sum, sphere) => sum + intoDisc(option.box, near && anchor.centre ? { ...sphere, r: sphere.r * 0.92 } : sphere), 0);
      };
      // A label keeps its place while it still fits and no clearly better place opened up, so it
      // does not hop between two equal places while the camera breathes.
      const before = this.#choices.get(anchor.key);
      let chosen = options.findIndex((option) => cost(option) === 0);
      if (before !== undefined && options[before] && chosen >= 0 && before - chosen <= 2 && cost(options[before]) === 0) chosen = before;
      // Outside the arena the shortest free leader wins, and the place it had stays while close to it.
      if (options[0]?.outside) chosen = this.#nearest(options, cost, before, ellipse);
      // A card that only fits over a sphere still shows, at the place that covers the least of it;
      // a small label simply waits until it fits.
      if (chosen < 0 && (anchor.kind === 'demand' || anchor.kind === 'sector' || anchor.kind === 'cause')) {
        let least = Infinity;
        options.forEach((option, index) => {
          const value = cost(option);
          if (value < least) {
            least = value;
            chosen = index;
          }
        });
      }
      const option = options[chosen];
      node.hidden = !option;
      if (!option) {
        this.#choices.delete(anchor.key);
        continue;
      }
      this.#choices.set(anchor.key, chosen);
      placed.push(option.box);
      shown.add(anchor.key);
      this.#write(anchor, node, option, screen);
    }
    for (const [key, path] of this.#paths) path.setAttribute('display', shown.has(key) && this.#layoutLeader(key) ? 'inline' : 'none');
    this.dataset.labels = String(shown.size);
    this.#placeRing();
    this.#placeCard();
  }

  #nearest(options, cost, before, ellipse) {
    // The length of a leader counts three times where it runs over the arena.
    const scores = options.map((option) => {
      if (cost(option) !== 0) return Infinity;
      const [from, to] = option.leader;
      const size = Math.hypot(to.x - from.x, to.y - from.y);
      let over = 0;
      for (let step = 0; step < 12; step += 1) {
        const t = (step + 0.5) / 12;
        const x = (from.x + (to.x - from.x) * t - ellipse.x) / (ellipse.rx - 10);
        const y = (from.y + (to.y - from.y) * t - ellipse.y) / (ellipse.ry - 10);
        if (x * x + y * y < 1) over += size / 12;
      }
      return size + over * 2;
    });
    let best = -1;
    scores.forEach((score, index) => { if (Number.isFinite(score) && (best < 0 || score < scores[best])) best = index; });
    if (best >= 0 && before !== undefined && Number.isFinite(scores[before]) && scores[before] <= scores[best] * 1.15 + 10) return before;
    return best;
  }

  #layoutLeader(key) {
    return this.#written.get(key)?.leader ?? false;
  }

  // Only what changed is written, so a still picture costs no style work.
  #write(anchor, node, option, screen) {
    const depth = Math.max(0.5, Math.min(1, 1.25 - screen.depth / (this.#scene.camera.distance * 1.8))).toFixed(2);
    const x = (Math.round(option.box.x * 2) / 2).toFixed(1);
    const y = (Math.round(option.box.y * 2) / 2).toFixed(1);
    const leader = option.leader ? option.leader.map((point) => `${Math.round(point.x) + 0.5} ${Math.round(point.y) + 0.5}`).join(' L ') : '';
    const last = this.#written.get(anchor.key);
    if (!last || last.x !== x) node.style.setProperty('--x', `${x}px`);
    if (!last || last.y !== y) node.style.setProperty('--y', `${y}px`);
    if (!last || last.depth !== depth) node.style.setProperty('--depth', depth);
    if (option.side && node.dataset.side !== option.side) node.dataset.side = option.side;
    this.#written.set(anchor.key, { x, y, depth, leader: Boolean(leader) });
    if (!leader) return;
    let path = this.#paths.get(anchor.key);
    if (!path) {
      path = s('path', { class: 'scene-leader', data: { kind: anchor.kind } });
      this.#leaders.append(path);
      this.#paths.set(anchor.key, path);
    }
    const d = `M ${leader}`;
    if (path.getAttribute('d') !== d) path.setAttribute('d', d);
    path.dataset.lit = node.dataset.lit ?? '';
  }

  #rank(anchor) {
    if (anchor.key === this.#hover || anchor.key === this.#focus) return -2;
    if (anchor.kind === 'source' && anchor.label?.tone === 'blocking') return 0.5;
    // Among cards of one kind, the largest sphere places its card first: it has the most to say.
    return (PRIORITY[anchor.kind] ?? 6) - Math.min(0.4, (anchor.radius ?? 0) * 0.2);
  }

  // Anchors move with the particles: a label follows its cloud when the picture changes.
  #anchorPoint(anchor) {
    return anchor.p;
  }

  #placeRing() {
    const anchor = this.#layout.anchors.find((item) => item.key === (this.#focus || this.#hover));
    const show = Boolean(anchor?.screen?.visible && (this.#focus === anchor.key ? document.activeElement === this.#viewport : true) && anchor.kind !== 'lobe');
    this.#ring.hidden = !show;
    if (!show) return;
    const sphere = anchor.centre && anchor.radius ? this.#scene.projectSphere(anchor.centre, anchor.radius) : null;
    const radius = sphere ? Math.max(16, sphere.r * (anchor.kind === 'demand' ? 1.42 : 1.15)) : 14;
    const at = sphere ?? anchor.screen;
    this.#ring.style.setProperty('--x', `${at.x.toFixed(1)}px`);
    this.#ring.style.setProperty('--y', `${at.y.toFixed(1)}px`);
    this.#ring.style.setProperty('--r', `${(radius + 4).toFixed(1)}px`);
    this.#ring.dataset.kind = anchor.kind;
  }

  #placeCard() {
    const key = this.#hover || (document.activeElement === this.#viewport ? this.#focus : '');
    const anchor = this.#layout.anchors.find((item) => item.key === key);
    const card = anchor?.card && ['segment', 'view', 'cause', 'source'].includes(anchor.kind) ? anchor.card : null;
    if (!card || !anchor.screen?.visible) {
      this.#card.hidden = true;
      return;
    }
    if (this.#card.dataset.key !== key) {
      this.#card.dataset.key = key;
      this.#card.replaceChildren(
        h('p', { class: 'scene-kicker' }, card.kicker ?? ''),
        h('p', { class: 'scene-title' }, card.title),
        h('dl', { class: 'scene-facts' }, (card.facts ?? []).map(([term, value, tone]) => h('div', null, h('dt', null, term), h('dd', { data: { tone } }, value)))),
        card.hint ? h('p', { class: 'scene-hint' }, card.hint) : null);
    }
    const { width } = this.#scene.size;
    this.#card.dataset.side = anchor.screen.x > width * 0.55 ? 'left' : 'right';
    this.#card.style.setProperty('--x', `${anchor.screen.x.toFixed(1)}px`);
    this.#card.style.setProperty('--y', `${anchor.screen.y.toFixed(1)}px`);
    this.#card.hidden = false;
  }

  /* Picking, hover and the camera by hand. */
  #local(event) {
    const box = this.#viewport.getBoundingClientRect();
    return { x: event.clientX - box.left, y: event.clientY - box.top };
  }

  #pick(x, y) {
    const custom = this.#layout?.pick?.(this.#scene, x, y);
    let best = null;
    for (const anchor of this.#layout?.anchors ?? []) {
      if (!(anchor.focusable || anchor.pickable) || !anchor.screen?.visible) continue;
      const sphere = anchor.centre && anchor.radius && anchor.kind !== 'port' ? this.#scene.projectSphere(anchor.centre, anchor.radius) : null;
      const reach = sphere ? Math.max(22, sphere.r) : anchor.kind === 'port' ? 10 : 18;
      const at = sphere ?? anchor.screen;
      const distance = Math.hypot(at.x - x, at.y - y);
      const labelHit = Math.hypot(anchor.screen.x - x, anchor.screen.y - y) < 14;
      if ((distance <= reach || labelHit) && (!best || distance < best.distance)) best = { key: anchor.key, distance };
    }
    if (best && (!custom || best.distance < 18)) return best.key;
    return custom ?? best?.key ?? '';
  }

  #press(event) {
    if (event.button !== 0) return;
    this.#drag = { x: event.clientX, y: event.clientY, yaw: this.#scene.goal.yaw, pitch: this.#scene.goal.pitch, moved: false };
    this.#viewport.setPointerCapture?.(event.pointerId);
  }

  #move(event) {
    if (this.#drag) {
      const dx = event.clientX - this.#drag.x;
      const dy = event.clientY - this.#drag.y;
      if (Math.hypot(dx, dy) > 4) this.#drag.moved = true;
      if (this.#drag.moved) {
        this.#scene.fly({ yaw: this.#drag.yaw - dx * 0.006, pitch: Math.max(0.04, Math.min(1.52, this.#drag.pitch + dy * 0.004)) }, { cut: true });
        this.#viewport.dataset.pointer = 'grabbing';
        this.#schedule();
        return;
      }
    }
    const { x, y } = this.#local(event);
    // The camera leans a little towards the pointer, so the picture has depth without a drag.
    if (!this.#reduce.matches && !this.#flat) {
      const { width, height } = this.#scene.size;
      this.#scene.lean = [(x / width - 0.5) * LEAN[0], (y / height - 0.5) * LEAN[1]];
      this.#schedule();
    }
    this.#setHover(this.#pick(x, y));
  }

  #leave() {
    this.#scene.lean = [0, 0];
    this.#schedule();
    this.#setHover('');
  }

  #release(event) {
    const drag = this.#drag;
    this.#drag = null;
    this.#viewport.releasePointerCapture?.(event.pointerId);
    if (!drag || drag.moved) {
      this.#viewport.dataset.pointer = this.#hover ? 'link' : 'grab';
      return;
    }
    const { x, y } = this.#local(event);
    const key = this.#pick(x, y);
    if (key) this.#activate(key);
  }

  #labelClick(event) {
    const node = event.target.closest('[data-key]');
    if (node) this.#activate(node.dataset.key);
  }

  #wheel(event) {
    if (!event.ctrlKey) return;
    event.preventDefault();
    this.zoomBy(Math.exp(-event.deltaY * 0.002));
  }

  #setHover(key) {
    if (key === this.#hover) return;
    this.#hover = key;
    this.#viewport.dataset.pointer = key ? 'link' : 'grab';
    this.#light();
  }

  // The hovered or focused thing and its lines stay lit; the rest of the picture dims.
  #light() {
    const key = this.#hover || (document.activeElement === this.#viewport ? this.#focus : '');
    const anchor = this.#layout?.anchors.find((item) => item.key === key);
    const lines = this.#layout?.lines ?? [];
    const id = key.split(':').slice(1).join(':');
    const demandIndex = (demand) => this.#layout.anchors.filter((item) => item.kind === 'demand').findIndex((item) => item.key === `demand:${demand}`);
    let lit = [-1, -1];
    if (anchor?.range) lit = anchor.range;
    if (anchor?.group !== undefined) lit = [anchor.group, anchor.group];
    if (anchor?.kind === 'demand') lit = [demandIndex(id), demandIndex(id)];
    if (anchor?.kind === 'port') lit = [demandIndex(anchor.action.demand), demandIndex(anchor.action.demand)];
    if (anchor?.kind === 'segment') lit = [anchor.segment, anchor.segment];
    this.#scene.lit = lit;
    for (const node of this.#nodes.values()) node.dataset.lit = node.dataset.key === key ? 'true' : key ? 'dim' : '';
    for (const [name, path] of this.#paths) path.dataset.lit = name === key ? 'true' : key ? 'dim' : '';
    const colours = lines.map((line) => {
      const base = line.base ?? line.c;
      line.base = base;
      if (!key || (!line.link && !line.axon)) return base;
      const touches = line.link === id || (line.link ?? line.axon ?? '').split('>').some((end) => end === id);
      return [base[0], base[1], base[2], touches ? Math.min(1, base[3] * 1.8 + 0.2) : base[3] * 0.25];
    });
    this.#scene.recolourLines(colours);
    this.#draw(performance.now());
    this.#schedule();
  }

  /* Keyboard. */
  #focusables() {
    return (this.#layout?.anchors ?? []).filter((anchor) => anchor.focusable);
  }

  #focusIn() {
    const list = this.#focusables();
    if (!this.#focus && list.length) this.#focus = list[0].key;
    this.#announce();
    this.#light();
  }

  #focusOut() {
    this.#light();
  }

  #key(event) {
    const list = this.#focusables();
    if (!list.length) return;
    const current = list.find((anchor) => anchor.key === this.#focus) ?? list[0];
    const moves = { ArrowRight: [1, 0], ArrowLeft: [-1, 0], ArrowDown: [0, 1], ArrowUp: [0, -1] };
    const keys = {
      Enter: () => this.#activate(current.key),
      ' ': () => this.#activate(current.key),
      Home: () => this.#moveFocus(list[0].key),
      End: () => this.#moveFocus(list.at(-1).key),
      Escape: () => this.#handlers.onEscape?.(),
      '+': () => this.zoomBy(1.15),
      '=': () => this.zoomBy(1.15),
      '-': () => this.zoomBy(1 / 1.15),
    };
    if (keys[event.key]) {
      event.preventDefault();
      keys[event.key]();
      return;
    }
    const direction = moves[event.key];
    if (!direction) return;
    event.preventDefault();
    const from = current.screen ?? { x: 0, y: 0 };
    let best = null;
    for (const anchor of list) {
      if (anchor.key === current.key || !anchor.screen) continue;
      const dx = anchor.screen.x - from.x;
      const dy = anchor.screen.y - from.y;
      const ahead = dx * direction[0] + dy * direction[1];
      if (ahead <= 0.5) continue;
      const aside = Math.abs(dx * direction[1] - dy * direction[0]);
      const cost = ahead + aside * 2.2;
      if (!best || cost < best.cost) best = { key: anchor.key, cost };
    }
    // At an edge, the order of the list continues, so every anchor stays reachable.
    const index = list.indexOf(current);
    const step = direction[0] + direction[1];
    this.#moveFocus(best?.key ?? list[(index + step + list.length) % list.length].key);
  }

  #moveFocus(key) {
    this.#focus = key;
    const anchor = this.#layout.anchors.find((item) => item.key === key);
    // The camera turns a little towards what is focused, so it stays in the middle of the view.
    if (anchor && this.#home && !this.#flat) {
      const target = this.#home.target.map((value, axis) => value + ((anchor.centre ?? anchor.p)[axis] - value) * 0.3);
      this.#scene.fly({ target }, { cut: this.#reduce.matches });
    }
    this.#announce();
    this.#light();
  }

  #announce() {
    const anchor = this.#layout?.anchors.find((item) => item.key === this.#focus);
    if (anchor) this.#live.textContent = anchor.describe ?? anchor.title ?? '';
    this.dataset.focus = this.#focus;
  }

  #activate(key) {
    const anchor = this.#layout?.anchors.find((item) => item.key === key);
    const action = anchor?.action;
    if (!action) return;
    if (action.type === 'drill') {
      // The camera dives into the cloud before the arena unfolds from it.
      const reduce = this.#reduce.matches;
      if (anchor.centre && !reduce) this.#scene.fly({ target: anchor.centre, distance: (anchor.radius ?? 0.6) * 3 + 1.4 });
      this.#schedule();
      setTimeout(() => this.#handlers.onDrill?.(action.demand), reduce ? 0 : 520);
      return;
    }
    this.#handlers.onOpen?.(action.view, action.demand ? { demand: action.demand } : {});
  }

  /** Focus the map itself, after a route change moved the focus away. */
  focusMap() {
    this.#viewport.focus({ preventScroll: true });
  }

  // A live event travels the axon of the brain it belongs to, or every link of its demand.
  #pulse(event) {
    if (this.#reduce.matches || !this.#layout) return;
    if (this.#options.picture === 'brain') {
      const name = String(event?.event ?? '');
      const match = EVENT_AXONS.find(([pattern]) => pattern.test(name));
      const path = match ? this.#layout.axonPath?.(...match[1]) : null;
      if (!path) return;
      this.#scene.spark(path, this.#palette(match[2], 1), 1400, { size: 6 });
      this.#schedule();
      return;
    }
    const demand = String(event?.demand ?? '');
    if (!demand) return;
    for (const line of this.#layout.lines.filter((item) => item.pulse && item.link?.endsWith(`>${demand}`))) this.#firePulse(line);
    this.#schedule();
  }
}

if (!customElements.get('asdd-stage-field')) customElements.define('asdd-stage-field', StageField);

let stage = null;

/** The one stage of the overview, kept between renders so the scene and its camera live on. */
export function stageField() {
  stage ??= document.createElement('asdd-stage-field');
  return stage;
}
