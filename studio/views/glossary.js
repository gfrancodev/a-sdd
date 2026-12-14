// Glossary: every XML element with its meaning, attributes and the component that renders it.

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { href } from '../core/router.js';
import { number, sentence } from '../core/format.js';
import { registryEntries, FALLBACK } from '../core/renderer-registry.js';
import { pageHead, panel, field, search, select, table, kv, empty, unavailable } from '../components/ui.js';
import { exportActions } from './shared.js';

function detail(element, renderer) {
  return panel({
    title: `<${element.name}>`, id: 'glossary-detail',
    aside: h('span', { class: 'tag' }, element.category),
    body: h('div', { class: 'stack' },
      h('p', null, element.definition),
      element.semantics ? h('p', { class: 'prose small muted' }, element.semantics) : null,
      kv([
        ['Appears in', (element.context ?? []).join(', ')],
        ['Evaluation', element.evaluation],
        ['Enforcement', element.enforcement],
        ['Rendered by', renderer ? h('span', null, h('span', { class: 'code' }, renderer.component), renderer.view ? h('span', { class: 'muted' }, ` in ${sentence(renderer.view)}`) : null) : h('span', { class: 'code muted' }, FALLBACK)],
      ]),
      element.attributes?.length ? table({
        caption: `Attributes of ${element.name}`,
        rows: element.attributes,
        columns: [
          { label: 'Attribute', cell: (attribute) => h('span', { class: 'id' }, attribute.name) },
          { label: 'Type', cell: (attribute) => h('span', { class: 'code' }, attribute.type) },
          { label: 'Required', cell: (attribute) => (attribute.required ? 'Yes' : 'No') },
          { label: 'Meaning', wrap: true, cell: (attribute) => attribute.description },
        ],
      }) : h('p', { class: 'small muted' }, 'No attribute.')),
  });
}

export async function render(ctx) {
  const head = pageHead({ eyebrow: 'Platform', title: 'Glossary', lede: 'The vocabulary of every A-SDD document. Each element has one meaning for the agent and one way to be shown here.', actions: exportActions('Glossary') });
  const answer = await ctx.attempt(paths.glossary);
  if (!answer.ok) return [head, unavailable(answer, 'The glossary')];
  const elements = [...(answer.value.elements ?? [])].sort((left, right) => left.name.localeCompare(right.name));
  const renderers = new Map(registryEntries().map((entry) => [entry.element, entry]));
  const { q = '', category = '' } = ctx.params;
  const needle = q.toLowerCase();
  const categories = [...new Set(elements.map((element) => element.category))].sort();
  const visible = elements.filter((element) => (!category || element.category === category)
    && (!needle || element.name.includes(needle) || element.definition?.toLowerCase().includes(needle)));
  const chosen = elements.find((element) => element.name === ctx.params.element);
  return [
    head,
    h('div', { class: 'toolbar', role: 'search' },
      field('Search', search(q, (value) => ctx.update({ q: value || undefined }), 'Element or meaning'), true),
      field('Category', select([['', 'All categories'], ...categories.map((value) => [value, sentence(value)])], category, (value) => ctx.update({ category: value || undefined }))),
      h('p', { class: 'toolbar-count', role: 'status' }, `${number(visible.length)} of ${number(elements.length)} elements`)),
    h('div', { class: 'master-detail glossary-split' },
      panel({
        title: 'Elements', flush: true,
        body: visible.length ? h('ul', { class: 'ledger', data: { gutter: 'none' } }, visible.slice(0, 400).map((element) => h('li', null,
          h('div', { class: 'ledger-body' },
            h('a', { class: 'id link', href: href('glossary', { ...ctx.params, element: element.name }), 'aria-current': element.name === chosen?.name ? 'true' : null }, element.name),
            h('span', { class: 'muted small clamp-2' }, ` ${element.definition ?? ''}`)),
          renderers.has(element.name) ? h('span', { class: 'tag', title: 'has a component' }, renderers.get(element.name).component) : h('span')))) : empty('No element matches.'),
      }),
      chosen ? detail(chosen, renderers.get(chosen.name)) : panel({
        title: 'Concepts',
        body: (answer.value.concepts ?? []).length ? h('dl', { class: 'kv' }, answer.value.concepts.map((concept) => [h('dt', { class: 'id' }, concept.id), h('dd', null, concept.definition)])) : empty('Select an element.'),
      })),
  ];
}
