// The game panel around the views. On a wide screen: a rail of areas on the left, each with a
// flyout of its views; the views of the current area as tabs over the main column; a small map
// of the brain in a corner; a status strip at the foot of the device with the dock in its middle.
// On a narrow screen: a bar of areas at the bottom, each opening its views as a sheet. On every
// screen: a quick switch wheel, held open with the Backquote key or a long press on the logo.
//
// Everything here only navigates: it reads the address and the counts the shell gives it, and it
// writes nothing but the address.

import { h, s } from '../core/dom.js';
import { href, navigate, current } from '../core/router.js';
import { onEvents, recentEvents, connectionState } from '../core/events.js';
import { AREAS, NAMES, areaOf } from '../views/registry.js';
import { brainPlaces } from './pictures.js';
import { icon } from './icons.js';
import { modal, layerOpen } from './controls.js';

const WIDE = matchMedia('(min-width: 64rem)');
const REDUCE = matchMedia('(prefers-reduced-motion: reduce)');
const LAST_KEY = 'asdd-studio-area-views';
const MAP_KEY = 'asdd-studio-minimap';

let nav = null;
let counts = new Map();
let linkParams = () => ({});
let route = { view: 'overview', params: {} };

/* ------------------------------------------------------------------ */
/* Memory: the last view opened in each area, so an area opens where the owner left it.        */
/* ------------------------------------------------------------------ */

function lastViews() {
  try {
    return JSON.parse(sessionStorage.getItem(LAST_KEY) ?? '{}');
  } catch {
    return {};
  }
}

function rememberView(view) {
  const last = lastViews();
  last[areaOf(view).id] = view;
  try { sessionStorage.setItem(LAST_KEY, JSON.stringify(last)); } catch { /* the memory lasts this page */ }
}

function entryOf(area) {
  const last = lastViews()[area.id];
  return area.views.some(([id]) => id === last) ? last : area.views[0][0];
}

function targetOf(view) {
  return href(view, view === 'overview' ? {} : linkParams(view));
}

/** Open an area at the view the owner last used in it. */
export function openArea(id) {
  const area = AREAS.find((item) => item.id === id);
  if (!area) return;
  const view = entryOf(area);
  navigate(view, view === 'overview' ? {} : linkParams(view));
}

/** Move to the previous or the next view of the current area, as Q and E do. */
export function stepInArea(by) {
  const area = areaOf(route.view);
  const index = area.views.findIndex(([id]) => id === route.view);
  const [next] = area.views[(Math.max(0, index) + by + area.views.length) % area.views.length];
  navigate(next, next === 'overview' ? {} : linkParams(next));
}

function waitsOf(area) {
  const found = area.views.map(([id]) => counts.get(id)).filter((count) => count && count.waits !== false);
  if (!found.length) return null;
  const value = found.reduce((sum, item) => sum + (item.value ?? 1), 0);
  return { value, tone: found.some((item) => item.tone === 'negative') ? 'negative' : 'attention', label: found.map((item) => item.label).join(', ') };
}

function countBadge(id) {
  const count = counts.get(id);
  if (!count) return null;
  return h('span', { class: 'nav-count', data: { tone: count.tone } }, h('span', { 'aria-hidden': 'true' }, count.text), h('span', { class: 'sr-only' }, `, ${count.label}`));
}

function keycaps(...keys) {
  return h('span', { class: 'keycaps', 'aria-hidden': 'true' }, keys.map((key) => h('kbd', { class: 'kbd' }, key)));
}

/* ------------------------------------------------------------------ */
/* The rail                                                            */
/* ------------------------------------------------------------------ */

const folded = () => WIDE.matches && document.body.dataset.rail === 'folded';
let closeTimer = 0;

