# OpenAI Codex CLI: plugin and extension fact sheet

Verified on 2026-12-14 against codex-cli 0.167.1

Scope: what A-SDD needs to package one skill, one orchestrator agent, lifecycle hooks, an MCP server and the `asdd` binary for Codex.

Method: official docs fetched directly, Codex source read at the git tag `rust-v0.167.1`, and the local install inspected read-only (`--help`, `codex features list`, names under `~/.codex`, cached plugin manifests). The official docs describe the current release (latest tag seen: `rust-v0.177.4`, 2026-12-12), which is newer than the local 0.167.1. Facts cited `[SRC ...]` or `[LOCAL ...]` are confirmed for 0.167.1. Facts cited only with a docs key may describe newer behavior. Anything not confirmed is listed under UNVERIFIED at the end. The docs index is https://developers.openai.com/codex/llms.txt, which now points to `learn.chatgpt.com/docs/*`. Every docs page has a Markdown twin (append `.md`).

## Source keys

| Key | Source |
| --- | --- |
| D1, D2, D3 | https://developers.openai.com/plugins/ + D1 `build/plugins` (old `developers.openai.com/codex/plugins/build` redirects here), D2 `deploy/submission`, D3 `build/skills` |
| L1 to L13 | https://learn.chatgpt.com/docs/ + L1 `hooks`, L2 `build-skills`, L3 `agent-configuration/subagents`, L4 `agent-configuration/agents-md`, L5 `extend/mcp`, L6 `plugins`, L7 `config-file/config-reference`, L8 `config-file/config-basic` and `config-file/config-advanced`, L9 `config-file/environment-variables`, L10 `environments/git-worktrees`, L11 `agent-approvals-security`, L12 `developer-commands?surface=cli`, L13 `codex/cli` |
| SRC | https://github.com/openai/codex/blob/rust-v0.167.1/codex-rs/ followed by the path given in the citation |
| LOCAL | command output or path on the research machine (codex-cli 0.167.1, Linux x86_64) |

## 1. Plugin manifest

### 1.1 Which file Codex reads

- Discovery order in a plugin root: `plugin.json` at the root, then `.codex-plugin/plugin.json`, `.claude-plugin/plugin.json`, `.cursor-plugin/plugin.json` `[SRC utils/plugins/src/plugin_namespace.rs]`.
- Root `plugin.json` is accepted only when it is a regular file (not a symlink) whose `$schema` starts with `https://agent-plugins.org/schemas/`. Only `https://agent-plugins.org/schemas/1.0.0/plugin.schema.json` is supported in 0.167.1. Other versions are rejected `[SRC utils/plugins/src/plugin_namespace.rs]`.
- Docs position: "For a portable Agent Plugins package, add `plugin.json` at the plugin root and declare the Agent Plugins schema." "Existing `.codex-plugin/plugin.json` files remain supported as a compatibility fallback." `[D1]`
- When `extensions.com.openai` is an object in root `plugin.json`, it replaces the whole `.codex-plugin/plugin.json` overlay. The two are not merged `[D1]`.
- Only `plugin.json` lives inside `.codex-plugin/`. Every other file sits at the plugin root `[D1]`.

### 1.2 Portable manifest (recommended for new packages)

Allowed root fields: `$schema`, `name`, `version`, `description`, `author`, `homepage`, `repository`, `license`, `keywords`, `extensions`. Unknown fields produce a warning and are ignored. Name rule: 1 to 64 chars, lowercase letters, digits, `.` and `-`, alphanumeric first character, no `--` or `..` `[SRC core-plugins/src/agent_plugin_manifest.rs]`.

Portable packages always use `./skills` and `./mcp.json`. These locations cannot be overridden. From `extensions.com.openai` Codex applies only `apps`, `hooks`, `onboardingSkill` and `interface` `[SRC core-plugins/src/agent_plugin_manifest.rs]`. Cached marketplace plugins also carry `publication` and `review` keys there (directory metadata) `[LOCAL ~/.codex/plugins/cache/openai-curated-remote/canva/17.0.4/plugin.json]`.

Example trimmed from `[D1]` (the original also sets `longDescription`, `websiteURL`, `privacyPolicyURL`, `termsOfServiceURL`, `brandColor`):

```json
{
  "$schema": "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json",
  "name": "my-plugin",
  "version": "0.1.0",
  "description": "Reusable skills and MCP servers",
  "extensions": {
    "com.openai": {
      "apps": "./.app.json",
      "hooks": "./hooks/hooks.json",
      "onboardingSkill": "./skills/setup/SKILL.md",
      "interface": {
        "displayName": "My Plugin",
        "shortDescription": "Reusable skills and MCP servers",
        "developerName": "Your team",
        "category": "Productivity",
        "capabilities": ["Read", "Write"],
        "defaultPrompt": ["Use My Plugin to summarize new CRM notes."],
        "composerIcon": "./assets/icon.png",
        "logo": "./assets/logo.png"
      }
    }
  }
}
```

