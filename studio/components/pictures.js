// The five pictures of the stage. Each is a layout of the same model: it gives every record a
// place, a colour and a size, and adds the lines, the meshes and the anchors of labels that make
// the picture readable. Records keep their key across pictures, so switching one picture for
// another moves the same particles. Points whose key starts with "~" are structure (the anatomy of
// the brain, the shell of a cloud, the empty seats of the arena), drawn faint and never counted.
//
// The model, built by the overview from what the runtime serves:
//   demands: [{ id, title, phase, tone, records, share, stats: [[label, value, tone]] }]
//   sources: [{ id, label, view, state, tag, caption, links: [{ demand, state, weight }], card }]
//   records: [{ key, demand, area, kind, tone, held, source, task }]
//   views:   [{ id, title }]  every view of the menu
//   areas:   { view: { count, tone, waits, facts: [[term, value, tone]] } }
//   axons:   [{ from, to, weight, state, cause }]
//   ring:    { figure, caption, sub, ticks: [{ share, tone }] } for the demand in focus

import { box, ring, wall, curve, bezier } from './scene3d.js';

export const PICTURES = [
  { id: 'cloud', name: 'Cloud', icon: 'picture-cloud', meaning: 'Demands as clouds of their records, joined where they draw on the same source.' },
  { id: 'graph', name: 'Graph', icon: 'picture-graph', meaning: 'Every demand as a tree of its records, lit where they are held.' },
  { id: 'bipartite', name: 'Bipartite', icon: 'picture-bipartite', meaning: 'Demands lined up against their sources. The wider the ribbon, the more records between them.' },
  { id: 'rings', name: 'Rings', icon: 'picture-rings', meaning: 'One demand as an arena: its records seated by area, the chosen time window as the outer wall.' },
  { id: 'brain', name: 'Brain', icon: 'picture-brain', meaning: 'The whole project as a brain: every view of the menu, wired by how work flows between them.' },
];

export const LOBES = [
  { id: 'centre', label: 'Centre', views: ['overview', 'projects'] },
  { id: 'frontal', label: 'Frontal lobe', views: ['brainstorming', 'planning', 'specifications', 'tasks', 'decisions', 'costs'] },
  { id: 'parietal', label: 'Parietal lobe', views: ['governance', 'questionnaires', 'gates', 'hooks', 'quality', 'security'] },
  { id: 'temporal', label: 'Temporal lobes', views: ['evidence', 'traceability', 'audit', 'glossary', 'documents'] },
  { id: 'occipital', label: 'Occipital lobe', views: ['debugging', 'network'] },
  { id: 'cerebellum', label: 'Cerebellum', views: ['delivery', 'branches', 'worktrees'] },
  { id: 'brainstem', label: 'Brainstem', views: ['agents', 'skills', 'mcp', 'environment', 'harnesses'] },
];

export const SECTORS = [
  { id: 'demand', label: 'Demand', views: ['tasks', 'decisions', 'costs'] },
  { id: 'controls', label: 'Controls', views: ['gates', 'hooks', 'questionnaires'] },
  { id: 'memory', label: 'Memory', views: ['evidence', 'audit', 'traceability'] },
  { id: 'diagnostics', label: 'Diagnostics', views: ['debugging', 'network'] },
  { id: 'delivery', label: 'Delivery', views: ['delivery', 'branches', 'worktrees'] },
  { id: 'platform', label: 'Platform', views: ['agents', 'skills', 'mcp'] },
];

const SOURCE_SECTOR = { gates: 'controls', hooks: 'controls', questionnaires: 'controls', decisions: 'demand', owner: 'demand', evidence: 'memory' };
const BRAIN_SCALE = 1.75;
const BRAIN_LIFT = 1.85;

// Where each view sits in the brain: x to the right hemisphere, y up, z to the front.
const PLACE = {
  overview: [0, 0.04, 0.04], projects: [0, -0.2, 0.22],
  brainstorming: [-0.36, 0.36, 0.8], planning: [0.32, 0.4, 0.78], specifications: [-0.56, 0.02, 0.72],
  tasks: [-0.2, 0.56, 0.52], decisions: [0.52, 0.06, 0.74], costs: [0.26, 0.58, 0.46],
  governance: [-0.32, 0.62, 0.08], questionnaires: [0.32, 0.62, 0.12], gates: [-0.5, 0.44, -0.22],
  hooks: [0.52, 0.44, -0.18], quality: [-0.16, 0.6, -0.34], security: [0.2, 0.58, -0.38],
  evidence: [-0.82, -0.1, 0.24], traceability: [-0.78, -0.28, -0.08], documents: [-0.7, -0.34, 0.44],
  audit: [0.82, -0.12, 0.2], glossary: [0.78, -0.3, -0.1],
  debugging: [-0.3, 0.18, -0.9], network: [0.3, 0.18, -0.9],
  delivery: [0, -0.4, -0.88], branches: [-0.38, -0.56, -0.7], worktrees: [0.38, -0.56, -0.7],
  agents: [-0.14, -0.72, -0.3], skills: [0.14, -0.8, -0.32], mcp: [0.3, -0.9, -0.36], environment: [-0.12, -0.98, -0.4], harnesses: [0.12, -1.1, -0.42],
};
/** Where each view sits in the brain, for the minimap. */
export const brainPlaces = () => PLACE;

