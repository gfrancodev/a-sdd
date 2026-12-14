# GitHub Copilot: plugin and extension format fact sheet

Verified on 2026-12-14 against GitHub Copilot CLI 1.0.107 (npm `@github/copilot`, Linux x64), the docs.github.com Copilot docs, the VS Code agent plugin reference (page dated 2026-12-09, written for VS Code 1.142.0) and the Agent Plugins specification 1.0.0.

Method: read-only. Local facts come from `copilot --help` style commands and a names-only listing of `~/.copilot`. Doc facts come from the official pages fetched as Markdown. No plugin was installed and no hook was run, so runtime behavior below is documented behavior, not observed behavior. Anything not confirmed is marked UNVERIFIED and listed again at the end.

## Source keys

| Key | Source |
| --- | --- |
| PR | https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-plugin-reference |
| PC | https://docs.github.com/en/copilot/concepts/customizations/plugins |
| PH | https://docs.github.com/en/copilot/how-tos/copilot-cli/customize-copilot/plugins-creating |
| CR | https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference |
| CD | https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-config-dir-reference |
| HR | https://docs.github.com/en/copilot/reference/hooks-reference |
| HH | https://docs.github.com/en/copilot/how-tos/copilot-cli/customize-copilot/use-hooks |
| CA | https://docs.github.com/en/copilot/reference/custom-agents-configuration |
| CH | https://docs.github.com/en/copilot/how-tos/copilot-cli/customize-copilot/create-custom-agents-for-cli |
| SK | https://docs.github.com/en/copilot/how-tos/copilot-cli/customize-copilot/create-skills |
| CI | https://docs.github.com/en/copilot/reference/custom-instructions-support |
| CL | https://docs.github.com/en/copilot/how-tos/use-copilot-agents/cloud-agent/configuring-agent-settings |
| CG | https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/customize-cloud-agent/create-custom-agents |
| FL | https://docs.github.com/en/copilot/concepts/agents/copilot-cli/fleet |
| VP | https://code.visualstudio.com/docs/agents/reference/agent-plugin-reference |
| VH | https://code.visualstudio.com/docs/agent-customization/hooks |
| VI | https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/customize-copilot/extend-copilot-with-tools-and-context/using-plugins |
| CS | https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/customize-cloud-agent/add-skills |
| AP | https://github.com/agentplugins/agent-plugins-spec/blob/main/spec/1.0.0.md |
| L | Local observation on this machine: `copilot` 1.0.107 help output and `~/.copilot` listing |

Surfaces: VS Code, the GitHub Copilot app, Copilot CLI and Copilot cloud agent all consume plugins (PC). VS Code, the Copilot app and Copilot CLI share one harness and one hook format (VH). The cloud agent runs a subset in an ephemeral Linux sandbox (HR).

## 1. Plugin manifest

Every plugin is a directory with a manifest named `plugin.json` (PR). Two formats exist:

| Format | Selected when | Component locations |
| --- | --- | --- |
| Agent Plugins 1.0 (recommended for new plugins, PC) | Root `plugin.json` declares `$schema` exactly `https://agent-plugins.org/schemas/1.0.0/plugin.schema.json` (1.1.0 also recognized) (PR) | Fixed: `skills/`, `mcp.json`, plus the vendor directory `com.github.copilot/` |
| Legacy Copilot format | Any manifest without that exact `$schema` (PR) | Configurable through manifest path fields |

Legacy manifest lookup order: `.plugin/plugin.json`, `plugin.json`, `.github/plugin/plugin.json`, `.claude-plugin/plugin.json` (PR). An Agent Plugins manifest with an unsupported version rejects the whole plugin (PR).

Agent Plugins 1.0 top-level fields (closed schema, unknown fields are reported and ignored) (PR):

| Field | Notes |
| --- | --- |
| `$schema` | Required |
| `name` | Required. 1 to 64 chars; lowercase ASCII letters, digits, hyphens, periods; starts and ends alphanumeric; no `--` or `..` |
| `version`, `description`, `homepage`, `repository`, `license`, `keywords` | Optional |
| `author` | Object: `name`, `email`, `url` |
| `extensions` | Object keyed by reverse-domain namespace, for example `com.github.copilot` |

`agents`, `skills`, `hooks`, `mcpServers` and `lspServers` are NOT manifest fields in Agent Plugins 1.0 (PR).

```json
{
  "$schema": "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json",
  "name": "my-dev-tools",
  "description": "React development utilities",
  "version": "1.2.0",
  "author": { "name": "Jane Doe", "email": "jane@example.com" },
  "license": "MIT", "keywords": ["react", "frontend"]
}
```