function areaItem(area) {
  const here = area.id === areaOf(route.view).id;
  const waits = waitsOf(area);
  const roving = folded() ? '-1' : null;
  const button = h('a', {
    class: 'area-button', id: `area-${area.id}`, href: targetOf(entryOf(area)), 'aria-keyshortcuts': `G ${area.key.toUpperCase()}`,
    'aria-describedby': waits ? `area-${area.id}-waits` : null, data: { area: area.id },
  },
  icon(`area-${area.id}`, { size: 22, className: 'area-icon' }),
  h('span', { class: 'area-name' }, area.title),
  keycaps('G', area.key.toUpperCase()),
  waits ? h('span', { class: 'area-badge', data: { tone: waits.tone }, 'aria-hidden': 'true' }, String(waits.value)) : null,
  waits ? h('span', { class: 'sr-only', id: `area-${area.id}-waits` }, waits.label) : null);
  const flyout = h('div', { class: 'area-flyout', id: `flyout-${area.id}`, data: { area: area.id } },
    h('p', { class: 'flyout-head', 'aria-hidden': 'true' }, h('span', { class: 'area-dot' }), h('span', { class: 'flyout-title' }, area.title), keycaps('G', area.key.toUpperCase())),
    h('ul', { class: 'flyout-list', 'aria-label': `${area.title} views` }, area.views.map(([id, title], index) => h('li', null,
      h('a', {
        class: 'nav-link', href: targetOf(id), 'aria-current': id === route.view ? 'page' : null, tabindex: roving, data: { view: id },
      }, icon(id, { className: 'nav-icon' }), h('span', { class: 'nav-text' }, title), countBadge(id),
      index < 9 ? h('kbd', { class: 'kbd nav-key', 'aria-hidden': 'true' }, String(index + 1)) : null)))));
  return h('li', {
    class: 'area', data: { area: area.id, current: here ? 'true' : null, open: 'false' },
    on: {
      pointerenter: () => { clearTimeout(closeTimer); if (folded()) openFlyout(area.id); },
      pointerleave: () => { if (folded()) closeTimer = setTimeout(() => closeFlyouts(), 220); },
    },
  }, button, flyout);
}

/** Draw the rail into the sidebar, keeping its scroll. */
export function renderRail() {
  route = current();
  const old = nav.querySelector('.nav-views');
  const scroll = old?.scrollTop ?? 0;
  const views = h('div', { class: 'nav-views' }, h('ul', { class: 'areas', 'aria-label': 'Areas' }, AREAS.map(areaItem)));
  old?.remove();
  nav.append(views);
  views.scrollTop = scroll;
}

function openFlyout(id, { focus = null } = {}) {
  clearTimeout(closeTimer);
  for (const item of nav.querySelectorAll('.area')) item.dataset.open = String(item.dataset.area === id);
  const item = nav.querySelector(`.area[data-area="${id}"]`);
  const flyout = item?.querySelector('.area-flyout');
  if (!item || !flyout) return;
  const box = item.querySelector('.area-button').getBoundingClientRect();
  const height = flyout.offsetHeight;
  flyout.style.setProperty('--x', `${Math.round(box.right + 10)}px`);
  flyout.style.setProperty('--y', `${Math.round(Math.max(8, Math.min(box.top - 6, innerHeight - height - 12)))}px`);
  if (focus === 'first') flyout.querySelector('.nav-link')?.focus();
  if (focus === 'last') [...flyout.querySelectorAll('.nav-link')].at(-1)?.focus();
}

function closeFlyouts() {
  clearTimeout(closeTimer);
  for (const item of nav?.querySelectorAll('.area[data-open="true"]') ?? []) item.dataset.open = 'false';
}

function onRailKey(event) {
  const item = event.target.closest?.('.area');
  if (!item) return;
  const button = item.querySelector('.area-button');
  const links = [...item.querySelectorAll('.nav-link')];
  const digit = /^[1-9]$/.test(event.key) && !event.ctrlKey && !event.metaKey && !event.altKey ? Number(event.key) - 1 : -1;
  if (digit >= 0 && links[digit]) {
    event.preventDefault();
    links[digit].click();
    return;
  }
  if (!folded()) {
    // Unfolded rail or drawer: one list, arrows walk every link in order.
    const all = [...nav.querySelectorAll('.area-button, .nav-link')];
    const index = all.indexOf(event.target);
    const move = { ArrowDown: index + 1, ArrowUp: index - 1, Home: 0, End: all.length - 1 }[event.key];
    if (index === -1 || move === undefined) return;
    event.preventDefault();
    all[(move + all.length) % all.length].focus();
    return;
  }
  const buttons = [...nav.querySelectorAll('.area-button')];
  if (event.target === button) {
    const index = buttons.indexOf(button);
    const move = { ArrowDown: index + 1, ArrowUp: index - 1, Home: 0, End: buttons.length - 1 }[event.key];
    if (move !== undefined) {
      event.preventDefault();
      closeFlyouts();
      buttons[(move + buttons.length) % buttons.length].focus();
      return;
    }
    if (event.key === 'ArrowRight') {
      event.preventDefault();
      openFlyout(item.dataset.area, { focus: 'first' });
      return;
    }
    if (event.key === 'Escape' && item.dataset.open === 'true') {
      event.preventDefault();
      event.stopPropagation();
      closeFlyouts();
    }
    return;
  }
  const index = links.indexOf(event.target);
  if (index === -1) return;
  const move = { ArrowDown: index + 1, ArrowUp: index - 1, Home: 0, End: links.length - 1 }[event.key];
  if (move !== undefined) {
    event.preventDefault();
    links[(move + links.length) % links.length].focus();
    return;
  }
  if (event.key === 'ArrowLeft' || event.key === 'Escape') {
    event.preventDefault();
    event.stopPropagation();
    button.focus();
    closeFlyouts();
  }
}

