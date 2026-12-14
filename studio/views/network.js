// Network: the HTTP Archive captures of the project, sanitized on import. One capture at a
// time: its anomalies, its requests with the detail of one, its waterfall and how it compares
// with another capture of the same scenario.

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { href } from '../core/router.js';
import { number, sentence } from '../core/format.js';
import { pageHead, panel, facts, field, select, search, kv, table, tabs, tabPanel, empty, unavailable, errorNotice, status } from '../components/ui.js';
import { exportActions } from './shared.js';

const SEVERITY_TONE = { critical: 'negative', high: 'negative', medium: 'attention', low: 'neutral' };
const TABS = [['waterfall', 'Waterfall'], ['anomalies', 'Anomalies'], ['requests', 'Requests'], ['compare', 'Compare']];

const bytes = (value) => (value >= 1048576 ? `${(value / 1048576).toFixed(1)} MB` : value >= 1024 ? `${Math.round(value / 1024)} KB` : `${number(value)} B`);
const milliseconds = (value) => `${number(Math.round(value ?? 0))} ms`;
const statusTone = (request) => (request.failure || request.status >= 500 ? 'negative' : request.status >= 400 ? 'attention' : null);
const statusText = (request) => (request.failure ? 'failed' : String(request.status));

function anomalyList(ctx, anomalies, capture) {
  if (!anomalies.length) return empty('No anomaly.', 'Every rule of protocol/debugging/har-anomalies.xml passed on this capture.');
  return h('ul', { class: 'ledger', data: { gutter: 'none' } }, anomalies.map((anomaly) => h('li', { data: { tone: SEVERITY_TONE[anomaly.severity] ?? null } },
    h('div', { class: 'ledger-body' },
      h('span', { class: 'code strong' }, anomaly.rule), h('br'),
      h('span', null, anomaly.description),
      h('span', { class: 'refs' }, ` In ${anomaly.requests.length === 1 ? 'request' : 'requests'} `, anomaly.requests.map((request, index) => [index ? ', ' : '',
        h('a', { class: 'link', href: href('network', { ...ctx.params, capture, tab: 'requests', request }) }, request)]))),
    status(anomaly.severity, { tone: SEVERITY_TONE[anomaly.severity] }))));
}

function requestTable(ctx, requests, capture, selected) {
  return table({
    caption: 'Requests of the capture, in the order they started',
    rowKey: (request) => request.id,
    tone: statusTone,
    rows: requests,
    empty: 'No request matches.',
    columns: [
      { label: 'Request', nowrap: true, cell: (request) => h('a', { class: 'id link', href: href('network', { ...ctx.params, capture, request: request.id }), 'aria-current': request.id === selected ? 'true' : null }, request.id) },
      { label: 'Status', nowrap: true, cell: statusText },
      { label: 'Method', nowrap: true, cell: (request) => request.method },
      { label: 'Address', wrap: true, cell: (request) => h('span', { class: 'code' }, request.url) },
      { label: 'Type', nowrap: true, cell: (request) => request.resource_type },
      { label: 'Duration', num: true, cell: (request) => milliseconds(request.duration_ms) },
    ],
  });
}

function pairs(title, items) {
  if (!items?.length) return null;
  return h('section', { class: 'stack' }, h('h3', { class: 'panel-subtitle' }, title), kv(items.map((item) => [item.name, h('span', { class: 'code' }, item.value)])));
}

function body(title, content) {
  if (!content?.text) return h('p', { class: 'muted' }, `${title}: ${content?.mime_type || 'no type'}, ${bytes(content?.size_bytes ?? 0)}, not kept.`);
  return h('section', { class: 'stack' }, h('h3', { class: 'panel-subtitle' }, `${title}${content.truncated ? ' (truncated)' : ''}`),
    h('pre', { class: 'source', tabindex: '0', 'aria-label': title }, content.text));
}

function requestDetail(answer) {
  if (!answer) return empty('Select a request.', 'Its sanitized headers, query, bodies and timings appear here.');
  if (!answer.ok) return errorNotice(answer.error);
  const detail = answer.value;
  const timings = detail.timings ?? {};
  return h('div', { class: 'stack' },
    kv([['Address', h('span', { class: 'code' }, detail.request.url)], ['Status', `${statusText(detail.request)} ${detail.status_text ?? ''}`],
      ['Started', detail.started_at], ['Protocol', detail.http_version], ['Server', detail.server_address], ['Redirect', detail.redirect_url],
      ['Timings', ['blocked', 'dns', 'connect', 'ssl', 'send', 'wait', 'receive'].filter((phase) => timings[phase] >= 0).map((phase) => `${phase} ${milliseconds(timings[phase])}`).join(', ')]]),
    pairs('Request headers', detail.request_headers), pairs('Query', detail.query), body('Request body', detail.request_body),
    pairs('Response headers', detail.response_headers), body('Response body', detail.response_body));
}

