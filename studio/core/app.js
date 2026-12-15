// The shell: bar, navigation, the current view, the connection and the theme. Views are
// functions of the address and of what the server answers; nothing else is state.

import { h } from './dom.js';
import { isSnapshot, paths } from './api.js';
import { reader, subscribe, attempt, load } from './store.js';
import { connect, connectionState, onEvents } from './events.js';
import { current, href, navigate, update, onRoute } from './router.js';
import { loadSession, canWrite, token, writeRefusal } from './permissions.js';
import { loadRegistry } from './renderer-registry.js';
import { learnSecrets, secretsSource } from './sanitizer.js';
import { number, plural, shortHash, sentence } from './format.js';
import { mark, errorNotice } from '../components/ui.js';
import { GROUPS, VIEWS } from '../views/index.js';
import { AREAS, areaOf } from '../views/registry.js';
import { mountHud, showHud, showCounts, renderRail, stepInArea, openArea } from '../components/hud.js';
import { wireRegions, scanRegions } from '../components/scroll-regions.js';
import { mountDock, showDockRoute } from '../components/dock.js';
import { icon } from '../components/icons.js';
import { selectMenu, menuButton } from '../components/controls.js';
import { wireShortcuts } from '../components/palette.js';
import { catalog, chosenDemand, rememberDemand, linkIdentifiers, visit } from './catalog.js';
import '../renderers/index.js';

const main = document.getElementById('main');
const nav = document.getElementById('nav');
const project = document.getElementById('nav-project');
const connection = document.getElementById('connection');
const themeSlot = document.getElementById('theme');
const demandSlot = document.getElementById('bar-demand');
const navToggle = document.getElementById('nav-toggle');
const scrim = document.getElementById('nav-scrim');
const darkSheet = document.getElementById('theme-dark');

let renderToken = 0;
let shownPaths = new Set();
let shownView = '';
let firstRender = true;
let shownBefore = '';

// The first view of a page load arrives without a slide: there is nowhere it came from.
function travel(from, to) {
  const area = areaOf(to);
  if (!from) return '';
  if (areaOf(from).id !== area.id) return 'up';
  const index = (view) => area.views.findIndex(([id]) => id === view);
  return index(to) >= index(from) ? 'right' : 'left';
}

/* Theme: system, light or dark. The dark sheet is switched by its media attribute. */
const THEMES = ['system', 'light', 'dark'];
const THEME_ICON = { system: 'monitor', light: 'sun', dark: 'moon' };
let themeMenu = null;
function applyTheme(theme) {
  darkSheet.media = { system: '(prefers-color-scheme: dark)', light: 'not all', dark: 'all' }[theme];
  document.documentElement.dataset.theme = theme;
  if (!themeMenu) {
    themeMenu = menuButton({
      label: 'Colour theme', className: 'button-icon', checked: theme, onSelect: applyTheme,
      content: h('span', { class: 'theme-icon' }),
      items: THEMES.map((value) => ({ value, label: sentence(value), icon: THEME_ICON[value] })),
    });
    themeSlot.replaceChildren(themeMenu);
  }
  themeMenu.setChecked(theme);
  themeMenu.querySelector('.theme-icon').replaceChildren(icon(THEME_ICON[theme]));
  themeMenu.querySelector('.menu-trigger').setAttribute('aria-label', `Colour theme: ${theme}`);
  try { localStorage.setItem('asdd-studio-theme', theme); } catch { /* storage refused: the choice lasts for the page */ }
}
function storedTheme() {
  try { return THEMES.includes(localStorage.getItem('asdd-studio-theme')) ? localStorage.getItem('asdd-studio-theme') : 'system'; } catch { return 'system'; }
}

/* Navigation: every view with its icon and name, grouped, with what waits on the owner. */
const navCounts = new Map();
let focusDemand = null;
function demandParams() {
  return focusDemand ? { demand: focusDemand } : {};
}
// The rail, the tabs, the bar of areas and the map live in components/hud.js; the shell gives
// them the route, the counts of what waits and the demand every link keeps.
const linkParams = () => demandParams();

const OPEN_DECISION = new Set(['unresolved', 'conflicting']);