const BRAIN_ORDER = LOBES.flatMap((lobe) => lobe.views);
const brainAt = (view) => {
  const [x, y, z] = PLACE[view] ?? [0, 0, 0];
  return [x * BRAIN_SCALE, y * BRAIN_SCALE + BRAIN_LIFT, z * BRAIN_SCALE];
};

/* Seeded randomness, so a record keeps its place between frames and visits. */
export function seeded(text) {
  let state = 2166136261;
  for (const char of String(text)) state = Math.imul(state ^ char.charCodeAt(0), 16777619) >>> 0;
  return () => {
    state = (state + 0x6d2b79f5) >>> 0;
    let value = state;
    value = Math.imul(value ^ (value >>> 15), value | 1);
    value ^= value + Math.imul(value ^ (value >>> 7), value | 61);
    return ((value ^ (value >>> 14)) >>> 0) / 4294967296;
  };
}

const gauss = (random) => Math.sqrt(-2 * Math.log(random() || 1e-6)) * Math.cos(Math.PI * 2 * random());

function direction(random) {
  const theta = random() * Math.PI * 2;
  const cosine = random() * 2 - 1;
  const ring = Math.sqrt(1 - cosine * cosine);
  return [ring * Math.cos(theta), cosine, ring * Math.sin(theta)];
}

const add = (a, b, scale = 1) => [a[0] + b[0] * scale, a[1] + b[1] * scale, a[2] + b[2] * scale];
const lerp = (a, b, t) => [a[0] + (b[0] - a[0]) * t, a[1] + (b[1] - a[1]) * t, a[2] + (b[2] - a[2]) * t];

const STATE_TONE = { flows: 'flow', waiting: 'waiting', blocking: 'blocking', failed: 'failed' };

function lineFor(points, palette, state, weight = 1) {
  const strong = state === 'blocking' || state === 'failed';
  return {
    points, c: palette(STATE_TONE[state] ?? 'flow', strong ? 0.95 : state === 'waiting' ? 0.8 : 0.42),
    w: state === 'blocking' ? 2.6 : strong ? 2 : 1 + Math.min(2.6, Math.sqrt(weight) * 0.35),
    dash: state === 'blocking' ? 14 : 0, state,
  };
}

/** The floor every picture stands on: a grid that fades into the fog. */
function floor(palette, y = 0) {
  const lines = [];
  for (let step = -12; step <= 12; step += 1) {
    const strong = step % 4 === 0;
    const c = palette('grid', strong ? 0.3 : 0.14);
    lines.push({ points: Array.from({ length: 9 }, (_, index) => [step, y, -12 + index * 3]), c, w: 1, dash: 0 });
    lines.push({ points: Array.from({ length: 9 }, (_, index) => [-12 + index * 3, y, step]), c, w: 1, dash: 0 });
  }
  return lines;
}

/** A source as a small stack of plates, with its outline in the colour of its state. */
function stack(centre, palette, state, levels = 3, angle = 0) {
  const meshes = [];
  const lines = [];
  const edge = palette(STATE_TONE[state] === 'flow' ? 'rim' : STATE_TONE[state] ?? 'rim', 0.9);
  for (let level = 0; level < levels; level += 1) {
    const base = [centre[0], centre[1] + level * 0.12, centre[2]];
    meshes.push({ triangles: box(base, [0.42, 0.085, 0.3], angle), c: palette('disc', 0.95) });
    const cos = Math.cos(angle);
    const sin = Math.sin(angle);
    const corner = (x, z, y) => [base[0] + x * cos - z * sin, base[1] + y, base[2] + x * sin + z * cos];
    lines.push({ points: [corner(-0.21, -0.15, 0.085), corner(0.21, -0.15, 0.085), corner(0.21, 0.15, 0.085), corner(-0.21, 0.15, 0.085), corner(-0.21, -0.15, 0.085)], c: edge, w: 1, dash: 0 });
  }
  return { meshes, lines, top: [centre[0], centre[1] + levels * 0.12, centre[2]] };
}

function hiddenParticle(record) {
  return { key: record.key, p: null, c: [0, 0, 0, 0], s: 0, group: -1 };
}

function recordSize(record) {
  if (record.kind === 'task') return 4.2;
  if (record.kind === 'event' || record.kind === 'transition') return 1.7;
  return 2.5;
}

function recordColour(record, palette, held) {
  const faint = held && !record.held;
  return palette(record.tone ?? 'core', faint ? 0.08 : record.held ? 1 : 0.82);
}

function sourceAnchor(source, p, extra = {}) {
  return {
    key: `source:${source.id}`, kind: 'source', p, focusable: true, title: source.label,
    label: { head: source.label, tag: source.tag, tone: source.state, caption: source.caption },
    action: { type: 'open', view: source.view },
    card: source.card ? { ...source.card } : null,
    describe: `${source.label}: ${source.tag ? `${source.tag.toLowerCase()}, ` : ''}${source.caption}`, ...extra,
  };
}

function demandAnchor(demand, p, radius, centre) {
  return {
    key: `demand:${demand.id}`, kind: 'demand', p, centre, radius, focusable: true, title: demand.title,
    label: { id: demand.id, phase: demand.phase, tone: demand.tone, title: demand.title, stats: demand.stats },
    action: { type: 'drill', demand: demand.id },
    describe: `${demand.id}, ${demand.title}, ${demand.phase ?? ''}. ${demand.stats.map(([label, value]) => `${label} ${value}`).join(', ')}. Enter opens its arena.`,
  };
}

