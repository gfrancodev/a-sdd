# OpenClaw: plugin and extension fact sheet for A-SDD

Verified on 2026-12-14 against docs.openclaw.ai (live docs) and OpenClaw release v2026.12.11 (repo openclaw/openclaw, main at commit 04be0126e546)

Research method: OpenClaw is not installed on this machine (no `openclaw` binary, no `~/.openclaw`). Every fact below was read from the official docs as Markdown exports (`https://docs.openclaw.ai/<page>.md`) on the date above. SearXNG and the local Firecrawl instance did not respond, so pages were fetched directly over HTTPS. Bracketed keys such as [M] resolve to URLs in the Sources section. `UNVERIFIED` marks anything not confirmed in a primary source. `INFERENCE` marks a conclusion for A-SDD that the docs do not state.

## 1. Plugin package

### 1.1 Two families

| Family | Marker | Runs code in the Gateway | What it can contribute |
| --- | --- | --- | --- |
| Native plugin | `openclaw.plugin.json` plus `package.json` with `openclaw.extensions` | Yes, in-process | Any capability: tools, typed hooks, CLI commands, MCP servers, skills, channels, providers [M][BP] |
| Bundle (content pack) | `plugin.json` at root (Agent Plugins), `.codex-plugin/plugin.json`, `.claude-plugin/plugin.json` or the default Claude layout, `.cursor-plugin/plugin.json` | No | Skills, command files as skills, hook packs, MCP servers, LSP defaults, Claude `settings.json` defaults [B] |

Detection precedence when a directory is installed [B]: (1) `openclaw.plugin.json` or a valid `package.json` with `openclaw.extensions` is a native plugin; (2) a client marker (`.codex-plugin/`, `.cursor-plugin/`, `.claude-plugin/`) is a bundle in that format; (3) a root `plugin.json` is an Agent Plugins bundle; (4) the manifestless Claude layout (`skills/`, `commands/`, `.mcp.json`) is a Claude bundle.

A package with a client marker plus an `openclaw.plugin.json` that has no `openclaw.extensions` loads as a bundle [B]. `openclaw.bundle` and `openclaw.bundle.json` are not OpenClaw contracts [MP].

### 1.2 Native manifest `openclaw.plugin.json`

Read before any plugin code runs. A missing or invalid manifest is a plugin error [M]. Required fields are `id` (string, the key used in `plugins.entries.<id>`) and `configSchema` (inline JSON Schema, required even when empty) [M].

Fields that matter for A-SDD [M][MS][MC]:

| Field | Type | Meaning |
| --- | --- | --- |
| `name`, `description`, `version` | string | Display metadata; `version` is informational |
| `categories` | string[] | One to three catalog slugs, for example `developer-tools` or `agent-runtimes` [BP] |
| `skills` | string[] | Skill directories to load, relative to the plugin root |
| `mcpServers` | Record | Static MCP servers that exist while the plugin is enabled |
| `cliCommands` | object[] | Root CLI commands shown in `openclaw --help`; each row needs `name`, `description`, `hasSubcommands` |
| `contracts.tools` | string[] | Tool names owned by the plugin; runtime tools must be listed here |
| `contracts.conversationAccess` | string[] | `["read"]` requests access to conversation hooks [PH] |
| `toolMetadata` | Record | Per tool hints such as `optional` (written by `plugins build`) [TP] |
| `activation` | object | Load planner hints: `onStartup`, `onCommands`, `onCapabilities` and others; `onStartup` must be set on purpose |
| `requiresPlugins` | string[] | Plugin ids that must also be installed |
| `uiHints` | Record | Labels and `sensitive` flags for config fields |

The manifest must not carry runtime hook registration, the runtime entrypoint or npm install metadata; those live in plugin code and `package.json` [M].

Example adapted from the docs quickstart and the MCP and CLI references [BP][MS]:

