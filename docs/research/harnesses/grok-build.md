# Grok Build fact sheet for A-SDD packaging

Verified on 2026-12-14 against grok 2.0.13 (c886b8920efa, public 1.0.104) [unified], Linux x86-64

Research notes: SearXNG and the local Firecrawl instance did not respond during this research, so the official docs were fetched directly from
`docs.grok.com` (the `.md` endpoints listed in `https://docs.grok.com/llms.txt`). The user guide that ships with the installed binary under
`~/.grok/docs/user-guide/` was treated as the authority for 2.0.13 whenever it disagreed with the web.

Source keys used below:

| Key | Source |
|---|---|
| `[L:NN]` | Local user guide shipped with 2.0.13: `~/.grok/docs/user-guide/NN-*.md` (01 getting started, 04 slash commands, 05 configuration, 07 mcp servers, 08 skills, 09 plugins, 10 hooks, 12 project rules, 14 headless mode, 16 subagents, 20 background tasks) |
| `[W:path]` | `https://docs.grok.com/build/<path>.md` |
| `[CLI]` | Output of the local binary (`grok --help`, `grok plugin --help`, `grok plugin validate`, `grok inspect --json`) |
| `[BIN]` | Strings found in the local binary. Inference only, not documentation |
| `[FS]` | Names observed on this machine under `~/.grok` |

## 0. Read this first: Grok Build is two surfaces with two formats

| | Terminal UI (`grok` CLI) | Agents Window (desktop editor) |
|---|---|---|
| Config home | `~/.grok`, project `.grok/` | `~/.cursor`, project `.cursor/` |
| Plugin manifest | optional root `plugin.json` | `.cursor-plugin/plugin.json` |
| Hook events | PascalCase (`PreToolUse`) | camelCase (`preToolUse`) |
| Hook config | many `*.json` under `.grok/hooks/` and `~/.grok/hooks/` | one `hooks.json` with `"version": 1` |
| MCP config | TOML `[mcp_servers.<name>]` | JSON `mcp.json` with `mcpServers` |
| Blocking hook events | `PreToolUse`, `UserPromptSubmit` (plus `Stop` and `SubagentStop` continuation) | every permission hook |
| Malformed hook response | allows unless `failClosed: true` | blocks (fail closed) |
| Default hook timeout | 5 seconds | platform default |
| Project hooks | require `/hooks-trust` | no separate trust step |

Sources: `[W:agents-window/hooks]` section "How hooks differ on the two surfaces" ("a hook written for one surface does not run on the other as-is"),
`[L:09]`, `[L:10]`, `[W:agents-window/reference/plugins]`. The only skills directory both surfaces read is `~/.agents/skills/`
`[W:agents-window/skills]`.

## 1. Plugin manifest or package

### 1.1 Terminal UI plugin (the format `grok plugin` installs)

A plugin is a directory with any combination of these, discovered by convention `[L:09]`:

```text
my-plugin/
  plugin.json          # optional manifest: overrides paths or adds metadata
  skills/              # folders with SKILL.md
  commands/            # slash commands (*.md)
  agents/              # agent definitions (*.md)
  hooks/hooks.json     # hooks, terminal (PascalCase) schema
  .mcp.json            # MCP servers
  .lsp.json            # LSP servers
```

- Manifest: "An optional `plugin.json` manifest can override paths or add metadata; without one, Grok discovers components from these standard
  directories" `[L:09]`. The local guide does not list the manifest fields. UNVERIFIED field list. `[BIN]` shows the binary also looks for
  `.grok-plugin/plugin.json`, `.claude-plugin/plugin.json` and `.cursor-plugin/plugin.json`, and a manifest struct with `description, author,
  repository, license, skills, agents, hooks, mcpServers, lspServers` among 14 fields. The lookup order among the four file names is UNVERIFIED.
- Real example observed in `~/.grok/marketplace-cache/` `[FS]`: one repository ships root `plugin.json`, `.cursor-plugin/plugin.json`,
  `.claude-plugin/plugin.json`, `.mcp.json`, `mcp.json`, `skills/` and `rules/` side by side. Its root manifest:

