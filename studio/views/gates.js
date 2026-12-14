// Gates: the exit gates of the current phase as the runtime evaluated them, then the catalog.

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { sentence, number } from '../core/format.js';
import { pageHead, panel, table, status, notice, empty, errorNotice, link } from '../components/ui.js';
import { gateStatus } from '../components/gate-status.js';
import { demandScope, exportActions } from './shared.js';

export async function render(ctx) {
  const [scope, catalog] = await Promise.all([demandScope(ctx), ctx.load(paths.gates)]);
  const head = pageHead({ eyebrow: 'Controls', title: 'Gates', lede: 'A phase ends only when its exit gates pass. Each check names what it verified and what failed.', actions: exportActions('Gates') });
  const gates = catalog.gates ?? [];
  const view = scope.view;
  const exits = view?.exit_gates ?? [];
  const failing = exits.filter((gate) => gate.status === 'failed');
  const current = currentGates({ scope, view, exits, failing });
  return [
    head,
    scope.context,
    failing.length ? notice({ tone: 'negative', role: 'alert', title: `${scope.demand.id} cannot leave ${view.phase?.id}.`, body: `Next step: ${failing.flatMap((gate) => gate.checks.filter((check) => check.status === 'failed').map((check) => check.message)).join('; ')}.` }) : null,
    current,
    catalogPanel(gates),
    h('p', { class: 'small muted' }, 'Definitions: ', link('documents', { scope: 'plugin', path: 'gates/delivery.xml' }, 'gates/*.xml'), ' in the plugin.'),
  ];
}

function currentGates({ scope, view, exits, failing }) {
  if (!scope.demand) return null;
  if (!view) return errorNotice(scope.viewError);
  return panel({
    title: `Exit gates of ${sentence(view.phase?.id ?? view.workflow ?? '').toLowerCase()}`,
    aside: view.ready_to_advance ? status('passed', { label: `Ready to advance to ${view.next_state}` }) : status('blocked', { tone: failing.length ? 'negative' : 'neutral', label: failing.length ? `${failing.length} failing, cannot advance` : 'Not evaluated yet' }),
    flush: true,
    body: exits.length ? exits.map(gateStatus) : h('div', { class: 'panel-body' }, empty('This phase has no exit gate.', 'The demand can move on when its tasks allow it.', { label: 'See the tasks of the demand', view: 'tasks', params: { demand: scope.demand?.id } })),
  });
}

function catalogPanel(gates) {
  return panel({
    title: 'Gate catalog', aside: `${number(gates.length)} gates`, flush: true,
    body: table({
      caption: 'Every gate the protocol defines, with its scope and enforcement',
      rows: gates,
      rowKey: (gate) => gate.id,
      columns: [
        { label: 'Gate', cell: (gate) => h('span', { class: 'id' }, gate.id) },
        { label: 'Title', wrap: true, cell: (gate) => gate.title },
        { label: 'Scope', cell: (gate) => sentence(gate.scope) },
        { label: 'Enforcement', cell: (gate) => (gate.enforcement === 'blocking' ? status('blocking', { tone: 'hold', label: 'Blocking' }) : sentence(gate.enforcement)) },
        { label: 'Last result', cell: (gate) => (gate.status ? status(gate.status) : h('span', { class: 'muted' }, 'Not evaluated')) },
      ],
    }),
    });
}