/* 1. Cloud: every demand a sphere of its records in space, the sources above them. */
function placeDemands(demands) {
  const count = demands.length;
  const most = Math.max(1, ...demands.map((demand) => demand.records));
  return new Map(demands.map((demand, index) => {
    const radius = 0.42 + 0.62 * Math.sqrt(demand.records / most);
    const random = seeded(demand.id);
    const centre = count <= 6
      ? [(index - (count - 1) / 2) * Math.min(2.5, 9 / Math.max(1, count)), 1.35 + (index % 3) * 0.22, (index % 2 ? 0.9 : -0.7) + (random() - 0.5) * 0.4]
      : [Math.cos(index * 2.4) * 1.25 * Math.sqrt(index + 0.5), 1.35 + (index % 3) * 0.2, Math.sin(index * 2.4) * 0.9 * Math.sqrt(index + 0.5)];
    return [demand.id, { centre, radius, index }];
  }));
}

function placeSources(sources, y, z, spacing) {
  return new Map(sources.map((source, index) => [source.id, [(index - (sources.length - 1) / 2) * spacing, y, z + (index % 2 ? 0.35 : -0.15)]]));
}

function cloud(model, { palette, held }) {
  const shown = model.demands.filter((demand) => model.scope === 'all' || demand.id === model.scope);
  const places = placeDemands(shown);
  const sourcePlaces = placeSources(model.sources, 3.2, -2.6, 1.75);
  const particles = [];
  const lines = floor(palette);
  const meshes = [];
  const anchors = [];
  const groups = new Map(shown.map((demand, index) => [demand.id, index]));
  for (const record of model.records) {
    const place = places.get(record.demand);
    const at = sourcePlaces.get(record.source);
    if (place) {
      const random = seeded(record.key);
      const unit = direction(random);
      const depth = record.kind === 'task' ? 0.78 + random() * 0.16 : random() ** 1.35 * 0.92;
      particles.push({ key: record.key, p: add(place.centre, unit, place.radius * depth), c: recordColour(record, palette, held), s: recordSize(record) * (record.held ? 1.3 : 1), group: place.index, order: depth * 0.6 + place.index * 0.1 });
      continue;
    }
    if (!record.demand && at) {
      const random = seeded(record.key);
      particles.push({ key: record.key, p: add(add(at, [0, 0.6, 0]), direction(random), 0.32 * random() ** 0.7), c: recordColour(record, palette, held), s: 2, group: 100 + model.sources.findIndex((source) => source.id === record.source), order: 0.5 });
      continue;
    }
    particles.push(hiddenParticle(record));
  }
  for (const demand of shown) {
    const place = places.get(demand.id);
    // The shell is the shape of the cloud, not data: faint, never counted.
    for (let index = 0; index < 150; index += 1) {
      const y = 1 - ((index + 0.5) / 150) * 2;
      const r = Math.sqrt(1 - y * y);
      const angle = index * 2.39996;
      particles.push({ key: `~shell:${demand.id}:${index}`, p: add(place.centre, [r * Math.cos(angle), y, r * Math.sin(angle)], place.radius * 1.06), c: palette('core', 0.1), s: 1.3, group: place.index, order: 0.9 });
    }
    lines.push({ points: curve(add(place.centre, [0, -place.radius, 0]), add(place.centre, [0, -place.radius - 0.3, 0]), [place.centre[0], 0.3, place.centre[2]], [place.centre[0], 0, place.centre[2]], 6), c: palette('grid', 0.35), w: 1, dash: 0 });
    anchors.push(demandAnchor(demand, add(place.centre, [0, place.radius + 0.18, 0]), place.radius, place.centre));
  }
  model.sources.forEach((source) => {
    const at = sourcePlaces.get(source.id);
    const object = stack(at, palette, source.state);
    meshes.push(...object.meshes);
    lines.push(...object.lines);
    anchors.push(sourceAnchor(source, add(object.top, [0, 0.22, 0])));
    for (const link of source.links) {
      const place = places.get(link.demand);
      if (!place) continue;
      const top = add(place.centre, [0, place.radius, 0]);
      lines.push({ ...lineFor(curve(at, add(at, [0, -1.2, 0.5]), add(top, [0, 1.1, 0]), top, 28), palette, link.state, link.weight), link: `${source.id}>${link.demand}` });
    }
  });
  return {
    particles, lines, meshes, anchors, groups,
    camera: { yaw: 0, pitch: 0.27, distance: shown.length > 4 ? 12 : 10.5, target: [0, 1.75, 0], fov: 0.75 },
    words: wordsForDemands(model, shown),
  };
}

/* 2. Graph: sources on an upper plane, a tree of records growing from the floor for every demand. */
const HUBS = { task: [-0.45, 1.5, 0], evidence: [0.45, 1.75, 0], decision: [0, 1.95, 0.35], check: [0, 2.1, -0.35], event: [0, 1.2, 0.45], transition: [0, 1.2, 0.45], debug: [0.3, 1.3, -0.4] };
const SOURCE_HUB = { gates: 'check', decisions: 'decision', owner: 'decision', evidence: 'evidence', hooks: 'evidence' };

