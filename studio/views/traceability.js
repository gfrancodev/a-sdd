// Traceability: objective to requirement to task to criterion to evidence (asdd trace show).
// Where a chain is broken, the row names the missing link.

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { number, shortHash, stamp } from '../core/format.js';
import { pageHead, panel, facts, table, status, idLink, unavailable, notice, field, select } from '../components/ui.js';
import { demandScope, exportActions } from './shared.js';

const VERIFIED = 'verified';

export async function render(ctx) {
  const scope = await demandScope(ctx);
  const head = pageHead({ eyebrow: 'Demand', title: 'Traceability', lede: 'Each requirement linked to its objective, the tasks that build it, the criteria that prove it and the evidence behind them.', actions: exportActions('Traceability') });
  if (!scope.demand) return [head, scope.context];
  const demand = scope.demand.id;
  const answer = await ctx.attempt(paths.trace(demand));
  if (!answer.ok) return [head, scope.context, unavailable(answer, 'The trace')];
  const trace = answer.value;
  const rows = trace.requirements ?? [];
  if (!rows.length) return [head, scope.context, notice({ tone: 'neutral', title: `${demand} has no traceability matrix yet.`, body: trace.note ? `The runtime says: ${trace.note}.` : 'The matrix is written with the master specification.' })];
  const only = ctx.params.only === 'unproven';
  const visible = only ? rows.filter((row) => row.status !== VERIFIED) : rows;
  const links = (items, view, key) => (items?.length
    ? h('span', { class: 'refs' }, items.map((item) => h('span', { class: 'cluster' }, linkOf(view, demand, key, item.ref), item.status ? h('span', { class: 'small muted' }, item.status) : null)))
    : h('span', { class: 'tone-attention small' }, 'none'));
  return [
    head,
    scope.context,
    facts([
      { label: 'Requirements', value: number(rows.length) },
      { label: 'Verified', value: `${number(rows.length - trace.unproven)} / ${number(rows.length)}`, tone: trace.unproven ? 'attention' : 'positive' },
      { label: 'Without proof', value: number(trace.unproven), tone: trace.unproven ? 'attention' : 'positive', note: 'a missing link or a criterion without passing evidence' },
      { label: 'Built', value: trace.revision ? shortHash(trace.revision) : 'Unknown revision', note: trace.generated_at ? stamp(trace.generated_at) : null },
    ]),
    h('div', { class: 'toolbar' },
      field('Show', select([['', 'Every requirement'], ['unproven', 'Only without proof']], only ? 'unproven' : '', (value) => ctx.update({ only: value || undefined })))),
    panel({
      title: 'Requirements', aside: `${number(visible.length)} shown`, flush: true,
      body: table({
        caption: 'Requirement chains from objective to evidence, with what each still lacks',
        rows: visible,
        rowKey: (row) => row.requirement,
        tone: (row) => (row.status === VERIFIED ? null : 'attention'),
        columns: [
          { label: 'Requirement', cell: (row) => h('span', { class: 'id' }, row.requirement) },
          { label: 'Status', cell: (row) => status(row.status) },
          { label: 'Objectives', cell: (row) => links(row.objectives, null) },
          { label: 'Tasks', cell: (row) => links(row.tasks, 'tasks', 'task') },
          { label: 'Criteria', cell: (row) => links(row.criteria, null) },
          { label: 'Evidence', cell: (row) => links(row.evidence, 'evidence', 'id') },
          { label: 'Missing', wrap: true, cell: (row) => (row.missing?.length ? h('ul', { class: 'stack-tight small' }, row.missing.map((text) => h('li', null, text))) : h('span', { class: 'muted' }, 'Nothing')) },
        ],
      }),
    }),
  ];
}

function linkOf(view, demand, key, ref) {
  if (!view) return h('span', { class: 'id' }, ref);
  return idLink(view, { demand, [key]: ref }, ref);
}
