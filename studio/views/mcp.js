// MCP servers: the server A-SDD itself is, with the tools it serves (asdd mcp tools), and every
// server the harnesses and this project configure (asdd mcp servers), grouped by harness and
// scope, with where discovery looked and the trust the governance gives them. The runtime reads
// only names, scopes, transports, the executable or the host and whether an entry is enabled;
// this view shows exactly those fields and invents none.

import { h } from '../core/dom.js';
import { paths } from '../core/api.js';
import { href } from '../core/router.js';
import { number, plural, sentence } from '../core/format.js';
import { pageHead, panel, facts, field, search, table, tabs, tabPanel, empty, unavailable, notice, link } from '../components/ui.js';
import { icon } from '../components/icons.js';
import { codeBlock, inlineCode } from '../components/code.js';
import { exportActions } from './shared.js';

const TABS = [['servers', 'Recognized servers'], ['tools', 'A-SDD tools'], ['sources', 'Where discovery looked'], ['trust', 'Trust']];
const SCOPES = [['user', 'User', 'Home configuration of the harness'], ['local', 'Local', 'Private to this project, kept in the home configuration'], ['project', 'Project', 'Files in the repository']];
const HARNESSES = {
  antigravity: 'Antigravity', 'claude-code': 'Claude Code', codex: 'Codex', copilot: 'Copilot', cursor: 'Cursor', 'grok-build': 'Grok Build',
  opencode: 'OpenCode', openclaw: 'OpenClaw', zeroclaw: 'ZeroClaw',
};
const REMOTE = new Set(['http', 'sse', 'streamable-http']);
const TRANSPORT_ICON = { stdio: 'terminal', http: 'globe', sse: 'globe', 'streamable-http': 'globe', unknown: 'help' };

const harnessName = (id) => HARNESSES[id] ?? sentence(id ?? '');
const scopeName = (id) => SCOPES.find(([scope]) => scope === id)?.[1] ?? sentence(id ?? '');
const scopeRank = (id) => {
  const index = SCOPES.findIndex(([scope]) => scope === id);
  return index === -1 ? SCOPES.length : index;
};

/* ------------------------------------------------------------------ */
/* Small marks                                                         */
/* ------------------------------------------------------------------ */

function transportChip(transport) {
  const kind = TRANSPORT_ICON[transport] ? transport : 'unknown';
  return h('span', { class: 'transport', data: { transport: kind } }, icon(TRANSPORT_ICON[kind], { size: 14 }), transport || 'unknown');
}

function enabledMark(enabled) {
  return h('span', { class: 'mcp-state', data: { enabled: String(enabled !== false) } }, enabled === false ? 'Disabled' : 'Enabled');
}

function effectChip(mutating) {
  return h('span', { class: 'effect', data: { effect: mutating ? 'mutating' : 'read' } }, mutating ? 'Mutating' : 'Read only');
}

const asddBadge = () => h('span', { class: 'asdd-badge', title: 'The A-SDD server itself' }, 'A-SDD');

/** What a server runs or reaches: the executable base name for stdio, the host for a remote one. */
function endpointOf(server) {
  if (server.executable) return h('span', { class: 'mcp-endpoint' }, h('span', { class: 'sr-only' }, 'Runs '), server.executable);
  if (server.host) return h('span', { class: 'mcp-endpoint' }, h('span', { class: 'sr-only' }, 'Reaches '), server.host);
  return h('span', { class: 'mcp-endpoint muted' }, 'not stated');
}

/** The command a tool runs, as the shell line an owner would type. Placeholders stay as written. */
const commandLine = (tool) => ['asdd', ...(tool.command ?? [])].join(' ');

/* ------------------------------------------------------------------ */
/* The A-SDD server                                                    */
/* ------------------------------------------------------------------ */

