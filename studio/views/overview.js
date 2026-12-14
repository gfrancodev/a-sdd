// Overview: where every demand is, what blocks, what waits for a person, what it cost.

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { href } from '../core/router.js';
import { usd, number, compact, sentence, clock, plural } from '../core/format.js';
import { recentEvents } from '../core/events.js';
import { pageHead, panel, hero, gauge, table, status, link, idLink, notice, ledgerRow, ledger, empty } from '../components/ui.js';
import { phaseRail } from '../components/phase-rail.js';
import { exportActions } from './shared.js';

function attentionItems({ views, questions, decisions, metrics, status: current }) {
  const items = [];
  for (const [demand, view] of views) {
    for (const gate of view?.exit_gates ?? []) {
      if (gate.passed || gate.status !== 'failed') continue;
      for (const check of (gate.checks ?? []).filter((item) => item.status === 'failed')) {
        items.push({
          tone: gate.enforcement === 'blocking' ? 'negative' : 'attention', key: `${demand}-${gate.id}-${check.id}`,
          ident: idLink('gates', { demand }, demand),
          body: [h('span', { class: 'strong' }, gate.title || gate.id), h('span', { class: 'muted' }, ` blocks ${sentence(view.phase?.id ?? '').toLowerCase()}`)],
          note: h('span', { class: 'code' }, check.message || check.description),
          end: status('failed', { tone: gate.enforcement === 'blocking' ? 'negative' : 'attention', label: gate.enforcement === 'blocking' ? 'Blocking' : 'Advisory' }),
        });
      }
    }
  }
  for (const [demand, register] of decisions) {
    const open = (register?.decisions ?? []).filter((item) => item.status === 'unresolved' || item.status === 'conflicting');
    for (const item of open) {
      items.push({
        tone: 'attention', key: `${demand}-${item.id}`, ident: idLink('decisions', { demand }, item.id),
        body: [h('span', null, item.title), h('span', { class: 'muted' }, ` ${demand}, ${item.authority} decides`)],
        end: status(item.status, { label: item.provisional ? 'Provisional' : sentence(item.status) }),
      });
    }
  }
  if (questions?.open_critical_questions) {
    items.push({
      tone: 'attention', key: 'questions', ident: idLink('questionnaires', { show: 'open' }, 'GOV'),
      body: `${plural(questions.open_critical_questions, 'critical governance question')} waiting for an answer`,
      end: status('unresolved', { label: 'Waiting' }),
    });
  }
  for (const entry of metrics?.demands ?? []) {
    if (entry.budget?.state && entry.budget.state !== 'within') {
      items.push({
        tone: entry.blocked_by_budget ? 'negative' : 'attention', key: `budget-${entry.demand}`, ident: idLink('costs', { demand: entry.demand }, entry.demand),
        body: `Budget ${sentence(entry.budget.state).toLowerCase()}: ${usd(entry.budget.spent_usd)} of ${usd(entry.budget.limit_usd)}`,
        end: status(entry.budget.state),
      });
    }
  }
  if (current.project?.governance_drifted) {
    items.push({ tone: 'attention', key: 'drift', ident: idLink('governance', {}, 'GOV'), body: 'Governance changed since it was compiled. Run asdd governance compile.', end: status('drifted') });
  }
  return items;
}

