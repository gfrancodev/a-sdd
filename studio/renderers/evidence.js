// Evidence register and verification records: what was run or attested, on which revision,
// and which criterion each record proves.

import { h } from '../core/dom.js';
import { href } from '../core/router.js';
import { shortHash, stamp } from '../core/format.js';
import { childText, childrenNamed } from '../core/xml-parser.js';
import { defineComponent } from '../core/renderer-registry.js';
import { status } from '../components/ui.js';
import { section } from './common.js';

function evidenceItem(element, rc) {
  const demand = element.ownerDocument.documentElement.getAttribute('demand');
  const identifier = rc.attr(element, 'id') || rc.attr(element, 'ref');
  if (!identifier) return h('p', { class: 'prose small' }, rc.text(element));
  if (element.getAttribute('ref') && !element.getAttribute('type')) {
    return h('a', { class: 'id link', href: href('evidence', { demand, id: identifier }) }, identifier);
  }
  const subject = [rc.attr(element, 'task'), rc.attr(element, 'subject')].filter(Boolean).join(' ');
  return h('li', { data: { tone: element.getAttribute('status') === 'failed' ? 'negative' : null } },
    h('a', { class: 'id link', href: href('evidence', { demand, id: identifier }) }, identifier),
    h('div', { class: 'ledger-body' },
      h('span', null, childText(element, 'summary') || rc.text(element)),
      h('span', { class: 'refs' }, ` ${rc.attr(element, 'type')}${subject ? `, ${subject}` : ''}, by ${rc.attr(element, 'authority') || 'runtime'}, ${stamp(rc.attr(element, 'started-at'))}, revision ${shortHash(rc.attr(element, 'revision'))}`)),
    status(rc.attr(element, 'status')));
}

function register(element, rc) {
  const items = childrenNamed(element, 'evidence');
  const failed = items.filter((item) => item.getAttribute('status') === 'failed').length;
  return section(element, rc, {
    title: `Evidence register${element.getAttribute('demand') ? ` of ${element.getAttribute('demand')}` : ''}`,
    aside: h('span', { class: 'muted small' }, `${items.length} records, ${failed} failed`),
    body: h('ul', { class: 'ledger doc-list' }, [...items].reverse().map((item) => rc.render(item))),
  });
}

function verification(element, rc) {
  const demand = element.getAttribute('demand');
  const criteria = childrenNamed(element, 'criterion');
  return section(element, rc, {
    title: `Verification${element.getAttribute('task') ? ` of ${element.getAttribute('task')}` : ''}`,
    skip: ['demand', 'task', 'revision'],
    aside: element.getAttribute('revision') ? h('span', { class: 'small muted' }, 'revision ', h('span', { class: 'code' }, shortHash(rc.attr(element, 'revision')))) : null,
    body: h('ul', { class: 'ledger doc-list' }, criteria.map((criterion) => h('li', { data: { tone: criterion.getAttribute('status') === 'failed' ? 'negative' : null } },
      h('span', { class: 'id' }, rc.attr(criterion, 'id')),
      h('div', { class: 'ledger-body' },
        h('span', null, childText(criterion, 'notes')),
        h('span', { class: 'refs' }, ` ${childText(criterion, 'method')}`,
          childrenNamed(criterion, 'evidence').map((ref) => [' ', h('a', { class: 'link', href: href('evidence', { demand, id: rc.attr(ref, 'ref') }) }, rc.attr(ref, 'ref'))]))),
      status(rc.attr(criterion, 'status'))))),
  });
}

defineComponent('evidence-report', evidenceItem);
defineComponent('evidence-register', register);
defineComponent('verification-record', verification);