function graph(model, { palette, held }) {
  const shown = model.demands.filter((demand) => model.scope === 'all' || demand.id === model.scope);
  const spacing = Math.min(2.7, 10 / Math.max(1, shown.length));
  const roots = new Map(shown.map((demand, index) => [demand.id, [(index - (shown.length - 1) / 2) * spacing, 0, index % 2 ? 0.7 : 0.1]]));
  const sourcePlaces = placeSources(model.sources, 3.7, -1.4, 1.8);
  const particles = [];
  const lines = floor(palette);
  const meshes = [];
  const anchors = [];
  const leaves = new Map();
  const twig = palette('grid', 0.5);
  for (const demand of shown) {
    const root = roots.get(demand.id);
    const hub = add(root, [0, 1, 0]);
    lines.push({ points: [root, lerp(root, hub, 0.5), hub], c: palette('rim', 0.6), w: 1.6, dash: 0 });
    for (const kind of new Set(Object.values(HUBS).map((value) => value.join()))) {
      const offset = kind.split(',').map(Number);
      lines.push({ points: curve(hub, add(hub, [0, 0.2, 0]), add(root, [offset[0], offset[1] - 0.2, offset[2]]), add(root, offset), 8), c: palette('rim', 0.4), w: 1.1, dash: 0 });
    }
  }
  // Tasks first, so evidence can grow from the task it proves.
  const ordered = [...model.records].sort((left, right) => (left.kind === 'task' ? 0 : 1) - (right.kind === 'task' ? 0 : 1));
  const counts = new Map();
  for (const record of ordered) {
    const root = roots.get(record.demand);
    if (!root) {
      const at = sourcePlaces.get(record.source);
      if (!record.demand && at) {
        const random = seeded(record.key);
        particles.push({ key: record.key, p: add(add(at, [0, 0.55, 0]), direction(random), 0.3 * random() ** 0.7), c: recordColour(record, palette, held), s: 2, group: 100, order: 0.4 });
        continue;
      }
      particles.push(hiddenParticle(record));
      continue;
    }
    const random = seeded(record.key);
    const hub = add(root, HUBS[record.kind] ?? HUBS.event);
    const index = counts.get(`${record.demand}:${record.kind}`) ?? 0;
    counts.set(`${record.demand}:${record.kind}`, index + 1);
    let p;
    if (record.kind === 'task') {
      const angle = index * 2.39996;
      const reach = 0.14 + 0.045 * Math.sqrt(index);
      p = add(hub, [Math.cos(angle) * reach, 0.12 * Math.sin(index * 1.3) + reach * 0.4, Math.sin(angle) * reach]);
      leaves.set(`${record.demand}:${record.task}`, p);
      lines.push({ points: [hub, p], c: twig, w: 1, dash: 0 });
    }
    const leaf = record.kind === 'evidence' ? leaves.get(`${record.demand}:${record.task}`) : null;
    if (!p && leaf) p = add(leaf, [(random() - 0.5) * 0.12, 0.08 + random() * 0.16, (random() - 0.5) * 0.12]);
    if (!p) p = add(hub, direction(random), 0.08 + 0.2 * random() ** 0.6 * (1 + Math.sqrt(index) * 0.03));
    const lit = record.held;
    particles.push({ key: record.key, p, c: recordColour(record, palette, held), s: recordSize(record) * (lit ? 1.6 : 0.9), group: shown.findIndex((demand) => demand.id === record.demand), order: (p[1] / 3) * 0.8 });
  }
  shown.forEach((demand) => anchors.push(demandAnchor(demand, add(roots.get(demand.id), [0, 2.55, 0]), 0.6, add(roots.get(demand.id), [0, 1.5, 0]))));
  model.sources.forEach((source) => {
    const at = sourcePlaces.get(source.id);
    const object = stack(at, palette, source.state, 2);
    meshes.push(...object.meshes);
    lines.push(...object.lines);
    anchors.push(sourceAnchor(source, add(object.top, [0, 0.22, 0])));
    for (const link of source.links) {
      const root = roots.get(link.demand);
      if (!root) continue;
      const target = add(root, HUBS[SOURCE_HUB[source.id] ?? 'event']);
      lines.push({ ...lineFor(curve(at, add(at, [0, -0.6, 0.4]), add(target, [0, 0.9, 0]), target, 28), palette, link.state, link.weight), link: `${source.id}>${link.demand}` });
    }
  });
  return {
    particles, lines, meshes, anchors,
    camera: { yaw: 0, pitch: 0.17, distance: shown.length > 4 ? 12.5 : 10.5, target: [0, 1.85, 0], fov: 0.75 },
    words: wordsForDemands(model, shown),
  };
}