Agent Plugins 1.0 layout (PR, VP):

```text
my-plugin/
  plugin.json              # $schema declares Agent Plugins 1.0
  skills/<name>/SKILL.md   # portable (no root SKILL.md fallback)
  mcp.json                 # portable, must declare the Agent Plugins mcp $schema
  com.github.copilot/      # Copilot-only components, ignored by other clients
    agents/                # *.agent.md
    commands/              # slash commands
    rules/
    hooks/hooks.json
    lsp.json
```

Legacy manifest (PR, PH): required `name` (kebab-case, max 64). Optional `description` (max 1024), `version`, `author`, `homepage`, `repository`, `license`, `keywords`, `category`, `tags`. Component path fields: `agents` (default `agents/`), `skills` (default `skills/`), `commands`, `hooks` (path or inline object), `extensions`, `mcpServers` (path such as `.mcp.json`, or inline), `lspServers`.

```json
{ "name": "my-dev-tools", "description": "React development utilities", "agents": "agents/",
  "skills": ["skills/", "extra-skills/"], "hooks": "hooks.json", "mcpServers": ".mcp.json" }
```

Legacy layout: `plugin.json`, `agents/helper.agent.md`, `skills/deploy/SKILL.md`, `hooks.json`, `.mcp.json`, `lsp.json` (PR).

### Marketplace format

A marketplace is a Git repository (or local path) with a `marketplace.json`. Lookup order: `marketplace.json`, `.plugin/marketplace.json`, `.github/plugin/marketplace.json`, `.claude-plugin/marketplace.json` (PR). Top level: `name` (required, kebab-case, max 64), `owner` (required, `{ name, email? }`), `plugins` (required), `metadata` (`description`, `version`, `pluginRoot`). Plugin entry: `name` and `source` required; `source` is a relative path string or an object such as `{ "source": "github", "repo": "owner/repo", "ref": "v1.0.0", "path": "plugins/my-plugin" }` (a `url` type and an optional 40-char `sha` also exist); optional `description`, `version`, `author`, `homepage`, `repository`, `license`, `keywords`, `category`, `tags`, component fields and `strict` (default true) (PR).

```json
{
  "name": "my-marketplace",
  "owner": { "name": "Your Organization", "email": "plugins@example.com" },
  "metadata": { "description": "Curated plugins for our team", "version": "1.0.0" },
  "plugins": [
    { "name": "frontend-design", "version": "2.1.0", "source": "./plugins/frontend-design" }
  ]
}
```

Default marketplace on every surface: `awesome-copilot` (`github/awesome-copilot`) (PC, L). Plugin identifier: `PLUGIN-NAME@MARKETPLACE-NAME` (PC).

### Install commands (PR, L)

```bash
copilot plugin install plugin@marketplace      # from a registered marketplace
copilot plugin install owner/repo              # GitHub repository
copilot plugin install owner/repo:plugins/x    # subdirectory of a repository
copilot plugin install https://example.com/r.git
copilot plugin install ./my-plugin             # local path (cached copy)
copilot plugin marketplace add owner/repo      # also owner/repo#ref, URL, local path
copilot plugin marketplace list | browse NAME | update [NAME] | remove NAME [--force]
copilot plugin list [--json]
copilot plugin update [NAME] [--all]
copilot plugin enable NAME | disable NAME | uninstall NAME
```

`copilot plugins` is a legacy alias (PR). Verified installs use `--from-github <resource@revision> --descriptor-digest sha256:<x> --bundle-digest sha256:<y>` (L). Inside a session: `/plugin list|install|update|enable|disable|uninstall` and `/plugin marketplace <subcommand>` (VP, L). VS Code: Customize panel, "Chat: Manage Plugin Marketplaces", "Chat: Install Plugin from Source" (VI, VP). Cloud agent: plugins are enabled per repository in `.github/copilot/settings.json` (CL):

```json
{
  "extraKnownMarketplaces": { "MARKETPLACE-NAME": { "source": { "source": "github", "repo": "OWNER/REPOSITORY" } } },
  "enabledPlugins": { "PLUGIN-NAME@MARKETPLACE-NAME": true }
}
```

## 2. Skills

