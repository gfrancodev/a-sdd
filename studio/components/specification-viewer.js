// One XML document, three ways: rendered by the registry, as a plain element tree, and as the
// source the runtime served. The chosen way lives in the address (param "as").

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { update } from '../core/router.js';
import { renderDocument, parseXml } from '../core/renderer.js';
import { XmlError } from '../core/xml-parser.js';
import { xmlTree } from '../renderers/generic-xml.js';
import { documentSource, redactedDocument } from './xml-viewer.js';
import { tabs, tabPanel, errorNotice, button } from './ui.js';
import { exportMarkdown } from '../exports/markdown.js';
import { printView } from '../exports/print.js';

const MODES = [
  { id: 'rendered', label: 'Rendered' },
  { id: 'tree', label: 'Tree' },
  { id: 'source', label: 'Source' },
];

/** The document in one mode. A parse failure shows the rendered error in every mode. */
function bodyOf(mode, text, options) {
  if (mode === 'rendered') return renderDocument(text, options);
  try {
    const document = parseXml(text);
    return mode === 'tree' ? xmlTree(document.documentElement) : documentSource(redactedDocument(document), { language: 'xml' });
  } catch (error) {
    if (!(error instanceof XmlError)) throw error;
    return renderDocument(text, options);
  }
}

/** ctx: render context of the view. listing: documents of the scope. */
export async function specificationViewer(ctx, { scope, path, listing }) {
  const answer = await ctx.attempt(paths.document(scope, path), 'text');
  if (!answer.ok) return errorNotice(answer.error);
  const text = answer.value;
  const mode = MODES.some((item) => item.id === ctx.params.as) ? ctx.params.as : 'rendered';
  const body = bodyOf(mode, text, { scope, path, documents: listing });
  const name = path.split('/').pop();
  return h('div', { class: 'stack viewer' },
    h('div', { class: 'viewer-bar' },
      tabs({ items: MODES, selected: mode, label: `View of ${name}`, onSelect: (value) => update({ as: value === 'rendered' ? undefined : value }) }),
      h('div', { class: 'cluster viewer-actions' },
        h('span', { class: 'code small muted' }, `${scope}/${path}`),
        button('Markdown', () => exportMarkdown(text, name), { data: { kind: 'quiet' }, 'aria-label': `Download ${name} as Markdown` }),
        button('Print', printView, { icon: 'print', data: { kind: 'quiet' } }))),
    tabPanel(mode, body));
}
