// Network: the HTTP Archive captures of the project, sanitized on import. One capture at a
// time: a waterfall coloured by phase and grouped by domain, with a time brush to zoom a range;
// the requests as a list; the detail of one request beside either, in tabs; the anomalies; and a
// colored comparison with another capture of the same scenario. Everything comes from /api; what
// the capture does not hold is left out, never guessed.

import { h, s } from '../core/dom.js';
import { paths } from '../core/api.js';
import { href } from '../core/router.js';
import { number, sentence } from '../core/format.js';
import { pageHead, panel, facts, field, select, search, kv, table, tabs, tabPanel, empty, unavailable, errorNotice, status } from '../components/ui.js';
import { icon } from '../components/icons.js';
import { codeBlock } from '../components/code.js';
import { exportActions } from './shared.js';

const SEVERITY_TONE = { critical: 'negative', high: 'negative', medium: 'attention', low: 'neutral' };
const SEVERITY_RANK = { critical: 4, high: 3, medium: 2, low: 1 };
const TABS = [['waterfall', 'Waterfall'], ['requests', 'Requests'], ['anomalies', 'Anomalies'], ['compare', 'Compare']];
const PHASES = [['blocked', 'Blocked'], ['dns', 'DNS'], ['connect', 'Connect'], ['ssl', 'TLS'], ['send', 'Send'], ['wait', 'Wait'], ['receive', 'Receive']];
const DETAIL_TABS = [['headers', 'Headers'], ['payload', 'Payload'], ['response', 'Response'], ['timing', 'Timing'], ['redactions', 'Redactions']];
const CLASSES = ['2xx', '3xx', '4xx', '5xx', 'failed'];
const CLASS_TONE = { '2xx': 'positive', '3xx': 'info', '4xx': 'attention', '5xx': 'negative', failed: 'negative' };
const TYPE_ICON = { document: 'file', script: 'file-code', stylesheet: 'hash', image: 'image', font: 'type', fetch: 'braces', xhr: 'braces', websocket: 'transfer' };
const DETAIL_LIMIT = 120;
const FOLD_KEY = 'asdd-studio-network-fold';
const REDACTED = '[REDACTED]';

const bytes = (value) => (value >= 1048576 ? `${(value / 1048576).toFixed(1)} MB` : value >= 1024 ? `${Math.round(value / 1024)} KB` : `${number(value ?? 0)} B`);
const milliseconds = (value) => (value >= 1000 ? `${(value / 1000).toFixed(2)} s` : `${number(Math.round(value ?? 0))} ms`);
const statusClass = (request) => (request.failure ? 'failed' : request.status >= 500 ? '5xx' : request.status >= 400 ? '4xx' : request.status >= 300 ? '3xx' : request.status >= 200 ? '2xx' : 'failed');
const statusText = (request) => (request.failure ? 'failed' : String(request.status));
const statusTone = (request) => ({ '4xx': 'attention', '5xx': 'negative', failed: 'negative' }[statusClass(request)] ?? null);

function place(url) {
  try {
    const parsed = new URL(url);
    return { host: parsed.host, path: `${parsed.pathname}${parsed.search}` };
  } catch {
    return { host: '', path: url };
  }
}

/* ------------------------------------------------------------------ */
/* Small marks shared by the waterfall, the list and the detail.       */
/* ------------------------------------------------------------------ */

const methodChip = (method) => h('span', { class: 'method', data: { method: String(method).toLowerCase() } }, method);

const statusCode = (request) => h('span', { class: 'http-status', data: { class: statusClass(request) } }, statusText(request));

const typeMark = (type) => h('span', { class: 'mime', title: sentence(type ?? 'other') }, icon(TYPE_ICON[type] ?? 'file', { size: 14 }), h('span', { class: 'sr-only' }, sentence(type ?? 'other')));

function inlineBar(value, max, text, kind) {
  const bar = h('span', { class: 'inline-bar', data: { kind }, 'aria-hidden': 'true' }, h('span', { class: 'inline-bar-fill' }));
  bar.style.setProperty('--share', `${Math.max(2, Math.min(100, (value / (max || 1)) * 100)).toFixed(1)}%`);
  return h('span', { class: 'inline-measure' }, bar, h('span', { class: 'inline-value' }, text));
}

/** The worst anomaly each request takes part in. */
function flags(anomalies) {
  const flagged = new Map();
  for (const anomaly of anomalies) {
    for (const request of anomaly.requests ?? []) {
      const known = flagged.get(request);
      if (!known || (SEVERITY_RANK[anomaly.severity] ?? 0) > (SEVERITY_RANK[known.severity] ?? 0)) flagged.set(request, anomaly);
    }
  }
  return flagged;
}

const anomalyMark = (anomaly) => (anomaly ? h('span', { class: 'severity', data: { tone: SEVERITY_TONE[anomaly.severity] ?? 'neutral' }, title: anomaly.rule },
  icon('alert', { size: 12 }), h('span', null, anomaly.severity), h('span', { class: 'sr-only' }, `, anomaly ${anomaly.rule}`)) : null);

