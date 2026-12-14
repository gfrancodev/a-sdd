// XML parsing for documents. DOMParser never fetches external entities, and a document that
// declares a document type is refused before parsing, so no entity can be expanded at all.

export class XmlError extends Error {
  constructor(message, line) {
    super(message);
    this.name = 'XmlError';
    this.line = line ?? null;
  }
}

function parserMessage(document) {
  const node = document.getElementsByTagNameNS('*', 'parsererror')[0] ?? document.getElementsByTagName('parsererror')[0];
  if (!node) return null;
  const text = (node.textContent ?? '').replace(/\s+/g, ' ').trim();
  const line = /line\s+(\d+)/i.exec(text)?.[1];
  return { message: text || 'The document is not well formed.', line: line ? Number(line) : null };
}

/** Parse text as XML. Throws XmlError: a broken document is never partly rendered. */
export function parseXml(text) {
  const source = String(text ?? '');
  if (/<!DOCTYPE/i.test(source)) throw new XmlError('The document declares a document type. Declarations are refused, so no entity is expanded.');
  if (!source.trim()) throw new XmlError('The document is empty.');
  const document = new DOMParser().parseFromString(source, 'application/xml');
  const failure = parserMessage(document);
  if (failure) throw new XmlError(failure.message, failure.line);
  return document;
}

/** Child elements, skipping text, comments and processing instructions. */
export const elements = (node) => [...(node?.children ?? [])];

export const childNamed = (node, name) => elements(node).find((child) => child.localName === name) ?? null;

export const childrenNamed = (node, name) => elements(node).filter((child) => child.localName === name);

/** Text of an element with its whitespace collapsed. */
export function textOf(node) {
  return (node?.textContent ?? '').replace(/\s+/g, ' ').trim();
}

/** Text of the named child, or ''. */
export const childText = (node, name) => textOf(childNamed(node, name));

/** True when the element holds only text (or nothing). */
export const isLeaf = (node) => node && node.children.length === 0;

/** The source of one element, as it is in the document. */
export function sourceOf(node) {
  const text = new XMLSerializer().serializeToString(node);
  // Re-indent: the element keeps the indentation it had in the file, except its first line.
  const lines = text.split('\n');
  const indents = lines.slice(1).filter((line) => line.trim()).map((line) => /^\s*/.exec(line)[0].length);
  const cut = indents.length ? Math.max(0, Math.min(...indents) - 2) : 0;
  return lines.map((line, index) => (index === 0 ? line : line.slice(Math.min(cut, /^\s*/.exec(line)[0].length)))).join('\n')
    .replace(/ xmlns="[^"]*"/, '');
}
