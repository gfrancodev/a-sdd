// Specifications: the master specification and the task specifications of a demand, rendered
// and as source. A list on the side, the document on the main column.

import { h } from '../core/dom.js';
import { href } from '../core/router.js';
import { pageHead, unavailable, empty, notice } from '../components/ui.js';
import { specificationViewer } from '../components/specification-viewer.js';
import { demandScope, demandDocuments, exportActions, kindOf } from './shared.js';

const ORDER = ['master-specification', 'task-specification', 'verification-record', 'decision-register', 'task-graph', 'demand-record', 'baseline', 'evidence-register'];
const LABEL = {
  'master-specification': 'Master specification', 'task-specification': 'Task specifications', 'verification-record': 'Verification records',
  'decision-register': 'Decisions', 'task-graph': 'Plan', 'demand-record': 'Demand', baseline: 'Baseline', 'evidence-register': 'Evidence',
};

export async function render(ctx) {
  const scope = await demandScope(ctx);
  const head = pageHead({ eyebrow: 'Demand', title: 'Specifications', lede: 'What the agent committed to build, and what each task must prove. Rendered from the XML the agent works with.', actions: exportActions('Specifications') });
  if (!scope.demand) return [head, scope.context];
  const docs = await demandDocuments(ctx, scope.demand.id);
  if (!docs.ok) return [head, scope.context, unavailable(docs, 'The document listing')];
  const groups = new Map();
  for (const item of docs.documents) {
    const kind = kindOf(item);
    if (!groups.has(kind)) groups.set(kind, []);
    groups.get(kind).push(item);
  }
  const kinds = [...groups.keys()].sort((left, right) => (ORDER.indexOf(left) + 99) % 99 - (ORDER.indexOf(right) + 99) % 99);
  const preferred = groups.get('master-specification')?.[0] ?? groups.get('task-specification')?.[0] ?? docs.documents[0];
  const selected = docs.documents.find((item) => item.path === ctx.params.doc) ?? preferred;
  const hasSpecs = groups.has('master-specification') || groups.has('task-specification');
  const list = h('nav', { class: 'doc-index', 'aria-label': 'Documents of the demand' }, kinds.map((kind) => h('div', { class: 'stack-tight' },
    h('h2', { class: 'nav-heading' }, LABEL[kind] ?? kind),
    h('ul', null, groups.get(kind).map((item) => h('li', null,
      h('a', {
        class: 'nav-link', href: href('specifications', { demand: scope.demand.id, doc: item.path }),
        'aria-current': item.path === selected?.path ? 'page' : null,
      }, h('span', { class: 'truncate' }, item.task ? `${item.task} ${kind === 'task-specification' ? '' : kind.split('-')[0]}`.trim() : (item.title ?? item.path)))))))));
  return [
    head,
    scope.context,
    hasSpecs ? null : notice({ tone: 'neutral', title: 'No specification yet.', body: `${scope.demand.id} is in ${scope.demand.state}. Specifications are written in the specification phase; the documents the demand has so far are listed.` }),
    docs.documents.length
      ? h('div', { class: 'master-detail' }, list, selected ? await specificationViewer(ctx, { scope: 'project', path: selected.path, listing: docs.listing }) : empty('Select a document.'))
      : empty('No document for this demand yet.', 'The specification is written during planning.', { label: 'Open the planning view', view: 'planning', params: { demand: scope.demand?.id } }),
  ];
}