Paths inside `extensions.com.openai` are relative to the plugin root and start with `./` `[D1]`. Without `interface`, Codex derives one from the root metadata (display name = `name`, category `Other`) `[SRC core-plugins/src/agent_plugin_manifest.rs]`. The minimal manifest in the docs is just `$schema`, `name`, `version`, `description` `[D1]`.

### 1.3 Legacy `.codex-plugin/plugin.json` and plugin contents

- Fields: `name`, `version`, `description`, `keywords`, `skills` (path or array), `mcpServers` (path or inline object), `apps`, `hooks` (path, array of paths, inline object, array of inline objects), `interface`, `extensions`, plus legacy `commands` (migrated to skills at install) `[SRC core-plugins/src/manifest.rs]`.
- Defaults when a field is absent: `skills`, `hooks/hooks.json`, `.mcp.json`, `.app.json` `[SRC core-plugins/src/loader.rs]`.
- `interface` keys: `displayName`, `shortDescription`, `longDescription`, `developerName`, `category`, `capabilities`, `websiteURL`, `privacyPolicyURL`, `termsOfServiceURL`, `defaultPrompt` (max 3 entries, 128 chars each), `brandColor`, `composerIcon`, `logo`, `logoDark`, `screenshots` `[SRC core-plugins/src/manifest.rs]`. Docs also list `supportURL`, `brandColorDark`, `composerIconDark` `[D2]`.
- For the Codex format the docs require `version`, `description`, `author.name` and `interface`. Codex package validation requires `logo` and `composerIcon` `[D2]`.
- Real example: `~/.codex/plugins/cache/openai-curated-remote/figma/25.0.0/.codex-plugin/plugin.json` uses `"skills": "./skills"`, `"mcpServers": "./.mcp.json"`, `"apps": "./.app.json"` and `interface` `[LOCAL]`.
- Contents: "A plugin can contain one or more of these parts: Skills, MCP servers, Browser extensions, Hooks." `[L6]`. Neither manifest struct has an `agents` field `[SRC core-plugins/src/manifest.rs, core-plugins/src/agent_plugin_manifest.rs]`, so **a Codex plugin cannot ship custom agents** (workaround in section 3).

### 1.4 Marketplace format

Catalog file locations: `$REPO_ROOT/.agents/plugins/marketplace.json` (repo), `~/.agents/plugins/marketplace.json` (personal), legacy `.claude-plugin/marketplace.json` `[D1]`. The loader also accepts `.agents/plugins/api_marketplace.json` and `.cursor-plugin/marketplace.json` `[SRC core-plugins/src/marketplace.rs]`.

```json
{
  "name": "local-example-plugins",
  "interface": { "displayName": "Local Example Plugins" },
  "plugins": [
    { "name": "my-plugin",
      "source": { "source": "local", "path": "./plugins/my-plugin" },
      "policy": { "installation": "AVAILABLE", "authentication": "ON_INSTALL" },
      "category": "Productivity" }
  ]
}
```

- `source` kinds: `local` {`path`}, `url` {`url`, optional `path`, `ref`, `sha`}, `git-subdir` {`url`, `path`, optional `ref`, `sha`}, `npm` {`package`, optional `version`, `registry`}. A local source may also be a plain string `[SRC core-plugins/src/marketplace.rs]` `[D1]`.
- `source.path` is relative to the marketplace root and starts with `./`. npm packages are downloaded without lifecycle scripts and need the `npm` CLI `[D1]`.
- `policy.installation`: `AVAILABLE` (default), `INSTALLED_BY_DEFAULT`, `NOT_AVAILABLE`. `policy.authentication`: `ON_INSTALL` (default), `ON_USE` `[SRC core-plugins/src/marketplace.rs]`. Docs say to always include both policies and `category` `[D1]`.

### 1.5 Install commands

From `[LOCAL codex plugin --help]` and subcommand help:

```bash
codex plugin marketplace add <SOURCE> [--ref REF] [--sparse PATH] [--json]   # local path, owner/repo[@ref], HTTPS or SSH Git URL
codex plugin marketplace list | upgrade [NAME] | remove NAME
codex plugin add <PLUGIN[@MARKETPLACE]> [-m MARKETPLACE] [--json]
codex plugin list [-m MARKETPLACE] [--available] [--json]
codex plugin remove <PLUGIN>
```

In the TUI, `/plugins` opens the plugin browser `[L12]`. Enable or disable with `[plugins."<plugin>@<marketplace>"] enabled = true` in `config.toml`. `plugins._default.enabled` sets the default `[L7]`.

## 2. Skills

### 2.1 Locations

| Scope | Path | Evidence |
| --- | --- | --- |
| Repo | `.agents/skills/` in every directory from cwd up to the repo root | `[L2]` `[SRC ext/skills/src/host_roots.rs]` |
| Project config layer | `.codex/skills/` | `[SRC ext/skills/src/host_roots.rs]` |
| User | `$HOME/.agents/skills/` | `[L2]` |
| User (deprecated) | `$CODEX_HOME/skills/` (source comment: "Deprecated user skills location, kept for backward compatibility") | `[SRC ext/skills/src/host_roots.rs]`, present at `~/.codex/skills/` `[LOCAL]` |
| Admin | `/etc/codex/skills/` | `[L2]` |
| System | bundled with Codex (`skill-creator`, `skill-installer`) | `[L2]` |
| Plugin | `skills/` in the plugin root | `[D1]` |

