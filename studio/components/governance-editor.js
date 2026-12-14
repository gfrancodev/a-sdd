// The effective policies with the layer each value came from. Read only by contract: a value
// changes by answering its question or with the command line, never here.

import { h } from '../core/dom.js';
import { sentence } from '../core/format.js';
import { status, table } from './ui.js';

const LAYER_ORDER = ['plugin', 'profile', 'organization', 'repository', 'project', 'user', 'local', 'demand'];

export const domainOf = (policy) => policy.id.split('.')[0];

export function layerRank(layer) {
  const index = LAYER_ORDER.indexOf(layer);
  return index === -1 ? LAYER_ORDER.length : index;
}

/** policies: items of GET /governance. */
export function policyTable(policies, { caption }) {
  return table({
    caption,
    rows: policies,
    rowKey: (policy) => policy.id,
    tone: (policy) => (policy.status === 'conflicting' ? 'negative' : policy.status === 'unresolved' ? 'attention' : null),
    columns: [
      { label: 'Policy', cell: (policy) => h('span', { class: 'id' }, policy.id) },
      { label: 'Value', cell: (policy) => h('span', { class: 'value' }, String(policy.value ?? '')) },
      { label: 'Came from', cell: (policy) => h('span', { class: 'tag', title: 'layer that set the effective value' }, policy.layer ?? 'unknown') },
      { label: 'Status', cell: (policy) => status(policy.status) },
      { label: 'Type', cell: (policy) => h('span', { class: 'muted' }, policy.type ?? '') },
      {
        label: 'Guard',
        cell: (policy) => [policy.protected ? 'protected' : '', policy.locked ? 'locked' : ''].filter(Boolean).map(sentence).join(', ') || h('span', { class: 'muted' }, 'none'),
      },
    ],
  });
}
