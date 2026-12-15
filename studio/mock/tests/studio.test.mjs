// DEVELOPMENT ONLY. Browser tests of the Studio, with Playwright in an isolated context.
//
//   PLAYWRIGHT_MODULE=/path/to/node_modules/playwright/index.mjs \
//   AXE_PATH=/path/to/node_modules/axe-core/axe.min.js \
//   CHROME=/path/to/chrome-headless-shell \
//   node studio/mock/tests/studio.test.mjs --base http://127.0.0.1:18778 --out /tmp/shots [--mode mock|real|older-runtime]
//
// Exit code is the number of failed checks. Nothing is installed; the modules are passed in.

import { mkdirSync, readFileSync } from 'node:fs';

const args = Object.fromEntries(process.argv.slice(2).reduce((pairs, value, index, list) => (value.startsWith('--') ? [...pairs, [value.slice(2), list[index + 1]]] : pairs), []));
const base = args.base ?? 'http://127.0.0.1:18778';
const out = args.out ?? '/tmp/asdd-studio-tests';
const mode = args.mode ?? 'mock';
mkdirSync(out, { recursive: true });
const { chromium } = await import(process.env.PLAYWRIGHT_MODULE ?? 'playwright');
const axeSource = process.env.AXE_PATH ? readFileSync(process.env.AXE_PATH, 'utf8') : null;

const VIEWS = ['overview', 'projects', 'brainstorming', 'planning', 'specifications', 'tasks', 'decisions', 'evidence', 'traceability', 'costs',
  'governance', 'questionnaires', 'gates', 'hooks', 'quality', 'security', 'audit', 'debugging', 'network', 'delivery', 'branches', 'worktrees', 'agents', 'skills',
  'mcp', 'environment', 'harnesses', 'glossary', 'documents'];
const MAIN_FLOWS = ['overview', 'tasks', 'gates', 'specifications', 'evidence', 'governance', 'questionnaires', 'costs'];
const results = [];
const check = (name, ok, detail = '') => {
  results.push({ name, ok, detail });
  console.log(`${ok ? 'pass' : 'FAIL'}  ${name}${detail ? `  ${detail}` : ''}`);
};

const browser = await chromium.launch({ executablePath: process.env.CHROME || undefined });

async function open(context, route) {
  const page = await context.newPage();
  const errors = [];
  page.on('pageerror', (error) => errors.push(error.message));
  page.on('console', (message) => {
    // A 404 of an endpoint the runtime does not serve yet is expected and shown by the view.
    if (message.type() === 'error' && !/status of (404|412)/.test(message.text())) errors.push(message.text());
  });
  await page.goto(`${base}/#/${route}`);
  await ready(page);
  return { page, errors };
}

async function ready(page) {
  await page.waitForFunction(() => !document.getElementById('main').hasAttribute('aria-busy') && document.querySelector('#main .view'), null, { timeout: 20000 });
  await page.waitForTimeout(120);
}

// 1. Every view renders without a script error and without a failure notice of its own.
{
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  for (const view of VIEWS) {
    const { page, errors } = await open(context, view);
    const failed = await page.locator('#main .notice[data-tone="negative"][role="alert"]').allTextContents();
    const rendered = await page.locator('#main .view').count();
    const viewFailure = failed.filter((text) => /failed to render/i.test(text));
    check(`view ${view} renders`, rendered === 1 && !errors.length && !viewFailure.length, [...errors, ...viewFailure].join(' | ').slice(0, 200));
    await page.close();
  }
  await context.close();
}

// 2. Main flows in both themes at 360, 768 and 1440, with no horizontal overflow of the page.
for (const scheme of ['light', 'dark']) {
  for (const width of [360, 768, 1440]) {
    const context = await browser.newContext({ viewport: { width, height: 900 }, colorScheme: scheme, reducedMotion: 'reduce' });
    for (const view of MAIN_FLOWS) {
      const { page } = await open(context, view);
      const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
      const background = await page.evaluate(() => getComputedStyle(document.body).backgroundColor);
      check(`${view} ${width}px ${scheme} fits`, overflow <= 0, `overflow ${overflow}px, canvas ${background}`);
      await page.screenshot({ path: `${out}/${mode}-${view}-${width}-${scheme}.png`, fullPage: width === 1440 });
      await page.close();
    }
    await context.close();
  }
}

// 3. Keyboard only: skip link, navigation, tabs, the dependency graph.
{
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  const { page } = await open(context, 'overview');
  await page.keyboard.press('Tab');
  const skip = await page.evaluate(() => document.activeElement?.className);
  check('first Tab reaches the skip link', skip === 'skip-link', skip);
  await page.keyboard.press('Enter');
  check('skip link moves focus to the content', await page.evaluate(() => document.activeElement?.id === 'main' || document.getElementById('main').contains(document.activeElement)));
  await page.focus('#nav a[data-view="tasks"]');
  await page.keyboard.press('Enter');
  await ready(page);
  check('Enter on a navigation link opens the view and focuses its title', await page.evaluate(() => location.hash.startsWith('#/tasks') && document.activeElement?.id === 'view-title'));
  const ring = await page.evaluate(() => {
    const link = document.querySelector('#nav a');
    link.focus();
    const style = getComputedStyle(link);
    return `${style.outlineStyle} ${style.outlineWidth}`;
  });
  check('focus is visible', !ring.startsWith('none'), ring);
  const tab = page.locator('#main [role="tab"][aria-selected="true"]').first();
  if (await tab.count()) {
    await tab.focus();
    // The constellation is the first layout: ArrowRight reaches the board, ArrowLeft returns.
    await page.keyboard.press('ArrowRight');
    await ready(page);
    const board = await page.evaluate(() => /tab=board/.test(location.hash));
    await page.locator('#main [role="tab"][aria-selected="true"]').first().focus();
    await page.keyboard.press('ArrowLeft');
    await ready(page);
    check('arrow keys move between tabs', board && await page.evaluate(() => /tab=graph/.test(location.hash)));
    const node = page.locator('asdd-task-graph .graph-node[tabindex="0"]');
    if (await node.count()) {
      await node.focus();
      const first = await page.evaluate(() => document.activeElement?.dataset.task);
      await page.keyboard.press('ArrowRight');
      const second = await page.evaluate(() => document.activeElement?.dataset.task);
      check('arrow keys move between graph nodes', Boolean(first && second && first !== second), `${first} to ${second}`);
      await page.keyboard.press('Enter');
      await ready(page);
      check('Enter on a graph node opens the task', await page.evaluate((id) => location.hash.includes(`task=${id}`), second));
    }
  }
  await page.setViewportSize({ width: 360, height: 800 });
  await page.focus('#nav-toggle');
  await page.keyboard.press('Enter');
  check('narrow screens open the navigation from the keyboard', await page.evaluate(() => document.body.dataset.nav === 'open' && document.getElementById('nav-toggle').getAttribute('aria-expanded') === 'true'));
  await page.keyboard.press('Escape');
  check('Escape closes the navigation and returns focus', await page.evaluate(() => document.body.dataset.nav === 'closed' && document.activeElement?.id === 'nav-toggle'));
  await context.close();
}

