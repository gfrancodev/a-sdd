// Planning: the task graph document of the demand, rendered with its dependency graph.

import { pageHead, unavailable, empty, notice } from '../components/ui.js';
import { specificationViewer } from '../components/specification-viewer.js';
import { demandScope, demandDocuments, exportActions } from './shared.js';

export async function render(ctx) {
  const scope = await demandScope(ctx);
  const head = pageHead({ eyebrow: 'Demand', title: 'Planning', lede: 'Milestones, tasks and the order their dependencies impose. Select a task to see it on the board.', actions: exportActions('Planning') });
  if (!scope.demand) return [head, scope.context];
  const docs = await demandDocuments(ctx, scope.demand.id);
  if (!docs.ok) return [head, scope.context, unavailable(docs, 'The document listing')];
  const graph = docs.documents.find((item) => item.root === 'task-graph');
  if (!graph) {
    return [head, scope.context, notice({
      title: 'No task graph yet.',
      body: `${scope.demand.id} is in ${scope.demand.state}. The plan is written in the planning phase${scope.demand.workflow === 'fast-path' ? '; a fast-path demand plans one task only' : ''}.`,
    }), empty('Nothing to draw.')];
  }
  return [head, scope.context, await specificationViewer(ctx, { scope: 'project', path: graph.path, listing: docs.listing })];
}