Locations, highest priority first (CR, L): project `.github/skills/`, `.agents/skills/`, `.claude/skills/` (also parent directories in a monorepo); personal `~/.copilot/skills/`, `~/.agents/skills/`; plugin `skills/`; `COPILOT_SKILLS_DIRS` (comma-separated) and directories added with `copilot skill add <directory>`; `--add-dir` roots; bundled built-ins; remote organization or enterprise skills. First found wins by `name`, so a plugin cannot override a project or personal skill (PR).

`SKILL.md` frontmatter supported by the CLI (CR, SK):

| Field | Notes |
| --- | --- |
| `name` | Required. Letters, numbers, hyphens, underscores, dots, colons, spaces; max 64. Colons allow namespaced names such as `my-plugin:search` |
| `description` | Required, max 1024 |
| `argument-hint` | Optional |
| `allowed-tools` | String or array; `"*"` for all |
| `user-invocable` | Default `true`. `false` hides the `/SKILL-NAME` command from users |
| `disable-model-invocation` | Default `false`. `true` makes the skill manual only |
| `license` | Optional |

Discovery and invocation: automatic by description, or `/SKILL-NAME`; `/skills list`, `/skills get NAME`, `/skills reload`, `/skills add DIR`; `copilot skill list --json` returns `{ name, description, source, path, enabled }` rows (CR, L). Two plugins with the same skill name coexist under plugin-qualified names (CR).

Hiding and scoping: `user-invocable: false`, `disable-model-invocation: true`, `copilot skill disable <name>`, the `disabledSkills` setting (repository `.github/copilot/settings.json` or user settings) and `ignoredSkillsLocations` (CR, CD). No per-path scoping field for skills appears in CR or SK (inference from absence).

Cloud agent reads project skills from `.github/skills`, `.claude/skills` or `.agents/skills` in the repository (CS).

## 3. Custom agents and subagents

File format: Markdown with YAML frontmatter, extension `.agent.md` (or `.md`). Agent ID is the path relative to the `agents` directory without extension, with directory separators replaced by `--` (for example `agents/team/reviewer.agent.md` becomes `team--reviewer`) (CR, CA).

Locations by priority (CR, PR): `~/.copilot/agents/` (user, highest), `<project>/.github/agents/` (cwd up to the git root), `<project>/.claude/agents/`, `--add-dir` roots, plugin agents (`com.github.copilot/agents/` in Agent Plugins 1.0, `agents/` in the legacy format), then remote organization or enterprise agents. First found wins by ID. Organization and enterprise agents live in the `agents/` directory of a `.github` or `.github-private` repository (CG).

Frontmatter (CR, CA, CH):

| Field | Notes |
| --- | --- |
| `description` | Required |
| `name` | Display name |
| `tools` | Default `["*"]`. Aliases: `execute`, `read`, `edit`, `search`, `agent`, `web`, `todo` |
| `model`, `models`, `modelPolicy`, `reasoningEffort` | CLI model controls (`modelPolicy`: `preferred` or `required`) |
| `infer` | Default `true` in the CLI; marked retired in the cross-surface reference |
| `disable-model-invocation`, `user-invocable` | Cross-surface visibility controls |
| `target` | `vscode` or `github-copilot` |
| `mcp-servers` | Agent-scoped MCP servers, same schema as `~/.copilot/mcp-config.json`; not used in VS Code |
| `include-custom-instructions` | Default `false`: subagents do not receive repository instruction files otherwise |
| `strict-tools-list` | CLI |
| `hooks` | Agent-scoped hooks (HR labels them Copilot CLI only; VH also describes them for VS Code Copilot sessions) |
| `sidekick` | CLI: `triggers`, `behavior`, `maxSendsPerTurn` |
| `metadata` | Free-form |

Prompt body limit: 30,000 characters. VS Code only fields `argument-hint` and `handoffs` are ignored by the cloud agent (CA).

```markdown
---
name: my-agent
description: Helps with specific tasks
tools: ["bash", "edit", "view"]
---
You are a focused specialist.
```

Invocation (CH, L): `/agent` picker; naming the agent in a prompt; inference from `description`; `copilot --agent security-auditor --prompt "<task>"`. The model delegates through the `task` tool; related tools are `list_agents`, `read_agent`, `write_agent` (CR). Built-in agents: `code-review`, `explore`, `general-purpose`, `research`, `rubber-duck`, `security-review`, `task` (CR).

Limits (CR): nesting depth and concurrency are configurable (`subagents.maxDepth`, `subagents.maxConcurrency`, env `COPILOT_SUBAGENT_MAX_DEPTH`, `COPILOT_SUBAGENT_MAX_CONCURRENT`). The docs disagree on defaults: one table gives depth 6 and plan-based concurrency (2 to 32), the environment variable table gives depth 4 and concurrency 32.

