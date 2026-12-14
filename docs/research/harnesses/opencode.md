# OpenCode fact sheet for A-SDD packaging

Verified on 2026-12-14 against opencode v2.4.3, Linux x86-64

Research notes: SearXNG and the local Firecrawl instance did not respond during this research, so the official docs were fetched directly from
`opencode.ai/docs` (the `.md` endpoints listed in `https://opencode.ai/docs/llms.txt`). Context7 was not needed.

Source keys used below:

| Key | Source |
|---|---|
| `[D:page]` | `https://opencode.ai/docs/<page>.md` (for example `[D:build/plugins/server]`) |
| `[API]` | `https://opencode.ai/docs/build/api/` (HTML schema reference) |
| `[CLI]` | Output of the local binary (`opencode --help`, `opencode debug paths`, `opencode debug agents`, `opencode plugin list --builtin`) |
| `[FS]` | Names observed on this machine under `~/.config/opencode` and `~/.cache/opencode` |
| `[LP]` | Working V2 plugins found locally in `~/.config/opencode/plugins/` (third-party code, used only as corroboration) |

## 0. Read this first: V2 replaced the V1 plugin model

OpenCode 2 has three intentional breaking changes: a new plugin API, new server API and client contracts, and terminal config moved to one global
`cli.json` `[D:migrate-v1]`. "V1 plugin implementations do not run in V2. Moving a file or renaming its config entry is not enough" `[D:migrate-v1]`.
Everything else under `.opencode/` (agents, commands, skills, config fields) is meant to stay compatible. Table sources: `[D:migrate-v1]`,
`[D:build/plugins/migrate-v1]`, `[D:mcp-servers]`, `[D:agents]`.

| Topic | V1 (do not target) | V2 (target) |
|---|---|---|
| Config key | `plugin` | `plugins` |
| SDK package | `@opencode-ai/plugin` | `@opencode/plugin` |
| Entry | function returning a hooks object | `export default Plugin.define({ id, setup(ctx) })` |
| Hook style | keys such as `"tool.execute.before"` | `ctx.<domain>.hook(name, cb)` and `ctx.<domain>.transform(editor)` |
| Local dir | `.opencode/plugin/` | `.opencode/plugins/` (both are discovered) |
| MCP config | servers directly under `mcp` | `mcp.servers.<name>` |
| Agent fields | `tools`, `permission`, `prompt`, `maxSteps`, `temperature` | `permissions`, `system`, `steps` |

## 1. Plugin manifest or package

There is no separate manifest. A plugin is an npm package (or a local directory) `[D:build/plugins]`:

```json
{ "name": "opencode-asdd-plugin", "version": "1.0.0", "type": "module",
  "exports": { ".": "./src/index.ts", "./tui": "./src/tui.tsx",
               "./gui-experimental": "./dist/gui-experimental.cjs", "./rpc": "./src/rpc.ts" },
  "files": ["src", "dist"],
  "dependencies": { "@opencode/plugin": "latest" } }
```

- Parts: server (`.` or `./server`), TUI (`./tui`), GUI (`./gui-experimental`), RPC (`./rpc`). A-SDD needs only the server part. A package with only a
  TUI part is configured in `cli.json` instead.
- A local directory without `package.json` `name` and `exports` is loaded by root file names: `server` (else `index`), `tui`, `rpc` with `.ts`, `.tsx`
  or `.js`, and `gui-experimental.cjs` `[D:build/plugins]`.
- The plugin `id` comes from `Plugin.define` `[D:build/plugins]`.

Registration in `opencode.json` or `opencode.jsonc` `[D:plugins]`:

```jsonc
{ "$schema": "https://opencode.ai/config.json",
  "plugins": [ "opencode-asdd-plugin@1.2.0", "./plugins/local",
               { "package": "@acme/opencode-plugin", "options": { "strict": true } } ] }
```

