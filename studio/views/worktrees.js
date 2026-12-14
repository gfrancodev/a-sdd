// Worktrees: where each agent works, on which branch, for which task, and whether it is clean.

import { h } from '../core/dom.js';
import { shortHash, plural } from '../core/format.js';
import { pageHead, panel, table, status, idLink, unavailable, notice } from '../components/ui.js';
import { workspace, branchLink } from './workspace.js';
import { exportActions } from './shared.js';

const FLAGS = [
  ['locked', 'Locked', 'hold'],
  ['stale', 'Stale', 'attention'],
  ['prunable', 'Prunable', 'attention'],
];

function treeState(row) {
  if (!row.dirty) return status('clean');
  return status('dirty', { label: `Dirty, ${plural(row.changed_files ?? 0, 'file')}` });
}

export async function render(ctx) {
  const head = pageHead({ eyebrow: 'Delivery', title: 'Worktrees', lede: 'Parallel tasks work in separate worktrees so their write scopes never meet. Each row says who works there and in what state.', actions: exportActions('Worktrees') });
  const answer = await workspace(ctx);
  if (!answer.ok) return [head, unavailable(answer, 'The workspace')];
  const space = answer.value;
  if (space.repository === false) return [head, notice({ title: 'This project is not a Git repository.', body: 'Worktrees and branches appear once the project is under Git.' })];
  const rows = space.worktrees ?? [];
  const missing = space.missing_resources ?? [];
  return [
    head,
    missing.length ? notice({ tone: 'attention', title: `${plural(missing.length, 'recorded resource')} no longer on disk.`, body: missing.map((item) => item.path ?? item.id ?? String(item)).join(', ') }) : null,
    panel({
      title: 'Worktrees', aside: plural(rows.length, 'worktree'), flush: true,
      body: table({
        caption: 'Worktrees of the repository',
        rows,
        rowKey: (row) => row.path,
        tone: (row) => (row.stale || row.prunable || (row.dirty && !row.main) ? 'attention' : null),
        columns: [
          { label: 'Path', wrap: true, cell: (row) => h('span', { class: 'code' }, row.path, row.main ? h('span', { class: 'label' }, ' main') : null) },
          { label: 'Branch', cell: (row) => h('span', { class: 'code' }, row.branch || 'detached') },
          { label: 'Head', cell: (row) => h('span', { class: 'code nowrap' }, shortHash(row.head)) },
          { label: 'Demand and task', cell: (row) => demandCell(row) },
          { label: 'Held by', cell: (row) => (row.owner ? h('span', { class: 'card-owner nowrap' }, row.owner) : h('span', { class: 'muted' }, 'Nobody')) },
          { label: 'Tree', cell: treeState },
          { label: 'Flags', cell: (row) => flags(row) },
        ],
      }),
    }),
    h('p', { class: 'small muted' }, 'Demand and task are read from the branch name, by the branch naming policy. A worktree the runtime did not create is marked not registered.'),
  ];
}

function demandCell(row) {
  const link = branchLink(row.branch);
  if (link.demand) return idLink('tasks', { demand: link.demand, task: link.task ?? undefined }, [link.demand, link.task].filter(Boolean).join(' '));
  return h('span', { class: 'muted' }, row.main ? 'Main worktree' : 'None');
}

function flags(row) {
  const set = FLAGS.filter(([key]) => row[key]).map(([, label, tone]) => status(label.toLowerCase(), { tone, label }));
  if (!row.registered) set.push(h('span', { class: 'muted' }, 'Not registered'));
  return set.length ? h('span', { class: 'cluster' }, set) : h('span', { class: 'muted' }, 'None');
}
