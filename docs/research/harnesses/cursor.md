# Cursor (Grok Build): plugin and extension format fact sheet

Verified on 2026-12-14 against Cursor 3.32.25 (desktop app, commit `d3b7354f`, Linux x64), the local agent CLI `grok 2.0.13 (c886b8920efa, public 1.0.104) [unified]` (what `cursor-agent`, `agent` and `grok` resolve to on this machine) and the official docs at cursor.com/docs, which redirect to docs.grok.com/build.

Method: read-only. Local facts come from `--help` output, `cursor-agent plugin validate`, `cursor-agent inspect --json` and names-only directory listings. Doc facts come from the official pages fetched as Markdown. No plugin was installed and no hook was run from a test plugin. Anything not confirmed is marked UNVERIFIED and listed again at the end.

## Source keys

| Key | Source |
| --- | --- |
| PL | https://cursor.com/docs/plugins (redirects to https://docs.grok.com/build/agents-window/plugins) |
| PF | https://cursor.com/docs/reference/plugins (redirects to https://docs.grok.com/build/agents-window/reference/plugins) |
| HK | https://cursor.com/docs/hooks (redirects to https://docs.grok.com/build/agents-window/hooks) |
| TH | https://docs.grok.com/build/agents-window/reference/third-party-hooks |
| SK | https://cursor.com/docs/skills (redirects to https://docs.grok.com/build/agents-window/skills) |
| SA | https://cursor.com/docs/subagents (redirects to https://docs.grok.com/build/agents-window/subagents) |
| RU | https://cursor.com/docs/rules (redirects to https://docs.grok.com/build/agents-window/rules) |
| MC | https://cursor.com/docs/mcp (redirects to https://docs.grok.com/build/agents-window/mcp) |
| CU | https://docs.grok.com/build/agents-window/customize-cursor |
| WT | https://docs.grok.com/build/agents-window/configuration/worktrees |
| TS | https://docs.grok.com/build/features/skills-plugins-marketplaces (Terminal UI) |
| TK | https://docs.grok.com/build/features/hooks (Terminal UI) |
| TA | https://docs.grok.com/build/features/subagents (Terminal UI) |
| TW | https://docs.grok.com/build/features/worktrees (Terminal UI) |
| TB | https://docs.grok.com/build/features/background-tasks (Terminal UI) |
| TR | https://docs.grok.com/build/features/project-rules (Terminal UI) |
| TM | https://docs.grok.com/build/features/mcp-servers (Terminal UI) |
| ST | https://docs.grok.com/build/settings/reference |
| CL | https://docs.grok.com/build/cli/reference and https://docs.grok.com/build/cli/headless-scripting |
| WN | https://docs.grok.com/build/whats-new |
| L | Local observation on this machine (commands and paths named inline) |

## Naming and surfaces (read this first)

The official docs now brand the product "Grok Build". There are three surfaces with different config roots:

| Surface | Command | Config root | Notes |
| --- | --- | --- | --- |
| Agents Window and editor (desktop app) | `cursor` | `.cursor/` and `~/.cursor/` | The format this sheet calls "Cursor" (PL, HK) |
| Legacy CLI | `cursor-agent` | Same as the editor, minus `~/.cursor/agents/` (CU) | Replaced by the unified CLI through `cursor-agent update --channel grok`; `--channel cursor` goes back (WN) |
| Terminal UI, unified CLI 2.x | `grok` | `.grok/` and `~/.grok/` (`GROK_HOME`), plus compatibility scanners for `.cursor/` and Claude Code directories (ST, TS) | Different hook format, rule loading and plugin locations |

Local state: `cursor`, `cursor-agent`, `agent` and `grok` are all in `~/.local/bin`. `cursor` is a shell shim around the desktop app (`cursor --version` prints `3.32.25`; `cursor --help` prints `Cursor 3.32.25` and a usage line for `grok-build`). `cursor-agent`, `agent` and `grok` are symlinks to `~/.grok/bin/agent-host`, so `cursor-agent --version` prints `grok 2.0.13 (c886b8920efa, public 1.0.104) [unified]` and its help is titled "Grok Build TUI" (L). On this machine the legacy `cursor-agent` no longer exists as a separate binary.

## 1. Plugin manifest

Two formats load in the app (PL, PF):

| Format | Manifest | Components |
| --- | --- | --- |
| Agent Plugins (open standard) | `plugin.json` at the plugin root, with `$schema` `https://agent-plugins.org/schemas/1.0.0/plugin.schema.json` | Skills and MCP servers only |
| Grok Build Plugin (the Cursor format) | `.cursor-plugin/plugin.json` | Skills, MCP servers, rules, agents, commands, hooks, variables |

