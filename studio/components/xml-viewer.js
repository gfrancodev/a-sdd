// The XML behind what is rendered. Every rendered element offers its source; the source is
// built only when opened, and secret values are withheld in it as on the rendered side.

import { h } from '../core/dom.js';
import { codeBlock } from './code.js';
import { sourceOf } from '../core/xml-parser.js';
import { isSecretAttribute, isSecretElement, REDACTED } from '../core/sanitizer.js';

function redact(node) {
  const copy = node.cloneNode(true);
  const walk = (element) => {
    if (isSecretElement(element.localName)) {
      element.textContent = REDACTED;
      return;
    }
    for (const attribute of [...element.attributes]) {
      if (isSecretAttribute(element.localName, attribute.name)) element.setAttribute(attribute.name, REDACTED);
    }
    for (const child of element.children) walk(child);
  };
  walk(copy);
  return copy;
}

/** A disclosure that shows the source of one element. */
export function sourceToggle(element, label = 'XML') {
  const details = h('details', { class: 'xml-source' },
    h('summary', { 'aria-label': `XML source of ${element.localName}${element.getAttribute('id') ? ` ${element.getAttribute('id')}` : ''}` }, label));
  details.addEventListener('toggle', () => {
    if (!details.open || details.querySelector('.code-block')) return;
    details.append(codeBlock(sourceOf(redact(element)), { language: 'xml', label: `XML source of ${element.localName}` }));
  }, { once: false });
  return details;
}

/** The whole document as coloured text, unfolded; the language is guessed when not given. */
export function documentSource(text, { tone, label = 'Document source', language, fold = false } = {}) {
  return codeBlock(text, { language, label, tone, fold });
}

/** Source of a parsed document, redacted. */
export function redactedDocument(document) {
  return sourceOf(redact(document.documentElement));
}