```json
{
  "id": "asdd",
  "name": "A-SDD",
  "description": "Autonomous Spec-Driven Development",
  "categories": ["developer-tools"],
  "skills": ["skills"],
  "contracts": { "tools": ["asdd_status"] },
  "activation": { "onStartup": true },
  "mcpServers": { "asdd": { "transport": "stdio", "command": "node", "args": ["./mcp-server.js"] } },
  "cliCommands": [{ "name": "asdd", "description": "Manage A-SDD", "hasSubcommands": true }],
  "configSchema": { "type": "object", "additionalProperties": false, "properties": {} }
}
```

### 1.3 `package.json` and entry module

`package.json` carries npm metadata and the `openclaw` block [MP][BP]:

```json
{
  "name": "@myorg/openclaw-my-plugin", "version": "1.0.0", "type": "module",
  "dependencies": { "typebox": "1.4.3" },
  "peerDependencies": { "openclaw": ">=2026.3.24-beta.2" },
  "openclaw": {
    "extensions": ["./index.ts"],
    "compat": { "pluginApi": ">=2026.3.24-beta.2", "minGatewayVersion": "2026.3.24-beta.2" },
    "build": { "openclawVersion": "2026.3.24-beta.2", "pluginSdkVersion": "2026.3.24-beta.2" }
  }
}
```

- `openclaw.extensions`: native entrypoints, must stay inside the package. Published plugins must point at built JavaScript such as `./dist/index.js`; TypeScript entries only work for source checkouts and local paths [MP][BP][TP].
- `openclaw.install.npmSpec`, `clawhubSpec`, `minHostVersion`, `expectedIntegrity`, and `openclaw.compat.pluginApi` gate install and compatibility [MP].
- `openclaw.hooks` declares hook directories of a hook pack; `openclaw.template` names the `CLAW.md` of a Template [IHC][CT].
- Runtime imports must be in `dependencies` or `optionalDependencies`. Dependency installs run in a managed per-plugin npm project with `--ignore-scripts` [BP][CPI].

Entry module (TypeScript ESM, Node 24.16+ or 26.1+; all plugin APIs are experimental) [BP]:

```typescript
import { Type } from "typebox";
import { definePluginEntry } from "openclaw/plugin-sdk/plugin-entry";
export default definePluginEntry({
  id: "my-plugin", name: "My Plugin", description: "Adds a custom tool to OpenClaw",
  register(api) {
    api.registerTool({
      name: "my_tool", description: "Echo one input value",
      parameters: Type.Object({ input: Type.String() }),
      async execute(_id, params) {
        return { content: [{ type: "text", text: `Got: ${params.input}` }] };
      },
    });
  },
});
```

Tool-only plugins can use `defineToolPlugin` from `openclaw/plugin-sdk/tool-plugin` (OpenClaw 2026.5.17 or later); `openclaw plugins build` then generates `openclaw.plugin.json` from the built entry [TP].

### 1.4 Bundles (docs.openclaw.ai/plugins/bundles)

What a bundle maps into OpenClaw [B]:

| Bundle feature | Result | Formats |
| --- | --- | --- |
| `skills/` roots | Normal OpenClaw skills | All |
| `commands/`, `.cursor/commands/` | Treated as skill roots; each Markdown file becomes a slash command | Claude, Cursor |
| Claude `agents/`, `output-styles/` | Treated as skill roots | Claude |
| Hook packs (`hooks/<name>/HOOK.md` plus `handler.ts` or `handler.js`) | Loaded as internal hooks | Claude, Codex |
| MCP config | Merged into embedded settings; stdio and HTTP servers loaded | All |
| `PLUGIN_ROOT` and `PLUGIN_DATA` env plus `${PLUGIN_ROOT}` and `${PLUGIN_DATA}` expansion for stdio MCP | Supported | Agent Plugins |
| Claude `.lsp.json`, `settings.json` | Imported as defaults (shell override keys sanitized) | Claude |

Detected but never executed: Claude `hooks/hooks.json`, Cursor `.cursor/agents`, `.cursor/hooks.json`, `.cursor/rules`, Codex `.app.json` beyond reporting [B].