```json
{ "$schema": "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json",
  "name": "example", "version": "1.0.0", "description": "...", "author": { "name": "...", "email": "...", "url": "..." },
  "homepage": "...", "repository": "...", "license": "...", "keywords": ["..."] }
```

  `grok plugin validate <that dir>` printed `Plugin manifest is valid.` with name, version, description and `components: 1 skill dir(s), 0 command
  dir(s), 0 agent dir(s), MCP servers` `[CLI]`.
- Plugin discovery, in priority order (higher wins on a name clash) `[L:09]`:

| Location | Scope | Trust |
|---|---|---|
| `_meta.pluginDirs` on ACP `session/new` | that session | automatic |
| `--plugin-dir` (only on `grok agent ... stdio`, repeatable) | that process | automatic |
| `.grok/plugins/` | project | requires trust, off until enabled |
| `~/.grok/plugins/` | user | automatic, off until enabled |
| `[plugins].paths` in `config.toml` | custom | depends on location |

  The `.claude/plugins/` equivalents also work `[L:09]`. `grok inspect` on this machine listed six plugins discovered from `~/.claude/plugins/cache/`
  (scope `user`, enabled, trusted) while `grok plugin list` printed `No plugins installed.` `[CLI]`. Marketplace installs land under
  `~/.grok/plugins/marketplaces/` `[W:features/skills-plugins-marketplaces]`; marketplace clones are cached in `~/.grok/marketplace-cache/<hash>/`
  `[FS]`.
- Enablement and trust: plugins are off by default, `grok plugin install` adds the plugin to `[plugins] enabled`, and plugin hooks and MCP servers
  stay inactive until the plugin is trusted (`--trust`) `[L:09]`.
- Limits: plugin agents are addressed as `plugin-name:agent-name` and cannot declare `mcpServers`, hooks or `permissionMode: bypassPermissions`
  `[L:09]` `[L:16]`. Skill links that point outside the plugin folder are skipped `[L:08]`.

### 1.2 Agents Window plugin ("Grok Build Plugins", Cursor compatible)

Manifest at `.cursor-plugin/plugin.json` `[W:agents-window/reference/plugins]`:

| Field | Notes |
|---|---|
| `name` | required |
| `description`, `version`, `homepage`, `repository`, `license`, `keywords`, `logo` | metadata |
| `author` | `{ "name", "email" }` |
| `rules`, `agents`, `skills`, `commands` | path overrides |
| `hooks` | path or inline object |
| `mcpServers` | path, inline object or array |
| `variables` | JSON Schema; values are referenced as `${VAR}` placeholders |

Default folder discovery when a field is absent: `skills/`, `rules/` (`.md`, `.mdc`, `.markdown`), `agents/`, `commands/` (`.md`, `.mdc`, `.markdown`,
`.txt`), `hooks/hooks.json`, `mcp.json`, and a root `SKILL.md`. A manifest field replaces folder discovery for that component
`[W:agents-window/reference/plugins]`.

The same page lists two accepted formats: Agent Plugins (open standard, agent-plugins.org, root `plugin.json`, components: skills and MCP) and Grok
Build Plugins (`.cursor-plugin/plugin.json`, components: skills, MCP, rules, agents, commands, hooks, variables).

### 1.3 Install commands (terminal) `[CLI]` `[L:09]`

```bash
grok plugin install <source> [--trust]     # owner/repo, owner/repo@ref, @<sha>, #subdir, git URL, local path
grok plugin list [--json] [--available]
grok plugin details <name>
grok plugin enable <name> | disable <name>
grok plugin update [<name>]
grok plugin uninstall <name> [--confirm] [--keep-data]
grok plugin validate [<path>]
grok plugin tag [<path>] [--push] [--force] [--dry-run]
grok plugin marketplace list | add <src> [--git-ref <ref>] | remove <name> | update
```

