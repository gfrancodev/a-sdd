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
import { number, shortHash, sentence } from './format.js';
import { mark, errorNotice } from '../components/ui.js';
import { GROUPS, VIEWS, CODES } from '../views/index.js';
import { mountDock, showDockRoute } from '../components/dock.js';
import '../renderers/index.js';

const main = document.getElementById('main');
const nav = document.getElementById('nav');
const project = document.getElementById('bar-project');
const connection = document.getElementById('connection');
const themeButton = document.getElementById('theme');
const navToggle = document.getElementById('nav-toggle');
const darkSheet = document.getElementById('theme-dark');

let renderToken = 0;
let shownPaths = new Set();
let shownView = '';
let firstRender = true;

/* Theme: system, light or dark. The dark sheet is switched by its media attribute. */
const THEMES = ['system', 'light', 'dark'];
function applyTheme(theme) {
  darkSheet.media = { system: '(prefers-color-scheme: dark)', light: 'not all', dark: 'all' }[theme];
  document.documentElement.dataset.theme = theme;
  themeButton.replaceChildren(h('span', { class: 'theme-label' }, `Theme: ${sentence(theme).toLowerCase()}`));
  themeButton.setAttribute('aria-label', `Colour theme ${theme}. Change theme.`);
  try { localStorage.setItem('asdd-studio-theme', theme); } catch { /* storage refused: the choice lasts for the page */ }
}
function storedTheme() {
  try { return THEMES.includes(localStorage.getItem('asdd-studio-theme')) ? localStorage.getItem('asdd-studio-theme') : 'system'; } catch { return 'system'; }
}

/* Navigation */
const navCounts = new Map();
function buildNav(route) {
  nav.replaceChildren(...GROUPS.map((group) => h('div', { class: 'nav-group' },
    h('h2', { class: 'nav-heading', id: `nav-${group.title}` }, group.title),
    h('ul', { 'aria-labelledby': `nav-${group.title}` }, group.views.map(([id, title]) => h('li', null,
      h('a', {
        class: 'nav-link', href: href(id, route.params.demand ? { demand: route.params.demand } : {}),
        'aria-current': id === route.view ? 'page' : null, data: { view: id },
      }, h('span', { class: 'nav-code', 'aria-hidden': 'true' }, CODES[id] ?? title.slice(0, 2).toUpperCase()), h('span', { class: 'nav-text' }, title), navCounts.get(id) ? h('span', { class: 'nav-count', 'aria-label': navCounts.get(id).label }, navCounts.get(id).text) : null)))))));
}

const OPEN_DECISION = new Set(['unresolved', 'conflicting']);

async function refreshCounts() {
  const [status, questions] = await Promise.all([attempt(paths.status), attempt(paths.questions)]);
  navCounts.clear();
  const critical = questions.ok ? questions.value.open_critical_questions ?? 0 : 0;
  if (critical) navCounts.set('questionnaires', { text: number(critical), label: `${critical} critical questions open` });
  const demand = current().params.demand ?? (status.ok ? status.value.active_demand?.id : null);
  if (demand) {
    const [view, decisions] = await Promise.all([attempt(paths.demand(demand)), attempt(paths.decisions(demand))]);
    const open = decisions.ok ? (decisions.value.decisions ?? []).filter((item) => OPEN_DECISION.has(item.status)).length : 0;
    if (open) navCounts.set('decisions', { text: number(open), label: `${open} decisions open` });
    if (view.ok) {
      const failing = (view.value.exit_gates ?? []).filter((gate) => !gate.passed && gate.status === 'failed').length;
      if (failing) navCounts.set('gates', { text: number(failing), label: `${failing} exit gates failing` });
    }
  }
  if (status.ok) showProject(status.value);
  buildNav(current());
}

function showProject(status) {
  const info = status.project ?? {};
  project.replaceChildren(
    h('span', { class: 'strong' }, info.name ?? 'Project'),
    h('span', { class: 'code' }, status.branch ?? ''),
    h('span', { class: 'status' }, mark(info.governance_valid === false || info.governance_drifted ? 'attention' : 'positive'),
      h('span', null, `Governance ${info.governance_drifted ? 'drifted' : info.governance_valid === false ? 'invalid' : shortHash(info.governance_hash)}`)));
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

function remember() {
  const active = document.activeElement;
  return { scroll: scrollY, focus: active && active !== document.body && main.contains(active) ? (active.id || null) : null };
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
  document.body.dataset.nav = 'closed';
  navToggle.setAttribute('aria-expanded', 'false');
  if (!refresh) buildNav(route);
  showDockRoute(route);
  const before = refresh ? remember() : null;
  let pending = 0;
  if (!refresh) pending = setTimeout(() => { if (mine === renderToken) main.replaceChildren(skeleton()); }, 140);
  main.setAttribute('aria-busy', 'true');
  const read = reader();
  const node = entry ? await renderView(entry, route, read) : notFound(route);
  clearTimeout(pending);
  if (mine !== renderToken) return;
  shownPaths = read.paths;
  shownView = route.view;
  // A view that arrives rises into place; a refresh of the one on screen stays still.
  if (!refresh) node.dataset.enter = 'true';
  main.replaceChildren(node);
  main.removeAttribute('aria-busy');
  document.title = `${entry?.title ?? 'Not found'} | A-SDD Studio`;
  if (refresh) {
    scrollTo(0, before.scroll);
    if (before.focus) document.getElementById(before.focus)?.focus({ preventScroll: true });
    return;
  }
  scrollTo(0, 0);
  // On load the focus stays at the start of the page, so the skip link comes first.
  if (!firstRender) document.getElementById('view-title')?.focus({ preventScroll: true });
  firstRender = false;
}

function wire() {
  themeButton.addEventListener('click', () => {
    const next = THEMES[(THEMES.indexOf(document.documentElement.dataset.theme) + 1) % THEMES.length];
    applyTheme(next);
  });
  navToggle.addEventListener('click', () => {
    const open = document.body.dataset.nav !== 'open';
    document.body.dataset.nav = open ? 'open' : 'closed';
    navToggle.setAttribute('aria-expanded', String(open));
    if (open) nav.querySelector('[aria-current="page"], a')?.focus();
  });
  addEventListener('keydown', (event) => {
    if (event.key === 'Escape' && document.body.dataset.nav === 'open') {
      document.body.dataset.nav = 'closed';
      navToggle.setAttribute('aria-expanded', 'false');
      navToggle.focus();
    }
  });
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
