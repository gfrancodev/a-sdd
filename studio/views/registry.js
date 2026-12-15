// The names of the views and the areas they belong to, in the order of the navigation. A leaf: it
// imports no view, so a view, the palette or the dock may read it without an import cycle.
// views/index.js joins each name with its module.
//
// An area is one button of the rail and one wheel of the quick switch. Its key follows G on the
// keyboard (G then D opens Demand); its hue is the CSS custom property --area-<id>, used only in
// small places. The areas follow the lobes of the brain picture: what the demand is, what the
// project remembers, what controls it, what diagnoses it, what delivers it and what runs it.

export const AREAS = [
  { id: 'overview', title: 'Overview', key: 'o', views: [['overview', 'Overview'], ['projects', 'Projects']] },
  {
    id: 'demand', title: 'Demand', key: 'd',
    views: [['brainstorming', 'Brainstorming'], ['planning', 'Planning'], ['specifications', 'Specifications'],
      ['tasks', 'Tasks'], ['decisions', 'Decisions'], ['costs', 'Costs']],
  },
  {
    id: 'memory', title: 'Memory', key: 'm',
    views: [['evidence', 'Evidence'], ['traceability', 'Traceability'], ['audit', 'Audit'], ['glossary', 'Glossary'], ['documents', 'Documents']],
  },
  {
    id: 'controls', title: 'Controls', key: 'c',
    views: [['governance', 'Governance'], ['questionnaires', 'Questionnaires'], ['gates', 'Gates'],
      ['hooks', 'Hooks'], ['quality', 'Quality'], ['security', 'Security']],
  },
  { id: 'diagnostics', title: 'Diagnostics', key: 'i', views: [['debugging', 'Debugging'], ['network', 'Network']] },
  { id: 'delivery', title: 'Delivery', key: 'l', views: [['delivery', 'Delivery'], ['branches', 'Branches'], ['worktrees', 'Worktrees']] },
  {
    id: 'platform', title: 'Platform', key: 'p',
    views: [['agents', 'Agents'], ['skills', 'Skills'], ['mcp', 'MCP servers'], ['environment', 'Environment'], ['harnesses', 'Harnesses']],
  },
];

/** The areas as groups of [id, title] pairs, for the shell and the palette. */
export const CATALOG = AREAS.map((area) => ({ title: area.title, views: area.views }));

/** Every view by id: { id, title, group, area }. */
export const NAMES = new Map(AREAS.flatMap((area) => area.views.map(([id, title]) => [id, { id, title, group: area.title, area: area.id }])));

/** The ids in the order of the navigation. */
export const ORDER = AREAS.flatMap((area) => area.views.map(([id]) => id));

/** The area a view belongs to. */
export function areaOf(view) {
  return AREAS.find((area) => area.views.some(([id]) => id === view)) ?? AREAS[0];
}
