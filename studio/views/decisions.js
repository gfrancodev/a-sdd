// Decisions: the register of the demand, open ones first, with resolve when the page may write.

import { h } from '../core/dom.js';
import { paths, postJson } from '../core/api.js';
import { invalidate } from '../core/store.js';
import { number } from '../core/format.js';
import { isOpen } from '../core/status.js';
import { pageHead, facts, unavailable, empty, tabs, tabPanel } from '../components/ui.js';
import { decisionCard } from '../components/decision-card.js';
import { demandScope, exportActions } from './shared.js';

export async function render(ctx) {
  const scope = await demandScope(ctx);
  const head = pageHead({ eyebrow: 'Demand', title: 'Decisions', lede: 'Every choice that shaped the demand: the alternatives, what was selected, why and by whose authority.', actions: exportActions('Decisions') });
  if (!scope.demand) return [head, scope.context];
  const demand = scope.demand.id;
  const answer = await ctx.attempt(paths.decisions(demand));
  if (!answer.ok) return [head, scope.context, unavailable(answer, 'The decision register')];
  const all = answer.value.decisions ?? [];
  const open = all.filter(isOpen);
  const show = ctx.params.show === 'all' || !open.length ? 'all' : ctx.params.show === 'resolved' ? 'resolved' : 'open';
  const visible = show === 'open' ? open : show === 'resolved' ? all.filter((item) => !isOpen(item)) : [...open, ...all.filter((item) => !isOpen(item))];
  const resolve = ctx.canWrite ? (decision) => async (option, rationale) => {
    await postJson(paths.resolveDecision(demand, decision.id), { option, rationale }, ctx.token());
    invalidate((path) => path.startsWith(paths.demand(demand)));
  } : null;
  return [
    head,
    scope.context,
    facts([
      { label: 'Decisions', value: number(answer.value.total ?? all.length) },
      { label: 'Resolved', value: number(all.length - open.length), tone: 'positive' },
      { label: 'Open', value: number(open.length), tone: open.length ? 'attention' : null, note: 'wait for their authority' },
      { label: 'Critical open', value: number(answer.value.open_critical_decisions ?? 0), tone: answer.value.open_critical_decisions ? 'negative' : null },
    ]),
    h('div', { class: 'stack-tight' },
      tabs({
        label: 'Decisions shown', selected: show,
        items: [{ id: 'open', label: 'Open', count: open.length }, { id: 'resolved', label: 'Resolved', count: all.length - open.length }, { id: 'all', label: 'All', count: all.length }],
        onSelect: (value) => ctx.update({ show: value }),
      }),
      tabPanel(show, visible.length ? visible.map((decision) => decisionCard(decision, { resolve: resolve?.(decision), refusal: ctx.refusal })) : empty('Nothing here.', 'No decision is in this list.', { label: 'Show every decision', view: 'decisions', params: { demand, show: 'all' } }))),
  ];
}