/* ------------------------------------------------------------------ */
/* Filters: type, status class and domain, as chips with counts.       */
/* ------------------------------------------------------------------ */

function filterOf(params) {
  const list = (value) => new Set(String(value ?? '').split(',').filter(Boolean));
  return { types: list(params.type), classes: list(params.class), hosts: list(params.host) };
}

function matches(request, filter, needle = '') {
  const { host } = place(request.url);
  return (!filter.types.size || filter.types.has(request.resource_type))
    && (!filter.classes.size || filter.classes.has(statusClass(request)))
    && (!filter.hosts.size || filter.hosts.has(host))
    && (!needle || `${request.id} ${request.method} ${request.url} ${request.status}`.toLowerCase().includes(needle));
}

function chipGroup(ctx, label, key, chosen, entries, toneOf) {
  const toggle = (value) => {
    const next = new Set(chosen);
    if (next.has(value)) next.delete(value);
    if (!chosen.has(value)) next.add(value);
    ctx.update({ [key]: [...next].join(',') || undefined });
  };
  return h('div', { class: 'chip-group', role: 'group', 'aria-label': label },
    h('span', { class: 'chip-group-label' }, label),
    entries.map(([value, text, count]) => h('button', {
      class: 'filter-chip', type: 'button', id: `filter-${key}-${value.replace(/[^\w-]/g, '-')}`, 'aria-pressed': String(chosen.has(value)),
      data: { tone: toneOf?.(value) ?? null }, disabled: !count && !chosen.has(value),
      on: { click: () => toggle(value) },
    }, h('span', null, text), h('span', { class: 'filter-count' }, number(count)))));
}

function filterBar(ctx, all, filter) {
  const count = (predicate) => all.filter(predicate).length;
  const types = [...new Set(all.map((request) => request.resource_type))].sort();
  const hosts = [...new Set(all.map((request) => place(request.url).host))].sort();
  const active = filter.types.size + filter.classes.size + filter.hosts.size;
  return h('div', { class: 'chip-row', role: 'toolbar', 'aria-label': 'Filter the requests' },
    chipGroup(ctx, 'Type', 'type', filter.types, types.map((type) => [type, sentence(type), count((request) => request.resource_type === type)])),
    chipGroup(ctx, 'Status', 'class', filter.classes, CLASSES.map((item) => [item, item === 'failed' ? 'Failed' : item, count((request) => statusClass(request) === item)]), (item) => CLASS_TONE[item]),
    chipGroup(ctx, 'Domain', 'host', filter.hosts, hosts.map((host) => [host, host, count((request) => place(request.url).host === host)])),
    active ? h('button', { class: 'filter-clear', type: 'button', on: { click: () => ctx.update({ type: undefined, class: undefined, host: undefined }) } }, icon('close', { size: 12 }), 'Clear filters') : null);
}

/* ------------------------------------------------------------------ */
/* The waterfall: brush, legend, rows grouped by domain.               */
/* ------------------------------------------------------------------ */

function rangeOf(params, duration) {
  const from = Math.max(0, Math.min(duration, Number(params.from) || 0));
  const to = Math.max(from + 1, Math.min(duration, Number(params.to) || duration));
  return { from, to, zoomed: from > 0 || to < duration };
}

