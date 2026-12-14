// Environment: what the machine, the harness and the project have, what is missing, and what to
// run about it (asdd doctor). A missing tool is reported, never installed silently.

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { number, sentence } from '../core/format.js';
import { pageHead, panel, facts, table, status, unavailable, field, select } from '../components/ui.js';
import { exportActions } from './shared.js';

const ORDER = ['failed', 'warning', 'passed'];
const rank = (check) => (Number(!check.blocking) * 10) + Math.max(ORDER.indexOf(check.status), 0);

export async function render(ctx) {
  const head = pageHead({ eyebrow: 'Platform', title: 'Environment', lede: 'What this machine, the harness and the project have. A missing tool is reported with the step that fixes it, never installed silently.', actions: exportActions('Environment') });
  const answer = await ctx.attempt(paths.environment);
  if (!answer.ok) return [head, unavailable(answer, 'The environment diagnosis'), h('p', { class: 'small muted' }, 'Run asdd doctor in the project for the same diagnosis.')];
  const diagnosis = answer.value;
  const checks = [...(diagnosis.checks ?? [])].sort((left, right) => rank(left) - rank(right) || left.id.localeCompare(right.id));
  const group = ctx.params.group ?? '';
  const groups = [...new Set(checks.map((check) => check.group))];
  const visible = checks.filter((check) => !group || check.group === group);
  return [
    head,
    facts([
      { label: 'Health', value: diagnosis.healthy ? 'Healthy' : 'Blocked', tone: diagnosis.healthy ? 'positive' : 'negative', note: diagnosis.healthy ? 'nothing blocks the agent' : 'a blocking check failed' },
      { label: 'Passed', value: number(diagnosis.passed), tone: 'positive' },
      { label: 'Warnings', value: number(diagnosis.warnings), tone: diagnosis.warnings ? 'attention' : null },
      { label: 'Failed', value: number(diagnosis.failed), tone: diagnosis.failed ? 'negative' : null },
    ]),
    h('div', { class: 'toolbar' },
      field('Group', select([['', 'Every group'], ...groups.map((value) => [value, sentence(value)])], group, (value) => ctx.update({ group: value || undefined })))),
    panel({
      title: 'Checks', aside: `${number(visible.length)} shown`, flush: true,
      body: table({
        caption: 'Checks of asdd doctor, blocking and failing ones first',
        rows: visible,
        rowKey: (check) => check.id,
        tone: (check) => ({ failed: check.blocking ? 'negative' : 'attention', warning: 'attention' })[check.status] ?? null,
        columns: [
          { label: 'Check', cell: (check) => h('span', { class: 'id' }, check.id) },
          { label: 'Group', cell: (check) => sentence(check.group) },
          { label: 'Result', cell: (check) => status(check.status, { tone: { warning: 'attention' }[check.status] }) },
          { label: 'Blocking', cell: (check) => (check.blocking ? status('blocking', { tone: 'hold', label: 'Blocking' }) : 'No') },
          { label: 'Observed', wrap: true, cell: (check) => check.observed },
          { label: 'Remedy', wrap: true, cell: (check) => (check.remedy ? h('span', { class: 'small' }, check.remedy) : h('span', { class: 'muted' }, 'None needed')) },
        ],
      }),
    }),
  ];
}
