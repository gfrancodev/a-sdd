// The custom controls of the Studio: a select-only combobox with its listbox, a menu button, a
// modal layer, a sliding tab indicator and a number that tweens when a live value changes.
// Each follows the keyboard model of the ARIA Authoring Practices and keeps the matching role,
// so screen readers and the browser suites read them as the native controls they replace.

import { h, uid } from '../core/dom.js';
import { icon } from './icons.js';

const reduced = () => matchMedia('(prefers-reduced-motion: reduce)').matches;
const printable = (event) => event.key.length === 1 && !event.ctrlKey && !event.metaKey && !event.altKey;

/* ------------------------------------------------------------------ */
/* Select: the select-only combobox pattern                            */
/* ------------------------------------------------------------------ */

/**
 * options: [[value, label]]. onChange(value) runs when the choice changes. props may carry
 * aria-label, aria-describedby, class, id and data. The element returned is the wrapper; its
 * focusable part carries data-control, so field() can label it.
 */
export function selectMenu(options, value, onChange, props = {}) {
  const id = props.id ?? uid('select');
  const listId = `${id}-list`;
  const items = options.map(([optionValue, label]) => ({ value: String(optionValue), label: String(label) }));
  let selected = Math.max(0, items.findIndex((item) => item.value === String(value ?? '')));
  let active = selected;
  let typed = '';
  let typedAt = 0;

  const valueText = h('span', { class: 'select-value' }, items[selected]?.label ?? '');
  const trigger = h('div', {
    class: 'select-trigger', id, role: 'combobox', tabindex: '0', 'aria-haspopup': 'listbox', 'aria-expanded': 'false',
    'aria-controls': listId, 'aria-label': props['aria-label'], 'aria-labelledby': props['aria-labelledby'], 'aria-describedby': props['aria-describedby'], data: { control: 'true' },
  }, valueText, icon('chevron-down', { className: 'select-chevron' }));
  const optionNodes = items.map((item, index) => h('li', {
    class: 'select-option', role: 'option', id: `${id}-option-${index}`, 'aria-selected': String(index === selected), data: { value: item.value },
    on: {
      mousedown: (event) => event.preventDefault(),
      click: () => choose(index),
      pointermove: () => { if (active !== index) move(index, false); },
    },
  }, h('span', { class: 'select-option-label' }, item.label), icon('check', { className: 'select-check' })));
  const list = h('ul', { class: 'select-list', id: listId, role: 'listbox', tabindex: '-1', 'aria-labelledby': props['aria-labelledby'], 'aria-label': props['aria-labelledby'] ? null : props['aria-label'], on: { mousedown: (event) => event.preventDefault() } }, optionNodes);
  const wrapper = h('div', { class: `select${props.class ? ` ${props.class}` : ''}`, data: { ...(props.data ?? {}), open: 'false' } }, trigger, list);
  wrapper.control = trigger;

  function isOpen() {
    return wrapper.dataset.open === 'true';
  }

  function move(index, scroll = true) {
    active = Math.max(0, Math.min(items.length - 1, index));
    optionNodes.forEach((node, at) => node.classList.toggle('is-active', at === active));
    trigger.setAttribute('aria-activedescendant', optionNodes[active].id);
    if (scroll) optionNodes[active].scrollIntoView({ block: 'nearest' });
  }

  function open() {
    if (isOpen()) return;
    const box = trigger.getBoundingClientRect();
    wrapper.dataset.align = box.left + Math.max(box.width, 224) > innerWidth - 8 ? 'end' : 'start';
    wrapper.dataset.drop = box.bottom + 280 > innerHeight && box.top > 300 ? 'up' : 'down';
    wrapper.dataset.open = 'true';
    trigger.setAttribute('aria-expanded', 'true');
    move(selected);
  }

  function close() {
    if (!isOpen()) return;
    wrapper.dataset.open = 'false';
    trigger.setAttribute('aria-expanded', 'false');
    trigger.removeAttribute('aria-activedescendant');
  }

  function choose(index) {
    const changed = index !== selected;
    selected = index;
    optionNodes.forEach((node, at) => node.setAttribute('aria-selected', String(at === selected)));
    valueText.textContent = items[selected].label;
    close();
    trigger.focus();
    if (changed) onChange(items[selected].value);
  }

  function typeahead(char) {
    const now = Date.now();
    typed = now - typedAt > 600 ? char.toLowerCase() : typed + char.toLowerCase();
    typedAt = now;
    const order = [...items.keys()].map((offset) => (active + (typed.length === 1 ? 1 : 0) + offset) % items.length);
    const found = order.find((index) => items[index].label.toLowerCase().startsWith(typed));
    if (found !== undefined) move(found);
  }

  trigger.addEventListener('click', () => (isOpen() ? close() : open()));
  trigger.addEventListener('keydown', (event) => {
    const { key, altKey } = event;
    if (!isOpen()) {
      if (['ArrowDown', 'ArrowUp', 'Enter', ' ', 'Home', 'End'].includes(key)) {
        event.preventDefault();
        open();
        if (key === 'ArrowUp' && !altKey) move(selected - 1);
        if (key === 'Home') move(0);
        if (key === 'End') move(items.length - 1);
        return;
      }
      if (printable(event)) {
        open();
        typeahead(key);
      }
      return;
    }
    const steps = {
      ArrowDown: () => (altKey ? null : active + 1), ArrowUp: () => (altKey ? null : active - 1), Home: () => 0, End: () => items.length - 1,
      PageDown: () => active + 10, PageUp: () => active - 10,
    };
    if (key === 'ArrowUp' && altKey) {
      event.preventDefault();
      choose(active);
      return;
    }
    if (steps[key]) {
      event.preventDefault();
      move(steps[key]());
      return;
    }
    if (key === 'Enter' || (key === ' ' && !(Date.now() - typedAt < 600))) {
      event.preventDefault();
      choose(active);
      return;
    }
    if (key === 'Escape') {
      event.preventDefault();
      event.stopPropagation();
      close();
      return;
    }
    if (key === 'Tab') {
      choose(active);
      return;
    }
    if (printable(event)) {
      event.preventDefault();
      typeahead(key);
    }
  });
  trigger.addEventListener('blur', () => close());
  return wrapper;
}

