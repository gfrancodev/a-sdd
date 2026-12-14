// The context bar of every view about one demand: which demand and where it is. The demand is
// chosen once, in the bar of the Studio, and kept across views; the address carries it, so a
// link keeps it.

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { sentence } from '../core/format.js';
import { chosenDemand } from '../core/catalog.js';
import { phaseRail } from './phase-rail.js';
import { status, empty } from './ui.js';

/** Resolve the demand of a view: the address, then the last one chosen, then the active one, then the first. */
export async function resolveDemand(ctx) {
  const [list, current] = await Promise.all([ctx.load(paths.demands), ctx.load(paths.status)]);
  const demands = list.demands ?? [];
  return { demands, demand: chosenDemand(demands, current, ctx.params), status: current };
}

/** Context bar. view is the answer of GET /demands/{id} when the caller already has it. */
export function demandContext({ demands, demand, view }) {
  if (!demand) return empty('No demand yet.', 'Create one with asdd demand create, or ask the agent to start one.', { label: 'Back to the overview', view: 'overview' });
  const failing = (view?.exit_gates ?? []).some((gate) => gate.enforcement === 'blocking' && !gate.passed && gate.status === 'failed');
  return h('section', { class: 'context', 'aria-label': `Demand ${demand.id}` },
    h('div', { class: 'context-state' },
      h('p', { class: 'context-title' }, h('span', { class: 'id' }, demand.id), h('span', { class: 'context-name' }, demand.title)),
      h('p', { class: 'cluster small', id: 'demand-state' },
        status(demand.state), h('span', { class: 'muted' }, `${sentence(demand.workflow)} workflow`),
        h('span', { class: 'muted' }, `${demand.complexity ?? ''} ${demand.risk ? `${demand.risk} risk` : ''}`.trim()))),
    phaseRail({ workflow: demand.workflow, state: demand.state, failing }));
}
