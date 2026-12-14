// Agents: who can work, what each may do (asdd agent list), and who holds a task right now
// (the leases of each demand, from asdd demand next).

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { number } from '../core/format.js';
import { pageHead, panel, facts, unavailable, empty, ledger, ledgerRow, idLink } from '../components/ui.js';
import { agentProfile } from '../components/agent-profile.js';
import { exportActions } from './shared.js';

export async function render(ctx) {
  const head = pageHead({ eyebrow: 'Platform', title: 'Agents', lede: 'The orchestrator holds the demand; workers get one task each, with a write scope and a lease.', actions: exportActions('Agents') });
  const [answer, list] = await Promise.all([ctx.attempt(paths.agents), ctx.load(paths.demands)]);
  const open = (list.demands ?? []).filter((demand) => !['closed', 'cancelled'].includes(demand.state));
  const views = await Promise.all(open.map((demand) => ctx.attempt(paths.demand(demand.id)).then((view) => ({ demand: demand.id, view }))));
  const leases = views.flatMap(({ demand, view }) => (view.ok ? view.value.leases ?? [] : []).map((lease) => ({ ...lease, demand })));
  const holders = new Set(leases.map((lease) => lease.owner));
  const holding = panel({
    title: 'Holding work now', aside: `${number(leases.length)} leases`, flush: true,
    body: leases.length ? ledger(leases.map((lease) => ledgerRow({
      ident: h('span', { class: 'card-owner nowrap' }, lease.owner), body: idLink('tasks', { demand: lease.demand, task: lease.task }, `${lease.demand} ${lease.task}`),
    })), { gutter: 'wide' }) : h('div', { class: 'panel-body' }, empty('Nobody holds a task.', 'An agent takes a lease when it starts a task.', { label: 'See the tasks', view: 'tasks' })),
  });
  if (!answer.ok) return [head, unavailable(answer, 'The agent registry'), holding];
  const agents = answer.value.agents ?? [];
  // A worker lease names the instance (implementer-1); its registry entry is worker.implementer.
  const leasesOf = (agent) => leases.filter((lease) => lease.owner === agent.id || lease.owner.startsWith(`${agent.id.replace(/^worker\./, '')}-`));
  return [
    head,
    facts([
      { label: 'Agents', value: number(agents.length), note: `${number(agents.filter((agent) => agent.type === 'central').length)} central, ${number(agents.filter((agent) => agent.type !== 'central').length)} workers` },
      { label: 'Working now', value: number(holders.size), tone: holders.size ? 'active' : null },
      { label: 'Leases held', value: number(leases.length) },
    ]),
    h('div', { class: 'split' },
      panel({ title: 'Registry', flush: true, body: agents.length ? h('ul', { class: 'agent-list' }, agents.map((agent) => agentProfile(agent, leasesOf(agent)))) : empty('No agent registered.') }),
      holding),
  ];
}