async function refreshCounts() {
  const [status, questions, mcp] = await Promise.all([attempt(paths.status), attempt(paths.questions), attempt(paths.mcpServers)]);
  navCounts.clear();
  // A count to know, not something waiting: it never adds to the badge of the area.
  const servers = mcp.ok ? (mcp.value.servers ?? []).length : 0;
  if (servers) navCounts.set('mcp', { value: servers, text: number(servers), label: `${plural(servers, 'MCP server')} recognized`, tone: 'neutral', waits: false });
  const critical = questions.ok ? questions.value.open_critical_questions ?? 0 : 0;
  if (critical) navCounts.set('questionnaires', { value: critical, text: number(critical), label: `${critical} critical questions open`, tone: 'attention' });
  const demand = current().params.demand ?? focusDemand ?? (status.ok ? status.value.active_demand?.id : null);
  if (demand) {
    const [view, decisions] = await Promise.all([attempt(paths.demand(demand)), attempt(paths.decisions(demand))]);
    const open = decisions.ok ? (decisions.value.decisions ?? []).filter((item) => OPEN_DECISION.has(item.status)).length : 0;
    if (open) navCounts.set('decisions', { value: open, text: number(open), label: `${open} decisions open`, tone: 'attention' });
    if (view.ok) {
      const failing = (view.value.exit_gates ?? []).filter((gate) => !gate.passed && gate.status === 'failed').length;
      if (failing) navCounts.set('gates', { value: failing, text: number(failing), label: `${failing} exit gates failing`, tone: 'negative' });
    }
  }
  if (status.ok) showProject(status.value);
  showCounts(navCounts);
  showDemand(current());
}

function showProject(status) {
  const info = status.project ?? {};
  const governance = info.governance_drifted ? 'drifted' : info.governance_valid === false ? 'invalid' : shortHash(info.governance_hash);
  project.replaceChildren(
    h('span', { class: 'nav-project-name' }, info.name ?? 'Project'),
    h('span', { class: 'nav-project-meta' },
      h('span', { class: 'code' }, status.branch ?? ''),
      h('span', { class: 'status' }, mark(info.governance_valid === false || info.governance_drifted ? 'attention' : 'positive'), h('span', null, `Governance ${governance}`))));
}

/* The demand in focus: one switcher in the bar, kept across views and visits. */
const ITEM_PARAMS = ['task', 'session', 'request', 'capture', 'id', 'doc', 'element', 'pane'];
let demandKey = '';
let demandControl = null;
async function showDemand(route) {
  const [list, status] = await Promise.all([attempt(paths.demands), attempt(paths.status)]);
  const demands = list.ok ? list.value.demands ?? [] : [];
  const chosen = chosenDemand(demands, status.ok ? status.value : null, route.params);
  focusDemand = chosen?.id ?? null;
  const key = `${demands.map((item) => `${item.id}:${item.state}`).join(',')}|${focusDemand}`;
  if (key === demandKey) return;
  demandKey = key;
  if (!demands.length) {
    demandSlot.replaceChildren();
    demandControl = null;
    return;
  }
  demandControl = selectMenu(demands.map((item) => [item.id, `${item.id}  ${item.title}`]), focusDemand, (value) => {
    rememberDemand(value);
    const now = current();
    const params = Object.fromEntries(Object.entries(now.params).filter(([name]) => !ITEM_PARAMS.includes(name)));
    navigate(now.view, { ...params, demand: value });
  }, { 'aria-labelledby': 'bar-demand-label', class: 'select-demand' });
  demandSlot.replaceChildren(h('span', { class: 'bar-demand-label', id: 'bar-demand-label' }, 'Demand'), demandControl);
  showCounts(navCounts);
}

function chooseDemand() {
  const control = demandControl?.control;
  if (!control) return;
  control.focus();
  control.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true }));
}

/* Breadcrumbs: group, view and the item open in it, each a link. */
function crumbs(route, entry) {
  if (!entry) return null;
  const group = GROUPS.find((item) => item.title === entry.group);
  const first = group?.views[0]?.[0] ?? route.view;
  const keep = route.params.demand ? { demand: route.params.demand } : demandParams();
  const item = itemOf(route);
  const trail = [
    [[h('span', { class: 'area-dot', 'aria-hidden': 'true' }), entry.group], href(first, first === 'overview' ? {} : keep)],
    [entry.title, href(route.view, route.view === 'overview' ? {} : keep)],
    item ? [item, location.hash] : null,
  ].filter(Boolean);
  return h('nav', { class: 'crumbs', 'aria-label': 'Breadcrumb' }, h('ol', null, trail.map(([label, target], index) => h('li', null,
    index ? icon('chevron-right', { size: 14, className: 'crumb-sep' }) : null,
    h('a', { class: 'crumb', href: target, 'aria-current': index === trail.length - 1 ? 'page' : null }, label)))));
}

// The item each view opens, by the parameter that names it.
const ITEM_OF = {
  overview: ['demand'], tasks: ['task'], debugging: ['session'], network: ['request', 'capture'], evidence: ['id'], decisions: ['id'],
  hooks: ['id'], glossary: ['element'], specifications: ['doc'], documents: ['path'],
};
function itemOf(route) {
  const key = (ITEM_OF[route.view] ?? []).find((name) => route.params[name]);
  if (!key) return null;
  return ['doc', 'path'].includes(key) ? route.params[key].split('/').pop() : route.params[key];
}