Scan limits: depth 6, 2000 skill directories per root `[SRC ext/skills/src/loader/mod.rs]`. Portable (Agent Plugins) packages scan only direct children of `skills/`. Legacy packages scan recursively `[SRC core-plugins/src/loader.rs]`. Symlinked skill folders are followed `[L2]`.

### 2.2 SKILL.md frontmatter

Codex parses only `name` (max 64 chars, falls back to the directory name), `description` (required) and `metadata.short-description`. Other keys are ignored without error, so Agent Skills fields such as `license`, `compatibility`, `allowed-tools` are harmless but have no effect `[SRC skills/src/parser.rs]`. Example copied from `[D3]`:

```md
---
name: tabletop-dice
description: Roll one or more dice for tabletop games and report each result and the total.
---

Use this skill when the user asks to roll dice.
```

### 2.3 Extra metadata file `agents/openai.yaml`

Lives at `<skill>/agents/openai.yaml` `[SRC ext/skills/src/loader/mod.rs]`. Keys from `[SRC skills/src/metadata.rs]` and `[L2]`, example adapted from `[D3]`:

```yaml
interface:
  display_name: "A-SDD"
  short_description: "Spec-driven delivery"
  default_prompt: "Use $asdd to plan this change."   # also icon_small, icon_large, brand_color
policy:
  allow_implicit_invocation: true                     # false keeps the skill explicit only
dependencies:
  tools:
    - type: "mcp"
      value: "asdd"
      description: "A-SDD state server"
      transport: "streamable_http"
      url: "https://example.com/mcp"                  # also command, oauth.callbackPort
```

### 2.4 Discovery, invocation, scoping

- Explicit: `/skills` or `$skill-name` in CLI and IDE. Implicit: Codex picks a skill when the task matches `description` `[L2]`. `$` is the tool mention sigil, `@` is the plugin sigil `[SRC utils/plugins/src/mention_syntax.rs]`.
- Plugin skills are namespaced as `<plugin-name>:<skill-name>` `[SRC ext/skills/src/loader/namespace.rs]`.
- Progressive disclosure: only name and description are loaded up front. The catalog budget defaults to 2% of the context window. `skills.max_context_tokens` is capped at 10000 `[L7]`. Skills with the same name are not merged `[L2]`.
- Hide or scope: `[[skills.config]]` entries with `path = "/abs/path/SKILL.md"` or `name = "skill-name"` plus `enabled = false` (last matching rule wins), `[skills.bundled] enabled = false`, `skills.include_instructions = false` `[L7]`. `policy.allow_implicit_invocation: false` keeps a skill out of implicit selection `[L2]`. A custom agent file can carry its own `[[skills.config]]` `[L3]`.

## 3. Custom agents / subagents

- Format: one standalone **TOML** file per agent. Locations: `~/.codex/agents/` (personal) and `.codex/agents/` (project) `[L3]`. The loader scans `<config layer>/agents/` recursively for `*.toml` `[SRC agent-roles/src/discovery.rs, agent-roles/src/loader.rs]`. An agent can also be declared as `[agents.<name>]` with `description` and `config_file` `[L7]`.
- Required keys: `name`, `description`, `developer_instructions`. Optional: `nickname_candidates`, `model`, `model_reasoning_effort`, `model_reasoning_summary`, `model_verbosity`, feature switches, `[[skills.config]]`, `skills.bundled.enabled` `[L3]`.
- `sandbox_mode`, `approval_policy`, `model_provider` and `mcp_servers` written in an agent file do not override the parent session. Subagents inherit sandbox and approvals `[L3]`.
- The `name` field is the identity, not the file name. A custom agent named like a built-in overrides it. Built-ins: `default`, `worker`, `explorer` `[L3]`.
- Invocation: the model spawns agents when the prompt, AGENTS.md or a skill asks for delegation (for example "spawn two agents", or naming the agent). Nothing binds a plugin to an agent `[L3]`. Tools behind it: `spawn_agent`, `send_input`, `resume_agent`, `wait_agent`, `close_agent` `[L7 features.multi_agent]`. `/subagents` switches threads, `/agents` or `codex agents` opens the agent command center `[L12]`.
- Limits: `agents.max_concurrent_threads_per_session` (alias `agents.max_threads`), "When unset, Codex chooses the default" `[L7]`. In 0.167.1 the constants are `DEFAULT_AGENT_MAX_THREADS = Some(6)` and `DEFAULT_AGENT_MAX_DEPTH = 1` (a subagent does not spawn subagents by default), with `agents.max_depth` read from config `[SRC core/src/config/mod.rs]`. `multi_agent_v2` is `stable false` locally `[LOCAL codex features list]`.
- Other settings: `agents.enabled` (default true), `agents.default_subagent_model`, `agents.default_subagent_reasoning_effort`, `agents.interrupt_message` `[L7]`.
- Plugins cannot ship agents (section 1.3). A-SDD must install the orchestrator file itself (for example `asdd install codex` writing `.codex/agents/asdd-orchestrator.toml`) or let the skill drive the built-in `worker` and `explorer` agents.

