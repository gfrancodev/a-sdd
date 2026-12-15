// The command palette and the sheet of shortcuts. The palette jumps to any view, and to any
// demand, task, decision, evidence record, debug session, capture or gate the client already
// loaded, with a fuzzy match and the recent places first. It never asks the server for anything.
// Both are modal layers: Escape closes them and the focus returns where it was.

import { h } from '../core/dom.js';
import { href, navigate } from '../core/router.js';
import { catalog, recent } from '../core/catalog.js';
import { NAMES, ORDER as VIEW_ORDER } from '../views/registry.js';
import { icon } from './icons.js';
import { modal, layerOpen } from './controls.js';

const LIMIT = 40;
const ON_MAC = /Mac|iPhone|iPad/.test(navigator.platform || navigator.userAgent);
export const MODIFIER = ON_MAC ? 'Cmd' : 'Ctrl';

function viewEntries() {
  return [...NAMES.values()].map((entry) => ({ key: `view:${entry.id}`, kind: entry.group, title: entry.title, id: '', icon: entry.id, view: entry.id, params: {} }));
}

function itemEntries() {
  return catalog().map((item) => ({ key: `item:${item.id}`, kind: item.kind, title: item.title || item.id, id: item.id, icon: item.view, view: item.view, params: item.params }));
}

/**
 * Score text against a query: every character of the query in order, closer together and at
 * the start of words scoring higher. Returns -1 when the query is not a subsequence.
 */
export function fuzzy(query, text) {
  const needle = query.toLowerCase().replace(/\s+/g, '');
  const hay = text.toLowerCase();
  if (!needle) return 0;
  const direct = hay.indexOf(query.toLowerCase().trim());
  if (direct !== -1) return 1000 - direct + (direct === 0 || /[\s/:-]/.test(hay[direct - 1]) ? 200 : 0);
  let score = 0;
  let from = 0;
  let last = -2;
  for (const char of needle) {
    const at = hay.indexOf(char, from);
    if (at === -1) return -1;
    score += at === last + 1 ? 12 : 1;
    if (at === 0 || /[\s/:-]/.test(hay[at - 1])) score += 8;
    last = at;
    from = at + 1;
  }
  return score - Math.min(hay.length, 80) / 20;
}

function results(query) {
  const past = recent().map((place) => ({ ...place, recent: true }));
  if (!query.trim()) {
    const seen = new Set(past.map((item) => item.key));
    return [...past, ...viewEntries().filter((item) => !seen.has(item.key))].slice(0, LIMIT);
  }
  const pool = new Map();
  for (const item of [...past, ...viewEntries(), ...itemEntries()]) if (!pool.has(item.key)) pool.set(item.key, item);
  return [...pool.values()]
    .map((item) => {
      const byId = item.id ? fuzzy(query, item.id) : -1;
      const best = Math.max(fuzzy(query, `${item.id} ${item.title}`), fuzzy(query, `${item.kind} ${item.title}`), byId < 0 ? -1 : byId + 50);
      // A view whose name matches outranks an item that only mentions it: "tasks" means the view.
      return { item, score: best < 0 ? best : best + (item.recent ? 60 : 0) + (item.id ? 0 : 150) };
    })
    .filter((entry) => entry.score >= 0)
    .sort((left, right) => right.score - left.score)
    .slice(0, LIMIT)
    .map((entry) => entry.item);
}

