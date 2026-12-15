// Overview: the stage. One 3D scene of the project in five pictures (cloud, graph, bipartite,
// rings, brain) with the instruments around it: where you are and what you look at, four readings,
// a time ruler, what needs attention and the tasks. It opens on the active demand as an arena;
// Escape steps out to every demand. Below the stage, the live activity, the time in phase and the
// table of demands stay for reading. Every figure comes from a record the runtime served.

import { h, s, uid } from '../core/dom.js';
import { paths } from '../core/api.js';
import { href, navigate, current as route } from '../core/router.js';
import { usd, number, compact, sentence, clock, plural, duration } from '../core/format.js';
import { recentEvents, connectionState } from '../core/events.js';
import { NAMES } from './registry.js';
import { setDockStage } from '../components/dock.js';
import { panel, table, status, link, idLink, empty, tabs, tabPanel } from '../components/ui.js';
import { phaseRail } from '../components/phase-rail.js';
import { heatGrid } from '../components/instruments.js';
import { stageField } from '../components/stage-field.js';
import { PICTURES } from '../components/pictures.js';
import { layerOpen } from '../components/controls.js';
import { exportActions } from './shared.js';
import { icon } from '../components/icons.js';

const OPEN_DECISION = new Set(['unresolved', 'conflicting']);
const PHASE_ORDER = ['created', 'classified', 'understanding', 'planning', 'refinement', 'specification', 'execution', 'verification', 'delivery', 'cleanup', 'closed'];
const TASK_TONE = { verified: 'positive', completed: 'positive', implementing: 'signal', ready: 'core', pending: 'core', blocked: 'hold', 'rework-required': 'negative', failed: 'negative' };
const HELD_TASK = new Set(['blocked', 'rework-required', 'failed']);
const WINDOWS = { '1h': { span: 3600e3, label: '1 hour', steps: 60, every: 15 }, '24h': { span: 86400e3, label: '24 hours', steps: 96, every: 4 }, '7d': { span: 7 * 86400e3, label: '7 days', steps: 168, every: 24 }, all: { span: 0, label: 'All time', steps: 100, every: 10 } };
const DEMAND_FILTERS = { all: 'All demands', open: 'Open demands', held: 'Demands with something held' };
const LISTS = [{ id: 'all', label: 'All' }, { id: 'progress', label: 'In progress' }, { id: 'ready', label: 'Ready' }, { id: 'held', label: 'Held' }];
const LIST_STATES = { progress: new Set(['implementing']), ready: new Set(['ready', 'pending']), held: HELD_TASK };

const remembered = (scope) => {
  try {
    return localStorage.getItem(`asdd-stage-picture-${scope}`);
  } catch {
    return null;
  }
};
const remember = (scope, picture) => {
  try {
    localStorage.setItem(`asdd-stage-picture-${scope}`, picture);
  } catch {
    // A browser that refuses storage keeps the default picture.
  }
};
let refocus = false;
let listOpen = false;

const valueOf = (answer) => (answer?.ok ? answer.value : null);
const time = (iso) => (iso ? Date.parse(iso) : Number.NaN);

/* What the stage reads, all at once. */
async function gather(ctx) {
  const [status, list, metrics, questions, audit, hooks, agents, skills, workspace, captures, mcp] = await Promise.all([
    ctx.load(paths.status), ctx.load(paths.demands), ctx.attempt(paths.metrics), ctx.attempt(paths.questions), ctx.attempt(paths.audit),
    ctx.attempt(paths.hooks), ctx.attempt(paths.agents), ctx.attempt(paths.skills), ctx.attempt(paths.workspace), ctx.attempt(paths.captures),
    ctx.attempt(paths.mcpServers),
  ]);
  const demands = list.demands ?? [];
  const per = await Promise.all(demands.map(async (demand) => {
    const [view, evidence, decisions, debug] = await Promise.all([
      ctx.attempt(paths.demand(demand.id)), ctx.attempt(paths.evidence(demand.id)), ctx.attempt(paths.decisions(demand.id)), ctx.attempt(paths.debugSessions(demand.id)),
    ]);
    const register = valueOf(evidence);
    return {
      demand, view: valueOf(view), evidence: register?.evidence ?? (Array.isArray(register) ? register : []),
      decisions: valueOf(decisions)?.decisions ?? [], debug: valueOf(debug)?.sessions ?? [],
    };
  }));
  const byDemand = new Map((valueOf(metrics)?.demands ?? []).map((entry) => [entry.demand, entry]));
  return {
    status, demands, per, byDemand, metricsServed: metrics.ok, questions: valueOf(questions), audit: valueOf(audit),
    hooks: valueOf(hooks)?.hooks ?? [], agents: valueOf(agents)?.agents ?? [], skills: valueOf(skills)?.skills ?? [],
    workspace: valueOf(workspace), captures: valueOf(captures)?.captures ?? [], mcp: valueOf(mcp)?.servers ?? [],
  };
}