// The time brush: every request as a thin line over the whole capture, and the window that the
// waterfall shows. Drag on it to choose a window, drag a handle to move one end, or use the two
// handles as sliders from the keyboard.
function brush(ctx, requests, duration, range) {
  const lanes = Math.max(1, requests.length);
  const lines = requests.map((request, index) => s('line', {
    class: 'brush-line', data: { class: statusClass(request) },
    x1: ((request.start_ms / duration) * 1000).toFixed(1), x2: (((request.start_ms + Math.max(request.duration_ms, duration / 400)) / duration) * 1000).toFixed(1),
    y1: (4 + (index / lanes) * 32).toFixed(1), y2: (4 + (index / lanes) * 32).toFixed(1),
  }));
  const root = h('div', { class: 'brush', data: { zoomed: range.zoomed ? 'true' : null } });
  const shade = h('div', { class: 'brush-window', 'aria-hidden': 'true' });
  const set = (from, to) => {
    root.style.setProperty('--from', `${((from / duration) * 100).toFixed(3)}%`);
    root.style.setProperty('--to', `${((to / duration) * 100).toFixed(3)}%`);
  };
  set(range.from, range.to);
  const commit = (from, to) => {
    const start = Math.round(Math.max(0, Math.min(from, to)));
    const end = Math.round(Math.min(duration, Math.max(from, to)));
    const whole = end - start < duration / 200 || (start <= 0 && end >= duration);
    ctx.update({ from: whole ? undefined : String(start), to: whole ? undefined : String(end) });
  };
  const handle = (which) => {
    const value = which === 'from' ? range.from : range.to;
    const element = h('span', {
      class: 'brush-handle', id: `brush-${which}`, role: 'slider', tabindex: '0', data: { end: which },
      'aria-label': which === 'from' ? 'Start of the shown range' : 'End of the shown range',
      'aria-valuemin': '0', 'aria-valuemax': String(duration), 'aria-valuenow': String(Math.round(value)), 'aria-valuetext': milliseconds(value),
      on: { keydown: (event) => {
        const step = (event.shiftKey ? 0.1 : 0.01) * duration;
        const next = { ArrowLeft: value - step, ArrowDown: value - step, ArrowRight: value + step, ArrowUp: value + step, Home: 0, End: duration, PageUp: value + duration * 0.1, PageDown: value - duration * 0.1 }[event.key];
        if (next === undefined) return;
        event.preventDefault();
        const bounded = Math.max(0, Math.min(duration, next));
        if (which === 'from') commit(Math.min(bounded, range.to - 1), range.to);
        if (which === 'to') commit(range.from, Math.max(bounded, range.from + 1));
      } },
    });
    return element;
  };
  const area = h('div', { class: 'brush-area' },
    s('svg', { class: 'brush-svg', viewBox: '0 0 1000 40', preserveAspectRatio: 'none', 'aria-hidden': 'true', focusable: 'false' }, lines),
    shade, handle('from'), handle('to'));
  area.addEventListener('pointerdown', (event) => {
    if (event.button !== 0) return;
    const box = area.getBoundingClientRect();
    const at = (x) => Math.max(0, Math.min(duration, ((x - box.left) / box.width) * duration));
    const grabbed = event.target.closest('.brush-handle')?.dataset.end;
    const anchor = grabbed === 'from' ? range.to : grabbed === 'to' ? range.from : at(event.clientX);
    let current = at(event.clientX);
    area.setPointerCapture(event.pointerId);
    root.dataset.dragging = 'true';
    const move = (next) => {
      current = at(next.clientX);
      set(Math.min(anchor, current), Math.max(anchor, current));
    };
    const end = () => {
      area.removeEventListener('pointermove', move);
      delete root.dataset.dragging;
      if (Math.abs(current - anchor) > duration / 200 || grabbed) commit(anchor, current);
    };
    area.addEventListener('pointermove', move);
    area.addEventListener('pointerup', end, { once: true });
    area.addEventListener('pointercancel', end, { once: true });
  });
  root.append(
    h('div', { class: 'brush-head' },
      h('span', { class: 'hud-label' }, 'Time'),
      h('span', { class: 'brush-reading' }, `${milliseconds(range.from)} to ${milliseconds(range.to)} of ${milliseconds(duration)}`),
      range.zoomed ? h('button', { class: 'filter-clear', type: 'button', on: { click: () => ctx.update({ from: undefined, to: undefined }) } }, icon('reset', { size: 12 }), 'Show the whole capture') : null),
    area);
  return root;
}

function legend(known) {
  return h('ul', { class: 'phase-legend', 'aria-label': 'Phases of a request' },
    PHASES.map(([id, label]) => h('li', { data: { phase: id } }, h('span', { class: 'phase-swatch', 'aria-hidden': 'true' }), label)),
    known ? null : h('li', { class: 'muted' }, 'Phases before the wait show in the detail of each request'));
}

function phasesOf(request, timings) {
  if (timings) {
    const parts = PHASES.map(([id]) => [id, Math.max(0, timings[id] ?? 0)]).filter(([, value]) => value > 0);
    if (parts.length) return parts;
  }
  const wait = Math.max(0, Math.min(request.wait_ms ?? 0, request.duration_ms));
  return [['wait', wait], ['receive', Math.max(0, request.duration_ms - wait)]].filter(([, value]) => value > 0);
}

function track(request, timings, range, anomaly) {
  const span = range.to - range.from;
  const bar = h('span', { class: 'wf-bar' }, phasesOf(request, timings).map(([phase, value]) => {
    const part = h('span', { class: 'wf-phase', data: { phase } });
    part.style.setProperty('--grow', String(value));
    return part;
  }));
  const start = ((request.start_ms - range.from) / span) * 100;
  const width = Math.max(0.4, (request.duration_ms / span) * 100);
  bar.style.setProperty('--start', `${start.toFixed(3)}%`);
  bar.style.setProperty('--width', `${width.toFixed(3)}%`);
  return h('span', { class: 'wf-track', 'aria-hidden': 'true', data: { tone: anomaly ? SEVERITY_TONE[anomaly.severity] : null } }, bar);
}

function readFolds() {
  try { return new Set(JSON.parse(sessionStorage.getItem(FOLD_KEY) ?? '[]')); } catch { return new Set(); }
}

