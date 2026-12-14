// Quality: tests, lint, formatting, types and build, with the evidence they produced.

import { renderArea } from './assurance.js';

const CATEGORIES = new Set(['quality', 'testing', 'build']);
const GATES = /^(task\.verification|task\.definition-of-done|demand\.definition-of-done|all-required-tasks-verified|all-original-objectives-validated|delivery\.checks-passed|master-spec\.valid|task-spec\.valid)$/;

export function render(ctx) {
  return renderArea(ctx, {
    title: 'Quality',
    lede: 'Tests, lint, types, formatting and build. A task is verified only when these pass on its revision.',
    includes: (category) => CATEGORIES.has(category),
    gate: (id) => GATES.test(id),
  });
}