Example adapted from `[L3]`:

```toml
name = "reviewer"
description = "PR reviewer focused on correctness, security, and missing tests."
model_reasoning_effort = "medium"
developer_instructions = """
Review code like an owner.
Do not edit files.
"""
```

## 4. Hooks

### 4.1 Config files and locations

| Layer | Location | Evidence |
| --- | --- | --- |
| System | `/etc/codex/hooks.json` (macOS, Linux), `%ProgramData%\OpenAI\Codex\hooks.json` (Windows) | `[L1]` |
| User | `$CODEX_HOME/hooks.json` (`~/.codex/hooks.json`, `%USERPROFILE%\.codex\hooks.json`) | `[L1]`, file present `[LOCAL]` |
| Project | `.codex/hooks.json`, trusted projects only, project root down to cwd | `[L1]` |
| Inline | `[hooks]` table in any layer's `config.toml`, same schema | `[L7]` |
| Managed | `[hooks]` in `requirements.toml` with `hooks.managed_dir` | `[L7]` |
| Plugin | `hooks/hooks.json` by default, or the manifest `hooks` entry (`extensions.com.openai.hooks` in portable packages) | `[L1]` `[D1]` |

Top-level keys of `hooks.json`: optional `description` and `hooks`. Unknown keys are rejected `[SRC config/src/hook_config.rs]`.

### 4.2 Shape and handler types

Event name, then matcher groups, then handlers. Example adapted from `[L1]`:

```json
{
  "hooks": {
    "PreToolUse": [
      { "matcher": "Bash",
        "hooks": [ { "type": "command", "command": "${PLUGIN_ROOT}/bin/asdd hook pre-tool-use", "timeout": 30, "statusMessage": "A-SDD gate" } ] }
    ]
  }
}
```

- `command` handler: `command`, `commandWindows` (TOML alias `command_windows`), `timeout` in seconds (default 600), `async`, `statusMessage`, `additionalContextLimit` (default 2500 tokens, `0` passes everything) `[L1]` `[L7]`.
- `mcp_tool` handler: `server`, `tool`, `input` (supports `${field.nested}` templates from the payload), `timeout`, `statusMessage` `[L1]`.
- `prompt` and `agent` handlers are parsed but skipped `[L7]`.

### 4.3 Events (14), matchers, payload, control

Common stdin JSON fields: `session_id`, `transcript_path`, `cwd`, `hook_event_name`, `model`. Most events add `permission_mode` (`default`, `acceptEdits`, `plan`, `dontAsk`, `bypassPermissions`). Turn-scoped events add `turn_id` `[L1]` `[SRC hooks/schema/generated/]`. Event list confirmed in `[SRC protocol/src/hooks.rs]`.

| Event | Matcher | Extra stdin fields | Control |
| --- | --- | --- | --- |
| `SessionStart` | source: `startup`, `resume`, `clear`, `compact`, `fork` | `source` | stdout or `hookSpecificOutput.additionalContext` is added as developer context |
| `UserPromptSubmit` | none | `prompt` | `decision: "block"` or exit 2 blocks the prompt. Context injection as above |
| `PreToolUse` | tool name | `tool_name`, `tool_use_id`, `tool_input` | deny, or allow with `updatedInput`, or add context |
| `PermissionRequest` | tool name | `tool_name`, `tool_input` (with `description`) | `hookSpecificOutput.decision.behavior`: `allow` or `deny` (+ `message`). Any deny wins |
| `PostToolUse` | tool name | PreToolUse fields + `tool_response` | `decision: "block"` + `reason` replaces the tool result. `continue: false`. Exit 2 |
| `PreModelRequest` | none | common fields | advisory only |
| `PostModelRequest` | none | `status`, `error`, `token_usage` | advisory only |
| `PreCompact`, `PostCompact` | `manual` or `auto` | `trigger` | `continue: false` stops |
| `SubagentStart` | agent type | `agent_id`, `agent_type` | context injection |
| `SubagentStop` | agent type | `agent_id`, `agent_type`, `agent_transcript_path`, `stop_hook_active`, `last_assistant_message` | same as `Stop` |
| `Stop` | none | `stop_hook_active`, `last_assistant_message` | `decision: "block"` + `reason` continues the agent with the reason as a new prompt. Exit 2 does the same. `continue: false` wins |
| `SessionEnd` | reason (`other`) | `reason` | advisory. Timeout 1 s default, 3 s max, always synchronous |
| `Interrupt` | none | common fields | advisory. Timeout 1 s default, 3 s max |

