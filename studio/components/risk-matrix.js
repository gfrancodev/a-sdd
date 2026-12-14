// Risks placed by severity, and by likelihood when the document gives it. Each cell lists the
// identifiers; the rows below the matrix carry the text.

import { h } from '../core/dom.js';
import { sentence } from '../core/format.js';

const SEVERITIES = ['critical', 'high', 'medium', 'low'];
const LIKELIHOODS = ['high', 'medium', 'low'];
const TONE = { critical: 'negative', high: 'negative', medium: 'attention', low: 'neutral' };

/** risks: [{ id, severity, likelihood, text }] */
export function riskMatrix(risks, { caption = 'Risks by severity' } = {}) {
  const withLikelihood = risks.some((risk) => risk.likelihood);
  const columns = SEVERITIES.filter((severity) => severity !== 'critical' || risks.some((risk) => risk.severity === 'critical'));
  const rows = withLikelihood ? LIKELIHOODS : ['all'];
  const cell = (severity, likelihood) => risks.filter((risk) => risk.severity === severity && (likelihood === 'all' || risk.likelihood === likelihood));
  return h('div', { class: 'table-wrap', role: 'region', tabindex: '0', 'aria-label': caption },
    h('table', { class: 'risk-matrix' },
      h('caption', { class: 'sr-only' }, caption),
      h('thead', null, h('tr', null,
        h('td', null, withLikelihood ? h('span', { class: 'label' }, 'Likelihood / severity') : null),
        columns.map((severity) => h('th', { scope: 'col', class: 'label' }, sentence(severity))))),
      h('tbody', null, rows.map((likelihood) => h('tr', null,
        h('th', { scope: 'row', class: 'label' }, likelihood === 'all' ? 'Risks' : sentence(likelihood)),
        columns.map((severity) => {
          const found = cell(severity, likelihood);
          return h('td', { class: 'risk-cell', data: { tone: found.length ? TONE[severity] : null, count: found.length } },
            found.length ? h('span', { class: 'risk-count' }, String(found.length)) : h('span', { class: 'muted', 'aria-label': 'none' }, '0'),
            found.map((risk) => h('span', { class: 'id' }, risk.id)));
        }))))));
}
