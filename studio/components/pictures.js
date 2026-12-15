// The five pictures of the stage. Each is a layout of the same model: it gives every record a
// place, a colour and a size, and adds the lines, the orbs, the markers, the meshes and the anchors
// of labels that make the picture readable. Records keep their key across pictures, so switching
// one picture for another moves the same particles. Points whose key starts with "~" are structure
// (the anatomy of the brain, the bright core of a node), drawn faint and never counted.
//
// What is data and what is material: every particle is a record; every tick of a dial is a task,
// its arc the verified ones; every bar of the arena wall counts the timed records of its window;
// every module in the wall is a held record; every post stands for a source that blocks or waits.
// Glass, halos, sheen, the floor, the fog and the pulses are material and carry no quantity.
//
// The model, built by the overview from what the runtime serves:
//   demands: [{ id, title, phase, tone, records, share, stats: [[label, value, tone]], dial }]
//   sources: [{ id, label, view, state, tag, caption, links: [{ demand, state, weight }], card }]
//   records: [{ key, demand, area, kind, tone, held, source, task, label, state }]
//   views:   [{ id, title }]  every view of the menu
//   areas:   { view: { count, tone, waits, facts: [[term, value, tone]] } }
//   axons:   [{ from, to, weight, state, cause }]
//   ring:    { figure, caption, sub, steps, every, window, buckets: [{ count, tone }] } for the demand in focus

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
// A source keeps the hue of its area of the menu while it flows; a state that matters takes over.
const SOURCE_AREA = { gates: 'area-controls', hooks: 'area-controls', questionnaires: 'area-controls', decisions: 'area-demand', owner: 'area-demand', evidence: 'area-memory' };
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
const sub = (a, b) => [a[0] - b[0], a[1] - b[1], a[2] - b[2]];
const lerp = (a, b, t) => [a[0] + (b[0] - a[0]) * t, a[1] + (b[1] - a[1]) * t, a[2] + (b[2] - a[2]) * t];
const length = (a) => Math.hypot(a[0], a[1], a[2]);
const unit = (a) => {
  const size = length(a) || 1;
  return [a[0] / size, a[1] / size, a[2] / size];
};

const STATE_TONE = { flows: 'flow', waiting: 'waiting', blocking: 'blocking', failed: 'failed' };
const SEVERITY = { negative: 3, hold: 2, attention: 1 };
const STATE_WORD = { negative: 'Failing', hold: 'Held', attention: 'Waiting' };

/** A link as a hairline: blocking runs solid red with a fine static dash, so its shape differs too. */
function lineFor(points, palette, state, weight = 1) {
  const strong = state === 'blocking' || state === 'failed';
  return {
    points, c: palette(STATE_TONE[state] ?? 'flow', strong ? 0.92 : state === 'waiting' ? 0.72 : 0.34 + Math.min(0.2, Math.sqrt(weight) * 0.03)),
    w: state === 'blocking' ? 1.4 : 1, dash: state === 'blocking' ? 22 : 0, state,
  };
}

/** Pulses run along a link from its source to its demand, a little faster where something blocks. */
function pulseFor(key, state) {
  const random = seeded(`pulse:${key}`);
  return { every: (state === 'blocking' ? 2300 : state === 'failed' ? 2900 : 3600) + random() * 1800, phase: random() * 3000, reverse: true };
}

function sourceColour(source, palette, state = source.state, alpha = 1) {
  if (state === 'blocking' || state === 'failed' || state === 'waiting') return palette(STATE_TONE[state], alpha);
  return palette(SOURCE_AREA[source.id] ?? 'rim', alpha);
}

/** The floor every picture stands on: a grid so faint it reads as a surface, fading to the edges. */
function floor(palette, { y = 0, centre = [0, 0], reach = 10 } = {}) {
  const lines = [];
  const steps = Array.from({ length: 13 }, (_, index) => -12 + index * 2);
  const fade = (x, z) => Math.max(0, 1 - (Math.hypot(x - centre[0], z - centre[1]) / reach) ** 2);
  for (let step = -12; step <= 12; step += 1) {
    const c = palette('grid', step % 4 === 0 ? 0.16 : 0.085);
    lines.push({ points: steps.map((z) => [step, y, z]), alphas: steps.map((z) => fade(step, z)), c, w: 1, dash: 0 });
    lines.push({ points: steps.map((x) => [x, y, step]), alphas: steps.map((x) => fade(x, step)), c, w: 1, dash: 0 });
  }
  return lines;
}

function hiddenParticle(record) {
  return { key: record.key, p: null, c: [0, 0, 0, 0], s: 0, group: -1 };
}

function recordSize(record) {
  if (record.kind === 'task') return 4;
  if (record.kind === 'event' || record.kind === 'transition') return 1.7;
  return 2.5;
}

// Brightness by kind, with a fixed shimmer per record: material, not a measure.
const BRIGHT = { task: 1, check: 0.92, decision: 0.92, ask: 0.95, evidence: 0.85, debug: 0.85, capture: 0.8, hook: 0.72, transition: 0.6, event: 0.55 };
function recordColour(record, palette, held) {
  const faint = held && !record.held;
  const shimmer = 0.7 + 0.3 * seeded(`${record.key}#`)();
  return palette(record.tone ?? 'core', faint ? 0.08 : record.held ? 1 : 0.86 * (BRIGHT[record.kind] ?? 0.8) * shimmer);
}