function remember(route, entry) {
  if (!entry) return;
  const item = itemOf(route);
  const known = item ? catalog().find((found) => found.id === item) : null;
  const params = item ? route.params : (route.view === 'overview' ? {} : (route.params.demand ? { demand: route.params.demand } : {}));
  visit({
    key: item ? `item:${item}` : `view:${route.view}`, view: route.view, params, icon: route.view, recent: true,
    id: item ?? '', kind: known?.kind ?? (item ? entry.title : entry.group), title: known?.title ?? (item ? entry.title : entry.title), short: item ?? entry.title,
  });
  return item ? `item:${item}` : `view:${route.view}`;
}

/* Connection */
const CONNECTION = {
  live: ['positive', 'Live'], connecting: ['neutral', 'Connecting'], reconnecting: ['attention', 'Reconnecting'],
  offline: ['negative', 'Offline'], snapshot: ['neutral', 'Report snapshot'],
};
function showConnection(state) {
  const [tone, label] = CONNECTION[state] ?? CONNECTION.connecting;
  connection.replaceChildren(mark(tone), h('span', null, label));
  connection.title = state === 'snapshot' ? 'A static report: nothing updates.' : 'Lifecycle events from the runtime';
}

/* Views */
function skeleton() {
  return h('div', { class: 'skeleton', 'aria-hidden': 'true' }, h('div', { class: 'skeleton-line' }), h('div', { class: 'skeleton-line' }), h('div', { class: 'skeleton-line' }));
}

function notFound(route) {
  return h('div', { class: 'view' },
    h('h1', { class: 'page-title', tabindex: '-1', id: 'view-title' }, 'No such view'),
    h('p', { class: 'page-lede' }, `The address names "${route.view}", which the Studio does not have. `,
      h('a', { class: 'link', href: href('overview') }, 'Go to the overview'), '.'));
}

function position() {
  const active = document.activeElement;
  return { scroll: scrollY, main: main.scrollTop, focus: active && active !== document.body && main.contains(active) ? (active.id || null) : null };
}

async function renderView(entry, route, read) {
  const ctx = {
    params: route.params, view: route.view, load: read.load, text: read.text, attempt: read.attempt,
    navigate, update, href, canWrite: canWrite(), token, refusal: writeRefusal(), snapshot: isSnapshot,
  };
  try {
    return h('div', { class: 'view', data: { view: route.view } }, await entry.module.render(ctx));
  } catch (error) {
    console.error(error);
    return h('div', { class: 'view' },
      h('h1', { class: 'page-title', tabindex: '-1', id: 'view-title' }, entry.title),
      errorNotice(error.identifier ? error : { message: 'This view failed to render.', identifier: error.name, detail: error.message }));
  }
}

async function show(route, { refresh = false } = {}) {
  const mine = ++renderToken;
  const entry = VIEWS.get(route.view);
  closeNav(false);
  showRail();
  if (route.params.demand) rememberDemand(route.params.demand);
  showDemand(route);
  if (!refresh) showHud(route, { counts: navCounts, linkParams });
  const before = refresh ? position() : null;
  let pending = 0;
  if (!refresh) pending = setTimeout(() => { if (mine === renderToken) main.replaceChildren(skeleton()); }, 140);
  main.setAttribute('aria-busy', 'true');
  const read = reader();
  const node = entry ? await renderView(entry, route, read) : notFound(route);
  clearTimeout(pending);
  if (mine !== renderToken) return;
  shownPaths = read.paths;
  shownView = route.view;
  // A view that arrives slides in from where the owner travelled: sideways between the tabs of an
  // area, up into another area. A refresh of the one on screen stays still.
  const direction = refresh ? '' : travel(shownBefore, route.view);
  if (direction) node.dataset.enter = direction;
  shownBefore = route.view;
  const head = node.querySelector('.page-head');
  if (head) head.prepend(crumbs(route, entry) ?? '');
  linkIdentifiers(node, route);
  main.replaceChildren(node);
  showDockRoute(route, remember(route, entry));
  requestAnimationFrame(() => scanRegions(document));
  main.removeAttribute('aria-busy');
  document.title = `${entry?.title ?? 'Not found'} | A-SDD Studio`;
  if (refresh) {
    main.scrollTop = before.main;
    scrollTo(0, before.scroll);
    if (before.focus) document.getElementById(before.focus)?.focus({ preventScroll: true });
    return;
  }
  scrollTo(0, 0);
  main.scrollTop = 0;
  const target = route.params.id ? document.getElementById(`decision-${route.params.id}`) : null;
  if (target) {
    target.dataset.target = 'true';
    target.scrollIntoView({ block: 'start' });
  }
  // On load the focus stays at the start of the page, so the skip link comes first.
  if (!firstRender) document.getElementById('view-title')?.focus({ preventScroll: true });
  firstRender = false;
}

