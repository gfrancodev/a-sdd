// One decision or one question: what is asked, the options with their benefits and trade-offs,
// the recommendation, what was chosen and by whom. When the page may write and the item is
// open, the options become a form that goes through the same use case as the command line.

import { h, uid } from '../core/dom.js';
import { sentence } from '../core/format.js';
import { isOpen } from '../core/status.js';
import { status, tag, notice, errorNotice } from './ui.js';

function tradeoff(benefits, tradeOffs) {
  if (!benefits?.length && !tradeOffs?.length) return null;
  return h('dl', { class: 'tradeoff' },
    h('div', null, h('dt', null, 'Benefits'), (benefits ?? []).map((item) => h('dd', null, item))),
    h('div', null, h('dt', null, 'Trade-offs'), (tradeOffs ?? []).map((item) => h('dd', null, item))));
}

/**
 * options: [{ key, value, name, benefits, trade_offs }]. selected and recommended are keys.
 * name is the radio group name when the list is a form.
 */
export function optionList(options, { selected, recommended, provisional, group }) {
  const list = h(group ? 'div' : 'ul', { class: 'options' }, options.map((option) => {
    const isSelected = option.key === selected;
    const flags = [
      isSelected ? h('span', { class: 'option-flag' }, provisional ? 'Selected, provisional' : 'Selected') : null,
      !isSelected && option.key === recommended ? h('span', { class: 'option-flag' }, 'Recommended') : null,
    ];
    const content = h('div', { class: 'stack-tight' },
      h('span', null, h('span', { class: 'option-name' }, option.name), flags),
      tradeoff(option.benefits, option.trade_offs));
    if (!group) {
      return h('li', { class: 'option', data: { selected: isSelected, recommended: option.key === recommended && !selected } },
        h('span', { class: 'option-key' }, option.key), content);
    }
    const inputId = uid('option');
    return h('label', { class: 'option', for: inputId, data: { recommended: option.key === recommended } },
      h('input', { type: 'radio', name: group, id: inputId, value: option.value ?? option.key, checked: option.key === recommended, required: true }),
      content);
  }));
  return list;
}

/**
 * A guarded write form. submit(choice, rationale) returns a promise; the form reports its
 * outcome in a live region and never changes the screen by itself: the caller refetches.
 */
export function answerForm({ options, recommended, label, submitLabel, submit, extra }) {
  const group = uid('choice');
  const rationale = h('textarea', { class: 'textarea', id: uid('rationale'), maxlength: '2000', rows: '2' });
  const outcome = h('div', { role: 'status', 'aria-live': 'polite' });
  const send = h('button', { class: 'button', type: 'submit', data: { kind: 'primary' } }, submitLabel);
  const form = h('form', { class: 'stack-tight', novalidate: false },
    h('fieldset', { class: 'stack-tight' },
      h('legend', { class: 'field-label' }, label),
      optionList(options, { recommended, group })),
    h('div', { class: 'form-row' },
      h('div', { class: 'field' }, h('label', { class: 'field-label', for: rationale.id }, 'Rationale (recorded with the answer)'), rationale),
      h('div', { class: 'cluster' }, send, extra ?? null)),
    outcome);
  form.addEventListener('submit', async (event) => {
    event.preventDefault();
    const choice = form.querySelector(`input[name="${group}"]:checked`)?.value;
    if (!choice) {
      outcome.replaceChildren(notice({ tone: 'attention', title: 'Choose one option first.' }));
      return;
    }
    send.disabled = true;
    outcome.replaceChildren(h('p', { class: 'small muted' }, 'Recording.'));
    try {
      await submit(choice, rationale.value.trim());
      outcome.replaceChildren(notice({ tone: 'positive', title: 'Recorded by the runtime.' }));
    } catch (error) {
      outcome.replaceChildren(errorNotice(error));
      send.disabled = false;
    }
  });
  return form;
}

/**
 * decision: the shape of GET /demands/{d}/decisions items. resolve(option, rationale), when
 * given and the decision is open, turns the alternatives into a form.
 */
export function decisionCard(decision, { source, resolve, refusal, level = 'h2' } = {}) {
  const open = isOpen(decision);
  const options = (decision.alternatives ?? []).map((alternative) => ({
    key: alternative.id, value: alternative.id, name: alternative.name, benefits: alternative.benefits, trade_offs: alternative.trade_offs,
  }));
  const affects = [...(decision.affects?.tasks ?? []), ...(decision.affects?.policies ?? [])];
  return h('article', { class: 'decision', data: { open }, id: `decision-${decision.id}` },
    h('header', { class: 'decision-head' },
      h('div', { class: 'cluster small' },
        h('span', { class: 'id' }, decision.id),
        decision.domain ? h('span', { class: 'muted' }, sentence(decision.domain)) : null,
        status(decision.status),
        decision.severity ? tag(decision.severity, 'severity') : null,
        decision.authority ? h('span', { class: 'muted' }, `authority ${decision.authority}`) : null,
        source ? h('span', { class: 'push-end' }, source) : null),
      h(level, { class: 'decision-title' }, decision.title)),
    h('div', { class: 'decision-body' },
      decision.context ? h('p', { class: 'prose' }, decision.context) : null,
      open && resolve
        ? answerForm({ options, recommended: decision.selected, label: 'Alternatives', submitLabel: 'Record decision', submit: resolve })
        : optionList(options, { selected: open ? null : decision.selected, recommended: open ? decision.selected : null, provisional: decision.provisional }),
      open && !resolve && refusal ? h('p', { class: 'small muted' }, refusal) : null,
      decision.justification ? h('div', { class: 'stack-tight' }, h('p', { class: 'label' }, open ? 'Agent proposal' : 'Justification'), h('p', { class: 'prose' }, decision.justification)) : null,
      decision.evidence?.length ? h('p', { class: 'small' }, h('span', { class: 'label' }, 'Evidence '), decision.evidence.join('; ')) : null,
      affects.length ? h('p', { class: 'refs' }, h('span', { class: 'label' }, 'Affects'), affects.map((item) => h('span', null, item))) : null));
}