// 4. Automated accessibility check with axe-core, both themes. Covers part of WCAG, not all.
if (axeSource) {
  for (const scheme of ['light', 'dark']) {
    // bypassCSP only lets the test inject axe; the page itself runs under its policy.
    const context = await browser.newContext({ viewport: { width: 1440, height: 900 }, colorScheme: scheme, bypassCSP: true });
    for (const view of VIEWS) {
      const { page } = await open(context, view);
      await page.addScriptTag({ content: axeSource });
      const report = await page.evaluate(async () => globalThis.axe.run(document, { runOnly: ['wcag2a', 'wcag2aa', 'wcag21aa', 'wcag22aa', 'best-practice'] }));
      const violations = report.violations.map((item) => `${item.id}(${item.nodes.length})`);
      check(`axe ${view} ${scheme}`, !violations.length, violations.join(' '));
      await page.close();
    }
    await context.close();
  }
}

// 5. Navigation: the command palette, the shortcuts and their sheet, breadcrumbs, the demand in
// focus kept across views, identifiers as links and the custom select, all from the keyboard.
{
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  const { page, errors } = await open(context, 'overview');
  const dialogOpen = () => page.evaluate(() => Boolean(document.querySelector('[role="dialog"][aria-modal="true"]')));
  await page.keyboard.press('Control+k');
  check('Ctrl+K opens the command palette with the focus in its field', await dialogOpen() && await page.evaluate(() => document.activeElement?.id === 'palette-input'));
  const before = await page.evaluate(() => document.getElementById('palette-input').getAttribute('aria-activedescendant'));
  await page.keyboard.press('ArrowDown');
  const after = await page.evaluate(() => document.getElementById('palette-input').getAttribute('aria-activedescendant'));
  check('arrow keys move through the places of the palette', Boolean(before && after && before !== after), `${before} to ${after}`);
  await page.keyboard.type('qstn');
  const first = await page.locator('#palette-list [role="option"][aria-selected="true"]').textContent();
  check('the palette matches a view by a fuzzy name', /Questionnaires/.test(first ?? ''), first ?? '');
  await page.keyboard.press('Enter');
  await ready(page);
  check('Enter in the palette opens the place and closes the palette', await page.evaluate(() => location.hash.startsWith('#/questionnaires')) && !(await dialogOpen()));
  const demands = await page.evaluate(async () => ((await (await fetch('/api/v1/demands')).json()).demands ?? []).map((item) => item.id));
  if (demands.length) {
    const wanted = demands[demands.length - 1];
    await page.focus('#dock-command');
    await page.keyboard.press('/');
    check('"/" opens the palette', await dialogOpen());
    await page.keyboard.type(wanted.toLowerCase().replace('-', ''));
    await page.keyboard.press('Enter');
    await ready(page);
    check('the palette finds a demand by its identifier', await page.evaluate((id) => location.hash.startsWith('#/overview') && location.hash.includes(`demand=${id}`), wanted));
  }
  await page.focus('#dock-command');
  await page.keyboard.press('/');
  await page.keyboard.press('Escape');
  check('Escape closes the palette and returns the focus', !(await dialogOpen()) && await page.evaluate(() => document.activeElement?.id === 'dock-command'));
  await page.focus('#dock-command');
  await page.keyboard.press('?');
  const sheet = await page.locator('[role="dialog"]:not([hidden]) h2').textContent().catch(() => '');
  check('"?" opens the sheet of shortcuts', /Keyboard shortcuts/.test(sheet ?? ''), sheet ?? '');
  await page.keyboard.press('Escape');
  check('Escape closes the sheet and returns the focus', !(await dialogOpen()) && await page.evaluate(() => document.activeElement?.id === 'dock-command'));
  await page.goto(`${base}/#/tasks`);
  await ready(page);
  await page.locator('#main').focus();
  await page.keyboard.press(']');
  await ready(page);
  const next = await page.evaluate(() => location.hash);
  await page.keyboard.press('[');
  await ready(page);
  check('"]" and "[" move to the next and the previous view', next.startsWith('#/decisions') && await page.evaluate(() => location.hash.startsWith('#/tasks')), next);
  const crumbs = await page.evaluate(() => [...document.querySelectorAll('#main nav.crumbs a')].map((link) => [link.textContent, link.getAttribute('href'), link.getAttribute('aria-current')]));
  check('the page head carries breadcrumbs of links ending at the current page', crumbs.length >= 2 && crumbs.every(([, target]) => target?.startsWith('#/')) && crumbs.at(-1)[2] === 'page', JSON.stringify(crumbs).slice(0, 160));
  await page.keyboard.press('g');
  await page.keyboard.press('o');
  await ready(page);
  check('"g" then "o" goes to the overview', await page.evaluate(() => location.hash.startsWith('#/overview')));
  await page.goBack();
  await ready(page);
  check('the browser Back button returns to the previous view', await page.evaluate(() => location.hash.startsWith('#/tasks')));
  check('identifiers on the overview are links', await (async () => {
    await page.goto(`${base}/#/overview`);
    await ready(page);
    return (await page.locator('#main a.ref, #main a.id').count()) > 0;
  })());
  if (demands.length > 1) {
    await page.locator('#main').focus();
    await page.keyboard.press('d');
    const expanded = await page.evaluate(() => document.querySelector('#bar-demand [role="combobox"]')?.getAttribute('aria-expanded'));
    await page.keyboard.press('Home');
    await page.keyboard.press('Enter');
    await ready(page);
    const chosen = demands[0];
    check('"d" opens the demand in focus and Enter chooses one', expanded === 'true' && await page.evaluate((id) => location.hash.includes(`demand=${id}`), chosen), expanded ?? 'none');
    // The rail is folded: the views of an area are in its flyout, which the pointer opens.
    await page.hover('#area-controls');
    await page.click('#nav a[data-view="gates"]');
    await ready(page);
    check('the demand in focus is kept when another view opens', await page.evaluate((id) => location.hash.includes(`demand=${id}`) && document.querySelector('#bar-demand [role="combobox"]')?.textContent.includes(id), chosen));
  }
  await page.goto(`${base}/#/evidence`);
  await ready(page);
  const combo = page.locator('#main .toolbar [role="combobox"]').first();
  if (await combo.count()) {
    await combo.focus();
    await page.keyboard.press('ArrowDown');
    const open = await combo.getAttribute('aria-expanded');
    const options = await page.locator('#main .toolbar [role="listbox"]').first().locator('[role="option"]').count();
    await page.keyboard.press('Escape');
    const closed = await combo.getAttribute('aria-expanded');
    const kept = await page.evaluate(() => !/status=/.test(location.hash) && document.activeElement?.getAttribute('role') === 'combobox');
    check('the custom select opens with ArrowDown and Escape closes it without a change', open === 'true' && closed === 'false' && kept, `${open} ${closed}`);
    if (options > 1) {
      await page.keyboard.press('End');
      const label = await combo.getAttribute('aria-activedescendant');
      await page.keyboard.press('Enter');
      await ready(page);
      const value = await page.evaluate(() => document.querySelector('#main .toolbar [role="combobox"]')?.textContent);
      check('End and Enter choose the last option, which the select then shows', Boolean(label) && await page.evaluate(() => /status=/.test(location.hash)) && Boolean(value?.trim()), value ?? '');
    }
  }
  check('navigation runs without a script error', !errors.length, errors.join(' | ').slice(0, 200));
  await context.close();
}
{
  const context = await browser.newContext({ viewport: { width: 390, height: 844 }, hasTouch: true });
  const { page } = await open(context, 'overview');
  await page.click('#dock-command');
  check('on 390 pixels the palette opens from the dock', await page.evaluate(() => document.activeElement?.id === 'palette-input'));
  await page.keyboard.type('tasks');
  await page.keyboard.press('Enter');
  await ready(page);
  check('on 390 pixels the palette opens a view', await page.evaluate(() => location.hash.startsWith('#/tasks')));
  await page.click('#nav-toggle');
  const visible = await page.locator('#nav a[data-view="gates"]').isVisible();
  check('on 390 pixels the Menu button opens the views as a drawer', visible && await page.evaluate(() => document.body.dataset.nav === 'open'));
  await page.click('#nav a[data-view="gates"]');
  await ready(page);
  check('choosing a view in the drawer opens it and closes the drawer', await page.evaluate(() => location.hash.startsWith('#/gates') && document.body.dataset.nav === 'closed'));
  await context.close();
}

