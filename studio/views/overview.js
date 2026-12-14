// Overview: mission control. Every demand as an orb on one floor, what blocks, what waits for a
// person, what it cost, with the detail of one demand in a drawer beside the floor.

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { href } from '../core/router.js';
import { usd, number, compact, sentence, clock, plural, duration } from '../core/format.js';
import { recentEvents } from '../core/events.js';
import { pageHead, panel, table, status, link, idLink, notice, ledgerRow, ledger, empty, tabs, tabPanel } from '../components/ui.js';
import { phaseRail, phasesOf } from '../components/phase-rail.js';
import { orbitField } from '../components/orbit-field.js';
import { pills, heatGrid, stepLine } from '../components/instruments.js';
import { exportActions } from './shared.js';
import { icon } from '../components/icons.js';

// The drawer slides in when a demand is chosen, and stays still while its panes change.
let shownInDrawer = '';

const OPEN_DECISION = new Set(['unresolved', 'conflicting']);

function attentionItems({ views, questions, decisions, metrics, status: current }) {
  const items = [];
  for (const [demand, view] of views) {
    for (const gate of view?.exit_gates ?? []) {
      if (gate.passed || gate.status !== 'failed') continue;
      for (const check of (gate.checks ?? []).filter((item) => item.status === 'failed')) {
        items.push({
          tone: gate.enforcement === 'blocking' ? 'negative' : 'attention', key: `${demand}-${gate.id}-${check.id}`, demand,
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
        tone: 'attention', key: `${demand}-${item.id}`, demand, ident: idLink('decisions', { demand }, item.id),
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
        tone: entry.blocked_by_budget ? 'negative' : 'attention', key: `budget-${entry.demand}`, demand: entry.demand, ident: idLink('costs', { demand: entry.demand }, entry.demand),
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

const PHASE_ORDER = ['created', 'classified', 'understanding', 'planning', 'refinement', 'specification', 'execution', 'verification', 'delivery', 'cleanup', 'closed'];
const PANES = ['story', 'attention', 'timeline'];

/** What one orb of the floor shows and carries. */
function floorNode(demand, { view, entry, register }) {
  const tasks = entry?.tasks ?? {};
  const total = tasks.total ?? 0;
  const done = tasks.done ?? 0;
  const failingGates = (view?.exit_gates ?? []).filter((gate) => !gate.passed && gate.status === 'failed');
  const blocking = failingGates.some((gate) => gate.enforcement === 'blocking');
  const openDecisions = (register?.decisions ?? []).filter((item) => OPEN_DECISION.has(item.status)).length;
  const markers = [
    ...failingGates.slice(0, 3).map(() => ({ tone: 'negative' })),
    ...Array.from({ length: Math.min(openDecisions, 3) }, () => ({ tone: 'attention' })),
    demand.state === 'blocked' ? { tone: 'hold' } : null,
    entry?.budget?.state && entry.budget.state !== 'within' ? { tone: 'attention' } : null,
  ].filter(Boolean);
  return {
    id: demand.id,
    title: demand.title,
    tone: blocking ? 'negative' : demand.state === 'blocked' ? 'hold' : markers.length ? 'attention' : null,
    tasks: { total, done, failed: tasks.failed ?? 0, blocked: tasks.blocked ?? 0 },
    open: Math.max(0, total - done),
    markers,
    stats: [
      { label: 'Phase', value: sentence(demand.state), tone: blocking ? 'negative' : demand.state === 'blocked' ? 'hold' : null },
      { label: 'Tasks', value: entry ? `${number(done)}/${number(total)}` : 'n/a' },
      { label: 'Spent', value: entry ? usd(entry.budget?.spent_usd ?? 0) : 'n/a' },
    ],
  };
}

function floorLabel(nodes) {
  const blocking = nodes.filter((node) => node.tone === 'negative').length;
  return `Demand floor: ${plural(nodes.length, 'demand')} drawn as orbs in order, each sized by its tasks, its ring filled with the share done.${blocking ? ` ${plural(blocking, 'demand')} with a failing blocking gate, marked in red.` : ''} The same demands follow as a list of buttons.`;
}

function readout(rows) {
  return h('dl', { class: 'readout' }, rows.filter(Boolean).map(([label, value, tone]) => h('div', { class: 'readout-row' },
    h('dt', null, label), h('dd', { data: { tone } }, value))));
}

function story(demand, { entry, view, current }) {
  const tasks = entry?.tasks ?? {};
  const failing = (view?.exit_gates ?? []).some((gate) => gate.status === 'failed' && gate.enforcement === 'blocking');
  const share = tasks.total ? Math.round(((tasks.done ?? 0) / tasks.total) * 100) : 0;
  const active = current.active_demand?.id === demand.id;
  return h('div', { class: 'stack' },
    h('div', { class: 'stack-tight' },
      h('p', { class: 'micro' }, [demand.id, demand.type ? sentence(demand.type) : null, demand.complexity, demand.risk ? `${demand.risk} risk` : null].filter(Boolean).join(' / ')),
      h('h3', { class: 'drawer-title' }, demand.title),
      demand.objective ? h('p', { class: 'muted small' }, demand.objective) : null),
    phaseRail({ workflow: demand.workflow, state: demand.state, failing }),
    readout([
      ['Progress', entry ? `${share}%` : 'n/a', share === 100 ? 'positive' : null],
      ['Tasks done', entry ? `${number(tasks.done ?? 0)} of ${number(tasks.total ?? 0)}` : 'n/a'],
      entry ? ['Reworks', number(tasks.reworks ?? 0), tasks.reworks ? 'attention' : null] : null,
      entry ? ['Evidence', `${number(entry.evidence?.passed ?? 0)} passed, ${number(entry.evidence?.failed ?? 0)} failed`, entry.evidence?.failed ? 'negative' : null] : null,
      entry ? ['Spent', `${usd(entry.budget?.spent_usd ?? 0)} of ${usd(entry.budget?.limit_usd ?? 0)}`, entry.budget?.state && entry.budget.state !== 'within' ? 'attention' : null] : null,
      entry ? ['Tokens', compact((entry.input_tokens ?? 0) + (entry.output_tokens ?? 0))] : null,
      ['Delivery', sentence(demand.delivery)],
    ]),
    active && current.next
      ? notice({ tone: failing ? 'negative' : 'active', title: `Next${current.next_state ? `: ${sentence(current.next_state).toLowerCase()}` : ''}`, body: h('p', { class: 'small' }, current.next) })
      : null,
    h('div', { class: 'cluster' },
      h('a', { class: 'button', data: { kind: 'primary' }, href: href('tasks', { demand: demand.id }) }, icon('tasks'), 'Open tasks'),
      h('a', { class: 'button', data: { kind: 'quiet' }, href: href('gates', { demand: demand.id }) }, 'Gates'),
      h('a', { class: 'button', data: { kind: 'quiet' }, href: href('decisions', { demand: demand.id }) }, 'Decisions'),
      h('a', { class: 'button', data: { kind: 'quiet' }, href: href('costs', { demand: demand.id }) }, 'Costs')));
}

function timeline(demand, { entry, events }) {
  const visited = new Map((entry?.phases ?? []).map((phase) => [phase.state, phase]));
  const phases = phasesOf(demand.workflow);
  const steps = phases.map((phase) => {
    const record = visited.get(phase);
    const state = phase === demand.state ? 'current' : record || demand.state === 'closed' ? 'done' : 'todo';
    return { name: sentence(phase), state, note: record ? `${duration(record.seconds)}${record.visits > 1 ? `, ${record.visits} visits` : ''}` : null };
  });
  const mine = events.filter((event) => event.demand === demand.id).slice(0, 8);
  return h('div', { class: 'stack' },
    stepLine(steps),
    mine.length ? h('div', { class: 'stack-tight' }, h('h3', { class: 'micro' }, 'Latest events'), feed(mine)) : h('p', { class: 'muted small' }, 'No live event of this demand since the page opened.'));
}

function feed(events) {
  return h('ol', { class: 'feed' }, events.map((event) => h('li', { class: 'feed-line' },
    h('time', { class: 'feed-time', datetime: event.at }, clock(event.at)),
    h('span', { class: 'feed-event' }, event.event),
    event.demand ? link('tasks', { demand: event.demand, task: event.task }, [event.demand, event.task].filter(Boolean).join(' ')) : null)));
}

function attentionList(items) {
  return items.length
    ? ledger(items.map(ledgerRow))
    : h('div', { class: 'panel-body' }, notice({ tone: 'positive', title: 'Nothing blocks and nothing waits for you.', body: 'The agent can continue on its own.' }));
}

function drawer(ctx, { selected, attention, detail }) {
  const close = () => ctx.update({ demand: undefined, pane: undefined });
  if (!selected) {
    shownInDrawer = '';
    return h('aside', { class: 'drawer', 'aria-labelledby': 'drawer-title' },
      h('div', { class: 'drawer-head' },
        h('h2', { class: 'micro-title', id: 'drawer-title' }, 'Needs attention'),
        h('span', { class: 'micro' }, attention.length ? `${plural(attention.length, 'item')}, blocking first` : 'clear')),
      h('div', { class: 'drawer-body' }, attentionList(attention)),
      h('p', { class: 'drawer-hint' }, icon('arrow-right', { size: 14 }), 'Choose an orb to open its demand here.'));
  }
  const pane = PANES.includes(ctx.params.pane) ? ctx.params.pane : 'story';
  const entering = shownInDrawer !== selected.id;
  shownInDrawer = selected.id;
  const mine = attention.filter((item) => item.demand === selected.id);
  const bodies = { story: detail.story, attention: () => attentionList(mine), timeline: detail.timeline };
  return h('aside', {
    class: 'drawer', 'aria-labelledby': 'drawer-title', data: { open: 'true', enter: entering ? 'true' : null },
    on: { keydown: (event) => { if (event.key === 'Escape') { event.preventDefault(); close(); } } },
  },
    h('div', { class: 'drawer-head' },
      h('h2', { class: 'micro-title', id: 'drawer-title' }, selected.id),
      h('button', { class: 'button button-icon', type: 'button', data: { kind: 'quiet', tip: 'Close' }, 'aria-label': `Close ${selected.id}`, on: { click: close } }, icon('close'))),
    tabs({
      label: `Detail of ${selected.id}`, selected: pane, onSelect: (value) => ctx.update({ pane: value === 'story' ? undefined : value }),
      items: [{ id: 'story', label: 'Story' }, { id: 'attention', label: 'Attention', count: mine.length }, { id: 'timeline', label: 'Timeline' }],
    }),
    h('div', { class: 'drawer-body' }, tabPanel(pane, bodies[pane]())));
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
  const entries = demands.map((demand) => byDemand.get(demand.id));
  const spent = [...byDemand.values()].reduce((sum, entry) => sum + (entry.budget?.spent_usd ?? 0), 0);
  const tokens = [...byDemand.values()].reduce((sum, entry) => sum + (entry.input_tokens ?? 0) + (entry.output_tokens ?? 0), 0);
  const openTasks = entries.map((entry) => Math.max(0, (entry?.tasks?.total ?? 0) - (entry?.tasks?.done ?? 0)));
  const passed = [...byDemand.values()].reduce((sum, entry) => sum + (entry.evidence?.passed ?? 0), 0);
  const failedEvidence = [...byDemand.values()].reduce((sum, entry) => sum + (entry.evidence?.failed ?? 0), 0);
  const open = demands.filter((demand) => !['closed', 'cancelled'].includes(demand.state));
  const attention = attentionItems({ views, questions: questions.ok ? questions.value : null, decisions, metrics: metrics.ok ? metrics.value : null, status: current })
    .sort((left, right) => (left.tone === 'negative' ? 0 : 1) - (right.tone === 'negative' ? 0 : 1));
  const blocking = attention.filter((item) => item.tone === 'negative').length;
  const info = current.project ?? {};
  const events = recentEvents();
  const selected = demands.find((demand) => demand.id === ctx.params.demand) ?? null;

  const nodes = demands.map((demand) => floorNode(demand, { view: views.get(demand.id), entry: byDemand.get(demand.id), register: decisions.get(demand.id) }));
  const floor = demands.length
    ? orbitField({
      nodes, selected: selected?.id, label: floorLabel(nodes),
      onSelect: (value) => ctx.update({ demand: value === selected?.id ? undefined : value, pane: undefined }),
    })
    : empty('No demand yet.', 'A demand appears here as an orb once the agent opens one with asdd demand new.', { label: 'Check the environment', view: 'environment' });

  const detail = selected ? {
    story: () => story(selected, { entry: byDemand.get(selected.id), view: views.get(selected.id), current }),
    timeline: () => timeline(selected, { entry: byDemand.get(selected.id), events }),
  } : null;

  const phaseColumns = PHASE_ORDER.filter((phase) => entries.some((entry) => (entry?.phases ?? []).some((item) => item.state === phase && item.seconds > 0)));
  const heat = metrics.ok && phaseColumns.length
    ? heatGrid({
      caption: 'Time each demand spent in each phase',
      columns: phaseColumns.map((phase) => sentence(phase)),
      format: duration,
      rows: demands.map((demand, index) => ({
        label: demand.id,
        cells: phaseColumns.map((phase) => (entries[index]?.phases ?? []).filter((item) => item.state === phase).reduce((sum, item) => sum + (item.seconds ?? 0), 0)),
      })),
    })
    : h('p', { class: 'muted small' }, metrics.ok ? 'No phase has recorded time yet.' : 'Metrics are not served, so time per phase is unknown.');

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

  const activity = events.length
    ? feed(events.slice(0, 12))
    : empty(ctx.snapshot ? 'A report has no live activity.' : 'Waiting for the runtime.', ctx.snapshot ? null : 'Lifecycle events appear here as the agent works: tasks started, verified, gates evaluated.');

  return [
    pageHead({
      eyebrow: 'Mission control',
      title: info.name ?? 'Project',
      lede: `Profile ${info.profile ?? 'unknown'}, protocol ${info.protocol ?? 'unknown'}. Branch ${current.branch ?? 'unknown'}, working tree ${current.tree_state ?? 'unknown'}.${current.active_demand ? ` ${current.active_demand.id} is in ${sentence(current.phase ?? current.active_demand.state).toLowerCase()}${nextStep(current.next_state)}.` : ''}`,
      actions: exportActions('Overview'),
    }),
    pills([
      { label: 'Waiting on you', lead: true, value: number(attention.length), tone: blocking ? 'negative' : attention.length ? 'attention' : 'positive', note: `${plural(blocking, 'blocking check')}, ${number(attention.length - blocking)} for a person` },
      { label: 'Open demands', value: number(open.length), note: `${number(demands.length)} in total` },
      { label: 'Open tasks', value: metrics.ok ? number(openTasks.reduce((sum, value) => sum + value, 0)) : number(current.open_tasks ?? 0), note: metrics.ok ? `across ${plural(openTasks.filter(Boolean).length, 'demand')}` : `${current.active_demand?.id ?? 'no active demand'}` },
      { label: 'Evidence passed', value: metrics.ok ? number(passed) : 'n/a', tone: failedEvidence ? 'negative' : null, note: metrics.ok ? `${number(failedEvidence)} failed` : 'metrics not served' },
      { label: 'Spent', value: metrics.ok ? usd(spent) : 'n/a', note: metrics.ok ? `${compact(tokens)} tokens` : 'metrics not served' },
    ], 'Readings of the project'),
    h('section', { class: 'stage', 'aria-labelledby': 'floor-title', data: { open: selected ? 'true' : null } },
      h('div', { class: 'stage-field' },
        h('div', { class: 'stage-head' },
          h('h2', { class: 'micro-title', id: 'floor-title' }, 'Demand floor'),
          h('ul', { class: 'legend', 'aria-label': 'Legend' },
            h('li', { data: { tone: 'core' } }, 'Open task'), h('li', { data: { tone: 'positive' } }, 'Done'),
            h('li', { data: { tone: 'negative' } }, 'Failed or failing gate'), h('li', { data: { tone: 'hold' } }, 'Blocked'),
            h('li', { data: { tone: 'attention' } }, 'Waits on a person'))),
        floor),
      drawer(ctx, { selected, attention, detail })),
    h('div', { class: 'split-even' },
      panel({ title: 'Live activity', aside: h('a', { class: 'link', href: href('audit') }, 'Audit'), body: activity }),
      panel({ title: 'Time in phase', aside: h('span', { class: 'micro' }, 'Brighter is longer'), body: heat })),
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