Agent Plugins bundle (vendor-neutral, agent-plugins.org 1.0.0): strict JSON `plugin.json` at the root. The standard's schema requires `$schema` and `name` and allows `version`, `description`, `author`, `homepage`, `repository`, `license`, `keywords`, `extensions`; OpenClaw itself requires a non-empty `name` and ignores unknown fields. Only immediate children of `skills/` with a `SKILL.md` load. MCP config lives in `mcp.json` (not `.mcp.json`) and a stdio `command` must be a bare executable name or a `./` path inside the plugin [B][APS]:

```json
{
  "$schema": "https://agent-plugins.org/schemas/1.0.0/mcp.schema.json",
  "mcpServers": { "python-tools": { "type": "stdio", "command": "python",
    "args": ["${PLUGIN_ROOT}/server.py", "--data-dir", "${PLUGIN_DATA}"] } }
}
```

OpenClaw reads only `extensions["ai.openclaw"].activation` from an Agent Plugins manifest [B]. Bundles get no startup `npm install`; they must ship everything they need [B].

### 1.5 Install commands [CPI][CP]

```bash
openclaw plugins install <package>                 # ClawHub by default
openclaw plugins install npm:<package>             # npm only (registry specs, exact version or dist-tag)
openclaw plugins install npm-pack:<path.tgz>       # local npm pack tarball, same path as registry installs
openclaw plugins install git:github.com/<owner>/<repo>@<ref>
openclaw plugins install ./my-plugin               # local directory or archive (.zip, .tgz, .tar.gz, .tar)
openclaw plugins install -l ./my-plugin            # link instead of copy (adds to plugins.load.paths)
openclaw plugins install <plugin>@<marketplace>    # Claude marketplace; or <plugin> --marketplace <owner/repo>
```

Marketplace names resolve through Claude's `~/.claude/plugins/known_marketplaces.json`, a local `marketplace.json`, a GitHub shorthand or a git URL [CPI]. Installs apply to a running local Gateway without a restart; mapped bundle features appear in the next session [B].

## 2. Skills

OpenClaw follows the AgentSkills spec (agentskills.io) [SK]. A skill is a folder with `SKILL.md`; `name` and `description` are the minimum frontmatter. `{baseDir}` in the body resolves to the skill folder [SK].

Locations, highest precedence first; the highest source wins on a name collision [SK]:

1. Workspace skills: `<workspace>/skills`
2. Project agent skills: `<workspace>/.agents/skills`
3. Personal agent skills: `~/.agents/skills` (default state only)
4. Managed or local skills: `<state-dir>/skills` (normally `~/.openclaw/skills`)
5. Workshop skills: `<state-dir>/agents/<agentId>/agent/workshop-skills`
6. Bundled skills shipped with the install (Custodian skills share this tier, for the configured Custodian agent only)
7. Extra directories and plugin skills: `skills.load.extraDirs` plus plugin `skills` dirs (lowest)

Discovery finds `SKILL.md` anywhere under a root up to 6 levels deep and stops descending once found. The skill name and slash command come from the `name` field, not the folder path. Codex `$CODEX_HOME/skills` is not an OpenClaw skill root [SK]. Plugin skills load only while the plugin is enabled and any same-named bundled, managed, agent or workspace skill overrides them [SK].

Frontmatter keys [SK]:

- Top level: `name`, `description`, `homepage`, `user-invocable` (default true), `disable-model-invocation` (default false), `command-dispatch: tool`, `command-tool`, `command-arg-mode: raw`.
- `metadata.openclaw` (JSON5 object, load-time gating): `always`, `emoji`, `homepage`, `os` (`darwin`, `macos`, `linux`, `win32`), `requires.bins`, `requires.anyBins`, `requires.env`, `requires.config`, `primaryEnv`, `install` (installer specs for the macOS Skills UI: brew, node, go, uv, download). The older `metadata.clawdbot` block is no longer read.

Gating example adapted for A-SDD [SK]:

```markdown
---
name: asdd
description: Run the Autonomous Spec-Driven Development workflow
metadata:
  { "openclaw": { "requires": { "bins": ["asdd"] }, "os": ["darwin", "linux", "win32"] } }
---
```

