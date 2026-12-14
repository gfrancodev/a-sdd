// Primitives every view composes: page head, panel, facts, ledger, table, notice, status.
// They only build DOM; the look lives in styles/components.css.

import { h, s, uid } from '../core/dom.js';
import { toneOf } from '../core/status.js';
import { sentence, number } from '../core/format.js';
import { href } from '../core/router.js';
import { icon } from './icons.js';
import { selectMenu, slideIndicator } from './controls.js';

/** The shape of each tone, so colour never carries the status alone. */
const SHAPES = {
  positive: () => [s('circle', { cx: 6, cy: 6, r: 5, fill: 'currentColor' })],
  negative: () => [s('rect', { x: 1, y: 1, width: 10, height: 10, rx: 1, fill: 'currentColor' })],
  attention: () => [s('path', { d: 'M6 0.8 11.4 10.8H0.6Z', fill: 'currentColor' })],
  active: () => [
    s('circle', { cx: 6, cy: 6, r: 4.75, fill: 'none', stroke: 'currentColor', 'stroke-width': 1.5 }),
    s('path', { d: 'M6 1.25A4.75 4.75 0 0 1 6 10.75Z', fill: 'currentColor' }),
  ],
  hold: () => [
    s('rect', { x: 1.5, y: 1, width: 3.2, height: 10, fill: 'currentColor' }),
    s('rect', { x: 7.3, y: 1, width: 3.2, height: 10, fill: 'currentColor' }),
  ],
  neutral: () => [s('circle', { cx: 6, cy: 6, r: 4.75, fill: 'none', stroke: 'currentColor', 'stroke-width': 1.5 })],
};

export function mark(tone) {
  const shape = SHAPES[tone] ?? SHAPES.neutral;
  return s('svg', { class: 'mark', viewBox: '0 0 12 12', 'aria-hidden': 'true', focusable: 'false', 'data-tone': tone }, shape());
}

/** A status word with its mark. label overrides the word, tone overrides the lookup. */
export function status(value, { label, tone } = {}) {
  const resolved = tone ?? toneOf(value);
  const text = label ?? (value ? sentence(value) : 'Unknown');
  return h('span', { class: 'status', data: { tone: resolved } }, mark(resolved), h('span', null, text));
}

export function id(value) {
  return h('span', { class: 'id' }, value ?? '');
}

export function tag(value, title) {
  return h('span', { class: 'tag', title }, value);
}

export function link(view, params, ...children) {
  return h('a', { class: 'link', href: href(view, params) }, ...children);
}

export function idLink(view, params, value) {
  return h('a', { class: 'id link', href: href(view, params) }, value);
}

/** The head of a view. The shell puts the breadcrumbs above the title; eyebrow is kept for callers. */
export function pageHead({ title, lede, actions }) {
  return h('header', { class: 'page-head' },
    h('div', { class: 'page-head-row' },
      h('h1', { class: 'page-title', tabindex: '-1', id: 'view-title' }, title),
      actions?.length ? h('div', { class: 'page-actions' }, actions) : null),
    lede ? h('p', { class: 'page-lede' }, lede) : null);
}

/** A titled region. Panels never nest; inside a panel use sections and rules. */
export function panel({ title, aside, body, flush = false, id: anchor, level = 'h2' }) {
  const heading = uid('panel');
  return h('section', { class: 'panel', 'aria-labelledby': heading, id: anchor },
    h('div', { class: 'panel-head' },
      h(level, { class: 'panel-title', id: heading }, title),
      aside ? h('div', { class: 'panel-aside' }, aside) : null),
    h('div', { class: flush ? 'panel-body-flush' : 'panel-body' }, body));
}

const TONE_WORD = { negative: 'needs action', attention: 'needs a look', positive: 'clear', hold: 'on hold', active: 'in progress', neutral: '' };

/** The few figures of a view. A tone is a small mark beside the label; the figure keeps the text colour. */
export function facts(items) {
  return h('dl', { class: 'facts' }, items.filter(Boolean).map((item) =>
    h('div', { class: 'fact', data: { tone: item.tone } },
      h('dt', { class: 'label' }, item.tone ? mark(item.tone) : null, item.label,
        item.tone && TONE_WORD[item.tone] ? h('span', { class: 'sr-only' }, ` (${TONE_WORD[item.tone]})`) : null),
      h('dd', { class: `fact-figure${item.mono ? ' is-mono' : ''}` }, item.value),
      item.note ? h('dd', { class: 'fact-note' }, item.note) : null)));
}

/**
 * The one figure a view opens with, set very large, with what it is made of beside it.
 * figure is the number as text; tone colours it; stats are small facts read after it.
 */
export function hero({ label, figure, tone, note, aside, stats = [] }) {
  const heading = uid('hero');
  return h('section', { class: 'hero', 'aria-labelledby': heading },
    h('div', { class: 'hero-main' },
      h('h2', { class: 'hero-label', id: heading }, label),
      h('p', { class: 'hero-figure', data: { tone } }, figure),
      note ? h('p', { class: 'hero-note' }, note) : null),
    aside ? h('div', { class: 'hero-aside' }, aside) : null,
    stats.length ? h('dl', { class: 'hero-stats' }, stats.filter(Boolean).map((item) =>
      h('div', { class: 'hero-stat' },
        h('dt', { class: 'label' }, item.label),
        h('dd', { class: 'hero-stat-figure' }, item.value),
        item.note ? h('dd', { class: 'fact-note' }, item.note) : null))) : null);
}