/* Every record as one particle: tasks, checks, evidence, decisions, sessions, transitions, events and the project's own. */
function recordsOf(data, window) {
  const now = Date.now();
  const since = window.span ? now - window.span : -Infinity;
  const within = (iso) => !iso || Number.isNaN(time(iso)) || time(iso) >= since;
  const records = [];
  for (const { demand, view, evidence, decisions, debug } of data.per) {
    const id = demand.id;
    for (const task of view?.tasks ?? []) records.push({ key: `task:${id}:${task.id}`, demand: id, area: 'tasks', kind: 'task', tone: TASK_TONE[task.state] ?? 'core', held: HELD_TASK.has(task.state), task: task.id, label: task.id, state: sentence(task.state ?? '') });
    for (const gate of view?.exit_gates ?? []) {
      for (const check of gate.checks ?? []) {
        const failed = check.status === 'failed';
        records.push({ key: `check:${id}:${gate.id}:${check.id}`, demand: id, area: 'gates', kind: 'check', source: 'gates', held: failed, tone: failed ? (gate.enforcement === 'blocking' ? 'negative' : 'attention') : check.status === 'passed' ? 'positive' : 'core', label: gate.id, state: sentence(check.status ?? '') });
      }
    }
    for (const item of evidence.filter((entry) => within(entry.started_at))) {
      records.push({ key: `evidence:${id}:${item.id}`, demand: id, area: 'evidence', kind: 'evidence', source: item.hook ? 'hooks' : 'evidence', task: item.task, at: item.started_at, held: item.status === 'failed', tone: item.status === 'failed' ? 'negative' : item.status === 'passed' ? 'positive' : 'core', label: item.id, state: sentence(item.status ?? '') });
    }
    for (const item of decisions) {
      const open = OPEN_DECISION.has(item.status);
      records.push({ key: `decision:${id}:${item.id}`, demand: id, area: 'decisions', kind: 'decision', source: open && item.authority === 'owner' ? 'owner' : 'decisions', held: open, tone: open ? 'attention' : 'core', label: item.id, state: sentence(item.status ?? '') });
    }
    for (const session of debug) records.push({ key: `debug:${id}:${session.id}`, demand: id, area: 'debugging', kind: 'debug', held: false, at: session.created_at, tone: session.status === 'verified' ? 'positive' : 'signal', label: session.id, state: sentence(session.status ?? '') });
  }
  const known = new Set(data.demands.map((demand) => demand.id));
  for (const item of (data.audit?.transitions ?? []).filter((entry) => known.has(entry.demand) && within(entry.at))) {
    records.push({ key: `transition:${item.sequence}`, demand: item.demand, area: 'audit', kind: 'transition', at: item.at, held: false, tone: item.to === 'blocked' ? 'hold' : item.to === 'verified' ? 'positive' : item.to === 'rework-required' ? 'negative' : 'core', label: [item.entity, item.id].filter(Boolean).join(' '), state: sentence(item.to ?? '') });
  }
  for (const item of (data.audit?.events ?? []).filter((entry) => known.has(entry.demand) && within(entry.at))) {
    records.push({ key: `event:${item.sequence}`, demand: item.demand, area: 'audit', kind: 'event', at: item.at, held: false, tone: /fail/.test(item.event) ? 'negative' : 'core', label: item.event, state: /fail/.test(item.event) ? 'Failed' : '' });
  }
  for (const capture of data.captures) records.push({ key: `capture:${capture.id}`, demand: known.has(capture.demand) ? capture.demand : null, area: 'network', kind: 'capture', at: capture.imported_at, held: false, tone: capture.errors ? 'attention' : 'core', label: capture.id, state: capture.errors ? `${capture.errors} errors` : '' });
  for (const hook of data.hooks) records.push({ key: `hook:${hook.id}`, demand: null, area: 'hooks', kind: 'hook', source: 'hooks', held: false, tone: hook.enabled === false ? 'core' : 'signal' });
  for (const ask of Array.isArray(data.questions?.ask) ? data.questions.ask : []) records.push({ key: `ask:${ask.id}`, demand: null, area: 'questionnaires', kind: 'ask', source: 'questionnaires', held: true, tone: 'attention' });
  for (const agent of data.agents) records.push({ key: `agent:${agent.id}`, demand: null, area: 'agents', kind: 'agent', held: false, tone: 'core' });
  for (const skill of data.skills) records.push({ key: `skill:${skill.id ?? skill.name}`, demand: null, area: 'skills', kind: 'skill', held: false, tone: 'core' });
  for (const server of data.mcp) records.push({ key: `mcp:${server.harness}:${server.scope}:${server.source}:${server.name}`, demand: null, area: 'mcp', kind: 'mcp', held: false, tone: server.enabled === false ? 'core' : 'signal' });
  for (const tree of data.workspace?.worktrees ?? []) records.push({ key: `worktree:${tree.path}`, demand: null, area: 'worktrees', kind: 'worktree', held: false, tone: tree.stale ? 'attention' : 'core' });
  return records;
}

function failingGates(view) {
  return (view?.exit_gates ?? []).filter((gate) => !gate.passed && gate.status === 'failed');
}

/* The sources the demands draw on, only those with something to show. */
function sourcesOf(data, records, scope) {
  const mine = records.filter((record) => scope === 'all' || record.demand === scope || !record.demand);
  const per = data.per.filter((entry) => scope === 'all' || entry.demand.id === scope);
  const linksOf = (id, stateOf) => {
    const counts = new Map();
    for (const record of mine.filter((item) => item.source === id && item.demand)) counts.set(record.demand, [...(counts.get(record.demand) ?? []), record]);
    return [...counts].map(([demand, items]) => ({ demand, weight: items.length, state: stateOf(demand, items) }));
  };
  const sources = [];
  const checks = mine.filter((record) => record.source === 'gates');
  if (checks.length) {
    const blocking = per.flatMap((entry) => failingGates(entry.view).filter((gate) => gate.enforcement === 'blocking').map((gate) => ({ entry, gate })));
    const failing = per.flatMap((entry) => failingGates(entry.view));
    const gates = per.reduce((sum, entry) => sum + (entry.view?.exit_gates ?? []).length, 0);
    const first = blocking[0];
    sources.push({
      id: 'gates', label: 'Gates', view: 'gates', state: blocking.length ? 'blocking' : failing.length ? 'failed' : 'flows',
      tag: blocking.length ? `${blocking.length} blocking` : failing.length ? `${failing.length} failing` : 'passing',
      caption: `${plural(checks.length, 'check')} in ${plural(gates, 'exit gate')}`,
      links: linksOf('gates', (demand) => {
        const entry = per.find((item) => item.demand.id === demand);
        const failed = failingGates(entry?.view);
        return failed.some((gate) => gate.enforcement === 'blocking') ? 'blocking' : failed.length ? 'failed' : 'flows';
      }),
      card: first ? {
        kicker: 'Blocking', title: first.gate.title || first.gate.id,
        facts: [
          ['Holds', `${first.entry.demand.id} in ${sentence(first.entry.view?.phase?.id ?? first.entry.demand.state).toLowerCase()}`],
          first.entry.view?.next_state ? ['Blocks', `the move to ${sentence(first.entry.view.next_state).toLowerCase()}`, 'blocking'] : null,
          ['Rule', first.gate.id],
          (first.gate.checks ?? []).find((check) => check.status === 'failed')?.message ? ['Check', first.gate.checks.find((check) => check.status === 'failed').message] : null,
        ].filter(Boolean),
      } : null,
    });
  }
  const decisions = mine.filter((record) => record.source === 'decisions');
  if (decisions.length) {
    const open = decisions.filter((record) => record.held).length;
    sources.push({ id: 'decisions', label: 'Decisions', view: 'decisions', state: open ? 'waiting' : 'flows', tag: open ? `${open} open` : 'settled', caption: plural(decisions.length, 'decision'), links: linksOf('decisions', (demand, items) => (items.some((item) => item.held) ? 'waiting' : 'flows')) });
  }
  const owner = mine.filter((record) => record.source === 'owner');
  if (owner.length) sources.push({ id: 'owner', label: 'Owner', view: 'decisions', state: 'waiting', tag: `${owner.length} awaiting`, caption: 'decisions only you can take', links: linksOf('owner', () => 'waiting') });
  const evidence = mine.filter((record) => record.source === 'evidence');
  if (evidence.length) {
    const failed = evidence.filter((record) => record.tone === 'negative').length;
    sources.push({ id: 'evidence', label: 'Evidence', view: 'evidence', state: failed ? 'failed' : 'flows', tag: failed ? `${failed} failed` : `${evidence.filter((record) => record.tone === 'positive').length} passed`, caption: plural(evidence.length, 'record'), links: linksOf('evidence', (demand, items) => (items.some((item) => item.tone === 'negative') ? 'failed' : 'flows')) });
  }
  const hooks = mine.filter((record) => record.source === 'hooks');
  if (hooks.length) {
    const ran = hooks.filter((record) => record.kind === 'evidence');
    const failed = ran.filter((record) => record.tone === 'negative').length;
    sources.push({ id: 'hooks', label: 'Hooks', view: 'hooks', state: failed ? 'failed' : 'flows', tag: failed ? `${failed} failed` : `${ran.length} ran`, caption: plural(data.hooks.length, 'hook'), links: linksOf('hooks', (demand, items) => (items.some((item) => item.tone === 'negative') ? 'failed' : 'flows')) });
  }
  const asks = mine.filter((record) => record.source === 'questionnaires');
  if (asks.length) {
    const critical = data.questions?.open_critical_questions ?? 0;
    sources.push({ id: 'questionnaires', label: 'Questionnaires', view: 'questionnaires', state: 'waiting', tag: critical ? `${critical} critical` : `${asks.length} open`, caption: `${plural(asks.length, 'question')} for the project`, links: [] });
  }
  return sources;
}

