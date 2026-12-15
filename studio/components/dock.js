// The dock: a small bar at the bottom of the main column. It does not repeat the sidebar. It
// holds the way into the command palette and a quick switch between the last places visited,
// so going back and forth between two screens is one click. The keyboard help sits at its end.
//
// On the overview the dock becomes the console of the stage, in three parts: Filters (which
// demands and which time window), the command field with the context of the stage above it, and
// View, a popover with the five pictures as a radio group and the choice of every record or only
// the held. Both popovers close with Escape and give the focus back to their button.

import { h } from '../core/dom.js';
import { href } from '../core/router.js';
import { recent } from '../core/catalog.js';
import { icon } from './icons.js';
import { openPalette, openHelp, MODIFIER } from './palette.js';

const QUICK = 3;
let quick = null;
let help = null;
let filters = null;
let view = null;
let context = null;
let stage = null;

export function mountDock(container) {
  if (!container) return;
  quick = h('ul', { class: 'dock-quick', 'aria-label': 'Recent places' });
  help = h('button', { class: 'button button-icon dock-help', type: 'button', 'aria-label': 'Keyboard shortcuts', 'aria-keyshortcuts': 'Shift+?', data: { kind: 'quiet', tip: 'Shortcuts' }, on: { click: () => openHelp() } }, icon('keyboard'));
  context = h('p', { class: 'dock-context', id: 'dock-context', hidden: true });
  filters = part('filters', 'Filters', 'filter');
  view = part('view', 'View', 'layers');
  container.replaceChildren(h('div', { class: 'dock-inner' },
    filters.root,
    h('div', { class: 'dock-command-wrap' },
      context,
      h('button', { class: 'dock-command', type: 'button', id: 'dock-command', 'aria-label': 'Jump to anything', 'aria-keyshortcuts': 'Control+K Meta+K /', on: { click: () => openPalette() } },
        icon('search'), h('span', { class: 'dock-command-text' }, 'Jump to anything'),
        h('kbd', { class: 'kbd', 'aria-hidden': 'true' }, `${MODIFIER} K`))),
    quick,
    view.root,
    help));
}

/** A part of the stage console: a button that opens its popover above it. */
function part(id, label, glyph) {
  const value = h('span', { class: 'dock-part-value' });
  const button = h('button', {
    class: 'dock-part', type: 'button', id: `dock-${id}`, 'aria-haspopup': 'dialog', 'aria-expanded': 'false', 'aria-controls': `dock-${id}-pop`,
    on: { click: () => toggle(id) },
  }, icon(glyph, { size: 16 }), h('span', { class: 'dock-part-text' }, h('span', { class: 'dock-part-label' }, label), value));
  const pop = h('div', {
    class: 'dock-pop', id: `dock-${id}-pop`, role: 'dialog', 'aria-label': label, hidden: true,
    on: { keydown: (event) => { if (event.key === 'Escape') { event.preventDefault(); event.stopPropagation(); close(id, true); } } },
  });
  const root = h('div', { class: 'dock-part-wrap', hidden: true, data: { part: id } }, pop, button);
  return { root, button, pop, value, built: false };
}

function partOf(id) {
  return id === 'view' ? view : filters;
}

function toggle(id) {
  const target = partOf(id);
  if (target.pop.hidden) return open(id);
  return close(id, true);
}

function open(id) {
  close(id === 'view' ? 'filters' : 'view', false);
  const target = partOf(id);
  target.pop.hidden = false;
  target.button.setAttribute('aria-expanded', 'true');
  (target.pop.querySelector('[role="radio"][aria-checked="true"]') ?? target.pop.querySelector('button'))?.focus();
  setTimeout(() => addEventListener('pointerdown', outside, { once: true }), 0);
}

function close(id, returnFocus) {
  const target = partOf(id);
  if (!target || target.pop.hidden) return;
  target.pop.hidden = true;
  target.button.setAttribute('aria-expanded', 'false');
  if (returnFocus) target.button.focus();
}

function outside(event) {
  for (const id of ['view', 'filters']) {
    const target = partOf(id);
    if (target.root.contains(event.target)) {
      if (!target.pop.hidden) addEventListener('pointerdown', outside, { once: true });
      continue;
    }
    close(id, false);
  }
}

/**
 * A radio group of buttons with a roving focus: the arrows move and choose, Home and End go to the
 * ends, Enter or Space choose and close the popover.
 */
function radios({ label, items, checked, onChoose, className, closeWith }) {
  const group = h('div', { class: className, role: 'radiogroup', 'aria-label': label });
  const buttons = items.map((item) => h('button', {
    class: `${className}-item`, type: 'button', role: 'radio', 'aria-checked': String(item.id === checked), tabindex: item.id === checked ? '0' : '-1',
    data: { value: item.id },
    on: {
      click: () => { onChoose(item.id); if (closeWith) close(closeWith, true); },
      keydown: (event) => {
        const index = buttons.indexOf(event.currentTarget);
        const next = { ArrowRight: index + 1, ArrowDown: index + 1, ArrowLeft: index - 1, ArrowUp: index - 1, Home: 0, End: buttons.length - 1 }[event.key];
        if (next === undefined) return;
        event.preventDefault();
        const target = buttons[(next + buttons.length) % buttons.length];
        target.focus();
        onChoose(target.dataset.value);
      },
    },
  }, item.content ?? item.label));
  group.append(...buttons);
  return group;
}

