// The dock: a floating bar at the bottom of every screen. It switches between the groups of
// views and holds the command field, which finds a view or a demand by what is typed and goes
// there. It works only on what the Studio already knows: the list of views and the demands
// the server already answered. It never asks the server for anything new.

import { h, s } from '../core/dom.js';
import { paths } from '../core/api.js';
import { attempt } from '../core/store.js';
import { href, navigate } from '../core/router.js';
import { VIEWS } from '../views/index.js';

/** Where each group of the dock lands, and its glyph. */
const SECTIONS = [
  { group: 'Project', label: 'Floor', view: 'overview', glyph: () => [s('circle', { cx: 8, cy: 8, r: 5.5 }), s('circle', { cx: 8, cy: 8, r: 1.5 })] },
  { group: 'Demand', label: 'Demand', view: 'tasks', glyph: () => [s('circle', { cx: 3.5, cy: 4, r: 1.75 }), s('circle', { cx: 12.5, cy: 5, r: 1.75 }), s('circle', { cx: 7, cy: 12, r: 1.75 }), s('path', { d: 'M5 4.4 10.8 4.8M4.5 5.6 6.3 10.4M11.4 6.5 8.2 10.7' })] },
  { group: 'Controls', label: 'Controls', view: 'governance', glyph: () => [s('path', { d: 'M8 1.5 13.5 3.5V8c0 3.2-2.4 5.4-5.5 6.5C4.9 13.4 2.5 11.2 2.5 8V3.5Z' })] },
  { group: 'Diagnostics', label: 'Diagnose', view: 'debugging', glyph: () => [s('path', { d: 'M1 8.5h3l2-5 3.2 9 2-4H15' })] },
  { group: 'Delivery', label: 'Deliver', view: 'delivery', glyph: () => [s('path', { d: 'M2 8h11M9 4l4 4-4 4' })] },
  { group: 'Platform', label: 'Platform', view: 'agents', glyph: () => [s('rect', { x: 2, y: 2, width: 5, height: 5, rx: 1 }), s('rect', { x: 9, y: 2, width: 5, height: 5, rx: 1 }), s('rect', { x: 2, y: 9, width: 5, height: 5, rx: 1 }), s('rect', { x: 9, y: 9, width: 5, height: 5, rx: 1 })] },
];

const LIMIT = 8;
const DEMAND_PATTERN = /\b[a-z]+-\d{3,}\b/i;

let links = [];
let input = null;
let list = null;
let results = [];
let active = -1;
let demands = [];

function glyph(section) {
  return s('svg', { class: 'dock-glyph', viewBox: '0 0 16 16', 'aria-hidden': 'true', focusable: 'false' }, section.glyph());
}

function viewEntries() {
  return [...VIEWS.values()].map((entry) => ({ key: `view-${entry.id}`, kind: entry.group, title: entry.title, view: entry.id, params: {}, haystack: `${entry.title} ${entry.group} ${entry.id}`.toLowerCase() }));
}

function demandEntries() {
  return demands.map((demand) => ({
    key: `demand-${demand.id}`, kind: 'Demand', title: `${demand.id} ${demand.title}`, view: 'overview', params: { demand: demand.id },
    haystack: `${demand.id} ${demand.title} ${demand.state}`.toLowerCase(),
  }));
}

/** A demand named in the query and a view named in it go together: "demand-003 gates". */
function combined(words) {
  const named = demands.find((demand) => words.some((word) => demand.id.toLowerCase() === word));
  if (!named) return [];
  const rest = words.filter((word) => word !== named.id.toLowerCase());
  if (!rest.length) return [];
  return viewEntries().filter((entry) => rest.every((word) => entry.haystack.includes(word))).map((entry) => ({
    ...entry, key: `combo-${named.id}-${entry.view}`, kind: named.id, title: `${entry.title} of ${named.id}`, params: { demand: named.id },
  }));
}

