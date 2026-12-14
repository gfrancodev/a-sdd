// Tasks: the live state of every task, who holds it, what it waits for. Board or dependency
// graph, and the detail of one task with its lease, scope, specification and evidence.

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { href } from '../core/router.js';
import { clock, number, sentence } from '../core/format.js';
import { pageHead, panel, facts, gauge, tabs, tabPanel, kv, status, empty, unavailable, idLink, ledger, ledgerRow } from '../components/ui.js';
import { kanban } from '../components/kanban.js';
import { taskGraph } from '../components/task-graph.js';
import { demandScope, demandDocuments, exportActions } from './shared.js';

function detail(task, { demand, tasks, lease, docs, evidence }) {
  const spec = docs.find((item) => item.task === task.id && item.root === 'specification');
  const verification = docs.find((item) => item.task === task.id && item.root === 'verification');
  const dependents = tasks.filter((other) => (other.dependencies ?? []).includes(task.id));
  const records = evidence.filter((record) => record.task === task.id || record.subject === task.id);
  return panel({
    title: `${task.id} ${task.title}`, id: 'task-detail', level: 'h2',
    aside: status(task.state),
    body: h('div', { class: 'stack' },
      kv([
        ['Held by', lease ? h('span', null, h('span', { class: 'card-owner' }, lease.owner), h('span', { class: 'muted' }, ` lease until ${clock(lease.expires_at)} UTC`)) : 'Nobody'],
        ['Priority', sentence(task.priority)],
        ['Required', task.required === false ? 'No' : 'Yes'],
        ['Milestone', task.milestone],
        ['Depends on', task.dependencies?.length ? h('span', { class: 'refs' }, task.dependencies.map((dep) => idLink('tasks', { demand, task: dep }, dep))) : 'Nothing'],
        ['Unblocks', dependents.length ? h('span', { class: 'refs' }, dependents.map((other) => idLink('tasks', { demand, task: other.id }, other.id))) : 'Nothing'],
        ['Write scope', (lease?.write_scope ?? task.write_scope ?? []).length ? h('span', { class: 'refs' }, (lease?.write_scope ?? task.write_scope).map((path) => h('span', null, path))) : 'Not declared'],
        ['Specification', spec ? h('a', { class: 'link', href: href('specifications', { demand, doc: spec.path }) }, spec.path) : 'Not written'],
        ['Verification', verification ? h('a', { class: 'link', href: href('specifications', { demand, doc: verification.path }) }, verification.path) : 'Not verified yet'],
      ]),
      records.length ? h('div', { class: 'stack-tight' }, h('h3', { class: 'label' }, `Evidence of this task (${records.length})`),
        ledger(records.slice(0, 8).map((record) => ledgerRow({
          ident: idLink('evidence', { demand, id: record.id }, record.id), body: record.summary, end: status(record.status),
          tone: record.status === 'failed' ? 'negative' : null,
        })))) : null),
  });
}

export async function render(ctx) {
  const scope = await demandScope(ctx);
  const head = pageHead({ eyebrow: 'Demand', title: 'Tasks', lede: 'Every task with its state and its holder. The runtime moves a task only with evidence; nothing here can move it.', actions: exportActions('Tasks') });
  if (!scope.demand) return [head, scope.context];
  const demand = scope.demand.id;
  const [answer, evidence, docs] = await Promise.all([ctx.attempt(paths.tasks(demand)), ctx.attempt(paths.evidence(demand)), demandDocuments(ctx, demand)]);
  if (!answer.ok) return [head, scope.context, unavailable(answer, 'The task list')];
  const leases = new Map((scope.view?.leases ?? []).map((lease) => [lease.task, lease]));
  const tasks = (answer.value.tasks ?? []).map((task) => ({ ...task, owner: leases.get(task.id)?.owner }));
  const count = (states) => tasks.filter((task) => states.includes(task.state)).length;
  // The constellation is the first layout; the board stays one arrow key away.
  const mode = ctx.params.tab === 'board' ? 'board' : 'graph';
  const selected = tasks.find((task) => task.id === ctx.params.task);
  const done = count(['verified', 'completed', 'skipped']);
  const body = !tasks.length
    ? empty('No task yet.', `${demand} is in ${scope.demand.state}. Tasks appear when the plan is written.`, { label: 'Read the planning of the demand', view: 'planning', params: { demand } })
    : mode === 'graph'
      ? taskGraph(tasks, { selected: selected?.id, onSelect: (id) => ctx.update({ task: id }) })
      : kanban(tasks, { demand, selected: selected?.id });
  return [
    head,
    scope.context,
    h('div', { class: 'instrument-row' },
      tasks.length ? gauge({ value: done, max: tasks.length, label: `${number(done)} of ${number(tasks.length)} verified or done`, note: demand }) : null,
      facts([
      { label: 'Tasks', value: number(tasks.length), note: `${number(answer.value.open_tasks ?? 0)} open` },
      { label: 'In progress', value: number(count(['specifying', 'specified', 'implementing', 'verifying'])), note: `${leases.size} leases held`, tone: count(['specifying', 'specified', 'implementing', 'verifying']) ? 'active' : null },
      { label: 'Ready to start', value: number((answer.value.workable_tasks ?? []).length) },
      { label: 'Rework or blocked', value: number(count(['rework-required', 'failed', 'blocked'])), tone: count(['rework-required', 'failed', 'blocked']) ? 'attention' : null },
      { label: 'Verified or done', value: number(done), tone: 'positive' },
      ])),
    selected ? detail(selected, { demand, tasks, lease: leases.get(selected.id), docs: docs.documents, evidence: evidence.ok ? evidence.value.evidence ?? [] : [] }) : null,
    h('div', { class: 'stack-tight' },
      tabs({ label: 'Task layout', selected: mode, items: [{ id: 'graph', label: 'Constellation' }, { id: 'board', label: 'Board' }], onSelect: (value) => ctx.update({ tab: value }) }),
      tabPanel(mode, body)),
  ];
}
