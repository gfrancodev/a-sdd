// The task graph document: milestones, tasks and their dependencies, drawn as a graph and
// listed as rows so the order of work reads without the picture.

import { h } from '../core/dom.js';
import { href, navigate } from '../core/router.js';
import { childText, childNamed, childrenNamed, elements } from '../core/xml-parser.js';
import { defineComponent } from '../core/renderer-registry.js';
import { status } from '../components/ui.js';
import { taskGraph } from '../components/task-graph.js';
import { section } from './common.js';

export function tasksFromXml(root, rc) {
  const tasks = [];
  const walk = (node, milestone) => {
    for (const child of elements(node)) {
      if (child.localName === 'milestone') walk(child, child.getAttribute('id'));
      if (child.localName === 'task') {
        tasks.push({
          id: rc.attr(child, 'id'),
          title: childText(child, 'title'),
          state: rc.attr(child, 'status') || rc.attr(child, 'state') || 'pending',
          priority: rc.attr(child, 'priority'),
          milestone,
          dependencies: childrenNamed(childNamed(child, 'dependencies'), 'task-ref').map((ref) => rc.attr(ref, 'id')),
        });
      }
    }
  };
  walk(root, '');
  return tasks;
}

function taskRow(task, demand) {
  return h('li', null,
    h('a', { class: 'id link', href: href('tasks', { demand, task: task.id }) }, task.id),
    h('div', { class: 'ledger-body' }, task.title,
      task.dependencies.length ? h('span', { class: 'refs' }, ` after ${task.dependencies.join(', ')}`) : null),
    status(task.state));
}

function graphDocument(element, rc) {
  const demand = element.getAttribute('demand');
  const tasks = tasksFromXml(element, rc);
  const milestones = childrenNamed(element, 'milestone');
  const loose = tasks.filter((task) => !task.milestone);
  return section(element, rc, {
    title: `Task graph${demand ? ` of ${demand}` : ''}`,
    aside: h('span', { class: 'muted small' }, `${tasks.length} tasks`),
    body: h('div', { class: 'stack' },
      taskGraph(tasks, { onSelect: (id) => navigate('tasks', { demand, task: id }) }),
      milestones.map((milestone) => h('section', { class: 'doc-section' },
        h('div', { class: 'doc-section-head' },
          h('h3', { class: 'doc-h' }, milestone.getAttribute('title') ?? milestone.getAttribute('id')),
          h('span', { class: 'id muted' }, milestone.getAttribute('id')),
          rc.source(milestone)),
        h('ul', { class: 'ledger doc-list' }, tasks.filter((task) => task.milestone === milestone.getAttribute('id')).map((task) => taskRow(task, demand))))),
      loose.length ? h('ul', { class: 'ledger doc-list' }, loose.map((task) => taskRow(task, demand))) : null),
  });
}

function taskCard(element, rc) {
  return section(element, rc, {
    title: childText(element, 'title') || rc.attr(element, 'id'),
    body: h('div', { class: 'stack-tight' }, rc.children(element, ['title'])),
  });
}

defineComponent('dependency-graph', graphDocument);
// The same component under the name the artifacts registry gives it.
defineComponent('task-graph', graphDocument);
defineComponent('task-card', taskCard);