/* What needs attention, grouped into causes, blocking first. */
function causesOf(data, records, scope) {
  const per = data.per.filter((entry) => scope === 'all' || entry.demand.id === scope);
  const causes = [];
  const now = Date.now();
  const age = (iso) => (iso && !Number.isNaN(time(iso)) ? duration(Math.max(0, (now - time(iso)) / 1000)) : '');
  for (const entry of per) {
    for (const gate of failingGates(entry.view)) {
      const failed = (gate.checks ?? []).filter((check) => check.status === 'failed');
      const blocking = gate.enforcement === 'blocking';
      causes.push({ count: failed.length || 1, tone: blocking ? 'negative' : 'attention', kind: blocking ? 'blocking' : 'failed', state: blocking ? 'Blocked' : 'Failing', title: gate.title || gate.id, meta: [entry.demand.id, gate.id], view: 'gates', params: { demand: entry.demand.id } });
    }
    const owner = entry.decisions.filter((item) => OPEN_DECISION.has(item.status) && item.authority === 'owner');
    if (owner.length) causes.push({ count: owner.length, tone: 'attention', kind: 'awaiting', state: 'Awaiting', title: `${plural(owner.length, 'decision')} only you can take`, meta: [entry.demand.id, 'owner'], view: 'decisions', params: { demand: entry.demand.id } });
    const others = entry.decisions.filter((item) => OPEN_DECISION.has(item.status) && item.authority !== 'owner');
    if (others.length) causes.push({ count: others.length, tone: 'attention', kind: 'open', state: 'Open', title: `${plural(others.length, 'decision')} still open`, meta: [entry.demand.id, [...new Set(others.map((item) => item.authority))].join(', ')], view: 'decisions', params: { demand: entry.demand.id } });
    const failed = entry.evidence.filter((item) => item.status === 'failed');
    if (failed.length) causes.push({ count: failed.length, tone: 'negative', kind: 'failed', state: 'Failed', title: `Evidence failed${failed[0].capability ? `: ${failed[0].capability}` : ''}`, meta: [entry.demand.id, failed[0].task ?? failed[0].id], age: age(failed[0].started_at), view: 'evidence', params: { demand: entry.demand.id, status: 'failed' } });
    const rework = (entry.view?.tasks ?? []).filter((task) => task.state === 'rework-required');
    if (rework.length) causes.push({ count: rework.length, tone: 'negative', kind: 'failed', state: 'Rework', title: `${plural(rework.length, 'task')} sent back to rework`, meta: [entry.demand.id, rework[0].id], view: 'tasks', params: { demand: entry.demand.id } });
    const blocked = (entry.view?.tasks ?? []).filter((task) => task.state === 'blocked');
    if (blocked.length) causes.push({ count: blocked.length, tone: 'hold', kind: 'blocking', state: 'Blocked', title: `${plural(blocked.length, 'task')} blocked`, meta: [entry.demand.id, blocked[0].id], view: 'tasks', params: { demand: entry.demand.id } });
    const budget = data.byDemand.get(entry.demand.id)?.budget;
    if (budget?.state && budget.state !== 'within') causes.push({ count: 1, tone: 'attention', kind: 'budget', state: 'Budget', title: `${sentence(budget.state)}: ${usd(budget.spent_usd)} of ${usd(budget.limit_usd)}`, meta: [entry.demand.id, `${budget.percent ?? Math.round((budget.spent_usd / (budget.limit_usd || 1)) * 100)}%`], view: 'costs', params: { demand: entry.demand.id } });
  }
  const critical = data.questions?.open_critical_questions ?? 0;
  if (critical) causes.push({ count: critical, tone: 'attention', kind: 'awaiting', state: 'Awaiting', title: `${plural(critical, 'critical governance question')} to answer`, meta: ['project', 'owner'], view: 'questionnaires', params: { show: 'open' } });
  if (data.status.project?.governance_drifted) causes.push({ count: 1, tone: 'attention', kind: 'open', state: 'Drifted', title: 'Governance changed since it was compiled', meta: ['project', 'asdd governance compile'], view: 'governance', params: {} });
  const order = { negative: 0, hold: 1, attention: 2 };
  return causes.sort((left, right) => (order[left.tone] ?? 3) - (order[right.tone] ?? 3) || right.count - left.count);
}

/* The areas of the brain: counts and facts for every view of the menu that the runtime can answer for. */
function areasOf(data, records) {
  const areas = {};
  const byArea = new Map();
  for (const record of records) byArea.set(record.area, [...(byArea.get(record.area) ?? []), record]);
  for (const [area, items] of byArea) {
    const held = items.filter((item) => item.held).length;
    const failed = items.filter((item) => item.tone === 'negative').length;
    areas[area] = {
      count: items.length, tone: failed ? 'negative' : held ? 'attention' : null,
      facts: [['Records', number(items.length)], held ? ['Held', number(held), 'hold'] : null, failed ? ['Failed', number(failed), 'negative'] : null].filter(Boolean),
    };
  }
  const gates = data.per.reduce((sum, entry) => sum + failingGates(entry.view).length, 0);
  if (areas.gates && gates) areas.gates.waits = gates;
  const owner = records.filter((record) => record.source === 'owner').length;
  if (areas.decisions && owner) areas.decisions.waits = owner;
  const critical = data.questions?.open_critical_questions ?? 0;
  if (areas.questionnaires && critical) areas.questionnaires.waits = critical;
  areas.overview = { count: 0, facts: [['Demands', number(data.demands.length)], ['Records', number(records.length)]] };
  if (data.metricsServed) {
    const spent = [...data.byDemand.values()].reduce((sum, entry) => sum + (entry.budget?.spent_usd ?? 0), 0);
    const warned = [...data.byDemand.values()].filter((entry) => entry.budget?.state && entry.budget.state !== 'within').length;
    areas.costs = { count: 0, tone: warned ? 'attention' : null, facts: [['Spent', usd(spent)], warned ? ['Budgets warned', number(warned), 'attention'] : null].filter(Boolean) };
  }
  if (data.status.project?.governance_drifted) areas.governance = { count: 0, tone: 'attention', facts: [['Governance', 'drifted', 'attention']] };
  return areas;
}