/* 3. Bipartite: demands on a plane at the left, sources on a plane at the right, ribbons of records between. */
function bipartite(model, { palette, held }) {
  const shown = model.demands.filter((demand) => model.scope === 'all' || demand.id === model.scope);
  const column = (count, index) => (count <= 1 ? 1.9 : 3.4 - (index * 3) / (count - 1));
  const left = new Map(shown.map((demand, index) => [demand.id, [-3.3, column(shown.length, index), 0]]));
  const right = new Map(model.sources.map((source, index) => [source.id, [3.3, column(model.sources.length, index), 0]]));
  const particles = [];
  const lines = floor(palette);
  const meshes = [];
  const anchors = [];
  const ribbons = new Map();
  for (const source of model.sources) {
    for (const link of source.links) {
      if (!left.has(link.demand)) continue;
      const a = left.get(link.demand);
      const b = right.get(source.id);
      const points = [add(a, [0.35, 0, 0]), add(a, [2.3, 0, 1.5]), add(b, [-2.3, 0, 1.5]), add(b, [-0.35, 0, 0])];
      ribbons.set(`${link.demand}>${source.id}`, points);
      const tone = STATE_TONE[link.state] ?? 'flow';
      lines.push({ points: curve(...points, 32), c: palette(tone, 0.16), w: 2 + Math.min(14, Math.sqrt(link.weight) * 2.2), dash: 0, link: `${source.id}>${link.demand}` });
      lines.push({ ...lineFor(curve(...points, 32), palette, link.state, 1), w: link.state === 'blocking' ? 2.2 : 1, link: `${source.id}>${link.demand}` });
    }
  }
  for (const record of model.records) {
    const random = seeded(record.key);
    const ribbon = record.demand ? ribbons.get(`${record.demand}>${record.source}`) : null;
    const group = shown.findIndex((demand) => demand.id === record.demand);
    if (ribbon) {
      const t = 0.06 + 0.88 * random();
      const spread = 0.05 + Math.min(0.2, Math.sqrt(model.records.length) * 0.004);
      particles.push({ key: record.key, p: add(bezier(...ribbon, t), [0, gauss(random) * spread, gauss(random) * spread]), c: recordColour(record, palette, held), s: recordSize(record), group, order: t * 0.8 });
      continue;
    }
    const at = record.demand ? left.get(record.demand) : right.get(record.source);
    if (!at) {
      particles.push(hiddenParticle(record));
      continue;
    }
    const radius = record.demand ? 0.3 : 0.22;
    particles.push({ key: record.key, p: add(at, direction(random), radius * random() ** 0.6), c: recordColour(record, palette, held), s: recordSize(record) * 0.9, group: record.demand ? group : 100, order: 0.1 });
  }
  shown.forEach((demand) => {
    const at = left.get(demand.id);
    for (let index = 0; index < 60; index += 1) {
      const y = 1 - ((index + 0.5) / 60) * 2;
      const r = Math.sqrt(1 - y * y);
      particles.push({ key: `~shell:${demand.id}:${index}`, p: add(at, [r * Math.cos(index * 2.39996), y, r * Math.sin(index * 2.39996)], 0.36), c: palette('core', 0.1), s: 1.2, group: shown.indexOf(demand), order: 0.2 });
    }
    anchors.push({ ...demandAnchor(demand, add(at, [-0.5, 0, 0]), 0.4, at), side: 'left' });
  });
  model.sources.forEach((source) => {
    const at = right.get(source.id);
    const object = stack(add(at, [0.2, -0.12, 0]), palette, source.state, 2, Math.PI / 2);
    meshes.push(...object.meshes);
    lines.push(...object.lines);
    anchors.push(sourceAnchor(source, add(at, [0.6, 0, 0]), { side: 'right' }));
  });
  // The two planes, as thin frames.
  for (const x of [-3.3, 3.3]) lines.push({ points: [[x, 0, -1], [x, 3.9, -1], [x, 3.9, 1], [x, 0, 1], [x, 0, -1]], c: palette('grid', 0.35), w: 1, dash: 0 });
  return {
    particles, lines, meshes, anchors,
    camera: { yaw: 0, pitch: 0.1, distance: 10, target: [0, 1.9, 0.4], fov: 0.75 },
    words: wordsForDemands(model, shown),
  };
}

/* 4. Rings: one demand as an arena, its records seated by area, the time window as the wall. */
const ROWS = 9;
const SEAT = 0.075;
const BASE = 0.16;
const TIERS = [{ inner: 0.92, outer: 1.52, y: BASE }, { inner: 1.52, outer: 2.12, y: BASE + 0.05 }, { inner: 2.12, outer: 2.78, y: BASE + 0.1 }];
const rowRadius = (row) => 1.02 + Math.floor(row / 3) * 0.6 + (row % 3) * 0.2;
const rowHeight = (row) => TIERS[Math.floor(row / 3)].y + 0.025;

export function arena(model) {
  const mine = model.records.filter((record) => record.demand === model.scope);
  const sectors = SECTORS.map((sector) => ({
    ...sector,
    views: sector.views.map((view) => ({ id: view, title: model.views.find((item) => item.id === view)?.title ?? view, records: mine.filter((record) => record.area === view) }))
      .filter((view) => view.records.length),
  })).filter((sector) => sector.views.length);
  const weight = (view) => 1 + Math.sqrt(view.records.length);
  const total = sectors.reduce((sum, sector) => sum + sector.views.reduce((inner, view) => inner + weight(view), 0), 0) || 1;
  const gap = 0.07;
  const small = 0.02;
  const free = Math.PI * 2 - gap * sectors.length - small * sectors.reduce((sum, sector) => sum + sector.views.length - 1, 0);
  let angle = -Math.PI / 2 + gap / 2;
  const segments = [];
  sectors.forEach((sector, sectorIndex) => {
    sector.from = angle;
    sector.views.forEach((view, viewIndex) => {
      const span = (free * weight(view)) / total;
      segments.push({ sector: sectorIndex, view, from: angle, to: angle + span });
      angle += span + (viewIndex < sector.views.length - 1 ? small : 0);
    });
    sector.to = angle;
    angle += gap;
  });
  for (const segment of segments) {
    let spacing = SEAT;
    const capacity = () => Array.from({ length: ROWS }, (_, row) => Math.max(1, Math.floor(((segment.to - segment.from) * rowRadius(row)) / spacing))).reduce((sum, value) => sum + value, 0);
    while (capacity() < segment.view.records.length && spacing > 0.02) spacing *= 0.85;
    segment.seats = [];
    for (let row = 0; row < ROWS; row += 1) {
      const count = Math.max(1, Math.floor(((segment.to - segment.from) * rowRadius(row)) / spacing));
      for (let seat = 0; seat < count; seat += 1) segment.seats.push({ row, radius: rowRadius(row), angle: segment.from + ((segment.to - segment.from) * (seat + 0.5)) / count });
    }
  }
  return { sectors, segments };
}

