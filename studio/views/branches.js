// Branches: the branch of each demand, its sync with the upstream, and the Git policies that
// bound what the agent may do with them.

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { shortHash, plural } from '../core/format.js';
import { pageHead, panel, table, kv, status, idLink, unavailable, notice } from '../components/ui.js';
import { policyTable } from '../components/governance-editor.js';
import { workspace, branchesOf } from './workspace.js';
import { exportActions } from './shared.js';

export async function render(ctx) {
  const head = pageHead({ eyebrow: 'Delivery', title: 'Branches', lede: 'One branch per demand, named by the governance pattern. Push and merge belong to whoever governance says.', actions: exportActions('Branches') });
  const [answer, governance] = await Promise.all([workspace(ctx), ctx.attempt(paths.governance)]);
  if (!answer.ok) return [head, unavailable(answer, 'The workspace')];
  const space = answer.value;
  if (space.repository === false) return [head, notice({ title: 'This project is not a Git repository.', body: 'Branches appear once the project is under Git.' })];
  const branches = branchesOf(space);
  const gitPolicies = governance.ok ? (governance.value.policies ?? []).filter((policy) => policy.id?.startsWith('git.')) : [];
  const changed = space.changed ?? [];
  return [
    head,
    h('div', { class: 'split' },
      panel({
        title: 'Branches', aside: plural(branches.length, 'branch', 'branches'), flush: true,
        body: table({
          caption: 'Local branches with their worktree, demand and upstream',
          rows: branches,
          rowKey: (branch) => branch.name,
          columns: [
            { label: 'Branch', cell: (branch) => h('span', { class: 'code' }, branch.name, branch.current ? h('span', { class: 'label' }, ' current') : null) },
            { label: 'Demand', cell: (branch) => (branch.demand ? idLink('delivery', { demand: branch.demand }, branch.demand) : h('span', { class: 'muted' }, 'None')) },
            { label: 'Head', cell: (branch) => h('span', { class: 'code nowrap' }, shortHash(branch.head)) },
            { label: 'Upstream', cell: upstreamCell },
          ],
        }),
      }),
      panel({
        title: 'Repository',
        body: kv([
          ['Root', h('span', { class: 'code' }, space.root)],
          ['Current', h('span', { class: 'code' }, `${space.branch || 'detached'} at ${shortHash(space.head)}`)],
          ['Upstream', space.upstream ? h('span', { class: 'code' }, `${space.upstream}, ${space.ahead} ahead, ${space.behind} behind`) : 'Not published'],
          ['Remote', space.remote || 'None configured'],
          ['Working tree', space.dirty ? status('dirty', { label: `Dirty, ${plural(changed.length, 'file')}` }) : status('clean')],
        ]),
      })),
    changed.length ? panel({ title: 'Uncommitted changes', aside: plural(changed.length, 'file'), body: h('ul', { class: 'stack-tight small' }, changed.slice(0, 50).map((item) => h('li', { class: 'code' }, typeof item === 'string' ? item : `${item.status ?? ''} ${item.path ?? ''}`.trim()))) }) : null,
    panel({
      title: 'Git policies', flush: true,
      body: governance.ok
        ? policyTable(gitPolicies, { caption: 'Governance values that bound what the agent may do with branches' })
        : h('div', { class: 'panel-body' }, unavailable(governance, 'Governance')),
    }),
  ];
}

function upstreamCell(branch) {
  // A runtime that lists every branch gives each one its distance; an older one, the current only.
  if (!branch.current && branch.ahead === undefined) return h('span', { class: 'muted' }, 'Reported for the current branch only');
  if (!branch.upstream) return status('unpublished', { tone: 'neutral', label: 'Not published' });
  return h('span', { class: 'code' }, `${branch.upstream} +${branch.ahead} -${branch.behind}`);
}