- Entries: package name, versioned or scoped package, local directory, `file://` URL, or `{ package, options }`. "Configured local paths must be
  directories. A path to a single file is skipped." Relative paths resolve from the config file that holds the entry `[D:plugins]`.
- Auto-discovery: direct `.ts` and `.js` files and immediate package directories in every `.opencode/plugins/` and in `~/.config/opencode/plugins/`. A
  `plugins/` folder beside a project-root `opencode.json` is not discovered `[D:plugins]`.
- Arrays from all config files are merged, lowest to highest precedence. Disable with `-id`, `*` matches all, `.*` matches an ID prefix `[D:plugins]`.
- Install commands `[D:plugins]` `[CLI]`:

```bash
opencode plugin add opencode-asdd-plugin@1.2.0
opencode plugin add github:acme/opencode-plugin
opencode plugin add 'github:acme/plugins#main::path:packages/opencode-plugin'
opencode plugin list [--builtin]   # also: opencode plugin check
opencode plugin update [<package>] # also: opencode plugin remove <package>
```

  `plugin add` manages global package plugins; tarballs and npm aliases are not accepted; local paths are configured by hand `[D:plugins]`.
- Managed block: policy `{ "action": "plugin.use", "resource": "<package or absolute path>", "effect": "deny" }` prevents loading `[D:policies]`.

## 2. Skills

- Locations `[D:skills]`:

| Scope | Sources |
|---|---|
| Global | `~/.config/opencode/skills` |
| Global compatibility | `~/.claude/skills`, `~/.agents/skills` |
| Project | `.opencode/skills` (searched from the cwd up to the filesystem root) |
| Project compatibility | `.claude/skills`, `.agents/skills` |
| System | `/etc/opencode/skills` and platform equivalents `[D:config]` |
| Extra | `skills` array in config: local directories or HTTP catalogs with `index.json` |

- Forms: `<source>/<id>/SKILL.md` (recommended) or a flat `<source>/<id>.md`. A directory with `SKILL.md` is one skill. Search depth is six
  directories. Hidden entries and `node_modules` are skipped.
- ID is derived from the path, not from `name`. Portable IDs: `^[a-z0-9]+(-[a-z0-9]+)*$`, 1 to 64 characters (not enforced in V2).
- Frontmatter `[D:skills]`:

| Field | Behavior |
|---|---|
| `name` | display name, defaults to the path-derived ID |
| `description` | shown to the model; skills without one are not advertised |
| `metadata.opencode/autoinvoke` | `false` omits the skill from the model list |
| `disable-model-invocation` | `true` has the same effect |
| `license`, `compatibility` | accepted, not interpreted |

- Precedence, low to high: built-in, `.claude/skills`, `.agents/skills`, `~/.config/opencode/skills`, project `.opencode/skills`, explicit `skills`
  config entries.
- Loading: the model calls the `skill` tool with `{ "id": "<id>" }`; the user can type `@skill-id`.
- Hide or scope: permission rules with action `skill` (`deny` hides and rejects, `ask` prompts), placed globally or under `agents.<id>.permissions`;
  managed policy `skill.use` `[D:skills]`.
- From a plugin `[D:build/plugins/server]`:

```ts
import { Skill } from "@opencode/plugin"
await ctx.skill.transform((editor) => {
  editor.add({ id: Skill.ID.make("asdd"), name: Skill.Name.make("A-SDD"), description: "Autonomous spec-driven development workflow",
               path: Skill.Info.fields.path.make("/abs/path/skills/asdd/SKILL.md"), content: "Skill body here." })
})
```

- MCP servers can also serve skills through the `io.modelcontextprotocol/skills` extension; they appear as `<server>:<skill>` `[D:skills]`.

## 3. Custom agents and subagents

- Locations: `~/.config/opencode/agents/<name>.md`, `.opencode/agents/<name>.md` (every `.opencode` from the cwd to the root), system
  `/etc/opencode/agents/`, or `agents.<id>` in config. Nested paths become IDs (`team/reviewer`). V1 folders `agent/`, `mode/`, `modes/` are still
  discovered `[D:agents]` `[D:migrate-v1]`.
