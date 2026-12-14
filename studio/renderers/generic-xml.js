// The fallback for elements without a component. Simple shapes read as a document (text as a
// paragraph, a list of leaves as rows); anything deeper becomes a collapsible tree, so a custom
// element of an organization is always visible and nothing is lost.

import { h } from '../core/dom.js';
import { elements } from '../core/xml-parser.js';
import { defineComponent } from '../core/renderer-registry.js';
import { isSecretAttribute, isSecretElement, REDACTED } from '../core/sanitizer.js';
import { section, prose, leafRows, allLeaves } from './common.js';

const TREE_OPEN_DEPTH = 1;
const TREE_LIMIT = 400;

function treeNode(element, depth, budget) {
  budget.count += 1;
  const label = [
    h('span', { class: 'tree-name' }, element.localName),
    [...element.attributes].filter((attribute) => !attribute.name.startsWith('xmlns')).map((attribute) => [' ',
      h('span', { class: 'tree-attr' }, `${attribute.name}="${isSecretAttribute(element.localName, attribute.name) ? REDACTED : attribute.value}"`)]),
  ];
  const children = elements(element);
  const text = [...element.childNodes].filter((node) => node.nodeType === Node.TEXT_NODE || node.nodeType === Node.CDATA_SECTION_NODE)
    .map((node) => node.nodeValue).join(' ').replace(/\s+/g, ' ').trim();
  const shownText = isSecretElement(element.localName) && text ? REDACTED : text;
  if (!children.length) {
    return h('div', { class: 'tree-leaf' }, label, shownText ? [' ', h('span', { class: 'tree-text' }, shownText)] : null);
  }
  if (budget.count > TREE_LIMIT) return h('div', { class: 'tree-leaf muted' }, label, ` ${children.length} more elements, see the source`);
  return h('details', { open: depth < TREE_OPEN_DEPTH },
    h('summary', null, label, h('span', { class: 'muted' }, ` ${children.length}`)),
    shownText ? h('div', { class: 'tree-leaf' }, h('span', { class: 'tree-text' }, shownText)) : null,
    children.map((child) => treeNode(child, depth + 1, budget)));
}

/** A plain tree of any element. Also used by the Tree tab of the document viewer. */
export function xmlTree(element) {
  return h('div', { class: 'tree' }, treeNode(element, 0, { count: 0 }));
}

function deep(element) {
  return elements(element).some((child) => elements(child).some((grandchild) => grandchild.children.length > 0));
}

export function genericElement(element, rc) {
  const children = elements(element);
  if (!children.length) return section(element, rc, { body: prose(rc, element) });
  if (allLeaves(element)) return section(element, rc, { body: leafRows(element, rc) });
  if (!deep(element)) return section(element, rc, { body: h('div', { class: 'stack' }, rc.children(element)) });
  return section(element, rc, { body: xmlTree(element) });
}

defineComponent('generic-xml-tree', genericElement);
