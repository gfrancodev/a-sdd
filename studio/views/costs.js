// Costs: tokens, money against the budget, time per phase, rework. The question a tech lead
// asks after an autonomous run: what did it cost and where did the time go.

import { h, s } from '../core/dom.js';
import { paths } from '../core/api.js';
import { usd, number, compact, duration, sentence, plural } from '../core/format.js';
import { pageHead, panel, facts, table, status, idLink, unavailable, meter, empty } from '../components/ui.js';
import { demandScope, exportActions } from './shared.js';

function phaseBars(phases) {
  const visible = phases.filter((phase) => phase.seconds > 0 || phase.visits > 0);
  if (!visible.length) return empty('No phase time recorded.');
  const max = Math.max(1, ...visible.map((phase) => phase.seconds));
  const row = 26;
  const labelWidth = 120;
  const width = 560;
  const height = visible.length * row;
  return h('figure', { class: 'chart' },
    s('svg', { viewBox: `0 0 ${width} ${height}`, class: 'bars', role: 'img', 'aria-label': `Time per phase: ${visible.map((phase) => `${phase.state} ${duration(phase.seconds)}`).join(', ')}` },
      visible.map((phase, index) => {
        const barWidth = Math.max(2, ((width - labelWidth - 110) * phase.seconds) / max);
        const y = index * row;
        return s('g', { transform: `translate(0 ${y})` },
          s('text', { x: 0, y: 17, class: 'bar-label' }, sentence(phase.state)),
          s('rect', { x: labelWidth, y: 6, width: barWidth, height: 14, rx: 1, class: 'bar' }),
          s('text', { x: labelWidth + barWidth + 8, y: 17, class: 'bar-value' }, `${duration(phase.seconds)}${phase.visits > 1 ? `, ${phase.visits} visits` : ''}`));
      })),
    h('figcaption', { class: 'sr-only' }, 'Time spent in each phase of the workflow'));
}

export async function render(ctx) {
  const scope = await demandScope(ctx);
  const head = pageHead({ eyebrow: 'Demand', title: 'Costs', lede: 'Tokens, money against the budget, time per phase and how much work was redone.', actions: exportActions('Costs') });
  const all = await ctx.attempt(paths.metrics);
  const comparison = all.ok && all.value.demands?.length ? panel({
    title: 'All demands', flush: true,
    body: table({
      caption: 'Cost and rework per demand',
      rows: all.value.demands,
      tone: (entry) => (entry.blocked_by_budget ? 'negative' : entry.budget?.state !== 'within' ? 'attention' : null),
      columns: [
        { label: 'Demand', cell: (entry) => idLink('costs', { demand: entry.demand }, entry.demand) },
        { label: 'State', cell: (entry) => status(entry.state) },
        { label: 'Input tokens', num: true, cell: (entry) => number(entry.input_tokens) },
        { label: 'Output tokens', num: true, cell: (entry) => number(entry.output_tokens) },
        { label: 'Spent', num: true, cell: (entry) => usd(entry.budget?.spent_usd) },
        { label: 'Budget', num: true, cell: (entry) => (entry.budget?.limit_usd ? `${usd(entry.budget.limit_usd)}${entry.budget.enforced ? '' : ', advisory'}` : 'none') },
        { label: 'Reworks', num: true, cell: (entry) => number(entry.tasks?.reworks) },
        { label: 'Interventions', num: true, cell: (entry) => number(entry.human_interventions) },
      ],
    }),
  }) : null;
  if (!scope.demand) return [head, scope.context, comparison];
  const answer = await ctx.attempt(paths.demandMetrics(scope.demand.id));
  if (!answer.ok) return [head, scope.context, unavailable(answer, 'The metrics of the demand'), comparison];
  const metrics = answer.value;
  const budget = metrics.budget ?? {};
  const budgetTone = budget.state === 'within' ? 'positive' : budget.state === 'exhausted' ? 'negative' : 'attention';
  const firstPass = metrics.tasks?.verified ? Math.round((100 * (metrics.tasks.first_pass_verified ?? 0)) / metrics.tasks.verified) : null;
  return [
    head,
    scope.context,
    facts([
      { label: 'Spent', value: usd(budget.spent_usd), note: budget.limit_usd ? `of ${usd(budget.limit_usd)}, ${budget.enforced ? 'enforced' : 'advisory'}` : 'no budget' },
      { label: 'Tokens', value: compact((metrics.input_tokens ?? 0) + (metrics.output_tokens ?? 0)), note: `${number(metrics.input_tokens)} in, ${number(metrics.output_tokens)} out` },
      { label: 'Time in phases', value: duration((metrics.phases ?? []).reduce((sum, phase) => sum + (phase.seconds ?? 0), 0)) },
      { label: 'First pass verified', value: firstPass === null ? 'n/a' : `${firstPass}%`, note: plural(metrics.tasks?.reworks ?? 0, 'rework', 'reworks'), tone: firstPass !== null && firstPass < 50 ? 'attention' : null },
      { label: 'Human interventions', value: number(metrics.human_interventions), note: `${number(metrics.blocks)} blocks` },
    ]),
    h('div', { class: 'split' },
      panel({ title: 'Time per phase', body: phaseBars(metrics.phases ?? []) }),
      panel({
        title: 'Budget', aside: status(budget.state ?? 'unknown', { tone: budgetTone }),
        body: h('div', { class: 'stack' },
          budget.limit_usd ? meter(budget.spent_usd ?? 0, budget.limit_usd, budgetTone, `Budget used: ${budget.percent ?? 0} percent`) : null,
          h('p', { class: 'small' }, budget.limit_usd ? `${budget.percent ?? 0}% of the budget used.` : 'No budget is set for this demand.', metrics.blocked_by_budget ? ' The budget blocks further work.' : ''),
          h('dl', { class: 'kv' },
            h('dt', null, 'Evidence'), h('dd', null, `${number(metrics.evidence?.passed)} passed, ${number(metrics.evidence?.failed)} failed, ${number(metrics.evidence?.not_verified)} not verified`),
            h('dt', null, 'Command time'), h('dd', null, duration(metrics.evidence?.command_seconds)),
            h('dt', null, 'Tasks'), h('dd', null, `${number(metrics.tasks?.done)} done of ${number(metrics.tasks?.total)}, ${number(metrics.tasks?.failed)} failed, ${number(metrics.tasks?.blocked)} blocked`))),
      })),
    comparison,
  ];
}
