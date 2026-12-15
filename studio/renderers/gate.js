// Gate definitions: what each gate checks, how it is evaluated and whether it blocks.

import { h } from '../core/dom.js';
import { childNamed, childText, elements } from '../core/xml-parser.js';
import { defineComponent } from '../core/renderer-registry.js';
import { mark, status } from '../components/ui.js';
import { section } from './common.js';

function gate(element, rc) {
  const checks = elements(childNamed(element, 'checks'));
  return h('section', { class: 'gate' },
    h('div', { class: 'gate-head' },
      h('h3', { class: 'gate-title' }, childText(element, 'title') || rc.attr(element, 'id')),
      h('span', { class: 'id muted' }, rc.attr(element, 'id')),
      h('span', { class: 'gate-meta cluster' },
        h('span', null, `${rc.attr(element, 'scope')} scope, ${rc.attr(element, 'evaluation')}`),
        element.getAttribute('enforcement') === 'blocking' ? status('blocking', { tone: 'hold', label: 'Blocking' }) : status(rc.attr(element, 'enforcement'), { tone: 'neutral' }),
        rc.source(element))),
    childText(element, 'description') ? h('p', { class: 'prose small gate-description' }, childText(element, 'description')) : null,
    h('ul', { class: 'checks' }, checks.map((check) => h('li', null,
      mark('neutral'),
      h('div', null,
        h('span', null, rc.text(check)),
        h('span', { class: 'check-message' }, `${check.localName} ${rc.attr(check, 'id')}${check.getAttribute('probe') ? `, probe ${rc.attr(check, 'probe')}` : ''}${check.getAttribute('capability') ? `, capability ${rc.attr(check, 'capability')}` : ''}`))))));
}

function gateList(element, rc) {
  const gates = elements(element).filter((child) => child.localName === 'gate');
  return section(element, rc, {
    title: `Gates ${rc.attr(element, 'id')}`,
    aside: h('span', { class: 'muted small' }, `${gates.length} gates`),
    body: h('div', { class: 'doc-list' }, gates.map((item) => rc.render(item))),
  });
}

defineComponent('gate-status', gate);
defineComponent('gate-list', gateList);
// The same component under the name the artifacts registry gives it.
defineComponent('gate-set', gateList);