## 4. Hooks

### Config files and load order

Hooks are JSON files. All sources are combined and every entry for an event runs (HR):

| Source | Location | Surfaces |
| --- | --- | --- |
| Policy | `/etc/github-copilot/policy.d/*.json` (Linux, macOS), `C:\ProgramData\GitHub\Copilot\policy.d\*.json`, registry `HKLM\Software\Policies\GitHub\Copilot` | CLI, VS Code |
| User | `~/.copilot/hooks/*.json` (`$COPILOT_HOME/hooks/`), inline `hooks` in `~/.copilot/settings.json` | CLI, VS Code |
| Repository | `.github/hooks/*.json`; inline `hooks` in `.github/copilot/settings.json`, `settings.local.json`, `.claude/settings.json`, `.claude/settings.local.json` | CLI, VS Code; cloud agent reads only `.github/hooks/*.json` |
| Plugin | Agent Plugins: `com.github.copilot/hooks/hooks.json`. Legacy: `hooks.json` or `hooks/hooks.json`. Claude format: `hooks/hooks.json` | CLI, VS Code |
| Agent | `hooks` in custom agent frontmatter | HR labels it Copilot CLI only; VH describes it for Copilot sessions in VS Code when every folder is trusted |

File format (HR, HH):

```json
{
  "version": 1,
  "hooks": {
    "preToolUse": [
      { "type": "command", "bash": "./scripts/check.sh", "powershell": "./scripts/check.ps1",
        "cwd": ".", "env": { "MODE": "strict" }, "timeoutSec": 30, "matcher": "bash|edit" }
    ]
  }
}
```

Entry fields: `type` (`command` default, `http`, `prompt`), `bash`, `powershell`, `command` (cross-platform fallback), `exec` plus `args` (CLI only, no shell), `cwd` (relative to the repository root, or absolute), `env`, `timeoutSec` (default 30, alias `timeout`), `matcher`. HTTP hooks: `url` (https, or localhost with `COPILOT_HOOK_ALLOW_LOCALHOST=1`), `headers`, `allowedEnvVars`. Prompt hooks: only `sessionStart`, new interactive CLI sessions. Top-level `disableAllHooks` is supported (HR).

### Events and stdin payload

Common camelCase fields: `sessionId`, `timestamp` (ms), `cwd`. Hooks fired inside a subagent add `agentId`, `agentType`, `parentAgentId` (HR).

| Event | Extra stdin fields | stdout JSON honored |
| --- | --- | --- |
| `sessionStart` | `source` (`startup`, `resume`, `new`), `initialPrompt` | `additionalContext` |
| `sessionEnd` | `reason` (`complete`, `error`, `abort`, `timeout`, `user_exit`) | none |
| `userPromptSubmitted` | `prompt` | none from config-file hooks (`modifiedPrompt` is SDK only) |
| `userPromptTransformed` | `prompt`, `transformedPrompt` | `modifiedTransformedPrompt` |
| `preToolUse` | `toolName`, `toolArgs` | `permissionDecision` (`allow`, `deny`, `ask`), `permissionDecisionReason`, `modifiedArgs` |
| `postToolUse` | `toolName`, `toolArgs`, `toolResult { resultType, textResultForLlm }` | `modifiedResult`, `additionalContext` |
| `postToolUseFailure` | `toolName`, `toolArgs`, `error` | `additionalContext` (also through exit 2) |
| `permissionRequest` | `toolName`, `toolInput` | `behavior` (`allow`, `deny`), `message`, `interrupt` |
| `agentStop` | `transcriptPath`, `stopReason`, `stop_hook_active` | `decision` (`block`, `allow`), `reason` |
| `subagentStart` | `transcriptPath`, `agentName`, `agentDisplayName`, `agentDescription` | `additionalContext` (cannot block) |
| `subagentStop` | `transcriptPath`, `agentId`, `agentType`, `agentName`, `response`, `stopReason` | `decision`, `reason`, `modifiedResponse` |
| `preCompact` | `transcriptPath`, `trigger` (`manual`, `auto`), `customInstructions` | none |
| `errorOccurred` | `error { message, name, stack }`, `errorContext`, `recoverable` | none |
| `notification` | `message`, `title`, `notification_type` | `additionalContext` |