- Format: Markdown with YAML frontmatter; the body is the `system` prompt `[D:agents]`:

```md
---
description: Reviews changes for correctness and regressions
mode: subagent
model: anthropic/claude-sonnet-5-5#high
permissions:
  - action: edit
    resource: "*"
    effect: deny
---

Review the current changes. List findings in severity order with file and line references.
```

- Fields `[D:agents]` (confirmed by the `Agent.Info` schema in `[API]`):

| Field | Notes |
|---|---|
| `name` | optional, overrides the path-derived ID |
| `description` | shown to the model that picks a subagent |
| `mode` | `primary` (default for custom agents), `subagent`, `all` |
| `model` | `provider/model#variant`, or `{ providerID, model, variant }` in JSON |
| `system` | JSON only; in Markdown use the body |
| `permissions` | ordered rules `{ action, resource, effect }`, last match wins |
| `steps` | maximum model steps |
| `hidden` | removes from listings and the subagent catalog (visibility, not security) |
| `color` | six-digit hex |
| `disabled` | removes the agent |
| `request` | header and body overlays; stored but not yet sent by the V2 runner |

- Deprecated V1 fields: `temperature`, `top_p`, `prompt`, `permission`, `tools`, `disable`, `maxSteps`. A file using any of `permissions`, `request`,
  `system`, `disabled` is read as V2 and its V1 fields are ignored with a warning `[D:migrate-v1]`.
- Built-ins: `build` (primary), `plan` (primary), `general` (subagent, cannot launch subagents), `explore` (subagent); hidden `compaction`, `title`,
  `summary` `[D:agents]` `[CLI]`.
- Invocation: the primary agent calls the `subagent` tool with the agent ID, a `description` and a `prompt`; the user can ask in natural language.
  Default primary: `default_agent` in config. CLI: `opencode run --agent <id>`. A command file with `agent: <id>` and `subagent: true` runs in a
  background child session `[D:tools]` `[D:commands]` `[CLI]`.
- Launch control: `{ "action": "subagent", "resource": "<agent id>", "effect": "allow" }` in the parent agent `permissions` `[D:agents]`.
- From a plugin: `ctx.agent.transform(editor => editor.update("asdd", agent => { agent.mode = "primary"; agent.system = "..." }))` creates the agent
  when the ID does not exist `[D:build/plugins/server]`.

## 4. Plugin API: hooks, events, blocking, context, tools

### 4.1 Entry signature `[D:build/plugins/server]`

```ts
import { Plugin } from "@opencode/plugin"
export default Plugin.define({
  id: "asdd",
  async setup(ctx) {
    await ctx.storage.set("loaded", true)
    return () => console.log("unloaded")   // optional cleanup
  },
})
```

`ctx` domains: `app`, `location { directory, workspaceID, project { id, directory, canonical } }`, `options`, `storage`, `agent`, `provider`, `model`,
`command`, `integration`, `credentials`, `mcp`, `plugin`, `reference`, `generate`, `permission`, `session`, `skill`, `tool`, `vcs`, `worktree`,
`websearch`, `event`, `shell`, `experimental.push`. Every `hook` and `transform` call returns a registration with `dispose()`. Hooks from several
plugins run in plugin order.

### 4.2 Hooks (full documented list) `[D:build/plugins/server]`