function waterfallRows(ctx, capture, requests, timings, range, flagged, selected) {
  const folds = readFolds();
  const shown = requests.filter((request) => request.start_ms + request.duration_ms >= range.from && request.start_ms <= range.to);
  const groups = new Map();
  for (const request of shown) {
    const { host } = place(request.url);
    if (!groups.has(host)) groups.set(host, []);
    groups.get(host).push(request);
  }
  const maxSize = Math.max(1, ...shown.map((request) => request.size_bytes ?? 0));
  const maxTime = Math.max(1, ...shown.map((request) => request.duration_ms ?? 0));
  if (!shown.length) return empty('No request in this range.', 'Widen the range on the time brush or clear the filters.');
  return h('div', { class: 'wf-scroll' }, h('div', { class: 'wf' },
    h('div', { class: 'wf-head', 'aria-hidden': 'true' },
      h('span', null, 'Request'), h('span', null, 'Size'), h('span', null, 'Time'),
      h('span', { class: 'wf-scale' }, [0, 0.5, 1].map((share) => h('span', null, milliseconds(range.from + (range.to - range.from) * share))))),
    [...groups].map(([host, items]) => {
      const key = `${capture}:${host}`;
      const open = !folds.has(key);
      const listId = `wf-group-${host.replace(/[^\w-]/g, '-')}`;
      const total = items.reduce((sum, request) => sum + (request.size_bytes ?? 0), 0);
      const worst = items.some((request) => ['5xx', 'failed'].includes(statusClass(request))) ? 'negative' : items.some((request) => statusClass(request) === '4xx') ? 'attention' : null;
      const toggle = h('button', {
        class: 'wf-group-head', type: 'button', 'aria-expanded': String(open), 'aria-controls': listId, id: `${listId}-toggle`,
        on: { click: () => {
          const opening = toggle.getAttribute('aria-expanded') !== 'true';
          toggle.setAttribute('aria-expanded', String(opening));
          document.getElementById(listId).hidden = !opening;
          const next = readFolds();
          if (opening) next.delete(key);
          if (!opening) next.add(key);
          try { sessionStorage.setItem(FOLD_KEY, JSON.stringify([...next])); } catch { /* lasts this page */ }
        } },
      }, icon('chevron-down', { size: 14 }), icon('globe', { size: 14 }), h('span', { class: 'wf-host' }, host || 'No host'),
      worst ? h('span', { class: 'dot', data: { tone: worst }, 'aria-hidden': 'true' }) : null,
      h('span', { class: 'wf-group-meta' }, `${items.length} ${items.length === 1 ? 'request' : 'requests'}, ${bytes(total)}`));
      return h('section', { class: 'wf-group', 'aria-label': host || 'No host' }, toggle,
        h('ol', { class: 'wf-list', id: listId, hidden: !open }, items.map((request) => {
          const anomaly = flagged.get(request.id);
          const { path } = place(request.url);
          return h('li', { class: 'wf-item' }, h('a', {
            class: 'wf-row', href: href('network', { ...ctx.params, capture, request: request.id }), 'aria-current': request.id === selected ? 'true' : null,
            data: { tone: statusTone(request) },
          },
          h('span', { class: 'wf-label' }, methodChip(request.method), statusCode(request), typeMark(request.resource_type),
            h('span', { class: 'wf-path', title: request.url }, path), anomalyMark(anomaly),
            h('span', { class: 'sr-only' }, `, ${request.id}, starts at ${milliseconds(request.start_ms)}, takes ${milliseconds(request.duration_ms)}`)),
          inlineBar(request.size_bytes ?? 0, maxSize, bytes(request.size_bytes ?? 0), 'size'),
          inlineBar(request.duration_ms ?? 0, maxTime, milliseconds(request.duration_ms), 'time'),
          track(request, timings.get(request.id), range, anomaly)));
        })));
    })));
}

/* ------------------------------------------------------------------ */
/* The list of requests.                                                */
/* ------------------------------------------------------------------ */

function requestTable(ctx, requests, capture, selected, flagged) {
  const maxSize = Math.max(1, ...requests.map((request) => request.size_bytes ?? 0));
  const maxTime = Math.max(1, ...requests.map((request) => request.duration_ms ?? 0));
  return table({
    caption: 'Requests of the capture, in the order they started',
    rowKey: (request) => request.id,
    tone: statusTone,
    rows: requests,
    empty: 'No request matches.',
    columns: [
      { label: 'Request', nowrap: true, cell: (request) => h('a', { class: 'id link', href: href('network', { ...ctx.params, capture, request: request.id }), 'aria-current': request.id === selected ? 'true' : null }, request.id) },
      { label: 'Method', nowrap: true, cell: (request) => methodChip(request.method) },
      { label: 'Status', nowrap: true, cell: statusCode },
      { label: 'Type', nowrap: true, cell: (request) => h('span', { class: 'mime-named' }, typeMark(request.resource_type), sentence(request.resource_type ?? 'other')) },
      { label: 'Address', wrap: true, cell: (request) => {
        const { host, path } = place(request.url);
        return h('span', { class: 'address' }, h('span', { class: 'address-host' }, host), h('span', { class: 'address-path' }, path), anomalyMark(flagged.get(request.id)));
      } },
      { label: 'Size', nowrap: true, cell: (request) => inlineBar(request.size_bytes ?? 0, maxSize, bytes(request.size_bytes ?? 0), 'size') },
      { label: 'Duration', nowrap: true, cell: (request) => inlineBar(request.duration_ms ?? 0, maxTime, milliseconds(request.duration_ms), 'time') },
    ],
  });
}