/* ------------------------------------------------------------------ */
/* The tabs of the area                                                */
/* ------------------------------------------------------------------ */

let tabs = null;
let indicator = null;
let shownArea = '';

export function renderTabs() {
  const area = areaOf(route.view);
  const show = route.view !== 'overview';
  tabs.hidden = !show;
  document.body.dataset.area = area.id;
  if (!show) return;
  const list = h('ul', { class: 'area-tab-list' }, area.views.map(([id, title]) => h('li', null,
    h('a', {
      class: 'area-tab', href: targetOf(id), 'aria-current': id === route.view ? 'page' : null, tabindex: id === route.view ? '0' : '-1', data: { view: id },
      on: { keydown: onTabKey },
    }, icon(id, { size: 14 }), h('span', null, title), countBadge(id)))));
  const sameArea = shownArea === area.id;
  shownArea = area.id;
  tabs.setAttribute('aria-label', `${area.title} views`);
  tabs.replaceChildren(
    h('span', { class: 'area-tabs-head', 'aria-hidden': 'true' }, h('span', { class: 'area-dot' }), area.title),
    h('div', { class: 'area-tab-track' }, list, indicator),
    h('p', { class: 'area-tabs-keys', 'aria-hidden': 'true' }, h('kbd', { class: 'kbd' }, 'Q'), h('kbd', { class: 'kbd' }, 'E'), h('span', null, 'switch')));
  requestAnimationFrame(() => placeIndicator(sameArea && !REDUCE.matches));
}

function placeIndicator(animate) {
  const tab = tabs.querySelector('.area-tab[aria-current="page"]');
  if (!tab) return;
  indicator.dataset.animate = String(animate);
  indicator.style.setProperty('--x', `${tab.offsetLeft}px`);
  indicator.style.setProperty('--w', `${tab.offsetWidth}px`);
}

function onTabKey(event) {
  const all = [...tabs.querySelectorAll('.area-tab')];
  const index = all.indexOf(event.currentTarget);
  const move = { ArrowRight: index + 1, ArrowLeft: index - 1, Home: 0, End: all.length - 1 }[event.key];
  if (move === undefined) return;
  event.preventDefault();
  const next = all[(move + all.length) % all.length];
  for (const tab of all) tab.tabIndex = tab === next ? 0 : -1;
  next.focus();
}

/* ------------------------------------------------------------------ */
/* The bar of areas on narrow screens, and the sheet of an area         */
/* ------------------------------------------------------------------ */

let bar = null;
const PHONE_AREAS = new Set(['overview', 'demand', 'controls', 'diagnostics']);

function renderBar() {
  const here = areaOf(route.view).id;
  const items = AREAS.map((area) => {
    const waits = waitsOf(area);
    const content = [icon(`area-${area.id}`, { size: 20 }), h('span', { class: 'hud-bar-name' }, area.title),
      waits ? h('span', { class: 'area-badge', data: { tone: waits.tone }, 'aria-hidden': 'true' }, String(waits.value)) : null];
    const control = area.id === 'overview'
      ? h('a', { class: 'hud-bar-item', href: href('overview'), 'aria-current': route.view === 'overview' ? 'page' : null, data: { area: area.id, current: here === area.id ? 'true' : null } }, content)
      : h('button', {
        class: 'hud-bar-item', type: 'button', 'aria-haspopup': 'dialog', data: { area: area.id, current: here === area.id ? 'true' : null },
        'aria-label': waits ? `${area.title}, ${waits.label}` : null, on: { click: () => openSheet(area) },
      }, content);
    return h('li', { data: { phone: PHONE_AREAS.has(area.id) ? 'true' : 'false' } }, control);
  });
  const more = bar.querySelector('#nav-toggle');
  bar.querySelector('.hud-bar-list')?.remove();
  bar.prepend(h('ul', { class: 'hud-bar-list' }, items));
  if (more) bar.append(more);
}

