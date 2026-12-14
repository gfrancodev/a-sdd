// DOM construction without markup strings. Every node of the interface is built here,
// with createElement and textContent, so no document content is ever parsed as HTML.

const SVG_NAMESPACE = 'http://www.w3.org/2000/svg';
const FORBIDDEN = /^(on.*|style|innerhtml|outerhtml|srcdoc)$/i;

function append(parent, children) {
  for (const child of children.flat(Infinity)) {
    if (child === null || child === undefined || child === false) continue;
    parent.append(child instanceof Node ? child : document.createTextNode(String(child)));
  }
  return parent;
}

function apply(node, props) {
  for (const [name, value] of Object.entries(props ?? {})) {
    if (value === null || value === undefined || value === false) continue;
    if (name === 'on') {
      for (const [type, listener] of Object.entries(value)) node.addEventListener(type, listener);
      continue;
    }
    if (name === 'data') {
      for (const [key, item] of Object.entries(value)) {
        if (item !== null && item !== undefined && item !== false) node.dataset[key] = String(item);
      }
      continue;
    }
    if (FORBIDDEN.test(name)) throw new Error(`attribute ${name} is not allowed`);
    node.setAttribute(name, value === true ? '' : String(value));
  }
  return node;
}

/** Build an HTML element: h('p', { class: 'muted' }, 'text', child). */
export function h(tag, props, ...children) {
  return append(apply(document.createElement(tag), props), children);
}

/** Build an SVG element. */
export function s(tag, props, ...children) {
  return append(apply(document.createElementNS(SVG_NAMESPACE, tag), props), children);
}

export function fragment(...children) {
  return append(document.createDocumentFragment(), children);
}

/** Text with `code spans` turned into code elements. */
export function rich(text) {
  const parts = String(text ?? '').split('`');
  return parts.map((part, index) => (index % 2 === 1 ? h('code', { class: 'code' }, part) : part));
}

let sequence = 0;

export function uid(prefix) {
  sequence += 1;
  return `${prefix}-${sequence}`;
}
