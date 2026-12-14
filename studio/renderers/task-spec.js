// Task specification: what one task must change, inside which scope, proven by which criteria.

import { h } from '../core/dom.js';
import { href } from '../core/router.js';
import { childNamed, childText, elements } from '../core/xml-parser.js';
import { documentHead } from './common.js';

export function taskSpecification(element, rc) {
  const demand = element.getAttribute('demand');
  const task = element.getAttribute('task');
  const parent = childNamed(element, 'parent-specification');
  const scope = childNamed(element, 'write-scope');
  return h('article', { class: 'doc' },
    documentHead(element, rc, childText(element, 'objective') || rc.attr(element, 'id'), [
      ['Task', task ? h('a', { class: 'link id', href: href('tasks', { demand, task }) }, task) : ''],
      ['Demand', demand ?? ''],
      ['Parent', parent ? h('span', { class: 'id' }, rc.attr(parent, 'ref')) : ''],
      ['Write scope', scope ? h('span', { class: 'refs' }, elements(scope).map((path) => h('span', null, rc.text(path)))) : ''],
    ]),
    rc.children(element, ['parent-specification', 'objective', 'write-scope']));
}