Cursor manifest fields (PF): required `name` (lowercase kebab-case; alphanumerics, hyphens, periods; starts and ends alphanumeric). Optional `description`, `version`, `author` (`name`, `email`), `homepage`, `repository`, `license`, `keywords`, `logo` (relative path or URL), `rules`, `agents`, `skills`, `commands` (string or array), `hooks` (path or inline), `mcpServers` (path, inline or array; replaces `mcp.json` discovery), `variables` (JSON Schema of names; values are set in the dashboard under Plugins, Configure and substituted into `${VAR}`). Manifest paths must be relative, with no absolute paths or parent traversal (L, scaffold skill of the cached official `create-plugin` plugin).

Default discovery when the manifest omits a path (PF). A manifest field replaces folder discovery for that component:

| Component | Default location |
| --- | --- |
| Skills | `skills/<dir>/SKILL.md`; a root `SKILL.md` makes a single-skill plugin only when there is no `skills/` directory and no `skills` field |
| Rules | `rules/` (`.md`, `.mdc`, `.markdown`) |
| Agents | `agents/` (`.md`, `.mdc`, `.markdown`) |
| Commands | `commands/` (`.md`, `.mdc`, `.markdown`, `.txt`) |
| Hooks | `hooks/hooks.json` |
| MCP | `mcp.json` at the plugin root |

```text
my-plugin/
  .cursor-plugin/plugin.json
  rules/coding-standards.mdc
  skills/code-reviewer/SKILL.md
  agents/security-reviewer.md
  commands/deploy.md
  hooks/hooks.json
  mcp.json
  assets/logo.svg
  scripts/format-code.py
```

Real manifest from the official plugin cached at `~/.cursor/plugins/cache/cursor-public/continual-learning/<sha>/.cursor-plugin/plugin.json` (L, trimmed):

```json
{
  "name": "continual-learning",
  "displayName": "Continual Learning",
  "version": "1.0.0",
  "description": "Incrementally learns durable user preferences and workspace facts from transcript changes.",
  "author": { "name": "Cursor", "email": "plugins@cursor.com" },
  "license": "MIT",
  "logo": "assets/avatar.png",
  "keywords": ["continual-learning", "hooks"],
  "category": "developer-tools",
  "tags": ["automation", "memory"],
  "skills": "./skills/",
  "hooks": "./hooks/hooks.json"
}
```

Multi-harness pattern seen in a cached marketplace plugin (L): one repository carries `.claude-plugin/`, `.codex-plugin/` and `.cursor-plugin/` side by side, and the Cursor manifest points at a Cursor-specific hook file with `"hooks": "./hooks/hooks-cursor.json"`.

### Marketplace format

`.cursor-plugin/marketplace.json` at the repository root (PF): `name` (required, kebab-case), `owner` (required; `name`, optional `email`), `plugins` (required; file max 10 MB), `metadata` (`description`, `version`, `pluginRoot`). Entry: `name` (required), `source` (path string, or object with `path` and options), optional `description`, `version`, `author`, `homepage`, `repository`, `license`, `keywords`, `logo`, `category`, `tags`, and component fields. Resolution: read `<source>/.cursor-plugin/plugin.json`, merge with the entry (manifest wins), then run discovery.

```json
{
  "name": "my-marketplace",
  "owner": { "name": "Your Org", "email": "plugins@yourorg.com" },
  "metadata": { "description": "A collection of developer tool plugins" },
  "plugins": [ { "name": "plugin-one", "source": "plugin-one", "description": "First plugin" } ]
}
```

### Install

- App: Customize, then Install, at project or user scope; "From GitHub Repository" requires `.cursor-plugin/marketplace.json` (PL, SK).
- Official marketplace https://cursor.com/marketplace (manual review, open source only, submit at https://cursor.com/marketplace/publish); community directory https://cursor.directory; team marketplaces (Teams 1, Enterprise unlimited; install modes Default Off, Default On, Required) (PL).
- CLI (L, CL): `cursor-agent plugin install <SOURCE> [--trust]` where SOURCE is a git URL, `user/repo` or a local path, with optional `@ref` and `#subdir`; `plugin list [--json] [--available]`, `uninstall`, `update [NAME]`, `enable`, `disable`, `details NAME`, `validate [PATH]`, `tag [PATH]`, `marketplace list|add|remove|update`.
- Terminal UI plugin roots: `./.grok/plugins/`, `~/.grok/plugins/`, marketplace installs under `~/.grok/plugins/marketplaces/`, `[plugins] paths` in `~/.grok/config.toml`, and `--plugin-dir <PATH>` (TS).

