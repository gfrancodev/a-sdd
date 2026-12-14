// Harnesses: which coding agents are installed, how A-SDD integrates with each, and what each
// can enforce. asdd doctor joins the adapters of the plugin with what harness discovery recorded;
// a runtime older than that list shows the discovery checks only.

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { number, sentence } from '../core/format.js';
import { pageHead, panel, facts, table, status, unavailable, notice, kv } from '../components/ui.js';
import { exportActions } from './shared.js';

export async function render(ctx) {
  const head = pageHead({ eyebrow: 'Platform', title: 'Harnesses', lede: 'One plugin source, packaged natively for each harness. Where a harness cannot enforce a control, the runtime says so.', actions: exportActions('Harnesses') });
  const answer = await ctx.attempt(paths.environment);
  if (!answer.ok) return [head, unavailable(answer, 'The environment diagnosis')];
  const harnesses = answer.value.harnesses ?? [];
  const checks = (answer.value.checks ?? []).filter((check) => check.group === 'harness');
  const findings = panel({
    title: 'Harness discovery',
    body: checks.length ? kv(checks.map((check) => [h('span', { class: 'id' }, check.id), h('span', { class: 'stack-tight' }, status(check.status, { tone: { warning: 'attention' }[check.status] }), h('span', null, check.observed), check.remedy ? h('span', { class: 'small muted' }, check.remedy) : null)])) : h('p', { class: 'muted' }, 'The diagnosis has no harness check.'),
  });
  if (!harnesses.length) {
    return [head, notice({ tone: 'neutral', title: 'This server does not list harnesses one by one.', body: 'asdd doctor reports whether harness discovery ran; the list of harnesses and what each enforces appears here when the diagnosis carries it.' }), findings];
  }
  return [
    head,
    facts([
      { label: 'Detected', value: `${number(harnesses.filter((item) => item.detected).length)} / ${number(harnesses.length)}` },
      { label: 'Validated locally', value: number(harnesses.filter((item) => item.verification === 'validated-locally').length) },
      { label: 'With limitations', value: number(harnesses.filter((item) => item.limitations?.length).length), tone: harnesses.some((item) => item.limitations?.length) ? 'attention' : null },
    ]),
    panel({
      title: 'Harnesses', flush: true,
      body: table({
        caption: 'Harnesses known to the plugin',
        rows: [...harnesses].sort((left, right) => Number(right.detected) - Number(left.detected)),
        columns: [
          { label: 'Harness', cell: (item) => h('span', null, item.name, h('span', { class: 'id muted' }, ` ${item.id}`)) },
          { label: 'Detected', cell: (item) => status(item.detected ? 'detected' : 'absent', { tone: item.detected ? 'positive' : 'neutral', label: item.detected ? `Detected${item.version ? ` ${item.version}` : ''}` : 'Not found' }) },
          { label: 'Integration', cell: (item) => h('span', { class: 'stack-tight' }, h('span', { class: 'code' }, item.integration), h('span', { class: 'small muted' }, sentence(item.verification ?? ''))) },
          { label: 'Enforces', cell: (item) => h('span', { class: 'refs' }, (item.enforces ?? []).map((value) => h('span', null, value))) },
          { label: 'Cannot enforce', cell: (item) => (item.missing?.length ? h('span', { class: 'refs' }, item.missing.map((value) => h('span', null, value))) : h('span', { class: 'muted' }, 'Nothing')) },
          { label: 'Limitations', wrap: true, cell: (item) => (item.limitations?.length ? h('span', { class: 'stack-tight small' }, item.limitations.map((value) => h('span', null, value))) : h('span', { class: 'muted' }, 'None reported')) },
        ],
      }),
    }),
    findings,
  ];
}
