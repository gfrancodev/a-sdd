// A gate as the runtime evaluated it: passed or not, and each check with its message. A
// failing blocking gate is the loudest thing on the screen, by design.

import { h } from '../core/dom.js';
import { sentence } from '../core/format.js';
import { status, mark } from './ui.js';
import { toneOf } from '../core/status.js';

function gateTone(gate) {
  if (gate.passed) return 'positive';
  if (gate.status === 'failed') return gate.enforcement === 'blocking' ? 'negative' : 'attention';
  return 'neutral';
}

export function gateStatus(gate) {
  const tone = gateTone(gate);
  const failing = (gate.checks ?? []).filter((check) => check.status === 'failed').length;
  return h('section', { class: 'gate', data: { tone } },
    h('div', { class: 'gate-head' },
      h('h3', { class: 'gate-title' }, gate.title || gate.id),
      h('span', { class: 'id muted' }, gate.id),
      h('span', { class: 'gate-meta cluster' },
        h('span', null, `${sentence(gate.enforcement ?? '')}, ${gate.scope ?? ''} scope`),
        status(gate.status || (gate.passed ? 'passed' : 'not-evaluated'), {
          tone, label: gate.passed ? 'Passed' : gate.status === 'failed' ? `Failed, ${failing} of ${gate.checks.length} checks` : 'Not evaluated',
        }))),
    gate.checks?.length ? h('ul', { class: 'checks' }, gate.checks.map((check) => h('li', { data: { status: check.status } },
      mark(toneOf(check.status)),
      h('div', null,
        h('span', null, check.description || check.id),
        h('span', { class: 'check-message' }, `${check.kind ?? 'check'} ${check.id}: ${check.message || sentence(check.status)}`))))) : null);
}
