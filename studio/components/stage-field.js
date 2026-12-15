// <asdd-stage-field>: the 3D stage of the overview. It owns one scene (scene3d.js), lays the
// model out as one of the five pictures (pictures.js) and keeps the same particles when the
// picture changes, so records fly to their new places while the camera moves to the new framing.
// Labels and cards are DOM, projected from 3D anchors every frame: crisp text that hides behind
// the camera, outside the free part of the stage or under a label that matters more.
//
// The stage is one tab stop (role application). Arrow keys move to the nearest anchor in that
// direction and turn the camera towards it, Home goes to the first, Enter opens, Escape steps out
// of a demand, plus and minus zoom. A live region says what is focused; the overview renders the
// words of the picture as a list of links beside it. Drag turns, a pinch or Ctrl and the wheel
// zoom, a double click resets. Under reduced motion nothing turns on its own and every change is
// a cut. The element survives renders of the overview: it is moved, not rebuilt.

import { h } from '../core/dom.js';
import { onEvents } from '../core/events.js';
import { Scene, rgba } from './scene3d.js';
import { LAYOUTS } from './pictures.js';

const PALETTE = {
  core: '--orb-core', positive: '--positive', signal: '--signal', attention: '--attention', hold: '--hold', negative: '--negative',
  grid: '--stage-grid', rim: '--orb-rim', flow: '--flow', waiting: '--flow-waiting', blocking: '--flow-blocking', failed: '--flow-failed',
  disc: '--stage-solid', 'disc-high': '--stage-solid-high',
};
const IDLE = { cloud: 0.025, graph: 0, bipartite: 0, rings: 0.03, brain: 0.04 };
const DRIFT = { cloud: 0.012, graph: 0, bipartite: 0.006, rings: 0, brain: 0.004 };
const PRIORITY = { cause: 0, source: 2, demand: 1, view: 3, lobe: 5, centre: -1 };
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

