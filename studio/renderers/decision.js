// Decisions as records: the question, the alternatives side by side, what was selected, why,
// and by whose authority. The register lists open decisions first.

import { h } from '../core/dom.js';
import { childNamed, childText, childrenNamed, elements } from '../core/xml-parser.js';
import { defineComponent } from '../core/renderer-registry.js';
import { isOpen } from '../core/status.js';
import { section } from './common.js';
import { decisionCard } from '../components/decision-card.js';

/** Turn a decision element into the shape of the decisions endpoint, so one card renders both. */
export function decisionFromXml(element, rc) {
  return {
    id: rc.attr(element, 'id'),
    domain: rc.attr(element, 'domain'),
    severity: rc.attr(element, 'severity'),
    status: rc.attr(element, 'status'),
    authority: rc.attr(element, 'authority'),
    title: childText(element, 'title'),
    context: childText(element, 'context'),
    alternatives: childrenNamed(childNamed(element, 'alternatives'), 'alternative').map((alternative) => ({
      id: rc.attr(alternative, 'id'),
      name: childText(alternative, 'name'),
      benefits: childrenNamed(alternative, 'benefit').map((item) => rc.text(item)),
      trade_offs: childrenNamed(alternative, 'trade-off').map((item) => rc.text(item)),
    })),
    selected: rc.attr(childNamed(element, 'selected'), 'ref'),
    provisional: element.getAttribute('provisional') === 'true',
    justification: childText(element, 'justification'),
    evidence: childrenNamed(element, 'evidence').map((item) => rc.text(item)),
  };
}

function decision(element, rc) {
  return decisionCard(decisionFromXml(element, rc), { source: rc.source(element), level: element.parentElement ? 'h3' : 'h2' });
}

function register(element, rc) {
  const decisions = childrenNamed(element, 'decision');
  const open = decisions.filter((item) => isOpen({ status: item.getAttribute('status') }));
  const ordered = [...open, ...decisions.filter((item) => !open.includes(item))];
  return section(element, rc, {
    title: `Decision register${element.getAttribute('demand') ? ` of ${element.getAttribute('demand')}` : ''}`,
    aside: h('span', { class: 'muted small' }, `${decisions.length - open.length} of ${decisions.length} resolved`),
    body: h('div', { class: 'stack' }, ordered.map((item) => rc.render(item)), rc.children(element, ['decision'])),
  });
}

function alternatives(element, rc) {
  const items = elements(element);
  const selected = element.parentElement ? rc.attr(childNamed(element.parentElement, 'selected'), 'ref') : '';
  return section(element, rc, {
    body: h('div', { class: 'table-wrap', role: 'region', tabindex: '0', 'aria-label': 'Alternatives' },
      h('table', { class: 'table' },
        h('caption', { class: 'sr-only' }, 'Alternatives compared'),
        h('thead', null, h('tr', null, ['Alternative', 'Benefit', 'Trade-off'].map((label) => h('th', { scope: 'col' }, label)))),
        h('tbody', null, items.map((item) => h('tr', { data: { tone: rc.attr(item, 'id') === selected ? 'positive' : null } },
          h('th', { scope: 'row' }, h('span', { class: 'id' }, rc.attr(item, 'id')), ' ', childText(item, 'name')),
          h('td', { class: 'wrap' }, childrenNamed(item, 'benefit').map((benefit) => h('p', null, rc.text(benefit)))),
          h('td', { class: 'wrap' }, childrenNamed(item, 'trade-off').map((tradeOff) => h('p', null, rc.text(tradeOff))))))))),
  });
}

defineComponent('decision-card', decision);
defineComponent('decision-register', register);
defineComponent('alternatives-comparison', alternatives);
