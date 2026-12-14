// The semantic rendering engine. A document is parsed, its root element is looked up in the
// registry and rendered by its component; components render their children through the same
// lookup. Elements without a component get the generic tree. Deterministic, no model involved.

import { h } from './dom.js';
import { parseXml, elements, textOf, XmlError } from './xml-parser.js';
import { componentFor, fallbackComponent } from './renderer-registry.js';
import { documentLink, isSecretAttribute, isSecretElement, plain, REDACTED } from './sanitizer.js';
import { sourceToggle, documentSource } from '../components/xml-viewer.js';
import { href } from './router.js';

/**
 * options: { scope, path, documents } where documents is the listing of that scope, used to
 * turn relative references into links.
 */
export function createContext(options = {}) {
  const rc = {
    ...options,
    /** Render one element with its component, or the generic tree. */
    render(element) {
      const component = componentFor(element.localName);
      if (component) {
        const node = component.render(element, rc);
        if (node) {
          node.dataset.element = element.localName;
          node.dataset.component = component.name;
          return node;
        }
      }
      const fallback = fallbackComponent();
      const node = fallback(element, rc);
      node.dataset.element = element.localName;
      return node;
    },
    /** Render the children of an element, except the names given. */
    children(element, skip = []) {
      return elements(element).filter((child) => !skip.includes(child.localName)).map((child) => rc.render(child));
    },
    /** Plain text of an element, withheld when the element holds a secret. */
    text(element) {
      if (!element) return '';
      return isSecretElement(element.localName) ? REDACTED : textOf(element);
    },
    attr(element, name) {
      const value = element?.getAttribute(name);
      if (value === null || value === undefined) return '';
      return isSecretAttribute(element.localName, name) ? REDACTED : plain(value);
    },
    source: (element) => sourceToggle(element),
    /** A reference to another document: a link when it is listed, otherwise text. */
    reference(value) {
      const target = documentLink(value, rc.documents, rc.path);
      if (!target) return h('span', { class: 'code' }, value);
      return h('a', { class: 'link code', href: href('documents', { scope: rc.scope, path: target.path }) }, value);
    },
  };
  return rc;
}

/** Render XML text. A parse failure shows the error and the source, never a partial render. */
export function renderDocument(text, options = {}) {
  let document;
  try {
    document = parseXml(text);
  } catch (error) {
    if (!(error instanceof XmlError)) throw error;
    return h('div', { class: 'stack' },
      h('div', { class: 'notice', data: { tone: 'negative' }, role: 'alert' },
        h('p', { class: 'notice-title' }, 'This document cannot be rendered.'),
        h('p', null, error.message),
        error.line ? h('p', { class: 'small muted' }, `Line ${error.line}`) : null),
      documentSource(text, { tone: 'negative' }));
  }
  const rc = createContext(options);
  return h('div', { class: 'doc' }, rc.render(document.documentElement));
}

export { parseXml };
