// One cache of what the server answered, keyed by endpoint path. Views read through it; the
// event stream invalidates entries and the app renders again. State is never patched locally.

import { ApiError, getJson, getText } from './api.js';

const entries = new Map();
const listeners = new Set();

function fetchEntry(path, kind) {
  const entry = { promise: null, value: undefined, error: null };
  entry.promise = (kind === 'text' ? getText(path) : getJson(path)).then(
    (value) => {
      entry.value = value;
      return value;
    },
    (error) => {
      entry.error = error;
      // A missing endpoint stays missing until the page reloads, so it is asked once. Other
      // failures are not cached: the next render asks again.
      if (!isMissing(error) && entries.get(path) === entry) entries.delete(path);
      throw error;
    },
  );
  entries.set(path, entry);
  return entry;
}

/** Read an endpoint. The answer is shared until something invalidates it. */
export function load(path, kind = 'json') {
  const entry = entries.get(path) ?? fetchEntry(path, kind);
  return entry.promise;
}

// Only an unknown route means the server lacks the endpoint. Any other 404 is an answer about
// the project (no checkpoint yet, no such record) and is asked again after the next change.
const UNKNOWN_ROUTE = new Set(['STUDIO_ROUTE_UNKNOWN', 'NOT_IN_SNAPSHOT']);
export const isMissing = (error) =>
  error instanceof ApiError && ([405, 501].includes(error.status) || (error.status === 404 && UNKNOWN_ROUTE.has(error.identifier)));

/**
 * Read an endpoint the server may not serve yet. Never throws: a missing endpoint is an
 * answer the view shows, not a failure of the view.
 */
export async function attempt(path, kind = 'json') {
  try {
    return { ok: true, value: await load(path, kind) };
  } catch (error) {
    return { ok: false, missing: isMissing(error), error };
  }
}

/**
 * A reader bound to one render. It records every endpoint the render reads, so an event can
 * tell whether it touched what is on screen.
 */
export function reader() {
  const paths = new Set();
  return {
    paths,
    load: (path, kind) => {
      paths.add(path);
      return load(path, kind);
    },
    text: (path) => {
      paths.add(path);
      return load(path, 'text');
    },
    attempt: (path, kind) => {
      paths.add(path);
      return attempt(path, kind);
    },
  };
}

export function peek(path) {
  return entries.get(path)?.value;
}

/** Drop every entry the predicate selects and tell the listeners which ones. */
export function invalidate(predicate) {
  const dropped = [];
  for (const [path, entry] of [...entries]) {
    if (entry.error && isMissing(entry.error)) continue;
    if (predicate(path)) {
      entries.delete(path);
      dropped.push(path);
    }
  }
  if (dropped.length) for (const listener of listeners) listener(dropped);
  return dropped;
}

export function subscribe(listener) {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

/** Every successful answer in the cache, for the HTML export. */
export function snapshotEntries() {
  const result = {};
  for (const [path, entry] of entries) if (entry.value !== undefined) result[path] = entry.value;
  return result;
}
