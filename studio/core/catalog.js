// What the client already knows, as one index: demands, tasks, decisions, evidence, debug
// sessions, captures and gates found in the answers the server gave. It never asks the server
// for anything; the command palette searches it and every identifier on screen links through it.
// Also here: the demand in focus across views, and the places visited most recently.

import { h } from './dom.js';
import { snapshotEntries } from './store.js';
import { href } from './router.js';

const DEMAND_KEY = 'asdd-studio-demand';
const RECENT_KEY = 'asdd-studio-recent';
const RECENT_LIMIT = 8;

function stored(key, fallback) {
  try {
    const value = localStorage.getItem(key);
    return value === null ? fallback : JSON.parse(value);
  } catch {
    return fallback;
  }
}

function keep(key, value) {
  try { localStorage.setItem(key, JSON.stringify(value)); } catch { /* storage refused: the value lasts for the page */ }
}

/* The demand in focus. The address wins; then the last one chosen; then the active one. */
export function rememberDemand(id) {
  if (id) keep(DEMAND_KEY, id);
}

export function chosenDemand(demands, status, params = {}) {
  const ids = new Set(demands.map((item) => item.id));
  const wanted = [params.demand, stored(DEMAND_KEY, null), status?.active_demand?.id].find((id) => id && ids.has(id));
  return demands.find((item) => item.id === wanted) ?? demands[0] ?? null;
}

/* The index */
const DEMAND_PATH = /^\/api\/v1\/demands\/([^/?]+)(\/(tasks|decisions|evidence|debug))?$/;

export function catalog() {
  const entries = snapshotEntries();
  const items = new Map();
  const add = (item) => { if (item.id && !items.has(item.id)) items.set(item.id, item); };
  for (const demand of entries['/api/v1/demands']?.demands ?? []) {
    add({ id: demand.id, kind: 'Demand', title: demand.title, view: 'overview', params: { demand: demand.id }, demand: demand.id });
  }
  for (const [path, value] of Object.entries(entries)) {
    const match = DEMAND_PATH.exec(path);
    if (!match) continue;
    const demand = decodeURIComponent(match[1]);
    const part = match[3];
    if (!part) {
      for (const task of value?.tasks ?? []) add({ id: task.id, kind: 'Task', title: task.title, view: 'tasks', params: { demand, task: task.id }, demand });
      for (const gate of value?.exit_gates ?? []) add({ id: gate.id, kind: 'Gate', title: gate.title, view: 'gates', params: { demand }, demand, gate: true });
    }
    if (part === 'tasks') for (const task of value?.tasks ?? []) add({ id: task.id, kind: 'Task', title: task.title, view: 'tasks', params: { demand, task: task.id }, demand });
    if (part === 'decisions') for (const item of value?.decisions ?? []) add({ id: item.id, kind: 'Decision', title: item.title, view: 'decisions', params: { demand, show: 'all', id: item.id }, demand });
    if (part === 'evidence') for (const record of value?.evidence ?? []) add({ id: record.id, kind: 'Evidence', title: record.summary || record.capability || record.type, view: 'evidence', params: { demand, id: record.id }, demand });
    if (part === 'debug') for (const session of value?.sessions ?? []) add({ id: session.id, kind: 'Debug session', title: session.symptom, view: 'debugging', params: { demand, session: session.id }, demand });
  }
  for (const capture of entries['/api/v1/network/captures']?.captures ?? []) {
    add({ id: capture.id, kind: 'Capture', title: capture.label || capture.source, view: 'network', params: { capture: capture.id } });
  }
  for (const gate of entries['/api/v1/gates']?.gates ?? []) add({ id: gate.id, kind: 'Gate', title: gate.title, view: 'gates', params: {}, gate: true });
  return [...items.values()];
}