/* ------------------------------------------------------------------ */
/* The detail of one request, in tabs.                                  */
/* ------------------------------------------------------------------ */

function pairs(title, items, { empty: emptyText } = {}) {
  if (!items?.length) return emptyText ? h('p', { class: 'small muted' }, `${title}: ${emptyText}`) : null;
  return h('section', { class: 'stack-tight' }, h('h3', { class: 'detail-subtitle' }, title),
    h('dl', { class: 'header-list' }, items.map((item) => [h('dt', null, item.name), h('dd', { data: { redacted: item.value === REDACTED ? 'true' : null } },
      item.value === REDACTED ? h('span', { class: 'redacted' }, icon('security', { size: 12 }), 'Withheld') : item.value)])));
}

function bodyBlock(title, content) {
  if (!content?.text) return h('p', { class: 'small muted' }, `${title}: ${content?.mime_type || 'no type'}, ${bytes(content?.size_bytes ?? 0)}, not kept.`);
  return h('section', { class: 'stack-tight' }, h('h3', { class: 'detail-subtitle' }, `${title}${content.truncated ? ' (truncated)' : ''}`),
    codeBlock(content.text, { label: title, mime: content.mime_type ?? '' }));
}

const REASONS = [
  [/^(proxy-)?authorization$/i, 'Credentials of the caller'],
  [/^(set-)?cookie$/i, 'Session cookie'],
  [/token|secret|password|passwd|api[-_]?key|session|auth|signature/i, 'Its name marks it as a secret'],
];

function redactions(detail) {
  const places = [
    ['Request header', detail.request_headers], ['Request cookie', detail.request_cookies], ['Query', detail.query],
    ['Response header', detail.response_headers], ['Response cookie', detail.response_cookies],
  ];
  const hidden = places.flatMap(([where, items]) => (items ?? []).filter((item) => item.value === REDACTED).map((item) => ({ where, name: item.name })));
  const bodies = [['Request body', detail.request_body], ['Response body', detail.response_body]].filter(([, body]) => String(body?.text ?? '').includes(REDACTED));
  if (!hidden.length && !bodies.length) return empty('Nothing was withheld in this request.', 'The import keeps a value only when no rule marks it as a secret.');
  const reason = (name) => REASONS.find(([pattern]) => pattern.test(name))?.[1] ?? 'A redaction rule of the import';
  return h('ul', { class: 'ledger redaction-list', data: { gutter: 'none' } },
    hidden.map((item) => h('li', null, h('div', { class: 'ledger-body' }, h('span', { class: 'code' }, item.name), h('br'), h('span', { class: 'small muted' }, `${item.where}. ${reason(item.name)}.`)),
      h('span', { class: 'redacted' }, icon('security', { size: 12 }), 'Withheld'))),
    bodies.map(([where]) => h('li', null, h('div', { class: 'ledger-body' }, h('span', null, where), h('br'), h('span', { class: 'small muted' }, 'Values inside the body matched a redaction rule.')),
      h('span', { class: 'redacted' }, icon('security', { size: 12 }), 'Withheld'))));
}

function timing(detail) {
  const timings = detail.timings ?? {};
  const known = PHASES.filter(([id]) => timings[id] >= 0);
  if (!known.length) return empty('The capture holds no timing for this request.');
  const total = known.reduce((sum, [id]) => sum + timings[id], 0) || 1;
  let offset = 0;
  return h('div', { class: 'stack-tight' },
    h('ol', { class: 'timing-list' }, known.map(([id, label]) => {
      const bar = h('span', { class: 'timing-bar', data: { phase: id }, 'aria-hidden': 'true' });
      bar.style.setProperty('--start', `${((offset / total) * 100).toFixed(2)}%`);
      bar.style.setProperty('--width', `${Math.max(0.6, (timings[id] / total) * 100).toFixed(2)}%`);
      offset += timings[id];
      return h('li', { data: { phase: id } }, h('span', { class: 'timing-name' }, h('span', { class: 'phase-swatch', 'aria-hidden': 'true' }), label),
        h('span', { class: 'timing-track' }, bar), h('span', { class: 'timing-value' }, milliseconds(timings[id])));
    })),
    h('p', { class: 'small muted' }, `${milliseconds(total)} in all. Phases the capture marks as not applicable are left out.`));
}

