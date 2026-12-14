// The context bar of every view about one demand: which demand, where it is, and a way to
// switch to another one. The choice lives in the address, so a link keeps it.

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { update } from '../core/router.js';
import { sentence } from '../core/format.js';
import { phaseRail } from './phase-rail.js';
import { field, select, status, empty } from './ui.js';

/** Resolve the demand of a view: the address, then the active demand, then the first. */
export async function resolveDemand(ctx) {
  const [list, current] = await Promise.all([ctx.load(paths.demands), ctx.load(paths.status)]);
  const demands = list.demands ?? [];
  const wanted = ctx.params.demand;
  const demand = demands.find((item) => item.id === wanted)
    ?? demands.find((item) => item.id === current.active_demand?.id)
    ?? demands[0] ?? null;
  return { demands, demand, status: current };
}

/** Context bar. view is the answer of GET /demands/{id} when the caller already has it. */
export function demandContext({ demands, demand, view }) {
  if (!demand) return empty('No demand yet.', 'Create one with asdd demand create, or ask the agent to start one.');
  const failing = (view?.exit_gates ?? []).some((gate) => gate.enforcement === 'blocking' && !gate.passed && gate.status === 'failed');
  const chooser = select(demands.map((item) => [item.id, `${item.id}  ${item.title}`]), demand.id,
    (value) => update({ demand: value, id: undefined, doc: undefined, task: undefined }), { 'aria-describedby': 'demand-state' });
  return h('section', { class: 'context', 'aria-label': 'Demand' },
    h('div', { class: 'context-state' }, field('Demand', chooser),
      h('p', { class: 'cluster small', id: 'demand-state' },
        status(demand.state), h('span', { class: 'muted' }, `${sentence(demand.workflow)} workflow`),
        h('span', { class: 'muted' }, `${demand.complexity ?? ''} ${demand.risk ? `${demand.risk} risk` : ''}`.trim()))),
    phaseRail({ workflow: demand.workflow, state: demand.state, failing }));
}