// 6. Writes: through the token on the mock; refused without one; hidden in a report.
if (mode === 'mock') {
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  const { page } = await open(context, 'questionnaires?show=open');
  const first = page.locator('article.decision form').first();
  const id = await page.locator('article.decision').first().getAttribute('id');
  await first.locator('button[type="submit"]').click();
  await page.waitForFunction((target) => !document.getElementById(target)?.querySelector('form'), id, { timeout: 10000 }).catch(() => null);
  await ready(page);
  check('answering a question records it and the view refetches', !(await page.locator(`#${id} form`).count()), id);
  const refused = await page.evaluate(async () => (await fetch('/api/v1/governance/questions/GOV-DEP-001/answer', { method: 'POST', body: '{}' })).status);
  check('a write without the token is refused', refused === 403, String(refused));
  await context.close();
}
// A server without an endpoint (an older runtime) must leave each view standing and say so.
if (mode === 'older-runtime') {
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  for (const view of ['questionnaires', 'decisions', 'traceability', 'agents', 'skills', 'mcp', 'environment', 'worktrees', 'branches']) {
    const { page } = await open(context, view);
    const said = await page.locator('#main .notice').allTextContents();
    check(`${view} says what is not served`, said.some((text) => /not available|not served|no task graph|does not/i.test(text)), said[0]?.slice(0, 90));
    await page.close();
  }
  await context.close();
}