function openSheet(area) {
  const title = `sheet-${area.id}`;
  const close = () => done();
  const links = area.views.map(([id, name]) => h('li', null,
    h('a', { class: 'nav-link sheet-link', href: targetOf(id), 'aria-current': id === route.view ? 'page' : null, data: { view: id }, on: { click: close } },
      icon(id, { className: 'nav-icon' }), h('span', { class: 'nav-text' }, name), countBadge(id))));
  const closeButton = h('button', { class: 'button button-icon', type: 'button', 'aria-label': `Close ${area.title}`, data: { kind: 'quiet' }, on: { click: close } }, icon('close'));
  const panel = h('div', { class: 'sheet area-sheet', role: 'dialog', 'aria-modal': 'true', 'aria-labelledby': title, data: { area: area.id } },
    h('div', { class: 'sheet-head' }, h('h2', { class: 'sheet-title', id: title }, h('span', { class: 'area-dot' }), area.title), closeButton),
    h('ul', { class: 'sheet-list' }, links));
  const first = panel.querySelector('[aria-current="page"]') ?? panel.querySelector('.sheet-link');
  const done = modal(panel, { focus: first });
}

/* ------------------------------------------------------------------ */
/* The quick switch wheel                                              */
/* ------------------------------------------------------------------ */

let wheel = null;

/** Open the wheel of areas. held: it closes and goes when the Backquote key is released. */
export function openWheel({ held = false } = {}) {
  if (wheel || layerOpen()) return;
  const here = areaOf(current().view).id;
  const opened = performance.now();
  let chosen = here;
  let moved = false;
  const items = AREAS.map((area, index) => {
    const angle = (index / AREAS.length) * 360 - 90;
    const item = h('button', {
      class: 'wheel-item', type: 'button', role: 'radio', 'aria-checked': String(area.id === here), tabindex: area.id === here ? '0' : '-1',
      data: { area: area.id },
      on: { click: () => go(area.id), focus: () => choose(area.id, false) },
    }, icon(`area-${area.id}`, { size: 22 }), h('span', { class: 'wheel-name' }, area.title), h('kbd', { class: 'kbd', 'aria-hidden': 'true' }, area.key.toUpperCase()));
    item.style.setProperty('--angle', `${angle}deg`);
    return item;
  });
  const centreName = h('span', { class: 'wheel-centre-name' });
  const centreViews = h('span', { class: 'wheel-centre-views' });
  const ring = h('div', { class: 'wheel-ring', role: 'radiogroup', 'aria-label': 'Areas', on: { keydown: onKey } }, items);
  const panel = h('div', { class: 'wheel', role: 'dialog', 'aria-modal': 'true', 'aria-labelledby': 'wheel-title', data: { held: String(held) } },
    h('h2', { class: 'sr-only', id: 'wheel-title' }, 'Quick switch'),
    ring,
    h('div', { class: 'wheel-centre', 'aria-hidden': 'true' }, centreName, centreViews,
      h('span', { class: 'wheel-hint' }, held ? 'Release to go, Esc to stay' : 'Enter to go, Esc to stay')));
  function choose(id, focus = true) {
    chosen = id;
    for (const item of items) {
      const on = item.dataset.area === id;
      item.setAttribute('aria-checked', String(on));
      item.tabIndex = on ? 0 : -1;
      if (on && focus && document.activeElement !== item) item.focus({ preventScroll: true });
    }
    const area = AREAS.find((entry) => entry.id === id);
    centreName.textContent = area.title;
    centreViews.textContent = area.views.map(([, title]) => title).join(' · ');
    panel.dataset.area = id;
  }
  function onKey(event) {
    const index = AREAS.findIndex((area) => area.id === chosen);
    const step = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[event.key];
    if (step) {
      event.preventDefault();
      moved = true;
      choose(AREAS[(index + step + AREAS.length) % AREAS.length].id);
      return;
    }
    if (event.key === 'Enter' || event.key === ' ') {
      event.preventDefault();
      go(chosen);
      return;
    }
    const byKey = AREAS.find((area) => area.key === event.key.toLowerCase());
    if (byKey && !event.ctrlKey && !event.metaKey && !event.altKey) {
      event.preventDefault();
      go(byKey.id);
    }
  }
  function onPointer(event) {
    const box = ring.getBoundingClientRect();
    const dx = event.clientX - (box.left + box.width / 2);
    const dy = event.clientY - (box.top + box.height / 2);
    if (Math.hypot(dx, dy) < box.width * 0.16) return;
    const angle = (Math.atan2(dy, dx) * 180) / Math.PI + 90;
    const index = Math.round((((angle % 360) + 360) % 360) / (360 / AREAS.length)) % AREAS.length;
    moved = true;
    choose(AREAS[index].id);
  }
  function onRelease(event) {
    if (event.code !== 'Backquote' && event.key !== '`') return;
    // A tap leaves the wheel open for the keyboard; a hold goes where it points when released.
    if (!moved && performance.now() - opened < 320) return;
    go(chosen);
  }
  function go(id) {
    const close = wheel?.close;
    wheel = null;
    removeEventListener('keyup', onRelease);
    close?.({ restore: false });
    openArea(id);
  }
  choose(here, false);
  const close = modal(panel, { focus: items.find((item) => item.dataset.area === here), onClose: () => { wheel = null; removeEventListener('keyup', onRelease); } });
  panel.parentElement?.addEventListener('pointermove', onPointer);
  addEventListener('keyup', onRelease);
  wheel = { close };
}