Tool name matchers: `Bash`, `apply_patch` (also matched by `Edit` and `Write`), `mcp__<server>__<tool>`, other function tools such as `update_plan`. `spawn_agent` is also matched by `Agent`. Hosted tools such as web search are not hookable. For `Bash` and `apply_patch` the payload is in `tool_input.command` `[L1]`.

Output contract `[L1]`:

- Exit 0 with no output: continue. Common JSON keys: `continue`, `stopReason`, `systemMessage`, `suppressOutput`.
- `PreToolUse` deny, three accepted forms: `{"hookSpecificOutput": {"hookEventName": "PreToolUse", "permissionDecision": "deny", "permissionDecisionReason": "reason"}}`, legacy `{"decision": "block", "reason": "reason"}`, or exit code 2 with the reason on stderr.
- `PreToolUse` rewrite: `permissionDecision: "allow"` plus `updatedInput`. `permissionDecision: "ask"` is not supported.
- `Stop` and `SubagentStop` must print JSON when they print anything.

### 4.4 Execution, trust, environment

- All matching hooks from all sources run. Command hooks for one event start concurrently. Commands run through a shell with the session `cwd` `[L1]`.
- Non-managed hooks, plugin hooks included, are skipped until the user reviews and trusts them with `/hooks`. Trust is recorded against the hook hash, so a changed hook needs a new review `[L1]`. State is stored as `[hooks.state."<key>"]` in `config.toml` `[LOCAL config table names]`. `--dangerously-bypass-hook-trust` skips the check for one invocation `[LOCAL codex exec --help]`.
- `"async": true` runs a command hook in the background. It cannot block. Up to eight background hooks run per session `[L1]`.
- Disable: `[features] hooks = false` `[L7]`. Managed only: `allow_managed_hooks_only = true` in `requirements.toml` `[L7]`. `hooks` is `stable true` locally `[LOCAL codex features list]`.
- Env vars for plugin hook commands: `PLUGIN_ROOT`, `PLUGIN_DATA`, plus `CLAUDE_PLUGIN_ROOT`, `CLAUDE_PLUGIN_DATA` for compatibility `[L1]` `[SRC hooks/src/engine/discovery.rs]`.
- Plugin packages with lifecycle hooks cannot be submitted to the public plugin directory. They must be installed manually `[D2]`.

## 5. MCP servers

### 5.1 User and project config

`[mcp_servers.<name>]` in `~/.codex/config.toml` or a trusted `.codex/config.toml` `[L5]`:

```toml
[mcp_servers.asdd]
command = "asdd"
args = ["mcp", "serve"]
env = { ASDD_LOG = "warn" }
default_tools_approval_mode = "prompt"
```

- stdio keys: `command`, `args`, `env`, `env_vars`, `cwd`. HTTP keys: `url`, `bearer_token_env_var`, `http_headers`, `env_http_headers` `[L5]` `[L7]`.
- Other keys: `enabled`, `required`, `startup_timeout_sec` (10), `tool_timeout_sec` (60), `startup_readiness` (`connection` or `catalog`), `enabled_tools`, `disabled_tools`, `default_tools_approval_mode` (`auto`, `prompt`, `writes`, `approve`), `tools.<tool>.approval_mode`, `environment_id` `[L7]`.
- CLI: `codex mcp add <NAME> (--url <URL> | -- <COMMAND>...)` with `--env KEY=VALUE` and `--bearer-token-env-var`, plus `codex mcp list|get|remove|login|logout` `[LOCAL codex mcp --help]`. TUI: `/mcp`, `/mcp verbose`, `/mcp login <name>` `[L12]`.

### 5.2 Plugin, portable `mcp.json`

Parser: `[SRC codex-mcp/src/agent_plugin_config.rs]`. Example adapted to that parser:

```json
{
  "$schema": "https://agent-plugins.org/schemas/1.0.0/mcp.schema.json",
  "mcpServers": {
    "asdd": { "type": "stdio", "command": "./bin/asdd", "args": ["mcp", "serve", "--state", "${PLUGIN_DATA}"] }
  }
}
```

- `stdio`: `command`, `args`, `env`, `cwd`. Default `cwd` is the plugin root. `${PLUGIN_ROOT}` and `${PLUGIN_DATA}` expand in `args`, `env` values and `cwd`, not in `command`.
- `streamable-http`: `url`, `headers`. `sse` is rejected: "Agent Plugins legacy SSE transport is not supported by Codex".
- Server entries deny unknown fields. Docs show a per-server `"extensions": {"com.openai": {"auth": {}}}` block for dashboard OAuth setup `[D2]`, but this parser (also on `main`) rejects unknown keys, and the 1.0.0 schema has `additionalProperties: false`. Keep it out of packages meant for the CLI.

### 5.3 Plugin, legacy `.mcp.json`, and user overrides