// 7. The stage of the overview: the 3D engine with its Canvas 2D fallback, five pictures of the
// same records, its keys, the VIEW popover of the dock, held only, drill in and out.
const stageReading = (page) => page.evaluate(() => {
  const stage = document.querySelector('asdd-stage-field');
  return { picture: stage?.dataset.picture, records: Number(stage?.dataset.records), shown: Number(stage?.dataset.shown), focus: stage?.dataset.focus ?? '', flat: stage?.dataset.flat, pitch: Number(stage?.dataset.pitch), yaw: stage?.dataset.yaw, render: stage?.dataset.render ?? '', renderer: stage?.dataset.renderer };
});
{
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  const { page, errors } = await open(context, 'overview');
  await page.waitForSelector('asdd-stage-field[data-records]');
  const first = await stageReading(page);
  check('the stage renders with WebGL 2 or its Canvas 2D fallback', ['webgl2', 'canvas2d'].includes(first.renderer), first.renderer);
  const counts = [];
  for (const [index, picture] of ['cloud', 'graph', 'bipartite', 'rings', 'brain'].entries()) {
    await page.focus('#stage-surface');
    await page.keyboard.press(String(index + 1));
    await ready(page);
    const reading = await stageReading(page);
    counts.push(`${reading.picture}:${reading.records}`);
    check(`key ${index + 1} shows the ${picture} picture`, reading.picture === picture, `${reading.picture}`);
  }
  check('every picture places the same records', new Set(counts.map((item) => item.split(':')[1])).size === 1 && Number(counts[0].split(':')[1]) > 0, counts.join(' '));
  const words = await page.evaluate(() => document.getElementById('stage-words')?.textContent.toLowerCase() ?? '');
  const missing = VIEWS.filter((view) => !words.includes(view));
  check('the brain lists every view of the menu in its text equivalent', !missing.length, missing.join(', '));
  await page.click('[data-flat-choice="2d"]');
  await page.waitForFunction(() => document.querySelector('asdd-stage-field')?.dataset.flat === 'true', null, { timeout: 5000 }).catch(() => null);
  await page.waitForTimeout(900);
  const flat = await stageReading(page);
  check('2D lays the scene flat, seen from above', flat.flat === 'true' && flat.pitch >= 80, `flat ${flat.flat}, pitch ${flat.pitch}`);
  await page.click('[data-flat-choice="3d"]');
  await page.focus('#stage-surface');
  await page.keyboard.press('1');
  await ready(page);
  await page.focus('#stage-surface');
  const before = (await stageReading(page)).focus;
  await page.keyboard.press('ArrowRight');
  const after = (await stageReading(page)).focus;
  check('arrows move the focus between the things on the map', Boolean(after) && after !== before, `${before} to ${after}`);
  await page.click('#dock-view');
  const popover = await page.evaluate(() => {
    const pop = document.getElementById('dock-view-pop');
    const radios = [...(pop?.querySelectorAll('[role="radiogroup"]')[0]?.querySelectorAll('[role="radio"]') ?? [])];
    return { open: pop && !pop.hidden, radios: radios.length, checked: radios.filter((radio) => radio.getAttribute('aria-checked') === 'true').length, focused: document.activeElement?.getAttribute('role') };
  });
  check('VIEW opens the pictures as a radio group with one checked', popover.open && popover.radios === 5 && popover.checked === 1 && popover.focused === 'radio', JSON.stringify(popover));
  await page.keyboard.press('ArrowRight');
  await ready(page);
  check('an arrow in the radio group changes the picture', (await stageReading(page)).picture === 'graph', (await stageReading(page)).picture);
  await page.keyboard.press('Escape');
  check('Escape closes VIEW and gives the focus back to its button', await page.evaluate(() => document.getElementById('dock-view-pop')?.hidden === true && document.activeElement?.id === 'dock-view'));
  await page.locator('#main').focus();
  await page.keyboard.press('Control+h');
  await ready(page);
  const held = await stageReading(page);
  check('Control H shows only the held records', await page.evaluate(() => location.hash.includes('held=1')) && held.shown <= held.records, `${held.shown} of ${held.records}`);
  await page.keyboard.press('Control+h');
  await ready(page);
  await page.focus('#stage-surface');
  await page.keyboard.press('Escape');
  await ready(page);
  check('Escape on the stage steps out to every demand', await page.evaluate(() => location.hash.includes('scope=all')));
  await page.focus('#stage-surface');
  for (let step = 0; step < 12 && !(await stageReading(page)).focus.startsWith('demand:'); step += 1) await page.keyboard.press('ArrowRight');
  const demand = (await stageReading(page)).focus.slice('demand:'.length);
  await page.keyboard.press('Enter');
  // The camera dives into the cloud first; the arena of the demand follows.
  await page.waitForFunction((id) => location.hash.includes(`demand=${id}`), demand, { timeout: 5000 }).catch(() => null);
  await ready(page);
  check('Enter on a demand drills into it', Boolean(demand) && await page.evaluate((id) => location.hash.includes(`demand=${id}`) && !location.hash.includes('scope=all'), demand), demand);
  check('the stage runs without a script error', !errors.length, errors.join(' | ').slice(0, 200));
  await context.close();
}
{
  // With reduced motion the scene holds still: no drift of the camera between two readings.
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 }, reducedMotion: 'reduce' });
  const { page } = await open(context, 'overview');
  await page.waitForSelector('asdd-stage-field[data-records]');
  const yaw = (await stageReading(page)).yaw;
  await page.waitForTimeout(1500);
  check('with reduced motion the camera stays still', (await stageReading(page)).yaw === yaw, `${yaw} then ${(await stageReading(page)).yaw}`);
  await context.close();
}
{
  // At a desktop width no card or label of the cloud covers another, and the title of the overview
  // takes the focus after a route change without a ring when the change came from the mouse, and
  // with one when it came from the keyboard.
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  const { page, errors } = await open(context, 'overview?scope=all&picture=cloud');
  await page.waitForSelector('asdd-stage-field[data-picture="cloud"]');
  await page.waitForTimeout(1800);
  const boxes = await page.evaluate(() => [...document.querySelectorAll('asdd-stage-field .scene-label')]
    .filter((node) => !node.hidden && !['lobe', 'centre'].includes(node.dataset.kind))
    .map((node) => {
      const box = node.getBoundingClientRect();
      return { key: node.dataset.key, kind: node.dataset.kind, x: box.left, y: box.top, width: box.width, height: box.height };
    }));
  const collisions = boxes.flatMap((a, index) => boxes.slice(index + 1)
    .filter((b) => a.x < b.x + b.width && b.x < a.x + a.width && a.y < b.y + b.height && b.y < a.y + a.height)
    .map((b) => `${a.key} and ${b.key}`));
  const cards = boxes.filter((box) => box.kind === 'demand').length;
  check('the cards of the cloud do not cover each other at 1440 px', cards > 0 && !collisions.length, `${cards} cards, ${boxes.length} labels${collisions.length ? `: ${collisions.join(', ')}` : ''}`);
  const titleState = () => page.evaluate(() => {
    const title = document.getElementById('view-title');
    return { focused: document.activeElement === title, outline: title ? getComputedStyle(title).outlineStyle : '' };
  });
  // The root of the title of a demand leads back to every demand: a route change inside the overview.
  const back = 'a.stage-title-root';
  await page.goto(`${base}/#/overview?demand=DEMAND-001&picture=rings`);
  await ready(page);
  await page.click(back);
  await page.waitForFunction(() => location.hash.includes('scope=all'), null, { timeout: 5000 }).catch(() => null);
  await ready(page);
  const byMouse = await titleState();
  check('after a click the title of the overview has the focus and no ring', byMouse.focused && byMouse.outline === 'none', JSON.stringify(byMouse));
  await page.goto(`${base}/#/overview?demand=DEMAND-001&picture=rings`);
  await ready(page);
  await page.focus(back);
  await page.keyboard.press('Enter');
  await page.waitForFunction(() => location.hash.includes('scope=all'), null, { timeout: 5000 }).catch(() => null);
  await ready(page);
  const byKeyboard = await titleState();
  check('after Enter the title of the overview has the focus and its ring', byKeyboard.focused && byKeyboard.outline !== 'none', JSON.stringify(byKeyboard));
  check('the cloud and the title run without a script error', !errors.length, errors.join(' | ').slice(0, 200));
  await context.close();
}
if (mode === 'mock') {
  // Around the arena of a demand no label or card covers another, nor the legend of the centre:
  // the labels of the sources and the cards of the sectors stand outside the disc.
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  const { page, errors } = await open(context, 'overview?demand=DEMAND-001&picture=rings');
  for (const demand of ['DEMAND-001', 'DEMAND-004']) {
    await page.goto(`${base}/#/overview?demand=${demand}&picture=rings`);
    await page.waitForSelector('asdd-stage-field[data-picture="rings"][data-records]');
    await page.waitForTimeout(1800);
    const boxes = await page.evaluate(() => [...document.querySelectorAll('asdd-stage-field .scene-label')]
      .filter((node) => !node.hidden)
      .map((node) => {
        const box = node.getBoundingClientRect();
        return { key: node.dataset.key, kind: node.dataset.kind, x: box.left, y: box.top, width: box.width, height: box.height };
      }));
    const collisions = boxes.flatMap((a, index) => boxes.slice(index + 1)
      .filter((b) => a.x < b.x + b.width && b.x < a.x + a.width && a.y < b.y + b.height && b.y < a.y + a.height)
      .map((b) => `${a.key} and ${b.key}`));
    const centre = boxes.some((box) => box.kind === 'centre');
    const around = boxes.filter((box) => box.kind === 'source' || box.kind === 'sector').length;
    check(`the labels of the arena of ${demand} cover neither each other nor the centre at 1440 px`, centre && around > 0 && !collisions.length,
      `${around} labels and cards around the centre, ${boxes.length} in all${collisions.length ? `: ${collisions.join(', ')}` : ''}`);
  }
  check('the arenas run without a script error', !errors.length, errors.join(' | ').slice(0, 200));
  await context.close();
}
{
  // Live events travel the brain and blocked lines spark on the graph and the cloud. Every picture
  // is shown while they run, and no frame may fail.
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  const lines = ['task.started', 'evidence.recorded', 'gate.failed', 'decision.recorded', 'debug.started', 'delivery.prepared']
    .map((event, index) => `event: lifecycle\ndata: ${JSON.stringify({ sequence: 90000 + index, event, demand: 'DEMAND-004', at: new Date().toISOString() })}\n\n`).join('');
  await context.route('**/api/v1/events', (route) => route.fulfill({ status: 200, headers: { 'content-type': 'text/event-stream', 'cache-control': 'no-cache' }, body: `retry: 300\n\n${lines}` }));
  const { page, errors } = await open(context, 'overview');
  await page.waitForSelector('asdd-stage-field[data-records]');
  const degraded = [];
  for (const key of ['5', '1', '2', '3', '4', '5', '2', '1']) {
    await page.focus('#stage-surface');
    await page.keyboard.press(key);
    await ready(page);
    await page.waitForTimeout(1300);
    const reading = await stageReading(page);
    if (reading.render === 'degraded') degraded.push(reading.picture);
  }
  const failedViews = await page.locator('#main .notice[role="alert"]').allTextContents();
  check('every picture survives live events and sparks', !errors.length && !degraded.length && !failedViews.some((text) => /failed to render/i.test(text)), [...errors, ...degraded, ...failedViews].join(' | ').slice(0, 200));
  await context.close();
}

