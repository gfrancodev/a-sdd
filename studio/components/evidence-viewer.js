// One evidence record in full: what ran, its result, on which revision, and the stored output.

import { h } from '../core/dom.js';
import { href } from '../core/router.js';
import { stamp, duration, sentence } from '../core/format.js';
import { kv, status } from './ui.js';
import { codeBlock, inlineCode, guessLanguage } from './code.js';

const KNOWN = new Set(['id', 'type', 'status', 'event', 'hook', 'capability', 'exit_code', 'started_at', 'revision', 'tree_state',
  'summary', 'output', 'stdout', 'stderr', 'command', 'task', 'subject', 'authority', 'duration_ms', 'attempt', 'criteria']);

export function evidenceViewer(record, { demand, criteria = [] } = {}) {
  const output = record.output ?? [record.stdout, record.stderr].filter(Boolean).join('\n');
  const extra = Object.entries(record).filter(([key, value]) => !KNOWN.has(key) && value !== null && typeof value !== 'object');
  return h('div', { class: 'stack' },
    h('div', { class: 'cluster' }, h('span', { class: 'id' }, record.id), status(record.status),
      record.type ? h('span', { class: 'tag' }, record.type) : null),
    h('p', { class: 'evidence-summary' }, record.summary || 'No summary was recorded.'),
    kv([
      ['Capability', record.capability ? h('span', { class: 'code' }, record.capability) : ''],
      ['Hook', record.hook ? h('a', { class: 'link code', href: href('hooks', { id: record.hook }) }, record.hook) : ''],
      ['Event', record.event ? h('span', { class: 'code' }, record.event) : ''],
      ['Task', record.task ? h('a', { class: 'link id', href: href('tasks', { demand, task: record.task }) }, record.task) : ''],
      ['Subject', record.subject ?? ''],
      ['Authority', record.authority ?? ''],
      ['Command', record.command ? inlineCode(Array.isArray(record.command) ? record.command.join(' ') : String(record.command), 'shell') : ''],
      ['Exit code', record.exit_code ?? ''],
      ['Started', record.started_at ? stamp(record.started_at) : ''],
      ['Duration', record.duration_ms !== undefined ? duration(record.duration_ms / 1000) : ''],
      ['Revision', record.revision ? h('span', { class: 'code' }, record.revision) : ''],
      ['Working tree', record.tree_state ? sentence(record.tree_state) : ''],
      ['Proves', criteria.length ? h('span', { class: 'refs' }, criteria.map((item) => h('span', null, item))) : ''],
      ...extra.map(([key, value]) => [sentence(key), String(value)]),
    ]),
    output ? h('div', { class: 'stack-tight' }, h('h3', { class: 'label' }, 'Stored output'), codeBlock(output, { label: 'Stored output', language: guessLanguage(output) === 'text' ? 'text' : undefined, tone: record.status === 'failed' ? 'negative' : null }))
      : h('p', { class: 'small muted' }, 'The runtime stored no output for this record.'));
}