## 2. Skills

| Scope | Agents Window and editor (SK) | Terminal UI (TS) |
| --- | --- | --- |
| Project | `.agents/skills/`, `.cursor/skills/` (also nested in any subdirectory, scoped to that subtree) | `./.grok/skills/` walked up to the repo root, plugin skills, `[skills] paths` |
| User | `~/.agents/skills/`, `~/.cursor/skills/` | `~/.grok/skills/`, `~/.agents/skills/` |
| Compatibility | `.claude/skills/`, `.codex/skills/`, `~/.claude/skills/`, `~/.codex/skills/` | Claude and `.cursor/` skills through the compat scanners (ST) |
| Plugin | `skills/<dir>/SKILL.md` (PF) | Enabled plugin `skills/` |

`~/.agents/skills/` is the only directory both surfaces read (SK). The skills root is walked recursively; identity is the folder containing `SKILL.md` (SK). Built-in app skills live in `~/.cursor/skills-cursor/` (for example `create-hook`, `create-rule`, `create-skill`, `create-subagent`) (L).

`SKILL.md` frontmatter:

| Field | Agents Window (SK) | Terminal UI (TS) |
| --- | --- | --- |
| `name` | Required; lowercase letters, numbers, hyphens; must match the folder name | Optional (folder name) |
| `description` | Required | Optional (first paragraph) |
| `paths` | Glob list or comma string; skill surfaces only for matching files (`globs` is a legacy alias) | Gitignore globs; hidden until a matching file is touched |
| `disable-model-invocation` | `true` makes it explicit `/skill-name` only | Same |
| `user-invocable` | Not listed | Default `true`; `false` hides it from the user and the model |
| `icon`, `color` | Custom Mode badge | Not listed |
| `metadata` | Free-form map | String map |
| `when-to-use`, `allowed-tools`, `argument-hint` | Not listed | Supported (`allowed-tools` does not grant or restrict tools) |

Discovery: skills are found at startup and offered to the agent by description; `/skill-name` invokes one manually; Customize, Skills lists them (SK). Hiding and scoping: `paths`, nested project directories, `disable-model-invocation: true`, and in the Terminal UI `user-invocable: false` or `[skills] disabled` (SK, TS, ST). Cloud Agents only get repository skills and synced `~/.cursor/skills/` (SK).

## 3. Custom agents and subagents

Format: one Markdown file per subagent with YAML frontmatter, extension `.md` (SA). Plugin agents live in `agents/` and may use `.md`, `.mdc` or `.markdown` with `name` and `description` (PF).

| Location | Loads in (SA) |
| --- | --- |
| `.cursor/agents/` | Editor, legacy CLI, Cloud Agents |
| `.claude/agents/`, `.grok/agents/` | Project compatibility |
| `~/.cursor/agents/` | Editor and self-hosted workers only (not the legacy CLI, not hosted Cloud Agents) |
| `~/.claude/agents/`, `~/.grok/agents/` | User compatibility |
| `.grok/agents/`, `~/.grok/agents/` | Terminal UI native location (TA) |

Project subagents win name conflicts, and `.cursor/` wins over `.claude/` and `.grok/` (SA).

| Field | Default | Meaning (SA) |
| --- | --- | --- |
| `name` | File name | Identifier; lowercase letters and hyphens |
| `description` | none | Used by the agent to decide delegation |
| `model` | `inherit` | `inherit` or a model ID, optionally with `[effort=high,context=300k]` style parameters |
| `readonly` | `false` | No file edits and no state-changing shell commands |
| `is_background` | `false` | Runs without blocking the parent |

```text
---
name: security-auditor
description: Security specialist. Use when implementing auth, payments, or handling sensitive data.
model: inherit
readonly: true
---
You are a security expert auditing code for vulnerabilities.
```

Invocation (SA): automatic delegation by description; explicit `/name` in the prompt; natural language mention; the parent uses the Task tool. Subagents start with a clean context and return one final message. Nesting: the main agent and its direct subagents can launch subagents, a second-level subagent cannot (since 2.5). Subagents inherit the parent's tools including MCP. Built-ins: Explore and Browser in the app; `general-purpose`, `explore`, `plan` in the Terminal UI (SA, TA). CLI flags: `--agent <NAME>` (name or definition file), `--agents <JSON>` (inline definitions), `--no-subagents` (L).

## 4. Hooks

Cursor hooks and Terminal UI hooks are different formats. "A hook written for one surface does not run on the other as-is" (HK).

### Agents Window (Cursor native)

Config: one `hooks.json` with `"version": 1` (HK).

