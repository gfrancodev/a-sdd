// Audit: transitions, evidence and lifecycle events in time order, newest first.

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { number, sentence } from '../core/format.js';
import { toneOf } from '../core/status.js';
import { recentEvents } from '../core/events.js';
import { pageHead, panel, field, select, notice, idLink, empty } from '../components/ui.js';
import { timeline } from '../components/timeline.js';
import { exportActions } from './shared.js';

const LIMIT = 300;

export async function render(ctx) {
  const list = await ctx.load(paths.demands);
  const demands = list.demands ?? [];
  const wantedDemand = ctx.params.demand ?? '';
  const kind = ctx.params.kind ?? '';
  const [audit, ...evidenceAnswers] = await Promise.all([
    ctx.attempt(paths.audit),
    ...demands.filter((demand) => !wantedDemand || demand.id === wantedDemand).map((demand) => ctx.attempt(paths.evidence(demand.id)).then((answer) => ({ demand: demand.id, answer }))),
  ]);
  const items = [];
  if (audit.ok) {
    for (const item of audit.value.transitions ?? []) {
      items.push({
        kind: 'transition', at: item.at, demand: item.demand, key: `t${item.sequence}`, tone: toneOf(item.to),
        body: [h('span', { class: 'id' }, item.id), ` ${item.entity} `, item.from ? `${sentence(item.from).toLowerCase()} to ` : 'created as ', h('span', { class: 'strong' }, sentence(item.to).toLowerCase()),
          h('span', { class: 'muted' }, ` by ${item.actor}${item.transition ? `, ${item.transition}` : ''}`)],
      });
    }
    for (const item of audit.value.events ?? []) {
      items.push({ kind: 'event', at: item.at, demand: item.demand, key: `e${item.sequence}`, tone: 'neutral', body: [h('span', { class: 'code' }, item.event), item.task ? ` ${item.task}` : ''] });
    }
  }
  // A live event the log already holds is shown once, from the log.
  const logged = new Set((audit.ok ? audit.value.events ?? [] : []).map((item) => item.sequence));
  for (const event of recentEvents().filter((item) => !logged.has(item.sequence))) {
    items.push({ kind: 'event', at: event.at, demand: event.demand, key: `l${event.sequence}`, tone: 'active', body: [h('span', { class: 'code' }, event.event), event.task ? ` ${event.task}` : '', h('span', { class: 'muted' }, ' live')] });
  }
  for (const { demand, answer } of evidenceAnswers) {
    if (!answer.ok) continue;
    for (const record of answer.value.evidence ?? []) {
      items.push({
        kind: 'evidence', at: record.started_at, demand, key: `v${demand}${record.id}`, tone: toneOf(record.status),
        body: [idLink('evidence', { demand, id: record.id }, record.id), ` ${record.summary ?? record.type}`, h('span', { class: 'muted' }, ` ${record.capability ?? record.type}`)],
      });
    }
  }
  const visible = items.filter((item) => (!wantedDemand || item.demand === wantedDemand) && (!kind || item.kind === kind))
    .sort((left, right) => String(right.at).localeCompare(String(left.at)) || right.key.localeCompare(left.key));
  return [
    pageHead({ eyebrow: 'Controls', title: 'Audit', lede: 'Everything the runtime recorded, newest first: state transitions, evidence and lifecycle events.', actions: exportActions('Audit') }),
    audit.ok ? null : notice({ title: 'Transitions are not available from this server.', body: 'This audit shows evidence and the events received since the page opened.' }),
    h('div', { class: 'toolbar' },
      field('Demand', select([['', 'All demands'], ...demands.map((demand) => [demand.id, demand.id])], wantedDemand, (value) => ctx.update({ demand: value || undefined }))),
      field('Kind', select([['', 'Everything'], ['transition', 'Transitions'], ['evidence', 'Evidence'], ['event', 'Events']], kind, (value) => ctx.update({ kind: value || undefined }))),
      h('p', { class: 'toolbar-count', role: 'status' }, visible.length > LIMIT ? `Newest ${LIMIT} of ${number(visible.length)}` : `${number(visible.length)} entries`)),
    panel({ title: 'History', flush: true, body: visible.length ? timeline(visible.slice(0, LIMIT), { label: 'Audit history' }) : empty('Nothing recorded yet.', 'Transitions and evidence appear here as the agent works.', { label: 'See the live activity on the overview', view: 'overview' }) }),
  ];
}