function requestDetail(ctx, answer, part) {
  if (!answer) return empty('Select a request.', 'Its headers, payload, response, timing and what the import withheld appear here.');
  if (!answer.ok) return errorNotice(answer.error);
  const detail = answer.value;
  const { host, path } = place(detail.request.url);
  const chosen = DETAIL_TABS.some(([id]) => id === part) ? part : 'headers';
  const withheld = [detail.request_headers, detail.request_cookies, detail.query, detail.response_headers, detail.response_cookies]
    .flatMap((items) => items ?? []).filter((item) => item.value === REDACTED).length;
  const content = {
    headers: () => [pairs('Request headers', detail.request_headers, { empty: 'none' }), pairs('Request cookies', detail.request_cookies),
      pairs('Response headers', detail.response_headers, { empty: 'none' }), pairs('Response cookies', detail.response_cookies)],
    payload: () => [pairs('Query', detail.query, { empty: 'none' }), bodyBlock('Request body', detail.request_body)],
    response: () => bodyBlock('Response body', detail.response_body),
    timing: () => timing(detail),
    redactions: () => redactions(detail),
  }[chosen]();
  return h('div', { class: 'stack request-detail' },
    h('div', { class: 'detail-head' }, methodChip(detail.request.method), statusCode(detail.request),
      h('span', { class: 'address' }, h('span', { class: 'address-host' }, host), h('span', { class: 'address-path' }, path))),
    h('p', { class: 'detail-meta' }, [detail.status_text, detail.http_version, milliseconds(detail.request.duration_ms), bytes(detail.request.size_bytes ?? 0),
      detail.started_at ? `started ${detail.started_at}` : '', detail.server_address ? `server ${detail.server_address}` : ''].filter(Boolean).join(', ')),
    detail.redirect_url ? kv([['Redirect', h('span', { class: 'code' }, detail.redirect_url)]]) : null,
    tabs({ label: 'Request detail', selected: chosen, onSelect: (id) => ctx.update({ part: id }),
      items: DETAIL_TABS.map(([id, label]) => ({ id, label, count: id === 'redactions' ? withheld : undefined })) }),
    tabPanel(chosen, content));
}

/* ------------------------------------------------------------------ */
/* Anomalies and the comparison.                                        */
/* ------------------------------------------------------------------ */

function anomalyList(ctx, anomalies, capture) {
  if (!anomalies.length) return empty('No anomaly.', 'Every rule of protocol/debugging/har-anomalies.xml passed on this capture.');
  const sorted = [...anomalies].sort((a, b) => (SEVERITY_RANK[b.severity] ?? 0) - (SEVERITY_RANK[a.severity] ?? 0));
  return h('ul', { class: 'ledger', data: { gutter: 'none' } }, sorted.map((anomaly) => h('li', { data: { tone: SEVERITY_TONE[anomaly.severity] ?? null } },
    h('div', { class: 'ledger-body' },
      h('span', { class: 'code strong' }, anomaly.rule), anomaly.category ? h('span', { class: 'tag' }, anomaly.category) : null, h('br'),
      h('span', null, anomaly.description),
      h('span', { class: 'refs' }, ` In ${anomaly.requests.length === 1 ? 'request' : 'requests'} `, anomaly.requests.map((request, index) => [index ? ', ' : '',
        h('a', { class: 'link', href: href('network', { ...ctx.params, capture, tab: 'requests', request }) }, request)]))),
    status(anomaly.severity, { tone: SEVERITY_TONE[anomaly.severity] }))));
}

function change(endpoint) {
  if (!endpoint.before_count) return ['added', 'Added'];
  if (!endpoint.after_count) return ['removed', 'Removed'];
  if (String(endpoint.before_statuses) !== String(endpoint.after_statuses)) return ['changed', 'Status changed'];
  const before = endpoint.before_average_ms || 0;
  const after = endpoint.after_average_ms || 0;
  if (after > before * 1.1 && after - before > 20) return ['slower', 'Slower'];
  if (after < before * 0.9 && before - after > 20) return ['faster', 'Faster'];
  if (endpoint.before_count !== endpoint.after_count) return ['changed', 'Count changed'];
  return ['same', 'Same'];
}

