// Instruments shared by the views: metric pills, a heat grid that is a real table, a step
// timeline and the tilted disc of a debug session. Each one carries its
// reading in text; the drawing is a picture of that text, hidden from assistive technology
// or labelled as one image.

import { h, s } from '../core/dom.js';
import { sentence } from '../core/format.js';
import { tweenFigure } from './controls.js';

/**
 * A row of readings. items: [{ label, value, note, tone, lead }]. The figure stays in the text
 * colour; the tone is a small dot beside the label, with its word for assistive technology.
 * lead marks the reading that opens the row, set wider. A figure that changes while the page is
 * open counts to its new value.
 */
export function pills(items, label) {
  return h('dl', { class: 'pills', 'aria-label': label }, items.filter(Boolean).map((item) => h('div', { class: 'pill', data: { tone: item.tone, lead: item.lead ? 'true' : null } },
    h('dt', { class: 'pill-label' },
      item.tone ? h('span', { class: 'pill-dot', 'aria-hidden': 'true' }) : null,
      item.label,
      item.tone ? h('span', { class: 'sr-only' }, ` (${TONE_WORD[item.tone] ?? item.tone})`) : null),
    tweenFigure(h('dd', { class: 'pill-value' }), `${label}:${item.label}`, String(item.value)),
    item.note ? h('dd', { class: 'pill-note' }, item.note) : null)));
}

const TONE_WORD = { negative: 'needs action', attention: 'needs a look', positive: 'clear', hold: 'on hold', active: 'in progress' };

/**
 * A dot matrix that is a table: one row per subject, one column per bucket, each cell a dot
 * whose brightness is its share of the largest value. The figure is in the cell as text.
 */
export function heatGrid({ caption, columns, rows, format = String }) {
  const top = Math.max(1, ...rows.flatMap((row) => row.cells.map((cell) => cell ?? 0)));
  const level = (value) => (!value ? 0 : Math.min(4, 1 + Math.floor((value / top) * 3.999)));
  return h('div', { class: 'heat-wrap', tabindex: '0', role: 'region', 'aria-label': caption },
    h('table', { class: 'heat' },
      h('caption', { class: 'sr-only' }, caption),
      h('thead', null, h('tr', null, h('td', null), columns.map((column) => h('th', { scope: 'col' }, h('abbr', { title: column }, column.slice(0, 3)))))),
      h('tbody', null, rows.map((row) => h('tr', null,
        h('th', { scope: 'row' }, row.label),
        row.cells.map((value) => h('td', { data: { level: level(value) } }, h('span', { class: 'heat-dot', 'aria-hidden': 'true' }), h('span', { class: 'sr-only' }, value ? format(value) : 'none'))))))));
}

/** Steps in order, each with a dot on a line: done, current, or still to come. */
export function stepLine(steps) {
  return h('ol', { class: 'step-line' }, steps.map((step) => h('li', { data: { step: step.state } },
    h('span', { class: 'step-dot', 'aria-hidden': 'true' }),
    h('span', { class: 'step-name' }, step.name),
    step.note ? h('span', { class: 'step-note' }, step.note) : null,
    h('span', { class: 'sr-only' }, `, ${step.state === 'done' ? 'done' : step.state === 'current' ? 'current' : 'to come'}`))));
}

const HYPOTHESIS_TONE = { proposed: 'neutral', confirmed: 'positive', refuted: 'negative', inconclusive: 'attention' };

/** The stages a debug session goes through, in order, and whether it reached each one. */
export function debugStages(session) {
  return [
    ['Reproduced', session.reproduction?.status === 'confirmed'],
    ['Cause confirmed', session.hypotheses.some((hypothesis) => hypothesis.status === 'confirmed')],
    ['Root cause', Boolean(session.root_cause)],
    ['Resolved', Boolean(session.resolution)],
    ['Verified', (session.verification ?? []).length > 0],
  ];
}