/* ------------------------------------------------------------------ */
/* Menu button: a button that opens a menu of radio items              */
/* ------------------------------------------------------------------ */

/**
 * items: [{ value, label, icon }]. checked is the value currently chosen. onSelect(value).
 * The trigger shows content (a node or nodes) and carries label as its accessible name.
 */
export function menuButton({ label, content, items, checked, onSelect, className = '' }) {
  const id = uid('menu');
  const trigger = h('button', {
    class: `button menu-trigger ${className}`.trim(), type: 'button', id, 'aria-haspopup': 'menu', 'aria-expanded': 'false',
    'aria-controls': `${id}-list`, 'aria-label': label, data: { kind: 'quiet', tip: label },
  }, content);
  let current = checked;
  const entries = items.map((item) => h('button', {
    class: 'menu-item', type: 'button', role: 'menuitemradio', tabindex: '-1', 'aria-checked': String(item.value === current), data: { value: item.value },
    on: { click: () => pick(item.value) },
  }, item.icon ? icon(item.icon) : null, h('span', null, item.label), icon('check', { className: 'menu-check' })));
  const menu = h('div', { class: 'menu-list', id: `${id}-list`, role: 'menu', 'aria-labelledby': id }, entries);
  const wrapper = h('div', { class: 'menu', data: { open: 'false' } }, trigger, menu);

  function open(focusLast = false) {
    wrapper.dataset.open = 'true';
    trigger.setAttribute('aria-expanded', 'true');
    const start = focusLast ? entries.length - 1 : Math.max(0, items.findIndex((item) => item.value === current));
    entries[start].focus();
  }

  function close(returnFocus = true) {
    if (wrapper.dataset.open !== 'true') return;
    wrapper.dataset.open = 'false';
    trigger.setAttribute('aria-expanded', 'false');
    if (returnFocus) trigger.focus();
  }

  function pick(value) {
    current = value;
    entries.forEach((entry) => entry.setAttribute('aria-checked', String(entry.dataset.value === value)));
    close();
    onSelect(value);
  }

  trigger.addEventListener('click', () => (wrapper.dataset.open === 'true' ? close() : open()));
  trigger.addEventListener('keydown', (event) => {
    if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
      event.preventDefault();
      open(event.key === 'ArrowUp');
    }
  });
  menu.addEventListener('keydown', (event) => {
    const index = entries.indexOf(document.activeElement);
    const next = { ArrowDown: index + 1, ArrowUp: index - 1, Home: 0, End: entries.length - 1 }[event.key];
    if (next !== undefined) {
      event.preventDefault();
      entries[(next + entries.length) % entries.length].focus();
      return;
    }
    if (event.key === 'Escape') {
      event.preventDefault();
      event.stopPropagation();
      close();
      return;
    }
    if (event.key === 'Tab') close(false);
    if (printable(event)) {
      const found = entries.findIndex((entry, at) => at > index && entry.textContent.toLowerCase().startsWith(event.key.toLowerCase()));
      const wrapped = found === -1 ? entries.findIndex((entry) => entry.textContent.toLowerCase().startsWith(event.key.toLowerCase())) : found;
      if (wrapped !== -1) entries[wrapped].focus();
    }
  });
  wrapper.addEventListener('focusout', (event) => {
    if (!wrapper.contains(event.relatedTarget)) close(false);
  });
  wrapper.setChecked = (value) => {
    current = value;
    entries.forEach((entry) => entry.setAttribute('aria-checked', String(entry.dataset.value === value)));
  };
  return wrapper;
}