| Registration | Purpose |
|---|---|
| `ctx.tool.hook("execute.before", e)` | inspect or replace `e.input` for `e.tool` before execution |
| `ctx.tool.hook("execute.after", e)` | `e.status` is `completed` (mutable `e.result`) or `error` (`e.error`) |
| `ctx.permission.hook("evaluate", e)` | set `e.effect` to `allow`, `ask` or `deny`, and `e.message` |
| `ctx.shell.hook("create.before", e)` | mutate `command`, `cwd`, `timeout`, `shell`, `env` |
| `ctx.session.hook("prompt", e)` | mutate the incoming user prompt (`e.prompt.text`, `files`, `metadata`, `delivery`) |
| `ctx.session.hook("context", e)` | mutate `e.system`, messages, `e.tools`, `e.options` before each agent-loop model call |
| `ctx.session.hook("compaction", e)` | adjust or replace the compaction summary (`e.result`) |
| `ctx.session.hook("generate" / "title", e)` | transient generation and title requests |
| `ctx.session.hook("fork", e)` | after a session fork, `e.sessionID` is the new session |
| `ctx.session.hook("model.request" / "http.request" / "http.response" / "retry", e)` | provider request layer |
| `ctx.session.hook("experimental.model.resolve" / "experimental.ws.*", e)` | experimental |
| `ctx.experimental.push.hook("send", e)` | push notifications, experimental |

V1 name mapping `[D:build/plugins/migrate-v1]`: `event` is `ctx.event.subscribe()`; `chat.message` is `session.hook("prompt")`; `chat.params`,
`experimental.chat.system.transform` and `experimental.chat.messages.transform` are `session.hook("context")`; `chat.headers` is `"model.request"` or
`"http.request"`; `permission.ask` is `permission.hook("evaluate")`; `tool.execute.before` and `tool.execute.after` are `tool.hook("execute.before")`
and `tool.hook("execute.after")`; `shell.env` is `shell.hook("create.before")`; `tool` and `tool.definition` are `tool.transform`;
`experimental.session.compacting` is `"compaction"`; `config` is the domain transforms; `auth` is `integration.transform`.

### 4.3 Events `[D:build/plugins/server]` `[API]`

```ts
const controller = new AbortController()
void (async () => {
  for await (const event of ctx.event.subscribe({ types: ["session.idle"], signal: controller.signal })) console.log(event.type)
})()
return () => controller.abort()
```

Plugins never receive `server.connected`. The `[API]` page lists about 100 event type literals (102 extracted), including: `session.created`,
`session.deleted`, `session.idle`, `session.status`, `session.forked`, `session.moved`, `session.renamed`, `session.archived`,
`session.execution.started`, `session.execution.succeeded`, `session.execution.failed`, `session.execution.interrupted`, `session.step.started`,
`session.step.ended`, `session.step.failed`, `session.tool.called`, `session.tool.success`, `session.tool.failed`, `session.tool.progress`,
`session.text.started`, `session.text.delta`, `session.text.ended`, `session.compaction.started`, `session.compaction.ended`,
`session.skill.activated`, `session.agent.selected`, `session.instructions.updated`, `session.inbox.enqueued`, `session.inbox.delivered`,
`permission.asked`, `permission.replied`, `form.created`, `form.replied`, `config.updated`, `agent.updated`, `skill.updated`, `plugin.updated`,
`command.updated`, `mcp.status.changed`, `filesystem.changed`, `vcs.branch.updated`, `worktree.updated`, `worktree.resolved`, `shell.created`,
`shell.exited`, `pty.created`, `pty.exited`.

### 4.4 Blocking a tool call (documented example, `[D:build/plugins/migrate-v1]`)

```ts
await ctx.tool.hook("execute.before", (event) => {
  const input = event.input as { filePath?: string }
  if (event.tool === "read" && input.filePath?.includes(".env")) {
    throw new Error("Do not read .env files")
  }
})
```

Other blocking paths: `ctx.permission.hook("evaluate")` with `event.effect = "deny"` and `event.message` as the denial reason (runs for `allow` and
`ask` decisions; an explicit configured `deny` is final and skips the hook); config `permissions` rules; managed `policies` with `tool.use`
`[D:build/plugins/server]` `[D:policies]`. The prompt hook has no typed rejection API. There is no blocking stop hook: the equivalent is subscribing
to `session.idle` and calling `ctx.session.prompt({ sessionID, text })` to continue (design inference from the documented API).