PascalCase aliases (`SessionStart`, `SessionEnd`, `UserPromptSubmit`, `PreToolUse`, `PostToolUse`, `PostToolUseFailure`, `Stop`, `SubagentStop`, `ErrorOccurred`, `PreCompact`, `PermissionRequest`, `Notification`) select a snake_case payload (`hook_event_name`, `session_id`, `tool_name`, `tool_input`, `transcript_path`) and, for `PreToolUse`, Claude matcher semantics and Claude tool names (`Bash`, `Read`, `Write`, `Edit`, `Grep`, `Glob`, `WebFetch`, `Task`) (HR).

Matchers are regular expressions anchored as `^(?:PATTERN)$` against `toolName` (`preToolUse`, `postToolUse`, `permissionRequest`), `notification_type`, `trigger` (`preCompact`) or `agentName` (`subagentStart`). Runtime tool names include `bash`, `powershell`, `view`, `create`, `edit`, `glob`, `grep`, `task`, `web_fetch`, `ask_user` (HR).

### Blocking and modifying

| Exit code | Meaning (HR) |
| --- | --- |
| 0 | Success. stdout is parsed as one JSON document |
| 2 | Deny for `preToolUse` and `permissionRequest` (wins even if stdout says allow); context for `postToolUseFailure`; warning elsewhere |
| Other non-zero | Logged and skipped (fail-open). Exception: command `preToolUse` hooks are fail-closed and deny with "Denied by preToolUse hook (hook errored)" |
| Timeout | Always fail-open, including `preToolUse` and policy hooks |

Other rules (HR): any `deny` from any `preToolUse` hook blocks the tool; `ask` is treated as deny in the cloud agent and in CLI autopilot; HTTP `preToolUse` hooks are fail-open; `agentStop` and `subagentStop` blocks are capped by a runaway guard after 8 consecutive blocks; progress lines `{"type":"progress","message":"<text>","temporary":true}` on stdout are stripped; output cap is 10 MiB.

### Environment

Hook processes get the entry's `env`. Documented variables: `COPILOT_PLUGIN_DATA` (writable plugin data directory), `COPILOT_HOME`, `COPILOT_HOOK_ALLOW_LOCALHOST` (HR). The VS Code reference adds the `${PLUGIN_ROOT}` token and `PLUGIN_ROOT` variable for plugin hook commands (`${CLAUDE_PLUGIN_ROOT}` and `CLAUDE_PLUGIN_ROOT` for Claude-format plugins) (VP):

```json
{ "version": 1, "hooks": { "preToolUse": [
  { "type": "command", "command": "node \"${PLUGIN_ROOT}/scripts/review-tool-copilot.cjs\"", "timeoutSec": 10 }
] } }
```

In `-p` prompt mode, repository hooks load only in a trusted folder, with `COPILOT_ALLOW_ALL=true`, or with `GITHUB_COPILOT_PROMPT_MODE_REPO_HOOKS=true` (CR, L).

### Differences between surfaces

| Topic | Copilot CLI | VS Code | Cloud agent |
| --- | --- | --- | --- |
| Hook sources | Policy, user, repository, plugin, agent frontmatter (HR) | Same harness and format; `chat.useHooks=false` disables repository and agent hooks only, repository hooks need a trusted folder (VH) | Only `.github/hooks/*.json` in the cloned repository (HR) |
| Shell keys | `bash`, `powershell`, `command`, `exec` plus `args` (HR) | Same four forms (VH) | Only `bash` (or `command`) (HR) |
| Working directory | `cwd` field, relative to the repository root or absolute (HR) | Same field (VH) | `/workspace` when a repository is cloned, otherwise `/root` (HR) |
| Events | All 14 (HR) | VH lists `sessionStart`, `userPromptSubmitted`, `preToolUse`, `postToolUse`, `preCompact`, `subagentStart`, `subagentStop`, `agentStop`, `sessionEnd` and defers to HR for the full list | `notification` never fires, `permissionRequest` not applicable, `preCompact` only `auto`, `sessionStart` once as `new`, `sessionEnd` reasons `complete`, `error`, `timeout`, prompt hooks may not fire |
| `ask` decision | Prompts the user; treated as deny in autopilot (HR) | Needs an interactive approval flow; do not assume it pauses an unattended session (VH) | Treated as deny (HR) |
| Environment | Local user environment | Local user environment | `GITHUB_COPILOT_API_TOKEN`, `GITHUB_COPILOT_GIT_TOKEN`, `COPILOT_AGENT_PROMPT`, `HOME=/root`, no `GITHUB_TOKEN`, restricted network, ephemeral disk |
| Plugin inventory | `copilot plugin` | Separate inventory for the Customizations editor and for `/plugin` (VP) | Repository `enabledPlugins` (CL) |