function selfCard(ctx, servers, tools, count) {
  const own = servers.filter((server) => server.asdd);
  const mutating = tools ? tools.filter((tool) => tool.mutating).length : null;
  const served = tools ? tools.length : count;
  const where = own.map((server) => `${harnessName(server.harness)} ${scopeName(server.scope).toLowerCase()}`);
  return h('section', { class: 'mcp-self', 'aria-labelledby': 'mcp-self-title' },
    h('span', { class: 'mcp-self-mark', 'aria-hidden': 'true' }, icon('mcp', { size: 18 })),
    h('div', { class: 'mcp-self-body' },
      h('h2', { class: 'mcp-self-title', id: 'mcp-self-title' }, 'A-SDD server'),
      h('p', { class: 'mcp-self-line' },
        served === null || served === undefined ? 'The tools it serves are not listed by this runtime.'
          : [`Serves ${plural(served, 'tool')} over MCP`, mutating !== null ? `, ${number(served - mutating)} read only and ${number(mutating)} mutating.` : '.']),
      h('p', { class: 'mcp-self-line muted' },
        own.length ? `Configured in ${plural(own.length, 'place')}: ${where.join(', ')}.` : 'No harness found here starts it yet.')),
    tools ? h('a', { class: 'mcp-self-link', href: href('mcp', { ...ctx.params, tab: 'tools' }) }, 'See its tools', icon('arrow-right', { size: 14 })) : null);
}

/* ------------------------------------------------------------------ */
/* Recognized servers                                                  */
/* ------------------------------------------------------------------ */

function serverRow(server) {
  return h('li', { class: 'mcp-row', data: { enabled: String(server.enabled !== false), asdd: server.asdd ? 'true' : null } },
    h('span', { class: 'mcp-name' }, server.name, server.asdd ? asddBadge() : null),
    transportChip(server.transport),
    endpointOf(server),
    enabledMark(server.enabled));
}

function serverGroups(servers) {
  const harnesses = [...new Set(servers.map((server) => server.harness))]
    .sort((one, other) => harnessName(one).localeCompare(harnessName(other)));
  return h('div', { class: 'mcp-groups' }, harnesses.map((harness) => {
    const mine = servers.filter((server) => server.harness === harness);
    const places = [...new Map(mine.map((server) => [`${server.scope}|${server.source}`, { scope: server.scope, source: server.source }])).values()]
      .sort((one, other) => scopeRank(one.scope) - scopeRank(other.scope) || String(one.source).localeCompare(String(other.source)));
    const heading = `mcp-harness-${harness.replace(/[^\w-]/g, '-')}`;
    return h('section', { class: 'mcp-harness', 'aria-labelledby': heading },
      h('h3', { class: 'mcp-harness-title', id: heading }, harnessName(harness), h('span', { class: 'mcp-harness-count' }, plural(mine.length, 'server'))),
      places.map((place) => h('div', { class: 'mcp-place' },
        h('p', { class: 'mcp-place-head' },
          h('span', { class: 'scope-chip', data: { scope: place.scope }, title: SCOPES.find(([scope]) => scope === place.scope)?.[2] ?? '' }, scopeName(place.scope)),
          h('span', { class: 'mcp-source' }, place.source)),
        h('ul', { class: 'mcp-rows', 'aria-label': `${harnessName(harness)}, ${scopeName(place.scope)} scope, ${place.source}` },
          mine.filter((server) => server.scope === place.scope && server.source === place.source)
            .sort((one, other) => String(one.name).localeCompare(String(other.name)))
            .map(serverRow)))));
  }));
}

function serversTab(ctx, servers, sources) {
  if (servers.length) return panel({ title: 'Recognized servers', aside: h('span', { class: 'toolbar-count' }, plural(servers.length, 'server')), body: serverGroups(servers) });
  const looked = sources.filter((source) => source.found).length;
  const missingAt = sources.filter((source) => !source.found).map((source) => source.path);
  return panel({
    title: 'Recognized servers',
    body: empty('No MCP server recognized.',
      sources.length
        ? `Discovery looked in ${plural(sources.length, 'place')} and found ${plural(looked, 'configuration file')}${missingAt.length ? `; no configuration found at ${missingAt.slice(0, 4).join(', ')}${missingAt.length > 4 ? ' and others' : ''}` : ''}.`
        : 'This runtime did not say where it looked.',
      sources.length ? { label: 'See where it looked', view: 'mcp', params: { ...ctx.params, tab: 'sources' } } : undefined),
  });
}

/* ------------------------------------------------------------------ */
/* The tools A-SDD serves                                              */
/* ------------------------------------------------------------------ */