`ToolExecuteBefore` field shape beyond `tool` and `input` is UNVERIFIED in official docs; working local plugins read `sessionID`, `agent`, `messageID`
and `id` (call ID) from the event `[LP]`.

### 4.5 Injecting context `[D:build/plugins/server]`

```ts
await ctx.session.hook("context", (event) => {
  event.system.push({ type: "text", text: "A-SDD: follow the active spec before editing." })
})
await ctx.session.instructions.entry.put({ sessionID, key: "asdd-spec", value: "spec-0042" })
```

`context` changes only the outgoing model call, not persisted history. Instruction entries render as `<context key="...">` blocks and persist with the
session. The `prompt` hook can rewrite the user text once at admission.

### 4.6 Custom tools `[D:build/plugins/server]`

```ts
await ctx.tool.transform((editor) => {
  editor.add({
    name: "asdd_status",
    description: "Return the current A-SDD spec status",
    input: { type: "object", properties: { spec: { type: "string" } }, required: ["spec"], additionalProperties: false },
    execute: async (input, context) => ({ content: `status for ${(input as { spec: string }).spec}` }),
  })
})
```

Executors receive `context.signal`, `context.progress`, `context.sessionID`, `context.agent`, `context.messageID`, `context.id`. Gate side effects
with `ctx.permission.assert({ sessionID, action, resources, save })`. Commands: `ctx.command.transform(editor => editor.add({ name, description,
execute }))`.

Dual V1 and V2 package `[D:build/plugins/server]`: `export default { ...Plugin.define({ id, setup }), async server() { return { "tool.execute.before":
fn } } }` serves both generations from one entry. V2 reads `id` and `setup()` and ignores `server()`; V1 calls `server()`. The V1 object form is
supported from OpenCode 1.18.29.

## 5. MCP servers

Config key `mcp.servers.<name>` in `opencode.json(c)` `[D:mcp-servers]`:

```jsonc
{ "$schema": "https://opencode.ai/config.json",
  "mcp": { "servers": {
    "asdd": { "type": "local", "command": ["asdd", "mcp"], "cwd": ".",
              "environment": { "ASDD_LOG": "info", "ASDD_TOKEN": "{env:ASDD_TOKEN}" } },
    "docs": { "type": "remote", "url": "https://mcp.example.com/mcp", "oauth": false,
              "headers": { "Authorization": "Bearer {env:MCP_API_KEY}" } } } } }
```

- Local fields: `type`, `command` (array), `cwd`, `environment`, `disabled`, `codemode`, `timeout`, `protocol` (`auto`, `legacy`, `2026-07-28`),
  `pool`. Remote fields: `type`, `url`, `headers`, `oauth`, plus the same shared ones. Use `disabled`, not `enabled`. Substitution is `{env:NAME}`
  only.
- CLI: `opencode mcp add <name> [--url <url>] [--header k=v] [--env k=v] [--global] [-- command...]`, `opencode mcp list`, `opencode mcp auth <name>`,
  `opencode mcp logout <name>` `[CLI]`. Without `--global` it writes to the project config.
- A higher-precedence config replaces the whole server object with the same name.
- MCP tools are exposed through Code Mode by default; set `codemode: false` to list them as direct tools. Permission action for an MCP tool is
  `<server>_<tool>` `[D:permissions]`.
- From a plugin: `ctx.mcp.transform(editor => editor.set("asdd", { type: "local", command: ["asdd", "mcp"] }))` `[D:build/plugins/server]`.

## 6. Instruction files and always-on context

- `AGENTS.md`: global `~/.config/opencode/AGENTS.md`, then every `AGENTS.md` from the workspace toward the home directory (or the project root).
  Nested files below the workspace load lazily when the agent reads that area `[D:instructions]`.