Managed restrictions: `strictPluginOnlyCustomization` blocks standalone user and repository hooks but keeps plugin hooks; `allowManagedHooksOnly` keeps only managed hooks and hooks of plugins required by managed `enabledPlugins` (HR).

## 5. MCP servers

A plugin registers MCP servers with a root `mcp.json` (Agent Plugins 1.0; must declare `$schema` `https://agent-plugins.org/schemas/1.0.0/mcp.schema.json`; transports `stdio`, `streamable-http`, `sse`) or, in the legacy format, `.mcp.json`, `.github/mcp.json` or the `mcpServers` manifest field (PR, PH):

```json
{
  "$schema": "https://agent-plugins.org/schemas/1.0.0/mcp.schema.json",
  "mcpServers": {
    "local-validator": {
      "type": "stdio",
      "command": "node",
      "args": ["${PLUGIN_ROOT}/server/index.js"],
      "cwd": "${PLUGIN_ROOT}",
      "env": { "DATA_DIR": "${PLUGIN_DATA}/validator" }
    },
    "deployment-api": { "type": "streamable-http", "url": "https://deploy.example.com/mcp" }
  }
}
```

Spec constraint: `command` must be a single token, either a bare executable name or a plugin-relative path starting with `./`; clients must not expand placeholders in `command`; a bundled executable must use the plugin-relative form; omitted `cwd` defaults to the plugin root (AP section 7.2).

Other MCP sources (CR, CD, L): user `~/.copilot/mcp-config.json` (top-level `mcpServers`), workspace `.mcp.json` and `.github/mcp.json` (cwd up to the git root, trusted folder required), `--additional-mcp-config <json|@file>`. Priority, highest first: `--additional-mcp-config`, plugin servers, workspace, user file. Server fields: `command`, `args`, `tools` (`["*"]`), `env` (`$VAR`, `${VAR}`, `${VAR:-default}`), `cwd`, `timeout` (ms, default 30000), `type` (`local` or `stdio`, `http` or `streamable-http`, `sse`). VS Code `.vscode/mcp.json` uses a `servers` key and must be remapped to `mcpServers` for the CLI (CR). A plugin agent can also scope a server to itself with `mcp-servers` frontmatter (PR). CLI management: `copilot mcp list|get|add|remove|enable|disable` (L).

## 6. Instruction files

The CLI loads and merges (CR, CI): `AGENTS.md`, `CLAUDE.md`, `GEMINI.md` (git root and cwd), `.github/copilot-instructions.md`, `.github/instructions/**/*.instructions.md`, `.claude/rules/**/*.md`, `~/.copilot/copilot-instructions.md`, `~/.copilot/instructions/**/*.instructions.md`, and directories in `COPILOT_CUSTOM_INSTRUCTIONS_DIRS`. Scoped files use frontmatter `applyTo` (or `paths`) plus `description`. `@path` imports work in `AGENTS.md`, `CLAUDE.md` and `.github/copilot-instructions.md`. `copilot init` or `/init` writes `.github/copilot-instructions.md`. `--no-custom-instructions` disables loading (L).

How a plugin contributes always-on context:

1. Plugin rules in `com.github.copilot/rules/` (PR, VP). `copilot instruction list --json` reports "plugin-contributed instructions" with `{ id, label, description?, location, type, sourcePath, defaultDisabled, applyTo? }` (CR). The file format and extension of plugin rules are UNVERIFIED.
2. A `sessionStart` hook that returns `{ "additionalContext": "<text>" }` (HR).
3. A `subagentStart` hook returning `additionalContext`, which is prepended to the subagent's first message (HR).

Subagents receive repository instructions only with `include-custom-instructions: true`; the built-in `general-purpose` agent receives them, `explore`, `task` and `code-review` do not (CR).

## 7. Executables and plugin root variables

| Variable | Where it works | Source |
| --- | --- | --- |
| `${PLUGIN_ROOT}`, `${PLUGIN_DATA}` | Expanded in stdio MCP `args`, `env` values and `cwd`; also set as `PLUGIN_ROOT` and `PLUGIN_DATA` in the server process | PR, AP |
| `${COPILOT_PLUGIN_DATA}`, `${CLAUDE_PLUGIN_DATA}` | Aliases of `${PLUGIN_DATA}` | PR |
| `${PLUGIN_ROOT}`, `${CLAUDE_PLUGIN_ROOT}`, `${COPILOT_PLUGIN_ROOT}` | `mcp-servers` frontmatter of a plugin-shipped agent (not `${PLUGIN_DATA}`) | PR |
| `${PLUGIN_ROOT}` | LSP `bash`, `powershell`, `cwd` | PR |
| `${PLUGIN_ROOT}` and `PLUGIN_ROOT` | Plugin hook commands (documented for the shared harness by VS Code) | VP |
| `$COPILOT_PLUGIN_DATA` | Writable data directory for plugin hooks, also inside the sandbox | HR |