function wireWheel() {
  addEventListener('keydown', (event) => {
    if (event.code !== 'Backquote' && event.key !== '`') return;
    if (event.repeat || event.ctrlKey || event.metaKey || event.altKey || layerOpen()) return;
    const target = event.target;
    if (target instanceof HTMLElement && (target.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(target.tagName) || target.getAttribute('role') === 'combobox')) return;
    event.preventDefault();
    openWheel({ held: true });
  });
  // A long press on the logo opens the wheel on a touch screen.
  const brand = document.querySelector('.brand');
  let timer = 0;
  let fired = false;
  brand?.addEventListener('pointerdown', (event) => {
    if (event.pointerType !== 'touch') return;
    fired = false;
    timer = setTimeout(() => { fired = true; openWheel(); }, 480);
  });
  for (const type of ['pointerup', 'pointercancel', 'pointerleave']) brand?.addEventListener(type, () => clearTimeout(timer));
  brand?.addEventListener('click', (event) => { if (fired) event.preventDefault(); });
  brand?.addEventListener('contextmenu', (event) => { if (fired) event.preventDefault(); });
}

/* ------------------------------------------------------------------ */
/* The minimap: the brain from the side, with "you are here"            */
/* ------------------------------------------------------------------ */

let minimap = null;

// Folded by default, so it never covers a table; the Map button of the strip opens it and the
// choice is remembered.
function mapOpen() {
  try {
    return localStorage.getItem(MAP_KEY) === 'open';
  } catch {
    return false;
  }
}

let mapToggle = null;

function setMap(open) {
  try { localStorage.setItem(MAP_KEY, open ? 'open' : 'closed'); } catch { /* lasts this page */ }
  renderMap();
  if (!open) mapToggle?.focus();
}

