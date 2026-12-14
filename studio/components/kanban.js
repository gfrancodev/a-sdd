// The tasks of a demand by state. Each card says who holds the task and what it waits for.

import { h } from '../core/dom.js';
import { href } from '../core/router.js';
import { TASK_LANES, toneOf } from '../core/status.js';
import { sentence, number } from '../core/format.js';
import { status } from './ui.js';

/** tasks: [{ id, title, state, priority, dependencies, owner, milestone }] */
export function kanban(tasks, { demand, selected } = {}) {
  const done = new Set(tasks.filter((task) => ['verified', 'completed', 'skipped'].includes(task.state)).map((task) => task.id));
  const lanes = TASK_LANES.map((lane) => ({ ...lane, tasks: tasks.filter((task) => lane.states.includes(task.state)) }))
    .filter((lane) => lane.tasks.length || ['ready', 'in-progress', 'verified'].includes(lane.id));
  return h('div', { class: 'board', role: 'region', 'aria-label': 'Tasks by state', tabindex: '0' }, lanes.map((lane) =>
    h('section', { class: 'lane', 'aria-labelledby': `lane-${lane.id}` },
      h('div', { class: 'lane-head' },
        h('h2', { class: 'lane-title', id: `lane-${lane.id}` }, lane.title),
        h('span', { class: 'muted' }, number(lane.tasks.length))),
      lane.tasks.length ? h('ul', { class: 'lane-list' }, lane.tasks.map((task) => {
        const waiting = (task.dependencies ?? []).filter((dep) => !done.has(dep));
        return h('li', { class: 'card', data: { tone: toneOf(task.state), on: task.id === selected } },
          h('div', { class: 'cluster' },
            h('a', { class: 'id link', href: href('tasks', { demand, task: task.id }), 'aria-current': task.id === selected ? 'true' : null }, task.id),
            lane.states.length > 1 ? status(task.state) : null),
          h('p', { class: 'card-title' }, task.title),
          h('p', { class: 'card-meta' },
            task.owner ? h('span', { class: 'card-owner' }, task.owner) : null,
            task.priority ? h('span', null, `${task.priority} priority`) : null,
            task.milestone ? h('span', null, task.milestone) : null,
            waiting.length ? h('span', null, `waits for ${waiting.join(', ')}`) : null,
            task.required === false ? h('span', null, 'optional') : null));
      })) : h('p', { class: 'empty' }, `No ${sentence(lane.title).toLowerCase()} task.`))));
}