/* The axons of the brain: how work flows between the views, as wide as the records that link them. */
function axonsOf(data, records, sources) {
  const count = (predicate) => records.filter(predicate).length;
  const gates = sources.find((source) => source.id === 'gates');
  const axons = [
    { from: 'specifications', to: 'tasks', weight: count((record) => record.kind === 'task') },
    { from: 'tasks', to: 'evidence', weight: count((record) => record.kind === 'evidence' && record.task), state: count((record) => record.kind === 'evidence' && record.tone === 'negative') ? 'failed' : 'flows' },
    { from: 'evidence', to: 'gates', weight: count((record) => record.kind === 'check'), state: gates?.state === 'blocking' ? 'blocking' : gates?.state === 'failed' ? 'failed' : 'flows', cause: gates?.state === 'blocking' ? gates.card : null },
    { from: 'gates', to: 'delivery', weight: 0 },
    { from: 'decisions', to: 'specifications', weight: count((record) => record.kind === 'decision'), state: count((record) => record.kind === 'decision' && record.held) ? 'waiting' : 'flows' },
    { from: 'traceability', to: 'specifications', weight: 0 }, { from: 'traceability', to: 'tasks', weight: 0 }, { from: 'traceability', to: 'evidence', weight: 0 },
    { from: 'governance', to: 'gates', weight: 0 }, { from: 'governance', to: 'hooks', weight: count((record) => record.kind === 'hook') },
    { from: 'governance', to: 'questionnaires', weight: count((record) => record.kind === 'ask'), state: count((record) => record.kind === 'ask') ? 'waiting' : 'flows' },
    { from: 'debugging', to: 'network', weight: count((record) => record.kind === 'capture') },
    { from: 'tasks', to: 'costs', weight: data.byDemand.size },
    { from: 'agents', to: 'tasks', weight: count((record) => record.kind === 'agent') },
    { from: 'skills', to: 'tasks', weight: count((record) => record.kind === 'skill') },
    { from: 'mcp', to: 'agents', weight: count((record) => record.kind === 'mcp') },
    { from: 'harnesses', to: 'tasks', weight: 0 },
    { from: 'branches', to: 'delivery', weight: 0 }, { from: 'worktrees', to: 'delivery', weight: count((record) => record.kind === 'worktree') },
    { from: 'hooks', to: 'evidence', weight: count((record) => record.kind === 'evidence' && record.source === 'hooks') },
  ];
  const writers = { tasks: 'transition', evidence: 'evidence', gates: 'check', decisions: 'decision', debugging: 'debug' };
  for (const [from, kind] of Object.entries(writers)) axons.push({ from, to: 'audit', weight: count((record) => record.kind === kind) });
  return axons;
}

/* Time: the window, the ticks of the ruler and the wall, and series for the sparklines. */
function timeline(records, window) {
  const now = Date.now();
  const stamped = records.filter((record) => record.at && !Number.isNaN(time(record.at)));
  const start = window.span ? now - window.span : Math.min(now - 3600e3, ...stamped.map((record) => time(record.at)));
  const share = (record) => Math.max(0, Math.min(1, (time(record.at) - start) / (now - start || 1)));
  const series = (predicate, buckets = 24) => {
    const out = new Array(buckets).fill(0);
    for (const record of stamped.filter(predicate)) out[Math.min(buckets - 1, Math.floor(share(record) * buckets))] += 1;
    return out;
  };
  return { now, start, stamped, share, series };
}

/* The wall of the arena: the timed records of the demand counted in each step of the window. */
function wallOf(clockOf, steps) {
  const order = { negative: 3, hold: 2, attention: 1 };
  const buckets = Array.from({ length: steps }, () => ({ count: 0, tone: null }));
  for (const record of clockOf.stamped) {
    const bucket = buckets[Math.min(steps - 1, Math.floor(clockOf.share(record) * steps))];
    bucket.count += 1;
    if ((order[record.tone] ?? 0) > (order[bucket.tone] ?? 0)) bucket.tone = record.tone;
  }
  return buckets;
}

/* The model of the stage for one scope. */
function modelOf(data, records, scope, window) {
  const sources = sourcesOf(data, records, scope);
  const demands = data.per.map((entry) => {
    const mine = records.filter((record) => record.demand === entry.demand.id);
    const tasks = entry.view?.tasks ?? [];
    const verified = tasks.filter((task) => task.state === 'verified').length;
    const failing = failingGates(entry.view);
    const blocking = failing.some((gate) => gate.enforcement === 'blocking');
    const held = mine.filter((record) => record.held).length;
    const spent = data.byDemand.get(entry.demand.id)?.budget?.spent_usd;
    const heldTasks = tasks.filter((task) => HELD_TASK.has(task.state));
    return {
      id: entry.demand.id, title: entry.demand.title, phase: sentence(entry.demand.state), records: mine.length,
      share: tasks.length ? verified / tasks.length : 0,
      dial: { tasks: tasks.length, verified, held: heldTasks.length, heldTone: heldTasks.some((task) => task.state !== 'blocked') ? 'negative' : 'hold' },
      tone: blocking ? 'blocking' : entry.demand.state === 'blocked' ? 'hold' : held ? 'attention' : 'signal',
      stats: [
        ['Tasks', tasks.length ? `${number(verified)}/${number(tasks.length)}` : '0'],
        ['Progress', tasks.length ? `${Math.round((verified / tasks.length) * 100)}%` : 'n/a'],
        spent !== undefined ? ['Spent', usd(spent)] : null,
        ['Held', number(held), held ? 'hold' : null],
      ].filter(Boolean),
    };
  });
  const model = { scope, demands, sources, records, views: [...NAMES.values()].map((view) => ({ id: view.id, title: view.title })), areas: areasOf(data, records), axons: axonsOf(data, records, sources) };
  if (scope !== 'all') {
    const entry = data.per.find((item) => item.demand.id === scope);
    const tasks = entry?.view?.tasks ?? [];
    const verified = tasks.filter((task) => task.state === 'verified').length;
    const clockOf = timeline(records.filter((record) => record.demand === scope), window);
    model.ring = {
      figure: tasks.length ? `${Math.round((verified / tasks.length) * 100)}%` : '0%', caption: tasks.length ? `${number(verified)} of ${number(tasks.length)} verified` : 'No task yet',
      sub: `${sentence(entry?.demand.state ?? '')}${entry?.view?.next_state ? `, next ${sentence(entry.view.next_state).toLowerCase()}` : ''}`,
      steps: window.steps, every: window.every, window: window.label,
      buckets: wallOf(clockOf, window.steps),
    };
  }
  return model;
}

/* Instruments. */
function sparkline(values, tone = 'signal') {
  if (!values.some(Boolean)) return null;
  const most = Math.max(...values);
  const step = 100 / Math.max(1, values.length - 1);
  const points = values.map((value, index) => `${(index * step).toFixed(1)},${(26 - (value / most) * 22).toFixed(1)}`).join(' ');
  // A thin line over an area that fades to nothing at the floor.
  const fade = uid('spark');
  return s('svg', { class: 'spark', viewBox: '0 0 100 28', preserveAspectRatio: 'none', 'aria-hidden': 'true', focusable: 'false', 'data-tone': tone },
    s('defs', null, s('linearGradient', { id: fade, x1: '0', y1: '0', x2: '0', y2: '1' }, s('stop', { offset: '0', class: 'spark-stop-top' }), s('stop', { offset: '1', class: 'spark-stop-floor' }))),
    s('polygon', { points: `0,28 ${points} 100,28`, fill: `url(#${fade})`, class: 'spark-area' }),
    s('polyline', { points, fill: 'none', 'vector-effect': 'non-scaling-stroke' }));
}

function bars(values, tone = 'signal') {
  if (!values.some(Boolean)) return null;
  const most = Math.max(...values);
  const width = 100 / values.length;
  return s('svg', { class: 'spark', viewBox: '0 0 100 28', preserveAspectRatio: 'none', 'aria-hidden': 'true', focusable: 'false', 'data-tone': tone },
    values.map((value, index) => s('rect', { x: (index * width + width * 0.2).toFixed(2), width: (width * 0.6).toFixed(2), y: (28 - (value / most) * 24).toFixed(2), height: ((value / most) * 24).toFixed(2) })));
}