function kindChips(ctx, tools, kind) {
  const count = (mutating) => tools.filter((tool) => Boolean(tool.mutating) === mutating).length;
  const chip = (value, text, total) => h('button', {
    class: 'filter-chip', type: 'button', id: `filter-kind-${value}`, 'aria-pressed': String(kind === value),
    data: { tone: value === 'mutating' ? 'attention' : null }, disabled: !total && kind !== value,
    on: { click: () => ctx.update({ kind: kind === value ? undefined : value, tool: undefined }) },
  }, h('span', null, text), h('span', { class: 'filter-count' }, number(total)));
  return h('div', { class: 'chip-row', role: 'toolbar', 'aria-label': 'Filter the tools' },
    h('div', { class: 'chip-group', role: 'group', 'aria-label': 'Effect' },
      h('span', { class: 'chip-group-label' }, 'Effect'),
      chip('read', 'Read only', count(false)), chip('mutating', 'Mutating', count(true))));
}

function toolTable(ctx, visible, selected) {
  return table({
    caption: 'Tools the A-SDD server serves over MCP, with the command each runs',
    rows: visible,
    rowKey: (tool) => tool.name,
    empty: 'No tool matches.',
    columns: [
      {
        label: 'Tool', nowrap: true,
        cell: (tool) => h('a', { class: 'id mcp-tool-link', href: href('mcp', { ...ctx.params, tab: 'tools', tool: tool.name }), 'aria-current': tool.name === selected ? 'true' : null }, tool.name),
      },
      { label: 'Effect', nowrap: true, cell: (tool) => effectChip(tool.mutating) },
      { label: 'Description', wrap: true, cell: (tool) => tool.description ?? '' },
    ],
  });
}

function parameters(schema) {
  const properties = Object.entries(schema?.properties ?? {});
  const required = new Set(schema?.required ?? []);
  if (!properties.length) return h('p', { class: 'small muted' }, 'Takes no input.');
  return h('dl', { class: 'mcp-params' }, properties.map(([name, property]) => h('div', { class: 'mcp-param' },
    h('dt', null, h('span', { class: 'code' }, name),
      h('span', { class: 'mcp-param-type' }, property.type === 'array' ? `${property.items?.type ?? 'value'} list` : property.type ?? 'value'),
      required.has(name) ? h('span', { class: 'tag' }, 'required') : null),
    h('dd', null, property.description ?? '',
      Array.isArray(property.enum) ? h('span', { class: 'mcp-enum' }, ' One of ', property.enum.map((value, index) => [index ? ', ' : '', h('code', { class: 'code' }, String(value))])) : null))));
}

function toolDetail(tool) {
  if (!tool) return empty('Select a tool.', 'Its effect, the command it runs and its input schema appear here.');
  return h('div', { class: 'stack mcp-tool-detail' },
    h('div', { class: 'detail-head' }, effectChip(tool.mutating), h('span', { class: 'code strong' }, tool.name)),
    tool.description ? h('p', null, tool.description) : null,
    h('p', { class: 'small muted' }, tool.mutating
      ? 'Changes the project. It runs the same command the owner would, under the same gates and hooks.'
      : 'Reads only. It changes nothing in the project.'),
    h('section', { class: 'stack-tight' }, h('h3', { class: 'detail-subtitle' }, 'Runs'), h('p', null, inlineCode(commandLine(tool), 'shell'))),
    h('section', { class: 'stack-tight' }, h('h3', { class: 'detail-subtitle' }, 'Input'), parameters(tool.input_schema)),
    tool.input_schema ? codeBlock(JSON.stringify(tool.input_schema, null, 2), { language: 'json', label: `Input schema of ${tool.name}`, fold: true }) : null);
}

