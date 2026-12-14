// Helpers the views share: the demand in focus with its context bar, export actions, and the
// documents of a demand.

import { paths } from '../core/api.js';
import { resolveDemand, demandContext } from '../components/demand-context.js';
import { button } from '../components/ui.js';
import { exportHtml } from '../exports/html.js';
import { printView } from '../exports/print.js';

/**
 * The demand of the view, its next-step answer (when served) and its context bar.
 * Returns { demand, demands, status, view, context }. demand is null when there is none.
 */
export async function demandScope(ctx) {
  const resolved = await resolveDemand(ctx);
  const answer = resolved.demand ? await ctx.attempt(paths.demand(resolved.demand.id)) : { ok: false, error: null };
  const view = answer.ok ? answer.value : null;
  const viewError = answer.ok ? null : answer.error;
  return { ...resolved, view, viewError, context: demandContext({ demands: resolved.demands, demand: resolved.demand, view }) };
}

export function exportActions(title) {
  return [
    button('Export HTML', () => exportHtml(title), { icon: 'download', data: { kind: 'quiet' }, 'aria-label': `Export ${title} as a static HTML file` }),
    button('Print', printView, { icon: 'print', data: { kind: 'quiet' } }),
  ];
}

/** Documents of the project scope that belong to a demand. */
export async function demandDocuments(ctx, demand) {
  const answer = await ctx.attempt(paths.documents('project'));
  if (!answer.ok) return { ok: false, error: answer.error, documents: [], listing: [] };
  const listing = answer.value.documents ?? [];
  const prefix = `demands/${demand}/`;
  return { ok: true, listing, documents: listing.filter((item) => item.demand === demand || item.path.startsWith(prefix)) };
}

/** The kind of a listed document. The runtime names it artifact; an older listing names it id. */
export function kindOf(item) {
  if (item.artifact) return item.artifact;
  if (item.root === 'specification') return /\/tasks\//.test(item.path) ? 'task-specification' : 'master-specification';
  return item.root;
}