function segments(parts) {
  const total = parts.reduce((sum, part) => sum + part.value, 0);
  if (!total) return null;
  return h('span', { class: 'segments', 'aria-hidden': 'true' }, parts.filter((part) => part.value).map((part) => {
    const piece = h('span', { class: 'segment', data: { tone: part.tone } });
    piece.style.setProperty('--share', String(part.value));
    return piece;
  }));
}

function chip({ glyph, label, tag, tone, figure, unit, note, visual, description }) {
  return h('li', { class: 'chip', data: { tone: tag ? tone : null } },
    h('div', { class: 'chip-head' }, icon(glyph, { size: 14 }), h('span', { class: 'hud-label' }, label), tag ? h('span', { class: 'hud-tag', data: { tone } }, tag) : null),
    h('p', { class: 'chip-body' }, h('span', { class: 'chip-figure' }, figure), unit ? h('span', { class: 'chip-unit' }, unit) : null),
    note || visual ? h('div', { class: 'chip-foot' }, note ? h('p', { class: 'chip-note' }, note) : null, visual ?? null) : null,
    description ? h('span', { class: 'sr-only' }, description) : null);
}

function chipsOf(data, records, scope, clockOf) {
  const per = data.per.filter((entry) => scope === 'all' || entry.demand.id === scope);
  const tasks = per.flatMap((entry) => entry.view?.tasks ?? []);
  const verified = tasks.filter((task) => task.state === 'verified').length;
  const blocking = per.some((entry) => failingGates(entry.view).some((gate) => gate.enforcement === 'blocking'));
  const inScope = (record) => scope === 'all' || record.demand === scope;
  const chips = [];
  if (tasks.length) {
    const pct = Math.round((verified / tasks.length) * 100);
    const curve = clockOf.series((record) => inScope(record) && record.kind === 'transition' && record.tone === 'positive').reduce((out, value) => [...out, (out.at(-1) ?? 0) + value], []);
    chips.push(chip({ glyph: 'check', label: 'Progress', tag: blocking ? 'Blocked' : null, tone: 'blocking', figure: `${pct}%`, unit: 'verified', visual: sparkline(curve), description: `${verified} of ${tasks.length} tasks verified.` }));
    const open = tasks.filter((task) => !['verified', 'completed'].includes(task.state)).length;
    const held = tasks.filter((task) => HELD_TASK.has(task.state)).length;
    const group = (states) => tasks.filter((task) => states.includes(task.state)).length;
    chips.push(chip({
      glyph: 'tasks', label: 'Tasks', tag: held ? `${held} held` : null, tone: 'hold', figure: number(open), unit: `open of ${number(tasks.length)}`,
      visual: segments([{ value: group(['verified', 'completed']), tone: 'positive' }, { value: group(['implementing']), tone: 'signal' }, { value: group(['ready', 'pending']), tone: 'core' }, { value: group(['blocked']), tone: 'hold' }, { value: group(['rework-required', 'failed']), tone: 'negative' }]),
    }));
  }
  const evidence = records.filter((record) => inScope(record) && record.kind === 'evidence');
  if (evidence.length) {
    const failed = evidence.filter((record) => record.tone === 'negative').length;
    chips.push(chip({ glyph: 'evidence', label: 'Evidence', tag: failed ? `${failed} failed` : null, tone: 'negative', figure: number(evidence.filter((record) => record.tone === 'positive').length), unit: 'passed', visual: sparkline(clockOf.series((record) => inScope(record) && record.kind === 'evidence')) }));
  }
  if (data.metricsServed) {
    const entries = per.map((entry) => data.byDemand.get(entry.demand.id)).filter(Boolean);
    const spent = entries.reduce((sum, entry) => sum + (entry.budget?.spent_usd ?? 0), 0);
    const tokens = entries.reduce((sum, entry) => sum + (entry.input_tokens ?? 0) + (entry.output_tokens ?? 0), 0);
    const warned = entries.filter((entry) => entry.budget?.state && entry.budget.state !== 'within');
    chips.push(chip({ glyph: 'costs', label: 'Spent', tag: warned.length ? sentence(warned[0].budget.state) : null, tone: 'attention', figure: usd(spent), unit: 'so far', note: `${compact(tokens)} tokens`, visual: scope === 'all' ? bars(entries.map((entry) => entry.budget?.spent_usd ?? 0)) : null }));
  }
  return chips;
}

function ruler(clockOf, window) {
  const ticks = clockOf.stamped.map((record) => s('line', { x1: '6', x2: record.held || record.tone === 'negative' ? '22' : '15', y1: (1000 - clockOf.share(record) * 1000).toFixed(1), y2: (1000 - clockOf.share(record) * 1000).toFixed(1), 'data-tone': record.tone, 'vector-effect': 'non-scaling-stroke' }));
  const scale = Array.from({ length: 5 }, (_, index) => s('line', { x1: '0', x2: '4', y1: String(index * 250), y2: String(index * 250), class: 'ruler-scale', 'vector-effect': 'non-scaling-stroke' }));
  const span = clockOf.now - clockOf.start;
  const labels = [1, 2, 3, 4].map((index) => {
    const node = h('span', { class: 'ruler-label' }, `-${duration((span * index) / 4 / 1000)}`);
    node.style.setProperty('--at', `${index * 25}%`);
    return node;
  });
  return h('div', { class: 'ruler', role: 'img', 'aria-label': `Time ruler of the last ${window.label.toLowerCase()}: ${plural(clockOf.stamped.length, 'timed record')}, now at the top.` },
    s('svg', { class: 'ruler-ticks', viewBox: '0 0 24 1000', preserveAspectRatio: 'none', 'aria-hidden': 'true', focusable: 'false' }, scale, ticks), ...labels);
}

function liveClock() {
  const node = h('span', { class: 'hud-clock', id: 'stage-clock' }, new Date().toLocaleTimeString([], { hour12: false }));
  if (!liveClock.timer) {
    liveClock.timer = setInterval(() => {
      const target = document.getElementById('stage-clock');
      if (!target) {
        clearInterval(liveClock.timer);
        liveClock.timer = 0;
        return;
      }
      target.textContent = new Date().toLocaleTimeString([], { hour12: false });
    }, 1000);
  }
  return node;
}

