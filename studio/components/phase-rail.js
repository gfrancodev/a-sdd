// The workflow of a demand as a rail of phases, with the phase it is in.
// Phases per workflow come from protocol/workflows/*.xml; every workflow continues with delivery.

import { h } from '../core/dom.js';
import { sentence } from '../core/format.js';

const WORKFLOWS = {
  'fast-path': ['execution', 'verification'],
  lightweight: ['planning', 'specification', 'execution', 'verification'],
  standard: ['understanding', 'planning', 'refinement', 'specification', 'execution', 'verification'],
  advanced: ['understanding', 'planning', 'refinement', 'specification', 'execution', 'verification'],
  milestone: ['understanding', 'planning', 'refinement', 'specification', 'execution', 'verification'],
};
const TAIL = ['delivery', 'cleanup', 'closed'];

export function phasesOf(workflow) {
  return [...(WORKFLOWS[workflow] ?? WORKFLOWS.standard), ...TAIL];
}

function stepOf({ state, position, index, failing }) {
  if (state === 'closed') return 'done';
  if (position >= 0 && index < position) return 'done';
  if (index === position) return failing ? 'failing' : 'current';
  return 'todo';
}

/**
 * state: the state of the demand. failing: the current phase has a failing exit gate.
 * Blocked demands keep their place unknown to the rail, so the rail shows a hold step.
 */
export function phaseRail({ workflow, state, failing = false, compact = false }) {
  const phases = phasesOf(workflow);
  const position = phases.indexOf(state);
  const before = ['created', 'classified'].includes(state);
  const steps = phases.map((phase, index) => {
    const step = stepOf({ state, position, index, failing });
    return h('li', { class: 'rail-step', data: { step }, 'aria-current': index === position ? 'step' : null },
      h('span', { class: 'rail-name' }, sentence(phase)));
  });
  if (state === 'blocked' || state === 'cancelled' || before) {
    steps.unshift(h('li', { class: 'rail-step', data: { step: state === 'blocked' ? 'hold' : 'current' }, 'aria-current': 'step' },
      h('span', { class: 'rail-name' }, sentence(state))));
  }
  const summary = position >= 0 ? `phase ${position + 1} of ${phases.length}, ${sentence(state).toLowerCase()}${failing ? ', exit gate failing' : ''}` : sentence(state);
  // The wrapper is the size container: a narrow rail keeps every segment but names only the current phase.
  return h('div', { class: 'rail-frame' },
    h('ol', { class: 'rail', data: { size: compact ? 'compact' : null }, 'aria-label': `Workflow ${sentence(workflow).toLowerCase()}: ${summary}` }, steps));
}