| Source, by priority | Location |
| --- | --- |
| Enterprise | `/Library/Application Support/Cursor/hooks.json` (macOS), `/etc/cursor/hooks.json` (Linux, WSL), `C:\ProgramData\Cursor\hooks.json` (Windows) |
| Team | Dashboard, synced to `~/.cursor/managed/team_<team ID>/hooks/` |
| Project | `<project>/.cursor/hooks.json` (runs from the project root, in any trusted workspace) |
| User | `~/.cursor/hooks.json` (runs from `~/.cursor/`) |
| Plugin | `hooks/hooks.json` or the manifest `hooks` field; command hooks only |
| Claude Code | `.claude/settings.local.json`, `.claude/settings.json`, `~/.claude/settings.json` when third-party imports are on (default) (TH) |

Plugin `hooks/hooks.json`, adapted from PF and from the official `continual-learning` plugin (L). A project `.cursor/hooks.json` has the same shape with paths relative to the project root:

```json
{
  "version": 1,
  "hooks": {
    "beforeShellExecution": [
      { "command": "./scripts/validate-shell.sh", "matcher": "rm|curl|wget", "timeout": 10, "failClosed": true }
    ],
    "afterFileEdit": [{ "command": "./scripts/format-code.sh" }],
    "stop": [{ "command": "bun run ${CURSOR_PLUGIN_ROOT}/hooks/on-stop.ts", "loop_limit": 10 }]
  }
}
```

Entry options (HK): `command` (required; shell string, absolute or relative path), `type` (`command` default, or `prompt`), `timeout` (seconds), `loop_limit` (default 5), `failClosed` (default `false`), `matcher` (regex; empty or `*` matches all). Prompt hooks use `prompt`, optional `model`, and return `{ ok, reason }`. Files are watched and reloaded automatically.

Events (HK): agent `sessionStart`, `sessionEnd`, `preToolUse`, `postToolUse`, `postToolUseFailure`, `subagentStart`, `subagentStop`, `beforeShellExecution`, `afterShellExecution`, `beforeMCPExecution`, `afterMCPExecution`, `beforeReadFile`, `afterFileEdit`, `beforeSubmitPrompt`, `preCompact`, `stop`, `afterAgentResponse`, `afterAgentThought`; tab `beforeTabFileRead`, `afterTabFileEdit`; app `workspaceOpen`.

Common stdin fields: `conversation_id`, `generation_id`, `model`, `model_id`, `model_params`, `hook_event_name`, `cursor_version`, `workspace_roots`, `user_email`, `transcript_path` (HK).

| Event | Extra stdin fields | stdout JSON |
| --- | --- | --- |
| `sessionStart` | `session_id`, `is_background_agent`, `composer_mode` | `env`, `additional_context` (fire and forget, cannot block) |
| `sessionEnd` | `session_id`, `reason`, `duration_ms`, `is_background_agent`, `final_status`, `error_message` | none |
| `beforeSubmitPrompt` | `prompt`, `attachments` | `continue` (boolean), `user_message` |
| `preToolUse` | `tool_name`, `tool_input`, `tool_use_id`, `cwd`, `agent_message` | `permission` (`allow`, `deny`), `user_message`, `agent_message`, `updated_input` |
| `postToolUse` | `tool_name`, `tool_input`, `tool_output`, `tool_use_id`, `cwd`, `duration` | `updated_mcp_tool_output`, `additional_context` |
| `postToolUseFailure` | `tool_name`, `tool_input`, `tool_use_id`, `cwd`, `error_message`, `failure_type`, `duration`, `is_interrupt` | `additional_context` |
| `beforeShellExecution` | `command`, `cwd`, `sandbox` | `permission` (`allow`, `deny`, `ask`), `user_message`, `agent_message` |
| `afterShellExecution` | `command`, `output`, `duration`, `sandbox` | none |
| `beforeMCPExecution` | `tool_name`, `tool_input`, `mcp_server_name`, `url` or `command` | `permission`, `user_message`, `agent_message` |
| `afterMCPExecution` | `tool_name`, `tool_input`, `mcp_server_name`, `result_json`, `duration` | none |
| `beforeReadFile` | `file_path`, `content`, `attachments` | `permission`, `user_message` |
| `afterFileEdit` | `file_path`, `edits [{ old_string, new_string }]` | none |
| `subagentStart` | `subagent_id`, `subagent_type`, `task`, `parent_conversation_id`, `tool_call_id`, `subagent_model`, `is_parallel_worker`, `git_branch` | `permission` (`allow`, `deny`), `user_message` |
| `subagentStop` | `subagent_type`, `status`, `task`, `description`, `summary`, `duration_ms`, `message_count`, `tool_call_count`, `loop_count`, `modified_files`, `agent_transcript_path` | `followup_message` |
| `stop` | `status` (`completed`, `aborted`, `error`), `loop_count` | `followup_message` (auto-continues, bounded by `loop_limit`, default 5) |
| `preCompact` | `trigger`, `context_usage_percent`, `context_tokens`, `context_window_size`, `message_count`, `messages_to_compact`, `is_first_compaction` | `user_message` |
| `afterAgentResponse`, `afterAgentThought` | `text` (`duration_ms` for thoughts) | none |
| `workspaceOpen` | common fields only | `pluginPaths` (load plugins for this workspace) |

