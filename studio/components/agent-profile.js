// An agent: what it is for, where it comes from, what it may do and what it holds now.

import { h } from '../core/dom.js';
import { href } from '../core/router.js';
import { clock } from '../core/format.js';
import { status } from './ui.js';

export function agentProfile(agent, leases = []) {
  return h('li', { class: 'agent', data: { tone: leases.length ? 'active' : null } },
    h('div', { class: 'cluster' },
      h('span', { class: 'id' }, agent.id),
      h('span', { class: 'tag' }, agent.type),
      h('span', { class: 'muted small' }, `from ${agent.origin}`),
      leases.length ? status('active', { label: `Holds ${leases.length}` }) : null),
    h('p', { class: 'prose small' }, agent.description),
    agent.capabilities?.length ? h('p', { class: 'refs' }, agent.capabilities.map((item) => h('span', null, item))) : null,
    leases.length ? h('ul', { class: 'small' }, leases.map((lease) => h('li', null,
      h('a', { class: 'link id', href: href('tasks', { demand: lease.demand, task: lease.task }) }, `${lease.demand} ${lease.task}`),
      h('span', { class: 'muted' }, ` lease until ${clock(lease.expires_at)} UTC`)))) : null,
    agent.path ? h('p', { class: 'code small muted' }, agent.path) : null);
}