// 8. The game panel: rail of areas with flyouts, area tabs, the quick switch wheel, the minimap.
{
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  const { page, errors } = await open(context, 'tasks');
  await page.focus('#area-memory');
  const flyout = await page.evaluate(() => document.querySelector('li.area[data-area="memory"]')?.dataset.open === 'true');
  await page.keyboard.press('ArrowRight');
  const inside = await page.evaluate(() => document.activeElement?.closest('.area-flyout')?.id ?? '');
  await page.keyboard.press('ArrowDown');
  const target = await page.evaluate(() => document.activeElement?.dataset.view ?? '');
  check('focus on an area opens its flyout and ArrowRight enters it', flyout && inside === 'flyout-memory', `${flyout} ${inside}`);
  await page.keyboard.press('Escape');
  check('Escape leaves the flyout back to its area', await page.evaluate(() => document.activeElement?.id === 'area-memory'));
  await page.keyboard.press('ArrowRight');
  await page.keyboard.press('ArrowDown');
  await page.keyboard.press('Enter');
  await ready(page);
  check('Enter on a view of the flyout opens it', Boolean(target) && await page.evaluate((view) => location.hash.startsWith(`#/${view}`), target), target);
  await page.goto(`${base}/#/tasks`);
  await ready(page);
  await page.locator('#main').focus();
  await page.keyboard.press('e');
  await ready(page);
  const next = await page.evaluate(() => location.hash);
  await page.keyboard.press('q');
  await ready(page);
  check('E and Q move to the next and the previous tab of the area', next.startsWith('#/decisions') && await page.evaluate(() => location.hash.startsWith('#/tasks')), next);
  check('the tab of the current view is marked current', await page.evaluate(() => document.querySelector('#area-tabs a[aria-current="page"]')?.textContent.includes('Tasks')));
  await page.keyboard.press('Control+PageDown');
  await ready(page);
  check('Control PageDown also moves to the next tab', await page.evaluate(() => location.hash.startsWith('#/decisions')));
  await page.locator('#main').focus();
  await page.keyboard.press('g');
  await page.keyboard.press('l');
  await ready(page);
  check('"g" then an area key opens that area', await page.evaluate(() => document.body.dataset.area === 'delivery'));
  await page.locator('#main').focus();
  const hashBefore = await page.evaluate(() => location.hash);
  await page.keyboard.down('Backquote');
  await page.keyboard.up('Backquote');
  const wheel = await page.evaluate(() => ({ open: Boolean(document.querySelector('.wheel[role="dialog"]')), radios: document.querySelectorAll('.wheel [role="radio"]').length, checked: document.querySelector('.wheel [aria-checked="true"]')?.textContent ?? '' }));
  check('Backquote opens the quick switch wheel of the seven areas', wheel.open && wheel.radios === 7, JSON.stringify(wheel));
  await page.keyboard.press('Escape');
  await page.waitForFunction(() => !document.querySelector('.wheel'), null, { timeout: 3000 }).catch(() => null);
  check('Escape cancels the wheel without moving', await page.evaluate((hash) => !document.querySelector('.wheel') && location.hash === hash, hashBefore));
  await page.locator('#main').focus();
  await page.keyboard.down('Backquote');
  await page.keyboard.up('Backquote');
  await page.keyboard.press('ArrowLeft');
  const chosen = await page.evaluate(() => document.querySelector('.wheel [aria-checked="true"]')?.dataset.area ?? '');
  await page.keyboard.press('Enter');
  await page.waitForFunction(() => !document.querySelector('.wheel'), null, { timeout: 3000 }).catch(() => null);
  await ready(page);
  check('an arrow and Enter on the wheel open that area', Boolean(chosen) && await page.evaluate((area) => document.body.dataset.area === area && !document.querySelector('.wheel'), chosen), chosen);
  await page.goto(`${base}/#/tasks`);
  await ready(page);
  const mapClosed = await page.evaluate(() => document.getElementById('minimap')?.hidden === true && document.getElementById('map-toggle')?.getAttribute('aria-expanded') === 'false');
  await page.click('#map-toggle');
  const mapOpen = await page.evaluate(() => document.getElementById('minimap')?.hidden === false && Boolean(document.querySelector('#minimap .minimap-node[data-here="true"]')));
  await page.reload();
  await ready(page);
  const remembered = await page.evaluate(() => document.getElementById('minimap')?.hidden === false);
  await page.click('#minimap .minimap-toggle');
  check('the minimap opens from the strip, marks where you are and is remembered', mapClosed && mapOpen && remembered && await page.evaluate(() => document.getElementById('minimap')?.hidden === true), `${mapClosed} ${mapOpen} ${remembered}`);
  const rail = await page.evaluate(() => document.body.dataset.rail);
  await page.locator('#main').focus();
  await page.keyboard.press('Control+b');
  check('Control B unfolds and folds the rail', await page.evaluate((was) => document.body.dataset.rail !== was, rail), rail);
  await page.keyboard.press('Control+b');
  check('the game panel runs without a script error', !errors.length, errors.join(' | ').slice(0, 200));
  await context.close();
}