`PLUGIN_DATA` resolves to a per-plugin persistent directory under `~/.copilot/plugin-data/` and survives plugin updates (PR, CD, AP). Remote MCP server values are passed literally (PR). Inference from absence in PR, PH and AP (not a documented statement): there is no `bin/` directory that is added to `PATH` and no install-time script, so a plugin calls a bundled binary through a plugin-relative `command` (`./bin/asdd`) or a path built from `${PLUGIN_ROOT}`, and per-platform binaries must ship inside the plugin or already be on `PATH`.

## 8. Distribution and testing

Local development flow (PH, PR, L):

```bash
copilot --plugin-dir ./my-plugin plugin list   # load without installing; listed under "External Plugins (via --plugin-dir)"
copilot --plugin-dir ./my-plugin               # session with the plugin loaded (flag is repeatable)
copilot plugin install ./my-plugin             # cached install; re-run after every change
copilot plugin list                            # or /plugin list, /agent, /skills list, /env
copilot plugin uninstall my-plugin             # uses the manifest name
```

`/env` shows loaded instructions, MCP servers, skills, agents, hooks, plugins, LSPs and extensions (L). VS Code development: the experimental setting `chat.pluginLocations` maps a local plugin directory to `true`, and `chat.plugins.marketplaces` registers marketplaces (VP).

Validation: `copilot plugin validate` does not exist in 1.0.107 (observed: `error: unrecognized subcommand 'validate'`) (L). Use `copilot plugin list --json` (rows `{ name, marketplace?, version?, enabled, source, installedFrom? }`), `copilot skill list --json`, `copilot instruction list --json`, `copilot mcp list` and `/env` as load checks (PR, CR, L), and validate `plugin.json` against the published Agent Plugins JSON schema.

Distribution: publish a repository with `marketplace.json` and let users run `copilot plugin marketplace add owner/repo`, or install directly with `owner/repo[:path]`. First-party `awesome-copilot` plugins auto-update at session start (disable with `autoUpdate: false` or `COPILOT_AUTO_UPDATE=false`). Teams can pin plugins per repository with `enabledPlugins` and `extraKnownMarketplaces` in `.github/copilot/settings.json`; a plugin enabled only that way installs and activates only in that repository (PR, CL).

On disk (PR, CD, L): installed plugins in `~/.copilot/installed-plugins/MARKETPLACE/PLUGIN-NAME` and `~/.copilot/installed-plugins/_direct/SOURCE-ID/`; plugin data in `~/.copilot/plugin-data/`; marketplace cache in `~/.cache/copilot/marketplaces/` (Linux) or `~/Library/Caches/copilot/marketplaces/` (macOS).

## 9. Filesystem discovery (for `harness-discovery`)

Binary: `copilot` on `PATH`. Installed here as the npm global package `@github/copilot` (loader `npm-loader.js`, native binary in `@github/copilot-<platform>-<arch>`). `copilot --version` prints `GitHub Copilot CLI 1.0.107.` (L).

| Item | Path |
| --- | --- |
| Config home | `~/.copilot` on all platforms (`%USERPROFILE%\.copilot` on Windows); override with `COPILOT_HOME` (CD, HR) |
| Cache | Linux `$XDG_CACHE_HOME/copilot` or `~/.cache/copilot`; macOS `~/Library/Caches/copilot`; Windows `%LOCALAPPDATA%/copilot`; override `COPILOT_CACHE_HOME` (CD) |
| User settings | `~/.copilot/settings.json` (JSONC); `~/.copilot/config.json` is auto-managed state and includes authentication, do not read it (CD) |
| Agents | `~/.copilot/agents/`, `<repo>/.github/agents/`, `<repo>/.claude/agents/` (CR) |
| Skills | `~/.copilot/skills/`, `~/.agents/skills/`, `<repo>/.github/skills/`, `<repo>/.agents/skills/`, `<repo>/.claude/skills/` (CR) |
| Hooks | `~/.copilot/hooks/*.json`, `<repo>/.github/hooks/*.json`, inline in settings files (HR) |
| MCP | `~/.copilot/mcp-config.json`, `<repo>/.mcp.json`, `<repo>/.github/mcp.json` (CR) |
| Instructions | `~/.copilot/copilot-instructions.md`, `~/.copilot/instructions/`, `<repo>/.github/copilot-instructions.md`, `<repo>/AGENTS.md` (CR) |
| Plugins | `~/.copilot/installed-plugins/`, `~/.copilot/plugin-data/` (PR) |
| Repository settings | `<repo>/.github/copilot/settings.json`, `settings.local.json` (CD) |
| Policy | `/etc/github-copilot/policy.d/*.json`; `C:\ProgramData\GitHub\Copilot\policy.d\*.json` (HR) |
| Logs and sessions | `~/.copilot/logs/`, `~/.copilot/session-state/<uuid>/`, `~/.copilot/session-store.db` (CD, L) |