/** Mark the checked radio of a group without rebuilding it, so the focus stays where it is. */
function check(group, value) {
  for (const button of group.querySelectorAll('[role="radio"]')) {
    const on = button.dataset.value === value;
    button.setAttribute('aria-checked', String(on));
    button.tabIndex = on ? 0 : -1;
  }
}

/** The stage console of the overview, or null to give the dock back to the other views. */
export function setDockStage(config) {
  if (!view) return;
  stage = config;
  const on = Boolean(config);
  view.root.hidden = !on;
  filters.root.hidden = !on;
  context.hidden = !on;
  help.hidden = on;
  if (on) quick.hidden = true;
  document.getElementById('dock')?.toggleAttribute('data-stage', on);
  if (!on) {
    close('view', false);
    close('filters', false);
    return;
  }
  const picture = config.pictures.find((item) => item.id === config.picture);
  context.textContent = config.context;
  view.value.textContent = picture.name;
  filters.value.textContent = config.filtersLabel;
  buildView(config, picture);
  buildFilters(config);
}

function buildView(config, picture) {
  if (!view.built) {
    view.built = true;
    view.current = h('span', { class: 'pop-current' });
    view.count = h('span', { class: 'pop-count' });
    view.total = h('span', { class: 'pop-count' });
    view.meaning = h('p', { class: 'pop-meaning', id: 'dock-view-meaning' });
    view.tiles = radios({
      label: 'Picture', className: 'pop-tiles', checked: config.picture, closeWith: 'view', onChoose: (value) => stage?.onPicture(value),
      items: config.pictures.map((item, index) => ({
        id: item.id,
        content: [h('span', { class: 'pop-key', 'aria-hidden': 'true' }, String(index + 1).padStart(2, '0')), icon(item.icon, { size: 18 }), h('span', { class: 'pop-name' }, item.name)],
      })),
    });
    view.tiles.setAttribute('aria-describedby', 'dock-view-meaning');
    view.records = radios({
      label: 'Records shown', className: 'pop-segment', checked: config.held ? 'held' : 'all', onChoose: (value) => stage?.onHeld(value === 'held'),
      items: [{ id: 'all', label: 'All records' }, { id: 'held', label: 'Held only' }],
    });
    view.pop.append(
      h('div', { class: 'pop-head' }, icon('layers', { size: 16 }), h('h2', { class: 'pop-title' }, 'View'), view.current),
      h('div', { class: 'pop-section' }, h('h3', { class: 'hud-label' }, 'Picture'), view.count),
      view.tiles, view.meaning,
      h('div', { class: 'pop-section' }, h('h3', { class: 'hud-label' }, 'Records shown'), view.total),
      view.records,
      h('p', { class: 'pop-hint' }, `Held means blocking, waiting or failed. ${MODIFIER} H, or Held only under Needs attention, shows only them. Keys 1 to 5 change the picture on the stage.`));
  }
  view.current.textContent = picture.name;
  view.count.textContent = config.demandsCount;
  view.total.textContent = config.recordsTotal;
  view.meaning.textContent = picture.meaning;
  check(view.tiles, config.picture);
  check(view.records, config.held ? 'held' : 'all');
}

function buildFilters(config) {
  if (!filters.built) {
    filters.built = true;
    filters.demands = radios({
      label: 'Demands', className: 'pop-list', checked: config.demandFilter, onChoose: (value) => stage?.onDemandFilter(value),
      items: Object.entries(config.demandFilters).map(([id, label]) => ({ id, label })),
    });
    filters.window = radios({
      label: 'Time window', className: 'pop-segment', checked: config.windowId, onChoose: (value) => stage?.onWindow(value),
      items: Object.entries(config.windows).map(([id, label]) => ({ id, label })),
    });
    filters.pop.append(
      h('div', { class: 'pop-head' }, icon('filter', { size: 16 }), h('h2', { class: 'pop-title' }, 'Filters')),
      h('div', { class: 'pop-section' }, h('h3', { class: 'hud-label' }, 'Demands')), filters.demands,
      h('div', { class: 'pop-section' }, h('h3', { class: 'hud-label' }, 'Time window')), filters.window,
      h('p', { class: 'pop-hint' }, 'The window keeps the records with a time inside it; tasks, decisions and checks have none and always show.'));
  }
  check(filters.demands, config.demandFilter);
  check(filters.window, config.windowId);
}

/** Show the recent places other than the one on screen. */
export function showDockRoute(route, placeKey) {
  if (!quick) return;
  if (route.view !== 'overview') setDockStage(null);
  const places = recent().filter((place) => place.key !== placeKey).slice(0, QUICK);
  quick.replaceChildren(...places.map((place) => h('li', null,
    h('a', { class: 'dock-place', href: href(place.view, place.params) },
      icon(place.view, { size: 14 }), h('span', { class: 'dock-place-text' }, place.short ?? place.title)))));
  quick.hidden = !places.length || Boolean(stage && route.view === 'overview');
}