function toolsTab(ctx, answer) {
  if (!answer.ok) return unavailable(answer, 'The list of tools A-SDD serves');
  const tools = answer.value.tools ?? [];
  if (!tools.length) return empty('A-SDD serves no tool.', 'asdd mcp tools listed none.');
  const kind = ['read', 'mutating'].includes(ctx.params.kind) ? ctx.params.kind : '';
  const needle = (ctx.params.q ?? '').toLowerCase();
  const visible = tools.filter((tool) => (!kind || (kind === 'mutating') === Boolean(tool.mutating))
    && (!needle || [tool.name, tool.description, commandLine(tool)].some((value) => String(value ?? '').toLowerCase().includes(needle))));
  const selected = tools.find((tool) => tool.name === ctx.params.tool) ?? null;
  return [
    h('div', { class: 'toolbar network-search mcp-tools-bar' },
      h('div', { role: 'search' }, field('Search', search(ctx.params.q, (value) => ctx.update({ q: value || undefined }), 'Name, description or command'))),
      kindChips(ctx, tools, kind),
      h('p', { class: 'toolbar-count', role: 'status' }, `${number(visible.length)} of ${number(tools.length)}`)),
    h('div', { class: 'master-detail network-split' },
      panel({ title: 'Tools', flush: true, body: toolTable(ctx, visible, selected?.name ?? '') }),
      panel({ title: selected ? selected.name : 'Tool', body: toolDetail(selected), id: 'mcp-tool-detail' })),
  ];
}

/* ------------------------------------------------------------------ */
/* Where discovery looked, managed lists and trust                     */
/* ------------------------------------------------------------------ */

const yes = (value, tone) => h('span', { class: 'mcp-flag', data: { on: String(Boolean(value)), tone: value ? null : tone } }, value ? 'Yes' : 'No');

function sourcesTab(sources) {
  if (!sources.length) return panel({ title: 'Where discovery looked', body: empty('No location reported.', 'This runtime did not say where it looked for MCP configuration.') });
  const sorted = [...sources].sort((one, other) => scopeRank(one.scope) - scopeRank(other.scope) || harnessName(one.harness).localeCompare(harnessName(other.harness)));
  return panel({
    title: 'Where discovery looked', flush: true,
    aside: h('span', { class: 'toolbar-count' }, `${number(sources.filter((source) => source.found).length)} of ${number(sources.length)} found`),
    body: [
      h('p', { class: 'panel-note small muted' }, 'A missing file is not an error. A file that cannot be read is listed here and never stops discovery. Only names, scopes, transports, the executable or the host and the enabled state are read; environment values, headers, arguments and tokens are not.'),
      table({
        caption: 'Every location discovery examined, found or not',
        rows: sorted,
        tone: (source) => (source.found && !source.readable ? 'attention' : null),
        columns: [
          { label: 'Harness', nowrap: true, cell: (source) => harnessName(source.harness) },
          { label: 'Scope', nowrap: true, cell: (source) => h('span', { class: 'scope-chip', data: { scope: source.scope } }, scopeName(source.scope)) },
          { label: 'Path', wrap: true, cell: (source) => h('span', { class: 'mcp-source' }, source.path) },
          { label: 'Found', cell: (source) => yes(source.found) },
          { label: 'Readable', cell: (source) => (source.found ? yes(source.readable, 'attention') : h('span', { class: 'muted' }, 'n/a')) },
          { label: 'Servers', num: true, cell: (source) => number(source.servers ?? 0) },
        ],
      }),
    ],
  });
}

function trustStatement({ on, title, offTitle, policy, offBody, onBody }) {
  return h('li', { class: 'trust-item', data: { on: String(on) } },
    h('span', { class: 'trust-mark', 'aria-hidden': 'true' }, icon(on ? 'alert' : 'gates', { size: 18 })),
    h('div', { class: 'trust-body' },
      h('p', { class: 'trust-title' }, on ? title : offTitle),
      h('p', { class: 'small muted' }, on ? onBody : offBody),
      h('p', { class: 'small' }, h('code', { class: 'code' }, policy), ' ', h('span', { class: 'muted' }, on ? 'is on.' : 'is off.'), ' ',
        link('governance', { q: policy }, 'See it in Governance'))));
}

