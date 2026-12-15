// Which component renders which element. The defaults below are what the interface ships;
// GET /api/v1/renderers (registries/renderers.xml) can point an element at another known
// component. A component the interface does not know falls back to the generic tree, so an
// organization can add elements without breaking the Studio.

import { paths } from './api.js';
import { attempt } from './store.js';

/** element, component, view: the mapping registries/renderers.xml should hold. */
export const DEFAULT_RENDERERS = [
  { element: 'specification', component: 'specification-document', view: 'specifications' },
  { element: 'objectives', component: 'objective-list', view: 'specifications' },
  { element: 'objective', component: 'objective', view: 'specifications' },
  { element: 'requirements', component: 'requirement-list', view: 'specifications' },
  { element: 'acceptance-criteria', component: 'verification-checklist', view: 'specifications' },
  { element: 'definition-of-done', component: 'verification-checklist', view: 'specifications' },
  { element: 'risks', component: 'risk-matrix', view: 'specifications' },
  { element: 'architecture', component: 'component-list', view: 'specifications' },
  { element: 'dependencies', component: 'dependency-list', view: 'planning' },
  { element: 'implementation', component: 'implementation-plan', view: 'specifications' },
  { element: 'task-graph', component: 'dependency-graph', view: 'planning' },
  { element: 'task', component: 'task-card', view: 'tasks' },
  { element: 'decision-register', component: 'decision-register', view: 'decisions' },
  { element: 'decision', component: 'decision-card', view: 'decisions' },
  { element: 'alternatives', component: 'alternatives-comparison', view: 'decisions' },
  { element: 'governance', component: 'governance-policies', view: 'governance' },
  { element: 'policy-catalog', component: 'governance-policies', view: 'governance' },
  { element: 'policy', component: 'policy-row', view: 'governance' },
  { element: 'hooks', component: 'hook-list', view: 'hooks' },
  { element: 'hook', component: 'lifecycle-step', view: 'hooks' },
  { element: 'lifecycle', component: 'lifecycle', view: 'hooks' },
  { element: 'gates', component: 'gate-list', view: 'gates' },
  { element: 'gate', component: 'gate-status', view: 'gates' },
  { element: 'evidence-register', component: 'evidence-register', view: 'evidence' },
  { element: 'evidence', component: 'evidence-report', view: 'evidence' },
  { element: 'verification', component: 'verification-record', view: 'evidence' },
  { element: 'glossary', component: 'glossary-terms', view: 'glossary' },
  { element: 'demand', component: 'demand-record', view: 'brainstorming' },
];

export const FALLBACK = 'generic-xml-tree';

const components = new Map();
let mapping = new Map(DEFAULT_RENDERERS.map((entry) => [entry.element, entry]));
let fallback = FALLBACK;

/** Renderers register their components here when their module loads. */
export function defineComponent(name, render) {
  components.set(name, render);
}

/** Merge the registry of the server over the defaults. Missing endpoint: defaults stay. */
export async function loadRegistry() {
  const answer = await attempt(paths.renderers);
  if (!answer.ok) return { source: 'defaults', error: answer.error };
  const unknown = [];
  for (const entry of answer.value.renderers ?? []) {
    if (!entry?.element || !entry?.component) continue;
    // A component this interface does not ship cannot replace one it does: the default stays,
    // and an element with no default falls back to the generic tree.
    if (!components.has(entry.component)) {
      unknown.push(entry);
      if (mapping.has(entry.element)) continue;
    }
    mapping.set(entry.element, { ...mapping.get(entry.element), ...entry });
  }
  // Verbose level only: an organization may name components of its own, and the generic tree
  // already shows their elements, so this is a note for whoever debugs the registry.
  if (unknown.length) console.debug(`Renderer registry names ${unknown.length} components this Studio does not ship: ${unknown.map((entry) => entry.component).join(', ')}`);
  if (answer.value.fallback) fallback = answer.value.fallback;
  return { source: (answer.value.renderers ?? []).length ? 'server' : 'defaults' };
}

/** The component for an element, or null when the generic tree takes it. */
export function componentFor(element) {
  const entry = mapping.get(element);
  if (!entry) return null;
  const render = components.get(entry.component);
  return render ? { name: entry.component, render, view: entry.view } : null;
}

export function fallbackComponent() {
  return components.get(fallback) ?? components.get(FALLBACK);
}

export function registryEntries() {
  return [...mapping.values()].map((entry) => ({ ...entry, known: components.has(entry.component) }));
}