/* The sidebar is a rail of areas, 56 pixels wide, each opening a flyout of its views. Unfolded,
   it lists every view by its name. Ctrl or Cmd B folds and unfolds it; the choice is kept. */
const RAIL_KEY = 'asdd-studio-rail';
let railToggle = null;
function railChoice() {
  try {
    return localStorage.getItem(RAIL_KEY) ?? 'folded';
  } catch {
    return 'folded';
  }
}
function showRail() {
  const folded = railChoice() === 'folded';
  const changed = document.body.dataset.rail !== (folded ? 'folded' : 'open');
  document.body.dataset.rail = folded ? 'folded' : 'open';
  railToggle?.setAttribute('aria-expanded', String(!folded));
  railToggle?.setAttribute('aria-label', folded ? 'Unfold the sidebar' : 'Fold the sidebar');
  if (railToggle) railToggle.dataset.tip = folded ? 'Unfold' : 'Fold';
  if (changed && nav.querySelector('.nav-views')) renderRail();
}
function toggleRail() {
  const next = railChoice() === 'folded' ? 'open' : 'folded';
  try { localStorage.setItem(RAIL_KEY, next); } catch { /* the choice lasts this visit */ }
  showRail();
}
function mountRail() {
  railToggle = h('button', {
    class: 'button button-icon nav-fold', type: 'button', id: 'nav-fold', 'aria-controls': 'nav', 'aria-keyshortcuts': 'Control+B Meta+B',
    data: { kind: 'quiet' }, on: { click: () => toggleRail() },
  }, icon('panel-left'));
  nav.querySelector('.nav-head')?.append(railToggle);
  mountHud({ navElement: nav });
}

function openNav() {
  document.body.dataset.nav = 'open';
  navToggle.setAttribute('aria-expanded', 'true');
  nav.querySelector('[aria-current="page"], a')?.focus();
}

function closeNav(returnFocus = true) {
  if (document.body.dataset.nav !== 'open') return;
  document.body.dataset.nav = 'closed';
  navToggle.setAttribute('aria-expanded', 'false');
  if (returnFocus) navToggle.focus();
}

// The title of a view takes the focus after a route change, so a screen reader starts there. Its
// ring shows only when the route was changed from the keyboard: the root remembers how the last
// interaction came, and a click or a load leaves the title focused without a ring.
function wireInput() {
  const root = document.documentElement;
  const mark = (input) => { if (root.dataset.input !== input) root.dataset.input = input; };
  addEventListener('keydown', (event) => { if (!['Shift', 'Control', 'Alt', 'Meta'].includes(event.key)) mark('keyboard'); }, true);
  addEventListener('pointerdown', () => mark('pointer'), true);
}

function wire() {
  wireInput();
  navToggle.addEventListener('click', () => (document.body.dataset.nav === 'open' ? closeNav() : openNav()));
  scrim.addEventListener('click', () => closeNav());
  addEventListener('keydown', (event) => {
    if (event.key === 'Escape' && document.body.dataset.nav === 'open') closeNav();
    if ((event.ctrlKey || event.metaKey) && !event.altKey && !event.shiftKey && event.key.toLowerCase() === 'b') {
      event.preventDefault();
      toggleRail();
    }
  });
  wireShortcuts({ current, chooseDemand, stepInArea, openArea, areaKeys: Object.fromEntries(AREAS.map((area) => [area.key, area.id])) });
  onRoute((route, { replace }) => show(route, { refresh: replace && route.view === shownView }));
  subscribe((dropped) => {
    if (dropped.some((path) => shownPaths.has(path))) show(current(), { refresh: true });
    refreshCounts();
  });
  onEvents((kind, payload) => { if (kind === 'state') showConnection(payload); });
}

async function boot() {
  applyTheme(storedTheme());
  showConnection(connectionState());
  mountDock(document.getElementById('dock'));
  mountRail();
  wireRegions();
  wire();
  if (!location.hash) history.replaceState(null, '', href('overview'));
  // The summaries every view starts from are asked for together with the session and the
  // registry, so the first view waits for one round of requests, not three.
  for (const path of [paths.status, paths.demands]) load(path).catch(() => null);
  await Promise.all([loadSession(), loadRegistry()]);
  // The glossary is large and the first view rarely needs it, so it is asked for once that view is
  // drawn, or earlier by a document, which waits for it before it shows, whether it arrives or fails.
  secretsSource(askForGlossary);
  show(current()).finally(askForGlossary);
  refreshCounts();
  connect();
}

let glossaryAsked = false;

function askForGlossary() {
  if (glossaryAsked) return;
  glossaryAsked = true;
  attempt(paths.glossary).then((answer) => learnSecrets(answer.ok ? answer.value : null));
}

boot();
