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
  'environment', 'harnesses', 'glossary', 'documents'];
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

// 5. Writes: through the token on the mock; refused without one; hidden in a report.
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
  for (const view of ['questionnaires', 'decisions', 'traceability', 'agents', 'skills', 'environment', 'worktrees', 'branches']) {
    const { page } = await open(context, view);
    const said = await page.locator('#main .notice').allTextContents();
    check(`${view} says what is not served`, said.some((text) => /not available|not served|no task graph|does not/i.test(text)), said[0]?.slice(0, 90));
    await page.close();
  }
  await context.close();
}

await browser.close();
const failed = results.filter((item) => !item.ok);
console.log(`\n${results.length - failed.length} passed, ${failed.length} failed (${mode} at ${base})`);
process.exitCode = failed.length;
