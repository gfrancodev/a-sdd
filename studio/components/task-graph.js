// <asdd-task-graph>: the dependency graph of a demand in SVG, drawn as a constellation: each
// task a star in its tone on a glass plate, dependencies as dotted lines of light. Columns are dependency depth, so
// work flows left to right. Nodes are reachable with the keyboard (one tab stop, arrows move,
// Enter opens) and the edges of the focused node are highlighted.

import { s, h } from '../core/dom.js';
import { toneOf } from '../core/status.js';
import { sentence } from '../core/format.js';

const NODE_W = 188;
const NODE_H = 46;
const COL_GAP = 52;
const ROW_GAP = 12;
const PAD = 16;
const TITLE_CHARS = 22;
const STAR_X = 20;
const TEXT_X = 38;

/** tasks: [{ id, title, state, dependencies, milestone, owner }] */
export function layout(tasks) {
  const byId = new Map(tasks.map((task) => [task.id, task]));
  const depth = new Map();
  const visiting = new Set();
  const depthOf = (id) => {
    if (depth.has(id)) return depth.get(id);
    if (visiting.has(id)) return 0;
    visiting.add(id);
    const deps = (byId.get(id)?.dependencies ?? []).filter((dep) => byId.has(dep));
    const value = deps.length ? 1 + Math.max(...deps.map(depthOf)) : 0;
    visiting.delete(id);
    depth.set(id, value);
    return value;
  };
  tasks.forEach((task) => depthOf(task.id));
  const columns = [];
  for (const task of tasks) (columns[depth.get(task.id)] ??= []).push(task);
  const position = new Map();
  columns.forEach((column, x) => column.forEach((task, y) => position.set(task.id, {
    x: PAD + x * (NODE_W + COL_GAP), y: PAD + y * (NODE_H + ROW_GAP), column: x, row: y,
  })));
  const width = PAD * 2 + columns.length * NODE_W + Math.max(0, columns.length - 1) * COL_GAP;
  const height = PAD * 2 + Math.max(1, ...columns.map((column) => column?.length ?? 0)) * (NODE_H + ROW_GAP) - ROW_GAP;
  return { position, columns, width, height, byId };
}

const clip = (text) => (text.length > TITLE_CHARS ? `${text.slice(0, TITLE_CHARS - 3).trimEnd()}...` : text);

class TaskGraph extends HTMLElement {
  #tasks = [];
  #selected = '';
  #focused = '';

  set graph({ tasks, selected }) {
    this.#tasks = tasks ?? [];
    this.#selected = selected ?? '';
    this.#focused = this.#selected || this.#tasks[0]?.id || '';
    this.render();
  }

  render() {
    const { position, columns, width, height } = layout(this.#tasks);
    const edges = [];
    for (const task of this.#tasks) {
      const to = position.get(task.id);
      for (const dep of task.dependencies ?? []) {
        const from = position.get(dep);
        if (!from) continue;
        const x1 = from.x + NODE_W;
        const y1 = from.y + NODE_H / 2;
        const x2 = to.x;
        const y2 = to.y + NODE_H / 2;
        const bend = Math.max(18, (x2 - x1) / 2);
        edges.push(s('path', { class: 'graph-edge', d: `M${x1} ${y1}C${x1 + bend} ${y1} ${x2 - bend} ${y2} ${x2} ${y2}`, data: { from: dep, to: task.id } }));
      }
    }
    const nodes = this.#tasks.map((task) => {
      const at = position.get(task.id);
      const tone = toneOf(task.state);
      const node = s('g', {
        class: 'graph-node', transform: `translate(${at.x} ${at.y})`, tabindex: task.id === this.#focused ? '0' : '-1',
        role: 'button', 'aria-label': `${task.id} ${task.title}, ${sentence(task.state)}${task.owner ? `, held by ${task.owner}` : ''}, depends on ${(task.dependencies ?? []).join(', ') || 'nothing'}`,
        data: { task: task.id, tone, on: task.id === this.#selected },
      },
      s('title', null, `${task.id} ${task.title}`),
      s('rect', { class: 'graph-plate', width: NODE_W, height: NODE_H, rx: NODE_H / 2 }),
      s('circle', { class: 'graph-halo', cx: STAR_X, cy: NODE_H / 2, r: 11 }),
      s('circle', { class: 'graph-ring', cx: STAR_X, cy: NODE_H / 2, r: 7.5 }),
      s('circle', { class: 'graph-flag', cx: STAR_X, cy: NODE_H / 2, r: 3.5 }),
      s('text', { x: TEXT_X, y: 19 }, task.id, s('tspan', { class: 'graph-sub', dx: 8 }, sentence(task.state))),
      s('text', { x: TEXT_X, y: 34, class: 'graph-sub' }, clip(task.title ?? '')));
      return node;
    });
    const svg = s('svg', {
      class: 'graph', width, height, viewBox: `0 0 ${width} ${height}`, role: 'group',
      'aria-label': `Dependency graph, ${this.#tasks.length} tasks in ${columns.length} levels. Arrow keys move between tasks, Enter opens one.`,
    }, s('g', null, edges), s('g', null, nodes));
    svg.addEventListener('click', (event) => {
      const node = event.target.closest?.('.graph-node');
      if (node) this.choose(node.dataset.task);
    });
    svg.addEventListener('keydown', (event) => this.key(event));
    svg.addEventListener('focusin', (event) => this.light(event.target.closest?.('.graph-node')?.dataset.task));
    svg.addEventListener('mouseover', (event) => this.light(event.target.closest?.('.graph-node')?.dataset.task));
    const wrap = h('div', { class: 'graph-wrap' }, svg);
    this.replaceChildren(wrap);
    this.light(this.#selected);
  }

  light(id) {
    if (!id) return;
    for (const edge of this.querySelectorAll('.graph-edge')) {
      edge.dataset.on = String(edge.dataset.from === id || edge.dataset.to === id);
    }
  }

  choose(id) {
    this.dispatchEvent(new CustomEvent('task-select', { detail: { id }, bubbles: true }));
  }

  key(event) {
    const current = event.target.closest?.('.graph-node');
    if (!current) return;
    if (event.key === 'Enter' || event.key === ' ') {
      event.preventDefault();
      this.choose(current.dataset.task);
      return;
    }
    const { position, columns } = layout(this.#tasks);
    const at = position.get(current.dataset.task);
    const moves = {
      ArrowDown: [at.column, at.row + 1], ArrowUp: [at.column, at.row - 1],
      ArrowRight: [at.column + 1, at.row], ArrowLeft: [at.column - 1, at.row],
    };
    const move = moves[event.key];
    if (!move) return;
    event.preventDefault();
    const column = columns[Math.max(0, Math.min(columns.length - 1, move[0]))];
    const target = column[Math.max(0, Math.min(column.length - 1, move[1]))];
    const node = this.querySelector(`.graph-node[data-task="${CSS.escape(target.id)}"]`);
    current.setAttribute('tabindex', '-1');
    node.setAttribute('tabindex', '0');
    this.#focused = target.id;
    node.focus();
  }
}

if (!customElements.get('asdd-task-graph')) customElements.define('asdd-task-graph', TaskGraph);

/** Build the element with its data. onSelect receives the task id. */
export function taskGraph(tasks, { selected, onSelect } = {}) {
  const element = document.createElement('asdd-task-graph');
  element.graph = { tasks, selected };
  if (onSelect) element.addEventListener('task-select', (event) => onSelect(event.detail.id));
  return element;
}