- Legacy file: either `{ "mcpServers": {} }` or a bare server map. Optional `type` in `stdio`, `http`, `streamable_http`, `streamable-http`. Keys mirror `config.toml` servers. A relative `cwd` resolves against the plugin root `[SRC codex-mcp/src/plugin_config.rs]`.
- Docs warning: "Don't just rename `.mcp.json`: the portable MCP format also declares a transport `type` for each server." `[D1]`
- Real example keys: `command`, `cwd`, `args`, `enabled`, `default_tools_approval_mode`, `tools`, `env_vars`, `startup_timeout_sec`, `tool_timeout_sec`, `env` `[LOCAL bundled marketplace plugin codex-app-tools/.mcp.json]`.
- User overrides for a plugin server: `[plugins."<plugin>".mcp_servers.<server>]` accepts `enabled`, `default_tools_approval_mode`, `enabled_tools`, `disabled_tools`, and `[plugins."<plugin>".mcp_servers.<server>.tools.<tool>] approval_mode = "approve"` `[L7]`. Admins can allowlist plugin servers by `identity.command` or `identity.url` in `requirements.toml` `[L7]`.

## 6. Instruction files

- Global: `$CODEX_HOME/AGENTS.override.md`, else `$CODEX_HOME/AGENTS.md` (first non-empty) `[L4]`.
- Project: from the project root (marker `.git` by default, configurable with `project_root_markers`) down to cwd. In each directory: `AGENTS.override.md`, then `AGENTS.md`, then names in `project_doc_fallback_filenames`. At most one file per directory `[L4]` `[SRC core/src/agents_md.rs]`.
- Order and precedence: files are concatenated from root to leaf, so files closer to cwd come later and take precedence. Total size is capped by `project_doc_max_bytes` (32 KiB default) and larger content is truncated silently `[L4]` `[SRC core/src/config/mod.rs]`.
- The chain is built once per run. A new session is needed to pick up edits `[L4]`.
- Other knobs: `developer_instructions` (extra developer message) and `model_instructions_file` (replaces built-in instructions) in `config.toml` `[L7]`.
- **A plugin has no manifest field for always-on instructions** (absent from both manifest structs, section 1). Available routes:
  1. `SessionStart` hook that prints context or returns `additionalContext` (needs hook trust) `[L1]`.
  2. MCP server `instructions` field, which Codex uses as guidance for that server `[L5]`.
  3. A skill with a precise `description` for implicit invocation `[L2]`.
  4. `extensions.com.openai.onboardingSkill`, a setup workflow offered after install only `[D2]`.
  5. Outside the plugin: the `asdd` CLI can append a block to the project `AGENTS.md` (inference, not a Codex feature).

## 7. Executables and plugin root path variables

| Variable | Where it works | Meaning | Evidence |
| --- | --- | --- | --- |
| `PLUGIN_ROOT` | env of plugin hook commands, `${PLUGIN_ROOT}` in portable `mcp.json` (`args`, `env`, `cwd`) | installed plugin root (the cache copy) | `[L1]` `[SRC hooks/src/engine/discovery.rs, codex-mcp/src/agent_plugin_config.rs]` |
| `PLUGIN_DATA` | same places | writable per-plugin data directory | same |
| `CLAUDE_PLUGIN_ROOT`, `CLAUDE_PLUGIN_DATA` | env of plugin hook commands | compatibility aliases | `[L1]` |

- Hook `command` strings run through a shell, so `${PLUGIN_ROOT}/bin/asdd` resolves there `[L1]`.
- In portable `mcp.json` the `command` must be a bare name found on PATH or a `./` path relative to the plugin root. No variable expansion happens in `command` `[SRC codex-mcp/src/agent_plugin_config.rs]`.
- Data directories: `$CODEX_HOME/plugins/data/<plugin>-<marketplace>` (legacy format) and `$CODEX_HOME/plugins/data/agent-plugins/<hash prefix>` (portable format) `[SRC core-plugins/src/store.rs]`.
- No documented mechanism adds a plugin directory to the user's PATH. Skill scripts are referenced by relative path from `SKILL.md` (`scripts/`) `[D3]`.

## 8. Distribution and testing

- Local development flow `[D1]`:
  1. Create the plugin folder with `plugin.json` and `skills/<name>/SKILL.md`, then add `mcp.json` and `hooks/hooks.json`.
  2. Add an entry to `$REPO_ROOT/.agents/plugins/marketplace.json` or `~/.agents/plugins/marketplace.json` (section 1.4).
  3. Register the catalog: `codex plugin marketplace add ./local-marketplace-root`.
  4. Install. The docs say the marketplace commands "support plugin authoring and catalog setup" and point to the ChatGPT desktop app for installing and testing a local plugin `[D1]`. The 0.167.1 CLI also has `codex plugin add <plugin>@<marketplace>` and the `/plugins` browser `[LOCAL codex plugin --help]` `[L12]`.
  5. Test in a new chat or session. Trust hooks with `/hooks`. Check `/skills` and `/mcp`.
  6. Refresh catalogs with `codex plugin marketplace upgrade [NAME]` `[D1]`.
