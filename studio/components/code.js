// Source text with its syntax coloured: XML, JSON and shell, or plain text. A small tokenizer per
// language turns the text into typed tokens, rendered as spans; the colours are theme tokens.
// Line numbers sit in a gutter drawn by CSS, so copying a selection never takes them along.
// Long blocks start folded; large ones build their lines in idle chunks, so a 300 KB document
// never holds the page.

import { h, uid } from '../core/dom.js';
import { icon } from './icons.js';

const WRAP_KEY = 'asdd-studio-code-wrap';
const FOLDED_LINES = 24;
const FIRST_CHUNK = 240;
const CHUNK = 600;
const LANGUAGE_NAMES = { xml: 'XML', json: 'JSON', shell: 'Shell', text: 'Text' };

/* ------------------------------------------------------------------ */
/* Tokenizers: each returns [type, text] pairs that cover the input.  */
/* ------------------------------------------------------------------ */

function scanner(text) {
  const tokens = [];
  let at = 0;
  const push = (type, value) => {
    if (!value) return;
    const last = tokens[tokens.length - 1];
    if (last && last[0] === type) last[1] += value;
    if (!last || last[0] !== type) tokens.push([type, value]);
  };
  const take = (pattern) => {
    pattern.lastIndex = at;
    const match = pattern.exec(text);
    if (!match) return null;
    at = pattern.lastIndex;
    return match[0];
  };
  return { tokens, push, take, get at() { return at; }, set at(value) { at = value; }, get done() { return at >= text.length; } };
}

const XML = {
  comment: /<!--[\s\S]*?(?:-->|$)/y,
  cdata: /<!\[CDATA\[[\s\S]*?(?:\]\]>|$)/y,
  meta: /<[?!][\s\S]*?(?:>|$)/y,
  open: /<\/?/y,
  name: /[A-Za-z_:][-\w.:]*/y,
  space: /\s+/y,
  value: /"[^"]*"?|'[^']*'?/y,
  equals: /=/y,
  close: /\/?>/y,
  entity: /&(?:#\d+|#x[\da-fA-F]+|[A-Za-z][\w.-]*);/y,
  text: /[^<&]+|&/y,
};

function xmlTokens(text) {
  const s = scanner(text);
  while (!s.done) {
    const comment = s.take(XML.comment);
    if (comment !== null) { s.push('comment', comment); continue; }
    const cdata = s.take(XML.cdata);
    if (cdata !== null) { s.push('cdata', cdata); continue; }
    const meta = s.take(XML.meta);
    if (meta !== null) { s.push('meta', meta); continue; }
    const open = s.take(XML.open);
    if (open !== null) {
      s.push('punct', open);
      s.push('tag', s.take(XML.name) ?? '');
      xmlInsideTag(s);
      continue;
    }
    const entity = s.take(XML.entity);
    if (entity !== null) { s.push('entity', entity); continue; }
    s.push('text', s.take(XML.text) ?? text[s.at++]);
  }
  return s.tokens;
}

// Attributes and the end of one tag. A tag left open at the end of the text simply ends there.
function xmlInsideTag(s) {
  while (!s.done) {
    const space = s.take(XML.space);
    if (space !== null) { s.push('text', space); continue; }
    const close = s.take(XML.close);
    if (close !== null) { s.push('punct', close); return; }
    const name = s.take(XML.name);
    if (name !== null) { s.push('attr', name); continue; }
    const equals = s.take(XML.equals);
    if (equals !== null) { s.push('punct', equals); continue; }
    const value = s.take(XML.value);
    if (value !== null) { s.push('string', value); continue; }
    return;
  }
}

const JSON_PATTERNS = {
  string: /"(?:[^"\\\n]|\\.)*"?/y,
  number: /-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?/y,
  keyword: /true|false|null/y,
  space: /\s+/y,
  colon: /\s*:/y,
  other: /[^"\-\d\s]+?/y,
};

function jsonTokens(text) {
  const s = scanner(text);
  while (!s.done) {
    const space = s.take(JSON_PATTERNS.space);
    if (space !== null) { s.push('text', space); continue; }
    const string = s.take(JSON_PATTERNS.string);
    if (string !== null) {
      const after = s.at;
      const isKey = s.take(JSON_PATTERNS.colon) !== null;
      s.at = after;
      s.push(isKey ? 'attr' : 'string', string);
      continue;
    }
    const number = s.take(JSON_PATTERNS.number);
    if (number !== null) { s.push('number', number); continue; }
    const keyword = s.take(JSON_PATTERNS.keyword);
    if (keyword !== null) { s.push('keyword', keyword); continue; }
    s.push('punct', s.take(JSON_PATTERNS.other) ?? text[s.at++]);
  }
  return s.tokens;
}