const onRing = (radius, angle, y) => [radius * Math.cos(angle), y, radius * Math.sin(angle)];

function rings(model, { palette, held }) {
  const { sectors, segments } = arena(model);
  const particles = [];
  const lines = floor(palette);
  const meshes = [];
  const anchors = [];
  const seated = new Set();
  // The arena: a base that stands on the floor, three tiers rising outwards, a plate in the middle.
  meshes.push({ triangles: [...ring([0, 0, 0], 0, 3.25, BASE, 72), ...wall([0, 0, 0], 3.25, 0, BASE, 72)], c: palette('disc', 0.94) });
  TIERS.slice(1).forEach((tier, index) => meshes.push({ triangles: [...ring([0, 0, 0], tier.inner, 2.78, tier.y, 72), ...wall([0, 0, 0], tier.inner, TIERS[index].y, tier.y, 72)], c: palette('disc-high', 0.96) }));
  meshes.push({ triangles: [...ring([0, 0, 0], 0, 0.78, BASE + 0.07, 48), ...wall([0, 0, 0], 0.78, BASE, BASE + 0.07, 48)], c: palette('disc-high', 1) });
  lines.push({ points: Array.from({ length: 73 }, (_, index) => onRing(3.25, (index / 72) * Math.PI * 2, BASE + 0.002)), c: palette('rim', 0.6), w: 1, dash: 0 });
  lines.push({ points: Array.from({ length: 73 }, (_, index) => onRing(0.78, (index / 72) * Math.PI * 2, BASE + 0.072)), c: palette('rim', 0.7), w: 1, dash: 0 });
  segments.forEach((segment, index) => {
    const records = segment.view.records;
    records.slice(0, segment.seats.length).forEach((record, order) => {
      const seat = segment.seats[order];
      seated.add(record.key);
      particles.push({ key: record.key, p: onRing(seat.radius, seat.angle, rowHeight(seat.row)), c: recordColour(record, palette, held), s: record.kind === 'task' ? 3.4 : 2.3, group: index, order: seat.row / ROWS });
    });
    segment.seats.slice(records.length).forEach((seat, order) => {
      particles.push({ key: `~seat:${segment.view.id}:${order}`, p: onRing(seat.radius, seat.angle, rowHeight(seat.row)), c: palette('core', 0.12), s: 1.4, group: index, order: seat.row / ROWS });
    });
    const worst = ['negative', 'hold', 'attention'].find((tone) => records.some((record) => record.tone === tone));
    const arc = Array.from({ length: 17 }, (_, step) => onRing(2.84, segment.from + ((segment.to - segment.from) * step) / 16, TIERS[2].y + 0.004));
    lines.push({ points: arc, c: palette(worst ?? 'grid', worst ? 0.95 : 0.4), w: worst ? 2.2 : 1, dash: 0 });
    const heldCount = records.filter((record) => record.held).length;
    const failed = records.filter((record) => record.tone === 'negative').length;
    const waiting = records.filter((record) => record.tone === 'attention').length;
    const facts = [['Records', String(records.length)], heldCount ? ['Held', String(heldCount), 'hold'] : null, failed ? ['Failed', String(failed), 'negative'] : null, waiting ? ['Waiting', String(waiting), 'attention'] : null].filter(Boolean);
    const middle = (segment.from + segment.to) / 2;
    anchors.push({
      key: `segment:${segment.view.id}`, kind: 'segment', p: onRing(1.9, middle, TIERS[1].y + 0.05), focusable: true, title: segment.view.title,
      segment: index, from: segment.from, to: segment.to, sector: sectors[segment.sector].label,
      card: { kicker: sectors[segment.sector].label, title: segment.view.title, facts, hint: 'Enter or click opens' },
      action: { type: 'open', view: segment.view.id, demand: model.scope },
      describe: `${segment.view.title}, ${sectors[segment.sector].label.toLowerCase()}: ${facts.map(([term, value]) => `${value} ${term.toLowerCase()}`).join(', ')}. Enter opens it.`,
    });
  });
  // Spokes between areas, and the name of each area on the rim.
  sectors.forEach((sector) => {
    const at = sector.from - 0.035;
    lines.push({ points: [onRing(0.85, at, BASE + 0.01), onRing(2.82, at, TIERS[2].y + 0.01)], c: palette('grid', 0.5), w: 1, dash: 0 });
    anchors.push({ key: `sector:${sector.id}`, kind: 'lobe', p: onRing(3.02, (sector.from + sector.to) / 2, BASE + 0.01), label: { text: sector.label } });
  });
  // The wall: a tick for every step of the window, a taller one in the colour of every event.
  const steps = model.ring?.steps ?? 96;
  for (let step = 0; step < steps; step += 1) {
    const angle = -Math.PI / 2 + (step / steps) * Math.PI * 2;
    const long = step % (model.ring?.every ?? 4) === 0;
    lines.push({ points: [onRing(3.02, angle, BASE), onRing(3.02, angle, BASE + (long ? 0.16 : 0.07))], c: palette('grid', long ? 0.7 : 0.4), w: 1, dash: 0 });
  }
  for (const tick of model.ring?.ticks ?? []) {
    const angle = -Math.PI / 2 + tick.share * Math.PI * 2;
    lines.push({ points: [onRing(3.1, angle, BASE), onRing(3.1, angle, BASE + 0.34)], c: palette(tick.tone ?? 'core', 0.9), w: 1.4, dash: 0 });
  }
  // The sources stand on the floor beside the area they serve.
  const used = new Map();
  model.sources.forEach((source) => {
    const sectorIndex = sectors.findIndex((sector) => sector.id === SOURCE_SECTOR[source.id]);
    const sector = sectors[sectorIndex];
    const turn = used.get(sectorIndex) ?? 0;
    used.set(sectorIndex, turn + 1);
    const angle = sector ? (sector.from + sector.to) / 2 + (turn - 0.5) * 0.32 : -Math.PI / 2 + (model.sources.indexOf(source) / model.sources.length) * Math.PI * 2;
    const object = stack(onRing(3.62, angle, 0), palette, source.state, 3, -angle);
    meshes.push(...object.meshes);
    lines.push(...object.lines);
    const head = onRing(4.05, angle, 1.05);
    lines.push({ points: [object.top, add(object.top, [0, 0.3, 0]), head], c: palette('grid', 0.8), w: 1, dash: 0 });
    anchors.push(sourceAnchor(source, head));
    if (source.state === 'blocking' && sector) {
      lines.push({ ...lineFor(Array.from({ length: 33 }, (_, step) => onRing(3.18, sector.from + ((sector.to - sector.from) * step) / 32, BASE + 0.01)), palette, 'blocking'), w: 2.4 });
    }
  });
  for (const record of model.records) if (!seated.has(record.key)) particles.push(hiddenParticle(record));
  anchors.push({ key: 'centre', kind: 'centre', p: [0, BASE + 0.08, 0], label: model.ring ?? { figure: '', caption: '' } });
  return {
    particles, lines, meshes, anchors, segments, sectors,
    camera: { yaw: 0.15, pitch: 0.78, distance: 8.4, target: [0, 0.1, 0], fov: 0.72 },
    pick: (scene, x, y) => {
      const point = scene.onPlane(x, y, TIERS[1].y);
      if (!point) return null;
      const radius = Math.hypot(point[0], point[2]);
      if (radius < 0.85 || radius > 2.95) return null;
      const angle = Math.atan2(point[2], point[0]);
      const hit = segments.findIndex((segment) => [angle, angle + Math.PI * 2, angle - Math.PI * 2].some((value) => value >= segment.from && value <= segment.to));
      return hit >= 0 ? `segment:${segments[hit].view.id}` : null;
    },
    words: [
      ...segments.map((segment) => ({ text: `${sectors[segment.sector].label}, ${segment.view.title}`, count: `${segment.view.records.length} records`, view: segment.view.id, demand: model.scope })),
      ...model.sources.map((source) => ({ text: `Source ${source.label}`, count: [source.tag, source.caption].filter(Boolean).join(', '), view: source.view })),
    ],
  };
}

