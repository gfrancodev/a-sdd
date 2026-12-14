// Evidence: every record of the demand, filterable, and one record in full with its output
// and the criteria it proves.

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { href } from '../core/router.js';
import { clock, number, sentence } from '../core/format.js';
import { pageHead, panel, facts, field, select, search, status, empty, unavailable, errorNotice } from '../components/ui.js';
import { evidenceViewer } from '../components/evidence-viewer.js';
import { demandScope, exportActions } from './shared.js';

/** Requirement and criterion each evidence record backs, from the traceability matrix. */
export function provenBy(trace) {
  const map = new Map();
  const add = (ref, criterion) => {
    if (!map.has(ref)) map.set(ref, new Set());
    map.get(ref).add(criterion);
  };
  for (const row of trace?.requirements ?? []) {
    for (const item of row.evidence ?? []) for (const criterion of row.criteria ?? []) add(item.ref, `${row.requirement} ${criterion.ref}`);
  }
  return map;
}

export function evidenceList(ctx, records, { demand, selected, view = 'evidence' }) {
  return h('ul', { class: 'ledger evidence-list' }, records.map((record) => h('li', { data: { tone: record.status === 'failed' ? 'negative' : record.status === 'not-verified' ? 'attention' : null } },
    h('a', { class: 'id link', href: href(view, { ...ctx.params, demand, id: record.id }), 'aria-current': record.id === selected ? 'true' : null }, record.id),
    h('div', { class: 'ledger-body' },
      h('span', null, record.summary || sentence(record.type)),
      h('span', { class: 'refs' }, ` ${record.capability ?? record.type}${record.task ? `, ${record.task}` : ''}, ${clock(record.started_at)}`)),
    status(record.status))));
}

export async function render(ctx) {
  const scope = await demandScope(ctx);
  const head = pageHead({ eyebrow: 'Demand', title: 'Evidence', lede: 'What was run or attested, its result and the revision it ran on. A criterion is proven only by a record here.', actions: exportActions('Evidence') });
  if (!scope.demand) return [head, scope.context];
  const demand = scope.demand.id;
  const [answer, trace] = await Promise.all([ctx.attempt(paths.evidence(demand)), ctx.attempt(paths.trace(demand))]);
  if (!answer.ok) return [head, scope.context, unavailable(answer, 'The evidence list')];
  const all = [...(answer.value.evidence ?? [])].sort((left, right) => String(right.started_at).localeCompare(String(left.started_at)) || String(right.id).localeCompare(String(left.id)));
  const { status: wanted = '', type = '', q = '' } = ctx.params;
  const needle = q.toLowerCase();
  const records = all.filter((record) => (!wanted || record.status === wanted) && (!type || record.type === type)
    && (!needle || [record.id, record.summary, record.capability, record.hook, record.task, record.subject].some((value) => String(value ?? '').toLowerCase().includes(needle))));
  const statuses = [...new Set(all.map((record) => record.status))];
  const types = [...new Set(all.map((record) => record.type))];
  const selectedId = ctx.params.id ?? '';
  let detail = h('div', { class: 'panel-body' }, empty('Select a record.', 'Its command, output and the criteria it proves appear here.'));
  if (selectedId) {
    const record = await ctx.attempt(paths.evidenceItem(demand, selectedId));
    const proven = trace.ok ? [...(provenBy(trace.value).get(selectedId) ?? [])] : [];
    detail = h('div', { class: 'panel-body' }, record.ok ? evidenceViewer(record.value, { demand, criteria: proven }) : errorNotice(record.error));
  }
  const count = (value) => all.filter((record) => record.status === value).length;
  return [
    head,
    scope.context,
    facts([
      { label: 'Records', value: number(all.length) },
      { label: 'Passed', value: number(count('passed')), tone: 'positive' },
      { label: 'Failed', value: number(count('failed')), tone: count('failed') ? 'negative' : null },
      { label: 'Not verified', value: number(count('not-verified')), tone: count('not-verified') ? 'attention' : null },
    ]),
    h('div', { class: 'toolbar', role: 'search' },
      field('Search', search(q, (value) => ctx.update({ q: value || undefined }), 'Identifier, capability, task'), true),
      field('Status', select([['', 'Any status'], ...statuses.map((value) => [value, sentence(value)])], wanted, (value) => ctx.update({ status: value || undefined }))),
      field('Type', select([['', 'Any type'], ...types.map((value) => [value, sentence(value)])], type, (value) => ctx.update({ type: value || undefined }))),
      h('p', { class: 'toolbar-count', role: 'status' }, `${number(records.length)} of ${number(all.length)}`)),
    h('div', { class: 'master-detail evidence-split' },
      panel({ title: 'Records', flush: true, body: records.length ? evidenceList(ctx, records, { demand, selected: selectedId }) : empty('No record matches.', 'The search or a filter hides every record.', { label: 'Show every record', view: 'evidence', params: { demand } }) }),
      panel({ title: selectedId ? `Record ${selectedId}` : 'Record', flush: true, body: detail, id: 'evidence-detail' })),
  ];
}