A skill with no `metadata.openclaw` block is always eligible. Readiness is checked with `openclaw skills check`; a fresh binary on `PATH` does not refresh an existing session snapshot [SK]. An eligible skill does not grant tool access [SK]. Per-agent allowlists live in `agents.defaults.skills` and `agents.entries.*.skills` [MA].

CLI: `openclaw skills search|install|update|verify|list|info|check|lint` and the `skills workshop` subcommands. `install` targets the active workspace `skills/` directory, or the shared managed directory with `--global`; sources are ClawHub (`@owner/<slug>`), `skills-sh:<owner>/<repo>/<slug>`, `git:owner/repo`, or a local path [CSK].

## 3. Agents and workspace files

The workspace is the agent's default cwd and memory, default `~/.openclaw/workspace`; it is not a sandbox [WS]. Files [WS][RT][RH]:

| File | Purpose | Status |
| --- | --- | --- |
| `AGENTS.md` | Operating instructions and rules, loaded every session; its `## Tools` section holds local tool notes (guidance only, does not control tool availability) | Current |
| `SOUL.md` | Persona, tone, boundaries; loaded every session | Current |
| `USER.md` | User model (preferences, context); separate 4,000 character budget | Optional |
| `IDENTITY.md` | Agent name, vibe, emoji as `- Label: value` lines | Current |
| `BOOT.md` | Startup checklist, only when the bundled `boot-md` hook is enabled | Optional |
| `BOOTSTRAP.md` | One-time first-run ritual for a brand-new workspace | Current |
| `MEMORY.md`, `memory/YYYY-MM-DD.md` | Curated long-term memory and daily logs | Optional |
| `skills/` | Workspace skills, highest precedence | Optional |
| `TOOLS.md` | Retired; content moved to the `## Tools` section of `AGENTS.md` (`openclaw doctor --fix` migrates) | Retired |
| `HEARTBEAT.md` | Retired; no longer created or read, replaced by automation job scratch | Retired |

Bootstrap files are truncated when injected: `agents.defaults.bootstrapMaxChars` default 20000, `bootstrapTotalMaxChars` default 60000 [WS].

Multi-agent routing [MA]: one Gateway runs several isolated agents, each with its own workspace, `agentDir` and SQLite session store. Agents live under `agents.entries.<id>` in `~/.openclaw/openclaw.json`; `bindings[]` map channel accounts or peers to an `agentId`, most specific match wins. Default agent id is `main`, session key `agent:main:main`. `openclaw agents add <id> [--workspace <dir>] [--model <id>] [--bind <channel[:accountId]>]` creates one.

```json5
{
  agents: { entries: { family: { workspace: "~/.openclaw/workspace-family",
    sandbox: { mode: "all", scope: "agent" },
    tools: { allow: ["read"], deny: ["exec", "write", "edit", "apply_patch"] } } } },
  bindings: [{ agentId: "family", match: { channel: "whatsapp", accountId: "*" } }],
}
```

Packaging an agent: a Template is a package with `package.json` (`"openclaw": { "template": "CLAW.md" }`) and a `CLAW.md` whose YAML frontmatter declares `schemaVersion: 1`, `agent`, `workspace.bootstrapFiles`, `skills`, `plugins`, `mcpServers`, `automations`, and whose Markdown body becomes the new agent's `SOUL.md`. `openclaw templates create|validate|dev|build|inspect|add` manage it; `templates add` creates an ordinary agent and is one-way [AT][CT].

There is no subagent definition file format. Claude bundle `agents/` directories are loaded as skill roots, not as agents [B]. INFERENCE: the A-SDD orchestrator maps to either a Template (new dedicated agent) or a skill plus `AGENTS.md` guidance, with `sessions_spawn` for fan-out.

## 4. Hooks and events

Three separate systems [PH]:

**A. Typed plugin hooks (native plugins only).** Registered in code with `api.on("<hook>", handler)`; not declared in the manifest. Catalog [PHR]:

| Surface | Hooks |
| --- | --- |
| Agent turn | `before_model_resolve`, `agent_turn_prepare`, `before_prompt_build`, `before_agent_run` (gate), `before_model_request`, `before_agent_reply` (claim), `before_agent_finalize`, `agent_end`, `heartbeat_prompt_contribution` |
| Conversation | `model_call_started`, `model_call_ended`, `llm_input`, `llm_output` |
| Tools | `before_tool_call` (modify or gate), `after_tool_call`, `resolve_exec_env`, `tool_result_persist`, `before_message_write` |
| Messages | `before_channel_ingress`, `inbound_claim`, `message_received`, `message_sending`, `reply_payload_sending`, `message_sent`, `before_dispatch`, `reply_dispatch` |
| Sessions | `session_start`, `session_end`, `before_compaction`, `after_compaction`, `before_reset`, `run_stopped` |

Blocking: `before_tool_call` receives `event.toolName`, `event.params`, optional `runId`, `toolCallId`, `derivedPaths`, and context (`ctx.agentId`, `ctx.sessionKey`, `ctx.requester`, `ctx.trigger`); it may return `{ params, block, blockReason, requireApproval }` to rewrite, block or require approval [PHT]. `before_agent_finalize` can request one more model pass (the closest analog of a Stop hook) [PHR]. `before_compaction` and `after_compaction` are observe only [PHR].

Permissions: non-bundled plugins need conversation access for prompt and turn hooks, either `contracts.conversationAccess: ["read"]` plus capability approval, or `plugins.entries.<id>.hooks.allowConversationAccess: true`. `allowPromptModification: false` blocks prompt-modifying hooks [PH].

**B. Internal hooks (operator scripts, also loadable from bundles and hook packs).** A directory with `HOOK.md` and `handler.ts`, `handler.js`, `index.ts` or `index.js` [IH]:

```markdown
---
name: my-hook
description: "Short description of what this hook does"
metadata:
  { "openclaw": { "events": ["command:new"], "requires": { "bins": ["node"] } } }
---
```

Events [IHE]: `command:new`, `command:reset`, `command:stop`, `session:auto-reset`, `session:compact:before`, `session:compact:after`, `session:patch`, `agent:bootstrap`, `gateway:startup`, `gateway:shutdown`, `gateway:pre-restart`, `message:received`, `message:transcribed`, `message:preprocessed`, `message:sent`. The handler gets `{ type, action, sessionKey, timestamp, context, messages }`. Returned values do not block, cancel or rewrite anything; the only mutable payload is `context.bootstrapFiles` on `agent:bootstrap` [IH]. `metadata.openclaw` fields: `events`, `export`, `hookKey`, `os`, `requires.bins|anyBins|env|config`, `always`, `install` [IH].

Discovery sources: bundled, plugin, managed `~/.openclaw/hooks/`, `hooks.internal.load.extraDirs`, workspace `<workspace>/hooks/` (explicit opt-in). Enable with `openclaw hooks enable <name>` or `hooks.internal.entries.<hookKey>.enabled` [IHC][CH].

**C. Webhooks.** Gateway HTTP endpoints that wake an agent from an external service [PH].

INFERENCE: A-SDD lifecycle gates that must block (for example a pre-tool policy) require a native plugin; a bundle can only observe through internal hooks.

## 5. MCP servers

OpenClaw is an MCP client registry and can also be an MCP server [MCP].