Config keys in `~/.grok/config.toml`: `[plugins] paths / enabled / disabled`, `[[marketplace.sources]]` with `name` plus `git` or `path`,
`[marketplace] require_sha` `[L:09]`.

### 1.4 Marketplace index

Terminal: `.grok-plugin/marketplace.json` (also `.grok-plugin/plugin.json` and the `.claude-plugin/` equivalents), optional
`.grok-plugin/plugin-index.json` `[L:09]`:

```json
{ "name": "My Org Plugins", "description": "Internal skills and tools",
  "owner": { "name": "Platform Team", "email": "platform@example.com" },
  "plugins": [ { "name": "gdrive", "description": "...", "category": "productivity",
                 "source": { "type": "local", "path": "./plugins/gdrive" } } ] }
```

Agents Window: `.cursor-plugin/marketplace.json` with `name`, `owner`, `plugins[]`, `metadata { description, version, pluginRoot }`; public submission
at `https://cursor.com/marketplace/publish`, template `https://github.com/cursor/plugin-template` `[W:agents-window/reference/plugins]`.

## 2. Skills

### Terminal `[L:08]` `[W:features/skills-plugins-marketplaces]`

- Locations: config dirs `.grok/`, `.agents/`, `.claude/`, `.cursor/` at the cwd, in each parent up to the repo root, and in home (`~/.grok` which is
  `$GROK_HOME`, `~/.agents`, `~/.claude`, `~/.cursor`). Inside each: `skills/` (folders with `SKILL.md`, nesting allowed) and `commands/*.md`. Then
  `[skills] paths`, server-synced skills, bundled skills (`~/.grok/bundled/skills/`), enabled plugins.
- Frontmatter: `name`, `description`, `when-to-use`, `paths` (gitignore-style globs; the skill stays hidden until a matching file is touched),
  `allowed-tools` (accepted, does not grant or restrict), `argument-hint`, `user-invocable` (default true), `disable-model-invocation`, `model`,
  `effort`, `license`, `compatibility` (accepted, not applied), `metadata`.
- Hide or scope: `[skills] ignore` (hidden), `[skills] disabled` (listed, inactive), `user-invocable: false` (model only), `disable-model-invocation:
  true` (user only), `paths`.
- Qualified names: `local:`, `repo:`, `user:`, `bundled:`, `<plugin>:`.
- Placeholders in the body: `$ARGUMENTS`, `$N`, `${SKILL_DIR}`, `${SESSION_ID}`, `${GROK_PLUGIN_ROOT}` (also `${CLAUDE_PLUGIN_ROOT}`,
  `${CURSOR_PLUGIN_ROOT}`), `${GROK_PLUGIN_DATA}` (also `${CLAUDE_PLUGIN_DATA}`). Body cap is 100,000 bytes.
- `grok inspect --json` reports each skill as `{ name, description, source, userInvocable }` `[CLI]`.

### Agents Window `[W:agents-window/skills]`

- Locations: `.agents/skills/`, `.cursor/skills/`, `~/.agents/skills/`, `~/.cursor/skills/`, plus `.claude/skills/` and `.codex/skills/` for
  compatibility.
- Frontmatter: `name` (required, must match the folder), `description` (required), `paths`, `disable-model-invocation`, `icon`, `color`, `metadata`.

## 3. Custom agents and subagents

### Terminal `[L:16]` `[L:05]` `[L:14]`

- Format: Markdown with YAML frontmatter; body is the prompt. Locations: `.grok/agents/`, `~/.grok/agents/`, plugin `agents/`. `grok inspect` also
  listed agents from `~/.claude/agents/*.md` `[CLI]`.
- Built-ins: `general-purpose`, `explore` (reads, greps, runs shell, no edits), `plan`.
- Documented frontmatter in the guide: `name`, `description`, `tools`, `mcpServers`, `mcpInheritance` (`all`, `none`, `named: [...]`, `except:
  [...]`), `hooks`. Doc example:

