// Projects: one server serves one project. This view says which one and how to open another.

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { sentence } from '../core/format.js';
import { pageHead, panel, kv, status, table, idLink, notice } from '../components/ui.js';
import { codeBlock } from '../components/code.js';

export async function render(ctx) {
  const [current, list] = await Promise.all([ctx.load(paths.status), ctx.load(paths.demands)]);
  const info = current.project ?? {};
  return [
    pageHead({ eyebrow: 'Projects', title: 'Projects', lede: 'Each Studio serves the project it was started in, so projects never see each other.' }),
    h('div', { class: 'split' },
      panel({
        title: info.name ?? 'This project',
        aside: status(info.state ?? 'unknown'),
        body: kv([
          ['Root', h('span', { class: 'code' }, current.project_root)],
          ['Initialized', current.initialized ? 'Yes' : 'No'],
          ['Repository', current.git_repository ? `Git, branch ${current.branch}, ${current.tree_state} tree` : 'Not a Git repository'],
          ['Profile', info.profile],
          ['Protocol', info.protocol],
          ['Governance', h('span', { class: 'cluster' }, status(info.governance_drifted ? 'drifted' : info.governance_valid ? 'valid' : 'invalid'), h('span', { class: 'code' }, info.governance_hash ?? ''))],
          ['Active demand', current.active_demand ? idLink('tasks', { demand: current.active_demand.id }, current.active_demand.id) : 'None'],
          ['Next', current.next ?? ''],
        ]),
      }),
      notice({
        title: 'Open another project',
        body: h('div', { class: 'stack-tight' },
          h('p', null, 'Run the Studio from the root of that project. It starts its own server on a free port:'),
          codeBlock('cd /path/to/other-project\nasdd studio --port 0', { language: 'shell', label: 'Commands', fold: false })),
      })),
    panel({
      title: 'Demands of this project', flush: true,
      body: table({
        caption: 'Demands with their classification',
        rows: list.demands ?? [],
        columns: [
          { label: 'Demand', cell: (demand) => idLink('overview', { demand: demand.id }, demand.id) },
          { label: 'Title', wrap: true, cell: (demand) => demand.title },
          { label: 'State', cell: (demand) => status(demand.state) },
          { label: 'Type', cell: (demand) => sentence(demand.type) },
          { label: 'Workflow', cell: (demand) => sentence(demand.workflow) },
          { label: 'Complexity', cell: (demand) => demand.complexity },
          { label: 'Risk', cell: (demand) => sentence(demand.risk) },
        ],
      }),
    }),
  ];
}
