// An XML document as Markdown, for a pull request or a chat. Deterministic: elements become
// headings or list items, attributes become a short line, secrets stay withheld.

import { parseXml, elements, textOf } from '../core/xml-parser.js';
import { isSecretAttribute, isSecretElement, REDACTED } from '../core/sanitizer.js';
import { sentence } from '../core/format.js';
import { download } from './download.js';

const escape = (text) => String(text).replace(/([\\`*_[\]#|])/g, '\\$1');

function attributeLine(element) {
  const parts = [...element.attributes].filter((attribute) => !attribute.name.startsWith('xmlns'))
    .map((attribute) => `${attribute.name}: ${isSecretAttribute(element.localName, attribute.name) ? REDACTED : attribute.value}`);
  return parts.length ? `\`${parts.join(', ')}\`` : '';
}

function convert(element, depth, lines) {
  const children = elements(element);
  const text = isSecretElement(element.localName) ? REDACTED : textOf(element);
  const label = sentence(element.localName);
  if (!children.length) {
    const ident = element.getAttribute('id') ? `**${escape(element.getAttribute('id'))}** ` : '';
    lines.push(`- ${ident}${escape(text) || label}${attributeLine(element) ? ` ${attributeLine(element)}` : ''}`);
    return;
  }
  const level = Math.min(6, depth + 1);
  lines.push('', `${'#'.repeat(level)} ${label}${element.getAttribute('id') ? ` ${escape(element.getAttribute('id'))}` : ''}`);
  if (attributeLine(element)) lines.push('', attributeLine(element));
  lines.push('');
  for (const child of children) convert(child, depth + 1, lines);
}

export function toMarkdown(text) {
  const document = parseXml(text);
  const lines = [];
  convert(document.documentElement, 0, lines);
  return `${lines.join('\n').replace(/\n{3,}/g, '\n\n').trim()}\n`;
}

export function exportMarkdown(text, name) {
  download(name.replace(/\.(xml|md)$/i, '') + '.md', toMarkdown(text), 'text/markdown');
}