- `CLAUDE.md` fallback in any directory without `AGENTS.md`; `~/.claude/CLAUDE.md` when there is no global `AGENTS.md`. Switches:
  `OPENCODE_DISABLE_CLAUDE_CODE_PROMPT=1`, `OPENCODE_DISABLE_CLAUDE_CODE=1` (also skips `.claude` skills), `OPENCODE_DISABLE_PROJECT_CONFIG=1`
  `[D:instructions]`.
- `instructions` array in config: files, globs, `~/` paths, absolute paths or HTTP(S) URLs; entries from every config file are combined and load after
  `AGENTS.md` `[D:instructions]`:

```jsonc
{ "instructions": ["CONTRIBUTING.md", "docs/guidelines/*.md", "~/rules/opencode.md"] }
```

- Assembly order: agent or provider system prompt; Code Mode guidance; MCP, reference and skill guidance; `AGENTS.md` files then configured
  `instructions`; date and environment; session instruction entries supplied through the API `[D:instructions]`.
- How a plugin adds always-on context: `ctx.session.hook("context")` pushing to `event.system`, or `ctx.session.instructions.entry.put`, or an agent
  `system` prompt set through `ctx.agent.transform` (section 4.5). A plugin does not edit the `instructions` array; `asdd` can write that entry into
  `opencode.json` at install time.

## 7. Executables and plugin root path variables

- There is no plugin root variable. A plugin is JavaScript or TypeScript running inside the OpenCode server, so it locates its own files with standard
  module facilities such as `import.meta.url` (UNVERIFIED: the docs do not state which runtime helper to prefer).
- Workspace paths come from `ctx.location.directory` and `ctx.location.project.canonical` `[D:build/plugins/server]`. Per-plugin persistence:
  `ctx.storage.set / get`.
- External binaries are not bundled by any documented mechanism. Local plugins call a binary on `PATH` through `node:child_process` (`execFile`,
  `spawn`) `[LP]`. The `asdd` binary must be installed separately, or shipped as an npm dependency with a `bin` entry (UNVERIFIED for OpenCode package
  cache).
- Config substitution: `{env:NAME}` `[D:mcp-servers]` `[D:config]`.

## 8. Distribution and testing

- Local dev loop: create `.opencode/plugins/asdd/index.ts` (auto-discovered), edit, and the watched config directory reloads automatically; force with
  `touch .opencode/plugins/asdd/index.ts` or `opencode service restart` `[D:plugins]`.
- Checks `[CLI]` `[D:cli]`: `opencode plugin list` (ID, version, source), `opencode plugin list --builtin`, `opencode debug config` (resolved config
  documents), `opencode debug agents` (agents as JSON), `opencode debug paths`, `opencode mcp list`. There is no documented `plugin validate` command.
- Headless test: `opencode run "prompt" --agent <id> --format json [--standalone] [-w [name]]` `[CLI]`. `--standalone` uses a private server instead
  of the shared background service `[D:cli]`.
- Publish: `npm publish`; users run `opencode plugin add <package>`. Git sources work through npm-compatible specifiers. "Test the installed package,
  not only a workspace-linked copy" `[D:build/plugins]`.
- Update policy: `name@latest`, ranges and Git branches auto-update on startup and every 24 hours; bare names and exact versions stay pinned
  `[D:plugins]`.
- Other subcommands in v2.4.3 `[CLI]`: `upgrade`, `uninstall`, `acp`, `api`, `debug`, `auth`, `mcp`, `plugin`, `models`, `stats`, `mini`, `run`,
  `session`, `service`, `reload`, `machine`, `pair`, `serve`.

## 9. Filesystem discovery (for `harness-discovery`)

