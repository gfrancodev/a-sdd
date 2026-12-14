// Debugging: the hypothesis-driven sessions of the demand. Each session shows the symptom,
// the reproduction, every hypothesis with the evidence that settled it, the root cause, the
// resolution with its regression test, and the next step the protocol expects.

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { href } from '../core/router.js';
import { number, sentence, clock } from '../core/format.js';
import { pageHead, panel, facts, kv, empty, unavailable, errorNotice, status, notice } from '../components/ui.js';
import { debugInstrument, debugStages, stepLine } from '../components/instruments.js';
import { demandScope, exportActions } from './shared.js';

const STATUS_TONE = { open: 'active', diagnosed: 'attention', resolved: 'attention', verified: 'positive', blocked: 'negative' };
const HYPOTHESIS_TONE = { proposed: 'neutral', confirmed: 'positive', refuted: 'negative', inconclusive: 'attention' };

function evidenceLinks(demand, identifiers) {
  if (!identifiers?.length) return h('span', { class: 'muted' }, 'no evidence');
  return identifiers.map((identifier, index) => [index ? ', ' : '', identifier.startsWith('HAR-')
    ? h('a', { class: 'link', href: href('network', { capture: identifier }) }, identifier)
    : h('a', { class: 'link', href: href('evidence', { demand, id: identifier }) }, identifier)]);
}

function sessionList(ctx, sessions, demand, selected) {
  return h('ul', { class: 'ledger' }, sessions.map((session) => h('li', { data: { tone: STATUS_TONE[session.status] === 'negative' ? 'negative' : null } },
    h('a', { class: 'id link', href: href('debugging', { ...ctx.params, demand, session: session.id }), 'aria-current': session.id === selected ? 'true' : null }, session.id),
    h('div', { class: 'ledger-body' }, h('span', null, session.symptom), h('span', { class: 'refs' }, ` ${session.strategy}, ${clock(session.created_at)}`)),
    status(session.status, { tone: STATUS_TONE[session.status] }))));
}

function sessionDetail(answer, demand) {
  if (!answer) return empty('Select a session.', 'Its reproduction, hypotheses, root cause and verification appear here.');
  if (!answer.ok) return errorNotice(answer.error);
  const { session, strategy } = answer.value;
  const reproduction = session.reproduction;
  const stages = debugStages(session);
  const firstOpen = stages.findIndex(([, done]) => !done);
  return h('div', { class: 'stack' },
    h('div', { class: 'radial-frame' },
      debugInstrument(session),
      h('div', { class: 'stack-tight' },
        h('h3', { class: 'micro-title' }, 'Stages of the session'),
        stepLine(stages.map(([name, done], index) => ({ name, state: done ? 'done' : index === firstOpen ? 'current' : 'todo' }))),
        h('p', { class: 'micro' }, `${session.hypotheses.length} hypotheses raised on the inner ring, taller when firmer; green confirmed, red refuted, amber inconclusive.`))),
    notice({ title: `Next: ${session.next}`, tone: session.status === 'blocked' ? 'negative' : session.status === 'verified' ? 'positive' : 'neutral' }),
    kv([
      ['Symptom', session.symptom], ['Expected', session.expected], ['Strategy', `${session.strategy}${strategy?.workflow ? `, ${strategy.workflow} workflow` : ''}`],
      ['Task', session.task], ['Reproduction', reproduction ? [sentence(reproduction.status), ' by ', evidenceLinks(demand, reproduction.evidence), reproduction.note ? `: ${reproduction.note}` : ''] : 'not attempted yet'],
      ['Root cause', session.root_cause ? `${session.root_cause} (${session.root_cause_hypothesis})` : null],
      ['Resolution', session.resolution ? [session.resolution, ', regression test ', h('span', { class: 'code' }, session.regression_test)] : null],
      ['Verified by', session.verification?.length ? evidenceLinks(demand, session.verification) : null],
      ['Blocked', session.blocked],
    ]),
    h('section', { class: 'stack' }, h('h3', { class: 'panel-subtitle' }, `Hypotheses (${session.hypotheses.length})`),
      session.hypotheses.length ? h('ul', { class: 'ledger' }, session.hypotheses.map((hypothesis) => h('li', { data: { tone: hypothesis.status === 'refuted' ? 'negative' : null } },
        h('span', { class: 'id' }, hypothesis.id),
        h('div', { class: 'ledger-body' }, h('span', null, hypothesis.description),
          h('span', { class: 'refs' }, ' ', evidenceLinks(demand, hypothesis.evidence), hypothesis.note ? `: ${hypothesis.note}` : '')),
        status(hypothesis.status, { tone: HYPOTHESIS_TONE[hypothesis.status] })))) : empty('No hypothesis yet.', 'Reproduce first, then propose one cause at a time.')),
    strategy?.steps?.length ? h('section', { class: 'stack' }, h('h3', { class: 'panel-subtitle' }, 'Steps of the strategy'),
      h('ol', { class: 'steps' }, strategy.steps.map((step) => h('li', null, h('span', { class: 'strong' }, sentence(step.id)), ` ${step.text}`)))) : null);
}

export async function render(ctx) {
  const scope = await demandScope(ctx);
  const head = pageHead({ eyebrow: 'Diagnostics', title: 'Debugging', lede: 'Debug sessions of the demand: reproduce with evidence, test one hypothesis at a time, fix the root cause and prove it is gone.', actions: exportActions('Debugging') });
  if (!scope.demand) return [head, scope.context];
  const demand = scope.demand.id;
  const answer = await ctx.attempt(paths.debugSessions(demand));
  if (!answer.ok) return [head, scope.context, unavailable(answer, 'Debug sessions')];
  const sessions = answer.value.sessions ?? [];
  if (!sessions.length) return [head, scope.context, empty('No debug session.', 'An agent opens one with asdd debug start when a failure has no known cause.', { label: 'See the evidence of the demand', view: 'evidence', params: { demand } })];
  const selected = sessions.some((session) => session.id === ctx.params.session) ? ctx.params.session : sessions[sessions.length - 1].id;
  const detail = await ctx.attempt(paths.debugSession(demand, selected));
  const count = (value) => sessions.filter((session) => session.status === value).length;
  return [
    head,
    scope.context,
    facts([
      { label: 'Sessions', value: number(sessions.length) },
      { label: 'Open', value: number(count('open') + count('diagnosed') + count('resolved')), tone: count('open') ? 'attention' : null },
      { label: 'Verified', value: number(count('verified')), tone: count('verified') ? 'positive' : null },
      { label: 'Blocked', value: number(count('blocked')), tone: count('blocked') ? 'negative' : null },
    ]),
    h('div', { class: 'master-detail evidence-split' },
      panel({ title: 'Sessions', flush: true, body: sessionList(ctx, sessions, demand, selected) }),
      panel({ title: `Session ${selected}`, body: sessionDetail(detail, demand), id: 'debugging-detail' })),
  ];
}
