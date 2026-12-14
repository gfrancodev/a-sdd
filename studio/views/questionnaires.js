// Questionnaires: what the agent asks before it can decide alone. The runtime sorts every
// question into a group (ask now, later, waiting, deferred, below the threshold, answered); open
// critical questions come first. Answer or delegate when the page may write.

import { h } from '../core/dom.js';
import { paths, postJson } from '../core/api.js';
import { invalidate } from '../core/store.js';
import { number, plural } from '../core/format.js';
import { pageHead, facts, field, select, tabs, tabPanel, unavailable, empty } from '../components/ui.js';
import { questionCard, questionsOf, QUESTION_GROUPS } from '../components/questionnaire.js';
import { exportActions } from './shared.js';

const VIEWS = [
  { id: 'open', label: 'Open', groups: ['ask', 'later'] },
  { id: 'agent', label: 'Agent decides', groups: ['delegated_by_threshold'] },
  { id: 'later', label: 'Waiting or deferred', groups: ['waiting', 'deferred'] },
  { id: 'answered', label: 'Answered', groups: ['others'] },
  { id: 'all', label: 'All', groups: QUESTION_GROUPS.map((group) => group.key) },
];

export async function render(ctx) {
  const head = pageHead({ eyebrow: 'Controls', title: 'Questionnaires', lede: 'Governance questions the agent cannot answer alone. A recorded answer becomes a policy, at the layer the question names.', actions: exportActions('Questionnaires') });
  const answer = await ctx.attempt(paths.questions);
  if (!answer.ok) return [head, unavailable(answer, 'The governance questionnaire')];
  const batch = answer.value;
  const all = questionsOf(batch);
  const open = all.filter((question) => question.open);
  const show = VIEWS.some((item) => item.id === ctx.params.show) ? ctx.params.show : (open.length ? 'open' : 'all');
  const questionnaire = ctx.params.questionnaire ?? '';
  const questionnaires = [...new Set(all.map((question) => question.questionnaire))].sort();
  const groups = VIEWS.find((item) => item.id === show).groups;
  const visible = all.filter((question) => groups.includes(question.group) && (!questionnaire || question.questionnaire === questionnaire));
  const counted = (view) => all.filter((question) => view.groups.includes(question.group)).length;
  const write = ctx.canWrite;
  const refresh = () => invalidate((path) => path.startsWith(paths.questions) || path === paths.governance);
  const critical = batch.open_critical_questions ?? 0;
  return [
    head,
    facts([
      { label: 'Critical open', value: number(critical), tone: critical ? 'negative' : 'positive', note: critical ? 'block autonomous work in their domain' : 'nothing critical waits' },
      { label: 'Asked now', value: number(open.length), tone: open.length ? 'attention' : 'positive', note: `of ${plural((batch.open_questions ?? []).length, 'open question')}; the rest wait on another answer or a later batch of ${batch.batch_limit ?? 'any size'}` },
      { label: 'Agent decides', value: number((batch.delegated_by_threshold ?? []).length), note: `below the ask threshold, ${batch.ask_threshold ?? 'unset'}` },
      { label: 'Governance gaps', value: number((batch.governance_gaps ?? []).length), tone: (batch.governance_gaps ?? []).length ? 'attention' : null },
    ]),
    h('div', { class: 'toolbar' },
      field('Questionnaire', select([['', 'All questionnaires'], ...questionnaires.map((value) => [value, value])], questionnaire, (value) => ctx.update({ questionnaire: value || undefined }))),
      h('p', { class: 'toolbar-count', role: 'status' }, plural(visible.length, 'question'))),
    h('div', { class: 'stack-tight' },
      tabs({
        label: 'Questions shown', selected: show,
        items: VIEWS.map((view) => ({ id: view.id, label: view.label, count: counted(view) })),
        onSelect: (value) => ctx.update({ show: value }),
      }),
      tabPanel(show, visible.length ? visible.map((question) => questionCard(question, {
        answer: write ? async (value, rationale) => {
          await postJson(paths.answerQuestion(question.id), { value, rationale }, ctx.token());
          refresh();
        } : null,
        delegate: write ? async () => {
          await postJson(paths.delegateQuestion(question.id), {}, ctx.token());
          refresh();
        } : null,
        refusal: ctx.refusal,
      })) : empty(show === 'open' ? 'No open question.' : 'Nothing here.', 'Governance answers live in the compiled policies.', { label: 'Open the governance policies', view: 'governance' }))),
  ];
}