```yaml
---
name: research-only
description: Read MCP tools but not internal connectors
tools: search_tool, use_tool, Read
mcpInheritance:
  except:
    - internal-tools
---
```

  UNVERIFIED full field list: `[BIN]` shows an agent definition with 27 fields including `promptMode, capabilityMode, permissionMode, skills,
  discoverSkills, inheritSkills, disallowedTools, effort, isolation, background, color, initialPrompt, memory, model, completionRequirement`. These
  names are not in the shipped guide.
- Invocation: the model calls `spawn_subagent` with `prompt`, `description`, `run_in_background` (default true), `isolation` (`none` or `worktree`),
  `resume_from`, `cwd`, and optional `subagent_type`. As primary agent: `--agent <NAME or file>`, `[agent] name / definition`, env `GROK_AGENT`.
  Headless only: `--agents <JSON>` for inline definitions (JSON shape UNVERIFIED).
- Controls: `--no-subagents`, `GROK_SUBAGENTS=0`, `[subagents] enabled, max_depth (5 on the daemon route, 1 on the shell route), max_concurrent,
  limit_behavior, models.<name>, toggle.<name>`.
- Capability modes: `read-only`, `read-write`, `execute`, `all`. Personas (`.grok/personas/*.toml`, `[subagents.personas]`) and roles
  (`.grok/roles/*.toml`) layer instructions on top.

### Agents Window `[W:agents-window/subagents]`

