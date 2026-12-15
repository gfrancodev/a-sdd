// Every view of the contract, in the order of the navigation: the names of views/registry.js with
// their modules.

import { CATALOG } from './registry.js';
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
import * as mcp from './mcp.js';
import * as environment from './environment.js';
import * as harnesses from './harnesses.js';
import * as glossary from './glossary.js';
import * as documents from './documents.js';

const MODULES = {
  overview, projects, brainstorming, planning, specifications, tasks, decisions, evidence, traceability, costs,
  governance, questionnaires, gates, hooks, quality, security, audit, debugging, network,
  delivery, branches, worktrees, agents, skills, mcp, environment, harnesses, glossary, documents,
};

export const GROUPS = CATALOG.map((group) => ({ title: group.title, views: group.views.map(([id, title]) => [id, title, MODULES[id]]) }));

export const VIEWS = new Map(GROUPS.flatMap((group) => group.views.map(([id, title, module]) => [id, { id, title, module, group: group.title }])));
