// Delivery: how far the demand got toward the delivery governance requires, what still blocks
// it, and the checkpoint an agent resumes from.

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { sentence, stamp, shortHash } from '../core/format.js';
import { pageHead, panel, kv, status, ledger, ledgerRow, empty, unavailable, notice } from '../components/ui.js';
import { gateStatus } from '../components/gate-status.js';
import { workspace, branchesOf } from './workspace.js';
import { demandScope, exportActions } from './shared.js';

// protocol/state-machines/delivery.xml, in order. rejected is shown as the state, never as a step.
const STEPS = ['not-started', 'implemented', 'verified', 'ready-for-review', 'awaiting-checks', 'awaiting-approval', 'merge-ready', 'merged', 'deployed', 'completed'];

export async function render(ctx) {
  const scope = await demandScope(ctx);
  const head = pageHead({ eyebrow: 'Delivery', title: 'Delivery', lede: 'Where the change is on its way out, against the target governance set, and what stops it.', actions: exportActions('Delivery') });
  if (!scope.demand) return [head, scope.context];
  const { demand, view } = scope;
  const [space, checkpoint] = await Promise.all([workspace(ctx), ctx.attempt(paths.checkpoint(demand.id))]);
  const branch = space.ok ? branchesOf(space.value).find((item) => item.demand === demand.id) : null;
  const reached = STEPS.indexOf(demand.delivery);
  const target = STEPS.indexOf(demand.delivery_target);
  const steps = STEPS.slice(0, Math.max(target, reached) + 1).map((step, index) => h('li', {
    class: 'rail-step', data: { step: index < reached ? 'done' : index === reached ? (index === target ? 'done' : 'current') : 'todo' },
    'aria-current': index === reached ? 'step' : null,
  }, h('span', { class: 'rail-name' }, sentence(step), index === target ? h('span', { class: 'muted' }, ' target') : null)));
  const deliveryGates = (view?.exit_gates ?? []).filter((gate) => /delivery|demand\./.test(gate.id));
  return [
    head,
    scope.context,
    panel({
      title: 'Delivery state', aside: status(demand.delivery, { label: `${sentence(demand.delivery)}, target ${sentence(demand.delivery_target).toLowerCase()}` }),
      body: h('ol', { class: 'rail delivery-rail', 'aria-label': `Delivery ${demand.delivery}, target ${demand.delivery_target}` }, steps),
    }),
    h('div', { class: 'split' },
      panel({
        title: 'What blocks delivery', flush: true,
        body: deliveryGates.length ? deliveryGates.map(gateStatus) : h('div', { class: 'panel-body' }, view?.phase?.id === 'delivery' ? empty('No delivery gate fails.') : notice({ title: `${demand.id} is in ${demand.state}.`, body: 'Delivery gates are evaluated when the demand reaches delivery.' })),
      }),
      h('div', { class: 'stack' },
        panel({
          title: 'Branch',
          body: branch ? kv([
            ['Name', h('span', { class: 'code' }, branch.name)],
            ['Head', h('span', { class: 'code' }, shortHash(branch.head))],
            ['Worktree', h('span', { class: 'code' }, branch.worktree)],
            ['Upstream', branch.current ? (branch.upstream ? `${branch.upstream}, ${branch.ahead} ahead, ${branch.behind} behind` : 'Not published') : 'Reported for the current branch only'],
          ]) : (space.ok ? empty('No branch is linked to this demand.') : unavailable(space, 'The workspace')),
        }),
        panel({
          title: 'Checkpoint', flush: !checkpoint.ok,
          body: checkpoint.ok ? h('div', { class: 'stack' },
            kv([
              ['Sequence', String(checkpoint.value.sequence)],
              ['Recorded', stamp(checkpoint.value.created_at)],
              ['Harness', checkpoint.value.harness],
              ['Revision', h('span', { class: 'code' }, shortHash(checkpoint.value.revision))],
              ['Next action', checkpoint.value.next_action],
              ['Open', `${checkpoint.value.open_tasks} tasks, ${checkpoint.value.open_decisions} decisions, ${checkpoint.value.open_questions} questions`],
            ]),
            checkpoint.value.leases?.length ? ledger(checkpoint.value.leases.map((lease) => ledgerRow({ ident: h('span', { class: 'id' }, lease.task), body: h('span', { class: 'card-owner nowrap' }, lease.owner) }))) : null,
            checkpoint.value.notes?.length ? h('ul', { class: 'stack-tight small' }, checkpoint.value.notes.map((note) => h('li', null, note))) : null)
            : h('div', { class: 'panel-body' }, unavailable(checkpoint, 'The checkpoint')),
        }))),
  ];
}