/** The glass of a demand, with the dial of its tasks when it has any. */
function demandOrb(demand, centre, radius, palette, group, { dial = true } = {}) {
  const tone = demand.tone === 'blocking' ? 'blocking' : demand.tone === 'hold' ? 'hold' : 'signal';
  const ticks = demand.dial?.tasks ?? 0;
  return {
    key: `orb:${demand.id}`, p: centre, r: radius, group,
    tone: palette(tone, 0.95), accent: palette('core', 0.95), warn: palette(demand.dial?.heldTone ?? 'hold', 0.95),
    dial: dial && ticks ? { ticks: Math.min(ticks, 120), verified: Math.min(demand.dial.verified, 120), held: Math.min(demand.dial.held, 120) } : null,
  };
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

function demandAnchor(demand, p, radius, centre, extra = {}) {
  return {
    key: `demand:${demand.id}`, kind: 'demand', p, centre, radius, focusable: true, title: demand.title, place: 'orbit',
    label: { id: demand.id, phase: demand.phase, tone: demand.tone, title: demand.title, stats: demand.stats },
    action: { type: 'drill', demand: demand.id },
    describe: `${demand.id}, ${demand.title}, ${demand.phase ?? ''}. ${demand.stats.map(([label, value]) => `${label} ${value}`).join(', ')}. Enter opens its arena.`,
    ...extra,
  };
}

function portAnchor(source, link, p, centre) {
  return {
    key: `port:${source.id}>${link.demand}`, kind: 'port', p, centre, pickable: true, title: `${source.label} of ${link.demand}`,
    label: { text: source.label, count: String(link.weight), tone: link.state },
    action: { type: 'open', view: source.view, demand: link.demand },
  };
}

/** What the picture holds, for the corner of the stage. */
function linkMeta(model, shown) {
  const links = model.sources.flatMap((source) => source.links.filter((link) => shown.some((demand) => demand.id === link.demand)));
  const blocking = links.filter((link) => link.state === 'blocking').length;
  const waiting = links.filter((link) => link.state === 'waiting').length;
  return [
    `${shown.length} of ${model.demands.length} demands · ${model.sources.length} sources`,
    [`${links.length} links`, blocking ? `${blocking} blocking` : '', waiting ? `${waiting} waiting` : ''].filter(Boolean).join(' · '),
  ];
}

/* 1. Cloud: every demand a sphere of glass lit by its records, the sources between them. */
const SLOTS = [[-2.6, 1.95, 0.2], [1.95, 2.85, -1.1], [3.15, 0.7, 0.55], [-0.2, 0.5, 0.95], [-3.9, 0.05, 1.2], [1.05, -0.35, 1.7]];
// The camera of the cloud looks a little down; ports sit on the rim as the camera sees it.
const CLOUD_PITCH = 0.2;
const RIGHT = [1, 0, 0];
const UP = [0, Math.cos(CLOUD_PITCH), -Math.sin(CLOUD_PITCH)];

function cloudSlots(count) {
  if (count === 1) return [[0, 1.6, 0]];
  if (count === 2) return [[-1.7, 1.9, 0], [1.8, 1.25, 0.5]];
  if (count <= SLOTS.length) return SLOTS.slice(0, count);
  return Array.from({ length: count }, (_, index) => [Math.cos(index * 2.4) * 1.3 * Math.sqrt(index + 0.5), 1.3 + (index % 3) * 0.45, Math.sin(index * 2.4) * 0.9 * Math.sqrt(index + 0.5)]);
}

function placeDemands(demands) {
  const most = Math.max(1, ...demands.map((demand) => demand.records));
  const ranked = [...demands].sort((left, right) => right.records - left.records || left.id.localeCompare(right.id));
  const slots = cloudSlots(demands.length);
  return new Map(demands.map((demand, index) => [demand.id, { centre: slots[ranked.indexOf(demand)], radius: 0.42 + 0.6 * Math.sqrt(demand.records / most), index }]));
}

// A source floats where the demands it feeds pull it, pushed out of every sphere and away from the
// other sources. Deterministic: the same model gives the same places.
function placeHubs(sources, places) {
  const spheres = [...places.values()];
  const hubs = sources.map((source, index) => {
    const linked = source.links.map((link) => ({ place: places.get(link.demand), weight: Math.max(1, link.weight) })).filter((item) => item.place);
    const total = linked.reduce((sum, item) => sum + item.weight, 0);
    const centroid = linked.length
      ? linked.reduce((sum, item) => add(sum, item.place.centre, item.weight / total), [0, 0, 0])
      : [(index - (sources.length - 1) / 2) * 1.4, 3.7, -1.4];
    const angle = index * 2.39996 + 0.7;
    const home = [centroid[0] + Math.cos(angle) * 0.8, centroid[1] + Math.sin(angle) * 0.6 + 0.2, centroid[2] - 0.5];
    return { id: source.id, home, at: [...home] };
  });
  for (let round = 0; round < 120; round += 1) {
    for (const hub of hubs) {
      for (const sphere of spheres) {
        const dx = hub.at[0] - sphere.centre[0];
        const dy = hub.at[1] - sphere.centre[1];
        const distance = Math.hypot(dx, dy);
        const need = sphere.radius * 1.55 + 0.5;
        if (distance >= need) continue;
        const nx = distance > 1e-4 ? dx / distance : 0;
        const ny = distance > 1e-4 ? dy / distance : 1;
        hub.at[0] += nx * (need - distance) * 0.5;
        hub.at[1] += ny * (need - distance) * 0.5;
      }
      for (const other of hubs) {
        if (other === hub) continue;
        const dx = hub.at[0] - other.at[0];
        const dy = hub.at[1] - other.at[1];
        const distance = Math.hypot(dx, dy);
        if (distance >= 1.2) continue;
        const nx = distance > 1e-4 ? dx / distance : 1;
        const ny = distance > 1e-4 ? dy / distance : 0;
        hub.at[0] += nx * (1.2 - distance) * 0.25;
        hub.at[1] += ny * (1.2 - distance) * 0.25;
      }
      hub.at[0] += (hub.home[0] - hub.at[0]) * 0.015;
      hub.at[1] += (hub.home[1] - hub.at[1]) * 0.015;
      hub.at[0] = Math.max(-4.4, Math.min(4.4, hub.at[0]));
      hub.at[1] = Math.max(-0.4, Math.min(4, hub.at[1]));
    }
  }
  return new Map(hubs.map((hub) => [hub.id, hub.at]));
}

/** Angles of the ports of one sphere, kept apart so two diamonds never sit on each other. */
function spreadAngles(entries, gap = 0.46) {
  const sorted = [...entries].sort((left, right) => left.angle - right.angle);
  for (let round = 0; round < 12; round += 1) {
    for (let index = 1; index < sorted.length; index += 1) {
      const delta = sorted[index].angle - sorted[index - 1].angle;
      if (delta >= gap) continue;
      sorted[index - 1].angle -= (gap - delta) / 2;
      sorted[index].angle += (gap - delta) / 2;
    }
  }
  return sorted;
}

const onRim = (centre, radius, angle) => add(add(centre, RIGHT, Math.cos(angle) * radius), UP, Math.sin(angle) * radius);

function cloud(model, { palette, held }) {
  const shown = model.demands.filter((demand) => model.scope === 'all' || demand.id === model.scope);
  const places = placeDemands(shown);
  const hubs = placeHubs(model.sources, places);
  const particles = [];
  const lines = floor(palette, { y: -0.9 });
  const orbs = [];
  const markers = [];
  const anchors = [];
  for (const record of model.records) {
    const place = places.get(record.demand);
    const at = hubs.get(record.source);
    if (place) {
      const random = seeded(record.key);
      const depth = Math.cbrt(random()) * 0.88;
      particles.push({ key: record.key, p: add(place.centre, direction(random), place.radius * depth), c: recordColour(record, palette, held), s: recordSize(record) * (record.held ? 2.4 : 1.9), group: place.index, order: depth * 0.6 + place.index * 0.1 });
      continue;
    }
    if (!record.demand && at) {
      const random = seeded(record.key);
      particles.push({ key: record.key, p: add(at, direction(random), 0.26 * Math.cbrt(random())), c: recordColour(record, palette, held), s: 2, group: 100 + model.sources.findIndex((source) => source.id === record.source), order: 0.5 });
      continue;
    }
    particles.push(hiddenParticle(record));
  }
  for (const demand of shown) {
    const place = places.get(demand.id);
    orbs.push(demandOrb(demand, place.centre, place.radius, palette, place.index));
    anchors.push(demandAnchor(demand, onRim(place.centre, place.radius, Math.PI / 2), place.radius, place.centre));
  }
  // Ports: where a source meets a demand, on the rim facing the source.
  const ports = new Map();
  for (const source of model.sources) {
    const hub = hubs.get(source.id);
    for (const link of source.links) {
      const place = places.get(link.demand);
      if (!place) continue;
      const toward = sub(hub, place.centre);
      const entry = { source, link, angle: Math.atan2(toward[0] * UP[0] + toward[1] * UP[1] + toward[2] * UP[2], toward[0]) };
      ports.set(link.demand, [...(ports.get(link.demand) ?? []), entry]);
    }
  }
  for (const [demandId, entries] of ports) {
    const place = places.get(demandId);
    for (const { source, link, angle } of spreadAngles(entries)) {
      const hub = hubs.get(source.id);
      const port = onRim(place.centre, place.radius * 1.16, angle);
      const normal = unit(sub(port, place.centre));
      const reach = Math.max(0.35, Math.min(1.5, length(sub(hub, port)) * 0.42));
      const points = curve(port, add(port, normal, reach), add(hub, unit(sub(port, hub)), reach * 0.55), hub, 32);
      lines.push({ ...lineFor(points, palette, link.state, link.weight), link: `${source.id}>${link.demand}`, pulse: pulseFor(`${source.id}>${link.demand}`, link.state) });
      markers.push({ p: port, c: sourceColour(source, palette, link.state, 0.95), size: 9, shape: link.state === 'blocking' ? 'diamond-solid' : 'diamond', group: place.index });
      anchors.push(portAnchor(source, link, port, place.centre));
    }
  }
  model.sources.forEach((source) => {
    const hub = hubs.get(source.id);
    markers.push({ p: hub, c: sourceColour(source, palette, source.state, 1), size: 13, shape: 'diamond-dot', group: -2 });
    anchors.push(sourceAnchor(source, hub, { place: 'beside' }));
  });
  const ys = shown.map((demand) => places.get(demand.id).centre[1]);
  const middle = ys.length ? (Math.min(...ys) + Math.max(...ys)) / 2 : 1.6;
  return {
    particles, lines, meshes: [], orbs, markers, anchors,
    camera: { yaw: 0, pitch: CLOUD_PITCH, distance: shown.length > 4 ? 11.2 : 9.8, target: [0.1, middle + 0.1, 0], fov: 0.75 },
    words: wordsForDemands(model, shown),
    meta: linkMeta(model, shown),
  };
}

/* 2. Graph: sources on an upper plane, a tree of records growing from the floor for every demand. */
const HUBS = { task: [-0.45, 1.5, 0], evidence: [0.45, 1.75, 0], decision: [0, 1.95, 0.35], check: [0, 2.1, -0.35], event: [0, 1.2, 0.45], transition: [0, 1.2, 0.45], debug: [0.3, 1.3, -0.4] };
const SOURCE_HUB = { gates: 'check', decisions: 'decision', owner: 'decision', evidence: 'evidence', hooks: 'evidence' };

function placeSources(sources, y, z, spacing) {
  return new Map(sources.map((source, index) => [source.id, [(index - (sources.length - 1) / 2) * spacing, y, z + (index % 2 ? 0.35 : -0.15)]]));
}

function graph(model, { palette, held }) {
  const shown = model.demands.filter((demand) => model.scope === 'all' || demand.id === model.scope);
  const spacing = Math.min(2.7, 10 / Math.max(1, shown.length));
  const roots = new Map(shown.map((demand, index) => [demand.id, [(index - (shown.length - 1) / 2) * spacing, 0, index % 2 ? 0.7 : 0.1]]));
  const sourcePlaces = placeSources(model.sources, 3.7, -1.4, 1.8);
  const particles = [];
  const lines = floor(palette);
  const orbs = [];
  const markers = [];
  const anchors = [];
  const leaves = new Map();
  const twig = palette('rim', 0.32);
  shown.forEach((demand, index) => {
    const root = roots.get(demand.id);
    const hub = add(root, [0, 1, 0]);
    lines.push({ points: [root, lerp(root, hub, 0.5), hub], c: palette('rim', 0.55), w: 1, dash: 0 });
    for (const kind of new Set(Object.values(HUBS).map((value) => value.join()))) {
      const offset = kind.split(',').map(Number);
      lines.push({ points: curve(hub, add(hub, [0, 0.2, 0]), add(root, [offset[0], offset[1] - 0.2, offset[2]]), add(root, offset), 10), c: palette('rim', 0.3), w: 1, dash: 0 });
    }
    markers.push({ p: root, c: palette('rim', 0.7), size: 7, shape: 'diamond', group: index });
    orbs.push({ ...demandOrb(demand, hub, 0.14, palette, index, { dial: false }) });
  });
  // Tasks first, so evidence can grow from the task it proves.
  const ordered = [...model.records].sort((left, right) => (left.kind === 'task' ? 0 : 1) - (right.kind === 'task' ? 0 : 1));
  const counts = new Map();
  for (const record of ordered) {
    const root = roots.get(record.demand);
    if (!root) {
      const at = sourcePlaces.get(record.source);
      if (!record.demand && at) {
        const random = seeded(record.key);
        particles.push({ key: record.key, p: add(at, direction(random), 0.26 * Math.cbrt(random())), c: recordColour(record, palette, held), s: 2, group: 100, order: 0.4 });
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
  // Under every tree, on the floor, its card: the space above belongs to the links of the sources.
  shown.forEach((demand) => anchors.push(demandAnchor(demand, roots.get(demand.id), 0.62, add(roots.get(demand.id), [0, 1.65, 0]), { place: 'beside', prefer: ['below', 'lower', 'belowEnd', 'lowerEnd'] })));
  // The labels of the sources stand over their diamonds, so the links below stay clear.
  model.sources.forEach((source) => {
    const at = sourcePlaces.get(source.id);
    markers.push({ p: at, c: sourceColour(source, palette, source.state, 1), size: 13, shape: 'diamond-dot', group: -2 });
    anchors.push(sourceAnchor(source, at, { place: 'beside', prefer: ['above', 'upper'] }));
    for (const link of source.links) {
      const root = roots.get(link.demand);
      if (!root) continue;
      const target = add(root, HUBS[SOURCE_HUB[source.id] ?? 'event']);
      const group = shown.findIndex((demand) => demand.id === link.demand);
      lines.push({ ...lineFor(curve(at, add(at, [0, -0.6, 0.4]), add(target, [0, 0.9, 0]), target, 28), palette, link.state, link.weight), link: `${source.id}>${link.demand}`, pulse: pulseFor(`graph:${source.id}>${link.demand}`, link.state) });
      markers.push({ p: target, c: sourceColour(source, palette, link.state, 0.9), size: 8, shape: link.state === 'blocking' ? 'diamond-solid' : 'diamond', group });
    }
  });
  return {
    particles, lines, meshes: [], orbs, markers, anchors,
    camera: { yaw: 0, pitch: 0.17, distance: shown.length > 4 ? 12.5 : 10.5, target: [0.6, 1.35, 0], fov: 0.75 },
    words: wordsForDemands(model, shown),
    meta: linkMeta(model, shown),
  };
}

/* 3. Bipartite: demands on a plane at the left, sources on a plane at the right, ribbons of records between. */
function bipartite(model, { palette, held }) {
  const shown = model.demands.filter((demand) => model.scope === 'all' || demand.id === model.scope);
  // Each column spreads over four units of height, so the cards beside it have room to stack.
  const column = (count, index) => (count <= 1 ? 2 : 4 - (index * 4) / (count - 1));
  const left = new Map(shown.map((demand, index) => [demand.id, [-2.9, column(shown.length, index), 0]]));
  const right = new Map(model.sources.map((source, index) => [source.id, [2.3, column(model.sources.length, index), 0]]));
  const particles = [];
  const lines = floor(palette);
  const orbs = [];
  const markers = [];
  const anchors = [];
  const ribbons = new Map();
  const radius = Math.min(0.34, 1.5 / Math.max(1, shown.length));
  for (const source of model.sources) {
    for (const link of source.links) {
      if (!left.has(link.demand)) continue;
      const a = left.get(link.demand);
      const b = right.get(source.id);
      const points = [add(a, [radius * 1.4, 0, 0]), add(a, [2.3, 0, 1.5]), add(b, [-2.3, 0, 1.5]), add(b, [-0.2, 0, 0])];
      ribbons.set(`${link.demand}>${source.id}`, points);
      const tone = STATE_TONE[link.state] ?? 'flow';
      const group = shown.findIndex((demand) => demand.id === link.demand);
      lines.push({ points: curve(...points, 32), c: palette(tone, 0.1), w: 2 + Math.min(14, Math.sqrt(link.weight) * 2.2), dash: 0, link: `${source.id}>${link.demand}` });
      lines.push({ ...lineFor(curve(...points, 32), palette, link.state, 1), link: `${source.id}>${link.demand}`, pulse: pulseFor(`bipartite:${source.id}>${link.demand}`, link.state) });
      markers.push({ p: points[0], c: sourceColour(source, palette, link.state, 0.9), size: 7, shape: link.state === 'blocking' ? 'diamond-solid' : 'diamond', group });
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
    const reach = record.demand ? radius * 0.85 : 0.22;
    particles.push({ key: record.key, p: add(at, direction(random), reach * Math.cbrt(random())), c: recordColour(record, palette, held), s: recordSize(record) * 0.9, group: record.demand ? group : 100, order: 0.1 });
  }
  shown.forEach((demand, index) => {
    const at = left.get(demand.id);
    orbs.push(demandOrb(demand, at, radius, palette, index));
    anchors.push(demandAnchor(demand, add(at, [-radius, 0, 0]), radius, at, { prefer: [180, -160, 160, -140, 140, -120, -90, 120] }));
  });
  model.sources.forEach((source) => {
    const at = right.get(source.id);
    markers.push({ p: at, c: sourceColour(source, palette, source.state, 1), size: 13, shape: 'diamond-dot', group: -2 });
    anchors.push(sourceAnchor(source, at, { place: 'beside', prefer: ['right'] }));
  });
  // The two planes, as thin frames.
  for (const x of [-2.9, 2.3]) lines.push({ points: [[x, -0.4, -1], [x, 4.4, -1], [x, 4.4, 1], [x, -0.4, 1], [x, -0.4, -1]], c: palette('grid', 0.22), w: 1, dash: 0 });
  return {
    particles, lines, meshes: [], orbs, markers, anchors,
    camera: { yaw: 0, pitch: 0.1, distance: 10, target: [-1, 2, 0.4], fov: 0.75, room: 1400 },
    words: wordsForDemands(model, shown),
    meta: linkMeta(model, shown),
  };
}

/* 4. Rings: one demand as an arena, its records seated by area, the time window as the wall. */
const DISC = 3.3;
const TOP = 0.12;
const SEATS = [1.02, 2.74];
const TERRACE = 3.06;
const WALL = 3.27;
const PLATE = 0.82;

const onRing = (radius, angle, y) => [radius * Math.cos(angle), y, radius * Math.sin(angle)];
const arcOf = (radius, from, to, y, steps = 24) => Array.from({ length: steps + 1 }, (_, step) => onRing(radius, from + ((to - from) * step) / steps, y));
const severity = (records) => ['negative', 'hold', 'attention'].find((tone) => records.some((record) => record.tone === tone)) ?? null;

// Seats pack an area like a stand: a block of rows against the wall, about six seats wide for
// every row deep, centred in its area, at one spacing for the whole arena. The size of a block is
// the number of records of its area; held records take the first seats of the outer row, so they
// read as one lit stretch.
function seatsFor(segment, spacing) {
  const records = segment.view.records;
  const span = segment.to - segment.from;
  const plan = (gap) => {
    const rows = [];
    let left = records.length;
    let depth = Math.max(1, Math.round(Math.sqrt(records.length / 6)));
    for (let row = 0; left > 0; row += 1) {
      const radius = SEATS[1] - gap / 2 - row * gap;
      if (radius < SEATS[0]) return null;
      const capacity = Math.max(1, Math.floor((span * radius) / gap) - 1);
      const used = Math.min(capacity, Math.ceil(left / Math.max(1, depth - row)));
      rows.push({ row, radius, used, pitch: gap / radius });
      left -= used;
      if (row + 1 >= depth) depth += 1;
    }
    return rows;
  };
  let gap = spacing;
  let rows = plan(gap);
  while (!rows && gap > 0.03) {
    gap *= 0.9;
    rows = plan(gap);
  }
  rows ??= [];
  const middle = (segment.from + segment.to) / 2;
  const seats = rows.flatMap(({ row, radius, used, pitch }) => Array.from({ length: used }, (_, index) => ({ row, radius, angle: middle + (index - (used - 1) / 2) * pitch })));
  const ranked = [...records].sort((left, right) => (right.held ? 1 : 0) - (left.held ? 1 : 0));
  return { rows: rows.length, spacing: gap, placed: ranked.map((record, index) => ({ record, seat: seats[index] })) };
}

export function arena(model) {
  const mine = model.records.filter((record) => record.demand === model.scope);
  const sectors = SECTORS.map((sector) => ({
    ...sector,
    views: sector.views.map((view) => ({ id: view, title: model.views.find((item) => item.id === view)?.title ?? view, records: mine.filter((record) => record.area === view) }))
      .filter((view) => view.records.length),
  })).filter((sector) => sector.views.length);
  const weight = (view) => 1 + Math.sqrt(view.records.length);
  const total = sectors.reduce((sum, sector) => sum + sector.views.reduce((inner, view) => inner + weight(view), 0), 0) || 1;
  const gap = 0.09;
  const small = 0.025;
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
    sector.records = sector.views.flatMap((view) => view.records);
    sector.severity = severity(sector.records);
    angle += gap;
  });
  const seatArea = (free / 2) * (SEATS[1] ** 2 - SEATS[0] ** 2);
  const spacing = Math.max(0.068, Math.min(0.095, Math.sqrt(seatArea / Math.max(1, mine.length)) * 0.6));
  for (const segment of segments) Object.assign(segment, seatsFor(segment, spacing));
  return { sectors, segments };
}

const KIND_NOUN = { task: ['task', 'tasks'], check: ['check', 'checks'], evidence: ['evidence record', 'evidence records'], decision: ['decision', 'decisions'], debug: ['debug session', 'debug sessions'], transition: ['transition', 'transitions'], event: ['event', 'events'], capture: ['capture', 'captures'] };
function countNoun(records) {
  const kinds = new Set(records.map((record) => record.kind));
  const [one, many] = kinds.size === 1 ? KIND_NOUN[[...kinds][0]] ?? ['record', 'records'] : ['record', 'records'];
  return `${records.length} ${records.length === 1 ? one : many}`;
}

function sectorCard(sector) {
  const held = sector.records.filter((record) => record.held).length;
  const failed = sector.records.filter((record) => record.tone === 'negative').length;
  const waiting = sector.records.filter((record) => record.tone === 'attention').length;
  const worst = sector.records.find((record) => record.tone === 'negative') ?? sector.records.find((record) => record.held) ?? sector.records.find((record) => record.tone === 'attention') ?? null;
  return {
    kicker: sector.label, state: STATE_WORD[sector.severity] ?? 'Clear', tone: sector.severity ?? 'positive', title: countNoun(sector.records),
    facts: [['Areas', String(sector.views.length)], ['Held', String(held), held ? 'hold' : null], failed || !waiting ? ['Failed', String(failed), failed ? 'negative' : null] : ['Waiting', String(waiting), 'attention']],
    item: worst ? { text: worst.label ?? worst.key, state: worst.state ?? '', tone: worst.tone } : null,
  };
}

function rings(model, { palette, held }) {
  const { sectors, segments } = arena(model);
  const particles = [];
  const lines = floor(palette, { reach: 9 });
  const meshes = [];
  const markers = [];
  const anchors = [];
  const seated = new Set();
  const rim = (alpha) => palette('rim', alpha);
  // The slab: a dark glass disc with a thickness, its two edges drawn as hairlines.
  meshes.push({ triangles: ring([0, 0, 0], 0, DISC, TOP, 96), c: palette('disc', 0.66) });
  meshes.push({ triangles: wall([0, 0, 0], DISC, 0, TOP, 96), c: palette('disc-high', 0.9) });
  meshes.push({ triangles: [...ring([0, 0, 0], 0, PLATE, TOP + 0.03, 64), ...wall([0, 0, 0], PLATE, TOP, TOP + 0.03, 64)], c: palette('disc-high', 0.92) });
  lines.push({ points: arcOf(DISC, 0, Math.PI * 2, TOP, 120), c: rim(0.75), w: 1, dash: 0 });
  lines.push({ points: arcOf(DISC, 0, Math.PI * 2, 0.001, 120), c: rim(0.22), w: 1, dash: 0 });
  lines.push({ points: arcOf(SEATS[0] - 0.12, 0, Math.PI * 2, TOP + 0.005, 96), c: rim(0.3), w: 1, dash: 0 });
  lines.push({ points: arcOf(PLATE, 0, Math.PI * 2, TOP + 0.031, 72), c: rim(0.6), w: 1, dash: 0 });
  // The centre: a thin ellipse with a tick for every task of the demand, lit when verified.
  const focus = model.demands.find((demand) => demand.id === model.scope);
  const dial = focus?.dial;
  lines.push({ points: arcOf(0.6, 0, Math.PI * 2, TOP + 0.032, 72), c: rim(0.55), w: 1, dash: 0 });
  if (dial?.tasks) {
    const count = Math.min(dial.tasks, 120);
    for (let index = 0; index < count; index += 1) {
      const angle = -Math.PI / 2 + (index / count) * Math.PI * 2;
      const tone = index < dial.verified ? palette('core', 0.95) : index < dial.verified + dial.held ? palette(dial.heldTone ?? 'hold', 0.95) : rim(0.4);
      lines.push({ points: [onRing(0.64, angle, TOP + 0.032), onRing(0.72, angle, TOP + 0.032)], c: tone, w: 1, dash: 0 });
    }
    if (dial.verified) lines.push({ points: arcOf(0.56, -Math.PI / 2, -Math.PI / 2 + (dial.verified / count) * Math.PI * 2, TOP + 0.032, 48), c: palette('core', 0.9), w: 1.5, dash: 0 });
  }
  segments.forEach((segment, index) => {
    const records = segment.view.records;
    for (const { record, seat } of segment.placed) {
      seated.add(record.key);
      particles.push({ key: record.key, p: onRing(seat.radius, seat.angle, TOP + 0.02), c: recordColour(record, palette, held), s: (record.kind === 'task' ? 5.6 : 4.2) * (record.held ? 1.25 : 1), group: index, order: seat.row / 10 });
    }
    const heldCount = records.filter((record) => record.held).length;
    // On the inner edge of the stand, the held share of the area as a lit arc.
    if (heldCount) {
      const tone = records.some((record) => record.held && record.tone === 'negative') ? 'negative' : 'hold';
      const span = segment.to - segment.from;
      lines.push({ points: arcOf(SEATS[0] - 0.07, segment.from, segment.from + span * (heldCount / records.length), TOP + 0.003, 16), c: palette(tone, 0.95), w: 1.5, dash: 0 });
    }
    const failed = records.filter((record) => record.tone === 'negative').length;
    const waiting = records.filter((record) => record.tone === 'attention').length;
    const facts = [['Records', String(records.length)], heldCount ? ['Held', String(heldCount), 'hold'] : null, failed ? ['Failed', String(failed), 'negative'] : null, waiting ? ['Waiting', String(waiting), 'attention'] : null].filter(Boolean);
    const middle = (segment.from + segment.to) / 2;
    anchors.push({
      key: `segment:${segment.view.id}`, kind: 'segment', p: onRing((SEATS[0] + SEATS[1]) / 2, middle, TOP), focusable: true, title: segment.view.title,
      segment: index, from: segment.from, to: segment.to, sector: sectors[segment.sector].label,
      card: { kicker: sectors[segment.sector].label, title: segment.view.title, facts, hint: 'Enter or click opens' },
      action: { type: 'open', view: segment.view.id, demand: model.scope },
      describe: `${segment.view.title}, ${sectors[segment.sector].label.toLowerCase()}: ${facts.map(([term, value]) => `${value} ${term.toLowerCase()}`).join(', ')}. Enter opens it.`,
    });
  });
  // Between sectors: the stand is cut, a radial line runs along the cut and a diamond marks its inner end.
  sectors.forEach((sector) => {
    const steps = Math.max(6, Math.round((sector.to - sector.from) * 18));
    meshes.push({ triangles: ring([0, 0, 0], SEATS[0] - 0.12, SEATS[1] + 0.1, TOP + 0.004, steps, sector.from, sector.to), c: palette('disc-high', 0.45) });
    lines.push({ points: arcOf(SEATS[1] + 0.1, sector.from, sector.to, TOP + 0.005, steps), c: rim(0.5), w: 1, dash: 0 });
    // The rows of the stand, as faint terraces: structure of the arena, the same for every demand.
    for (let radius = SEATS[1] - 0.2; radius > SEATS[0]; radius -= 0.24) lines.push({ points: arcOf(radius, sector.from, sector.to, TOP + 0.005, steps), c: palette('grid', 0.08), w: 1, dash: 0 });
    const at = sector.from - 0.045;
    lines.push({ points: [onRing(SEATS[0] - 0.06, at, TOP + 0.002), onRing(SEATS[1] + 0.1, at, TOP + 0.002)], c: palette('grid', 0.3), w: 1, dash: 0 });
    markers.push({ p: onRing(SEATS[0] - 0.12, at, TOP + 0.01), c: rim(0.9), size: 8, shape: 'diamond', group: -2 });
  });
  // Cards for the sectors that matter most, small names for the rest.
  const ranked = [...sectors].sort((left, right) => (SEVERITY[right.severity] ?? 0) - (SEVERITY[left.severity] ?? 0) || right.records.length - left.records.length);
  ranked.forEach((sector, order) => {
    const middle = (sector.from + sector.to) / 2;
    const range = segments.map((segment, index) => (segment.sector === sectors.indexOf(sector) ? index : -1)).filter((index) => index >= 0);
    if (order < 2) {
      const biggest = [...sector.views].sort((left, right) => right.records.length - left.records.length)[0];
      anchors.push({
        key: `sector:${sector.id}`, kind: 'sector', place: 'outside', p: onRing(DISC, middle, TOP),
        card: sectorCard(sector), label: { text: sector.label }, range: [Math.min(...range), Math.max(...range)], action: { type: 'open', view: biggest.id, demand: model.scope },
      });
      return;
    }
    anchors.push({ key: `sector:${sector.id}`, kind: 'lobe', place: 'outside', p: onRing(DISC, middle, TOP), label: { text: sector.label } });
  });
  // The wall: one bar for every step of the window, as tall as the timed records in it.
  const buckets = model.ring?.buckets ?? [];
  const most = Math.max(1, ...buckets.map((bucket) => bucket.count));
  const every = model.ring?.every ?? 4;
  buckets.forEach((bucket, step) => {
    const angle = -Math.PI / 2 + ((step + 0.5) / buckets.length) * Math.PI * 2;
    // Empty steps keep a short ruler mark of one height, so the scale reads and no bar is invented.
    const tall = bucket.count ? 0.1 + 0.5 * Math.sqrt(bucket.count / most) : step % every === 0 ? 0.07 : 0.035;
    const c = bucket.count ? palette(bucket.tone === 'negative' ? 'negative' : bucket.tone === 'hold' ? 'hold' : 'signal', 0.9) : palette('grid', step % every === 0 ? 0.45 : 0.26);
    lines.push({ points: [onRing(WALL, angle, TOP), onRing(WALL, angle, TOP + tall)], c, w: bucket.count ? 1.4 : 1, dash: 0 });
  });
  // The sector with a problem: a block of modules on the terrace, one for each held record in it.
  const worst = ranked.find((sector) => sector.severity);
  if (worst) {
    const heldRecords = worst.records.filter((record) => record.held);
    const tone = worst.severity === 'negative' ? 'negative' : worst.severity === 'hold' ? 'hold' : 'attention';
    const levels = Math.min(4, Math.max(1, Math.ceil(Math.sqrt(heldRecords.length / 2))));
    const columns = Math.ceil(heldRecords.length / levels);
    const middle = (worst.from + worst.to) / 2;
    const pitch = 0.11 / TERRACE;
    heldRecords.forEach((record, index) => {
      const column = Math.floor(index / levels);
      const level = index % levels;
      const angle = middle + (column - (columns - 1) / 2) * pitch;
      const base = onRing(TERRACE, angle, TOP + level * 0.085);
      meshes.push({ triangles: box(base, [0.095, 0.075, 0.15], angle + Math.PI / 2), c: palette(tone, 0.42) });
      const corner = (along, across) => add(base, [Math.cos(angle) * across - Math.sin(angle) * along, 0.075, Math.sin(angle) * across + Math.cos(angle) * along]);
      lines.push({ points: [corner(-0.0475, -0.075), corner(0.0475, -0.075), corner(0.0475, 0.075), corner(-0.0475, 0.075), corner(-0.0475, -0.075)], c: palette(tone, 0.95), w: 1, dash: 0 });
    });
  }
  // Sources: a post rises where one blocks or waits, as tall as what it holds; the others sit on the terrace.
  const used = new Map();
  model.sources.forEach((source) => {
    const sectorIndex = sectors.findIndex((sector) => sector.id === SOURCE_SECTOR[source.id]);
    const sector = sectors[sectorIndex];
    const turn = used.get(sectorIndex) ?? 0;
    used.set(sectorIndex, turn + 1);
    const angle = sector ? (sector.from + sector.to) / 2 + (turn - 0.5) * 0.3 : -Math.PI / 2 + (model.sources.indexOf(source) / model.sources.length) * Math.PI * 2;
    const raised = source.state === 'blocking' || source.state === 'waiting' || source.state === 'failed';
    if (raised) {
      const holds = model.records.filter((record) => record.source === source.id && record.held && (record.demand === model.scope || !record.demand)).length;
      const base = onRing(SEATS[1] + 0.02, angle, TOP);
      const top = add(base, [0, 0.55 + 0.16 * Math.sqrt(holds), 0]);
      lines.push({ points: [base, top], c: sourceColour(source, palette, source.state, 0.9), w: 1, dash: 0 });
      markers.push({ p: top, c: sourceColour(source, palette, source.state, 1), size: 9, shape: 'diamond-solid', group: -2 });
      markers.push({ p: base, c: sourceColour(source, palette, source.state, 0.9), size: 4, shape: 'dot', group: -2 });
      anchors.push(sourceAnchor(source, top, { place: 'outside' }));
      return;
    }
    const at = onRing(TERRACE, angle, TOP + 0.01);
    markers.push({ p: at, c: sourceColour(source, palette, source.state, 0.9), size: 8, shape: 'diamond', group: -2 });
    anchors.push(sourceAnchor(source, at, { place: 'beside', label: null, pickable: true }));
  });
  for (const record of model.records) if (!seated.has(record.key)) particles.push(hiddenParticle(record));
  anchors.push({ key: 'centre', kind: 'centre', p: [0, TOP + 0.04, 0], label: model.ring ?? { figure: '', caption: '' } });
  const timed = buckets.reduce((sum, bucket) => sum + bucket.count, 0);
  return {
    particles, lines, meshes, orbs: [], markers, anchors, segments, sectors,
    disc: { radius: DISC, y: TOP, wall: 0.62, plate: PLATE },
    camera: { yaw: 0.1, pitch: 0.6, distance: 11.6, target: [0, 0.15, 0.1], fov: 0.72, narrow: 620 },
    pick: (scene, x, y) => {
      const point = scene.onPlane(x, y, TOP);
      if (!point) return null;
      const radius = Math.hypot(point[0], point[2]);
      if (radius < SEATS[0] - 0.1 || radius > SEATS[1] + 0.15) return null;
      const angle = Math.atan2(point[2], point[0]);
      const hit = segments.findIndex((segment) => [angle, angle + Math.PI * 2, angle - Math.PI * 2].some((value) => value >= segment.from && value <= segment.to));
      return hit >= 0 ? `segment:${segments[hit].view.id}` : null;
    },
    words: [
      ...segments.map((segment) => ({ text: `${sectors[segment.sector].label}, ${segment.view.title}`, count: `${segment.view.records.length} records`, view: segment.view.id, demand: model.scope })),
      ...model.sources.map((source) => ({ text: `Source ${source.label}`, count: [source.tag, source.caption].filter(Boolean).join(', '), view: source.view })),
    ],
    meta: [
      `${sectors.length} of ${SECTORS.length} sectors · ${segments.length} areas`,
      `${segments.reduce((sum, segment) => sum + segment.view.records.length, 0)} records · ${timed} timed${model.ring?.window ? ` in ${model.ring.window.toLowerCase()}` : ''}`,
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
      const surface = [ring * Math.cos(theta), cosine, ring * Math.sin(theta)];
      const fold = Math.sin(11 * theta + 4 * Math.sin(9 * cosine)) * Math.sin(27 * cosine + 2.5 * Math.cos(4 * theta));
      const swell = 1 + 0.045 * fold;
      if (!keep(surface, random)) continue;
      points.push([centre[0] + axes[0] * surface[0] * swell, centre[1] + axes[1] * surface[1] * swell * (surface[1] < -0.2 ? 0.8 : 1), centre[2] + axes[2] * surface[2] * swell, 0.5 + 0.5 * fold]);
    }
  };
  for (const side of [-1, 1]) {
    ellipsoid([0.34 * side, 0.04, 0], [0.6, 0.6, 0.98], 900, (surface, draw) => !(surface[0] * side < -0.55 && draw() < 0.8));
    ellipsoid([0.52 * side, -0.3, 0.12], [0.3, 0.2, 0.52], 170, (surface) => surface[0] * side > -0.1);
  }
  const before = points.length;
  ellipsoid([0, -0.5, -0.66], [0.58, 0.26, 0.32], 340, () => true);
  for (let index = before; index < points.length; index += 1) points[index][3] = 0.5 + 0.5 * Math.sin(points[index][1] * 46);
  for (let index = 0; index < 160; index += 1) {
    const reach = random();
    const angle = random() * Math.PI * 2;
    points.push([Math.cos(angle) * 0.12, -0.42 - reach * 0.74, -0.3 - reach * 0.12 + Math.sin(angle) * 0.12, 0.4 + 0.3 * random()]);
  }
  return points;
}

const ANATOMY = anatomy();

function brain(model, { palette, held }) {
  const particles = [];
  const lines = floor(palette);
  const orbs = [];
  const anchors = [];
  const group = new Map(BRAIN_ORDER.map((view, index) => [view, index]));
  ANATOMY.forEach(([x, y, z, light], index) => {
    particles.push({ key: `~brain:${index}`, p: [x * BRAIN_SCALE, y * BRAIN_SCALE + BRAIN_LIFT, z * BRAIN_SCALE], c: palette('core', 0.05 + 0.18 * light), s: 1.5, group: -1, order: 0.3 + 0.4 * ((y + 1) / 2) });
  });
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
  let active = 0;
  for (const view of model.views) {
    if (!PLACE[view.id]) continue;
    const area = model.areas[view.id] ?? { count: 0 };
    if (area.count) active += 1;
    const tone = area.tone === 'negative' ? 'blocking' : area.tone === 'attention' ? 'attention' : 'signal';
    const size = view.id === 'overview' ? 0.13 : 0.05 + Math.min(0.08, Math.log2(1 + (area.count ?? 0)) * 0.012);
    orbs.push({ key: `orb:${view.id}`, p: brainAt(view.id), r: size, tone: palette(tone, 0.95), group: group.get(view.id), dial: null });
    particles.push({ key: `~node:${view.id}`, p: brainAt(view.id), c: palette(tone, 0.9), s: view.id === 'overview' ? 6 : 3.2, group: group.get(view.id), order: 0.2 });
    const lobe = LOBES.find((item) => item.views.includes(view.id));
    const facts = area.facts ?? [];
    anchors.push({
      key: `view:${view.id}`, kind: 'view', p: brainAt(view.id), focusable: true, title: view.title, group: group.get(view.id), centre: brainAt(view.id), radius: size,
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
  let wired = 0;
  let blocking = 0;
  for (const axon of model.axons) {
    if (!PLACE[axon.from] || !PLACE[axon.to]) continue;
    const a = brainAt(axon.from);
    const b = brainAt(axon.to);
    const points = curve(a, lerp(a, middle, 0.5), lerp(b, middle, 0.5), b, 24);
    if (axon.weight) wired += 1;
    if (axon.state === 'blocking') blocking += 1;
    const pulse = axon.weight || axon.state === 'blocking' ? { ...pulseFor(`axon:${axon.from}>${axon.to}`, axon.state), every: 4200 + seeded(`axon:${axon.from}`)() * 3200, reverse: false } : null;
    lines.push({ ...lineFor(points, palette, axon.state ?? 'flows', axon.weight), w: axon.state === 'blocking' ? 1.5 : axon.weight ? 1 : 0.7, axon: `${axon.from}>${axon.to}`, pulse });
    if (axon.cause) {
      anchors.push({ key: `cause:${axon.from}>${axon.to}`, kind: 'cause', p: points[12], centre: points[12], radius: 0.04, place: 'orbit', reach: [70, 150, 230], focusable: true, title: axon.cause.title, card: axon.cause, action: { type: 'open', view: axon.to }, describe: `${axon.cause.title}. ${axon.cause.facts.map(([term, value]) => `${term} ${value}`).join(', ')}` });
    }
  }
  return {
    particles, lines, meshes: [], orbs, markers: [], anchors,
    camera: { yaw: 0.62, pitch: 0.3, distance: 7.6, target: [0, BRAIN_LIFT, 0], fov: 0.72 },
    axonPath: (from, to) => (PLACE[from] && PLACE[to] ? curve(brainAt(from), lerp(brainAt(from), middle, 0.5), lerp(brainAt(to), middle, 0.5), brainAt(to), 24) : null),
    words: LOBES.flatMap((lobe) => lobe.views.map((view) => {
      const area = model.areas[view] ?? {};
      return { group: lobe.label, text: model.views.find((item) => item.id === view)?.title ?? view, view, count: [area.count ? `${area.count} records` : '', area.waits ? `${area.waits} waiting` : ''].filter(Boolean).join(', ') };
    })),
    meta: [`${active} of ${orbs.length} views with records`, [`${wired} axons carry records`, blocking ? `${blocking} blocking` : ''].filter(Boolean).join(' · ')],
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