/** Open the palette. initial is text already typed. */
export function openPalette(initial = '') {
  let found = [];
  let active = 0;
  const input = h('input', {
    class: 'palette-input', id: 'palette-input', type: 'text', role: 'combobox', autocomplete: 'off', spellcheck: 'false',
    'aria-autocomplete': 'list', 'aria-expanded': 'true', 'aria-controls': 'palette-list', 'aria-label': 'Go to a view, demand, task, decision, evidence, session or capture',
    placeholder: 'Go to a view, demand, task, decision, evidence...', value: initial,
  });
  const list = h('div', { class: 'palette-list', id: 'palette-list', role: 'listbox', 'aria-label': 'Places' });
  const count = h('p', { class: 'sr-only', role: 'status', 'aria-live': 'polite' });
  const panel = h('div', { class: 'palette', role: 'dialog', 'aria-modal': 'true', 'aria-label': 'Command palette' },
    h('div', { class: 'palette-field' }, icon('search', { size: 18 }), input, h('kbd', { class: 'kbd' }, 'Esc')),
    list,
    h('div', { class: 'palette-foot', 'aria-hidden': 'true' },
      h('span', null, h('kbd', { class: 'kbd' }, icon('arrow-up', { size: 12 })), h('kbd', { class: 'kbd' }, icon('arrow-down', { size: 12 })), ' move'),
      h('span', null, h('kbd', { class: 'kbd' }, icon('enter', { size: 12 })), ' open'),
      h('span', null, h('kbd', { class: 'kbd' }, '?'), ' shortcuts')),
    count);

  function paint() {
    input.setAttribute('aria-activedescendant', found.length ? `palette-option-${active}` : '');
    if (!found.length) input.removeAttribute('aria-activedescendant');
    const groups = [];
    found.forEach((item, index) => {
      const name = item.recent ? 'Recent' : input.value.trim() ? 'Matches' : 'Views';
      if (groups.at(-1)?.name !== name) groups.push({ name, rows: [] });
      groups.at(-1).rows.push(h('div', {
        class: 'palette-option', role: 'option', id: `palette-option-${index}`, 'aria-selected': String(index === active),
        on: { mousedown: (event) => event.preventDefault(), click: () => go(item), pointermove: () => { if (active !== index) { active = index; paint(); } } },
      },
      h('span', { class: 'palette-icon' }, icon(item.icon, { size: 16 }) ?? icon('arrow-right', { size: 16 })),
      h('span', { class: 'palette-title' }, item.id ? h('span', { class: 'palette-id' }, item.id) : null, h('span', null, item.title)),
      h('span', { class: 'palette-kind' }, item.recent ? icon('history', { size: 14 }) : null, item.kind)));
    });
    list.replaceChildren(...groups.map((group, index) => h('div', { class: 'palette-section', role: 'group', 'aria-labelledby': `palette-group-${index}` },
      h('div', { class: 'palette-group', id: `palette-group-${index}` }, group.name), group.rows)));
    if (!groups.length) list.replaceChildren(h('div', { class: 'palette-empty', role: 'presentation' }, 'Nothing loaded matches. Open the view that lists it, then search again.'));
    count.textContent = `${found.length} ${found.length === 1 ? 'place' : 'places'}`;
    list.querySelector('[aria-selected="true"]')?.scrollIntoView({ block: 'nearest' });
  }

  function refresh() {
    found = results(input.value);
    active = 0;
    paint();
  }

  function go(item) {
    close();
    navigate(item.view, item.params);
  }

  input.addEventListener('input', refresh);
  input.addEventListener('keydown', (event) => {
    const steps = { ArrowDown: active + 1, ArrowUp: active - 1, PageDown: active + 8, PageUp: active - 8 };
    if (steps[event.key] !== undefined && found.length) {
      event.preventDefault();
      active = (steps[event.key] + found.length) % found.length;
      paint();
      return;
    }
    if (event.key === 'Enter' && found[active]) {
      event.preventDefault();
      go(found[active]);
      return;
    }
    if (event.key === 'Tab') event.preventDefault();
  });
  const close = modal(panel, { focus: input });
  input.setSelectionRange(input.value.length, input.value.length);
  refresh();
  return close;
}