export async function render(ctx) {
  const [current, list, metrics, questions] = await Promise.all([
    ctx.load(paths.status), ctx.load(paths.demands), ctx.attempt(paths.metrics), ctx.attempt(paths.questions),
  ]);
  const demands = list.demands ?? [];
  const [viewAnswers, decisionAnswers] = await Promise.all([
    Promise.all(demands.map((demand) => ctx.attempt(paths.demand(demand.id)))),
    Promise.all(demands.map((demand) => ctx.attempt(paths.decisions(demand.id)))),
  ]);
  const views = new Map(demands.map((demand, index) => [demand.id, viewAnswers[index].ok ? viewAnswers[index].value : null]));
  const decisions = new Map(demands.map((demand, index) => [demand.id, decisionAnswers[index].ok ? decisionAnswers[index].value : null]));
  const byDemand = new Map((metrics.ok ? metrics.value.demands ?? [] : []).map((entry) => [entry.demand, entry]));
  const spent = [...byDemand.values()].reduce((sum, entry) => sum + (entry.budget?.spent_usd ?? 0), 0);
  const tokens = [...byDemand.values()].reduce((sum, entry) => sum + (entry.input_tokens ?? 0) + (entry.output_tokens ?? 0), 0);
  const open = demands.filter((demand) => !['closed', 'cancelled'].includes(demand.state));
  const attention = attentionItems({ views, questions: questions.ok ? questions.value : null, decisions, metrics: metrics.ok ? metrics.value : null, status: current });
  const blocking = attention.filter((item) => item.tone === 'negative').length;
  const waiting = attention.filter((item) => item.tone === 'attention').length;
  const info = current.project ?? {};
  const activeEntry = current.active_demand ? byDemand.get(current.active_demand.id) : null;

  const demandTable = table({
    caption: `${plural(demands.length, 'demand')} of ${info.name ?? 'the project'}, newest last`,
    rows: demands,
    rowKey: (demand) => demand.id,
    tone: (demand) => ((views.get(demand.id)?.exit_gates ?? []).some((gate) => gate.status === 'failed' && gate.enforcement === 'blocking') ? 'negative' : null),
    columns: [
      { label: 'Demand', cell: (demand) => h('span', { class: 'stack-tight' }, idLink('tasks', { demand: demand.id }, demand.id), demand.id === current.active_demand?.id ? h('span', { class: 'label' }, 'Active') : null) },
      { label: 'Title', wrap: true, cell: (demand) => h('span', null, demand.title, h('span', { class: 'muted small' }, classification(demand))) },
      {
        label: 'Workflow', cell: (demand) => {
          const view = views.get(demand.id);
          const failing = (view?.exit_gates ?? []).some((gate) => gate.status === 'failed' && gate.enforcement === 'blocking');
          return h('div', { class: 'stack-tight rail-cell' }, status(demand.state, { tone: failing ? 'negative' : undefined }), phaseRail({ workflow: demand.workflow, state: demand.state, failing, compact: true }));
        },
      },
      {
        label: 'Tasks', num: true, cell: (demand) => {
          const entry = byDemand.get(demand.id);
          return entry ? `${number(entry.tasks?.done ?? 0)} / ${number(entry.tasks?.total ?? 0)}` : h('span', { class: 'muted' }, 'n/a');
        },
      },
      { label: 'Delivery', cell: (demand) => status(demand.delivery, { tone: demand.delivery === 'not-started' ? 'neutral' : undefined }) },
      { label: 'Spent', num: true, cell: (demand) => (byDemand.get(demand.id) ? usd(byDemand.get(demand.id).budget?.spent_usd ?? 0) : h('span', { class: 'muted' }, 'n/a')) },
    ],
  });

  const events = recentEvents();
  const activity = events.length
    ? ledger(events.slice(0, 12).map((event) => ledgerRow({
      key: String(event.sequence), ident: h('time', { class: 'id muted', datetime: event.at }, clock(event.at)),
      body: [h('span', { class: 'code' }, event.event), ' ', event.demand ? link('tasks', { demand: event.demand, task: event.task }, [event.demand, event.task].filter(Boolean).join(' ')) : null],
    })))
    : empty(ctx.snapshot ? 'A report has no live activity.' : 'Waiting for the runtime.', ctx.snapshot ? null : 'Lifecycle events appear here as the agent works: tasks started, verified, gates evaluated.');

  return [
    pageHead({
      eyebrow: 'Overview',
      title: info.name ?? 'Project',
      lede: `Profile ${info.profile ?? 'unknown'}, protocol ${info.protocol ?? 'unknown'}. Branch ${current.branch ?? 'unknown'}, working tree ${current.tree_state ?? 'unknown'}.${current.active_demand ? ` ${current.active_demand.id} is in ${sentence(current.phase ?? current.active_demand.state).toLowerCase()}${nextStep(current.next_state)}.` : ''}`,
      actions: exportActions('Overview'),
    }),
    hero({
      label: 'Waiting on you',
      figure: number(attention.length),
      tone: blocking ? 'negative' : waiting ? 'attention' : 'positive',
      note: [
        h('span', { class: blocking ? 'tone-negative strong' : 'strong' }, plural(blocking, 'blocking check')),
        blocking ? ', the workflow cannot advance; ' : ', nothing blocks; ',
        h('span', { class: waiting ? 'tone-attention strong' : 'strong' }, number(waiting)),
        ' waiting for a person: decisions, questions, budget.',
      ],
      aside: activeEntry?.tasks?.total
        ? gauge({ value: activeEntry.tasks.done ?? 0, max: activeEntry.tasks.total, label: `${number(activeEntry.tasks.done ?? 0)} of ${plural(activeEntry.tasks.total, 'task')} done`, note: current.active_demand.id })
        : null,
      stats: [
        { label: 'Open demands', value: number(open.length), note: `${number(demands.length)} in total` },
        { label: 'Open tasks, active demand', value: number(current.open_tasks ?? 0), note: current.active_demand?.id ?? 'no active demand' },
        { label: 'Spent', value: metrics.ok ? usd(spent) : 'n/a', note: metrics.ok ? `${compact(tokens)} tokens` : 'metrics not served' },
      ],
    }),
    h('div', { class: 'split' },
      panel({
        title: 'Needs attention', aside: attention.length ? `${plural(attention.length, 'item')}, blocking first` : null, flush: true,
        body: attention.length
          ? ledger(attention.sort((left, right) => (left.tone === 'negative' ? 0 : 1) - (right.tone === 'negative' ? 0 : 1)).map(ledgerRow))
          : h('div', { class: 'panel-body' }, notice({ tone: 'positive', title: 'Nothing blocks and nothing waits for you.', body: 'The agent can continue on its own.' })),
      }),
      panel({ title: 'Live activity', aside: h('a', { class: 'link', href: href('audit') }, 'Audit'), flush: true, body: activity })),
    panel({ title: 'Demands', flush: true, body: demandTable }),
  ];
}

// classification reads ", feature development, M" once a demand is classified, and nothing before.
function classification(demand) {
  const parts = [demand.type ? sentence(demand.type).toLowerCase() : '', demand.complexity ?? ''].filter(Boolean);
  return parts.length ? ` ${parts.join(', ')}` : '';
}

// nextStep names the next state only when the runtime knows it.
function nextStep(state) {
  return state ? `; next it goes to ${sentence(state).toLowerCase()}` : '';
}