function attentionColumn(ctx, causes, scope) {
  const total = causes.reduce((sum, cause) => sum + cause.count, 0);
  const sum = (kinds) => causes.filter((cause) => kinds.includes(cause.kind)).reduce((value, cause) => value + cause.count, 0);
  const minis = [['Blocking', sum(['blocking']), 'blocking'], ['Awaiting you', sum(['awaiting']), 'attention'], ['Failed', sum(['failed']), 'negative'], ['Budget', sum(['budget']), 'attention']];
  return h('section', { class: 'feed-block', 'aria-labelledby': 'attention-title' },
    h('div', { class: 'feed-head' }, icon('alert', { size: 14 }), h('h2', { class: 'hud-label', id: 'attention-title' }, 'Needs attention'),
      h('button', { class: 'hud-toggle', type: 'button', 'aria-pressed': String(ctx.params.held === '1'), 'aria-keyshortcuts': 'Control+H', on: { click: () => ctx.update({ held: ctx.params.held === '1' ? undefined : '1' }) } }, 'Held only')),
    h('p', { class: 'feed-total' }, h('span', { class: 'feed-figure' }, number(total)), h('span', { class: 'feed-unit' }, total ? `held in ${plural(causes.length, 'cause')}${scope === 'all' ? ' across the project' : ` of ${scope}`}` : 'Nothing blocks and nothing waits for you')),
    h('ul', { class: 'minis', 'aria-label': 'Held by kind' }, minis.map(([label, value, tone]) => h('li', { class: 'mini', data: { tone: value ? tone : null } },
      h('span', { class: 'hud-label' }, h('span', { class: 'scene-dot', data: { tone } }), label), h('span', { class: 'mini-figure' }, number(value))))),
    causes.length ? h('div', { class: 'feed-sub' }, h('h3', { class: 'hud-label' }, 'Causes'), h('span', { class: 'hud-meta' }, plural(causes.length, 'cause'))) : null,
    causes.length ? h('ol', { class: 'causes' }, causes.slice(0, 6).map((cause) => h('li', null,
      h('a', { class: 'cause', href: href(cause.view, cause.params), data: { tone: cause.tone } },
        h('span', { class: 'cause-count' }, number(cause.count)),
        h('span', { class: 'cause-body' },
          h('span', { class: 'cause-title' }, h('span', { class: 'scene-dot', data: { tone: cause.tone } }), cause.title),
          h('span', { class: 'cause-meta' }, h('span', { data: { tone: cause.tone } }, cause.state), ...cause.meta.filter(Boolean).map((part) => h('span', null, part)))),
        cause.age ? h('span', { class: 'cause-age' }, cause.age) : null,
        icon('chevron-right', { size: 14 }))))) : null);
}

function tasksColumn(ctx, data, scope) {
  const per = data.per.filter((entry) => scope === 'all' || entry.demand.id === scope);
  const transitions = data.audit?.transitions ?? [];
  const latest = new Map();
  for (const item of transitions) if (item.entity === 'task' && (!latest.has(`${item.demand}:${item.id}`) || time(item.at) > time(latest.get(`${item.demand}:${item.id}`)))) latest.set(`${item.demand}:${item.id}`, item.at);
  const rows = per.flatMap((entry) => (entry.view?.tasks ?? []).map((task) => ({ task, demand: entry.demand.id, owner: (entry.view?.leases ?? []).find((lease) => lease.task === task.id)?.owner, at: latest.get(`${entry.demand.id}:${task.id}`) })));
  if (!rows.length) return null;
  const selected = LISTS.some((item) => item.id === ctx.params.list) ? ctx.params.list : 'all';
  const shown = rows.filter((row) => selected === 'all' || LIST_STATES[selected].has(row.task.state))
    .sort((left, right) => (HELD_TASK.has(right.task.state) ? 1 : 0) - (HELD_TASK.has(left.task.state) ? 1 : 0) || (time(right.at) || 0) - (time(left.at) || 0));
  const now = Date.now();
  const list = shown.length
    ? h('ol', { class: 'task-rows' }, shown.slice(0, 12).map((row) => h('li', { class: 'task-row' },
      h('span', { class: 'task-state', data: { tone: TASK_TONE[row.task.state] ?? 'core' } }, sentence(row.task.state)),
      h('span', { class: 'task-main' },
        h('span', { class: 'task-title' }, row.task.title),
        h('span', { class: 'task-meta' }, idLink('tasks', { demand: row.demand, task: row.task.id }, row.task.id), scope === 'all' ? h('span', null, row.demand) : null, row.owner ? h('span', null, row.owner) : null)),
      row.at ? h('span', { class: 'cause-age' }, duration(Math.max(0, (now - time(row.at)) / 1000))) : null)))
    : h('p', { class: 'hud-meta feed-empty' }, 'No task in this list.');
  return h('section', { class: 'feed-block', 'aria-labelledby': 'tasks-title' },
    h('div', { class: 'feed-sub' }, h('h2', { class: 'hud-label', id: 'tasks-title' }, 'Tasks'), h('span', { class: 'hud-meta' }, `${Math.min(12, shown.length)} shown of ${number(rows.length)}`)),
    tabs({ label: 'Tasks by state', selected, onSelect: (value) => ctx.update({ list: value === 'all' ? undefined : value }), items: LISTS.map((item) => ({ ...item, count: item.id === 'all' ? rows.length : rows.filter((row) => LIST_STATES[item.id].has(row.task.state)).length })) }),
    tabPanel(selected, list));
}

function wordsList(words, scope) {
  const groups = new Map();
  for (const word of words) groups.set(word.group ?? (word.drill ? 'Demands' : word.view && word.text.startsWith('Source') ? 'Sources' : 'Areas'), [...(groups.get(word.group ?? (word.drill ? 'Demands' : word.view && word.text.startsWith('Source') ? 'Sources' : 'Areas')) ?? []), word]);
  return [...groups].map(([group, items]) => h('li', { class: 'words-group' },
    h('h3', { class: 'hud-label' }, group),
    h('ul', null, items.map((word) => h('li', null,
      h('a', { class: 'link', href: word.drill ? href('overview', { demand: word.drill }) : href(word.view, word.demand ? { demand: word.demand } : scope !== 'all' ? { demand: scope } : {}), data: { view: word.view ?? null, demand: word.drill ?? null } }, word.text),
      word.count ? h('span', { class: 'hud-meta' }, ` ${word.count}`) : null)))));
}

/* Keys of the stage, wired once: Escape steps out of a demand, Ctrl or Cmd H shows only the held. */
let keysWired = false;
function wireKeys() {
  if (keysWired) return;
  keysWired = true;
  addEventListener('keydown', (event) => {
    const now = route();
    if (now.view !== 'overview' || event.defaultPrevented || layerOpen()) return;
    const typing = event.target instanceof HTMLElement && (['INPUT', 'TEXTAREA'].includes(event.target.tagName) || event.target.isContentEditable || event.target.getAttribute('role') === 'combobox');
    if ((event.ctrlKey || event.metaKey) && !event.altKey && event.key.toLowerCase() === 'h') {
      event.preventDefault();
      navigate('overview', { ...now.params, held: now.params.held === '1' ? undefined : '1' }, { replace: true });
      return;
    }
    if (event.key !== 'Escape' || typing || now.params.scope === 'all') return;
    const inside = event.target === document.body || event.target.id === 'main' || event.target.closest?.('.stage');
    if (!inside) return;
    event.preventDefault();
    leave(now.params);
  });
}

function leave(params) {
  navigate('overview', { ...params, scope: 'all', picture: remembered('all') ?? 'cloud', list: undefined });
}