- Locations: `.cursor/agents/`, `.claude/agents/`, `.grok/agents/` and the home equivalents (the `.grok/` folders load only with "Include Third-Party
  Plugins, Skills, and Other Configs" enabled).
- Frontmatter: `name`, `description`, `model` (`inherit` or a model ID), `readonly`, `is_background`.
- Invocation: `/name` or a natural mention; parallel through several Task tool calls. Built-ins: Explore, Browser. Cloud subagents: `/in-cloud`,
  `/autopilot`.

## 4. Hooks

### 4.1 Terminal UI `[L:10]` `[W:features/hooks]`

Sources: `~/.grok/hooks/*.json`, `<project>/.grok/hooks/*.json` (needs folder trust, `/hooks-trust`), `[[hooks.<Event>]]` in `config.toml`, managed
config under `/etc/grok`, plugin `hooks/hooks.json`, agent frontmatter `hooks:`, plus compat `~/.claude/settings.json` and `.cursor/hooks.json`.
Cursor-native entries do not run unless `[features] cursor_hook_entries` is on (off by default; `grok inspect` reported them under `hookLoadErrors`
here `[CLI]`).

```json
{ "hooks": { "PreToolUse": [ { "matcher": "Bash",
    "hooks": [ { "type": "command", "command": "bin/safety-check.sh", "timeout": 10 } ] } ] } }
```

| Event | Can block | Notes |
|---|---|---|
| `SessionStart` | no | passive, only `systemMessage`; matcher `new` or `load`; not fired for subagent sessions |
| `UserPromptSubmit` | yes | stdout of an allowing hook is discarded, no `additionalContext` |
| `PreToolUse` | yes (deny) | may also rewrite input or add context |
| `PostToolUse` | feedback | `updatedToolOutput` |
| `PostToolUseFailure`, `PermissionDenied`, `Notification` | no | observe |
| `Stop` | yes (continue) | `{"decision":"block","reason":"..."}`, max 8 continuations per turn |
| `StopFailure`, `StopCancelled` | no | observe |
| `SubagentStart` | no | observe |
| `SubagentStop` (alias `SubagentEnd`) | yes | same contract as `Stop` |
| `PreCompact`, `PostCompact`, `SessionEnd` | no | observe |

- Handler fields: `type` (`command` or `http`), `command`, `args`, `url`, `timeout`, `failClosed` (aliases `fail_closed`, `onFailure: block`), `env`.
  Not supported: `if` (handler skipped), `async`, `asyncRewake`, `shell`, `statusMessage`, `headers`.
- Timeouts: 5 s default; 600 s for `Stop`, `SubagentStop`, `PostToolUse`; 30 s `UserPromptSubmit`; 1.5 s `SessionEnd`.
- stdin payload (camelCase keys):

```json
{ "hookEventName": "pre_tool_use", "hook_event_name": "PreToolUse", "sessionId": "abc-123",
  "cwd": "/Users/you/project", "workspaceRoot": "/Users/you/project", "permissionMode": "default",
  "toolName": "run_terminal_command", "toolInput": { "command": "npm test" },
  "timestamp": "2026-04-14T12:00:00Z" }
```

  Extra keys: `toolUseId`, `toolInputTruncated`, `promptId`; `Stop` adds `stopHookActive` and `lastAssistantMessage`.
- `PreToolUse` stdout: `{"decision":"allow|deny|ask|defer","reason":"..."}` or `hookSpecificOutput.permissionDecision`;
  `hookSpecificOutput.updatedInput` rewrites the input; `additionalContext` (10,000 character cap, delivered as a system reminder); `{"continue":
  false, "stopReason": "..."}` halts.
- Exit codes: 0 allow, 2 deny (stderr is the reason), anything else fails open unless `failClosed`.
- Matchers accept Claude tool aliases: `Bash` is `run_terminal_command`, `Read` is `read_file`, `Edit`, `Write` and `MultiEdit` are `search_replace`,
  `Task` is `spawn_subagent`. MCP tools are named `server__tool` (`mcp__server__tool` is also accepted).
- Environment: `GROK_HOOK_EVENT`, `GROK_HOOK_NAME`, `GROK_SESSION_ID`, `GROK_WORKSPACE_ROOT`, `CLAUDE_PROJECT_DIR`, and for plugin hooks
  `GROK_PLUGIN_ROOT`, `GROK_PLUGIN_DATA` (with `CLAUDE_*` aliases). A relative `command` resolves against the directory of the hook JSON file; hooks
  run in the workspace root.

### 4.2 Agents Window `[W:agents-window/hooks]`

One `hooks.json` at `.cursor/hooks.json` or `~/.cursor/hooks.json`; enterprise paths `/etc/cursor/hooks.json` (Linux, WSL), `/Library/Application
Support/Cursor/hooks.json` (macOS), `C:\ProgramData\Cursor\hooks.json`.

```json
{ "version": 1, "hooks": {
    "preToolUse": [ { "command": "./hooks/validate-shell.sh", "matcher": "Shell" } ],
    "postToolUse": [ { "command": "./hooks/audit.sh" } ] } }
```

- Agent events: `sessionStart, sessionEnd, preToolUse, postToolUse, postToolUseFailure, subagentStart, subagentStop, beforeShellExecution,
  afterShellExecution, beforeMCPExecution, afterMCPExecution, beforeReadFile, afterFileEdit, beforeSubmitPrompt, preCompact, stop, afterAgentResponse,
  afterAgentThought`. Tab events: `beforeTabFileRead, afterTabFileEdit`. App event: `workspaceOpen` (may return `{"pluginPaths": [...]}`).
- Per-script options: `command`, `type` (`command` or `prompt`), `timeout`, `loop_limit` (default 5), `failClosed`, `matcher`.
- Outputs: `permission` (`allow`, `deny`, `ask`), `user_message`, `agent_message`, `updated_input`; `stop` and `subagentStop` return
  `followup_message`; `sessionStart` returns `env` and `additional_context`; `beforeSubmitPrompt` returns `continue` and `user_message`.
- Exit 2 denies. Permission hooks block on invalid JSON. Crash or timeout fails open unless `failClosed`.
- Common input: `conversation_id, generation_id, model, hook_event_name, cursor_version, workspace_roots, user_email, transcript_path`. Env:
  `CURSOR_PROJECT_DIR, CURSOR_VERSION, CURSOR_USER_EMAIL, CURSOR_TRANSCRIPT_PATH, CURSOR_CODE_REMOTE, CURSOR_PLUGIN_ROOT, CLAUDE_PROJECT_DIR`.
- Plugin hooks are command-only and run from the plugin install directory; `stop` and `subagentStop` run from the workspace root.
- Claude Code hooks are also loaded from `.claude/settings.local.json`, `.claude/settings.json` and `~/.claude/settings.json` when third-party imports
  are on (default on), with name mapping `PreToolUse` to `preToolUse`, `PostToolUse` to `postToolUse`, `UserPromptSubmit` to `beforeSubmitPrompt`,
  `Stop`, `SubagentStop`, `SessionStart`, `SessionEnd`, `PreCompact`; both the nested `hookSpecificOutput` and the flat response formats are accepted
  `[W:agents-window/reference/third-party-hooks]`.

### 4.3 One hook file for both surfaces?

The behavior differences are in the table of section 0. UNVERIFIED: whether one plugin `hooks/hooks.json` can satisfy both surfaces. The two schemas
differ (`version: 1` with flat entries versus nested `matcher` plus `hooks` arrays), so plan two hook files and point the Agents Window manifest
`hooks` field at its own file.

## 5. MCP servers

- Terminal, user: `~/.grok/config.toml`; project: `.grok/config.toml` `[L:07]`:

```toml
[mcp_servers.asdd]            # adapted example
command = "asdd"
args = ["mcp"]
env = { ASDD_LOG = "info" }   # also: enabled, startup_timeout_sec, tool_timeout_sec, tool_timeouts
# remote alternative: url = "https://example.com/mcp", headers = { Authorization = "..." }
```

- CLI: `grok mcp add <name> [-t stdio|http|sse] [-s user|project] [-e K=V] [-H "Name: Value"] -- <cmd>`, `grok mcp list | remove | enable | disable |
  list-tools | login | doctor` `[CLI]` `[L:07]`.
- Compat sources, in priority order after `config.toml`: `~/.claude.json`, `.cursor/mcp.json`, project `.mcp.json` `[L:07]`. `grok inspect` reported
  server sources `cursorMcpJson` and `claudeJson` `[CLI]`.
- Terminal plugin: `.mcp.json` at the plugin root, attached to the parent session once the plugin is trusted `[L:09]` `[L:16]`:

```json
{ "mcpServers": { "cloudflare": { "type": "http", "url": "https://mcp.cloudflare.com/mcp" } } }
```

- Agents Window: `.cursor/mcp.json` and `~/.cursor/mcp.json` with `{"mcpServers": {...}}`; interpolation `${env:NAME}`, `${userHome}`,
  `${workspaceFolder}` `[W:agents-window/mcp]`. Plugin `mcp.json` expands `${CURSOR_PLUGIN_ROOT}` and `${CLAUDE_PLUGIN_ROOT}` in `command`, `args`,
  `env`, `cwd` (`${PLUGIN_ROOT}` and `${PLUGIN_DATA}` are not expanded); plugin servers appear as `plugin-<plugin>-<server>`
  `[W:agents-window/reference/plugins]`.
- Logs: `~/.grok/logs/mcp/<server>.stderr.log` `[L:07]`.

## 6. Instruction files and always-on context

- Terminal `[L:12]`: `Agents.md`, `Claude.md`, `CLAUDE.md`, `CLAUDE.local.md`, `AGENT.md`, `AGENTS.md` from the repo root down to the cwd; rule files
  in `<dir>/.grok/rules/*.md`, `$GROK_HOME/rules/`, `.claude/rules/`, `.cursor/rules/`, and `[paths] extra_rule_dirs`. Flags: `--rules`,
  `--system-prompt-override`, `--system-prompt-file`. Project files need folder trust.
- Doc discrepancy: the web page says `.mdc` rules are not loaded by the terminal; the guide shipped with 2.0.13 says `.cursor/rules/*.mdc` load
  according to their frontmatter. Trust the local guide.
- Terminal plugins list no `rules` component `[L:09]`. UNVERIFIED: whether a terminal plugin can contribute always-on rules. Safe options: a
  `SessionStart` hook returning `systemMessage`, a `PreToolUse` hook returning `additionalContext`, a model-invocable skill, or `asdd` writing
  `.grok/rules/asdd.md` into the project.
- Agents Window plugins can ship `rules/*.mdc` with `alwaysApply: true` `[W:agents-window/reference/plugins]` `[W:agents-window/rules]`; a
  `sessionStart` hook can also return `additional_context` `[W:agents-window/hooks]`.

## 7. Executables and plugin root variables

| Surface | Variable | Where |
|---|---|---|
| Terminal | `GROK_PLUGIN_ROOT`, `GROK_PLUGIN_DATA` (aliases `CLAUDE_PLUGIN_ROOT`, `CLAUDE_PLUGIN_DATA`) | env of plugin hooks `[L:09]` `[L:10]` |
| Terminal | `${GROK_PLUGIN_ROOT}`, `${CLAUDE_PLUGIN_ROOT}`, `${CURSOR_PLUGIN_ROOT}`, `${GROK_PLUGIN_DATA}`, `${SKILL_DIR}` | placeholders in plugin skill bodies `[L:08]` |
| Agents Window | `CURSOR_PLUGIN_ROOT` | env of plugin hooks; `${CURSOR_PLUGIN_ROOT}` and `${CLAUDE_PLUGIN_ROOT}` in plugin `mcp.json` |

- "plugins deliver files, not runtimes or native binaries" `[L:09]`: a helper script can ship next to a skill and be called by relative path, but its
  runtime must already exist on the machine. The `asdd` binary must be installed separately and found on `PATH`.
- UNVERIFIED: expansion of `${GROK_PLUGIN_ROOT}` inside a terminal plugin `.mcp.json`, and the on-disk location of `GROK_PLUGIN_DATA`.

## 8. Distribution and testing

- Local dev, terminal: place or symlink the plugin under `~/.grok/plugins/<name>` (or add its parent to `[plugins] paths`), `grok plugin enable
  <name>`, then check with `grok plugin validate <path>`, `grok plugin details <name>` and `grok inspect --json` (lists `plugins[].provides { skills,
  agents, hooks, mcpServers }`, `hooks[]`, `skills[]`, `agents[]`, `mcpServers[]`, `hookLoadErrors`) `[CLI]`. For a single process: `grok agent
  --plugin-dir <path> stdio` `[L:09]`.
- Release: `grok plugin tag [--push]` tags from the manifest version; users run `grok plugin marketplace add <owner/repo>` then `grok plugin install
  <name>` `[L:09]`.
- Local dev, Agents Window: copy the plugin to `~/.cursor/plugins/local/<plugin>` and restart or run "Developer: Reload Window"; a symlink works only
  if its target is inside that folder `[W:agents-window/plugins]`.
- Headless smoke test: `grok -p "<prompt>" --tools "read_file,grep,list_dir"` `[L:14]`.
- Install the harness: `curl -fsSL https://x.ai/cli/install.sh | bash`, Windows PowerShell `irm https://x.ai/cli/install.ps1 | iex` `[L:01]`.

## 9. Filesystem discovery (for `harness-discovery`)

| Item | Terminal UI | Agents Window |
|---|---|---|
| Binary | `grok` (here `~/.local/bin/grok`; Windows installer adds `%USERPROFILE%\.grok\bin` to PATH) `[L:01]` `[FS]` | desktop app; binary name UNVERIFIED |
| Config home | `~/.grok`, override `GROK_HOME` `[L:05]`; managed `/etc/grok` | `~/.cursor` |
| Main config | `~/.grok/config.toml`, project `.grok/config.toml` | settings UI (file path UNVERIFIED) |
| Agents | `~/.grok/agents/`, `.grok/agents/` | `.cursor/agents/`, `~/.cursor/agents/` |
| Skills | `~/.grok/skills/`, `.grok/skills/`, `~/.agents/skills/`, bundled `~/.grok/bundled/skills/` | `.cursor/skills/`, `~/.cursor/skills/`, `~/.agents/skills/` |
| Hooks | `~/.grok/hooks/*.json`, `.grok/hooks/*.json` | `.cursor/hooks.json`, `~/.cursor/hooks.json` |
| MCP | `[mcp_servers.*]` in `config.toml`, project `.mcp.json` | `.cursor/mcp.json`, `~/.cursor/mcp.json` |
| Plugins | `~/.grok/plugins/`, `.grok/plugins/`, `~/.grok/plugins/marketplaces/` | `~/.cursor/plugins/local/` |
| Rules | `~/.grok/rules/`, `.grok/rules/` | `.cursor/rules/` |
| Workflows | `~/.grok/workflows/<name>.js`, `.grok/workflows/<name>.js` `[L:04]` | n/a |
| Trust state | `~/.grok/trusted_folders.toml` `[FS]` | n/a |

- Observed in `~/.grok` on this machine `[FS]`: `config.toml`, `auth.json`, `hooks/`, `rules/`, `docs/`, `bundled/skills/`, `managed-skills/`,
  `marketplace-cache/`, `sessions/`, `logs/`, `memory-v2/`, `trusted_folders.toml`, `worktrees.db`, `bin/`, `downloads/`. The `agents/`, `plugins/`,
  `skills/` folders do not exist until something is installed.
- Best probe: `grok inspect --json` returns `grokVersion`, `projectRoot`, `projectTrusted`, `hooks`, `skills`, `agents`, `plugins`, `marketplaces`,
  `mcpServers`, `configSources` and `externalCompat.cells[{vendor, surface, enabled, source}]` `[CLI]`.
- UNVERIFIED: macOS and Windows config home for the CLI beyond `~/.grok` and `%USERPROFILE%\.grok\bin`.

## 10. Capability summary

| Capability | Status | Evidence |
|---|---|---|
| Subagents | yes | `spawn_subagent`, built-ins `general-purpose`, `explore`, `plan`, custom `.grok/agents/*.md` `[L:16]` |
| Parallel execution | yes | `run_in_background` defaults to true; `[subagents] max_concurrent`; several Task calls in the Agents Window `[L:16]` `[W:agents-window/subagents]` |
| Skills | yes | `SKILL.md` discovery in `.grok`, `.agents`, `.claude`, `.cursor` `[L:08]` |
| Native hooks | yes | 15 terminal events, blocking on `PreToolUse`, `UserPromptSubmit`, `Stop`, `SubagentStop` `[L:10]` |
| MCP | yes | stdio, http, sse via `[mcp_servers.*]` and `grok mcp add` `[L:07]` |
| Worktree isolation | yes | `grok -w` / `--worktree [NAME]`, `grok worktree` (`create`, `list`, `show`, `rm`, `gc`), subagent `isolation: worktree`, `~/.grok/worktrees/` `[L:14]` `[L:16]` `[W:features/worktrees]` |
| Background execution | yes | `block_until_ms: 0` on `run_terminal_command`, `get_command_or_subagent_output`, `/loop`, monitors, scheduler `[L:20]` |
| Plugin-shipped binaries | no | "plugins deliver files, not runtimes or native binaries" `[L:09]` |

## UNVERIFIED list

1. Full field list of the terminal `plugin.json` manifest and lookup order among `plugin.json`, `.grok-plugin/`, `.claude-plugin/`, `.cursor-plugin/`
   (binary strings only).
2. Full terminal agent frontmatter field list (27 names seen only in binary strings) and the JSON shape of `--agents`.
3. Whether a single `hooks/hooks.json` can serve both surfaces.
4. Whether a terminal plugin can contribute always-on rules.
5. `${GROK_PLUGIN_ROOT}` expansion inside a terminal plugin `.mcp.json`; location of `GROK_PLUGIN_DATA`.
6. macOS and Windows config directories for the CLI; Agents Window binary name.
7. Agents Window behavior was taken from the web docs only; no Agents Window install was inspected.
