// Sideways scroll regions: tab strips, chip rows, wide tables, the waterfall, code without wrap
// and the task board. A region that overflows sideways fades on the side that has more, shows a
// round button at that end which scrolls by most of the visible width, scrolls with a mouse drag,
// takes a vertical wheel when nothing around it scrolls vertically, and takes the arrow keys when
// it has the focus. The buttons are anchored to their region with CSS anchor positioning; a
// browser without it keeps the fades, the drag, the wheel and the keys.
//
// The buttons stay out of the tab order: the region itself is the keyboard path, focusable and
// scrolled by the arrows, so a keyboard user never meets two stops for one action.

import { h, uid } from '../core/dom.js';
import { icon } from './icons.js';

export const SIDEWAYS = '.area-tab-track, .tabs, .table-wrap, .board, .graph-wrap, .chart, .heat-wrap, .stage-chips, .code-pre, .chip-row, .wf-scroll';
const INTERACTIVE = 'a, button, input, select, textarea, label, summary, [role="option"], [role="tab"], [role="button"], [role="slider"], [contenteditable="true"]';
const FOCUSABLE = 'a[href], button:not([disabled]), input, select, textarea, [tabindex]:not([tabindex="-1"])';
const STEP = 0.8;
const DRAG_START = 4;
const known = new Map();
const reduce = matchMedia('(prefers-reduced-motion: reduce)');

const overflows = (region) => /(auto|scroll)/.test(getComputedStyle(region).overflowX) && region.scrollWidth > region.clientWidth + 1;

function sides(region) {
  if (!overflows(region)) return { start: false, end: false, over: false };
  return { start: region.scrollLeft > 2, end: region.scrollLeft + region.clientWidth < region.scrollWidth - 2, over: true };
}

function setData(element, name, value) {
  if ((element.dataset[name] ?? '') === value) return;
  if (value) element.dataset[name] = value;
  if (!value) delete element.dataset[name];
}

function update(region) {
  const entry = known.get(region);
  if (!entry) return;
  if (!region.isConnected) {
    forget(region);
    return;
  }
  const { start, end, over } = sides(region);
  setData(region, 'edgeX', start && end ? 'both' : start ? 'start' : end ? 'end' : '');
  setData(region, 'sideways', over ? 'true' : '');
  const tall = region.clientHeight > 120 ? 'true' : '';
  let changed = false;
  for (const [button, shown] of [[entry.start, start], [entry.end, end]]) {
    // A button that hides under the focus hands it to the region, so the focus is never lost.
    if (!shown && document.activeElement === button) region.focus({ preventScroll: true });
    changed ||= button.hidden === shown;
    button.hidden = !shown;
    setData(button, 'tall', tall);
  }
  // Floating parts of the HUD, such as the map, keep clear of a button that just appeared.
  if (changed) document.dispatchEvent(new CustomEvent('asdd:sideways'));
  if (over && !region.hasAttribute('tabindex') && !region.querySelector(FOCUSABLE)) {
    region.tabIndex = 0;
    region.dataset.sidewaysFocus = 'true';
  }
  if (!over && region.dataset.sidewaysFocus) {
    region.removeAttribute('tabindex');
    delete region.dataset.sidewaysFocus;
  }
}

function forget(region) {
  const entry = known.get(region);
  if (!entry) return;
  entry.observer.disconnect();
  entry.start.remove();
  entry.end.remove();
  known.delete(region);
}

function scroll(region, direction) {
  region.scrollBy({ left: direction * region.clientWidth * STEP, behavior: reduce.matches ? 'auto' : 'smooth' });
}

// Something around the region that can still scroll vertically in this direction takes the wheel.
function verticalAncestor(region, deltaY) {
  for (let node = region.parentElement; node; node = node.parentElement) {
    const style = getComputedStyle(node);
    if (!/(auto|scroll)/.test(style.overflowY) || node.scrollHeight <= node.clientHeight + 1) continue;
    const room = deltaY > 0 ? node.scrollTop + node.clientHeight < node.scrollHeight - 1 : node.scrollTop > 0;
    if (room) return true;
  }
  const page = document.scrollingElement;
  return deltaY > 0 ? page.scrollTop + innerHeight < page.scrollHeight - 1 : page.scrollTop > 0;
}

function wheel(event) {
  const region = event.currentTarget;
  if (event.ctrlKey || Math.abs(event.deltaX) >= Math.abs(event.deltaY) || !event.deltaY) return;
  if (region.scrollHeight > region.clientHeight + 1 && /(auto|scroll)/.test(getComputedStyle(region).overflowY)) return;
  const { over } = sides(region);
  if (!over || verticalAncestor(region, event.deltaY)) return;
  const room = event.deltaY > 0 ? region.scrollLeft + region.clientWidth < region.scrollWidth - 1 : region.scrollLeft > 0;
  if (!room) return;
  event.preventDefault();
  region.scrollLeft += event.deltaY;
}

// A mouse drag scrolls the region; a click that ends a drag is swallowed, so a dragged link
// does not open. Code keeps its text selection and never drags.
function drag(event) {
  const region = event.currentTarget;
  if (event.pointerType !== 'mouse' || event.button !== 0 || region.matches('.code-pre') || event.target.closest(INTERACTIVE) || !sides(region).over) return;
  const origin = { x: event.clientX, left: region.scrollLeft, moved: false };
  const move = (next) => {
    const dx = next.clientX - origin.x;
    if (!origin.moved && Math.abs(dx) < DRAG_START) return;
    if (!origin.moved) {
      origin.moved = true;
      region.setPointerCapture(event.pointerId);
      region.dataset.dragging = 'true';
    }
    region.scrollLeft = origin.left - dx;
  };
  const end = () => {
    region.removeEventListener('pointermove', move);
    delete region.dataset.dragging;
    if (origin.moved) region.addEventListener('click', (click) => { click.preventDefault(); click.stopPropagation(); }, { capture: true, once: true });
  };
  region.addEventListener('pointermove', move);
  region.addEventListener('pointerup', end, { once: true });
  region.addEventListener('pointercancel', end, { once: true });
}

function enhance(region) {
  if (known.has(region)) {
    update(region);
    return;
  }
  if (!region.id) region.id = uid('sideways');
  const anchor = `--${region.id}`;
  region.style.setProperty('anchor-name', anchor);
  const button = (side) => {
    const element = h('button', {
      class: 'sideways-button', type: 'button', tabindex: '-1', hidden: true, 'aria-controls': region.id,
      'aria-label': side === 'start' ? 'Scroll left' : 'Scroll right', data: { side },
      on: { click: () => scroll(region, side === 'start' ? -1 : 1) },
    }, icon(side === 'start' ? 'chevron-left' : 'chevron-right', { size: 16 }));
    element.style.setProperty('position-anchor', anchor);
    return element;
  };
  const entry = { start: button('start'), end: button('end'), observer: new ResizeObserver(() => update(region)) };
  const host = region.closest('#main, .area-tabs, .device') ?? document.body;
  host.append(entry.start, entry.end);
  entry.observer.observe(region);
  if (region.firstElementChild) entry.observer.observe(region.firstElementChild);
  region.addEventListener('scroll', () => update(region), { passive: true });
  region.addEventListener('wheel', wheel, { passive: false });
  region.addEventListener('pointerdown', drag);
  known.set(region, entry);
  update(region);
}

/** Mark the sideways regions under root; regions that left the page drop their buttons. */
export function scanSideways(root = document) {
  for (const region of [...known.keys()]) if (!region.isConnected) forget(region);
  for (const region of root.querySelectorAll(SIDEWAYS)) enhance(region);
}