export async function render(ctx) {
  wireKeys();
  const data = await gather(ctx);
  const { params } = ctx;
  const active = data.status.active_demand?.id;
  const focus = data.demands.find((demand) => demand.id === (params.demand ?? active))?.id ?? data.demands[0]?.id ?? null;
  const scope = params.scope === 'all' || !focus ? 'all' : focus;
  const pictures = PICTURES.map((picture) => picture.id);
  const asked = pictures.includes(params.picture) ? params.picture : null;
  const kind = scope === 'all' ? 'all' : 'demand';
  let picture = asked ?? remembered(kind) ?? (scope === 'all' ? 'cloud' : 'rings');
  if (scope === 'all' && picture === 'rings') picture = 'cloud';
  if (!pictures.includes(picture)) picture = scope === 'all' ? 'cloud' : 'rings';
  remember(kind, picture);
  const window = WINDOWS[params.window] ?? WINDOWS.all;
  const windowId = WINDOWS[params.window] ? params.window : 'all';
  const demandFilter = DEMAND_FILTERS[params.only] ? params.only : 'all';
  const held = params.held === '1';

  const allRecords = recordsOf(data, window);
  const keepDemand = (id) => {
    const demand = data.demands.find((item) => item.id === id);
    if (demandFilter === 'open') return !['closed', 'cancelled'].includes(demand?.state);
    if (demandFilter === 'held') return allRecords.some((record) => record.demand === id && record.held);
    return true;
  };
  const records = allRecords.filter((record) => !record.demand || scope !== 'all' || keepDemand(record.demand));
  const filtered = { ...data, per: data.per.filter((entry) => scope !== 'all' || keepDemand(entry.demand.id)) };
  const model = modelOf(filtered, records, scope, window);
  const clockOf = timeline(records.filter((record) => scope === 'all' || record.demand === scope || !record.demand), window);
  const causes = causesOf(filtered, records, scope);
  const info = data.status.project ?? {};
  const focusEntry = data.per.find((entry) => entry.demand.id === scope);
  const heldCount = records.filter((record) => record.held && (scope === 'all' || record.demand === scope)).length;
  const inScope = records.filter((record) => scope === 'all' || record.demand === scope);

  const choose = (next) => {
    const nextScope = next === 'rings' && scope === 'all' ? focus : scope;
    remember(nextScope === 'all' ? 'all' : 'demand', next);
    if (nextScope !== scope) {
      refocus = document.activeElement?.closest?.('.stage') !== null;
      navigate('overview', { ...params, scope: undefined, demand: nextScope, picture: next });
      return;
    }
    ctx.update({ picture: next });
  };
  const stage = stageField();
  stage.configure({
    onDrill: (demand) => {
      refocus = document.activeElement?.closest?.('.stage') !== null;
      navigate('overview', { ...params, scope: undefined, demand, picture: remembered('demand') === 'brain' ? 'rings' : remembered('demand') ?? 'rings', list: undefined });
    },
    onOpen: (view, extra) => navigate(view, { ...(scope !== 'all' ? { demand: scope } : params.demand ? { demand: params.demand } : {}), ...extra }),
    onEscape: () => { if (scope !== 'all') leave(params); },
    onCamera: ({ yaw, pitch, zoom, flat }) => {
      const readout = document.getElementById('stage-readout');
      if (readout) readout.textContent = `Yaw ${yaw}°  Pitch ${pitch}°`;
      const level = document.getElementById('stage-zoom');
      if (level) level.textContent = `${zoom}%`;
      for (const button of document.querySelectorAll('[data-flat-choice]')) button.setAttribute('aria-pressed', String((button.dataset.flatChoice === '2d') === flat));
    },
  }, `${PICTURES.find((item) => item.id === picture).name} of ${scope === 'all' ? `${plural(model.demands.length, 'demand')}` : scope}: ${plural(inScope.length, 'record')}, ${number(heldCount)} held. ${PICTURES.find((item) => item.id === picture).meaning}`);
  const words = stage.show(model, { picture, held });
  const corner = stage.meta;
  if (refocus) {
    refocus = false;
    requestAnimationFrame(() => stage.focusMap());
  }

  setDockStage({
    picture, pictures: PICTURES, onPicture: choose,
    held, onHeld: (value) => ctx.update({ held: value ? '1' : undefined }),
    demandFilter, demandFilters: DEMAND_FILTERS, onDemandFilter: (value) => ctx.update({ only: value === 'all' ? undefined : value }),
    windowId, windows: Object.fromEntries(Object.entries(WINDOWS).map(([id, item]) => [id, item.label])), onWindow: (value) => ctx.update({ window: value === 'all' ? undefined : value }),
    filtersLabel: `${scope === 'all' ? (demandFilter === 'all' ? 'All' : sentence(demandFilter)) : scope} · ${window.label}`,
    context: scope === 'all' ? `All demands · ${number(model.demands.length)} on map · ${number(inScope.length)} records` : `${scope} · ${focusEntry?.demand.title ?? ''}`,
    demandsCount: scope === 'all' ? plural(model.demands.length, 'demand') : scope,
    recordsTotal: held ? `${number(heldCount)} of ${number(inScope.length)}` : `All ${number(inScope.length)}`,
  });

  const title = h('h1', { class: 'stage-title', id: 'view-title', tabindex: '-1' },
    scope === 'all'
      ? [h('span', { class: 'stage-title-root' }, info.name ?? 'Project'), h('span', { class: 'stage-title-sep', 'aria-hidden': 'true' }, '/'), h('span', null, 'All demands')]
      : [h('a', { class: 'stage-title-root', href: href('overview', { ...params, scope: 'all', picture: remembered('all') ?? 'cloud', list: undefined }) }, info.name ?? 'Project'), h('span', { class: 'stage-title-sep', 'aria-hidden': 'true' }, '/'), h('span', null, focusEntry?.demand.title ?? scope)]);
  const meta = scope === 'all'
    ? [h('span', null, plural(model.demands.length, 'demand')), h('span', null, plural(inScope.length, 'record')), h('span', { data: { tone: heldCount ? 'hold' : null } }, `${number(heldCount)} held`), data.status.branch ? h('span', null, data.status.branch) : null]
    : [h('span', null, h('span', { class: 'scene-dot', data: { tone: model.demands.find((item) => item.id === scope)?.tone } }), scope),
      h('span', { data: { tone: model.demands.find((item) => item.id === scope)?.tone } }, sentence(focusEntry?.demand.state ?? '')),
      h('span', null, plural((focusEntry?.view?.tasks ?? []).length, 'task')),
      h('span', { data: { tone: heldCount ? 'hold' : null } }, `${number(heldCount)} held`),
      h('a', { class: 'hud-escape', href: href('overview', { ...params, scope: 'all', picture: remembered('all') ?? 'cloud', list: undefined }) }, h('kbd', { class: 'kbd' }, 'Esc'), 'All demands')];
  const wordList = h('ul', { class: 'words', id: 'stage-words' }, wordsList(words, scope));
  const listPanel = h('div', { class: 'stage-words', id: 'stage-words-panel', hidden: !listOpen }, h('h2', { class: 'hud-label' }, `${PICTURES.find((item) => item.id === picture).name} as a list`), wordList);
  const listToggle = h('button', {
    class: 'hud-button', type: 'button', 'aria-expanded': String(listOpen), 'aria-controls': 'stage-words-panel',
    on: { click: (event) => { listOpen = !listOpen; listPanel.hidden = !listOpen; event.currentTarget.setAttribute('aria-expanded', String(listOpen)); } },
  }, icon('list', { size: 14 }), 'List');
  const live = connectionState();
  const rail = h('div', { class: 'stage-rail hud' },
    h('p', { class: 'hud-live', data: { state: live } }, h('span', { class: 'scene-dot', data: { tone: live === 'live' ? 'positive' : live === 'offline' ? 'negative' : 'attention' } }), h('span', { class: 'hud-label' }, live === 'live' ? 'Live' : sentence(live ?? 'offline')), liveClock()),
    ruler(clockOf, window),
    h('div', { class: 'hud-stack', role: 'group', 'aria-label': 'Projection' },
      ['3d', '2d'].map((choice) => h('button', { class: 'hud-key', type: 'button', 'aria-pressed': String((choice === '2d') === stage.flat), data: { flatChoice: choice }, on: { click: () => stage.setFlat(choice === '2d') } }, choice.toUpperCase()))),
    h('div', { class: 'hud-stack', role: 'group', 'aria-label': 'Zoom' },
      h('button', { class: 'hud-key', type: 'button', 'aria-label': 'Zoom in', on: { click: () => stage.zoomBy(1.15) } }, icon('plus', { size: 14 })),
      h('span', { class: 'hud-meta', id: 'stage-zoom' }, `${Math.round(stage.zoom * 100)}%`),
      h('button', { class: 'hud-key', type: 'button', 'aria-label': 'Zoom out', on: { click: () => stage.zoomBy(1 / 1.15) } }, icon('minus', { size: 14 })),
      h('button', { class: 'hud-key', type: 'button', 'aria-label': 'Reset the camera', on: { click: () => stage.reset() } }, icon('reset', { size: 14 }))),
    h('p', { class: 'hud-meta hud-readout', id: 'stage-readout' }, `Yaw ${stage.dataset.yaw ?? 0}°  Pitch ${stage.dataset.pitch ?? 0}°`));

  const section = h('section', {
    class: 'stage', 'aria-labelledby': 'view-title', data: { scope: scope === 'all' ? 'all' : 'demand', picture },
    on: {
      keydown: (event) => {
        const index = Number(event.key) - 1;
        if (event.ctrlKey || event.metaKey || event.altKey || !(index >= 0 && index < PICTURES.length)) return;
        if (event.target instanceof HTMLElement && ['INPUT', 'TEXTAREA'].includes(event.target.tagName)) return;
        event.preventDefault();
        choose(PICTURES[index].id);
      },
    },
  },
  stage,
  h('header', { class: 'stage-head hud' },
    h('div', { class: 'stage-title-row' }, title, h('div', { class: 'stage-head-actions' }, listToggle, exportActions('Overview'))),
    h('p', { class: 'hud-meta stage-meta' }, ...meta.filter(Boolean))),
  h('ul', { class: 'stage-chips hud', 'aria-label': 'Readings' }, chipsOf(filtered, records, scope, clockOf)),
  rail,
  corner.length ? h('p', { class: 'stage-corner hud' }, corner.map((line) => h('span', null, line))) : null,
  h('aside', { class: 'stage-feed hud', 'aria-label': scope === 'all' ? 'What needs attention in the project' : `What needs attention in ${scope}` },
    attentionColumn(ctx, causes, scope), tasksColumn(ctx, filtered, scope)),
  listPanel);

  return [section, ...lowerPanels(ctx, data)];
}

