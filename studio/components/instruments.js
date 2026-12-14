// Instruments shared by the views: metric pills with a small series, a heat grid that is a
// real table, a step timeline and the radial face of a debug session. Each one carries its
// reading in text; the drawing is a picture of that text, hidden from assistive technology
// or labelled as one image.

import { h, s } from '../core/dom.js';
import { sentence } from '../core/format.js';

/** Small bars of a series, for a pill. The pill says in words what the series is. */
export function sparkBars(values, tone) {
  const series = values.length ? values : [0];
  const top = Math.max(1, ...series);
  const width = 64;
  const gap = 2;
  const bar = Math.max(2, (width - gap * (series.length - 1)) / series.length);
  return s('svg', { class: 'spark', viewBox: `0 0 ${width} 20`, preserveAspectRatio: 'none', 'aria-hidden': 'true', focusable: 'false', data: { tone } },
    s('line', { class: 'spark-base', x1: 0, y1: 19.5, x2: width, y2: 19.5 }),
    series.map((value, index) => {
      const tall = Math.max(1.5, (value / top) * 18);
      return s('rect', { class: 'spark-bar', x: (index * (bar + gap)).toFixed(2), y: (19 - tall).toFixed(2), width: bar.toFixed(2), height: tall.toFixed(2), rx: 0.75 });
    }));
}

/**
 * A row of metric pills. items: [{ label, value, note, tone, series }]. series draws bars;
 * the note must say what they are, since the bars are hidden from screen readers.
 */
export function pills(items, label) {
  return h('dl', { class: 'pills', 'aria-label': label }, items.filter(Boolean).map((item) => h('div', { class: 'pill', data: { tone: item.tone } },
    h('dt', { class: 'pill-label' }, item.label),
    h('dd', { class: 'pill-value' }, item.value),
    item.series ? h('dd', { class: 'pill-spark' }, sparkBars(item.series, item.tone)) : null,
    item.note ? h('dd', { class: 'pill-note' }, item.note) : null)));
}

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

/**
 * The face of a debug session: the symptom as an orb in the middle, each hypothesis as a ray
 * ending in a marker of its outcome, and around them a ring of the five stages of the session.
 */
export function debugInstrument(session) {
  const size = 360;
  const centre = size / 2;
  const stages = debugStages(session);
  const reached = stages.filter(([, done]) => done).length;
  const ring = 150;
  const ticks = Array.from({ length: 100 }, (_, index) => {
    const angle = (index / 100) * Math.PI * 2 - Math.PI / 2;
    const long = index % 10 === 0;
    return s('line', {
      class: 'radial-tick', data: { long },
      x1: (centre + Math.cos(angle) * ring).toFixed(2), y1: (centre + Math.sin(angle) * ring).toFixed(2),
      x2: (centre + Math.cos(angle) * (ring + (long ? 8 : 4))).toFixed(2), y2: (centre + Math.sin(angle) * (ring + (long ? 8 : 4))).toFixed(2),
    });
  });
  const segment = (Math.PI * 2) / stages.length;
  const arcs = stages.map(([name, done], index) => {
    const start = -Math.PI / 2 + index * segment + 0.04;
    const end = start + segment - 0.08;
    const radius = ring - 8;
    const large = end - start > Math.PI ? 1 : 0;
    const from = [centre + Math.cos(start) * radius, centre + Math.sin(start) * radius];
    const to = [centre + Math.cos(end) * radius, centre + Math.sin(end) * radius];
    const middle = (start + end) / 2;
    const labelAt = [centre + Math.cos(middle) * (ring + 18), centre + Math.sin(middle) * (ring + 18)];
    const anchor = Math.cos(middle) > 0.25 ? 'start' : Math.cos(middle) < -0.25 ? 'end' : 'middle';
    return [
      s('path', { class: 'radial-stage', data: { done }, d: `M${from[0].toFixed(2)} ${from[1].toFixed(2)}A${radius} ${radius} 0 ${large} 1 ${to[0].toFixed(2)} ${to[1].toFixed(2)}` }),
      s('text', { class: 'radial-stage-label', x: labelAt[0].toFixed(1), y: labelAt[1].toFixed(1), 'text-anchor': anchor, 'dominant-baseline': 'middle', data: { done } }, name.toUpperCase()),
    ];
  });
  const count = session.hypotheses.length;
  const rays = session.hypotheses.map((hypothesis, index) => {
    const angle = -Math.PI / 2 + ((index + 0.5) / Math.max(count, 1)) * Math.PI * 2;
    const reach = hypothesis.status === 'confirmed' ? 118 : 100;
    const tip = [centre + Math.cos(angle) * reach, centre + Math.sin(angle) * reach];
    const tone = HYPOTHESIS_TONE[hypothesis.status] ?? 'neutral';
    return s('g', { class: 'radial-ray', data: { tone } },
      s('line', { x1: (centre + Math.cos(angle) * 40).toFixed(2), y1: (centre + Math.sin(angle) * 40).toFixed(2), x2: tip[0].toFixed(2), y2: tip[1].toFixed(2) }),
      s('circle', { class: 'radial-marker', cx: tip[0].toFixed(2), cy: tip[1].toFixed(2), r: 5 }),
      s('circle', { class: 'radial-marker-core', cx: tip[0].toFixed(2), cy: tip[1].toFixed(2), r: 2 }),
      s('text', { class: 'radial-ray-label', x: (centre + Math.cos(angle) * (reach - 16)).toFixed(1), y: (centre + Math.sin(angle) * (reach - 16) - 8).toFixed(1), 'text-anchor': 'middle' }, hypothesis.id));
  });
  const random = (() => {
    let state = 7;
    return () => {
      state = (state * 16807) % 2147483647;
      return state / 2147483647;
    };
  })();
  const dots = Array.from({ length: 90 }, () => {
    const angle = random() * Math.PI * 2;
    const distance = Math.sqrt(random()) * 34;
    return s('circle', { class: 'radial-dot', cx: (centre + Math.cos(angle) * distance).toFixed(1), cy: (centre + Math.sin(angle) * distance).toFixed(1), r: (0.6 + random() * 0.9).toFixed(2) });
  });
  const outcome = (value) => session.hypotheses.filter((hypothesis) => hypothesis.status === value).length;
  const label = `Session ${session.id}, ${sentence(session.status).toLowerCase()}: ${reached} of ${stages.length} stages reached (${stages.filter(([, done]) => done).map(([name]) => name.toLowerCase()).join(', ') || 'none'}). `
    + `${count} hypotheses: ${outcome('confirmed')} confirmed, ${outcome('refuted')} refuted, ${outcome('inconclusive')} inconclusive, ${outcome('proposed')} proposed.`;
  return h('figure', { class: 'radial', data: { status: session.status } },
    s('svg', { class: 'radial-face', viewBox: `0 0 ${size} ${size}`, role: 'img', 'aria-label': label },
      s('circle', { class: 'radial-halo', cx: centre, cy: centre, r: 70 }),
      s('circle', { class: 'radial-guide', cx: centre, cy: centre, r: 100 }),
      ticks, arcs, rays,
      s('circle', { class: 'radial-orb', cx: centre, cy: centre, r: 38 }),
      dots,
      s('text', { class: 'radial-figure', x: centre, y: centre + 4, 'text-anchor': 'middle', 'dominant-baseline': 'middle' }, `${reached}/${stages.length}`)));
}