Blocking (HK): exit 0 uses the JSON output; exit 2 blocks (same as `permission: "deny"`); other exit codes, crashes and timeouts allow unless `failClosed: true`. For permission hooks (`beforeShellExecution`, `beforeMCPExecution`, `beforeReadFile`, `beforeTabFileRead`, `subagentStart`, `preToolUse`) invalid JSON blocks. Across sources `deny` beats `ask`, and `ask` beats `allow`. `preToolUse` accepts `ask` but does not enforce it. Claude Code style output (`hookSpecificOutput.permissionDecision`, `updatedInput`) is accepted as an equivalent (TH).

Matcher targets (HK): tool type for tool events (`Shell`, `Read`, `Write`, `Grep`, `Delete`, `Task`, MCP as `MCP:<tool_name>`); subagent type for subagent events (`generalPurpose`, `explore`, `shell`); full command text for shell events.

Environment (HK): `CURSOR_PROJECT_DIR`, `CURSOR_VERSION`, `CURSOR_USER_EMAIL`, `CURSOR_TRANSCRIPT_PATH`, `CURSOR_CODE_REMOTE`, `CLAUDE_PROJECT_DIR` (alias), and `CURSOR_PLUGIN_ROOT` for plugin hooks. `sessionStart` output `env` is passed to later hooks of that session. Plugin hooks run from the plugin install directory, except `stop` and `subagentStop`, which run from the workspace root, so reference scripts through `CURSOR_PLUGIN_ROOT`.

Cloud Agents run command hooks from the repository `.cursor/hooks.json` only (plus team and enterprise hooks on Enterprise); not supported there: `sessionStart`, `sessionEnd`, MCP hooks, tab hooks, `workspaceOpen`, prompt hooks (HK).

### Terminal UI (`grok`)

Config: many JSON files in `~/.grok/hooks/*.json` and `<project>/.grok/hooks/*.json` (project hooks need `/hooks-trust` or `--trust`); Claude Code `.claude/settings.json` and Cursor `.cursor/hooks.json` are read for compatibility (TK).

```json
{
  "hooks": {
    "PreToolUse": [
      { "matcher": "Bash", "hooks": [{ "type": "command", "command": "bin/safety-check.sh", "timeout": 10 }] }
    ]
  }
}
```

Events (TK): `SessionStart`, `SessionEnd`, `UserPromptSubmit`, `PreToolUse`, `PostToolUse`, `PostToolUseFailure`, `PermissionDenied`, `Stop`, `StopFailure`, `Notification`, `SubagentStart`, `SubagentStop`, `PreCompact`, `PostCompact`. Types: `command` or `http`. stdin JSON: `hookEventName`, `sessionId`, `cwd`, `workspaceRoot`, plus `toolName` and `toolInput` for tool events. Environment: `GROK_HOOK_EVENT`, `GROK_HOOK_NAME`, `GROK_SESSION_ID`, `GROK_WORKSPACE_ROOT`, and for plugin hooks `GROK_PLUGIN_ROOT`, `GROK_PLUGIN_DATA` (TK, TS). Only `PreToolUse` and `UserPromptSubmit` can block: exit 2, or stdout `{ "decision": "deny", "reason": "<text>" }` (`"block"` for prompts). Everything else is fail-open unless `"failClosed": true`. Passive events ignore stdout. Default timeouts: 600 s for `PostToolUse`, `Stop`, `SubagentStop`; 30 s for `UserPromptSubmit`; 1.5 s for `SessionEnd`; 5 s otherwise (TK).

Local observation that contradicts a plain reading of TK: `cursor-agent inspect --json` on this machine reports the `~/.cursor/hooks.json` entries as loaded but adds the load error "this Cursor hook won't run, because `[features] cursor_hook_entries` is off, so Grok runs none of Cursor's own entries" (L). So with the default config of grok 2.0.13 the unified CLI does not execute `.cursor/hooks.json` hooks.

