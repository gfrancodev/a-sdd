// Governance documents: the effective or layered policies grouped by domain, with value, status
// and origin, and the policy catalogs of the plugin with their defaults and options.

import { h } from '../core/dom.js';
import { childText, childrenNamed } from '../core/xml-parser.js';
import { defineComponent } from '../core/renderer-registry.js';
import { status } from '../components/ui.js';
import { section } from './common.js';

function policyRows(policies, rc) {
  return h('div', { class: 'table-wrap', role: 'region', tabindex: '0', 'aria-label': 'Policies' },
    h('table', { class: 'table' },
      h('caption', { class: 'sr-only' }, 'Policies with value, status and origin'),
      h('thead', null, h('tr', null, ['Policy', 'Value', 'Status', 'Origin'].map((label) => h('th', { scope: 'col' }, label)))),
      h('tbody', null, policies.map((policy) => rc.render(policy)))));
}

function policyRow(element, rc) {
  if (element.parentElement?.localName !== 'domain' && element.parentElement?.localName !== 'governance') {
    return section(element, rc, { body: h('p', { class: 'value' }, rc.attr(element, 'value')) });
  }
  return h('tr', null,
    h('th', { scope: 'row' }, h('span', { class: 'id' }, rc.attr(element, 'id'))),
    h('td', null, h('span', { class: 'value' }, rc.attr(element, 'value') || rc.text(element))),
    h('td', null, element.getAttribute('status') ? status(rc.attr(element, 'status')) : ''),
    h('td', null, h('span', { class: 'tag' }, rc.attr(element, 'origin') || rc.attr(element, 'layer') || 'unknown')));
}

function governance(element, rc) {
  const domains = childrenNamed(element, 'domain');
  const loose = childrenNamed(element, 'policy');
  const count = domains.reduce((sum, domain) => sum + childrenNamed(domain, 'policy').length, loose.length);
  if (element.localName === 'policy-catalog') return catalog(element, rc);
  return section(element, rc, {
    title: `Governance, ${element.getAttribute('layer') ?? 'layer'} layer`,
    skip: ['hash', 'compiled-at', 'layer'],
    aside: h('span', { class: 'muted small' }, `${count} policies`),
    body: h('div', { class: 'stack' },
      h('p', { class: 'small muted' }, element.getAttribute('hash') ? h('span', null, 'Hash ', h('span', { class: 'code' }, rc.attr(element, 'hash').slice(0, 16)), ', compiled ', rc.attr(element, 'compiled-at')) : null),
      loose.length ? policyRows(loose, rc) : null,
      domains.map((domain) => section(domain, rc, { title: domain.getAttribute('id'), body: policyRows(childrenNamed(domain, 'policy'), rc) })),
      rc.children(element, ['domain', 'policy'])),
  });
}

function catalog(element, rc) {
  const definitions = childrenNamed(element, 'policy-definition');
  return section(element, rc, {
    title: childText(element, 'title') || `Policy catalog ${rc.attr(element, 'domain')}`,
    body: h('div', { class: 'stack' },
      childText(element, 'description') ? h('p', { class: 'prose' }, childText(element, 'description')) : null,
      h('ul', { class: 'ledger doc-list', data: { gutter: 'wide' } }, definitions.map((definition) => h('li', null,
        h('span', { class: 'id' }, rc.attr(definition, 'id')),
        h('div', { class: 'ledger-body stack-tight' },
          h('p', null, childText(definition, 'description')),
          childrenNamed(definition, 'option').length ? h('ul', { class: 'small' }, childrenNamed(definition, 'option').map((option) =>
            h('li', null, h('span', { class: 'value' }, rc.attr(option, 'value')), h('span', { class: 'muted' }, ` ${rc.text(option)}`)))) : null),
        h('div', { class: 'stack-tight text-end' },
          h('span', { class: 'tag' }, rc.attr(definition, 'type')),
          definition.getAttribute('default') !== null ? h('span', { class: 'small muted' }, 'default ', h('span', { class: 'value' }, rc.attr(definition, 'default'))) : null))))),
  });
}

defineComponent('governance-policies', governance);
// The same component under the name the artifacts registry gives it.
defineComponent('governance-document', governance);
defineComponent('policy-row', policyRow);

