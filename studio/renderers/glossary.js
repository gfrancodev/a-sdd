// Glossary documents: each element with its definition, semantics and attributes.

import { h } from '../core/dom.js';
import { href } from '../core/router.js';
import { childNamed, childText, childrenNamed } from '../core/xml-parser.js';
import { defineComponent } from '../core/renderer-registry.js';
import { section } from './common.js';

function term(element, rc) {
  const name = rc.attr(element, 'name');
  const attributes = childrenNamed(childNamed(element, 'attributes'), 'attribute');
  return h('li', { class: 'term' },
    h('div', { class: 'cluster' },
      h('a', { class: 'id link', href: href('glossary', { element: name }) }, `<${name}>`),
      h('span', { class: 'tag' }, rc.attr(element, 'category')),
      h('span', { class: 'muted small' }, `in ${rc.attr(element, 'context')}`),
      h('span', { class: 'push-end' }, rc.source(element))),
    h('p', null, childText(element, 'definition')),
    childText(element, 'semantics') ? h('p', { class: 'prose small muted' }, childText(element, 'semantics')) : null,
    attributes.length ? h('p', { class: 'refs' }, attributes.map((attribute) => h('span', { title: rc.text(attribute) },
      `${rc.attr(attribute, 'name')}${attribute.getAttribute('required') === 'true' ? '' : '?'}`))) : null);
}

function glossary(element, rc) {
  const terms = childrenNamed(element, 'element');
  return section(element, rc, {
    title: `Glossary ${rc.attr(element, 'id')}`,
    aside: h('span', { class: 'muted small' }, `${terms.length} elements`),
    body: h('ul', { class: 'term-list doc-list' }, terms.map((item) => term(item, rc)), rc.children(element, ['element'])),
  });
}

defineComponent('glossary-terms', glossary);
// The same component under the name the artifacts registry gives it.
defineComponent('glossary-document', glossary);