// The map is an overlay of the device, out of its grid: opening it changes neither the size nor
// the scroll of the main column, and it never sits on a Scroll right button. Below 64rem it takes
// no room at all.
for (const [width, height] of [[1440, 900], [1280, 720]]) {
  const context = await browser.newContext({ viewport: { width, height }, reducedMotion: 'reduce' });
  const page = await context.newPage();
  const frame = () => page.evaluate(() => {
    const main = document.getElementById('main');
    const box = main.getBoundingClientRect();
    const block = document.querySelector('#main .graph-wrap, #main .table-wrap, #main .ledger');
    return JSON.stringify({ main: [box.x, box.y, box.width, box.height].map(Math.round), scroll: [main.scrollHeight, main.scrollTop], block: block ? Math.round(block.getBoundingClientRect().height) : null });
  });
  const moved = [];
  const covered = [];
  for (const view of ['planning', 'tasks', 'evidence']) {
    await page.goto(`${base}/#/${view}`);
    await ready(page);
    await page.evaluate(() => localStorage.setItem('asdd-studio-minimap', 'closed'));
    await page.reload();
    await ready(page);
    const closed = await frame();
    await page.click('#map-toggle');
    await page.waitForTimeout(300);
    const open = await frame();
    const map = await page.evaluate(() => {
      const element = document.getElementById('minimap');
      const style = getComputedStyle(element);
      const box = element.getBoundingClientRect();
      const main = document.getElementById('main').getBoundingClientRect();
      const under = [...document.querySelectorAll('.sideways-button:not([hidden])')].map((button) => button.getBoundingClientRect())
        .filter((rect) => rect.top < main.bottom && rect.bottom > main.top)
        .filter((rect) => rect.left < box.right && rect.right > box.left && rect.top < box.bottom && rect.bottom > box.top);
      return { position: style.position, row: style.gridRowStart, column: style.gridColumnStart, layer: Number(style.zIndex), shown: !element.hidden, under: under.length };
    });
    if (closed !== open || map.position !== 'absolute' || map.row !== 'auto' || map.column !== 'auto' || !map.shown || !(map.layer < 50)) moved.push(`${view} ${closed} ${open} ${JSON.stringify(map)}`);
    if (map.under) covered.push(`${view} ${map.under}`);
    await page.click('#map-toggle');
  }
  check(`at ${width}x${height} the map opens over the view without moving or resizing it`, !moved.length, moved.join(' | ').slice(0, 300));
  check(`at ${width}x${height} the map never covers a Scroll right button`, !covered.length, covered.join(', '));
  await context.close();
}
{
  const context = await browser.newContext({ viewport: { width: 1000, height: 800 } });
  const page = await context.newPage();
  const size = async (state) => {
    await page.evaluate((value) => localStorage.setItem('asdd-studio-minimap', value), state);
    await page.goto(`${base}/#/tasks`);
    await page.reload();
    await ready(page);
    return page.evaluate(() => {
      const box = document.getElementById('main').getBoundingClientRect();
      return `${[box.x, box.y, box.width, box.height].map(Math.round)} ${document.documentElement.scrollHeight} ${getComputedStyle(document.getElementById('minimap')).display}`;
    });
  };
  await page.goto(`${base}/#/tasks`);
  const open = await size('open');
  const closed = await size('closed');
  check('below 64rem the map takes no room, open or closed', open === closed && open.endsWith('none'), `${open} / ${closed}`);
  await context.close();
}

// 9. The desktop fits the window: no page scroll at 1280x720 and 1920x1080 in any view. Smaller
// screens keep the primary navigation one tap away and never scroll sideways.
for (const [width, height] of [[1280, 720], [1920, 1080]]) {
  const context = await browser.newContext({ viewport: { width, height }, reducedMotion: 'reduce' });
  const page = await context.newPage();
  const overflowing = [];
  for (const view of VIEWS) {
    await page.goto(`${base}/#/${view}`);
    await ready(page);
    const size = await page.evaluate(() => ({ height: document.documentElement.scrollHeight, width: document.documentElement.scrollWidth, innerHeight, innerWidth }));
    if (size.height > size.innerHeight || size.width > size.innerWidth) overflowing.push(`${view} ${size.width}x${size.height}`);
  }
  check(`every view fits ${width}x${height} without a page scroll`, !overflowing.length, overflowing.join(', '));
  await context.close();
}
for (const [width, height, items] of [[390, 844, 5], [768, 1024, 7], [1024, 768, 0]]) {
  const context = await browser.newContext({ viewport: { width, height }, hasTouch: width < 1024 });
  const page = await context.newPage();
  const overflowing = [];
  for (const view of ['overview', 'tasks', 'governance', 'evidence', 'network']) {
    await page.goto(`${base}/#/${view}`);
    await ready(page);
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
    if (overflow > 0) overflowing.push(`${view} ${overflow}px`);
  }
  check(`${width}x${height} never scrolls sideways`, !overflowing.length, overflowing.join(', '));
  const reach = await page.evaluate(() => {
    const visible = (element) => element && element.getClientRects().length > 0 && getComputedStyle(element).visibility !== 'hidden';
    const bar = [...document.querySelectorAll('#hud-bar .hud-bar-item')].filter(visible);
    const areas = [...document.querySelectorAll('#nav .area-button')].filter(visible);
    return { bar: bar.length, areas: areas.length, small: bar.filter((item) => item.getBoundingClientRect().height < 44 || item.getBoundingClientRect().width < 44).length };
  });
  const ok = items ? reach.bar === items && !reach.small : reach.areas === 7;
  check(`${width}x${height} shows the primary navigation without opening a menu`, ok, JSON.stringify(reach));
  if (items) {
    await page.locator('#hud-bar .hud-bar-item:not(a)').first().click();
    const sheet = await page.evaluate(() => document.querySelectorAll('.area-sheet a[data-view]').length);
    check(`${width}x${height} one tap on an area shows its views`, sheet > 0, String(sheet));
  }
  await context.close();
}