function waterfall(answer, anomalies) {
  if (!answer.ok) return unavailable(answer, 'The waterfall');
  const entries = answer.value.entries ?? [];
  if (!entries.length) return empty('The capture has no request.');
  // The worst anomaly each request takes part in becomes a marker at the end of its bar.
  const flagged = new Map();
  for (const anomaly of anomalies) {
    const tone = SEVERITY_TONE[anomaly.severity] ?? 'neutral';
    for (const request of anomaly.requests ?? []) {
      const known = flagged.get(request);
      if (!known || (known.tone !== 'negative' && tone === 'negative')) flagged.set(request, { tone, rule: anomaly.rule });
    }
  }
  const scale = 40;
  return h('ol', { class: 'flow', 'aria-label': `Waterfall of ${entries.length} requests over ${milliseconds(answer.value.duration_ms)}` }, entries.map((entry) => {
    const marker = flagged.get(entry.request.id);
    const bar = h('span', { class: 'flow-bar' });
    const track = h('span', { class: 'flow-track', 'aria-hidden': 'true' }, bar,
      marker ? h('span', { class: 'flow-marker', data: { tone: marker.tone } }) : null);
    track.style.setProperty('--start', `${((entry.offset / scale) * 100).toFixed(3)}%`);
    track.style.setProperty('--span', `${((entry.width / scale) * 100).toFixed(3)}%`);
    return h('li', { class: 'flow-row', data: { tone: statusTone(entry.request) } },
      h('span', { class: 'flow-label' },
        h('span', { class: 'id' }, entry.request.id), ' ', h('span', { class: 'code' }, `${entry.request.method} ${entry.request.url}`), ' ',
        h('span', { class: 'muted' }, `${statusText(entry.request)}, starts ${milliseconds(entry.request.start_ms)}, takes ${milliseconds(entry.request.duration_ms)}`),
        marker ? h('span', { class: 'sr-only' }, `, anomaly ${marker.rule}`) : null),
      track);
  }));
}

function comparison(ctx, captures, capture, other, answer) {
  const choices = [['', 'Choose a capture'], ...captures.filter((item) => item.id !== capture).map((item) => [item.id, `${item.id} ${item.label ?? item.source}`])];
  const control = h('div', { class: 'toolbar' }, field('Compare with the capture taken after the change', select(choices, other, (value) => ctx.update({ against: value || undefined }))));
  if (!other) return [control, empty('Choose the capture taken after the change.', 'The comparison shows what was fixed, what is new and how each endpoint changed.')];
  if (!answer.ok) return [control, unavailable(answer, 'The comparison')];
  const result = answer.value;
  const changed = (result.endpoints ?? []).filter((endpoint) => endpoint.before_count !== endpoint.after_count || String(endpoint.before_statuses) !== String(endpoint.after_statuses) || endpoint.before_average_ms !== endpoint.after_average_ms);
  const signed = (value) => `${value > 0 ? '+' : ''}${value}%`;
  return [
    control,
    facts([
      { label: 'Requests', value: signed(result.requests_change_percent) },
      { label: 'Duration', value: signed(result.duration_change_percent), tone: result.duration_change_percent < 0 ? 'positive' : result.duration_change_percent > 0 ? 'attention' : null },
      { label: 'Errors', value: `${result.errors_before} to ${result.errors_after}`, tone: result.errors_after < result.errors_before ? 'positive' : result.errors_after > result.errors_before ? 'negative' : null },
      { label: 'Anomalies fixed', value: number(result.anomalies_fixed.length), tone: result.anomalies_fixed.length ? 'positive' : null },
      { label: 'Anomalies new', value: number(result.anomalies_new.length), tone: result.anomalies_new.length ? 'negative' : null },
    ]),
    kv([['Fixed', result.anomalies_fixed.join(', ') || 'none'], ['New', result.anomalies_new.join(', ') || 'none'], ['Kept', result.anomalies_stayed.join(', ') || 'none']]),
    table({
      caption: 'Endpoints that changed between the two captures', rows: changed, rowKey: (endpoint) => endpoint.endpoint, empty: 'No endpoint changed.',
      columns: [
        { label: 'Endpoint', wrap: true, cell: (endpoint) => h('span', { class: 'code' }, endpoint.endpoint) },
        { label: 'Before', nowrap: true, cell: (endpoint) => `${endpoint.before_count} x ${endpoint.before_statuses.join(' ') || '-'}` },
        { label: 'After', nowrap: true, cell: (endpoint) => `${endpoint.after_count} x ${endpoint.after_statuses.join(' ') || '-'}` },
        { label: 'Average before', num: true, cell: (endpoint) => milliseconds(endpoint.before_average_ms) },
        { label: 'Average after', num: true, cell: (endpoint) => milliseconds(endpoint.after_average_ms) },
      ],
    }),
  ];
}