// The disc of a debug session lies on a table seen from above and in front: a point on it at a
// radius and an angle (0 to the right, a quarter turn towards the viewer), raised by a height,
// lands here. The far side is smaller than the near one.
const DISC = { top: 76, width: 600, height: 256, x: 300, y: 186, fold: 0.52, lean: 0.88, distance: 900, rise: 0.9 };

function onDisc(radius, angle, height = 0) {
  const across = radius * Math.cos(angle);
  const towards = radius * Math.sin(angle);
  const scale = DISC.distance / (DISC.distance - towards * DISC.lean);
  return [DISC.x + across * scale, DISC.y + (towards * DISC.fold - height * DISC.rise) * scale];
}

function arcOnDisc(radius, from, to, height, steps = 24) {
  return Array.from({ length: steps + 1 }, (_, step) => onDisc(radius, from + ((to - from) * step) / steps, height));
}

function polygon(points, props) {
  return s('polygon', { ...props, points: points.map(([x, y]) => `${x.toFixed(1)},${y.toFixed(1)}`).join(' ') });
}

/** The top of a ring segment between two radii, at a height. */
function band(inner, outer, from, to, height, props) {
  return polygon([...arcOnDisc(outer, from, to, height), ...arcOnDisc(inner, to, from, height)], props);
}

/** The wall of a ring segment at one radius, from the table up to a height. */
function wall(radius, from, to, height, props) {
  return polygon([...arcOnDisc(radius, from, to, height), ...arcOnDisc(radius, to, from, 0)], props);
}

const RAISE = { confirmed: 18, inconclusive: 10, proposed: 7, refuted: 3 };

/** A hypothesis as a raised segment of the inner ring: far wall, near wall, then its top. */
function prism(hypothesis, from, to) {
  const tone = HYPOTHESIS_TONE[hypothesis.status] ?? 'neutral';
  const height = RAISE[hypothesis.status] ?? 6;
  const near = Math.sin((from + to) / 2) > 0;
  const [inner, outer] = [78, 112];
  const walls = near ? [inner, outer] : [outer, inner];
  return s('g', { class: 'radial-prism', data: { tone } },
    walls.map((radius) => wall(radius, from, to, height, { class: 'radial-prism-wall' })),
    band(inner, outer, from, to, height, { class: 'radial-prism-top' }));
}

/**
 * The face of a debug session: a disc tilted in perspective. Its outer ring is the five stages
 * of the session, segmented and ticked; on the inner ring each hypothesis is a raised segment,
 * as tall as its outcome is firm; the symptom is an orb standing upright in the middle with the
 * stages reached as its figure. Every reading is also in the label of the picture.
 */