Observed in `~/.copilot` on this machine (names only): `config.json`, `copilot-instructions.md`, `hooks/`, `ide/`, `installed-plugins/` (empty), `logs/`, `mcp-config.json`, `session-state/`, `session-store.db`, `settings.json.lock`, `skills/` (L). The docs also list `agents/`, `extensions/`, `instructions/`, `lsp-config.json`, `mcp-oauth-config/`, `mcp-secrets/`, `permissions-config.json`, `plugin-data/`, `providers.json` (CD).

Machine-readable probes that need no file parsing: `copilot plugin list --json`, `copilot skill list --json`, `copilot instruction list --json`, `copilot mcp list` (L).

## 10. Capability summary

| Capability | Status | Evidence |
| --- | --- | --- |
| Subagents | Yes | `task` tool, custom `*.agent.md` agents, seven built-in agents, `/agent`, `--agent` (CR, L) |
| Parallel execution | Yes | `/fleet` and `--fleet` ("parallel subagent orchestration"), concurrency limits by plan (FL, CR, L) |
| Skills | Yes | `SKILL.md` in project, user and plugin locations; `copilot skill` (CR, L) |
| Native hooks | Yes | 14 events, command, HTTP and prompt types, blocking through `preToolUse` (HR) |
| MCP | Yes | stdio, http, sse; plugin `mcp.json`; `copilot mcp` (PR, CR, L) |
| Worktree isolation | Yes (CLI) | `-w, --worktree[=NAME]` creates or reuses a worktree under `<repo>.worktrees/`; `/worktree`, `/fork worktree`, `/new worktree`, `/move` (CR, L) |
| Background execution | Yes | Background agents and shell commands, `/tasks`, `read_agent`, notification types `agent_completed` and `agent_idle`, `/delegate` hands the session to the cloud agent (CR, HR, L) |
| Headless mode | Yes | `-p/--prompt`, `--output-format` (`text` or `json`), `--autopilot`, `--acp` (L) |

## Implications for A-SDD packaging

- Ship Agent Plugins 1.0: `plugin.json` with `$schema`, `skills/asdd/SKILL.md`, `mcp.json`, and Copilot-only parts under `com.github.copilot/` (`agents/asdd-orchestrator.agent.md`, `hooks/hooks.json`, optional `rules/`).
- Register the MCP server with a plugin-relative `command` (for example `./bin/asdd` with `args: ["mcp"]`) or a bare `asdd` resolved from `PATH`; use `${PLUGIN_DATA}` for state.
- Use `preToolUse` with exit code 2 or `permissionDecision: "deny"` for gates. Keep hooks fast: a crashed `preToolUse` command hook denies the tool call, a timed-out one lets it through.
- For the cloud agent, also commit `.github/hooks/*.json` with `bash` keys, because the sandbox only reads repository hook files.

## UNVERIFIED

- File format and extension of plugin rules in `com.github.copilot/rules/` (the directory is documented, the content format is not).
- `${PLUGIN_ROOT}` expansion in hook commands on the CLI: documented in the VS Code reference for the shared harness, not restated in the CLI hooks reference, not executed here.
- Whether hooks and agents of a plugin enabled through repository `enabledPlugins` run inside the cloud agent sandbox. The hooks reference says the sandbox has no installed plugins and does not load `settings.json`; the cloud agent settings page says `.github/copilot/settings.json` enables plugins.
- Subagent depth and concurrency defaults (two tables in the command reference disagree).
- Windows and macOS behavior in general: only Linux was observed locally; other paths come from the docs.
- End-to-end behavior: no plugin was installed and no hook, agent or MCP server from a plugin was executed.
