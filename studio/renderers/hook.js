// Hooks and the lifecycle: which event runs what, in which order, and whether it can block.

import { h } from '../core/dom.js';
import { childNamed, childText, elements } from '../core/xml-parser.js';
import { defineComponent } from '../core/renderer-registry.js';
import { status } from '../components/ui.js';
import { section } from './common.js';

function hook(element, rc) {
  const steps = childNamed(element, 'steps');
  const when = childNamed(element, 'when');
  const failure = childNamed(element, 'on-failure');
  return h('li', { class: 'hook', },
    h('div', { class: 'cluster' },
      h('span', { class: 'id' }, rc.attr(element, 'id')),
      h('span', { class: 'tag', title: 'event' }, rc.attr(element, 'event')),
      element.getAttribute('order') ? h('span', { class: 'muted small' }, `order ${rc.attr(element, 'order')}`) : null,
      element.getAttribute('blocking') === 'true' ? status('blocking', { tone: 'hold', label: 'Blocking' }) : status('advisory', { tone: 'neutral', label: 'Advisory' }),
      h('span', { class: 'push-end' }, rc.source(element))),
    childText(element, 'description') ? h('p', { class: 'prose small' }, childText(element, 'description')) : null,
    h('dl', { class: 'kv' },
      when ? [h('dt', null, 'When'), h('dd', { class: 'code' }, [...when.attributes].map((attribute) => `${attribute.name} ${rc.attr(when, attribute.name)}`).join(', '))] : null,
      steps ? [h('dt', null, 'Runs'), h('dd', null, h('span', { class: 'refs' }, elements(steps).map((step) => h('span', null, `${step.localName} ${rc.attr(step, 'capability') || rc.attr(step, 'ref') || rc.text(step)}`.trim()))))] : null,
      failure ? [h('dt', null, 'On failure'), h('dd', null, rc.attr(failure, 'action'))] : null));
}

function hookList(element, rc) {
  const hooks = elements(element).filter((child) => child.localName === 'hook');
  return section(element, rc, {
    title: 'Hooks',
    aside: h('span', { class: 'muted small' }, `${hooks.length} hooks`),
    body: h('ul', { class: 'hook-list' }, hooks.map((item) => rc.render(item))),
  });
}

function lifecycle(element, rc) {
  const events = elements(element).filter((child) => child.localName === 'event');
  return section(element, rc, {
    title: 'Lifecycle events',
    body: h('ul', { class: 'ledger doc-list', data: { gutter: 'wide' } }, events.map((event) => h('li', null,
      h('span', { class: 'id' }, rc.attr(event, 'id')),
      h('div', { class: 'ledger-body' }, rc.text(event)),
      h('div', { class: 'cluster' },
        h('span', { class: 'tag' }, rc.attr(event, 'scope')),
        event.getAttribute('blocking') === 'true' ? status('blocking', { tone: 'hold', label: 'Blocking' }) : null)))),
  });
}

defineComponent('lifecycle-step', hook);
defineComponent('hook-list', hookList);
// The same component under the name the artifacts registry gives it.
defineComponent('hook-registry', hookList);
defineComponent('lifecycle', lifecycle);
defineComponent('lifecycle-events', lifecycle);
