// Shared building blocks of the renderers: a titled section with its source, attribute tags,
// heading levels that follow the nesting of the document.

import { h } from '../core/dom.js';
import { sentence } from '../core/format.js';
import { elements } from '../core/xml-parser.js';
import { status, kv } from '../components/ui.js';

/** h2 for the root, h3 for its children, down to h6. */
export function headingLevel(element) {
  let depth = 0;
  for (let node = element.parentElement; node; node = node.parentElement) depth += 1;
  return `h${Math.min(6, depth + 2)}`;
}

const STATUS_ATTRIBUTES = new Set(['status', 'state']);
const QUIET_ATTRIBUTES = new Set(['id', 'version', 'xmlns', 'title']);

/** Attributes as tags, status as a status mark. Names in skip are left out. */
export function attributes(element, rc, skip = []) {
  const items = [];
  for (const attribute of [...element.attributes]) {
    if (QUIET_ATTRIBUTES.has(attribute.name) || skip.includes(attribute.name) || attribute.name.startsWith('xmlns')) continue;
    const value = rc.attr(element, attribute.name);
    items.push(STATUS_ATTRIBUTES.has(attribute.name) ? status(value) : h('span', { class: 'tag', title: attribute.name }, `${attribute.name} ${value}`));
  }
  return items;
}

/**
 * A titled section of a document: heading, identifier, attributes, the source toggle and the
 * body. title defaults to the element name in sentence case.
 */
export function section(element, rc, { title, body, skip = [], level, className = 'doc-section', aside } = {}) {
  const identifier = element.getAttribute('id');
  return h('section', { class: className },
    h('div', { class: 'doc-section-head' },
      h(level ?? headingLevel(element), { class: 'doc-h' }, title ?? sentence(element.localName)),
      identifier ? h('span', { class: 'id muted' }, identifier) : null,
      attributes(element, rc, skip),
      aside ?? null,
      rc.source(element)),
    body);
}

/** Prose paragraph of an element's text. */
export function prose(rc, element) {
  const text = rc.text(element);
  return text ? h('p', { class: 'prose' }, text) : null;
}

/** Leaf children as ruled rows: identifier, text, remaining attributes. */
export function leafRows(container, rc, { skip = [] } = {}) {
  const items = elements(container);
  const withIds = items.some((item) => item.getAttribute('id') || item.getAttribute('ref'));
  return h('ul', { class: 'ledger doc-list', data: { gutter: withIds ? null : 'none' } }, items.map((item) => {
    const ident = item.getAttribute('id') || item.getAttribute('ref');
    const tags = attributes(item, rc, ['ref', ...skip]);
    const text = rc.text(item);
    return h('li', { data: { tone: toneOfAttribute(item) } },
      withIds ? h('span', { class: 'id' }, ident ?? '') : null,
      h('div', { class: 'ledger-body' }, text || h('span', { class: 'muted' }, sentence(item.localName))),
      tags.length ? h('div', { class: 'cluster' }, tags) : h('span'));
  }));
}

function toneOfAttribute(item) {
  const severity = item.getAttribute('severity');
  if (severity === 'critical' || severity === 'high') return 'negative';
  return null;
}

export const allLeaves = (element) => elements(element).length > 0 && elements(element).every((child) => child.children.length === 0);

/** Head of a rendered document: identifier, status, version, source, title and facts. */
export function documentHead(element, rc, title, facts) {
  return h('header', { class: 'doc-head' },
    h('div', { class: 'cluster' },
      h('span', { class: 'id' }, element.getAttribute('id') ?? ''),
      element.getAttribute('status') ? status(rc.attr(element, 'status')) : null,
      element.getAttribute('version') ? h('span', { class: 'tag' }, `version ${rc.attr(element, 'version')}`) : null,
      h('span', { class: 'push-end' }, rc.source(element))),
    h('h2', { class: 'doc-title' }, title),
    facts ? kv(facts) : null);
}