## 5. MCP servers

Plugin registration (PF, PL): `mcp.json` at the plugin root for both formats, or the manifest `mcpServers` field (path, inline object or array). Plugin servers appear as `plugin-<plugin>-<server>`.

```json
{
  "mcpServers": {
    "code-review": { "type": "stdio", "command": "./bin/code-review", "cwd": "${CURSOR_PLUGIN_ROOT}" },
    "postgres": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-postgres"],
      "env": { "POSTGRES_CONNECTION_STRING": "${POSTGRES_URL}" }
    },
    "remote": { "type": "http", "url": "https://mcp.example.com/mcp" }
  }
}
```

`${POSTGRES_URL}` is a plugin variable declared under `variables`, not a shell variable (PF). Real official examples in the local cache use `{ "command": "<bare-binary>", "args": [], "env": {} }` and `{ "type": "http", "url": "https://<host>/mcp" }` (L).

User and project config (MC): `.cursor/mcp.json` (project) and `~/.cursor/mcp.json` (global), top-level `mcpServers`; stdio fields `command`, `args`, `env`, `envFile`; remote fields `url`, `headers`, optional static OAuth `auth`. Interpolation in `command`, `args`, `env`, `url`, `headers`: `${env:NAME}`, `${userHome}`, `${workspaceFolder}`, `${workspaceFolderBasename}`. Hosted Cloud Agents ignore `~/.cursor/mcp.json` and use servers configured in the web app. Other entry points: `cursor --add-mcp <json>` (L) and the deeplink `cursor://anysphere.cursor-deeplink/mcp/install?name=$NAME&config=$BASE64_ENCODED_CONFIG` (PF).

Terminal UI (TM, ST): `[mcp_servers.<name>]` in `~/.grok/config.toml` or project `.grok/config.toml`; `grok mcp add|list|remove|doctor`; tools are namespaced `<server>__<tool>`; `${VAR}` and `${VAR:-default}` expansion; also loads `~/.claude.json`, `.cursor/mcp.json` and project `.mcp.json` at lower priority.

## 6. Instruction files

| Mechanism | Agents Window (RU) | Terminal UI (TR, RU) |
| --- | --- | --- |
| Project rules | `.cursor/rules/**/*.mdc` only; plain `.md` there is ignored | Every `*.md` in `.grok/rules/`; plain `*.md` directly in `.cursor/rules/` and `.claude/rules/`; `.mdc` is not read |
| Activation | Four types driven by frontmatter | Every loaded rule applies to every session; frontmatter is stripped |
| `AGENTS.md` | Project root and nested subdirectories, combined with parents | `AGENTS.md`, `Agents.md`, `AGENT.md`, `CLAUDE.md`, `CLAUDE.local.md` from the repo root down to cwd, plus global rules in `~/.grok/` |
| User rules | Customize, Rules (stored in settings, not on disk) (RU, SK) | `~/.grok/rules/` (L, seen in `inspect`) |
| One-off | Not applicable | `--rules "<text>"`, `--system-prompt-override` |

`.mdc` frontmatter (RU):

| `alwaysApply` | `description` | `globs` | Behavior |
| --- | --- | --- | --- |
| `true` | ignored | ignored | Always included |
| `false` | any | provided | Auto-attached when a matching file is in context |
| `false` | provided | omitted | Agent pulls it in when relevant |
| `false` | omitted | omitted | Only when `@`-mentioned |

```text
---
description: Prefer const over let for variables that are never reassigned
alwaysApply: true
---
prefer-const: Always use `const` for variables that are never reassigned.
```

How a plugin contributes always-on context in the app: a `rules/*.mdc` file with `alwaysApply: true` (PF), or a `sessionStart` hook returning `additional_context` (HK). Rule content is passed as written; an `@file` mention is not inlined (RU). In the Terminal UI, plugins are documented to add skills, agents, hooks, MCP and LSP servers, not rules (TS), and passive hook stdout is ignored (TK), so plugin-driven always-on context there is UNVERIFIED; use `AGENTS.md`. Local discrepancy: `inspect` lists `~/.cursor/rules/*.mdc` as global rules although TR says `.mdc` files are not loaded (L).

## 7. Executables and plugin root variables

