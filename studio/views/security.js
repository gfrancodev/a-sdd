// Security: secrets, dependencies, static analysis and the guards that stop unsafe actions.

import { renderArea } from './assurance.js';

const CATEGORIES = new Set(['security', 'guard']);
const GATES = /^(security\.|workspace\.safe|delivery\.(merge|deploy)-authorized|demand\.authorized|change\.approved)/;

export function render(ctx) {
  return renderArea(ctx, {
    title: 'Security',
    lede: 'Secret scanning, dependency and static analysis, and the guards that deny unsafe commands. Values of secrets are never shown, only that they were found.',
    includes: (category) => CATEGORIES.has(category),
    gate: (id) => GATES.test(id),
  });
}