- Codex runs the plugin from a cached copy, not from the source folder: `~/.codex/plugins/cache/$MARKETPLACE_NAME/$PLUGIN_NAME/$VERSION/`, with version `local` for local plugins `[D1]` `[SRC core-plugin-common/src/installed.rs]`. Edits to the source folder need a reinstall or refresh to reach the cache (inference from the cache design).
- Scaffolding: the built-in `plugin-creator` skill (`$plugin-creator` in Codex) generates the compatibility layout with `.codex-plugin/plugin.json`, MCP wiring and an optional personal marketplace entry `[D1]`.
- Validation: there is no `codex plugin validate` subcommand in 0.167.1 `[LOCAL codex plugin --help]`. Unknown manifest fields are reported as warnings at load `[SRC core-plugins/src/agent_plugin_manifest.rs]`. Useful checks `[LOCAL codex --help]`: `codex plugin list --json --available`, `codex doctor`, `codex features list`, `codex debug prompt-input` (prints the model-visible prompt input), `--strict-config`.
- Public distribution: upload through the OpenAI plugin dashboard, which validates the package. Packages with lifecycle hooks or app references cannot be submitted `[D2]`.
- Team distribution: a Git repo holding `.agents/plugins/marketplace.json`, added with `codex plugin marketplace add owner/repo`, or declared in config with `[marketplaces.<name>]` (`source_type` = `git` or `local`, `source`, `ref`, `sparse_paths`) `[L7]`.
- Headless testing: `codex exec "<prompt>" --json` emits newline-delimited JSON events `[L12]`. Related flags: `--output-schema`, `-o/--output-last-message`, `--ephemeral`, `--skip-git-repo-check`, `--ignore-user-config` `[LOCAL codex exec --help]`.

## 9. Filesystem discovery (for `harness-discovery`)

- Binary name `codex`. `codex --version` prints `codex-cli 0.167.1` `[LOCAL]`.
- Installers: `curl -fsSL https://chatgpt.com/codex/install.sh | sh`, PowerShell `install.ps1`, `npm install -g @openai/codex`, `brew install --cask codex` `[L13]`.
- Standalone install dir (`CODEX_INSTALL_DIR`): `~/.local/bin` on macOS and Linux, `%LOCALAPPDATA%\Programs\OpenAI\Codex\bin` on Windows `[L13]`. Locally `~/.local/bin/codex` is a symlink into `~/.codex/packages/standalone/releases/<version>-<target>/bin/codex` `[LOCAL]`.
- Config home: `CODEX_HOME`, default `~/.codex` (`%USERPROFILE%\.codex` on Windows). If the variable is set the directory must exist `[L9]` `[L1]`.

| What | Path |
| --- | --- |
| User config | `$CODEX_HOME/config.toml`, profiles `$CODEX_HOME/<name>.config.toml` `[L8]` |
| Project config | `.codex/config.toml` (trusted projects only) `[L8]` |
| System config | `/etc/codex/config.toml`, `requirements.toml` for managed policy `[L8]` |
| Global instructions | `$CODEX_HOME/AGENTS.md`, `$CODEX_HOME/AGENTS.override.md` `[L4]` |
| Agents | `$CODEX_HOME/agents/*.toml`, `.codex/agents/*.toml` `[L3]` |
| Skills | `~/.agents/skills/`, `.agents/skills/`, `.codex/skills/`, `$CODEX_HOME/skills/` (deprecated), `/etc/codex/skills/` (section 2.1) |
| Hooks | `$CODEX_HOME/hooks.json`, `.codex/hooks.json`, `/etc/codex/hooks.json`, `[hooks]` in `config.toml` (section 4.1) |
| MCP servers | `[mcp_servers.*]` in `config.toml` layers, plugin `mcp.json` or `.mcp.json` (section 5) |
| Plugins | `$CODEX_HOME/plugins/cache/<marketplace>/<plugin>/<version>/`, `$CODEX_HOME/plugins/data/` (sections 7, 8) |
| Marketplaces | `[marketplaces.*]` in `config.toml`, `~/.agents/plugins/marketplace.json`, `<repo>/.agents/plugins/marketplace.json` |
| Rules | `$CODEX_HOME/rules/*.rules` (`default.rules` present) `[LOCAL]` |
| Worktrees | `$CODEX_HOME/worktrees/` `[L10]` |
| Sessions, state | `$CODEX_HOME/sessions/`, `history.jsonl`, SQLite files (`CODEX_SQLITE_HOME` overrides) `[LOCAL]` `[L9]` |
| Credentials | `$CODEX_HOME/auth.json`. Never read or copy it `[LOCAL, name only]` |

- Config precedence, highest first: CLI flags and `-c key=value`, project `.codex/config.toml` (closest to cwd wins), profile file selected with `--profile`, user `config.toml`, cloud-managed defaults, `/etc/codex/config.toml`, built-in defaults. Untrusted projects skip every `.codex/` layer (config, hooks, rules) `[L8]`.
- Table kinds seen in a real `config.toml`: `[mcp_servers.<name>]`, `[plugins."<name>@<marketplace>"]`, `[marketplaces.<name>]`, `[hooks.state."<key>"]`, `[features]`, `[projects."<path>"]` `[LOCAL, table names only]`.
- Detection recipe (inference): (1) `codex` on PATH, (2) `$CODEX_HOME` or `~/.codex/config.toml` exists, (3) parse `codex --version`, (4) `codex features list` to confirm `plugins`, `hooks`, `multi_agent` are on.