class StageField extends HTMLElement {
  #scene = null;
  #canvas = null;
  #viewport = null;
  #labels = null;
  #card = null;
  #ring = null;
  #live = null;
  #layout = null;
  #model = null;
  #options = { picture: 'cloud', held: false };
  #nodes = new Map();
  #sizes = new Map();
  #targets = new Map();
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
  #sparkAt = 0;
  #signature = '';
  #free = { left: 0, right: 0, top: 0, bottom: 0 };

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
        pointerleave: () => this.#setHover(''), dblclick: () => this.reset(), wheel: (event) => this.#wheel(event),
      },
    }, this.#canvas);
    this.append(this.#viewport, this.#labels, this.#ring, this.#card, this.#live,
      h('p', { class: 'sr-only', id: 'stage-keys' }, 'Arrow keys move between the things on the map, Enter opens one, Escape leaves a demand, plus and minus zoom. Keys 1 to 5 change the picture. The same things follow as a list of links.'));
    this.dataset.renderer = this.#scene.mode;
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
      this.#words = LAYOUTS[picture](this.#model, { palette: () => [0, 0, 0, 0], held: this.#options.held }).words;
      return;
    }
    this.#deferred = null;
    const reduce = this.#reduce.matches;
    const layout = LAYOUTS[picture](this.#model, { palette: this.#palette, held: this.#options.held });
    this.#words = layout.words;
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
    const signature = `${picture}|${this.#model.scope}|${layout.lines.length}|${layout.meshes.length}`;
    const redraw = changed || signature !== this.#signature;
    this.#signature = signature;
    this.#scene.setParticles(items, { now, cut: cut || reduce });
    this.#scene.setLines(layout.lines, { now, cut: cut || reduce || !redraw });
    this.#scene.setMeshes(layout.meshes, { now, cut: cut || reduce || !redraw });
    this.#scene.idle = reduce || this.#flat ? 0 : IDLE[picture];
    this.#scene.drift = reduce ? 0 : DRIFT[picture];
    this.#scene.still = reduce;
    this.#layout = layout;
    this.#home = layout.camera;
    if (changed || cut) this.#frameCamera({ cut: cut || reduce, keepYaw: false });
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
    // The picture and the labels around it fit the free part of the stage, labels included.
    const fit = Math.max(1, (freeWidth < 700 ? 820 : 1180) / freeWidth, 700 / freeHeight);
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
    this.#readPalette();
    this.#frameCamera({ cut: first || this.#reduce.matches });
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

  #draw(now) {
    if (!this.#layout) return false;
    const reduce = this.#reduce.matches;
    if (!reduce && now - this.#sparkAt > 2600 && ['graph', 'cloud'].includes(this.#options.picture)) {
      this.#sparkAt = now;
      for (const line of this.#layout.lines.filter((item) => item.state === 'blocking')) this.#scene.spark(line.points, this.#palette('blocking', 1), 1600);
    }
    // One bad frame never takes the view down: the last good frame stays on screen, the stage says
    // it is degraded, and the error is logged once.
    try {
      const busy = this.#scene.frame(now, reduce ? 0 : now);
      this.#place(now);
      this.#emitCamera();
      if (this.dataset.render === 'degraded') delete this.dataset.render;
      return busy;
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
    }
    for (const [key, node] of this.#nodes) {
      if (keep.has(key)) continue;
      node.remove();
      this.#nodes.delete(key);
    }
    this.#measure();
  }

  #labelFor(anchor) {
    const label = anchor.label ?? {};
    const facts = (items) => h('dl', { class: 'scene-facts' }, items.map(([term, value, tone]) => h('div', null, h('dt', null, term), h('dd', { data: { tone } }, value))));
    const kinds = {
      demand: () => [
        h('span', { class: 'scene-kicker' }, h('span', { class: 'scene-dot', data: { tone: label.tone } }), label.id, label.phase ? h('span', { class: 'scene-state', data: { tone: label.tone } }, label.phase) : null),
        h('span', { class: 'scene-title' }, label.title),
        facts(label.stats ?? [])],
      source: () => [
        h('span', { class: 'scene-kicker' }, h('span', { class: 'scene-dot', data: { tone: label.tone } }), label.head, label.tag ? h('span', { class: 'scene-state', data: { tone: label.tone } }, label.tag) : null),
        h('span', { class: 'scene-caption' }, label.caption),
        anchor.card && label.tone === 'blocking' && this.#options.picture !== 'rings' ? h('span', { class: 'scene-annotation' },
          h('span', { class: 'scene-title' }, anchor.card.title), facts(anchor.card.facts ?? [])) : null],
      view: () => [h('span', { class: 'scene-name' }, label.text, label.waits ? h('span', { class: 'scene-waits', data: { tone: label.tone } }, String(label.waits)) : null)],
      lobe: () => [h('span', { class: 'scene-lobe' }, label.text)],
      centre: () => [h('span', { class: 'scene-figure' }, label.figure), h('span', { class: 'scene-kicker' }, label.caption), label.sub ? h('span', { class: 'scene-caption' }, label.sub) : null],
      cause: () => [h('span', { class: 'scene-kicker', data: { tone: 'blocking' } }, anchor.card?.kicker ?? 'Blocking'), h('span', { class: 'scene-title' }, anchor.card?.title ?? ''), facts(anchor.card?.facts ?? [])],
    };
    return h('div', { class: 'scene-label', data: { kind: anchor.kind, key: anchor.key, side: anchor.side ?? null, here: label.here ? 'true' : null } }, (kinds[anchor.kind] ?? (() => []))());
  }

  #measure() {
    for (const [key, node] of this.#nodes) this.#sizes.set(key, { width: node.offsetWidth, height: node.offsetHeight });
  }

  #place(now) {
    const { width, height } = this.#scene.size;
    const free = this.#free;
    const placed = [];
    const anchors = this.#layout.anchors
      .map((anchor) => ({ anchor, screen: this.#scene.project(this.#anchorPoint(anchor, now)) }))
      .sort((left, right) => this.#rank(left.anchor) - this.#rank(right.anchor));
    for (const { anchor, screen } of anchors) {
      const node = this.#nodes.get(anchor.key);
      anchor.screen = screen;
      if (!node) continue;
      const size = this.#sizes.get(anchor.key) ?? { width: 120, height: 32 };
      const side = anchor.side === 'left' ? -1 : anchor.side === 'right' ? 0 : -0.5;
      const box = { x: screen.x + size.width * side, y: screen.y - size.height - (anchor.kind === 'view' ? -size.height / 2 : 6), width: size.width, height: size.height };
      if (anchor.kind === 'view') box.x = screen.x + 10;
      if (anchor.kind === 'centre') box.y = screen.y - size.height / 2;
      const inside = screen.visible && box.x >= free.left - 4 && box.x + box.width <= width - free.right + 4 && box.y >= free.top - 4 && box.y + box.height <= height - free.bottom + 4;
      const clear = anchor.kind === 'centre' || !placed.some((other) => box.x < other.x + other.width + 4 && other.x < box.x + box.width + 4 && box.y < other.y + other.height + 2 && other.y < box.y + box.height + 2);
      const show = inside && clear;
      node.hidden = !show;
      if (!show) continue;
      placed.push(box);
      node.style.setProperty('--x', `${box.x.toFixed(1)}px`);
      node.style.setProperty('--y', `${box.y.toFixed(1)}px`);
      node.style.setProperty('--depth', Math.max(0.45, Math.min(1, 1.25 - screen.depth / (this.#scene.camera.distance * 1.8))).toFixed(2));
    }
    this.#placeRing();
    this.#placeCard();
  }

  #rank(anchor) {
    if (anchor.key === this.#hover || anchor.key === this.#focus) return -2;
    if (anchor.kind === 'source' && anchor.label?.tone === 'blocking') return 0.5;
    return PRIORITY[anchor.kind] ?? 6;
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
    const radius = anchor.centre && anchor.radius ? Math.max(16, Math.abs(this.#scene.project([anchor.centre[0], anchor.centre[1] + anchor.radius, anchor.centre[2]]).y - this.#scene.project(anchor.centre).y)) : 14;
    const at = anchor.centre ? this.#scene.project(anchor.centre) : anchor.screen;
    this.#ring.style.setProperty('--x', `${at.x.toFixed(1)}px`);
    this.#ring.style.setProperty('--y', `${at.y.toFixed(1)}px`);
    this.#ring.style.setProperty('--r', `${(radius + 6).toFixed(1)}px`);
    this.#ring.dataset.kind = anchor.kind;
  }

  #placeCard() {
    const key = this.#hover || (document.activeElement === this.#viewport ? this.#focus : '');
    const anchor = this.#layout.anchors.find((item) => item.key === key);
    const card = anchor?.card && (anchor.kind === 'segment' || anchor.kind === 'view' || anchor.kind === 'cause' || (anchor.kind === 'source' && this.#options.picture === 'rings')) ? anchor.card : null;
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
      if (!anchor.focusable || !anchor.screen?.visible) continue;
      const reach = anchor.centre && anchor.radius ? Math.max(22, Math.abs(this.#scene.project([anchor.centre[0], anchor.centre[1] + anchor.radius, anchor.centre[2]]).y - this.#scene.project(anchor.centre).y)) : 18;
      const at = anchor.centre ? this.#scene.project(anchor.centre) : anchor.screen;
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
    this.#setHover(this.#pick(x, y));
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
    let lit = [-1, -1];
    if (anchor?.range) lit = anchor.range;
    if (anchor?.group !== undefined) lit = [anchor.group, anchor.group];
    if (anchor?.kind === 'demand') {
      const index = this.#layout.anchors.filter((item) => item.kind === 'demand').findIndex((item) => item.key === key);
      lit = [index, index];
    }
    if (anchor?.kind === 'segment') lit = [anchor.segment, anchor.segment];
    this.#scene.lit = lit;
    for (const node of this.#nodes.values()) node.dataset.lit = node.dataset.key === key ? 'true' : key ? 'dim' : '';
    const colours = lines.map((line) => {
      const base = line.base ?? line.c;
      line.base = base;
      if (!key || (!line.link && !line.axon)) return base;
      const touches = (line.link ?? line.axon ?? '').split('>').some((end) => end === id) || (anchor?.kind === 'lobe' && false);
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

  // A live event travels the axon of the brain it belongs to.
  #pulse(event) {
    if (this.#options.picture !== 'brain' || this.#reduce.matches) return;
    const name = String(event?.event ?? '');
    const match = EVENT_AXONS.find(([pattern]) => pattern.test(name));
    const path = match ? this.#layout?.axonPath?.(...match[1]) : null;
    if (!path) return;
    this.#scene.spark(path, this.#palette(match[2], 1));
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