- Operator config: `mcp.servers.<name>` in `openclaw.json`, managed with `openclaw mcp add|set|configure|tools|login|logout|unset|list|show|status|doctor|probe|reload` [MCPR].
- Native plugin: `mcpServers` in `openclaw.plugin.json`; relative `command`, `args`, `cwd` resolve from the plugin root; `enabled: false` and `enabledByConfig` are supported; operator `mcp.servers.<name>` overrides or disables it [MS].
- Bundles: Claude, Codex and Cursor `.mcp.json`; Agent Plugins `mcp.json` [B]. Templates: `mcpServers` in `CLAW.md` [CT].
- Transports: stdio (`command`, `args`, `env`), `sse` (default for a `url`), `streamable-http`. An entry with both `command` and `url` is rejected [B]. Tool names are `serverName__toolName` (prefix capped at 30 characters, full name at 64) [B].
- MCP tools are included in the `coding` and `messaging` tool profiles; opt out with `tools.deny: ["bundle-mcp"]`. In sandboxed turns they need a second allow entry in `tools.sandbox.tools.alsoAllow` [B][SVT].
- `openclaw mcp serve` exposes Gateway conversations to an external MCP client such as Claude Code [MCP].

```bash
openclaw mcp add memory --command npx --arg -y --arg @modelcontextprotocol/server-memory
openclaw mcp set context7 '{"command":"uvx","args":["context7-mcp"]}'
```

## 6. Tools and permissions

- Agent tools: `api.registerTool(tool, { optional })` plus `contracts.tools`. Optional tools stay hidden until allowlisted in `tools.allow` [SDKT][TP][PPR].
- CLI: `api.registerCli(registrar, { descriptors })` together with manifest `cliCommands` adds subcommands under the OpenClaw root CLI, as the bundled Matrix plugin does with its `matrix` root command [SDKC][MS]. UNVERIFIED: the docs describe no mechanism for a plugin to put a standalone binary such as `asdd` on `PATH`. INFERENCE: the `asdd` binary is installed separately and reached through the `exec` tool, a skill gated by `requires.bins`, or an MCP stdio server.
- Slash commands that bypass the model: `api.registerCommand(def)`; a skill can dispatch straight to a tool with `command-dispatch: tool` [SDKT][SK].
- Tool policy layers: tool profile, provider profile, global and per-agent `tools.allow` and `tools.deny`, provider policy, sandbox tool policy. `deny` always wins; a non-empty `allow` blocks everything else. Groups such as `group:runtime`, `group:fs`, `group:plugins` are supported [SVT].
- Exec approvals for host commands: modes `deny`, `allowlist`, `ask`, `auto`, `full`; effective policy is the stricter of `tools.exec.*` and the host-local approvals document [EA].
- Plugin permission requests: `before_tool_call` returning `requireApproval` uses the Gateway `plugin.approval.*` flow [PPR].
- Plugin policy: `plugins.enabled`, `plugins.allow`, `plugins.deny` (deny wins), `plugins.entries.<id>.enabled|config`, `plugins.load.paths`, `plugins.slots`. Workspace-origin plugins are disabled until explicitly enabled [PG].
- Sandboxing: `agents.defaults.sandbox.mode` is `off` (default), `non-main` or `all`; `agents.defaults.sandbox.backend` is `docker` (default), `podman`, `ssh`, `openshell` or `crabbox`; `workspaceAccess` is `none`, `ro` or `rw` [SB][SVT]. Elevated mode is an exec-only escape hatch [SVT].
- Trust boundary: native plugins run inside the Gateway process and are not sandboxed; bundles do not load runtime modules in-process, though their stdio MCP servers run as subprocesses [PH][B].

## 7. Distribution and testing

Authoring and validation [CPA][CP][TP]:

```bash
openclaw plugins init <id> [--type tool|provider|feature]   # scaffold
openclaw plugins build --entry ./dist/index.js [--check]    # generate or verify the manifest
openclaw plugins validate --entry ./dist/index.js [--json]  # manifest, entry and package agree
openclaw plugins lint --root <path> [--json]                # compatibility warnings, no code import
openclaw plugins pack [--root <path>] [--out <file.tgz>]
openclaw plugins inspect <id> --runtime --json              # runtime registrations after install
openclaw plugins list|enable|disable|reload|update|uninstall|doctor|registry|search
```