/* 5. Brain: every view of the menu, records clustered around the view that shows them. */
function anatomy() {
  const random = seeded('anatomy');
  const points = [];
  const ellipsoid = (centre, axes, count, keep) => {
    for (let index = 0; index < count; index += 1) {
      const theta = random() * Math.PI * 2;
      const cosine = random() * 2 - 1;
      const ring = Math.sqrt(1 - cosine * cosine);
      const unit = [ring * Math.cos(theta), cosine, ring * Math.sin(theta)];
      const fold = Math.sin(11 * theta + 4 * Math.sin(9 * cosine)) * Math.sin(27 * cosine + 2.5 * Math.cos(4 * theta));
      const swell = 1 + 0.045 * fold;
      if (!keep(unit, random)) continue;
      points.push([centre[0] + axes[0] * unit[0] * swell, centre[1] + axes[1] * unit[1] * swell * (unit[1] < -0.2 ? 0.8 : 1), centre[2] + axes[2] * unit[2] * swell, 0.5 + 0.5 * fold]);
    }
  };
  for (const side of [-1, 1]) {
    ellipsoid([0.34 * side, 0.04, 0], [0.6, 0.6, 0.98], 900, (unit, draw) => !(unit[0] * side < -0.55 && draw() < 0.8));
    ellipsoid([0.52 * side, -0.3, 0.12], [0.3, 0.2, 0.52], 170, (unit) => unit[0] * side > -0.1);
  }
  const before = points.length;
  ellipsoid([0, -0.5, -0.66], [0.58, 0.26, 0.32], 340, () => true);
  for (let index = before; index < points.length; index += 1) points[index][3] = 0.5 + 0.5 * Math.sin(points[index][1] * 46);
  for (let index = 0; index < 160; index += 1) {
    const along = random();
    const angle = random() * Math.PI * 2;
    points.push([Math.cos(angle) * 0.12, -0.42 - along * 0.74, -0.3 - along * 0.12 + Math.sin(angle) * 0.12, 0.4 + 0.3 * random()]);
  }
  return points;
}

const ANATOMY = anatomy();