function match(query) {
  const words = query.toLowerCase().split(/\s+/).filter(Boolean);
  if (!words.length) return [];
  const plain = [...viewEntries(), ...demandEntries()].filter((entry) => words.every((word) => entry.haystack.includes(word)));
  const exact = plain.filter((entry) => entry.title.toLowerCase().startsWith(words[0]));
  const ordered = [...combined(words), ...exact, ...plain.filter((entry) => !exact.includes(entry))];
  return ordered.filter((entry, index) => ordered.findIndex((other) => other.key === entry.key) === index).slice(0, LIMIT);
}

function paint() {
  input.setAttribute('aria-expanded', String(results.length > 0));
  if (active >= 0 && results[active]) input.setAttribute('aria-activedescendant', `dock-option-${active}`);
  if (active < 0 || !results[active]) input.removeAttribute('aria-activedescendant');
  list.replaceChildren(...results.map((entry, index) => h('li', {
    id: `dock-option-${index}`, role: 'option', class: 'dock-option', 'aria-selected': String(index === active),
    on: { mousedown: (event) => { event.preventDefault(); go(entry); } },
  }, h('span', { class: 'dock-option-kind' }, entry.kind), h('span', { class: 'dock-option-title' }, entry.title))));
  list.hidden = !results.length;
}

function go(entry) {
  results = [];
  active = -1;
  input.value = '';
  paint();
  input.blur();
  navigate(entry.view, entry.params);
}

async function refreshDemands() {
  const answer = await attempt(paths.demands);
  demands = answer.ok ? answer.value.demands ?? [] : [];
}

function onInput() {
  results = match(input.value);
  active = results.length ? 0 : -1;
  paint();
}

function onKey(event) {
  if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
    if (!results.length) return;
    event.preventDefault();
    active = (active + (event.key === 'ArrowDown' ? 1 : -1) + results.length) % results.length;
    paint();
    return;
  }
  if (event.key === 'Enter' && results[active]) {
    event.preventDefault();
    go(results[active]);
    return;
  }
  if (event.key === 'Escape' && (input.value || results.length)) {
    event.preventDefault();
    input.value = '';
    results = [];
    active = -1;
    paint();
  }
}

/** "/" anywhere outside a field puts the cursor in the command field. */
function onGlobalKey(event) {
  if (event.key !== '/' || event.ctrlKey || event.metaKey || event.altKey) return;
  const target = event.target;
  if (target instanceof HTMLElement && (target.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(target.tagName))) return;
  event.preventDefault();
  input.focus();
}

export function mountDock(container) {
  if (!container) return;
  links = SECTIONS.map((section) => h('a', { class: 'dock-link', href: href(section.view), data: { group: section.group } },
    glyph(section), h('span', { class: 'dock-link-text' }, section.label)));
  input = h('input', {
    class: 'dock-input', id: 'dock-input', type: 'text', role: 'combobox', autocomplete: 'off', spellcheck: 'false',
    'aria-autocomplete': 'list', 'aria-expanded': 'false', 'aria-controls': 'dock-results', placeholder: 'Find a view or a demand',
    on: { input: onInput, keydown: onKey, focus: refreshDemands, blur: () => { results = []; active = -1; paint(); } },
  });
  list = h('ul', { class: 'dock-results', id: 'dock-results', role: 'listbox', 'aria-label': 'Matches' });
  list.hidden = true;
  container.replaceChildren(
    h('nav', { class: 'dock-sections', 'aria-label': 'Sections' }, links),
    h('div', { class: 'dock-command', role: 'search', 'aria-label': 'Go to a view or a demand' },
      h('label', { class: 'dock-label', for: 'dock-input' }, 'Go to'),
      input,
      h('kbd', { class: 'dock-key', 'aria-hidden': 'true' }, '/'),
      list));
  addEventListener('keydown', onGlobalKey);
}

/** Light the section of the view on screen. */
export function showDockRoute(route) {
  const group = VIEWS.get(route.view)?.group;
  for (const link of links) {
    if (link.dataset.group === group) link.setAttribute('aria-current', 'true');
    if (link.dataset.group !== group) link.removeAttribute('aria-current');
  }
}
