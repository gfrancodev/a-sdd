// Records and registries that the artifacts registry names: a project, a baseline, a checkpoint,
// a skill or a questionnaire reads as a document with its facts; a registry or a capability list
// reads as rows; a traceability matrix reads as a table of its links. Anything these shapes do
// not cover is rendered by its own component or by the generic tree, so nothing is lost.

import { h } from '../core/dom.js';
import { sentence } from '../core/format.js';
import { elements } from '../core/xml-parser.js';
import { defineComponent } from '../core/renderer-registry.js';
import { table } from '../components/ui.js';
import { section, documentHead, attributes, prose } from './common.js';

const NAMES = ['name', 'title', 'label'];
const FACT_LENGTH = 120;
const MATRIX_COLUMNS = 8;

function isFact(child, siblings) {
  if (child.children.length || child.attributes.length) return false;
  if (siblings.filter((other) => other.localName === child.localName).length > 1) return false;
  return child.textContent.trim().length <= FACT_LENGTH;
}

function titleOf(element, rc) {
  const attribute = NAMES.find((name) => element.getAttribute(name));
  if (attribute) return rc.attr(element, attribute);
  const named = elements(element).find((child) => NAMES.includes(child.localName) && !child.children.length);
  if (named) return rc.text(named);
  return element.getAttribute('id') ? rc.attr(element, 'id') : sentence(element.localName);
}

/** A record: its short leaves become facts under the title, the rest renders below. */
function recordDocument(element, rc) {
  const children = elements(element);
  const facts = children.filter((child) => isFact(child, children) && !NAMES.includes(child.localName));
  const factNames = facts.map((child) => child.localName);
  const rest = children.filter((child) => !factNames.includes(child.localName) && !NAMES.includes(child.localName));
  const text = children.length ? '' : rc.text(element);
  return h('article', { class: 'doc' },
    documentHead(element, rc, titleOf(element, rc), facts.map((child) => [sentence(child.localName), rc.text(child)])),
    attributes(element, rc, ['status', ...NAMES]).length ? h('div', { class: 'cluster' }, attributes(element, rc, ['status', ...NAMES])) : null,
    text ? h('p', { class: 'prose' }, text) : null,
    rest.map((child) => rc.render(child)));
}

function rowText(item, rc) {
  const description = elements(item).find((child) => ['description', 'summary', 'purpose'].includes(child.localName));
  if (description) return rc.text(description);
  return item.children.length ? '' : rc.text(item);
}

/** A registry or a list of capabilities: one row per entry with its identifier and description. */
function registryList(element, rc) {
  const items = elements(element);
  return section(element, rc, {
    title: titleOf(element, rc),
    aside: h('span', { class: 'muted small' }, `${items.length} ${items.length === 1 ? 'entry' : 'entries'}`),
    body: h('ul', { class: 'ledger doc-list' }, items.map((item) => {
      const identifier = item.getAttribute('id') || item.getAttribute('name') || item.getAttribute('ref') || '';
      const text = rowText(item, rc);
      const tags = attributes(item, rc, ['name', 'ref', 'path']);
      return h('li', { id: identifier ? `doc-${identifier}` : null },
        h('span', { class: 'id' }, identifier || sentence(item.localName)),
        h('div', { class: 'ledger-body' }, text || h('span', { class: 'muted' }, sentence(item.localName))),
        tags.length ? h('div', { class: 'cluster' }, tags) : h('span'));
    })),
  });
}

/** A traceability matrix: a table of its links, one column per attribute they carry. */
function traceabilityMatrix(element, rc) {
  const links = elements(element).filter((child) => child.attributes.length);
  const columns = [...new Set(links.flatMap((link) => [...link.attributes].map((attribute) => attribute.name)))]
    .filter((name) => !name.startsWith('xmlns')).slice(0, MATRIX_COLUMNS);
  if (!links.length) return section(element, rc, { body: [prose(rc, element), rc.children(element)] });
  return section(element, rc, {
    title: 'Traceability',
    aside: h('span', { class: 'muted small' }, `${links.length} links`),
    body: table({
      caption: 'Traceability links',
      columns: [
        ...columns.map((name) => ({ label: sentence(name), nowrap: true, cell: (link) => link.getAttribute(name) ? h('span', { class: 'code' }, rc.attr(link, name)) : h('span', { class: 'muted' }, 'none') })),
        { label: 'Note', wrap: true, cell: (link) => rc.text(link) },
      ],
      rows: links,
    }),
  });
}

for (const name of ['project-record', 'baseline-record', 'checkpoint-record', 'skill-document', 'questionnaire-document']) defineComponent(name, recordDocument);
for (const name of ['registry-list', 'capability-list']) defineComponent(name, registryList);
defineComponent('traceability-matrix', traceabilityMatrix);