/* Where an identifier leads, when the index does not know it yet: by its prefix. */
const PREFIX = {
  DEMAND: (id) => ({ view: 'overview', params: { demand: id } }),
  TASK: (id, demand) => ({ view: 'tasks', params: { demand, task: id } }),
  DEC: (id, demand) => ({ view: 'decisions', params: { demand, show: 'all', id } }),
  EV: (id, demand) => ({ view: 'evidence', params: { demand, id } }),
  HAR: (id) => ({ view: 'network', params: { capture: id } }),
  DEBUG: (id, demand) => ({ view: 'debugging', params: { demand, session: id } }),
};
const IDENTIFIER = /\b(DEMAND|TASK|DEC|EV|HAR|DEBUG)-\d+\b/g;

/* Identifiers in text become links */
const SKIP = 'a, button, select, textarea, input, label, legend, summary, caption, pre, h1, svg, canvas, script, style, [role="option"], [role="tab"], [role="button"], [role="combobox"], [role="img"], [aria-hidden="true"], .sr-only, [data-plain]';
const ITEM_KEYS = ['task', 'session', 'capture', 'id'];

/**
 * Turn every identifier shown as plain text in root into a link to its detail. Text inside
 * controls, headings of the page, captions and source listings stays text, and so does the
 * identifier of the item already open.
 */
export function linkIdentifiers(root, route) {
  const known = new Map(catalog().map((item) => [item.id, item]));
  const gates = [...known.values()].filter((item) => item.gate).map((item) => item.id).sort((left, right) => right.length - left.length);
  const gatePattern = gates.length ? new RegExp(`(?<![\\w.-])(${gates.map((id) => id.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')).join('|')})(?![\\w-]|\\.\\w)`, 'g') : null;
  const here = new Set(ITEM_KEYS.map((key) => route.params[key]).filter(Boolean));
  if (route.view === 'overview' && route.params.demand) here.add(route.params.demand);
  const demand = route.params.demand;
  const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT, {
    acceptNode: (node) => {
      if (!/[A-Z]{2,}-\d|[a-z]-[a-z]|\./.test(node.data)) return NodeFilter.FILTER_REJECT;
      return node.parentElement?.closest(SKIP) ? NodeFilter.FILTER_REJECT : NodeFilter.FILTER_ACCEPT;
    },
  });
  const nodes = [];
  while (walker.nextNode()) nodes.push(walker.currentNode);
  for (const node of nodes) {
    const found = [];
    for (const match of node.data.matchAll(IDENTIFIER)) found.push({ at: match.index, id: match[0], prefix: match[1] });
    if (gatePattern && node.parentElement?.closest('.code, .id, code, .refs, td, dd')) {
      for (const match of node.data.matchAll(gatePattern)) found.push({ at: match.index, id: match[0], gate: true });
    }
    const chosen = found.sort((left, right) => left.at - right.at).filter((item, index, list) => !index || item.at >= list[index - 1].at + list[index - 1].id.length);
    const parts = [];
    let cursor = 0;
    for (const item of chosen) {
      if (here.has(item.id)) continue;
      const entry = known.get(item.id);
      const target = entry ?? (item.prefix ? { ...PREFIX[item.prefix](item.id, demand) } : null);
      if (!target) continue;
      parts.push(node.data.slice(cursor, item.at));
      parts.push(h('a', { class: 'ref', href: href(target.view, Object.fromEntries(Object.entries(target.params).filter(([, value]) => value))) }, item.id));
      cursor = item.at + item.id.length;
    }
    if (!parts.length) continue;
    parts.push(node.data.slice(cursor));
    // One inline run, so a flex parent (a row of references) keeps the sentence together.
    node.replaceWith(h('span', { class: 'ref-run' }, parts.filter((part) => part !== '')));
  }
}

/* Recent places */
export function recent() {
  const list = stored(RECENT_KEY, []);
  return Array.isArray(list) ? list.filter((item) => item && item.view && item.title) : [];
}

/** Remember a place: a view, or an item of it. key identifies it; title is what the palette shows. */
export function visit(place) {
  const list = recent().filter((item) => item.key !== place.key);
  keep(RECENT_KEY, [place, ...list].slice(0, RECENT_LIMIT));
}