/* Below the stage: what happened, how long each phase took, every demand. */
function lowerPanels(ctx, data) {
  const events = recentEvents();
  const entries = data.demands.map((demand) => data.byDemand.get(demand.id));
  const phaseColumns = PHASE_ORDER.filter((phase) => entries.some((entry) => (entry?.phases ?? []).some((item) => item.state === phase && item.seconds > 0)));
  const heat = data.metricsServed && phaseColumns.length
    ? heatGrid({
      caption: 'Time each demand spent in each phase', columns: phaseColumns.map((phase) => sentence(phase)), format: duration,
      rows: data.demands.map((demand, index) => ({ label: demand.id, cells: phaseColumns.map((phase) => (entries[index]?.phases ?? []).filter((item) => item.state === phase).reduce((sum, item) => sum + (item.seconds ?? 0), 0)) })),
    })
    : h('p', { class: 'muted small' }, data.metricsServed ? 'No phase has recorded time yet.' : 'Metrics are not served, so time per phase is unknown.');
  const views = new Map(data.per.map((entry) => [entry.demand.id, entry.view]));
  const demandTable = table({
    caption: `${plural(data.demands.length, 'demand')} of ${data.status.project?.name ?? 'the project'}, newest last`,
    rows: data.demands, rowKey: (demand) => demand.id,
    tone: (demand) => (failingGates(views.get(demand.id)).some((gate) => gate.enforcement === 'blocking') ? 'negative' : null),
    columns: [
      { label: 'Demand', cell: (demand) => h('span', { class: 'stack-tight' }, idLink('overview', { demand: demand.id }, demand.id), demand.id === data.status.active_demand?.id ? h('span', { class: 'label' }, 'Active') : null) },
      { label: 'Title', wrap: true, cell: (demand) => h('span', null, demand.title, h('span', { class: 'muted small' }, classification(demand))) },
      {
        label: 'Workflow', cell: (demand) => {
          const failing = failingGates(views.get(demand.id)).some((gate) => gate.enforcement === 'blocking');
          return h('div', { class: 'stack-tight rail-cell' }, status(demand.state, { tone: failing ? 'negative' : undefined }), phaseRail({ workflow: demand.workflow, state: demand.state, failing, compact: true }));
        },
      },
      { label: 'Tasks', num: true, cell: (demand) => (data.byDemand.get(demand.id) ? `${number(data.byDemand.get(demand.id).tasks?.done ?? 0)} / ${number(data.byDemand.get(demand.id).tasks?.total ?? 0)}` : h('span', { class: 'muted' }, 'n/a')) },
      { label: 'Delivery', cell: (demand) => status(demand.delivery, { tone: demand.delivery === 'not-started' ? 'neutral' : undefined }) },
      { label: 'Spent', num: true, cell: (demand) => (data.byDemand.get(demand.id) ? usd(data.byDemand.get(demand.id).budget?.spent_usd ?? 0) : h('span', { class: 'muted' }, 'n/a')) },
    ],
  });
  const activity = events.length
    ? h('ol', { class: 'feed' }, events.slice(0, 12).map((event) => h('li', { class: 'feed-line' },
      h('time', { class: 'feed-time', datetime: event.at }, clock(event.at)), h('span', { class: 'feed-event' }, event.event),
      event.demand ? link('tasks', { demand: event.demand, task: event.task }, [event.demand, event.task].filter(Boolean).join(' ')) : null)))
    : empty(ctx.snapshot ? 'A report has no live activity.' : 'Waiting for the runtime.', ctx.snapshot ? null : 'Lifecycle events appear here as the agent works: tasks started, verified, gates evaluated.');
  return [
    h('div', { class: 'split-even' },
      panel({ title: 'Live activity', aside: h('a', { class: 'link', href: href('audit') }, 'Audit'), body: activity }),
      panel({ title: 'Time in phase', aside: h('span', { class: 'micro' }, 'Brighter is longer'), body: heat })),
    data.demands.length ? panel({ title: 'Demands', flush: true, body: demandTable }) : empty('No demand yet.', 'A demand appears here once the agent opens one with asdd demand new.', { label: 'Check the environment', view: 'environment' }),
  ];
}

// classification reads ", feature development, M" once a demand is classified, and nothing before.
function classification(demand) {
  const parts = [demand.type ? sentence(demand.type).toLowerCase() : '', demand.complexity ?? ''].filter(Boolean);
  return parts.length ? ` ${parts.join(', ')}` : '';
}

