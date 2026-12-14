// Governance: every effective policy with its value, the layer it came from and its status.

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { number, sentence, shortHash } from '../core/format.js';
import { pageHead, panel, facts, field, select, search, notice, status, link } from '../components/ui.js';
import { policyTable, domainOf, layerRank } from '../components/governance-editor.js';
import { exportActions } from './shared.js';

export async function render(ctx) {
  const governance = await ctx.load(paths.governance);
  const policies = governance.policies ?? [];
  const { domain = '', layer = '', status: wanted = '', q = '' } = ctx.params;
  const needle = q.toLowerCase();
  const visible = policies.filter((policy) => (!domain || domainOf(policy) === domain) && (!layer || policy.layer === layer)
    && (!wanted || policy.status === wanted) && (!needle || `${policy.id} ${policy.value}`.toLowerCase().includes(needle)));
  const domains = [...new Set(policies.map(domainOf))].sort();
  const layers = [...new Set(policies.map((policy) => policy.layer))].sort((left, right) => layerRank(left) - layerRank(right));
  const statuses = [...new Set(policies.map((policy) => policy.status))].sort();
  const byLayer = (value) => policies.filter((policy) => policy.layer === value).length;
  const conflicts = governance.conflicts ?? [];
  return [
    pageHead({
      eyebrow: 'Controls', title: 'Governance',
      lede: 'The policies the agent obeys. Each value comes from a layer: the plugin default, the profile, then what the project or a person decided. A higher layer wins unless the policy is locked.',
      actions: [link('documents', { scope: 'project', path: 'governance/effective.xml' }, 'Effective XML'), ...exportActions('Governance')],
    }),
    conflicts.length ? notice({
      tone: 'negative', role: 'alert', title: `${conflicts.length} policy conflicts`,
      body: h('ul', null, conflicts.map((conflict) => h('li', { class: 'code' }, typeof conflict === 'string' ? conflict : JSON.stringify(conflict)))),
    }) : null,
    facts([
      { label: 'Profile', value: sentence(governance.profile ?? 'none') },
      { label: 'Compiled governance', value: shortHash(governance.hash), mono: true, note: governance.valid ? 'valid' : 'invalid', tone: governance.valid ? null : 'negative' },
      { label: 'Policies', value: number(policies.length), note: `${domains.length} domains` },
      ...layers.slice(0, 3).map((value) => ({ label: `From ${value}`, value: number(byLayer(value)) })),
      { label: 'Decided by a person', value: number(policies.filter((policy) => policy.status === 'confirmed').length), note: `${number(policies.filter((policy) => policy.status === 'unresolved').length)} unresolved` },
    ]),
    h('div', { class: 'toolbar', role: 'search' },
      field('Search', search(q, (value) => ctx.update({ q: value || undefined }), 'Policy or value'), true),
      field('Domain', select([['', 'All domains'], ...domains.map((value) => [value, sentence(value)])], domain, (value) => ctx.update({ domain: value || undefined }))),
      field('Came from', select([['', 'Any layer'], ...layers.map((value) => [value, sentence(value)])], layer, (value) => ctx.update({ layer: value || undefined }))),
      field('Status', select([['', 'Any status'], ...statuses.map((value) => [value, sentence(value)])], wanted, (value) => ctx.update({ status: value || undefined }))),
      h('p', { class: 'toolbar-count', role: 'status' }, `${number(visible.length)} of ${number(policies.length)}`)),
    panel({
      title: domain ? sentence(domain) : 'Effective policies', flush: true,
      aside: h('span', { class: 'cluster' }, status('default', { tone: 'neutral', label: 'Default' }), status('confirmed', { label: 'Confirmed' }), status('unresolved', { label: 'Unresolved' })),
      body: policyTable(visible, { caption: `${visible.length} policies${domain ? ` of ${domain}` : ''}, with the layer that set each value` }),
    }),
  ];
}