function renderMap() {
  const show = route.view !== 'overview';
  const open = show && mapOpen();
  minimap.hidden = !open;
  mapToggle.hidden = !show;
  mapToggle.setAttribute('aria-expanded', String(open));
  document.body.dataset.minimap = !show ? 'none' : open ? 'open' : 'closed';
  // Closed, the map keeps its last picture so it can fade out with it.
  if (!open) return;
  scheduleClear();
  const places = brainPlaces();
  const points = Object.entries(places).map(([id, [x, y, z]]) => ({ id, x: -z * 0.92 + x * 0.32, y: -y * 0.86 - x * 0.04 }));
  const xs = points.map((point) => point.x);
  const ys = points.map((point) => point.y);
  const [minX, maxX, minY, maxY] = [Math.min(...xs), Math.max(...xs), Math.min(...ys), Math.max(...ys)];
  const at = (point) => [12 + ((point.x - minX) / (maxX - minX)) * 136, 10 + ((point.y - minY) / (maxY - minY)) * 78];
  const centre = at(points.find((point) => point.id === 'overview'));
  const here = NAMES.get(route.view);
  const nodes = points.map((point) => {
    const [cx, cy] = at(point);
    const count = counts.get(point.id);
    return s('g', { class: 'minimap-node', data: { area: NAMES.get(point.id)?.area, here: point.id === route.view ? 'true' : null, tone: count?.tone ?? null }, on: { click: () => navigate(point.id, point.id === 'overview' ? {} : linkParams(point.id)) } },
      s('line', { x1: centre[0].toFixed(1), y1: centre[1].toFixed(1), x2: cx.toFixed(1), y2: cy.toFixed(1), class: 'minimap-axon' }),
      s('circle', { cx: cx.toFixed(1), cy: cy.toFixed(1), r: point.id === route.view ? '4' : '2.6', class: 'minimap-dot' }),
      point.id === route.view ? s('circle', { cx: cx.toFixed(1), cy: cy.toFixed(1), r: '8', class: 'minimap-here' }) : null);
  });
  const hide = h('button', { class: 'minimap-toggle', type: 'button', 'aria-label': 'Hide the map', 'aria-controls': 'minimap', on: { click: () => setMap(false) } }, icon('chevron-down', { size: 14 }));
  minimap.replaceChildren(
    h('div', { class: 'minimap-head' }, h('span', { class: 'hud-label' }, 'Map'), h('span', { class: 'minimap-here-name' }, h('span', { class: 'sr-only' }, 'You are here: '), here?.title ?? ''), hide),
    s('svg', { viewBox: '0 0 160 98', 'aria-hidden': 'true', focusable: 'false', class: 'minimap-svg' },
      s('ellipse', { cx: '74', cy: '40', rx: '64', ry: '34', class: 'minimap-shell' }),
      s('ellipse', { cx: '118', cy: '76', rx: '20', ry: '11', class: 'minimap-shell' }),
      nodes));
}

/* ------------------------------------------------------------------ */
/* The status strip                                                    */
/* ------------------------------------------------------------------ */

let stripLive = null;
let stripTicker = null;
const STATE_LABEL = { live: 'Live', connecting: 'Connecting', reconnecting: 'Reconnecting', offline: 'Offline', snapshot: 'Report snapshot' };
const STATE_TONE = { live: 'positive', connecting: 'neutral', reconnecting: 'attention', offline: 'negative', snapshot: 'neutral' };

function now() {
  return new Date().toTimeString().slice(0, 8);
}

function showLive(state = connectionState()) {
  stripLive.replaceChildren(
    h('span', { class: 'strip-dot', data: { tone: STATE_TONE[state] ?? 'neutral' } }),
    h('span', { class: 'strip-state' }, STATE_LABEL[state] ?? state),
    h('span', { class: 'strip-clock' }, now()),
    h('span', { class: 'strip-hint' }, h('kbd', { class: 'kbd' }, '`'), 'Switch'));
}

function showTicker(event) {
  if (!event) {
    stripTicker.replaceChildren(h('span', { class: 'strip-quiet' }, 'No event yet'));
    return;
  }
  const at = event.at ? new Date(event.at) : null;
  stripTicker.replaceChildren(
    h('span', { class: 'strip-event' }, event.event ?? event.type ?? 'event'),
    event.demand ? h('span', null, event.demand) : null,
    at && !Number.isNaN(at.getTime()) ? h('span', null, at.toTimeString().slice(0, 8)) : null);
}

/* The map never covers a Scroll right button of a region: it rises above the lowest one it would
   sit on, and folds to its head when the main column has no room for that. */
