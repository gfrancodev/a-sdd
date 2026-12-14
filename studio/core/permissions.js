// What this page may do. Reading is always allowed; the two writes of the contract need the
// session token and are hidden in a report. The runtime decides in the end: a write it refuses
// comes back as an error and is shown as one.

import { isSnapshot, paths } from './api.js';
import { attempt } from './store.js';

let session = null;

export async function loadSession() {
  if (isSnapshot) return null;
  const answer = await attempt(paths.session);
  session = answer.ok ? answer.value : null;
  return session;
}

export const token = () => session?.token ?? '';

export function canWrite() {
  return !isSnapshot && Boolean(session?.token);
}

/** Why writing is not possible here, in words for the person. */
export function writeRefusal() {
  if (isSnapshot) return 'This is a report. Answers are given in the Studio or with the command line.';
  if (!session?.token) return 'The session token is not available, so this page can only read.';
  return '';
}