export async function render(ctx) {
  const head = pageHead({ eyebrow: 'Diagnostics', title: 'Network', lede: 'HTTP Archive captures, sanitized when they were imported: anomalies, requests, timing and the difference a change made.', actions: exportActions('Network') });
  const listing = await ctx.attempt(paths.captures);
  if (!listing.ok) return [head, unavailable(listing, 'Network captures')];
  const captures = listing.value.captures ?? [];
  if (!captures.length) return [head, empty('No capture yet.', 'Record the scenario in a browser or with Playwright and run asdd har import FILE. Only the sanitized capture is kept.', { label: 'Open the debug sessions', view: 'debugging' })];
  const capture = captures.some((item) => item.id === ctx.params.capture) ? ctx.params.capture : captures[captures.length - 1].id;
  const tab = TABS.some(([id]) => id === ctx.params.tab) ? ctx.params.tab : ctx.params.request ? 'requests' : 'waterfall';
  const summary = await ctx.attempt(paths.capture(capture));
  const picker = h('div', { class: 'toolbar' },
    field('Capture', select(captures.map((item) => [item.id, `${item.id} ${item.label || item.source}`]), capture, (value) => ctx.update({ capture: value, request: undefined, against: undefined })), true));
  if (!summary.ok) return [head, picker, unavailable(summary, `The summary of ${capture}`)];
  const overview = summary.value;
  const chooseTab = (id) => ctx.update({ tab: id });
  let content;
  if (tab === 'anomalies') content = panel({ title: 'Anomalies', flush: true, body: anomalyList(ctx, overview.anomalies ?? [], capture) });
  if (tab === 'requests') {
    const answer = await ctx.attempt(paths.captureRequests(capture));
    const all = answer.ok ? answer.value.requests ?? [] : [];
    const needle = (ctx.params.q ?? '').toLowerCase();
    const type = ctx.params.type ?? '';
    const visible = all.filter((request) => (!type || request.resource_type === type) && (!needle || `${request.id} ${request.method} ${request.url} ${request.status}`.toLowerCase().includes(needle)));
    const selected = ctx.params.request ?? '';
    const detail = selected ? await ctx.attempt(paths.captureRequest(capture, selected)) : null;
    content = answer.ok ? [
      h('div', { class: 'toolbar', role: 'search' },
        field('Search', search(ctx.params.q, (value) => ctx.update({ q: value || undefined }), 'Address, method, status'), true),
        field('Type', select([['', 'Any type'], ...[...new Set(all.map((request) => request.resource_type))].map((value) => [value, sentence(value)])], type, (value) => ctx.update({ type: value || undefined }))),
        h('p', { class: 'toolbar-count', role: 'status' }, `${number(visible.length)} of ${number(all.length)}`)),
      h('div', { class: 'master-detail network-split' },
        panel({ title: 'Requests', flush: true, body: requestTable(ctx, visible, capture, selected) }),
        panel({ title: selected ? `Request ${selected}` : 'Request', body: requestDetail(detail), id: 'network-detail' })),
    ] : unavailable(answer, 'The requests');
  }
  if (tab === 'waterfall') content = panel({ title: 'Waterfall', aside: h('span', { class: 'micro' }, 'rings mark requests with an anomaly'), body: waterfall(await ctx.attempt(paths.captureWaterfall(capture)), overview.anomalies ?? []) });
  if (tab === 'compare') {
    const other = captures.some((item) => item.id === ctx.params.against) ? ctx.params.against : '';
    const answer = other ? await ctx.attempt(paths.compareCaptures(capture, other)) : { ok: false };
    content = panel({ title: `Compare ${capture}`, body: comparison(ctx, captures, capture, other, answer) });
  }
  const counts = { anomalies: overview.anomalies?.length ?? 0, requests: overview.requests };
  return [
    head,
    picker,
    facts([
      { label: 'Requests', value: number(overview.requests) },
      { label: 'Failed', value: number(overview.failed), tone: overview.failed ? 'negative' : null },
      { label: 'Client errors', value: number(overview.client_errors), tone: overview.client_errors ? 'attention' : null },
      { label: 'Server errors', value: number(overview.server_errors), tone: overview.server_errors ? 'negative' : null },
      { label: 'Duration', value: milliseconds(overview.duration_ms) },
      { label: 'Transfer', value: bytes(overview.transfer_bytes) },
      { label: 'Redacted on import', value: number(overview.capture.redactions) },
    ]),
    tabs({ label: 'Capture views', selected: tab, onSelect: chooseTab, items: TABS.map(([id, label]) => ({ id, label, count: counts[id] })) }),
    tabPanel(tab, content),
  ];
}
