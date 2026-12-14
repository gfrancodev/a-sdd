// Every view of the contract, in the order of the navigation.

import * as overview from './overview.js';
import * as projects from './projects.js';
import * as brainstorming from './brainstorming.js';
import * as planning from './planning.js';
import * as specifications from './specifications.js';
import * as tasks from './tasks.js';
import * as decisions from './decisions.js';
import * as evidence from './evidence.js';
import * as traceability from './traceability.js';
import * as costs from './costs.js';
import * as governance from './governance.js';
import * as questionnaires from './questionnaires.js';
import * as gates from './gates.js';
import * as hooks from './hooks.js';
import * as quality from './quality.js';
import * as security from './security.js';
import * as audit from './audit.js';
import * as network from './network.js';
import * as debugging from './debugging.js';
import * as worktrees from './worktrees.js';
import * as branches from './branches.js';
import * as delivery from './delivery.js';
import * as agents from './agents.js';
import * as skills from './skills.js';
import * as environment from './environment.js';
import * as harnesses from './harnesses.js';
import * as glossary from './glossary.js';
import * as documents from './documents.js';

export const GROUPS = [
  { title: 'Project', views: [['overview', 'Overview', overview], ['projects', 'Projects', projects]] },
  {
    title: 'Demand',
    views: [['brainstorming', 'Brainstorming', brainstorming], ['planning', 'Planning', planning], ['specifications', 'Specifications', specifications],
      ['tasks', 'Tasks', tasks], ['decisions', 'Decisions', decisions], ['evidence', 'Evidence', evidence],
      ['traceability', 'Traceability', traceability], ['costs', 'Costs', costs]],
  },
  {
    title: 'Controls',
    views: [['governance', 'Governance', governance], ['questionnaires', 'Questionnaires', questionnaires], ['gates', 'Gates', gates],
      ['hooks', 'Hooks', hooks], ['quality', 'Quality', quality], ['security', 'Security', security], ['audit', 'Audit', audit]],
  },
  { title: 'Diagnostics', views: [['debugging', 'Debugging', debugging], ['network', 'Network', network]] },
  { title: 'Delivery', views: [['delivery', 'Delivery', delivery], ['branches', 'Branches', branches], ['worktrees', 'Worktrees', worktrees]] },
  {
    title: 'Platform',
    views: [['agents', 'Agents', agents], ['skills', 'Skills', skills], ['environment', 'Environment', environment],
      ['harnesses', 'Harnesses', harnesses], ['glossary', 'Glossary', glossary], ['documents', 'Documents', documents]],
  },
];

/** The monogram of each view on the rail: two or three letters, unique, read in monospace. */
export const CODES = {
  overview: 'OV', projects: 'PR', brainstorming: 'BS', planning: 'PL', specifications: 'SP', tasks: 'TK', decisions: 'DC', evidence: 'EV',
  traceability: 'TR', costs: 'CO', governance: 'GV', questionnaires: 'QN', gates: 'GT', hooks: 'HK', quality: 'QA', security: 'SC', audit: 'AU',
  debugging: 'DB', network: 'NW', delivery: 'DL', branches: 'BR', worktrees: 'WT', agents: 'AG', skills: 'SK', environment: 'EN',
  harnesses: 'HN', glossary: 'GL', documents: 'DO',
};

export const VIEWS = new Map(GROUPS.flatMap((group) => group.views.map(([id, title, module]) => [id, { id, title, module, group: group.title }])));