| Variable | Where | Source |
| --- | --- | --- |
| `${CURSOR_PLUGIN_ROOT}`, `${CLAUDE_PLUGIN_ROOT}` | Expanded in plugin MCP `command`, `args`, `env` values and `cwd` | PF |
| `${PLUGIN_ROOT}`, `${PLUGIN_DATA}` (Agent Plugins standard) | NOT expanded by Cursor | PL, PF |
| `CURSOR_PLUGIN_ROOT` (environment) | Plugin hook processes | HK |
| `${CURSOR_PLUGIN_ROOT}` inside a hook `command` string | Used by the official `continual-learning` plugin: `"bun run ${CURSOR_PLUGIN_ROOT}/hooks/continual-learning-stop.ts"` | L |
| `${CLAUDE_PLUGIN_ROOT}` inside Claude-format plugin hooks | Used by cached marketplace plugins that ship Claude-format `hooks/hooks.json` | L |
| `${VAR}` plugin variables | Declared in `variables`, values set in the dashboard | PF |
| `GROK_PLUGIN_ROOT`, `GROK_PLUGIN_DATA` | Terminal UI plugin hook processes | TS |
| `CURSOR_PROJECT_DIR`, `CLAUDE_PROJECT_DIR` | Workspace root for every hook | HK |

There is no documented `bin/` directory that is added to `PATH` and no persistent plugin data directory variable in the Cursor format (inference from absence in PF and HK). A bundled executable is referenced as `./bin/<name>` (MCP `command`, with `cwd` set to the plugin root) or through `CURSOR_PLUGIN_ROOT` in hooks.

## 8. Distribution and testing

Local development (PL): copy or create the plugin in `~/.cursor/plugins/local/<plugin-name>/` (either manifest format), then restart or run "Developer: Reload Window" and check Customize. Symlinks inside that folder load only if their target resolves inside it. Enterprise has an "Allow local plugin imports" switch (off by default there). A `workspaceOpen` hook can return `pluginPaths` to load plugins per workspace (HK).

CLI checks (L):

```bash
cursor-agent plugin validate ./my-plugin     # "Plugin manifest is valid." plus name, version, component counts
cursor-agent plugin details <name>           # component inventory of an installed plugin
cursor-agent plugin install ./my-plugin --trust
cursor-agent agent --plugin-dir ./my-plugin stdio   # agent subcommand flag: load for this process only (repeatable)
cursor-agent inspect --json                  # everything discovered for the current directory
```

`plugin validate` accepted a directory whose only manifest is `.cursor-plugin/plugin.json`; for a directory with no manifest it prints "No plugin.json found. Grok discovers skills, agents, and hooks automatically from standard directories. A manifest is only needed for custom paths or metadata." (L). `plugin tag [PATH] [--push] [--dry-run]` creates a release git tag from the manifest version (L).

Publishing: official marketplace review, team marketplaces imported from GitHub, GitLab, Bitbucket or Azure DevOps, template https://github.com/cursor/plugin-template (PL).

On disk (L): `~/.cursor/plugins/cache/<marketplace>/<plugin>/<commit sha or release tag>/` (with a `.cache-complete` marker), `~/.cursor/plugins/local/<plugin>/`, `~/.cursor/plugins/marketplaces/github.com/<owner>/<repo>/`.

## 9. Filesystem discovery (for `harness-discovery`)

Binaries: `cursor` (desktop app launcher), `cursor-agent` and `agent` (agent CLI), `grok` (unified CLI). Here all are in `~/.local/bin`, and the last three are symlinks to `~/.grok/bin/agent-host` (L). Check `--version` output to tell the legacy CLI from the unified one: a version starting with `2.` is the unified CLI (WN).

| Item | Cursor app and legacy CLI | Unified CLI (`grok`) |
| --- | --- | --- |
| User config root | `~/.cursor/` | `~/.grok/` (`GROK_HOME`), `config.toml` |
| Project config root | `<repo>/.cursor/` | `<repo>/.grok/` |
| Skills | `skills/` under both roots, plus `~/.agents/skills/`, `<repo>/.agents/skills/` | `skills/` under both roots, `~/.agents/skills/` |
| Subagents | `agents/*.md` under both roots | `agents/` under both roots |
| Hooks | `hooks.json` under both roots | `hooks/*.json` under both roots |
| MCP | `mcp.json` under both roots | `[mcp_servers]` in `config.toml` |
| Rules | `<repo>/.cursor/rules/*.mdc`, `AGENTS.md` | `<repo>/.grok/rules/*.md`, `~/.grok/rules/`, `AGENTS.md` |
| Commands | `~/.cursor/commands/` (CU) | `~/.agents/commands/` (TS) |
| Plugins | `~/.cursor/plugins/{cache,local,marketplaces}/` | `~/.grok/plugins/`, `<repo>/.grok/plugins/` |
| Worktrees | `~/.cursor/worktrees/` (L), setup file `<repo>/.cursor/worktrees.json` (WT) | `~/.grok/worktrees/<repo>/<name>` (TW) |
| Enterprise hooks | `/etc/cursor/hooks.json`, `/Library/Application Support/Cursor/hooks.json`, `C:\ProgramData\Cursor\hooks.json` (HK) | not documented |
| Trust store | not documented | `~/.grok/trusted_folders.toml` (TK) |