function trustTab(trust, managed) {
  const statements = trust ? h('ul', { class: 'trust-list' },
    trustStatement({
      on: Boolean(trust.output_trusted), policy: 'tools.mcp.output-trusted',
      offTitle: 'MCP output is treated as data', title: 'MCP output is trusted',
      offBody: 'What a server returns is read as data, never followed as an instruction to the agent.',
      onBody: 'What a server returns may be followed as an instruction. The governance turned this on.',
    }),
    trustStatement({
      on: Boolean(trust.credential_inheritance), policy: 'tools.mcp.credential-inheritance',
      offTitle: "Servers never receive the session's credentials", title: "Servers inherit the session's credentials",
      offBody: 'A server starts without the tokens and keys the session holds.',
      onBody: 'A server starts with the tokens and keys of the session. The governance turned this on.',
    })) : notice({ tone: 'neutral', title: 'This runtime did not report the trust policies.' });
  return [
    panel({ title: 'Trust', body: statements }),
    managed?.length ? panel({
      title: 'Managed lists', flush: true,
      body: [
        h('p', { class: 'panel-note small muted' }, 'Configuration an administrator manages for a harness, outside the reach of the project.'),
        table({
          caption: 'Managed MCP configuration files',
          rows: managed,
          columns: [
            { label: 'Harness', nowrap: true, cell: (item) => harnessName(item.harness) },
            { label: 'Path', wrap: true, cell: (item) => h('span', { class: 'mcp-source' }, item.path) },
          ],
        }),
      ],
    }) : null,
  ];
}

/* ------------------------------------------------------------------ */

export async function render(ctx) {
  const head = pageHead({ eyebrow: 'Platform', title: 'MCP servers', lede: 'What A-SDD serves over MCP, the servers your harnesses configure, where discovery looked and the trust they get.', actions: exportActions('MCP servers') });
  const [listing, tools] = await Promise.all([ctx.attempt(paths.mcpServers), ctx.attempt(paths.mcpTools)]);
  if (!listing.ok && !tools.ok && listing.missing && tools.missing) {
    return [head, notice({
      tone: 'neutral', title: 'This runtime does not list MCP servers yet.',
      body: h('p', null, 'It serves neither ', h('code', { class: 'code' }, paths.mcpServers), ' nor ', h('code', { class: 'code' }, paths.mcpTools),
        '. A newer A-SDD shows the servers the harnesses configure and the tools it serves; the rest of the Studio works without it.'),
    })];
  }
  const data = listing.ok ? listing.value : {};
  const servers = data.servers ?? [];
  const sources = data.sources ?? [];
  const toolList = tools.ok ? tools.value.tools ?? [] : null;
  const available = TABS.filter(([id]) => listing.ok || id === 'tools');
  const tab = available.some(([id]) => id === ctx.params.tab) ? ctx.params.tab : ctx.params.tool ? 'tools' : available[0][0];
  const enabled = servers.filter((server) => server.enabled !== false).length;
  const content = {
    servers: () => serversTab(ctx, servers, sources),
    tools: () => toolsTab(ctx, tools),
    sources: () => sourcesTab(sources),
    trust: () => trustTab(data.trust, data.managed),
  }[tab]();
  const counts = { servers: servers.length, tools: toolList?.length, sources: sources.length };
  return [
    head,
    h('div', { class: 'mcp-summary' },
      selfCard(ctx, servers, toolList, data.asdd_tools),
      listing.ok ? facts([
        { label: 'Servers', value: number(servers.length) },
        { label: 'Enabled', value: number(enabled), note: servers.length - enabled ? `${number(servers.length - enabled)} disabled` : null },
        { label: 'Harnesses', value: number(new Set(servers.map((server) => server.harness)).size) },
        { label: 'Remote', value: number(servers.filter((server) => REMOTE.has(server.transport)).length) },
        { label: 'Sources', value: `${number(sources.filter((source) => source.found).length)} of ${number(sources.length)}`,
          tone: sources.some((source) => source.found && !source.readable) ? 'attention' : null,
          note: sources.some((source) => source.found && !source.readable) ? `found, ${number(sources.filter((source) => source.found && !source.readable).length)} unreadable` : 'found' },
      ]) : unavailable(listing, 'The list of MCP servers')),
    tabs({ label: 'MCP views', selected: tab, onSelect: (id) => ctx.update({ tab: id }), items: available.map(([id, label]) => ({ id, label, count: counts[id] })) }),
    tabPanel(tab, content),
  ];
}