function brain(model, { palette, held }) {
  const particles = [];
  const lines = floor(palette);
  const anchors = [];
  const group = new Map(BRAIN_ORDER.map((view, index) => [view, index]));
  ANATOMY.forEach(([x, y, z, light], index) => {
    particles.push({ key: `~brain:${index}`, p: [x * BRAIN_SCALE, y * BRAIN_SCALE + BRAIN_LIFT, z * BRAIN_SCALE], c: palette('core', 0.06 + 0.2 * light), s: 1.6, group: -1, order: 0.3 + 0.4 * ((y + 1) / 2) });
  });
  const sizes = new Map();
  for (const record of model.records) {
    const place = PLACE[record.area];
    if (!place) {
      particles.push(hiddenParticle(record));
      continue;
    }
    const count = model.areas[record.area]?.count ?? 1;
    const spread = (0.05 + Math.min(0.1, Math.sqrt(count) * 0.006)) * BRAIN_SCALE;
    const random = seeded(record.key);
    particles.push({ key: record.key, p: add(brainAt(record.area), [gauss(random) * spread, gauss(random) * spread, gauss(random) * spread]), c: recordColour(record, palette, held), s: 2.1, group: group.get(record.area), order: 0.5 + random() * 0.3 });
  }
  for (const view of model.views) {
    if (!PLACE[view.id]) continue;
    const area = model.areas[view.id] ?? { count: 0 };
    const size = view.id === 'overview' ? 13 : 6 + Math.min(9, Math.log2(1 + (area.count ?? 0)) * 1.3);
    sizes.set(view.id, size);
    const tone = area.tone === 'negative' ? 'blocking' : area.tone === 'attention' ? 'attention' : 'signal';
    particles.push({ key: `~node:${view.id}`, p: brainAt(view.id), c: palette(tone, 1), s: size, group: group.get(view.id), order: 0.2 });
    const lobe = LOBES.find((item) => item.views.includes(view.id));
    const facts = area.facts ?? [];
    anchors.push({
      key: `view:${view.id}`, kind: 'view', p: brainAt(view.id), focusable: true, title: view.title, group: group.get(view.id),
      label: { text: view.title, waits: area.waits, tone: area.tone, here: view.id === 'overview' },
      card: { kicker: lobe?.label ?? '', title: view.id === 'overview' ? `${view.title}, you are here` : view.title, facts, hint: 'Enter or click opens' },
      action: { type: 'open', view: view.id },
      describe: `${view.title}, ${(lobe?.label ?? '').toLowerCase()}${facts.length ? `, ${facts.map(([term, value]) => `${value} ${term.toLowerCase()}`).join(', ')}` : ''}. Enter opens it.`,
    });
  }
  for (const lobe of LOBES.filter((item) => item.id !== 'centre')) {
    const centre = lobe.views.map(brainAt).reduce((sum, point) => add(sum, point, 1 / lobe.views.length), [0, 0, 0]);
    const out = [centre[0] * 0.45, (centre[1] - BRAIN_LIFT) * 0.4, centre[2] * 0.3];
    const groups = lobe.views.map((view) => group.get(view));
    anchors.push({ key: `lobe:${lobe.id}`, kind: 'lobe', p: add(centre, out), label: { text: lobe.label }, range: [Math.min(...groups), Math.max(...groups)] });
  }
  const middle = [0, BRAIN_LIFT, 0];
  for (const axon of model.axons) {
    if (!PLACE[axon.from] || !PLACE[axon.to]) continue;
    const a = brainAt(axon.from);
    const b = brainAt(axon.to);
    const points = curve(a, lerp(a, middle, 0.5), lerp(b, middle, 0.5), b, 24);
    lines.push({ ...lineFor(points, palette, axon.state ?? 'flows', axon.weight), w: axon.state === 'blocking' ? 2.4 : 0.8 + Math.min(2.6, Math.log2(1 + (axon.weight ?? 0)) * 0.4), axon: `${axon.from}>${axon.to}` });
    if (axon.cause) {
      anchors.push({ key: `cause:${axon.from}>${axon.to}`, kind: 'cause', p: points[12], focusable: true, title: axon.cause.title, card: axon.cause, action: { type: 'open', view: axon.to }, describe: `${axon.cause.title}. ${axon.cause.facts.map(([term, value]) => `${term} ${value}`).join(', ')}` });
    }
  }
  return {
    particles, lines, meshes: [], anchors,
    camera: { yaw: 0.62, pitch: 0.3, distance: 7.6, target: [0, BRAIN_LIFT, 0], fov: 0.72 },
    axonPath: (from, to) => (PLACE[from] && PLACE[to] ? curve(brainAt(from), lerp(brainAt(from), middle, 0.5), lerp(brainAt(to), middle, 0.5), brainAt(to), 24) : null),
    words: LOBES.flatMap((lobe) => lobe.views.map((view) => {
      const area = model.areas[view] ?? {};
      return { group: lobe.label, text: model.views.find((item) => item.id === view)?.title ?? view, view, count: [area.count ? `${area.count} records` : '', area.waits ? `${area.waits} waiting` : ''].filter(Boolean).join(', ') };
    })),
  };
}

function wordsForDemands(model, shown) {
  return [
    ...shown.map((demand) => ({ text: `${demand.id} ${demand.title}`, count: demand.stats.map(([label, value]) => `${label.toLowerCase()} ${value}`).join(', '), drill: demand.id })),
    ...model.sources.map((source) => ({ text: `Source ${source.label}`, count: [source.tag, source.caption].filter(Boolean).join(', '), view: source.view })),
    ...model.sources.flatMap((source) => source.links.filter((link) => link.state === 'blocking' && shown.some((demand) => demand.id === link.demand))
      .map((link) => ({ group: 'What blocks what', text: `${source.label} blocks ${link.demand}`, count: source.card?.title ?? '', view: source.view, demand: link.demand }))),
  ];
}

export const LAYOUTS = { cloud, graph, bipartite, rings, brain };