export const SHORTCUTS = [
  [[`${MODIFIER} K`, '/'], 'Open the command palette'],
  [['?'], 'Show these shortcuts'],
  [['d'], 'Choose the demand in focus'],
  [['['], 'Previous view in the sidebar'],
  [[']'], 'Next view in the sidebar'],
  [['q', 'e'], 'Previous or next view of the area, like its tabs'],
  [['g', 'o'], 'Go to the overview'],
  [['g', 'd'], 'Open an area: d Demand, m Memory, c Controls, i Diagnostics, l Delivery, p Platform'],
  [['`'], 'Hold for the quick switch wheel; tap to keep it open'],
  [[`${MODIFIER} B`], 'Fold or unfold the sidebar'],
  [['Arrow keys'], 'Move in lists, tabs, menus and the graph'],
  [['Esc'], 'Close what is open and return the focus'],
];

export function openHelp() {
  const closeButton = h('button', { class: 'button button-icon', type: 'button', 'aria-label': 'Close shortcuts', data: { kind: 'quiet' } }, icon('close'));
  const panel = h('div', { class: 'sheet', role: 'dialog', 'aria-modal': 'true', 'aria-labelledby': 'help-title' },
    h('div', { class: 'sheet-head' }, h('h2', { class: 'sheet-title', id: 'help-title' }, icon('keyboard', { size: 18 }), 'Keyboard shortcuts'), closeButton),
    h('dl', { class: 'shortcuts' }, SHORTCUTS.map(([keys, what]) => h('div', { class: 'shortcut' },
      h('dt', null, keys.map((key, index) => [index ? h('span', { class: 'muted' }, keys[0] === 'g' ? ' then ' : ' or ') : null, h('kbd', { class: 'kbd' }, key)])),
      h('dd', null, what)))),
    h('p', { class: 'small muted' }, 'Shortcuts work when the focus is not in a text field. Every action has a control on screen too.'));
  const close = modal(panel, { focus: closeButton });
  closeButton.addEventListener('click', () => close());
  return close;
}

/* Shortcuts */
const ORDER = VIEW_ORDER;
let pending = '';
let pendingAt = 0;

function typing(target) {
  return target instanceof HTMLElement && (target.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(target.tagName) || target.getAttribute('role') === 'combobox');
}

/**
 * Listen for the shortcuts. current() gives the route; chooseDemand() opens the demand switcher.
 */
export function wireShortcuts({ current, chooseDemand, stepInArea, openArea, areaKeys = {} }) {
  addEventListener('keydown', (event) => {
    if ((event.ctrlKey || event.metaKey) && !event.altKey && event.key.toLowerCase() === 'k') {
      event.preventDefault();
      if (!layerOpen()) openPalette();
      return;
    }
    if ((event.ctrlKey || event.metaKey) && !event.altKey && ['PageUp', 'PageDown'].includes(event.key) && !layerOpen() && stepInArea) {
      event.preventDefault();
      stepInArea(event.key === 'PageUp' ? -1 : 1);
      return;
    }
    if (event.ctrlKey || event.metaKey || event.altKey || layerOpen() || typing(event.target)) return;
    const route = current();
    const chord = Date.now() - pendingAt < 900 ? pending : '';
    pending = '';
    if (chord === 'g' && event.key === 'o') {
      event.preventDefault();
      navigate('overview', route.params.demand ? { demand: route.params.demand } : {});
      return;
    }
    if (chord === 'g' && areaKeys[event.key] && openArea) {
      event.preventDefault();
      openArea(areaKeys[event.key]);
      return;
    }
    const actions = {
      '/': () => openPalette(),
      '?': () => openHelp(),
      d: () => chooseDemand(),
      '[': () => step(route, -1),
      ']': () => step(route, 1),
      q: () => stepInArea?.(-1),
      e: () => stepInArea?.(1),
      g: () => { pending = 'g'; pendingAt = Date.now(); },
    };
    const action = actions[event.key];
    if (!action) return;
    event.preventDefault();
    action();
  });
}

function step(route, by) {
  const index = ORDER.indexOf(route.view);
  const next = ORDER[(Math.max(0, index) + by + ORDER.length) % ORDER.length];
  location.hash = href(next, route.params.demand ? { demand: route.params.demand } : {});
}