function diffRow(endpoint, max) {
  const [kind, label] = change(endpoint);
  const bar = (value, side) => {
    const element = h('span', { class: 'diff-bar', data: { side } });
    element.style.setProperty('--share', `${Math.max(value ? 2 : 0, (value / max) * 100).toFixed(1)}%`);
    return element;
  };
  const [method, ...rest] = endpoint.endpoint.split(' ');
  return h('li', { class: 'diff-row', data: { change: kind } },
    h('span', { class: 'diff-kind' }, label),
    h('span', { class: 'diff-endpoint' }, methodChip(method), h('span', { class: 'code' }, rest.join(' '))),
    h('span', { class: 'diff-counts' }, `${endpoint.before_count} x ${endpoint.before_statuses.join(' ') || 'none'}`, h('span', { class: 'muted' }, ' to '), `${endpoint.after_count} x ${endpoint.after_statuses.join(' ') || 'none'}`),
    h('span', { class: 'diff-time' },
      h('span', { class: 'diff-bars', 'aria-hidden': 'true' }, bar(endpoint.before_average_ms || 0, 'before'), bar(endpoint.after_average_ms || 0, 'after')),
      h('span', null, milliseconds(endpoint.before_average_ms), h('span', { class: 'muted' }, ' to '), milliseconds(endpoint.after_average_ms))));
}

function comparison(ctx, captures, capture, other, answer) {
  const choices = [['', 'Choose a capture'], ...captures.filter((item) => item.id !== capture).map((item) => [item.id, `${item.id} ${item.label ?? item.source}`])];
  const control = h('div', { class: 'toolbar' }, field('Compare with the capture taken after the change', select(choices, other, (value) => ctx.update({ against: value || undefined }))));
  if (!other) return [control, empty('Choose the capture taken after the change.', 'The comparison shows what was fixed, what is new and how each endpoint changed.')];
  if (!answer.ok) return [control, unavailable(answer, 'The comparison')];
  const result = answer.value;
  const endpoints = result.endpoints ?? [];
  const order = { removed: 0, added: 1, changed: 2, slower: 3, faster: 4, same: 5 };
  const sorted = [...endpoints].sort((a, b) => order[change(a)[0]] - order[change(b)[0]]);
  const max = Math.max(1, ...endpoints.flatMap((endpoint) => [endpoint.before_average_ms || 0, endpoint.after_average_ms || 0]));
  const signed = (value) => `${value > 0 ? '+' : ''}${value}%`;
  const tally = (kind) => endpoints.filter((endpoint) => change(endpoint)[0] === kind).length;
  return [
    control,
    facts([
      { label: 'Requests', value: signed(result.requests_change_percent) },
      { label: 'Duration', value: signed(result.duration_change_percent), tone: result.duration_change_percent < 0 ? 'positive' : result.duration_change_percent > 0 ? 'attention' : null },
      result.transfer_change_percent !== undefined ? { label: 'Transfer', value: signed(result.transfer_change_percent) } : null,
      { label: 'Errors', value: `${result.errors_before} to ${result.errors_after}`, tone: result.errors_after < result.errors_before ? 'positive' : result.errors_after > result.errors_before ? 'negative' : null },
      { label: 'Anomalies fixed', value: number(result.anomalies_fixed.length), tone: result.anomalies_fixed.length ? 'positive' : null },
      { label: 'Anomalies new', value: number(result.anomalies_new.length), tone: result.anomalies_new.length ? 'negative' : null },
    ]),
    h('div', { class: 'anomaly-diff' },
      [['fixed', 'Fixed', result.anomalies_fixed], ['new', 'New', result.anomalies_new], ['stayed', 'Kept', result.anomalies_stayed]].map(([kind, label, items]) =>
        h('section', { class: 'anomaly-diff-column', data: { change: kind } }, h('h3', { class: 'detail-subtitle' }, `${label} ${items.length}`),
          items.length ? h('ul', { class: 'stack-tight' }, items.map((rule) => h('li', { class: 'code' }, rule))) : h('p', { class: 'small muted' }, 'None')))),
    h('section', { class: 'stack-tight' },
      h('div', { class: 'diff-head' }, h('h3', { class: 'detail-subtitle' }, 'Endpoints'),
        h('ul', { class: 'diff-legend', 'aria-label': 'How endpoints changed' }, ['removed', 'added', 'changed', 'slower', 'faster'].map((kind) =>
          h('li', { data: { change: kind } }, h('span', { class: 'dot', 'aria-hidden': 'true' }), `${sentence(kind)} ${tally(kind)}`)))),
      sorted.length ? h('ul', { class: 'diff-list', 'aria-label': 'Endpoints of both captures, the changed first' }, sorted.map((endpoint) => diffRow(endpoint, max))) : empty('No endpoint in either capture.')),
  ];
}

/* ------------------------------------------------------------------ */

async function timingsOf(ctx, capture, requests) {
  if (requests.length > DETAIL_LIMIT) return new Map();
  const answers = await Promise.all(requests.map((request) => ctx.attempt(paths.captureRequest(capture, request.id))));
  return new Map(answers.flatMap((answer, index) => (answer.ok && answer.value.timings ? [[requests[index].id, answer.value.timings]] : [])));
}