// 10. Source text is coloured, wraps, copies and folds; sideways regions get their buttons; the
// network view shows phases, filters, the time brush, the detail in tabs and a coloured comparison.
{
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  await context.grantPermissions(['clipboard-read', 'clipboard-write'], { origin: base });
  const { page, errors } = await open(context, 'documents?scope=plugin&path=gates/delivery.xml&as=source');
  const code = await page.evaluate(() => {
    const block = document.querySelector('#main .code-block[data-language="xml"]');
    return block ? { tags: block.querySelectorAll('.t-tag').length, attrs: block.querySelectorAll('.t-attr').length, strings: block.querySelectorAll('.t-string').length, lines: block.querySelectorAll('.code-line').length } : null;
  });
  check('an XML source is coloured by token, with its lines', Boolean(code) && code.tags > 0 && code.attrs > 0 && code.strings > 0 && code.lines > 1, JSON.stringify(code));
  const wrap = page.locator('#main .code-block .code-action[aria-pressed]').first();
  if (await wrap.count()) {
    const was = await wrap.getAttribute('aria-pressed');
    await wrap.click();
    check('Wrap switches the wrapping of long lines', (await wrap.getAttribute('aria-pressed')) !== was && await page.evaluate((state) => document.querySelector('#main .code-block').dataset.wrap !== state, was));
    await wrap.click();
  }
  await page.locator('#main .code-block .code-action:not([aria-pressed])').first().click();
  await page.waitForSelector('#main .code-block .code-action[data-state]', { timeout: 3000 }).catch(() => null);
  const copied = await page.evaluate(async () => ({ label: document.querySelector('#main .code-block .code-action[data-state]')?.textContent ?? '', text: await navigator.clipboard.readText().catch(() => '') }));
  check('Copy puts the source on the clipboard and says so', /Copied/.test(copied.label) && copied.text.includes('<gates'), copied.label);
  const folded = await page.evaluate(async () => {
    const { codeBlock } = await import('/components/code.js');
    const rows = Array.from({ length: 78 }, (_, index) => `  {"line": ${index}}${index < 77 ? ',' : ''}`);
    const block = codeBlock(['[', ...rows, ']'].join('\n'), { label: 'Sample' });
    document.querySelector('#main .view').append(block);
    const more = block.querySelector('.code-more');
    const before = more?.getAttribute('aria-expanded');
    more?.click();
    await new Promise((resolve) => setTimeout(resolve, 400));
    return { before, after: more?.getAttribute('aria-expanded'), folded: block.dataset.folded, lines: block.querySelectorAll('.code-line').length, json: block.dataset.language };
  });
  check('a long block starts folded and unfolds to every line', folded.before === 'false' && folded.after === 'true' && folded.folded === 'false' && folded.lines === 80 && folded.json === 'json', JSON.stringify(folded));
  check('code runs without a script error', !errors.length, errors.join(' | ').slice(0, 200));
  await context.close();
}
{
  const context = await browser.newContext({ viewport: { width: 390, height: 844 }, hasTouch: true });
  const { page } = await open(context, 'evidence');
  await page.waitForTimeout(300);
  const state = () => page.evaluate(() => {
    const track = document.querySelector('.area-tab-track');
    const buttons = [...document.querySelectorAll(`.sideways-button[aria-controls="${track?.id}"]`)];
    return { sideways: track?.dataset.sideways, left: track?.scrollLeft ?? 0, start: buttons.find((item) => item.dataset.side === 'start')?.hidden, end: buttons.find((item) => item.dataset.side === 'end')?.hidden, labels: buttons.map((item) => item.getAttribute('aria-label')).join(',') };
  });
  const before = await state();
  check('a strip that overflows sideways shows a Scroll right button and fades its end', before.sideways === 'true' && before.end === false && before.start === true && before.labels === 'Scroll left,Scroll right', JSON.stringify(before));
  await page.evaluate(() => document.querySelector(`.sideways-button[data-side="end"][aria-controls="${document.querySelector('.area-tab-track').id}"]`).click());
  await page.waitForTimeout(700);
  const after = await state();
  check('Scroll right moves the strip and brings the Scroll left button', after.left > before.left && after.start === false, JSON.stringify(after));
  await context.close();
}
if (mode === 'mock') {
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  const { page, errors } = await open(context, 'network?capture=HAR-001&tab=waterfall');
  const waterfall = await page.evaluate(() => ({ rows: document.querySelectorAll('.wf-row').length, phases: document.querySelectorAll('.wf-phase[data-phase]').length, legend: document.querySelectorAll('.phase-legend [data-phase]').length, groups: document.querySelectorAll('.wf-group-head').length, methods: document.querySelectorAll('.wf-row .method').length }));
  check('the waterfall shows every request by domain, coloured by phase, with a legend', waterfall.rows === 12 && waterfall.phases >= 12 && waterfall.legend === 7 && waterfall.groups === 2 && waterfall.methods === 12, JSON.stringify(waterfall));
  await page.click('#filter-class-5xx');
  await ready(page);
  check('a status chip filters the requests and says how many', await page.evaluate(() => location.hash.includes('class=5xx') && document.querySelectorAll('.wf-row').length === 1 && document.getElementById('filter-class-5xx')?.getAttribute('aria-pressed') === 'true'));
  await page.click('#filter-class-5xx');
  await ready(page);
  await page.focus('#brush-to');
  await page.keyboard.press('PageDown');
  await ready(page);
  const zoomed = await page.evaluate(() => ({ to: new URLSearchParams(location.hash.split('?')[1]).get('to'), focus: document.activeElement?.id, rows: document.querySelectorAll('.wf-row').length }));
  check('the time brush narrows the range from the keyboard and keeps its focus', Boolean(zoomed.to) && zoomed.focus === 'brush-to' && zoomed.rows <= 12, JSON.stringify(zoomed));
  const group = page.locator('.wf-group-head').first();
  await group.click();
  check('a domain group folds', (await group.getAttribute('aria-expanded')) === 'false' && await page.evaluate(() => document.querySelector('.wf-list')?.hidden === true));
  await group.click();
  await page.goto(`${base}/#/network?capture=HAR-001&tab=requests&request=REQ-006&part=redactions`);
  await ready(page);
  const detail = await page.evaluate(() => ({
    tabs: [...document.querySelectorAll('#network-detail [role="tab"]')].map((tab) => tab.textContent.trim().split(' ')[0]).join(','),
    withheld: [...document.querySelectorAll('#network-detail .redaction-list li')].map((item) => item.querySelector('.code')?.textContent).join(','),
    leaked: document.getElementById('network-detail')?.textContent.includes('[REDACTED]'),
  }));
  check('the detail of a request has its five tabs and names what was withheld, never the value', detail.tabs === 'Headers,Payload,Response,Timing,Redactions' && detail.withheld.includes('authorization') && !detail.leaked, JSON.stringify(detail));
  await page.goto(`${base}/#/network?capture=HAR-001&tab=requests&request=REQ-006&part=response`);
  await ready(page);
  check('the response body is coloured as JSON', await page.evaluate(() => Boolean(document.querySelector('#network-detail .code-block[data-language="json"] .t-attr'))));
  await page.goto(`${base}/#/network?capture=HAR-001&tab=compare&against=HAR-002`);
  await ready(page);
  const diff = await page.evaluate(() => ({ removed: document.querySelectorAll('.diff-row[data-change="removed"]').length, rows: document.querySelectorAll('.diff-row').length, fixed: document.querySelector('.anomaly-diff-column[data-change="fixed"]')?.textContent ?? '' }));
  check('the comparison colours each endpoint by its change and lists the fixed anomalies', diff.rows > 0 && diff.removed > 0 && diff.fixed.includes('http.server-error'), JSON.stringify(diff));
  check('the network view runs without a script error', !errors.length, errors.join(' | ').slice(0, 200));
  await context.close();
}