const GAUGE_TICKS = 72;

/** A ring of ticks with an arc for a share done. The caption carries the reading in text. */
export function gauge({ value, max, label, note }) {
  const ratio = max ? Math.max(0, Math.min(value / max, 1)) : 0;
  const ticks = Array.from({ length: GAUGE_TICKS }, (_, index) => {
    const angle = (index / GAUGE_TICKS) * Math.PI * 2 - Math.PI / 2;
    const long = index % 6 === 0;
    const inner = long ? 70 : 73;
    return s('line', {
      class: 'gauge-tick', 'data-on': String(index / GAUGE_TICKS < ratio),
      x1: (80 + Math.cos(angle) * inner).toFixed(2), y1: (80 + Math.sin(angle) * inner).toFixed(2),
      x2: (80 + Math.cos(angle) * 77).toFixed(2), y2: (80 + Math.sin(angle) * 77).toFixed(2),
    });
  });
  return h('figure', { class: 'gauge' },
    s('svg', { class: 'gauge-ring', viewBox: '0 0 160 160', 'aria-hidden': 'true', focusable: 'false' },
      ticks,
      s('circle', { class: 'gauge-track', cx: 80, cy: 80, r: 60 }),
      s('circle', { class: 'gauge-arc', cx: 80, cy: 80, r: 60, pathLength: 100, 'stroke-dasharray': `${(ratio * 100).toFixed(2)} 100`, transform: 'rotate(-90 80 80)' })),
    h('figcaption', { class: 'gauge-center' },
      h('span', { class: 'gauge-figure' }, `${Math.round(ratio * 100)}%`),
      h('span', { class: 'gauge-label' }, label),
      note ? h('span', { class: 'gauge-note' }, note) : null));
}

export function notice({ title, body, tone = 'neutral', role }) {
  return h('div', { class: 'notice', data: { tone }, role },
    title ? h('p', { class: 'notice-title' }, title) : null,
    body ? (typeof body === 'string' ? h('p', null, body) : body) : null);
}

/**
 * An empty state: what is missing, why, and where to go next. next is { label, view, params }.
 */
export function empty(title, body, next) {
  return h('div', { class: 'empty' },
    icon('inbox', { size: 18, className: 'empty-icon' }),
    h('p', { class: 'empty-title' }, title),
    body ? h('p', null, body) : null,
    next ? h('a', { class: 'empty-next link', href: href(next.view, next.params ?? {}) }, next.label, icon('arrow-right', { size: 14 })) : null);
}

/** What a view shows when an endpoint is not served yet or failed. */
export function unavailable(answer, what) {
  if (answer.missing) {
    return notice({
      tone: 'neutral',
      title: `${what} is not available from this server.`,
      body: h('p', null, 'The runtime does not serve ', h('code', { class: 'code' }, answer.error.detail || 'this endpoint'),
        ' yet. The rest of the Studio works without it.'),
    });
  }
  if ([404, 409, 412].includes(answer.error?.status)) {
    // The record does not exist yet or the demand is not there yet: a state, not a failure.
    return notice({ tone: 'neutral', title: answer.error.message, body: h('p', { class: 'small muted' }, answer.error.detail || '') });
  }
  return errorNotice(answer.error);
}

export function errorNotice(error) {
  return notice({
    tone: 'negative',
    role: 'alert',
    title: error?.message ?? 'The request failed.',
    body: h('p', { class: 'small' },
      h('span', { class: 'id' }, error?.identifier ?? 'ERROR'),
      error?.code ? ` code ${error.code}` : '',
      error?.detail ? h('span', { class: 'muted' }, ` ${error.detail}`) : ''),
  });
}

/** Definition pairs. Rows with an empty value are skipped. */
export function kv(rows) {
  return h('dl', { class: 'kv' }, rows.filter((row) => row && row[1] !== undefined && row[1] !== null && row[1] !== '')
    .map(([label, value]) => [h('dt', null, label), h('dd', null, value)]));
}

/**
 * A table. columns: [{ label, cell(row), num, wrap, nowrap, head }]. caption is required by
 * the accessibility of the screen: every table says what it lists.
 */
export function table({ columns, rows, caption, tone, empty: emptyText = 'Nothing to list.', rowKey }) {
  if (!rows.length) return empty(emptyText);
  const cls = (column) => [column.num ? 'num' : '', column.wrap ? 'wrap' : '', column.nowrap ? 'nowrap' : ''].filter(Boolean).join(' ') || null;
  return h('div', { class: 'table-wrap', tabindex: '0', role: 'region', 'aria-label': caption },
    h('table', { class: 'table' },
      h('caption', null, caption),
      h('thead', null, h('tr', null, columns.map((column) => h('th', { scope: 'col', class: cls(column) }, column.label)))),
      h('tbody', null, rows.map((row) => h('tr', { data: { tone: tone?.(row), key: rowKey?.(row) } },
        columns.map((column, index) => h(index === 0 && column.head !== false ? 'th' : 'td',
          { scope: index === 0 && column.head !== false ? 'row' : null, class: cls(column) }, column.cell(row))))))));
}

