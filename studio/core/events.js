// The lifecycle stream. An event says what changed; the store drops what it touched and the
// views read again. The body of an event is never used as state.

import { isSnapshot, paths } from './api.js';
import { invalidate } from './store.js';

const listeners = new Set();
const recent = [];
const RECENT_LIMIT = 40;
let state = isSnapshot ? 'snapshot' : 'connecting';
let source = null;
let pending = new Set();
let timer = 0;

function emit(kind, payload) {
  for (const listener of listeners) listener(kind, payload);
}

function setState(next) {
  if (state === next) return;
  state = next;
  emit('state', next);
}

/** Endpoints an event can change. Demand scoped events touch that demand and the summaries. */
function touchedBy(event) {
  const touched = [paths.status, paths.demands, paths.metrics, paths.questions, '/api/v1/audit', paths.workspace, paths.agents];
  if (event.demand) touched.push(paths.demand(event.demand));
  return touched;
}

function flush() {
  timer = 0;
  const prefixes = [...pending];
  pending = new Set();
  invalidate((path) => prefixes.some((prefix) => path === prefix || path.startsWith(`${prefix}/`))
    || (path.startsWith('/api/v1/documents') && prefixes.some((prefix) => prefix.includes('/demands/'))));
}

function receive(message) {
  let event;
  try {
    event = JSON.parse(message.data);
  } catch {
    return;
  }
  recent.unshift(event);
  recent.length = Math.min(recent.length, RECENT_LIMIT);
  for (const path of touchedBy(event)) pending.add(path);
  // Events arrive in bursts while an agent works: one refetch per burst.
  if (!timer) timer = setTimeout(flush, 400);
  emit('event', event);
}

export function connect() {
  if (isSnapshot || source || typeof EventSource === 'undefined') return;
  source = new EventSource(paths.events);
  source.addEventListener('open', () => setState('live'));
  source.addEventListener('lifecycle', receive);
  source.addEventListener('error', () => {
    setState(source.readyState === EventSource.CLOSED ? 'offline' : 'reconnecting');
  });
}

export const connectionState = () => state;
export const recentEvents = () => [...recent];

export function onEvents(listener) {
  listeners.add(listener);
  return () => listeners.delete(listener);
}