// 11. MCP servers: the view is in the navigation, the brain and the palette, never scrolls
// sideways, and shows what the runtime reports or says plainly that it does not.
{
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  const { page, errors } = await open(context, 'tasks');
  const entry = await page.evaluate(() => {
    const link = document.querySelector('#nav a[data-view="mcp"]');
    return link ? { href: link.getAttribute('href'), area: link.closest('.area')?.dataset.area, text: link.textContent } : null;
  });
  check('the navigation lists MCP servers in the Platform area', Boolean(entry) && entry.href.startsWith('#/mcp') && entry.area === 'platform' && /MCP servers/.test(entry.text), JSON.stringify(entry));
  await page.goto(`${base}/#/overview?picture=brain&scope=all`);
  await ready(page);
  await page.waitForSelector('asdd-stage-field[data-records]');
  const node = await page.evaluate(() => [...document.querySelectorAll('#stage-words a')].find((link) => /MCP servers/.test(link.textContent))?.getAttribute('href') ?? '');
  check('the brain has an MCP servers node that opens the view', node.startsWith('#/mcp'), node);
  await page.keyboard.press('Control+k');
  await page.keyboard.type('mcp servers');
  const option = await page.locator('#palette-list [role="option"][aria-selected="true"]').textContent().catch(() => '');
  await page.keyboard.press('Enter');
  await ready(page);
  check('the palette finds MCP servers and opens it', /MCP servers/.test(option ?? '') && await page.evaluate(() => location.hash.startsWith('#/mcp')), option ?? '');
  const shown = await page.evaluate(() => ({
    title: document.getElementById('view-title')?.textContent ?? '',
    notice: document.querySelector('#main .notice')?.textContent ?? '',
    rows: document.querySelectorAll('#main .mcp-row').length,
  }));
  check('MCP servers shows its servers or says the runtime does not list them', /MCP servers/.test(shown.title) && (shown.rows > 0 || /does not|not available|No MCP server/i.test(shown.notice + (await page.locator('#main').textContent()))), JSON.stringify(shown).slice(0, 200));
  check('MCP servers runs without a script error', !errors.length, errors.join(' | ').slice(0, 200));
  await context.close();
}
for (const [width, height] of [[390, 844], [1440, 900]]) {
  const context = await browser.newContext({ viewport: { width, height }, hasTouch: width < 1024 });
  const page = await context.newPage();
  const overflowing = [];
  for (const tab of ['servers', 'tools', 'sources', 'trust']) {
    await page.goto(`${base}/#/mcp?tab=${tab}${tab === 'tools' ? '&tool=asdd_discover' : ''}`);
    await ready(page);
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
    if (overflow > 0) overflowing.push(`${tab} ${overflow}px`);
  }
  check(`MCP servers never scrolls sideways at ${width}`, !overflowing.length, overflowing.join(', '));
  await context.close();
}
if (axeSource) {
  for (const scheme of ['light', 'dark']) {
    const context = await browser.newContext({ viewport: { width: 1440, height: 900 }, colorScheme: scheme, bypassCSP: true });
    const found = [];
    for (const tab of ['tools', 'sources', 'trust']) {
      const { page } = await open(context, `mcp?tab=${tab}${tab === 'tools' ? '&tool=asdd_discover' : ''}`);
      await page.addScriptTag({ content: axeSource });
      const report = await page.evaluate(async () => globalThis.axe.run(document, { runOnly: ['wcag2a', 'wcag2aa', 'wcag21aa', 'wcag22aa', 'best-practice'] }));
      found.push(...report.violations.map((item) => `${tab}:${item.id}(${item.nodes.length})`));
      await page.close();
    }
    check(`axe MCP servers tabs ${scheme}`, !found.length, found.join(' '));
    await context.close();
  }
}
if (mode === 'mock') {
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  const { page, errors } = await open(context, 'mcp');
  const servers = await page.evaluate(() => ({
    rows: document.querySelectorAll('.mcp-row').length,
    harnesses: [...document.querySelectorAll('.mcp-harness-title')].map((item) => item.firstChild.textContent).join(','),
    asdd: document.querySelectorAll('.mcp-row .asdd-badge').length,
    disabled: document.querySelectorAll('.mcp-state[data-enabled="false"]').length,
    remote: [...document.querySelectorAll('.mcp-row')].filter((row) => row.querySelector('.transport[data-transport="http"]')).map((row) => row.querySelector('.mcp-endpoint').textContent).join(','),
    scopes: [...new Set([...document.querySelectorAll('.mcp-place-head .scope-chip')].map((item) => item.textContent))].sort().join(','),
    count: document.querySelector('#nav a[data-view="mcp"] .nav-count')?.textContent ?? '',
    badge: document.querySelector('#area-platform .area-badge')?.textContent ?? '',
  }));
  check('every recognized server is listed by harness and scope, with the A-SDD entries marked', servers.rows === 12 && servers.harnesses === 'Claude Code,Codex,Cursor,OpenCode' && servers.asdd === 3 && servers.disabled === 2 && servers.scopes === 'Local,Project,User', JSON.stringify(servers));
  check('a remote server shows its host and nothing more', servers.remote === 'Reaches mcp.sentry.dev', servers.remote);
  check('the count of servers is shown beside the view and never adds to what waits', servers.count.startsWith('12') && !servers.badge, `${servers.count} / ${servers.badge}`);
  await page.click('#tab-tools');
  await ready(page);
  const tools = await page.evaluate(() => document.querySelectorAll('#main .table tbody tr').length);
  await page.click('#filter-kind-mutating');
  await ready(page);
  const mutating = await page.evaluate(() => [...document.querySelectorAll('#main .table tbody tr')].map((row) => row.querySelector('.effect')?.dataset.effect));
  check('the tools A-SDD serves filter by their effect', tools === 30 && mutating.length === 10 && mutating.every((effect) => effect === 'mutating'), `${tools} then ${mutating.length}`);
  await page.click('#main .table tbody tr .mcp-tool-link');
  await ready(page);
  const detail = await page.evaluate(() => ({
    current: document.querySelector('.mcp-tool-link[aria-current="true"]')?.textContent ?? '',
    command: document.querySelector('#mcp-tool-detail .code-inline')?.textContent ?? '',
    schema: Boolean(document.querySelector('#mcp-tool-detail .code-block[data-language="json"] .t-attr')),
  }));
  check('a tool opens its detail with the command it runs and its input schema coloured', Boolean(detail.current) && detail.command.startsWith('asdd ') && detail.schema, JSON.stringify(detail));
  await page.goto(`${base}/#/mcp?tab=sources`);
  await ready(page);
  const sources = await page.evaluate(() => ({ rows: document.querySelectorAll('#main .table tbody tr').length, unreadable: document.querySelectorAll('#main .table tbody tr[data-tone="attention"]').length }));
  check('where discovery looked lists every location, the unreadable one marked', sources.rows === 14 && sources.unreadable === 1, JSON.stringify(sources));
  await page.goto(`${base}/#/mcp?tab=trust`);
  await ready(page);
  const trust = await page.evaluate(() => ({ text: document.querySelector('.trust-list')?.textContent ?? '', link: document.querySelector('.trust-list a')?.getAttribute('href') ?? '' }));
  check('trust says MCP output is data and servers never get the credentials, linked to Governance', /MCP output is treated as data/.test(trust.text) && /never receive the session's credentials/.test(trust.text) && trust.link.startsWith('#/governance'), trust.link);
  check('the MCP servers view runs without a script error', !errors.length, errors.join(' | ').slice(0, 200));
  await context.close();
}

await browser.close();
const failed = results.filter((item) => !item.ok);
console.log(`\n${results.length - failed.length} passed, ${failed.length} failed (${mode} at ${base})`);
process.exitCode = failed.length;