| Item | Path | Source |
|---|---|---|
| Binary | `opencode` (here `~/.opencode/bin/opencode`, ELF x86-64) | `[FS]` |
| Global config dir | `~/.config/opencode` (`$XDG_CONFIG_HOME/opencode` when set, documented for `cli.json`) | `[CLI]` `[D:cli/config]` |
| Global config file | `~/.config/opencode/opencode.json` or `.jsonc` | `[D:config]` |
| Project config | `<dir>/opencode.json(c)` and `<dir>/.opencode/opencode.json(c)`, searched to the root | `[D:config]` |
| System config | Linux `/etc/opencode`, macOS `/Library/Application Support/opencode`, Windows `%ProgramData%\opencode` | `[D:config]` |
| Managed | macOS `/Library/Managed Preferences/ai.opencode.managed.plist`, Windows `HKLM\SOFTWARE\Policies\opencode` | `[D:config]` |
| Agents | `<config dir>/agents/*.md`, `.opencode/agents/*.md` | `[D:agents]` |
| Skills | `<config dir>/skills/`, `.opencode/skills/`, `.claude/skills/`, `.agents/skills/` and home equivalents | `[D:skills]` |
| Commands | `<config dir>/commands/*.md`, `.opencode/commands/*.md` | `[D:commands]` |
| Plugins | `<config dir>/plugins/`, `.opencode/plugins/`, `plugins` array in config | `[D:plugins]` |
| Package cache | `~/.cache/opencode/npm/<spec>/` | `[FS]` |
| MCP | `mcp.servers` inside the config files | `[D:mcp-servers]` |
| Instructions | `<config dir>/AGENTS.md`, project `AGENTS.md`, `instructions` array | `[D:instructions]` |
| TUI config | `~/.config/opencode/cli.json` | `[D:cli/config]` |
| Data, state, logs | `~/.local/share/opencode` (db `opencode.db`, `log/`, `repos/`), `~/.local/state/opencode`, `~/.cache/opencode` | `[CLI]` |

- Best probe: `opencode debug paths [selector]` prints paths without starting a server `[D:cli]`; `debug config` and `debug agents` return JSON.
- Precedence, low to high: global, project direct files (farthest to closest), project `.opencode` files, system, managed `[D:config]`.
- UNVERIFIED: the user-level config directory on macOS and Windows (docs only show `~/.config/opencode`).

## 10. Capability summary

| Capability | Status | Evidence |
|---|---|---|
| Subagents | yes | `subagent` tool, `mode: subagent`, built-ins `general` and `explore` `[D:tools]` `[D:agents]` |
| Parallel execution | yes | "Subagents always run in the background", the call returns a `sessionID` at once; `execute` (Code Mode) runs independent tool calls in parallel `[D:tools]` |
| Nesting | limited | "the default nesting depth is one"; `general` cannot launch subagents `[D:tools]` `[D:agents]` |
| Skills | yes | `SKILL.md` discovery plus the `skill` tool `[D:skills]` |
| Native hooks | yes, in-process only | TypeScript plugin hooks (section 4); no JSON or shell hook file format exists |
| MCP | yes | `mcp.servers` local (stdio) and remote (Streamable HTTP, OAuth) `[D:mcp-servers]` |
| Worktree isolation | yes | `opencode run -w [name]`; tools `worktree_create`, `worktree_list`, `worktree_remove`; plugin `ctx.worktree.*`; config `worktree.directory` `[CLI]` `[D:tools]` `[D:config]` |
| Background execution | yes | shared background service (`opencode service start`, `status`, `stop`), background child sessions, commands with `subagent: true` `[D:cli]` `[D:commands]` |

## UNVERIFIED list

1. Field shapes of `ToolExecuteBefore`, `ToolExecuteCompleted`, `ToolExecuteFailed` (docs name the types only; extra fields come from `[LP]`).
2. What the model sees when `execute.before` throws (the guide shows the pattern, not the surfaced text).
3. User-level config directory on macOS and Windows.
4. How a plugin should resolve its own install directory, and whether a package `bin` dependency is reachable from the package cache.
5. Whether subagent nesting depth can be raised above the default of one.
6. No test session was run against a model; behavior is from docs, CLI help and local plugin sources.
