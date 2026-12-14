// Brainstorming: the demand as it was received and understood. The request, the objective,
// how it was classified, the baseline and the decisions taken to shape it.

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { pageHead, panel, unavailable, empty, ledger, ledgerRow, status, idLink } from '../components/ui.js';
import { specificationViewer } from '../components/specification-viewer.js';
import { demandScope, demandDocuments, exportActions } from './shared.js';

export async function render(ctx) {
  const scope = await demandScope(ctx);
  const head = pageHead({ eyebrow: 'Demand', title: 'Brainstorming', lede: 'The problem as received, the objective it must reach and the choices that shaped it.', actions: exportActions('Brainstorming') });
  if (!scope.demand) return [head, scope.context];
  const { demand } = scope;
  const docs = await demandDocuments(ctx, demand.id);
  const record = docs.documents.find((item) => item.root === 'demand');
  const baseline = docs.documents.find((item) => item.root === 'baseline');
  const decisions = await ctx.attempt(paths.decisions(demand.id));
  return [
    head,
    scope.context,
    h('div', { class: 'split' },
      h('div', { class: 'stack' },
        record ? await specificationViewer(ctx, { scope: 'project', path: record.path, listing: docs.listing }) : (docs.ok ? empty('The demand record is not listed.') : unavailable(docs, 'The document listing')),
        panel({
          title: 'Acceptance criteria', aside: `${demand.criteria?.length ?? 0} criteria`, flush: true,
          body: demand.criteria?.length ? ledger(demand.criteria.map((criterion) => ledgerRow({ ident: h('span', { class: 'id' }, criterion.id), body: criterion.text }))) : empty('No criterion yet.'),
        })),
      h('div', { class: 'stack' },
        panel({
          title: 'Shaping decisions', flush: true,
          body: decisions.ok
            ? (decisions.value.decisions?.length ? ledger(decisions.value.decisions.map((item) => ledgerRow({
              ident: idLink('decisions', { demand: demand.id }, item.id), body: item.title, end: status(item.status),
              note: item.alternatives?.find((alternative) => alternative.id === item.selected)?.name,
            }))) : empty('No decision recorded for this demand.'))
            : h('div', { class: 'panel-body' }, unavailable(decisions, 'The decision register')),
        }),
        baseline ? panel({ title: 'Baseline', aside: h('a', { class: 'link', href: ctx.href('documents', { scope: 'project', path: baseline.path }) }, 'Open'), body: h('p', { class: 'small muted' }, 'What the repository looked like when the demand started: the reference for every change and every check.') }) : null)),
  ];
}