const SHELL = {
  space: /[ \t]+/y,
  newline: /\n/y,
  comment: /#[^\n]*/y,
  operator: /&&|\|\||[|;&<>()]/y,
  single: /'[^']*'?/y,
  double: /"(?:[^"\\]|\\.)*"?/y,
  variable: /\$(?:\{[^}\n]*\}?|[A-Za-z_]\w*|[@*#?$!\d])/y,
  flag: /--?[A-Za-z0-9][-\w]*(?:=[^\s'"|;&]*)?/y,
  word: /[^\s'"|;&<>()$#]+|[$#]/y,
};

function shellTokens(text) {
  const s = scanner(text);
  let commandNext = true;
  while (!s.done) {
    const space = s.take(SHELL.space);
    if (space !== null) { s.push('text', space); continue; }
    const newline = s.take(SHELL.newline);
    if (newline !== null) { s.push('text', newline); commandNext = true; continue; }
    if (commandNext || /\s$/.test(text.slice(Math.max(0, s.at - 1), s.at)) || s.at === 0) {
      const comment = s.take(SHELL.comment);
      if (comment !== null) { s.push('comment', comment); continue; }
    }
    const operator = s.take(SHELL.operator);
    if (operator !== null) { s.push('punct', operator); commandNext = true; continue; }
    const quoted = s.take(SHELL.single) ?? s.take(SHELL.double);
    if (quoted !== null) { s.push('string', quoted); commandNext = false; continue; }
    const variable = s.take(SHELL.variable);
    if (variable !== null) { s.push('variable', variable); commandNext = false; continue; }
    if (!commandNext) {
      const flag = s.take(SHELL.flag);
      if (flag !== null) { s.push('attr', flag); continue; }
    }
    const word = s.take(SHELL.word) ?? text[s.at++];
    s.push(commandNext && !/=/.test(word) ? 'command' : 'text', word);
    commandNext = commandNext && /=/.test(word);
  }
  return s.tokens;
}

const TOKENIZERS = { xml: xmlTokens, json: jsonTokens, shell: shellTokens, text: (text) => [['text', text]] };

// JSON that came on one line, indented from its own tokens: numbers and strings stay exactly as
// written, so a large integer or an exponent is never rewritten by a parse and a stringify.
function indentJson(text) {
  try { JSON.parse(text); } catch { return text; }
  const units = jsonTokens(text).filter(([type, value]) => type !== 'text' || value.trim())
    .flatMap(([type, value]) => (type === 'punct' ? [...value.replace(/\s+/g, '')].map((char) => ['punct', char]) : [[type, value]]));
  let depth = 0;
  let out = '';
  const pad = () => `\n${'  '.repeat(depth)}`;
  units.forEach(([type, value], index) => {
    const next = units[index + 1]?.[1];
    const previous = units[index - 1]?.[1];
    if (type !== 'punct') {
      out += value;
      return;
    }
    if (value === '{' || value === '[') {
      const closes = (value === '{' && next === '}') || (value === '[' && next === ']');
      if (!closes) depth += 1;
      out += closes ? value : `${value}${pad()}`;
      return;
    }
    if (value === '}' || value === ']') {
      const empty = previous === '{' || previous === '[';
      if (!empty) depth -= 1;
      out += empty ? value : `${pad()}${value}`;
      return;
    }
    out += value === ',' ? `,${pad()}` : value === ':' ? ': ' : value;
  });
  return out;
}

/** The language of a text, from its media type first and its first character otherwise. */
export function guessLanguage(text, mime = '') {
  if (/json/i.test(mime)) return 'json';
  if (/xml|html|svg/i.test(mime)) return 'xml';
  const start = String(text ?? '').trimStart();
  if (start.startsWith('<')) return 'xml';
  if (/^[{[]/.test(start)) {
    try {
      JSON.parse(start);
      return 'json';
    } catch { /* not JSON after all */ }
  }
  return 'text';
}

/** Tokens split into lines; a token that spans lines is cut at each line end. */
function toLines(tokens) {
  const lines = [[]];
  for (const [type, value] of tokens) {
    const parts = value.split('\n');
    parts.forEach((part, index) => {
      if (index) lines.push([]);
      if (part) lines[lines.length - 1].push([type, part]);
    });
  }
  return lines;
}

function lineNode(tokens) {
  return h('span', { class: 'code-line' }, h('span', { class: 'code-text' },
    tokens.length ? tokens.map(([type, value]) => (type === 'text' ? value : h('span', { class: `t-${type}` }, value))) : '\n'));
}

const idle = (work) => (typeof requestIdleCallback === 'function' ? requestIdleCallback(work, { timeout: 120 }) : setTimeout(work, 16));

function storedWrap() {
  try { return localStorage.getItem(WRAP_KEY) !== 'off'; } catch { return true; }
}

/** One inline piece of code, coloured, for a command or a value in a sentence or a cell. */
export function inlineCode(text, language = 'shell') {
  const tokens = (TOKENIZERS[language] ?? TOKENIZERS.text)(String(text ?? ''));
  return h('code', { class: 'code-inline', data: { language } },
    tokens.map(([type, value]) => (type === 'text' ? value : h('span', { class: `t-${type}` }, value))));
}

/**
 * A block of source text. language: xml, json, shell or text (guessed when left out).
 * label names the block for screen readers. fold: start folded when longer than 24 lines.
 * pretty: re-indent JSON that came on one line. tone: negative for a failed output.
 */
export function codeBlock(text, { language, label = 'Source', fold = true, pretty = true, tone, mime } = {}) {
  const original = String(text ?? '');
  const kind = language ?? guessLanguage(original, mime);
  let shown = original;
  if (kind === 'json' && pretty && !original.includes('\n') && original.length < 200000) shown = indentJson(original);
  const lines = toLines((TOKENIZERS[kind] ?? TOKENIZERS.text)(shown));
  if (lines.length > 1 && !lines[lines.length - 1].length) lines.pop();
  const folded = fold && lines.length > FOLDED_LINES + 6;
  const code = h('code', { class: 'code-lines' });
  const pre = h('pre', { class: 'code-pre', id: uid('code'), tabindex: '0', 'aria-label': `${label}, ${LANGUAGE_NAMES[kind] ?? 'Text'}, ${lines.length} ${lines.length === 1 ? 'line' : 'lines'}` }, code);
  pre.style.setProperty('--gutter', `${String(lines.length).length + 1}ch`);
  const block = h('div', { class: 'code-block', data: { language: kind, wrap: String(storedWrap()), folded: folded ? 'true' : null, tone } });

  // Lines are built up to a limit; the rest follow in idle chunks, so the first lines show at once.
  let built = 0;
  let pending = false;
  let limit = folded ? FOLDED_LINES : lines.length;
  const build = (until) => {
    const fragment = document.createDocumentFragment();
    for (; built < Math.min(until, limit); built += 1) fragment.append(lineNode(lines[built]));
    code.append(fragment);
  };
  const more = () => {
    pending = false;
    build(built + CHUNK);
    if (built < limit) schedule();
  };
  const schedule = () => {
    if (pending || built >= limit) return;
    pending = true;
    idle(more);
  };
  build(FIRST_CHUNK);
  schedule();

  const announce = h('span', { class: 'sr-only', role: 'status' });
  const copyLabel = h('span', null, 'Copy');
  const copy = h('button', {
    class: 'code-action', type: 'button', 'aria-label': `Copy the ${label.toLowerCase()}`,
    on: { click: async () => {
      let done = false;
      try {
        await navigator.clipboard.writeText(original);
        done = true;
      } catch {
        const range = document.createRange();
        range.selectNodeContents(code);
        getSelection()?.removeAllRanges();
        getSelection()?.addRange(range);
      }
      copyLabel.textContent = done ? 'Copied' : 'Selected';
      copy.dataset.state = done ? 'copied' : 'selected';
      announce.textContent = done ? 'Copied to the clipboard.' : 'Selected. Press Control C to copy.';
      setTimeout(() => { copyLabel.textContent = 'Copy'; delete copy.dataset.state; announce.textContent = ''; }, 1600);
    } },
  }, icon('copy', { size: 14 }), copyLabel);
  const wrap = h('button', {
    class: 'code-action', type: 'button', 'aria-pressed': String(storedWrap()),
    on: { click: () => {
      const on = wrap.getAttribute('aria-pressed') !== 'true';
      wrap.setAttribute('aria-pressed', String(on));
      block.dataset.wrap = String(on);
      try { localStorage.setItem(WRAP_KEY, on ? 'on' : 'off'); } catch { /* lasts this block */ }
    } },
  }, icon('wrap', { size: 14 }), h('span', null, 'Wrap'));
  const unfold = folded ? h('button', {
    class: 'code-more', type: 'button', 'aria-expanded': 'false', 'aria-controls': pre.id,
    on: { click: () => {
      const open = unfold.getAttribute('aria-expanded') !== 'true';
      unfold.setAttribute('aria-expanded', String(open));
      block.dataset.folded = String(!open);
      unfoldLabel.textContent = open ? 'Show fewer lines' : `Show all ${lines.length} lines`;
      limit = open ? lines.length : limit;
      schedule();
    } },
  }, icon('chevron-down', { size: 14 })) : null;
  const unfoldLabel = h('span', null, `Show all ${lines.length} lines`);
  unfold?.append(unfoldLabel);

  block.append(
    h('div', { class: 'code-bar' },
      h('span', { class: 'code-language' }, LANGUAGE_NAMES[kind] ?? 'Text'),
      h('span', { class: 'code-meta' }, `${lines.length} ${lines.length === 1 ? 'line' : 'lines'}${shown !== original ? ', formatted' : ''}`),
      h('span', { class: 'code-actions' }, wrap, copy),
      announce),
    pre,
    unfold);
  return block;
}
