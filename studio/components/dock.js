// The dock: a small bar at the bottom of the main column. It does not repeat the sidebar. It
// holds the way into the command palette and a quick switch between the last places visited,
// so going back and forth between two screens is one click. The keyboard help sits at its end.

import { h } from '../core/dom.js';
import { href } from '../core/router.js';
import { recent } from '../core/catalog.js';
import { icon } from './icons.js';
import { openPalette, openHelp, MODIFIER } from './palette.js';

const QUICK = 3;
let quick = null;

export function mountDock(container) {
  if (!container) return;
  quick = h('ul', { class: 'dock-quick', 'aria-label': 'Recent places' });
  container.replaceChildren(h('div', { class: 'dock-inner' },
    h('button', { class: 'dock-command', type: 'button', id: 'dock-command', 'aria-keyshortcuts': 'Control+K Meta+K /', on: { click: () => openPalette() } },
      icon('search'), h('span', { class: 'dock-command-text' }, 'Jump to anything'),
      h('kbd', { class: 'kbd', 'aria-hidden': 'true' }, `${MODIFIER} K`)),
    quick,
    h('button', { class: 'button button-icon dock-help', type: 'button', 'aria-label': 'Keyboard shortcuts', 'aria-keyshortcuts': 'Shift+?', data: { kind: 'quiet', tip: 'Shortcuts' }, on: { click: () => openHelp() } }, icon('keyboard'))));
}

/** Show the recent places other than the one on screen. */
export function showDockRoute(route, placeKey) {
  if (!quick) return;
  const places = recent().filter((place) => place.key !== placeKey).slice(0, QUICK);
  quick.replaceChildren(...places.map((place) => h('li', null,
    h('a', { class: 'dock-place', href: href(place.view, place.params) },
      icon(place.view, { size: 14 }), h('span', { class: 'dock-place-text' }, place.short ?? place.title)))));
  quick.hidden = !places.length;
}