/* ------------------------------------------------------------------ */
/* Modal layer                                                         */
/* ------------------------------------------------------------------ */

let openLayer = null;

export function layerOpen() {
  return openLayer !== null;
}

/**
 * Open a modal dialog. panel is the dialog element (role dialog, aria-modal and a name are set
 * by the caller); focus is the element to focus first. The rest of the page becomes inert until
 * the layer closes; Escape and a click outside close it and the focus returns where it was.
 * Returns close().
 */
export function modal(panel, { focus, onClose } = {}) {
  if (openLayer) openLayer.close({ restore: false });
  const opener = document.activeElement;
  const scrim = h('div', { class: 'scrim', data: { state: 'open' } }, panel);
  const siblings = [...document.body.children];
  for (const node of siblings) node.inert = true;
  document.body.append(scrim);
  const onKey = (event) => {
    if (event.key === 'Escape') {
      event.preventDefault();
      close();
    }
  };
  scrim.addEventListener('mousedown', (event) => { if (event.target === scrim) close(); });
  scrim.addEventListener('keydown', onKey);
  function close({ restore = true } = {}) {
    if (openLayer?.scrim !== scrim) return;
    openLayer = null;
    // Gone for assistive technology and the pointer at once; the fade is only for the eye.
    panel.removeAttribute('aria-modal');
    panel.removeAttribute('role');
    scrim.inert = true;
    for (const node of siblings) node.inert = false;
    scrim.removeEventListener('keydown', onKey);
    const remove = () => scrim.remove();
    if (reduced()) remove();
    if (!reduced()) {
      scrim.dataset.state = 'closing';
      setTimeout(remove, 160);
    }
    onClose?.();
    if (restore && opener instanceof HTMLElement && opener.isConnected) opener.focus({ preventScroll: true });
  }
  openLayer = { scrim, close };
  (focus ?? panel).focus({ preventScroll: true });
  return close;
}

/* ------------------------------------------------------------------ */
/* Tab indicator and number tween                                      */
/* ------------------------------------------------------------------ */

const indicators = new Map();

/**
 * Slide the indicator of a tab list to its selected tab. A view draws its tabs again on every
 * choice, so the last position of each list (by its label) is the start of the slide.
 */
export function slideIndicator(list, indicator, key) {
  const place = (animate) => {
    const tab = list.querySelector('[aria-selected="true"]');
    if (!tab || !list.isConnected) return;
    const x = tab.offsetLeft;
    const w = tab.offsetWidth;
    indicator.dataset.animate = String(animate);
    indicator.style.setProperty('--x', `${x}px`);
    indicator.style.setProperty('--w', `${w}px`);
    indicators.set(key, { x, w });
  };
  const last = indicators.get(key);
  requestAnimationFrame(() => {
    if (last) {
      indicator.dataset.animate = 'false';
      indicator.style.setProperty('--x', `${last.x}px`);
      indicator.style.setProperty('--w', `${last.w}px`);
      requestAnimationFrame(() => place(true));
      return;
    }
    place(false);
  });
  new ResizeObserver(() => place(false)).observe(list);
}

const figures = new Map();
const NUMBER = /^([^\d-]*)(-?[\d,]*\.?\d+)(.*)$/;

/**
 * A figure that counts from its last value to the new one when a live value changes. key names
 * the figure across renders; the text is always the final value for assistive technology.
 */
export function tweenFigure(node, key, text) {
  const before = figures.get(key);
  figures.set(key, text);
  node.textContent = text;
  if (!before || before === text || reduced()) return node;
  const from = NUMBER.exec(before);
  const to = NUMBER.exec(text);
  if (!from || !to || from[1] !== to[1] || from[3] !== to[3]) return node;
  const start = Number(from[2].replaceAll(',', ''));
  const end = Number(to[2].replaceAll(',', ''));
  const decimals = (to[2].split('.')[1] ?? '').length;
  const began = performance.now();
  const span = 480;
  node.dataset.tween = 'true';
  const shown = h('span', { 'aria-hidden': 'true' });
  const real = h('span', { class: 'sr-only' }, text);
  node.replaceChildren(shown, real);
  const step = (now) => {
    const t = Math.min(1, (now - began) / span);
    const eased = 1 - (1 - t) ** 3;
    const value = start + (end - start) * eased;
    shown.textContent = `${to[1]}${value.toLocaleString('en-US', { minimumFractionDigits: decimals, maximumFractionDigits: decimals })}${to[3]}`;
    if (t < 1) requestAnimationFrame(step);
    if (t >= 1) {
      node.textContent = text;
      delete node.dataset.tween;
    }
  };
  requestAnimationFrame(step);
  return node;
}
