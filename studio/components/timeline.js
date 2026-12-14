// Things that happened, in time order, grouped by day.

import { h } from '../core/dom.js';
import { clock, day } from '../core/format.js';
import { mark } from './ui.js';

/** items: [{ at, tone, body, key }] newest first. */
export function timeline(items, { label = 'Timeline' } = {}) {
  const rows = [];
  let current = '';
  for (const item of items) {
    const itemDay = day(item.at);
    if (itemDay !== current) {
      current = itemDay;
      rows.push(h('li', { class: 'timeline-day' }, h('time', { datetime: itemDay }, itemDay || 'Undated')));
    }
    rows.push(h('li', { data: { key: item.key } },
      h('time', { datetime: item.at }, clock(item.at)),
      mark(item.tone ?? 'neutral'),
      h('div', { class: 'ledger-body' }, item.body)));
  }
  return h('ol', { class: 'timeline', 'aria-label': label }, rows);
}