/** A ruled list whose rows start with an identifier. */
export function ledger(items, { gutter } = {}) {
  return h('ul', { class: 'ledger', data: { gutter } }, items);
}

export function ledgerRow({ ident, body, end, note, tone, key }) {
  return h('li', { data: { tone, key } },
    ident ?? h('span'),
    h('div', { class: 'ledger-body' }, body),
    end ? h('div', null, end) : h('span'),
    note ? h('div', { class: 'ledger-note' }, note) : null);
}

/**
 * Tabs with the keyboard model of the ARIA practices: arrows move, Home and End jump, the
 * selected tab is the only one in the tab order. onSelect receives the tab id.
 */
export function tabs({ items, selected, onSelect, label }) {
  const list = h('div', { class: 'tabs', role: 'tablist', 'aria-label': label });
  const buttons = items.map((item) => h('button', {
    class: 'tab', type: 'button', role: 'tab', id: `tab-${item.id}`,
    'aria-selected': String(item.id === selected), 'aria-controls': `panel-${item.id}`,
    tabindex: item.id === selected ? '0' : '-1',
    on: { click: () => onSelect(item.id) },
  }, item.label, item.count !== undefined ? h('span', { class: 'tab-count' }, ` ${number(item.count)}`) : null));
  list.addEventListener('keydown', (event) => {
    const index = buttons.indexOf(document.activeElement);
    if (index === -1) return;
    const next = { ArrowRight: index + 1, ArrowLeft: index - 1, Home: 0, End: buttons.length - 1 }[event.key];
    if (next === undefined) return;
    event.preventDefault();
    const target = buttons[(next + buttons.length) % buttons.length];
    target.focus();
    onSelect(target.id.slice(4));
  });
  const indicator = h('span', { class: 'tab-indicator', 'aria-hidden': 'true' });
  list.append(...buttons, indicator);
  slideIndicator(list, indicator, label);
  return list;
}

export function tabPanel(idValue, body) {
  return h('div', { role: 'tabpanel', id: `panel-${idValue}`, 'aria-labelledby': `tab-${idValue}`, tabindex: '0', class: 'stack' }, body);
}

/** A labelled control for toolbars. A custom control names its focusable part with data-control. */
export function field(label, control, grow = false) {
  const target = control.control ?? control;
  const name = target.id || uid('field');
  target.id = name;
  if (target.dataset.control === 'true') {
    const labelId = `${name}-label`;
    target.setAttribute('aria-labelledby', labelId);
    control.querySelector('[role="listbox"]')?.setAttribute('aria-labelledby', labelId);
    return h('div', { class: `field${grow ? ' field-grow' : ''}` },
      h('span', { class: 'field-label', id: labelId, on: { click: () => target.focus() } }, label), control);
  }
  return h('div', { class: `field${grow ? ' field-grow' : ''}` }, h('label', { class: 'field-label', for: name }, label), control);
}

/** A select: the custom listbox of controls.js, with the same arguments as before. */
export function select(options, value, onChange, props = {}) {
  return selectMenu(options, value, onChange, props);
}

/** A search field with its icon and a clear button. Typing waits a moment before it filters. */
export function search(value, onInput, placeholder) {
  let timer = 0;
  const input = h('input', {
    class: 'input search-input', type: 'search', value: value ?? '', placeholder, autocomplete: 'off', spellcheck: 'false',
    on: {
      input: (event) => {
        clear.hidden = !event.target.value;
        clearTimeout(timer);
        timer = setTimeout(() => onInput(event.target.value), 180);
      },
      keydown: (event) => {
        if (event.key === 'Escape' && input.value) {
          event.preventDefault();
          event.stopPropagation();
          input.value = '';
          clear.hidden = true;
          onInput('');
        }
      },
    },
  });
  const clear = h('button', {
    class: 'search-clear', type: 'button', 'aria-label': 'Clear the search', tabindex: '-1',
    on: { click: () => { input.value = ''; clear.hidden = true; input.focus(); onInput(''); } },
  }, icon('close', { size: 14 }));
  clear.hidden = !value;
  const wrapper = h('div', { class: 'search' }, icon('search', { className: 'search-icon' }), input, clear);
  wrapper.control = input;
  return wrapper;
}

/** A button. icon names an icon of the set, drawn before the label. */
export function button(label, onClick, props = {}) {
  const { icon: name, ...rest } = props;
  return h('button', { class: 'button', type: 'button', ...rest, on: { click: onClick } }, name ? icon(name) : null, label);
}

export function meter(value, max, tone, label) {
  return h('progress', { class: 'meter', value: Math.max(0, Math.min(value, max)), max: max || 1, 'aria-label': label, data: { tone } });
}
