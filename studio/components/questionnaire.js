// A governance question: what the agent asks, why it is in its group, the options, the
// recommendation, the value the policy holds now and what each answer changes. An open question
// takes an answer or a delegation when the page may write.

import { h } from '../core/dom.js';
import { sentence } from '../core/format.js';
import { status, tag, button, errorNotice, notice } from './ui.js';
import { optionList, answerForm } from './decision-card.js';

// The groups of GET /governance/questions (asdd governance questions --all), in reading order.
export const QUESTION_GROUPS = [
  { key: 'ask', state: 'ask', title: 'Ask now', open: true },
  { key: 'later', state: 'ask', title: 'Next batches', open: true },
  { key: 'waiting', state: 'wait', title: 'Waiting', open: false },
  { key: 'deferred', state: 'defer', title: 'Deferred', open: false },
  { key: 'delegated_by_threshold', state: 'delegate', title: 'Below the threshold', open: false },
  { key: 'others', state: 'skip', title: 'Answered or not applicable', open: false },
];

const STATE = {
  ask: { tone: 'attention', label: 'Asks the owner' },
  wait: { tone: 'neutral', label: 'Waits on another answer' },
  defer: { tone: 'neutral', label: 'Deferred' },
  delegate: { tone: 'active', label: 'Agent applies the recommendation' },
  skip: { tone: 'positive', label: 'Answered' },
  'not-applicable': { tone: 'neutral', label: 'Not applicable' },
};

/** Every question of the batch, each with the group it came from, open questions first. */
export function questionsOf(batch) {
  return QUESTION_GROUPS.flatMap((group) => (batch?.[group.key] ?? []).map((question) => ({ ...question, group: group.key, open: group.open })));
}

/** question: item of a group of GET /governance/questions. answer(value, rationale), delegate() are writes. */
export function questionCard(question, { answer, delegate, refusal } = {}) {
  const open = question.open;
  const options = (question.options ?? []).map((option) => ({ key: option.id, value: option.value, name: option.label, benefits: option.benefits, trade_offs: option.trade_offs }));
  const recommended = question.recommendation?.option;
  const chosen = question.options?.find((option) => option.value === question.current_value)?.id;
  const state = STATE[question.state] ?? { tone: 'neutral', label: sentence(question.state) };
  const delegateOutcome = h('span', { role: 'status', 'aria-live': 'polite' });
  const delegateButton = delegate ? button('Let the agent decide', async (event) => {
    event.currentTarget.disabled = true;
    try {
      await delegate();
      delegateOutcome.replaceChildren(notice({ tone: 'positive', title: 'Delegated to the agent.' }));
    } catch (error) {
      delegateOutcome.replaceChildren(errorNotice(error));
    }
  }, { data: { kind: 'quiet' } }) : null;
  return h('article', { class: 'decision', data: { open }, id: `question-${question.id}` },
    h('header', { class: 'decision-head' },
      h('div', { class: 'cluster small' },
        h('span', { class: 'id' }, question.id),
        status(question.state, { tone: state.tone, label: state.label }),
        tag(question.severity, 'severity'),
        h('span', { class: 'muted' }, `authority ${question.authority}, stored in ${question.persistence}`)),
      h('h2', { class: 'decision-title' }, question.title)),
    h('div', { class: 'decision-body' },
      h('p', { class: 'prose' }, question.context),
      h('p', { class: 'small' }, h('span', { class: 'label' }, 'Policy '), h('span', { class: 'code' }, question.policy), ' holds ',
        h('span', { class: 'value' }, question.current_value || 'no value'),
        h('span', { class: 'muted' }, ` (${question.policy_status}, ${question.policy_layer} layer${question.protected ? ', protected' : ''})`)),
      question.reason ? h('p', { class: 'small muted' }, `Why it is here: ${question.reason}.`) : null,
      question.recommendation?.text ? h('p', { class: 'small' }, h('span', { class: 'label' }, 'Agent recommends '), question.recommendation.text) : null,
      open && answer
        ? answerForm({ options, recommended, label: 'Options', submitLabel: 'Record answer', submit: answer, extra: [delegateButton, delegateOutcome] })
        : optionList(options, { selected: chosen, recommended: open ? recommended : null }),
      open && !answer && refusal ? h('p', { class: 'small muted' }, refusal) : null,
      question.impact?.length ? h('p', { class: 'refs small' }, h('span', { class: 'label' }, 'Changes'),
        question.impact.map((item) => h('span', { class: 'code' }, item.value ? `${item.policy} = ${item.value}` : item.policy))) : null));
}