let clearing = 0;
let mapHeight = 0;
function clearMap() {
  clearing = 0;
  if (!minimap || minimap.hidden || !minimap.isConnected) return;
  const main = document.getElementById('main')?.getBoundingClientRect();
  const lifted = Number(minimap.dataset.lift || 0);
  // Read from the layout, not from the screen, so the rise of its opening does not count.
  const origin = minimap.offsetParent?.getBoundingClientRect();
  if (!main || !origin || !minimap.offsetWidth) return;
  const left = origin.left + minimap.offsetLeft;
  if (minimap.dataset.compact !== 'true') mapHeight = minimap.offsetHeight;
  const box = { left, right: left + minimap.offsetWidth, bottom: origin.top + minimap.offsetTop + minimap.offsetHeight, height: mapHeight || minimap.offsetHeight };
  const buttons = [...document.querySelectorAll('.sideways-button:not([hidden])')]
    .map((button) => button.getBoundingClientRect())
    .filter((rect) => rect.width && rect.right > box.left && rect.left < box.right && rect.top < main.bottom && rect.bottom > main.top)
    .sort((one, other) => other.bottom - one.bottom);
  const place = (compact) => {
    const height = compact ? minimap.querySelector('.minimap-head')?.offsetHeight + 16 : box.height;
    const bottom = box.bottom + lifted;
    const lift = buttons.reduce((most, rect) => (rect.top < bottom - most && rect.bottom > bottom - most - height ? Math.max(most, bottom - rect.top + 8) : most), 0);
    return { lift, fits: bottom - lift - height >= main.top + 8 };
  };
  // A small step up keeps the whole map; a long one would float it over the middle of the view,
  // so the map folds to its head in the corner instead.
  const full = place(false);
  const folded = place(true);
  const compact = (!full.fits || full.lift > 48) && folded.fits && folded.lift < full.lift ? folded : null;
  const chosen = compact ?? full;
  minimap.dataset.lift = String(Math.round(chosen.lift));
  minimap.style.setProperty('--map-lift', `${Math.round(chosen.lift)}px`);
  if (compact) minimap.dataset.compact = 'true';
  if (!compact) delete minimap.dataset.compact;
}

function scheduleClear() {
  if (!clearing) clearing = requestAnimationFrame(clearMap);
}

/* ------------------------------------------------------------------ */
/* Mount and update                                                    */
/* ------------------------------------------------------------------ */

export function mountHud({ navElement }) {
  nav = navElement;
  tabs = document.getElementById('area-tabs');
  indicator = h('span', { class: 'area-tab-indicator', 'aria-hidden': 'true' });
  bar = document.getElementById('hud-bar');
  minimap = document.getElementById('minimap');
  stripLive = document.getElementById('strip-live');
  stripTicker = document.getElementById('strip-ticker');
  mapToggle = h('button', {
    class: 'strip-button', type: 'button', id: 'map-toggle', 'aria-controls': 'minimap', 'aria-expanded': 'false',
    on: { click: () => setMap(!mapOpen()) },
  }, icon('map', { size: 14 }), h('span', null, 'Map'));
  const right = h('aside', { class: 'strip-right', 'aria-label': 'Map' });
  stripTicker.replaceWith(right);
  right.append(mapToggle, stripTicker);
  // The map floats over the device above the strip: its height is the room the map leaves.
  const strip = document.getElementById('strip');
  const device = strip?.closest('.device');
  if (strip && device && typeof ResizeObserver !== 'undefined') {
    new ResizeObserver(() => {
      device.style.setProperty('--strip-room', `${strip.offsetHeight}px`);
      scheduleClear();
    }).observe(strip);
  }
  addEventListener('scroll', scheduleClear, { capture: true, passive: true });
  addEventListener('resize', scheduleClear);
  document.addEventListener('asdd:sideways', scheduleClear);
  nav.addEventListener('keydown', onRailKey);
  nav.addEventListener('focusin', (event) => {
    const item = event.target.closest?.('.area');
    if (item && folded()) openFlyout(item.dataset.area);
  });
  nav.addEventListener('focusout', (event) => {
    if (!folded()) return;
    const item = event.target.closest?.('.area');
    if (item && !item.contains(event.relatedTarget)) closeFlyouts();
  });
  addEventListener('resize', closeFlyouts);
  WIDE.addEventListener('change', () => renderRail());
  wireWheel();
  showLive();
  showTicker(recentEvents()[0]);
  setInterval(() => {
    const clock = stripLive.querySelector('.strip-clock');
    if (clock && document.visibilityState === 'visible') clock.textContent = now();
  }, 1000);
  onEvents((kind, payload) => {
    if (kind === 'state') showLive(payload);
    if (kind === 'event') showTicker(payload);
  });
}

/** Show the route: the rail, the tabs, the bar of areas and the map follow it. */
export function showHud(next, { counts: given, linkParams: params } = {}) {
  route = next;
  if (given) counts = given;
  if (params) linkParams = params;
  rememberView(next.view);
  closeFlyouts();
  renderRail();
  renderTabs();
  renderBar();
  renderMap();
}

/** The counts changed: redraw what shows them. */
export function showCounts(given) {
  counts = given;
  renderRail();
  renderTabs();
  renderBar();
  renderMap();
}
