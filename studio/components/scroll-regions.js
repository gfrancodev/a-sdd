// Scroll regions: on a desktop the device fits the window and lists scroll in place. A region
// shows its scrollbar only while it is under the pointer or scrolling: a scroll marks it for
// 800 ms. A region with more content above or below fades at that edge, and a region that
// scrolls without anything focusable inside it takes the focus itself, so the keyboard can
// scroll it too.

import { scanSideways } from './scroll-x.js';

const FADING = '.nav-views, .stage-feed, .stage-chips, .table-wrap, .panel-body, .panel-body-flush, .flyout-list, .sheet-list, .palette-list, .select-list, .heat-wrap, .stage-words, .doc-index, .view > .stack-tight > :last-child, .viewer > :last-child, .view > .split > .stack';
const FOCUSABLE = 'a[href], button:not([disabled]), input, select, textarea, [tabindex]:not([tabindex="-1"])';
const timers = new WeakMap();

function edges(region) {
  const top = region.scrollTop > 2;
  const bottom = region.scrollTop + region.clientHeight < region.scrollHeight - 2;
  const edge = top && bottom ? 'both' : top ? 'top' : bottom ? 'bottom' : '';
  if ((region.dataset.edge ?? '') !== edge) {
    if (edge) region.dataset.edge = edge;
    if (!edge) delete region.dataset.edge;
  }
}

function scrollable(region) {
  const style = getComputedStyle(region);
  const y = /(auto|scroll)/.test(style.overflowY) && region.scrollHeight > region.clientHeight + 1;
  const x = /(auto|scroll)/.test(style.overflowX) && region.scrollWidth > region.clientWidth + 1;
  return y || x;
}

/** Mark the regions under root: their edges, and the focus of those with nothing focusable. */
export function scanRegions(root = document) {
  scanSideways(root);
  for (const region of root.querySelectorAll(FADING)) {
    if (!scrollable(region)) {
      delete region.dataset.edge;
      if (region.dataset.regionFocus) {
        region.removeAttribute('tabindex');
        delete region.dataset.regionFocus;
      }
      continue;
    }
    edges(region);
    if (!region.hasAttribute('tabindex') && !region.querySelector(FOCUSABLE)) {
      region.tabIndex = 0;
      region.dataset.regionFocus = 'true';
    }
  }
}

export function wireRegions() {
  addEventListener('scroll', (event) => {
    const region = event.target;
    if (!(region instanceof HTMLElement)) return;
    region.dataset.scrolling = 'true';
    clearTimeout(timers.get(region));
    timers.set(region, setTimeout(() => delete region.dataset.scrolling, 800));
    if (region.matches(FADING)) edges(region);
  }, { capture: true, passive: true });
  let pending = 0;
  addEventListener('resize', () => {
    cancelAnimationFrame(pending);
    pending = requestAnimationFrame(() => scanRegions());
  });
}
