// Documents: every XML document the server lists, of the project or of the plugin, opened with
// the renderer of its root element. Unknown roots fall back to the generic tree.

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { href } from '../core/router.js';
import { number } from '../core/format.js';
import { pageHead, panel, field, search, tabs, tabPanel, empty, unavailable } from '../components/ui.js';
import { specificationViewer } from '../components/specification-viewer.js';

export async function render(ctx) {
  const scope = ctx.params.scope === 'plugin' ? 'plugin' : 'project';
  const head = pageHead({ eyebrow: 'Platform', title: 'Documents', lede: 'The XML sources behind every view, as the runtime serves them: redacted, bounded, and only the listed ones.' });
  const answer = await ctx.attempt(paths.documents(scope));
  const listing = answer.ok ? answer.value.documents ?? [] : [];
  const needle = (ctx.params.q ?? '').toLowerCase();
  const visible = listing.filter((item) => !needle || `${item.path} ${item.root} ${item.artifact ?? ''} ${item.title ?? ''}`.toLowerCase().includes(needle));
  const selected = listing.find((item) => item.path === ctx.params.path);
  const list = h('nav', { class: 'stack-tight doc-index', 'aria-label': `Documents of the ${scope}` },
    field('Filter', search(ctx.params.q, (value) => ctx.update({ q: value || undefined }), 'Path, root element or artifact')),
    h('p', { class: 'small muted', role: 'status' }, `${number(visible.length)} of ${number(listing.length)}`),
    h('ul', null, visible.map((item) => h('li', null, h('a', {
      class: 'nav-link', href: href('documents', { scope, path: item.path }), 'aria-current': item.path === selected?.path ? 'page' : null, title: item.title ? `${item.title}, ${item.path}` : item.path,
    }, h('span', { class: 'truncate code' }, item.path), h('span', { class: 'tag' }, item.artifact ?? item.root))))));
  return [
    head,
    h('div', { class: 'stack-tight' },
      tabs({ label: 'Scope', selected: scope, items: [{ id: 'project', label: 'Project' }, { id: 'plugin', label: 'Plugin' }], onSelect: (value) => ctx.navigate('documents', { scope: value }) }),
      tabPanel(scope, answer.ok
        ? h('div', { class: 'master-detail' }, list,
          selected ? await specificationViewer(ctx, { scope, path: selected.path, listing })
            : panel({ title: 'Open a document', body: empty(listing.length ? 'Choose a document from the list.' : 'No document is listed for this scope.') }))
        : unavailable(answer, 'The document listing'))),
  ];
}
