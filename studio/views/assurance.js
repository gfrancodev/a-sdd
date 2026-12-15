// Quality and Security share one shape: the capabilities of the area, the evidence the demand
// produced with them, and the gates that judge them.

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { number, sentence } from '../core/format.js';
import { pageHead, panel, facts, table, status, unavailable, empty } from '../components/ui.js';
import { inlineCode } from '../components/code.js';
import { demandScope, exportActions } from './shared.js';
import { evidenceList } from './evidence.js';

const categoryOf = (capabilities, id) => capabilities.get(id)?.category ?? String(id ?? '').split('.')[0];

/** area: { title, lede, view, includes(category) } */
export async function renderArea(ctx, area) {
  const [scope, capabilityAnswer, gateAnswer] = await Promise.all([demandScope(ctx), ctx.attempt(paths.capabilities), ctx.attempt(paths.gates)]);
  const capabilities = new Map((capabilityAnswer.ok ? capabilityAnswer.value.capabilities ?? [] : []).map((item) => [item.id, item]));
  const mine = [...capabilities.values()].filter((item) => area.includes(item.category));
  const gates = (gateAnswer.ok ? gateAnswer.value.gates ?? [] : []).filter((gate) => area.gate(gate.id));
  const head = pageHead({ eyebrow: 'Controls', title: area.title, lede: area.lede, actions: exportActions(area.title) });
  let records = [];
  let evidenceNode = empty('No demand yet.');
  if (scope.demand) {
    const answer = await ctx.attempt(paths.evidence(scope.demand.id));
    evidenceNode = unavailable(answer, 'The evidence list');
    if (answer.ok) {
      records = (answer.value.evidence ?? []).filter((record) => record.capability && area.includes(categoryOf(capabilities, record.capability)))
        .sort((left, right) => String(right.started_at).localeCompare(String(left.started_at)));
      evidenceNode = records.length ? evidenceList(ctx, records, { demand: scope.demand.id, view: 'evidence' }) : empty(`No ${area.title.toLowerCase()} evidence for ${scope.demand.id} yet.`);
    }
  }
  const failed = records.filter((record) => record.status === 'failed').length;
  const unresolved = mine.filter((item) => !item.resolved).length;
  return [
    head,
    scope.context,
    facts([
      { label: 'Capabilities', value: number(mine.length), note: `${number(unresolved)} without a provider`, tone: unresolved ? 'attention' : null },
      { label: 'Evidence records', value: number(records.length) },
      { label: 'Failed', value: number(failed), tone: failed ? 'negative' : 'positive' },
      { label: 'Gates', value: number(gates.length), note: `${number(gates.filter((gate) => gate.status === 'failed').length)} failing` },
    ]),
    h('div', { class: 'split' },
      panel({ title: 'Evidence of the demand', flush: true, body: evidenceNode }),
      panel({
        title: 'Gates', flush: true,
        body: gates.length ? h('ul', { class: 'ledger', data: { gutter: 'none' } }, gates.map((gate) => h('li', { data: { tone: gate.status === 'failed' ? 'negative' : null } },
          h('div', { class: 'ledger-body' }, h('span', null, gate.title), h('span', { class: 'refs' }, ` ${gate.id}`)),
          gate.status ? status(gate.status) : h('span', { class: 'muted small' }, 'Not evaluated')))) : empty('No gate in this area.'),
      })),
    panel({
      title: 'Capabilities and their providers', flush: true,
      body: capabilityAnswer.ok ? table({
        caption: `${area.title} capabilities and the command or tool that provides each`,
        rows: mine,
        tone: (item) => (item.resolved ? null : 'attention'),
        columns: [
          { label: 'Capability', cell: (item) => h('span', { class: 'id' }, item.id) },
          { label: 'Category', cell: (item) => sentence(item.category) },
          { label: 'Provider', cell: (item) => (item.resolved ? (Array.isArray(item.command) ? inlineCode(item.command.join(' '), 'shell') : h('span', { class: 'code' }, item.provider)) : status('unresolved', { label: 'No provider' })) },
          { label: 'Origin', cell: (item) => h('span', { class: 'tag' }, item.origin ?? 'unknown') },
        ],
      }) : h('div', { class: 'panel-body' }, unavailable(capabilityAnswer, 'The capability list')),
    }),
  ];
}
