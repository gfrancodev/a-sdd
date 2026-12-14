// Hash routes, so the same interface works served by the runtime and opened as a file:
// #/tasks?demand=DEMAND-004&tab=graph

const listeners = new Set();

export function current() {
  const raw = location.hash.replace(/^#\/?/, '');
  const [name, query = ''] = raw.split('?');
  const params = Object.fromEntries(new URLSearchParams(query));
  return { view: decodeURIComponent(name || 'overview'), params };
}

export function href(view, params = {}) {
  const query = new URLSearchParams();
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== null && value !== '') query.set(key, String(value));
  }
  const text = query.toString();
  return `#/${view}${text ? `?${text}` : ''}`;
}

/** Go to a view. replace keeps the history clean for filters and tabs. */
export function navigate(view, params = {}, { replace = false } = {}) {
  const target = href(view, params);
  if (target === location.hash) return;
  if (replace) {
    history.replaceState(null, '', target);
    for (const listener of listeners) listener(current(), { replace: true });
    return;
  }
  location.hash = target;
}

/** Change some parameters of the current view. */
export function update(changes, options = { replace: true }) {
  const { view, params } = current();
  navigate(view, { ...params, ...changes }, options);
}

export function onRoute(listener) {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

addEventListener('hashchange', () => {
  for (const listener of listeners) listener(current(), { replace: false });
});
