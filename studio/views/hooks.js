// Hooks: what runs on each lifecycle event, in which order, whether it can block, and the
// evidence its last runs left.

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { number, sentence } from '../core/format.js';
import { pageHead, panel, facts, table, status, field, select } from '../components/ui.js';
import { exportActions } from './shared.js';

export async function render(ctx) {
  const answer = await ctx.load(paths.hooks);
  const hooks = [...(answer.hooks ?? [])].sort((left, right) => left.event.localeCompare(right.event) || left.order - right.order);
  const events = [...new Set(hooks.map((hook) => hook.event))];
  const scope = events.map((event) => event.split('.')[0]).filter((value, index, list) => list.indexOf(value) === index);
  const wanted = ctx.params.scope ?? '';
  const visible = hooks.filter((hook) => !wanted || hook.event.startsWith(`${wanted}.`));
  const selected = ctx.params.id;
  return [
    pageHead({ eyebrow: 'Controls', title: 'Hooks', lede: 'Deterministic steps the runtime runs on lifecycle events. A blocking hook that fails stops the action that triggered it.', actions: exportActions('Hooks') }),
    facts([
      { label: 'Hooks', value: number(hooks.length), note: `${number(events.length)} events` },
      { label: 'Blocking', value: number(hooks.filter((hook) => hook.blocking).length) },
      { label: 'Disabled', value: number(hooks.filter((hook) => !hook.enabled).length), tone: hooks.some((hook) => !hook.enabled) ? 'attention' : null },
      { label: 'From the project', value: number(hooks.filter((hook) => hook.origin !== 'plugin').length) },
    ]),
    h('div', { class: 'toolbar' }, field('Lifecycle scope', select([['', 'All events'], ...scope.map((value) => [value, sentence(value)])], wanted, (value) => ctx.update({ scope: value || undefined })))),
    panel({
      title: 'Hooks by event', flush: true,
      body: table({
        caption: 'Hooks in the order they run for each event',
        rows: visible,
        rowKey: (hook) => hook.id,
        tone: (hook) => (hook.id === selected ? 'attention' : !hook.enabled ? 'hold' : null),
        columns: [
          { label: 'Event', cell: (hook) => h('span', { class: 'code' }, hook.event) },
          { label: 'Order', num: true, cell: (hook) => hook.order },
          { label: 'Hook', cell: (hook) => h('span', { class: 'id', id: `hook-${hook.id}` }, hook.id) },
          { label: 'Runs', cell: (hook) => h('span', { class: 'refs' }, (hook.capabilities ?? []).map((capability) => h('span', null, capability))) },
          { label: 'Effect', cell: (hook) => (hook.blocking ? status('blocking', { tone: 'hold', label: 'Blocking' }) : status('advisory', { tone: 'neutral', label: 'Advisory' })) },
          { label: 'Enabled', cell: (hook) => (hook.enabled ? 'Yes' : status('disabled', { tone: 'attention', label: 'Disabled' })) },
          { label: 'Origin', cell: (hook) => h('span', { class: 'tag' }, hook.origin) },
        ],
      }),
    }),
  ];
}