export async function render(ctx) {
  const head = pageHead({ eyebrow: 'Diagnostics', title: 'Network', lede: 'HTTP Archive captures, sanitized on import: the waterfall by phase, each request in detail, the anomalies and what a change did.', actions: exportActions('Network') });
  const listing = await ctx.attempt(paths.captures);
  if (!listing.ok) return [head, unavailable(listing, 'Network captures')];
  const captures = listing.value.captures ?? [];
  if (!captures.length) return [head, empty('No capture yet.', 'Record the scenario in a browser or with Playwright and run asdd har import FILE. Only the sanitized capture is kept.', { label: 'Open the debug sessions', view: 'debugging' })];
  const capture = captures.some((item) => item.id === ctx.params.capture) ? ctx.params.capture : captures[captures.length - 1].id;
  const tab = TABS.some(([id]) => id === ctx.params.tab) ? ctx.params.tab : ctx.params.request ? 'requests' : 'waterfall';
  const summary = await ctx.attempt(paths.capture(capture));
  const picker = h('div', { class: 'toolbar' },
    field('Capture', select(captures.map((item) => [item.id, `${item.id} ${item.label || item.source}`]), capture, (value) => ctx.update({ capture: value, request: undefined, against: undefined, from: undefined, to: undefined }))));
  if (!summary.ok) return [head, picker, unavailable(summary, `The summary of ${capture}`)];
  const overview = summary.value;
  const anomalies = overview.anomalies ?? [];
  const flagged = flags(anomalies);
  const selected = ctx.params.request ?? '';
  const filter = filterOf(ctx.params);
  let content;
  if (tab === 'waterfall' || tab === 'requests') {
    const answer = await ctx.attempt(paths.captureRequests(capture));
    if (!answer.ok) content = unavailable(answer, 'The requests');
    if (answer.ok) {
      const all = answer.value.requests ?? [];
      const needle = tab === 'requests' ? (ctx.params.q ?? '').toLowerCase() : '';
      const visible = all.filter((request) => matches(request, filter, needle));
      const detail = selected ? await ctx.attempt(paths.captureRequest(capture, selected)) : null;
      const side = panel({ title: selected ? `Request ${selected}` : 'Request', body: requestDetail(ctx, detail, ctx.params.part), id: 'network-detail' });
      if (tab === 'waterfall') {
        const duration = Math.max(1, overview.duration_ms ?? Math.max(...all.map((request) => request.start_ms + request.duration_ms)));
        const range = rangeOf(ctx.params, duration);
        const timings = await timingsOf(ctx, capture, visible);
        content = [
          filterBar(ctx, all, filter),
          h('div', { class: 'master-detail network-split' },
            panel({ title: 'Waterfall', flush: true, aside: h('span', { class: 'toolbar-count', role: 'status' }, `${number(visible.length)} of ${number(all.length)}`),
              body: h('div', { class: 'stack-tight waterfall-body' }, brush(ctx, visible, duration, range), legend(timings.size > 0), waterfallRows(ctx, capture, visible, timings, range, flagged, selected)) }),
            side),
        ];
      }
      if (tab === 'requests') {
        content = [
          h('div', { class: 'toolbar network-search', role: 'search' },
            field('Search', search(ctx.params.q, (value) => ctx.update({ q: value || undefined }), 'Address, method, status')),
            h('p', { class: 'toolbar-count', role: 'status' }, `${number(visible.length)} of ${number(all.length)}`)),
          filterBar(ctx, all, filter),
          h('div', { class: 'master-detail network-split' },
            panel({ title: 'Requests', flush: true, body: requestTable(ctx, visible, capture, selected, flagged) }),
            side),
        ];
      }
    }
  }
  if (tab === 'anomalies') content = panel({ title: 'Anomalies', flush: true, body: anomalyList(ctx, anomalies, capture) });
  if (tab === 'compare') {
    const other = captures.some((item) => item.id === ctx.params.against) ? ctx.params.against : '';
    const answer = other ? await ctx.attempt(paths.compareCaptures(capture, other)) : { ok: false };
    content = panel({ title: `Compare ${capture}`, body: h('div', { class: 'compare' }, comparison(ctx, captures, capture, other, answer)) });
  }
  const counts = { anomalies: anomalies.length, requests: overview.requests };
  return [
    head,
    h('div', { class: 'network-summary' }, picker, facts([
      { label: 'Requests', value: number(overview.requests) },
      { label: 'Failed', value: number(overview.failed), tone: overview.failed ? 'negative' : null },
      { label: 'Client errors', value: number(overview.client_errors), tone: overview.client_errors ? 'attention' : null },
      { label: 'Server errors', value: number(overview.server_errors), tone: overview.server_errors ? 'negative' : null },
      { label: 'Duration', value: milliseconds(overview.duration_ms) },
      { label: 'Transfer', value: bytes(overview.transfer_bytes) },
      { label: 'Redacted', value: number(overview.capture.redactions) },
    ])),
    tabs({ label: 'Capture views', selected: tab, onSelect: (id) => ctx.update({ tab: id }), items: TABS.map(([id, label]) => ({ id, label, count: counts[id] })) }),
    tabPanel(tab, content),
  ];
}