export function debugInstrument(session) {
  const stages = debugStages(session);
  const reached = stages.filter(([, done]) => done).length;
  const ticks = Array.from({ length: 100 }, (_, index) => {
    const angle = (index / 100) * Math.PI * 2 - Math.PI / 2;
    const long = index % 10 === 0;
    const [x1, y1] = onDisc(158, angle);
    const [x2, y2] = onDisc(long ? 170 : 164, angle);
    return s('line', { class: 'radial-tick', data: { long }, x1: x1.toFixed(1), y1: y1.toFixed(1), x2: x2.toFixed(1), y2: y2.toFixed(1) });
  });
  const segment = (Math.PI * 2) / stages.length;
  const arcs = stages.map(([name, done], index) => {
    const from = -Math.PI / 2 + index * segment + 0.03;
    const to = from + segment - 0.06;
    const middle = (from + to) / 2;
    const [x, y] = onDisc(186, middle);
    const anchor = Math.cos(middle) > 0.25 ? 'start' : Math.cos(middle) < -0.25 ? 'end' : 'middle';
    return {
      shape: s('g', { class: 'radial-stage', data: { done } },
        wall(150, from, to, done ? 5 : 2, { class: 'radial-stage-wall' }),
        band(134, 150, from, to, done ? 5 : 2, { class: 'radial-stage-top' })),
      label: s('text', { class: 'radial-stage-label', x: x.toFixed(1), y: (y + Math.sin(middle) * 10).toFixed(1), 'text-anchor': anchor, 'dominant-baseline': 'middle', data: { done } }, name),
    };
  });
  const count = session.hypotheses.length;
  const slot = (Math.PI * 2) / Math.max(count, 1);
  const hypotheses = session.hypotheses.map((hypothesis, index) => {
    const from = -Math.PI / 2 + index * slot + 0.06;
    const to = from + slot - 0.12;
    const middle = (from + to) / 2;
    const [x, y] = onDisc(95, middle, (RAISE[hypothesis.status] ?? 6) + 12);
    return {
      near: Math.sin(middle),
      shape: prism(hypothesis, from, to),
      label: s('text', { class: 'radial-ray-label', x: x.toFixed(1), y: y.toFixed(1), 'text-anchor': 'middle' }, hypothesis.id),
    };
  }).sort((first, second) => first.near - second.near);
  const random = (() => {
    let state = 7;
    return () => {
      state = (state * 16807) % 2147483647;
      return state / 2147483647;
    };
  })();
  const orb = { x: DISC.x, y: DISC.y - 34, r: 28 };
  const dots = Array.from({ length: 110 }, () => {
    const angle = random() * Math.PI * 2;
    const distance = Math.sqrt(random()) * (orb.r - 4);
    return s('circle', { class: 'radial-dot', cx: (orb.x + Math.cos(angle) * distance).toFixed(1), cy: (orb.y + Math.sin(angle) * distance).toFixed(1), r: (0.5 + random() * 0.9).toFixed(2) });
  });
  const outcome = (value) => session.hypotheses.filter((hypothesis) => hypothesis.status === value).length;
  const label = `Session ${session.id}, ${sentence(session.status).toLowerCase()}: ${reached} of ${stages.length} stages reached (${stages.filter(([, done]) => done).map(([name]) => name.toLowerCase()).join(', ') || 'none'}). `
    + `${count} hypotheses: ${outcome('confirmed')} confirmed, ${outcome('refuted')} refuted, ${outcome('inconclusive')} inconclusive, ${outcome('proposed')} proposed.`;
  const plate = arcOnDisc(178, 0, Math.PI * 2, 0, 72);
  return h('figure', { class: 'radial', data: { status: session.status } },
    s('svg', { class: 'radial-face', viewBox: `0 ${DISC.top} ${DISC.width} ${DISC.height}`, role: 'img', 'aria-label': label },
      polygon([...arcOnDisc(178, 0, Math.PI, 0, 36), ...arcOnDisc(178, Math.PI, 0, -9, 36)], { class: 'radial-plate-edge' }),
      polygon(plate, { class: 'radial-plate' }),
      polygon(arcOnDisc(124, 0, Math.PI * 2, 0, 72), { class: 'radial-guide' }),
      polygon(arcOnDisc(60, 0, Math.PI * 2, 0, 48), { class: 'radial-guide' }),
      ticks,
      arcs.map((arc) => arc.shape),
      hypotheses.filter((item) => item.near < 0).map((item) => item.shape),
      s('ellipse', { class: 'radial-orb-shadow', cx: DISC.x, cy: DISC.y, rx: orb.r * 1.1, ry: orb.r * 1.1 * DISC.fold }),
      s('circle', { class: 'radial-halo', cx: orb.x, cy: orb.y, r: orb.r * 1.6 }),
      s('circle', { class: 'radial-orb', cx: orb.x, cy: orb.y, r: orb.r }),
      dots,
      s('circle', { class: 'radial-orb-rim', cx: orb.x, cy: orb.y, r: orb.r }),
      hypotheses.filter((item) => item.near >= 0).map((item) => item.shape),
      arcs.map((arc) => arc.label),
      hypotheses.map((item) => item.label),
      s('text', { class: 'radial-figure', x: orb.x, y: orb.y + 1, 'text-anchor': 'middle', 'dominant-baseline': 'middle' }, `${reached}/${stages.length}`)));
}