- Package proof before publishing: `npm pack` then `openclaw plugins install npm-pack:<tgz> --force` [BP].
- Publishing goes through the separate `clawhub` CLI (`npm i -g clawhub`, `clawhub login`, `clawhub package publish <source> [--dry-run]`); ClawHub is the default source for package specs, npm needs the `npm:` prefix [BP][TP].
- Other validators: `openclaw skills check|lint`, `openclaw hooks check|info`, `openclaw templates validate|dev`, `openclaw mcp doctor [--probe]`, `openclaw doctor [--fix]`, `openclaw sandbox explain` [CSK][CH][CT][MCPR][SVT].
- Test helpers such as `openclaw/plugin-sdk/plugin-test-api` are repo-local entrypoints for bundled plugins and are not published exports for third-party plugins [ST].

Install methods: `curl -fsSL https://openclaw.ai/install.sh | bash`, PowerShell `iwr -useb https://openclaw.ai/install.ps1 | iex`, or `npm install -g openclaw@latest --allow-scripts=openclaw` [IN].

## 8. Filesystem discovery (for `harness-discovery`)

| Item | Location | Source |
| --- | --- | --- |
| Binary | `openclaw` (global npm, pnpm or bun); `~/.local/bin/openclaw` (git install); `<prefix>/bin/openclaw` with default prefix `~/.openclaw` (`install-cli.sh`); Windows `%USERPROFILE%\.openclaw\bin\openclaw.cmd` or `%USERPROFILE%\.local\bin\openclaw.cmd` | [UN][WIN] |
| Companion CLI | `clawhub` (publishing) | [BP] |
| State dir | `~/.openclaw`; named profile `~/.openclaw-<profile>`; overrides `OPENCLAW_STATE_DIR`, `OPENCLAW_HOME`, `OPENCLAW_PROFILE` | [MA][ENV] |
| Config | `~/.openclaw/openclaw.json`; override `OPENCLAW_CONFIG_PATH`; global env file `~/.openclaw/.env` | [MA][ENV] |
| Agents | `~/.openclaw/agents/<agentId>/agent` (state, `openclaw-agent.sqlite`); roster in `agents.entries` | [MA] |
| Workspaces | `~/.openclaw/workspace` (default agent), `~/.openclaw/workspace-<agentId>`; override `OPENCLAW_WORKSPACE_DIR` | [WS][MA] |
| Skills | `<workspace>/skills`, `<workspace>/.agents/skills`, `~/.agents/skills`, `~/.openclaw/skills` | [SK] |
| Plugins | `~/.openclaw/extensions`, `<workspace>/.openclaw/extensions`, `~/.openclaw/npm/projects/<encoded-package>`, `~/.openclaw/git`, paths in `plugins.load.paths` | [MP][DR] |
| Hooks | `~/.openclaw/hooks`, `<workspace>/hooks` | [IHC] |
| Sandboxes, credentials | `~/.openclaw/sandboxes`, `~/.openclaw/credentials/` (never read) | [WS] |
| Service | macOS `~/Library/LaunchAgents/ai.openclaw.gateway.plist`; Linux `~/.config/systemd/user/openclaw-gateway.service`; Windows task `OpenClaw Gateway` | [UN] |

Plugin format probe for a directory: `openclaw.plugin.json`, then `.codex-plugin/`, `.cursor-plugin/`, `.claude-plugin/`, then root `plugin.json` [B]. Gateway port 18789 appears in docs examples; that it is the default is UNVERIFIED [MCP].

## 9. Capability summary