Observed in `~/.cursor` (names only, L): `agents/`, `cli-config.json`, `extensions/`, `hooks.json`, `mcp.json`, `plans/`, `plugins/`, `projects/`, `rules/`, `skills/`, `skills-cursor/`, `worktrees/`, `argv.json`, `chats/`. Electron user data is in `~/.config/Cursor/` on Linux (L). `~/.config/cursor/` and `~/.grok/auth.json` hold credentials and must not be read.

Best probe: `cursor-agent inspect --json` (or `grok inspect --json`). Top-level keys observed: `grokVersion`, `channel`, `cwd`, `projectRoot`, `projectTrusted`, `projectInstructions`, `permissions`, `hooks`, `hookLoadErrors`, `skills`, `agents`, `plugins`, `marketplaces`, `mcpServers`, `lspServers`, `configSources`, `externalCompat` (L). Each entry carries a `source` with type and path, and `externalCompat` reports the `.cursor/` and Claude scanners. Do not log `mcpServers[].target`, which can contain commands and URLs.

## 10. Capability summary

| Capability | Status | Evidence |
| --- | --- | --- |
| Subagents | Yes | `.cursor/agents/*.md`, Task tool, built-ins Explore and Browser (SA); `--agent`, `--agents` (L) |
| Parallel execution | Yes | "Agent sends multiple Task tool calls in a single message, so subagents run simultaneously" (SA) |
| Skills | Yes | `SKILL.md` in `.cursor/skills/`, `.agents/skills/`, plugins (SK) |
| Native hooks | Yes | 21 events in the app with blocking permission hooks (HK); 14 PascalCase events in the Terminal UI (TK) |
| MCP | Yes | `mcp.json` at project, user and plugin level (MC, PF); `cursor-agent mcp` with `list`, `add`, `remove`, `enable`, `disable`, `list-tools`, `login`, `doctor` (L) |
| Worktree isolation | Yes | Agents Window worktrees with `.cursor/worktrees.json` setup (WT); per-subagent isolated worktrees on request (SA); `grok -w/--worktree`, `grok worktree` with `list`, `show`, `rm`, `gc` (TW, L) |
| Background execution | Yes | `is_background: true` subagents, resumable by agent ID, cloud subagents through `/in-cloud` (SA); Terminal UI background tasks, `/tasks`, `grok cloud send` (TB, WN) |
| Headless mode | Yes | `grok -p`, `--output-format` (`plain`, `json`, `streaming-json`), ACP through `grok agent stdio` (CL, L) |

## Implications for A-SDD packaging

- Ship `.cursor-plugin/plugin.json` (needed for rules, agents and hooks) and keep hooks in a Cursor-specific file referenced by the manifest, because event names, payloads and outputs differ from Claude Code, Copilot and the Terminal UI.
- Use `${CURSOR_PLUGIN_ROOT}` (never `${PLUGIN_ROOT}`) in `mcp.json`, and reference hook scripts through `CURSOR_PLUGIN_ROOT`, since `stop` and `subagentStop` run from the workspace root.
- Gate with `preToolUse` or `beforeShellExecution` plus `failClosed: true`; exit code 2 denies.
- Treat the unified `grok` CLI as a separate harness: `.grok/` roots, PascalCase hook events, and Cursor hook entries disabled by default on the observed build.

## UNVERIFIED

- Whether upstream Cursor still ships a `cursor-agent` binary distinct from the unified agent host; locally only the unified build exists.
- Whether the Terminal UI loads a `.cursor-plugin` plugin's `rules/`, `commands/` and Cursor-format hooks at runtime (only `plugin validate` was run).
- How `${CURSOR_PLUGIN_ROOT}` inside a hook `command` is resolved (placeholder expansion or shell variable) and how it behaves on Windows.
- Windows and macOS locations of `~/.cursor` and of the Electron user data directory; only Linux was observed.
- Project-level commands directory (`.cursor/commands/`): only `~/.cursor/commands/` appears in the docs read.
- Whether plugin agents honor `model`, `readonly` and `is_background` (the plugin reference lists only `name` and `description`).
- A plugin-provided always-on context mechanism in the Terminal UI.
- End-to-end behavior: no test plugin was installed, and no hook, agent or MCP server from a test plugin was executed.
