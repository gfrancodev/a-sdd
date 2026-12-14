// What may reach the screen from a document. The runtime already redacts secrets before it
// serves a document; this is the second line: names that hold secrets are never shown, links
// are text unless they point to another listed document, and text is plain text, always.

const SECRET_NAMES = /(^|[-_.])(secret|secrets|password|passphrase|token|api-key|apikey|private-key|credential|credentials|client-secret)$/i;
const extraSecrets = new Set();
let secretsLearned;
const secretsReady = new Promise((resolve) => { secretsLearned = resolve; });

let askForSecrets = () => {};

/** The app names how the glossary is asked for; it is asked for once, by whoever needs it first. */
export function secretsSource(ask) {
  askForSecrets = ask;
}

/** Resolves once the glossary was read, or could not be: a document waits for it before it shows. */
export function secretsKnown() {
  askForSecrets();
  return secretsReady;
}

/** Mark names the glossary declares as secret. Attribute types or flags containing "secret". */
export function learnSecrets(glossary) {
  for (const element of glossary?.elements ?? []) {
    if (element.secret === true || element.sensitive === true) extraSecrets.add(element.name);
    for (const attribute of element.attributes ?? []) {
      if (/secret/i.test(attribute.type ?? '') || attribute.secret === true) extraSecrets.add(`${element.name}@${attribute.name}`);
    }
  }
  secretsLearned();
}

export function isSecretElement(name) {
  return SECRET_NAMES.test(name) || extraSecrets.has(name);
}

export function isSecretAttribute(element, name) {
  return SECRET_NAMES.test(name) || extraSecrets.has(`${element}@${name}`);
}

export const REDACTED = 'value withheld';

/** Collapse the whitespace of XML text content. */
export function plain(value) {
  return String(value ?? '').replace(/\s+/g, ' ').trim();
}

/**
 * A reference inside a document. Returns the listed document it points to, or null so the
 * caller renders it as text. Absolute URLs, schemes and parent escapes never become links.
 */
export function documentLink(reference, documents, base = '') {
  const value = String(reference ?? '').trim();
  if (!value || /^[a-z][a-z0-9+.-]*:/i.test(value) || value.startsWith('/') || value.startsWith('//')) return null;
  const parts = `${base ? `${base.replace(/[^/]*$/, '')}` : ''}${value}`.split('/');
  const resolved = [];
  for (const part of parts) {
    if (part === '..' && !resolved.length) return null;
    if (part === '..') {
      resolved.pop();
      continue;
    }
    if (part && part !== '.') resolved.push(part);
  }
  const path = resolved.join('/');
  return (documents ?? []).find((item) => item.path === path) ?? null;
}
