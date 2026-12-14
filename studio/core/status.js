// One vocabulary of tones for every status the runtime reports.

const TONES = {
  positive: ['passed', 'verified', 'completed', 'confirmed', 'valid', 'within', 'resolved', 'approved', 'closed',
    'enabled', 'live', 'detected-and-confirmed', 'full', 'native', 'ready-for-review', 'merged', 'clean'],
  negative: ['failed', 'conflicting', 'exhausted', 'invalid', 'error', 'offline', 'cancelled', 'uncovered'],
  attention: ['not-verified', 'rework-required', 'warning', 'unresolved', 'drifted', 'degraded', 'reconnecting',
    'dirty', 'provisional', 'partial'],
  active: ['implementing', 'verifying', 'specifying', 'specified', 'in-progress', 'connecting', 'understanding',
    'planning', 'refinement', 'specification', 'execution', 'verification', 'delivery', 'cleanup', 'classified',
    'active'],
  hold: ['blocked'],
};

const LOOKUP = new Map(Object.entries(TONES).flatMap(([tone, names]) => names.map((name) => [name, tone])));

export function toneOf(status) {
  return LOOKUP.get(String(status ?? '').toLowerCase()) ?? 'neutral';
}

export const SEVERITY_ORDER = ['critical', 'high', 'medium', 'low', 'informational'];

export function bySeverity(left, right) {
  const rank = (item) => {
    const index = SEVERITY_ORDER.indexOf(item.severity);
    return index === -1 ? SEVERITY_ORDER.length : index;
  };
  return rank(left) - rank(right);
}

/** A decision or a question still waits for its authority. */
export function isOpen(item) {
  return ['unresolved', 'conflicting'].includes(item?.status);
}

export const TASK_LANES = [
  { id: 'pending', title: 'Pending', states: ['pending'] },
  { id: 'ready', title: 'Ready', states: ['ready'] },
  { id: 'in-progress', title: 'In progress', states: ['specifying', 'specified', 'implementing', 'verifying'] },
  { id: 'rework', title: 'Rework required', states: ['rework-required', 'failed'] },
  { id: 'blocked', title: 'Blocked', states: ['blocked'] },
  { id: 'verified', title: 'Verified', states: ['verified'] },
  { id: 'done', title: 'Completed', states: ['completed', 'skipped'] },
];