## 10. Capability summary

| Capability | Status in 0.167.1 | Evidence |
| --- | --- | --- |
| Subagents | Yes. Built-ins `default`, `worker`, `explorer` plus custom TOML agents | `multi_agent stable true` `[LOCAL codex features list]`, `[L3]` |
| Parallel execution | Yes. Several subagent threads at once, default cap 6, depth 1 | `[SRC core/src/config/mod.rs]`, `[L3]` |
| Skills | Yes. Agent Skills `SKILL.md`, explicit `$name` and implicit by description | `skill_search stable true` `[LOCAL]`, `[L2]` |
| Native hooks | Yes. 14 events, `command` and `mcp_tool` handlers, blocking and input rewrite | `hooks stable true` `[LOCAL]`, `[SRC protocol/src/hooks.rs]`, `[L1]` |
| MCP | Yes. stdio and streamable HTTP. No legacy SSE in portable packages | `[LOCAL codex mcp --help]`, `[SRC codex-mcp/src/agent_plugin_config.rs]` |
| Plugins | Yes. Agent Plugins 1.0.0 plus legacy Codex, Claude and Cursor manifests | `plugins stable true` `[LOCAL]`, `[SRC utils/plugins/src/plugin_namespace.rs]` |
| Worktree isolation | Yes. `--worktree` on `codex`, `codex exec`, `codex fork` creates a managed Git worktree under `$CODEX_HOME/worktrees`. `/worktree` in the TUI. `.worktreeinclude` copies ignored files. No per-subagent worktree option was found | `[LOCAL codex exec --help]`, `[L10]`, `[L12]` |
| Background execution | Partial. `async` hooks, background terminals (`/ps`, `/stop`), `codex exec` headless runs, `codex queue`, app-server daemon (`/daemon`) | `[L1]`, `[L12]`, `[LOCAL codex --help]` |
| Sandbox modes | `read-only`, `workspace-write`, `danger-full-access` (`-s`). Profiles `:read-only`, `:workspace`, `:danger-full-access`. Linux uses `bwrap` + `seccomp`, macOS Seatbelt, Windows MXC | `[L11]`, `[L7]` |
| Approval modes | `on-request`, `never`, or a granular table (`sandbox_approval`, `rules`, `mcp_elicitations`, `request_permissions`, `skill_approval`). `approvals_reviewer = "auto_review"` (`--approve-for-me`). `untrusted` is retired. `--dangerously-bypass-approvals-and-sandbox` disables both | `[L11]`, `[L7]`, `[LOCAL codex exec --help]` |

## Packaging implications for A-SDD (inference, not a doc statement)

- Inside `workspace-write`, `<workspace>/.git`, `<workspace>/.agents` and `<workspace>/.codex` stay read-only for model-run commands `[L11]`. The agent cannot rewrite project hooks, agents or skills from the sandbox, so the `asdd` installer must run outside it.
- One portable package covers skill + MCP server + hooks: root `plugin.json` (Agent Plugins 1.0.0), `skills/asdd/SKILL.md`, `mcp.json`, `hooks/hooks.json` referenced by `extensions.com.openai.hooks`.
- The orchestrator agent cannot travel in the plugin. Install `asdd-orchestrator.toml` into `.codex/agents/` or `~/.codex/agents/` from the `asdd` CLI, and keep the skill usable with built-in agents.
- Hooks stay inactive until the user trusts them in `/hooks`. The skill should detect this and tell the user.
- Ship the binary inside the plugin (`./bin/asdd`) for the MCP server and hooks, and install it on PATH separately for human use.

## UNVERIFIED

- Runtime behavior was not exercised: no plugin was installed, no hook was trusted, no agent was spawned. Evidence is docs, source at the tag and `--help` output.
- Docs facts cited only as `[L*]` or `[D*]` may describe 0.177.x. Items confirmed for 0.167.1 carry `[SRC]` or `[LOCAL]`.
- Per-server `extensions.com.openai` (auth) inside portable `mcp.json`: documented in `[D2]`, rejected by the CLI parser read at the tag. Dashboard behavior not tested.
- `${PLUGIN_ROOT}` expansion inside legacy `.mcp.json`: no handling found in `codex-mcp/src/plugin_config.rs`.
- Any mechanism that puts a plugin `bin/` on PATH: none found in docs or source read.
- Effective subagent limits at runtime (6 threads, depth 1): taken from source constants only.
- Extra stdin fields of `PreModelRequest` and `Interrupt` beyond the common set: not itemized.
- Windows system config path (only the Windows `hooks.json` path was seen) and the Windows binary file name.
- Which manifest wins when a root `plugin.json` without `extensions.com.openai` and a `.codex-plugin/plugin.json` both exist (docs describe the replacement rule only for the object case).
- Research tooling: the SearXNG MCP search and the local Firecrawl instance did not respond. Pages were fetched directly from the official URLs listed above.