- Subagents: yes. `sessions_spawn` creates background runs in session `agent:<agentId>:subagent:<uuid>`; nesting depth up to 5 by default (`maxSpawnDepth`) [SA][SAO].
- Parallel execution: yes. `agents.defaults.subagents.maxConcurrent` default 8 per spawning session, `maxChildrenPerAgent` default 5; Swarm lane default 32 [SAO].
- Skills: yes. AgentSkills `SKILL.md` with `metadata.openclaw` gating [SK].
- Native hooks: yes. Typed plugin hooks can block (`before_tool_call`); internal `HOOK.md` hooks observe only [PHT][IH].
- MCP: yes, client (config, plugin manifest, bundles, templates) and server (`openclaw mcp serve`) [MCPR][MS][MCP].
- Isolation: per-agent workspace and state; optional sandbox backends; `sessions_spawn` accepts `sandbox: "require"` and `worktree: true` [MA][SVT][SAT].
- Background and persistent execution: yes. Gateway runs as a launchd, systemd or Task Scheduler service; scheduled automations via `openclaw automations create "<cron>" "<prompt>" --agent <id>` [UN][AT]. OpenClaw is also an ACP server for IDEs through the `openclaw acp` bridge [CACP].
- Delegation to coding harnesses: yes, three paths. ACP sessions through the `@openclaw/acpx` plugin (`sessions_spawn({ runtime: "acp" })`, `/acp spawn`) for Claude Code, Codex, Gemini CLI, OpenCode, Cursor, Copilot, Droid; CLI backends that run a local CLI such as Claude Code as the model runtime (`claude-cli`); the native Codex app-server plugin [ACP][ACPQ][CB].

## UNVERIFIED items

- Exact JSON shape of `package.json` `openclaw.hooks` (docs say it declares hook directories; no literal example was found).
- Any supported way for a plugin to ship or install a standalone executable on `PATH`.
- How a bare `command` name in manifest `mcpServers` is resolved (the docs example uses bare `node`, which suggests `PATH`).
- Gateway default port (18789 seen only in examples).
- Runtime behavior: nothing was executed locally, since OpenClaw is not installed on this machine.

## Sources

Each key is a page under `https://docs.openclaw.ai` (append `.md` for the Markdown export) unless a full URL is shown.

- Plugins: [M] `/plugins/manifest`, [MP] `/plugins/manifest/package-json`, [MS] `/plugins/manifest/surfaces`, [MC] `/plugins/manifest/capabilities`, [B] `/plugins/bundles`, [BP] `/plugins/building-plugins`, [TP] `/plugins/tool-plugins`, [PG] `/tools/plugin`, [DR] `/plugins/dependency-resolution`, [ST] `/plugins/sdk-testing`
- Plugin SDK: [SDKC] `/plugins/sdk-overview/cli-and-discovery`, [SDKT] `/plugins/sdk-overview/tools-and-commands`, [PPR] `/plugins/plugin-permission-requests`
- Plugin CLI: [CP] `/cli/plugins`, [CPI] `/cli/plugins/install`, [CPA] `/cli/plugins/authoring`
- Hooks: [PH] `/plugins/hooks`, [PHR] `/plugins/hooks/reference`, [PHT] `/plugins/hooks/tool-policy`, [IH] `/automation/hooks/writing-hooks`, [IHE] `/automation/hooks/event-types`, [IHC] `/automation/hooks/configuration`, [CH] `/cli/hooks`
- Skills: [SK] `/tools/skills`, [CSK] `/cli/skills`
- Agents: [WS] `/concepts/agent-workspace`, [MA] `/concepts/multi-agent`, [AT] `/concepts/agents-and-templates`, [CT] `/cli/templates`, [RT] `/reference/templates/TOOLS`, [RH] `/reference/templates/HEARTBEAT`
- MCP: [MCP] `/cli/mcp`, [MCPR] `/cli/mcp/registry`
- Permissions: [SVT] `/gateway/sandbox-vs-tool-policy-vs-elevated`, [EA] `/tools/exec-approvals`, [SB] `/gateway/sandboxing/modes-scope-and-backend`
- Delegation: [SA] `/tools/subagents`, [SAO] `/tools/subagents/operations`, [SAT] `/tools/subagents/tool-reference`, [ACP] `/tools/acp-agents`, [ACPQ] `/tools/acp-agents/quickstart`, [CB] `/gateway/cli-backends`, [CACP] `/cli/acp`
- Install and paths: [IN] `/install`, [UN] `/install/uninstall`, [ENV] `/help/environment`, [WIN] `/platforms/windows`
- External: [APS] https://agent-plugins.org/schemas/1.0.0/plugin.schema.json; release https://github.com/openclaw/openclaw/releases/tag/v2026.12.11
