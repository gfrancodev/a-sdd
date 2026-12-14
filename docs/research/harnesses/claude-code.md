# Claude Code: plugin and extension format fact sheet (A-SDD adapter)

Verified on 2026-12-14 against Claude Code 2.1.346

Citation legend. `[D:page#anchor]` means `https://code.claude.com/docs/en/<page>#<anchor>` (append `.md` to the page for raw Markdown; index at https://code.claude.com/docs/llms.txt). `[L:x]` means local evidence from a Linux machine running `claude` 2.1.346 (command output, or a path under `~/.claude`). Anything confirmed by neither is tagged UNVERIFIED and repeated in the last section.

Research note. SearXNG and the local Firecrawl instance did not respond (host unreachable), so the official pages were fetched directly as Markdown from code.claude.com. The old single `plugins-reference` page no longer exists; the content is split across `plugins/manifest-reference`, `plugins/components`, `plugins/loading`, `plugins/cli-reference`, `plugins/marketplace-reference`, `plugins/create`, `plugin-evals` and `plugins/mods/*`.

## 1. Plugin manifest

- Path: `.claude-plugin/plugin.json` under the plugin root. Only the manifest lives in `.claude-plugin/`; components placed there do not load. [D:plugins/manifest-reference#manifest-file] [D:plugins/create#plugin-layout]
- The manifest is optional. Without it, components load from the standard layout and the name comes from the marketplace entry or, with `--plugin-dir`, from the directory name. [D:plugins/manifest-reference#manifest-file]
- `name` is the only required key. Unknown top-level keys are stripped (a warning in `claude plugin validate`, a failure with `--strict`). Unknown keys inside a `userConfig` option, `channels` entry, `lspServers` config or `monitors` entry are errors and the plugin does not load. [D:plugins/manifest-reference#unrecognized-fields]
- `name` rules: no spaces, `@`, `:`, path separators or control characters; kebab-case. Validate errors on names starting with `claude-`, `anthropic-`, `anthropics-`, `cc-plugin-`, or equal to `claude`, `anthropic`, `anthropics`, `claude-code`, `claude-mods`. `asdd` is acceptable. [D:plugins/manifest-reference#name]
- A `CLAUDE.md` at the plugin root is NOT loaded as context (validate warns). Instructions must ship as a skill. [D:plugins/manifest-reference#standard-layout]

| Field | Type | Notes |
| :- | :- | :- |
| `$schema` | string | Editor only, ignored at load |
| `name` | string | Required. Namespace for every component (`asdd:reviewer`) |
| `displayName` | string | UI label only |
| `version` | string | Not semver checked. Setting it pins users to that version until the string changes |
| `description`, `homepage`, `repository`, `license`, `keywords` | string / array | Metadata. `homepage` must parse as a URL |
| `author` | object | `name` required, `email` and `url` optional |
| `metadata` | object | Free-form, not read by Claude Code |
| `icon`, `documentationUrl`, `supportUrl`, `privacyPolicyUrl`, `termsOfServiceUrl` | string | Anthropic directory listing only, ignored at load |
| `defaultEnabled` | boolean | Default `true` |
| `engines` | object | `{ "claude-code": ">=2.1.400" }`. Needs v2.1.323+; v2.0.15 to v2.1.75 reject a manifest that has it |
| `dependencies` | array | `"name"`, `"name@marketplace"` or `{name, marketplace, version}` |
| `network` | object | `{ "hosts": [...] }`, declarative only, v2.1.328+ |
| `userConfig` | object | Values prompted from the user (section 7) |
| `channels` | array | Message channels bound to one of the plugin MCP servers |
| `types` | path | `.d.ts` for a mod |
| `skills` | path or array | Directories. ADDS to the default `skills/` scan. `"."` means plugin root |
| `commands` | path, array or object map | REPLACES the `commands/` scan |
| `agents` | path or array of `.md` files | Directories not accepted. REPLACES the `agents/` scan |
| `hooks` | path, inline object or array | MERGES with `hooks/hooks.json` |
| `mcpServers` | path, inline map, `.mcpb`/`.dxt` path or https URL, or array | MERGES with `.mcp.json`; a later same-name server wins |
| `lspServers` | path, inline map or array | MERGES with `.lsp.json` |
| `outputStyles`, `workflows` | path or array | REPLACE `output-styles/` and `workflows/` |
| `experimental.themes`, `experimental.monitors`, `experimental.evals` | path (monitors also inline array) | Shape may change. Defaults `themes/`, `monitors/monitors.json`, `evals/` |

Source for the table: [D:plugins/manifest-reference#fields] and [D:plugins/manifest-reference#how-each-key-combines-with-its-default-location].

Minimal manifest [D:plugins/components#explore-the-plugin-directory]:

```json
{ "name": "my-plugin", "version": "1.0.0", "description": "Review, formatting, and database tools for this team" }
```

Full example, copied from [D:plugins/manifest-reference#manifest-file] (validates when every referenced path exists):

```json
{
  "name": "deploy-tools",
  "displayName": "Deploy Tools",
  "version": "1.2.0",
  "description": "Deployment commands, a review agent, and a status monitor",
  "author": { "name": "Example Team", "email": "dev@example.com", "url": "https://example.com" },
  "homepage": "https://example.com/docs/deploy-tools",
  "repository": "https://github.com/example/deploy-tools",
  "license": "MIT",
  "keywords": ["deployment", "ci"],
  "defaultEnabled": true,
  "dependencies": ["secrets-vault"],
  "metadata": { "catalogId": "cat-123" },
  "skills": ["./extra-skills/"],
  "commands": {
    "status": { "source": "./commands/status.md", "description": "Show the current deployment status" },
    "about": { "content": "Explain what the deploy-tools plugin provides.", "description": "Describe this plugin" }
  },
  "agents": ["./agents/reviewer.md"],
  "hooks": "./config/extra-hooks.json",
  "mcpServers": { "deploy-api": { "command": "node", "args": ["${CLAUDE_PLUGIN_ROOT}/server.js"] } },
  "lspServers": "./.lsp.json",
  "outputStyles": "./styles/",
  "experimental": { "themes": "./themes/", "monitors": "./config/monitors.json" },
  "userConfig": {
    "api_token": { "type": "string", "title": "API token", "description": "Token for the deployment API", "sensitive": true }
  }
}
```

Default component locations [D:plugins/manifest-reference#standard-layout]:

| Component | Default location |
| :- | :- |
| Skills | `skills/<name>/SKILL.md` (a lone `SKILL.md` at the root loads as one skill when there is no `skills/` and no `skills` key) |
| Commands (legacy) | `commands/*.md`, subfolders add a `:` segment |
| Agents | `agents/**/*.md` |
| Hooks | `hooks/hooks.json` |
| MCP servers | `.mcp.json` |
| LSP servers | `.lsp.json` |
| Output styles, workflows, themes | `output-styles/*.md`, `workflows/*.js`, `themes/*.json` |
| Monitors | `monitors/monitors.json` |
| Executables | `bin/` |

Path rules: every manifest path is relative to the plugin root and must start with `./` (exceptions: `skills` accepts `"."`, `mcpServers` accepts an https bundle URL). It must exist and resolve inside the root; `..`, escaping symlinks and, on macOS and Linux, backslashes are rejected. When a replacing key is set, the default folder is ignored with a warning; list the default explicitly to keep it (`"commands": ["./commands/", "./extras/"]`). [D:plugins/manifest-reference#path-rules] [D:plugins/loading#paths-that-escape-the-plugin-directory]

## 2. Skills in a plugin

- Location `skills/<skill-name>/SKILL.md`. Extra directories through the `skills` manifest key are added to the default scan. [D:plugins/components#skills]
- Namespacing: command `/<plugin>:<directory>`. Frontmatter `name` replaces only the last segment (`name: fancy` gives `/my-plugin:fancy`), and the bare `/fancy` also works unless taken. Plugin skills never collide with user or project skills. [D:skills#how-a-skill-gets-its-command-name] [D:skills#resolve-skills-that-share-a-name]
- All frontmatter fields are optional; only `description` is recommended. Unknown fields are ignored silently. Frontmatter is read only if `---` is the first line. Field names are lowercase with hyphens, except `when_to_use`. [D:skills#frontmatter-reference]

| Field | Meaning |
| :- | :- |
| `name` | Command name, defaults to the directory name |
| `description`, `when_to_use` | Listing text. Combined text is cut at 1,536 characters per skill |
| `argument-hint`, `arguments` | Autocomplete hint; named positional arguments for `$name` substitution |
| `disable-model-invocation` | `true`: Claude cannot invoke it on its own, the description is not in context, and it cannot be preloaded into subagents |
| `user-invocable` | `false`: hidden from the `/` menu, only Claude invokes it |
| `allowed-tools` | Tools pre-approved while the skill is active (space or comma separated string, or YAML list). The grant clears on the next user message |
| `disallowed-tools` | Tools removed during the invoking turn |
| `model`, `effort` | Per-turn model (`inherit` allowed) and effort (`low`, `medium`, `high`, `xhigh`, `max`) |
| `context`, `agent`, `background` | `context: fork` runs the skill as the prompt of a new subagent of type `agent`; it runs in the background unless `background: false` |
| `hooks` | Hook map scoped to the skill, registered on first invocation; supports `once` |
| `paths` | Globs that activate the skill |
| `shell` | `bash` or `powershell` for injected commands |
| `metadata`, `license`, `compatibility` | Accepted, not acted on (Agent Skills spec fields) |

- Portability: claude.ai uploads and the Skills API accept only `name`, `description`, `license`, `compatibility`, `metadata`, `allowed-tools`; any other key is a hard error there. [D:skills#using-skill-frontmatter-outside-claude-code]
- Listing budget: the listing always contains every skill name; descriptions are dropped, least-invoked first, when the listing exceeds 1% of the model context window (fallback 8,000 characters). Tunable with `skillListingBudgetFraction`, `skillListingMaxDescChars` or the env var `SLASH_COMMAND_TOOL_CHAR_BUDGET`. [D:skills#skill-descriptions-are-cut-short] [D:env-vars]
- Hiding from the model: `disable-model-invocation: true` removes the description from context. The `skillOverrides` setting (`on`, `name-only`, `user-invocable-only`, `off`) does NOT apply to plugin skills. [D:skills#control-who-invokes-a-skill] [D:skills#override-skill-visibility-from-settings]
- Readable from disk without being listed: files that are not `SKILL.md` are never listed. Supporting files next to a `SKILL.md` are loaded on demand, and `${CLAUDE_PLUGIN_ROOT}` can reference "files bundled anywhere in the plugin, including resources shared between the plugin's skills". So the one public skill can point at unlisted playbooks under the plugin root. [D:skills#add-supporting-files] [D:skills#available-string-substitutions]
- Substitutions in the skill body and in Bash rules of `allowed-tools`: `$ARGUMENTS`, `$ARGUMENTS[N]`, `$N`, `$name`, `${CLAUDE_SESSION_ID}`, `${CLAUDE_EFFORT}`, `${CLAUDE_SKILL_DIR}` (the skill subdirectory, not the plugin root), `${CLAUDE_PROJECT_DIR}`, and in plugin skills `${CLAUDE_PLUGIN_ROOT}` and `${CLAUDE_PLUGIN_DATA}`. [D:skills#available-string-substitutions]
- Lifecycle: the rendered content stays in context after invocation; after auto-compaction each skill keeps its first 5,000 tokens within a shared 25,000 token budget. Keep `SKILL.md` under 500 lines. [D:skills#skill-content-lifecycle] [D:skills#add-supporting-files]

Pattern from the docs for running a bundled script without a prompt:

```yaml
---
name: render-chart
description: Render a chart from a CSV file
allowed-tools: Bash("${CLAUDE_SKILL_DIR}/scripts/render.sh" *)
---
Run `"${CLAUDE_SKILL_DIR}/scripts/render.sh" <csv-file>` to render the chart.
```

## 3. Subagents in a plugin

- Location `agents/*.md`, scanned recursively. Body is the system prompt. Identifier `<plugin>:<name>`; subfolders become segments (`agents/review/security.md` is `my-plugin:review:security`). Frontmatter `name` replaces only the file-name segment. Files listed in the `agents` manifest key lose their subfolder segments. [D:plugins/components#agents]
- Plugin agents have the lowest priority among same-name agents (managed, `--agents`, project, user, plugin). [D:sub-agents#choose-the-subagent-scope]
- Supported in plugin agents: `name`, `description`, `model`, `effort`, `maxTurns`, `autoCompactWindow`, `tools`, `disallowedTools`, `skills`, `memory`, `background`, `omitClaudeMd`, `isolation` (only `worktree`), `color`, and `experimental.cacheTtl`. [D:plugins/components#frontmatter-fields-in-plugin-agents]
- IGNORED in plugin agents: `permissionMode`, `hooks`, `mcpServers`, `initialPrompt`. Ship hooks and MCP servers at plugin level instead. [same]
- Field notes [D:sub-agents#frontmatter-reference]: field names are camelCase and unknown ones are ignored silently; `name` max 256 characters and cannot contain `:`; `tools` omitted means inherit everything; `model` accepts `sonnet`, `opus`, `haiku`, `fable`, a full id or `inherit`; `skills` preloads full skill content (first 32 names, never skills with `disable-model-invocation: true`); `memory` is `user`, `project` or `local`; `color` is one of `red`, `blue`, `green`, `yellow`, `purple`, `orange`, `pink`, `cyan`; `effort` is `low` to `max`.
- A plugin agent with unparseable frontmatter still loads under its file name with description `Agent from <plugin> plugin`. [D:plugins/components#frontmatter-fields-in-plugin-agents]
- Invocation: automatic delegation by description; natural language; `@agent-<plugin>:<name>` mention; whole session with `claude --agent <name>` or `--agent <plugin>:<name>`, or the `agent` setting. The tool is named `Agent` (inputs `prompt`, `description`, `subagent_type`, `model`). [D:sub-agents#invoke-subagents-explicitly] [D:hooks#pretooluse-input]
- Background by default: a subagent Claude spawns from the main conversation starts in the background (interactive sessions; in `-p` and the SDK Claude may wait). Background subagents keep MCP tools plus a reduced built-in set (`Read`, `Grep`, `Glob`, `Bash`, `Edit`, `Write`, `Skill`, `WebFetch`, `WebSearch`, `TodoWrite`, `EnterWorktree`, `Monitor`, `SendMessage` and a few more). Never available to subagents: `AskUserQuestion`, `EnterPlanMode`, `Workflow`, `ScheduleWakeup`. [D:sub-agents#run-subagents-in-foreground-or-background] [D:sub-agents#available-tools]
- Nesting: subagents can spawn subagents up to 3 layers (`CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH`). Concurrency: at least 20 running subagents per session (`CLAUDE_CODE_MAX_CONCURRENT_SUBAGENTS`). [D:sub-agents#let-subagents-spawn-their-own-subagents] [D:sub-agents#concurrent-subagent-limit]
- Hook `agent_type` for a plugin agent is the scoped id; matchers need anchors: `^my-plugin:reviewer$`. [D:hooks#subagentstart]

Example [D:plugins/components#agents]:

```markdown
---
name: security-reviewer
description: Reviews code changes for security issues. Use after edits to authentication or input handling.
model: sonnet
---
You are a security reviewer. Read the changed files and report injection, authentication, and secrets-handling risks.
```

## 4. Hooks

### 4.1 File format

Plugin hooks live in `hooks/hooks.json`: an optional top-level `description` plus a required top-level `"hooks"` wrapper around the event map (a file without the wrapper fails to load). The inline `hooks` manifest key is the event map itself, with no wrapper. Plugin hooks register when the session loads the plugin, merge with user and project hooks, and also run inside subagents. [D:plugins/components#hooks] [D:plugins/manifest-reference#hooks] [D:hooks#hook-locations]

```json
{
  "description": "Automatic code formatting",
  "hooks": {
    "PostToolUse": [
      {
        "matcher": "Write|Edit",
        "hooks": [
          { "type": "command", "command": "${CLAUDE_PLUGIN_ROOT}/scripts/format.sh", "args": [], "timeout": 30 }
        ]
      }
    ]
  }
}
```

### 4.2 Matchers [D:hooks#matcher-patterns]

- `"*"`, `""` or omitted: match all. Only letters, digits, `_`, `-`, spaces, `,` and the pipe character: exact string or list of exact strings. Any other character: unanchored JavaScript regex (`Edit.*` also matches `NotebookEdit`; anchor with `^` and `$`).
- MCP tools are `mcp__<server>__<tool>`; the bare prefix `mcp__memory` matches nothing, write `mcp__memory__.*`. Plugin MCP tools are `mcp__plugin_<plugin>_<server>__<tool>`. [D:hooks#match-mcp-tools]
- Per-handler `if` field: one permission rule such as `"Bash(git *)"` or `"Edit(*.ts)"`, evaluated only on tool events and `PreSkillShellCommand`; on other events a handler with `if` never runs. Best effort only. [D:hooks#common-fields]

### 4.3 Handler types and fields [D:hooks#hook-handler-fields]

| Type | Specific fields | Default timeout |
| :- | :- | :- |
| `command` | `command`, `args` (exec form, no shell), `async`, `asyncRewake`, `shell` (`bash` or `powershell`), `onFailure` | 600 s |
| `http` | `url`, `headers`, `allowedEnvVars`, `onFailure` (POST of the input JSON) | 600 s |
| `mcp_tool` | `server` (plugin servers: `plugin:<plugin>:<server>`), `tool`, `input` with `${tool_input.x}` substitution, `onFailure` | 600 s |
| `prompt` | `prompt` (`$ARGUMENTS` is the input JSON), `model`, `continueOnBlock`; model answers `{ok, reason, impossible}` | 30 s |
| `agent` (experimental) | `prompt`, `model`; subagent with tools, up to 50 turns, runs in `dontAsk` mode | 60 s |

- Common fields: `type`, `if`, `timeout` (seconds), `statusMessage`, `once` (skill frontmatter only). [D:hooks#common-fields]
- Event-specific default timeouts: `UserPromptSubmit`, `Interrupt`, `PreModelSwitch`, `PostModelSwitch` 30 s; `MessageDisplay` 10 s; `SessionEnd` shares a 1.5 s budget. [D:hooks#timeouts]
- Exec form (`args` present) spawns `command` directly; shell form runs `sh -c` (Git Bash or PowerShell on Windows). Prefer exec form with path placeholders; in shell form wrap `"${CLAUDE_PLUGIN_ROOT}"` in double quotes. [D:hooks#exec-form-and-shell-form]
- `onFailure: "block"` (v2.1.295+) makes a failed start, a non 0/2 exit, invalid JSON or a timeout block the action. Without it a broken policy hook fails open, including a timed-out `PreToolUse` hook. No effect on `Stop`, `SubagentStop`, `TaskCompleted`, `TeammateIdle` or async hooks. [D:hooks#block-the-action-when-a-hook-fails]
- Type support: all five types on `PreToolUse`, `PostToolUse`, `PostToolUseFailure`, `PostToolBatch`, `PermissionDenied`, `Stop`, `SubagentStop`, `TaskCreated`, `TaskCompleted`, `TeammateIdle`, `UserPromptSubmit`, `UserPromptExpansion`. `SessionStart` supports only `command` and `mcp_tool` (and `mcp_tool` is skipped at launch because MCP is not connected yet). `Setup` supports only `command`. The rest support `command`, `http`, `mcp_tool`. [D:hooks#prompt-based-hooks] [D:hooks#events-that-fire-before-mcp-servers-are-available]
- Matching hooks run in parallel; identical handlers across settings files run once, but a plugin copy stays separate. [D:hooks#hook-handler-fields]
- Observed locally but not in the docs: `holdsTools`, `rewakeMessage`, `rewakeSummary` in an official plugin hooks file. Semantics UNVERIFIED. [L:~/.claude/plugins/marketplaces/claude-plugins-official/plugins/security-guidance/hooks/hooks.json]

### 4.4 Input (stdin JSON for command hooks, POST body for http)

Common fields [D:hooks#common-input-fields]: `session_id`, `transcript_path`, `cwd`, `hook_event_name`, plus `prompt_id` (absent until the first user input), `scratchpad_dir`, `permission_mode` (`default`, `plan`, `acceptEdits`, `auto`, `dontAsk`, `bypassPermissions`; not on every event), `effort.level` (tool-context events), and `agent_id` / `agent_type` when the hook fires inside a subagent or a `--agent` session.

```json
{
  "session_id": "abc123",
  "prompt_id": "550e8400-e29b-41d4-a716-446655440000",
  "transcript_path": "/home/user/.claude/projects/.../transcript.jsonl",
  "cwd": "/home/user/my-project",
  "permission_mode": "default",
  "hook_event_name": "PreToolUse",
  "tool_name": "Bash",
  "tool_input": { "command": "npm test", "description": "Run test suite", "timeout": 120000, "run_in_background": false },
  "tool_use_id": "toolu_01ABC123..."
}
```

Complete event list (35) with the matcher target, event-specific fields as shown in each event's docs section, and the effect of exit code 2. Sources: [D:hooks#hook-lifecycle], [D:hooks#matcher-patterns], [D:hooks#exit-code-2-behavior-per-event], and `[D:hooks#<event>-input]` per row. Fields come from the docs examples; optional extras may exist.

| Event | Matcher filters | Event-specific input fields | Exit 2 |
| :- | :- | :- | :- |
| `SessionStart` | `startup`, `resume`, `clear`, `compact`, `fork` | `source`, optional `model`, `agent_type`, `session_title`; on resume or fork also `seconds_since_last_response`, `context_tokens`, `prompt_cache_likely_expired`, `estimated_cache_write_usd` | No block, stderr to user |
| `Setup` | `init`, `maintenance` | `trigger` | Ignored |
| `InstructionsLoaded` | `session_start`, `nested_traversal`, `path_glob_match`, `include`, `compact` | `file_path`, `memory_type`, `load_reason` | Ignored |
| `UserPromptSubmit` | none | `prompt`, optional `session_title` | Blocks the prompt |
| `UserPromptExpansion` | command name | `expansion_type`, `command_name`, `command_args`, `command_source`, `prompt` | Blocks the expansion |
| `PreSkillShellCommand` | `Bash`, `PowerShell` | `tool_name`, `tool_input.command`, `tool_use_id`, `command_name`, `command_source`, `invoked_by` | Blocks the command |
| `PreToolUse` | tool name | `tool_name`, `tool_input`, `tool_use_id`, `mcp_server` {`name`, `source`} for MCP tools | Blocks the tool call |
| `PermissionRequest` | tool name | `tool_name`, `tool_input`, `permission_suggestions` | Not a decision |
| `PermissionDenied` | tool name | `tool_name`, `tool_input`, `tool_use_id`, `reason` | Ignored |
| `PostToolUse` | tool name | `tool_name`, `tool_input`, `tool_response`, `tool_use_id`, optional `duration_ms` | stderr shown to Claude |
| `PostToolUseFailure` | tool name | `tool_name`, `tool_input`, `tool_use_id`, `error`, `is_interrupt`, `duration_ms` | stderr shown to Claude |
| `PostToolBatch` | none | `tool_calls[]` of {`tool_name`, `tool_input`, `tool_use_id`, `tool_response`} | Stops the loop before the next model call |
| `Notification` | notification type (`permission_prompt`, `idle_prompt`, `agent_needs_input`, `agent_completed`, and others) | `message`, `notification_type` | Ignored |
| `MessageDisplay` | none | `turn_id`, `message_id`, `index`, `final`, `delta` | Original text shown |
| `SubagentStart` | agent type | `agent_id`, `agent_type` | No block |
| `SubagentStop` | agent type | `stop_hook_active`, `agent_id`, `agent_type`, `agent_transcript_path`, `last_assistant_message`, `background_tasks`, `session_crons` | Keeps the subagent working |
| `TaskCreated` | none | `task_id`, `task_subject`, `task_description`, `teammate_name`, `team_name` | Rolls back the task |
| `TaskCompleted` | none | same as `TaskCreated` | Task stays open |
| `Stop` | none | `stop_hook_active`, `last_assistant_message`, `background_tasks[]`, `session_crons[]` | Claude keeps working |
| `StopFailure` | error type (`rate_limit`, `server_error`, and others) | `error`, `error_details`, `last_assistant_message` | Ignored |
| `Interrupt` | `user`, `session`, `system` | `source`, `reason`, `via` | Ignored |
| `TeammateIdle` | none | `teammate_name`, `team_name` | Teammate keeps working |
| `ConfigChange` | `user_settings`, `project_settings`, `local_settings`, `policy_settings`, `skills` | `source`, `file_path` | Blocks the reload (not policy) |
| `CwdChanged` | none | `old_cwd`, `new_cwd` | No block |
| `DirectoryAdded` | `slash_command`, `register_repo_root` | `directory`, `source` | No block |
| `FileChanged` | literal file names to watch | `file_path`, `event` | No block |
| `WorktreeCreate` | none | `name` | Any non-zero exit fails creation |
| `WorktreeRemove` | none | `worktree_path` | Non-zero fails removal |
| `PreCompact` | `manual`, `auto` | `trigger`, `custom_instructions` | Blocks compaction |
| `PostCompact` | `manual`, `auto` | `trigger`, `compact_summary` | No block |
| `PreModelSwitch` | canonical target model | `from_model`, `to_model`, `requested_model`, `source`, `context_tokens`, `prompt_cache_warm`, `cache_ttl`, `estimated_cache_write_usd`, `pricing` | Blocks the switch |
| `PostModelSwitch` | canonical target model | same, `source` may also be `auto` or `resume` | No block |
| `Elicitation` | MCP server name | `mcp_server_name`, `message`, `mode`, `requested_schema` | Declines the request |
| `ElicitationResult` | MCP server name | `mcp_server_name`, `action`, `content`, `mode` | Response becomes decline |
| `SessionEnd` | `clear`, `resume`, `logout`, `prompt_input_exit`, `other` | `reason` | No block |

### 4.5 Output contract

- Exit 0: success; stdout is parsed as JSON only when it is exactly one JSON object. Exit 2: blocking error where the event can block, stderr is the reason. Any other exit: non-blocking error, the action proceeds (unless `onFailure: "block"`). Valid JSON printed with an exit other than 0 or 2 still decides (with `onFailure: "block"` that run counts as a failure instead); with exit 2 a `PreToolUse` call stays blocked even if the JSON says `allow`. [D:hooks#exit-code-output]
- Plain-text stdout on exit 0 is added to Claude's context only for `UserPromptSubmit`, `UserPromptExpansion`, `SessionStart` and `PostModelSwitch`; for `PreCompact` it becomes compaction instructions. Claude never sees stderr of an exit-0 hook. [D:hooks#exit-code-0]
- Universal JSON fields: `continue` (false ends the turn; does not by itself block a `PreToolUse` call), `stopReason`, `systemMessage` (warning to the user), `terminalSequence`, `suppressOutput` (no effect). [D:hooks#json-output]
- `additionalContext`, `systemMessage`, `initialUserMessage` and plain stdout are capped at 10,000 characters each; overflow is saved to a file and replaced by a path plus a 2,000 character preview. [D:hooks#json-output]
- `additionalContext` is wrapped in a system reminder. Write it as factual statements, not as imperative system commands, or prompt-injection defenses may surface it to the user. [D:hooks#add-context-for-claude]
- Top-level `decision: "block"` + `reason` is the pattern for `UserPromptSubmit`, `UserPromptExpansion`, `PostToolUse`, `PostToolUseFailure`, `PostToolBatch`, `Stop`, `SubagentStop`, `ConfigChange`, `PreCompact`. `hookSpecificOutput` (must carry `hookEventName`) is the pattern for `PreToolUse`, `PermissionRequest`, `PermissionDenied` and the context-only events. [D:hooks#decision-control]

```json
{ "hookSpecificOutput": { "hookEventName": "PreToolUse", "permissionDecision": "allow",
    "permissionDecisionReason": "My reason here", "updatedInput": { "field_to_modify": "new value" },
    "additionalContext": "Current environment: production. Proceed with caution." } }
```

```json
{ "decision": "block", "reason": "Test suite must pass before proceeding" }
```

### 4.6 What the eight key events can do

- `SessionStart`: cannot block. `hookSpecificOutput` accepts `additionalContext` (inserted before the first prompt), `initialUserMessage` (only `-p`, SDK, VS Code, cloud), `sessionTitle`, `watchPaths`, `reloadSkills`. Can write `export` lines to `$CLAUDE_ENV_FILE` to set environment for later Bash commands. Runs again on resume, clear and compact. A plugin that finishes loading after session start can miss the first prompt. [D:hooks#sessionstart]
- `UserPromptSubmit`: can block (`decision: "block"` or exit 2) and add `additionalContext`, `sessionTitle`, `suppressOriginalPrompt`. It CANNOT rewrite the prompt. Also fires for scheduled tasks, background subagent reports and cross-session messages. A timed-out hook is discarded and the prompt proceeds. For a plugin hook, exit 2 with a "No such file" stderr is treated as a missing script, not a block. [D:hooks#userpromptsubmit] [D:hooks#exit-code-output]
- `PreToolUse`: `permissionDecision` `allow`, `deny`, `ask` or `defer` (`defer` only in `-p`), `permissionDecisionReason`, `updatedInput` (replaces the whole input object), `additionalContext`. Precedence across hooks: deny, defer, ask, allow. `allow` does not bypass deny or ask permission rules. Top-level `decision` here is deprecated. Does not fire for `@file` mentions or skill-injected shell commands. [D:hooks#pretooluse-decision-control] [D:hooks#pretooluse]
- `PostToolUse`: cannot undo. `decision: "block"` + `reason` attaches feedback; `additionalContext`; `updatedToolOutput` replaces what Claude sees (must match the tool output shape); `updatedMCPToolOutput`; `classifierContext`. Does not fire when Bash or an outside process edits a file (use `FileChanged`). [D:hooks#posttooluse-decision-control]
- `Stop`: `decision: "block"` + `reason`, or exit 2, makes Claude continue; `hookSpecificOutput.additionalContext` continues with non-error feedback. Check `stop_hook_active`. Claude Code ends the turn after 8 consecutive continuations (`CLAUDE_CODE_STOP_HOOK_BLOCK_CAP`). Not fired on user interrupt or API error. [D:hooks#stop]
- `SubagentStop`: same controls as `Stop`, the text goes to the subagent; `hookEventName` must be `SubagentStop`. Also fires for internal agents (prompt suggestions, `/btw`), where `agent_type` is the session's own agent name or empty; a matcher that names agent types skips the empty case. To add context to the parent after a foreground subagent returns, use `PostToolUse` on the `Agent` tool. [D:hooks#subagentstop]
- `PreCompact`: exit 2 or `decision: "block"` blocks compaction; exit-0 stdout becomes instructions for the summary. `systemMessage` and `continue` are discarded. [D:hooks#precompact]
- `SessionEnd`: no control and JSON output is discarded. Default budget 1.5 s for all hooks together; a `timeout` on a plugin-provided hook does NOT raise the budget (only settings-file hooks or `CLAUDE_CODE_SESSIONEND_HOOKS_TIMEOUT_MS` do). Spawn a detached process for longer work. [D:hooks#sessionend]

### 4.7 Environment variables [D:plugins/manifest-reference#environment-variables] [D:hooks#reference-scripts-by-path] [D:env-vars]

- Placeholders `${CLAUDE_PLUGIN_ROOT}`, `${CLAUDE_PLUGIN_DATA}`, `${CLAUDE_PROJECT_DIR}` resolve anywhere in hook `command` and `args`, and are exported to the hook process together with `CLAUDE_PLUGIN_OPTION_<KEY>` for each `userConfig` option.
- `CLAUDE_PROJECT_DIR` is the directory the session started in and does not follow worktree entry; read `cwd` from stdin for the current directory.
- `CLAUDE_ENV_FILE` is available only to `SessionStart`, `Setup`, `CwdChanged` and `FileChanged` hooks. [D:hooks#persist-environment-variables]
- Subprocess markers: `CLAUDECODE=1`, `CLAUDE_CODE_SESSION_ID`, `CLAUDE_EFFORT`; `CLAUDE_CODE_REMOTE=true` in cloud sessions. There is no `CLAUDE_MODEL` variable.
- `${user_config.KEY}` works only in exec-form `args`; a shell-form command that references it fails. [D:plugins/manifest-reference#fields-that-run-through-a-shell]
- Command hooks run without a controlling terminal, with the user's full permissions. Async hooks (`async: true`) cannot block. [D:hooks#hook-input-and-output] [D:hooks#run-hooks-in-the-background]

## 5. MCP servers from a plugin

- Two places, both loaded: `.mcp.json` at the plugin root (same shape as a project `.mcp.json`; the `mcpServers` wrapper is optional) and the `mcpServers` manifest key. `.mcp.json` loads first; a manifest server with the same name replaces it. [D:plugins/components#mcp-servers] [D:plugins/manifest-reference#mcpservers]
- Transports: stdio, http, sse, ws. Servers start automatically when the plugin is enabled. [D:mcp#plugin-provided-mcp-servers]
- Expansion: `${CLAUDE_PLUGIN_ROOT}`, `${CLAUDE_PLUGIN_DATA}`, `${CLAUDE_PROJECT_DIR}` in `command`, `args`, `env` (stdio) and `url`, `headers`, `headersHelper` (remote); the same three are exported to stdio server processes. `${VAR}` and `${VAR:-default}` expand from the environment; `${user_config.KEY}` from plugin options. Credential-like variables (for example `ANTHROPIC_API_KEY`) read as empty in remote `url` and `headers`. [D:mcp#environment-variable-expansion-in-mcp-json] [D:plugins/manifest-reference#where-each-variable-resolves]
- Naming: server is `plugin:<plugin>:<server>` (shown in `/mcp`, used in `mcp_tool` hooks). Tools are `mcp__plugin_<plugin>_<server>__<tool>`, with characters outside `A-Z a-z 0-9 _ -` replaced by `_`. Use the full name in permission rules, `allowed-tools`, agent `tools` and hook matchers. [D:mcp#plugin-provided-mcp-servers]
- Precedence when duplicated: local, project, user, plugin, claude.ai connectors; plugins are matched by endpoint (same command or URL). [D:mcp#scope-hierarchy-and-precedence]
- A project-scope plugin (checked into a repo) needs per-server approval and cannot use `.mcpb` bundles. [D:plugins/loading#trust-check-and-component-limits-for-repository-plugins]
- `claude plugin validate` checks MCP entries (v2.1.281+). MCP tool schemas are deferred by default and loaded through tool search. [D:plugins/manifest-reference#validate-the-manifest] [D:claude-directory]

```json
{ "mcpServers": { "db": { "command": "node", "args": ["${CLAUDE_PLUGIN_ROOT}/server.js"], "env": { "DB_URL": "${DB_URL}" } } } }
```

## 6. Executables

- Yes. Files in `bin/` at the plugin root are on the `PATH` of the Bash tool's shell while the plugin is enabled, so `asdd` can be run as a bare command. Entries come AFTER the user's own `PATH`, so a plugin cannot shadow a system command (and an already installed `asdd` wins). [D:plugins/components#executables]
- claude.ai and Cowork refuse to install a plugin with a top-level `bin/`. [same]
- `CLAUDE_PLUGIN_ROOT` and friends are NOT in the environment of Bash tool commands. In skill, command and agent Markdown write `${CLAUDE_PLUGIN_ROOT}/...` and it is substituted inline at load time. Hooks, MCP and LSP processes do get the variables. [D:plugins/manifest-reference#where-each-variable-resolves]
- Whether plugin `bin/` is also on the `PATH` of hook processes is UNVERIFIED; reference `"${CLAUDE_PLUGIN_ROOT}/bin/asdd"` explicitly in hooks.
- `${CLAUDE_PLUGIN_ROOT}` changes on every version; keep state in `${CLAUDE_PLUGIN_DATA}` (`~/.claude/plugins/data/<id>/`). [D:plugins/components#path-variables-and-persistent-data]

## 7. Other plugin components

- Commands (legacy): `commands/<file>.md` becomes `/<plugin>:<file>`; same frontmatter as skills except `name` and `paths`. The `commands` object map accepts `source` or `content`, plus `description`, `argumentHint`, `model`, `allowedTools`. [D:plugins/components#commands] [D:plugins/manifest-reference#commands]
- Output styles: `output-styles/<name>.md`, shown as `<plugin>:<name>`; frontmatter `name`, `description`, `keep-coding-instructions`, `force-for-plugin` (applies the style whenever the plugin is enabled). [D:plugins/components#themes-and-output-styles] [D:output-styles]
- LSP servers: `.lsp.json` maps server name to config with no wrapper; required `command` and `extensionToLanguage`. The plugin does not install the binary. [D:plugins/components#lsp-servers]
- Monitors (experimental): `monitors/monitors.json` array of `{name, command, description, when}`, `when` is `always` or `on-skill-invoke:<skill>`. Output lines reach Claude as notifications. They do not start in `-p` mode, do not load for project-scope plugins, and run outside the sandbox. [D:plugins/components#monitors]
- Workflows: `workflows/*.js`, run as `/<plugin>:<meta.name>`. Themes: `themes/*.json`. Channels: `channels` entries bound to an MCP server. [D:workflows#distribute-a-workflow-in-a-plugin] [D:plugins/components#channels]
- Mods: a `modules` key in `hooks/hooks.json` lists JavaScript hook modules that run inside Claude Code and can draw UI; tested with `claude plugin test`. [D:plugins/components#hooks] [D:plugins/mods/overview]
- `userConfig`: options with `type` (`string`, `number`, `boolean`, `directory`, `file`), `title`, `description` (all required), optional `required`, `default`, `options`, `multiple`, `sensitive`, `min`, `max`. Non-sensitive values go to `pluginConfigs` in user `settings.json`, sensitive ones to the credential store. The dialog opens on `/plugin` install or enable; `claude plugin install` never prompts (use `--config KEY=VALUE` or `claude plugin configure <name>@<marketplace> --values-stdin`). [D:plugins/manifest-reference#user-configuration] [D:plugins/cli-reference#plugin-configure]
- Node dependencies: for cached marketplace plugins, a root `package.json` plus `package-lock.json`, `npm-shrinkwrap.json` or `bun.lock` is installed automatically with `--ignore-scripts`, registry packages only, 60 s limit. [D:plugins/loading#node-js-package-dependencies]
- Plugin dependencies: `dependencies` in the manifest or marketplace entry; `claude plugin prune` removes unused auto-installed ones. [D:plugins/dependencies] [L:claude plugin --help]
- `settings.json` at the plugin root: not described anywhere in the current docs. The 2.1.346 binary still contains the messages "A plugin's `agent` setting is deprecated and will stop applying in a future release." and "subagentStatusLine is deprecated in favor of mods and will stop working in a future release", and `claude plugin validate --json` emits `runs.subagentStatusLine`. Treat it as deprecated and do not use it. [L:strings in ~/.local/share/claude/versions/2.1.346] [L:claude plugin validate --json]

## 8. Distribution and testing

Marketplace file: `.claude-plugin/marketplace.json` at the marketplace root. Required `name`, `owner` (`name` required), `plugins`. Optional `description`, `version`, `metadata.pluginRoot`, `forceRemoveDeletedPlugins`, `allowCrossMarketplaceDependenciesOn`, `renames`. Entry: required `name` and `source`; optional `description`, `version`, `category`, `tags`, `strict` (default true), `dependencies`, `engines`, `defaultEnabled`, `displayName`, plus any `plugin.json` field. [D:plugins/marketplace-reference#top-level-fields] [D:plugins/marketplace-reference#plugin-entries]

```json
{
  "name": "asdd-marketplace",
  "owner": { "name": "Example Org" },
  "description": "Marketplace for the A-SDD plugin",
  "plugins": [
    { "name": "asdd", "source": "./plugins/asdd", "description": "Autonomous spec-driven development" },
    { "name": "formatter", "source": { "source": "github", "repo": "your-org/formatter", "ref": "v1.2.0" } }
  ]
}
```

(Adapted from the entry examples in [D:plugins/marketplace-reference#plugin-sources].)

- Plugin source types: relative path (`./...`, resolved from the marketplace root, not usable when the marketplace itself was added by `url`), `github` {`repo`, `ref`, `sha`}, `url` {`url`, `ref`, `sha`}, `git-subdir` {`url`, `path`, `ref`, `sha`}, `npm` {`package`, `version`, `registry`}, `archive` {`url`, `sha256`}, `command`. [D:plugins/marketplace-reference#plugin-sources]
- When the plugin has its own `plugin.json`, entry-level `mcpServers`, `lspServers`, `userConfig`, `channels` do not apply; entry `hooks` must be inline. Marketplace names such as `claude-plugins-official`, `inline`, `builtin`, `skills-dir`, `synced` are reserved. [D:plugins/marketplace-reference#how-an-entry-combines-with-plugin-json] [D:plugins/marketplace-reference#reserved-names]
- Marketplace sources (`claude plugin marketplace add <source>` or `extraKnownMarketplaces` in settings): `github` (`owner/repo[@ref]`), `git`, `url` (direct link to the JSON), `file`, `directory`, `settings`. [D:plugins/marketplace-reference#marketplace-sources]

`claude plugin` subcommands [L:claude plugin --help] [D:plugins/cli-reference]:

| Command | Purpose |
| :- | :- |
| `install <plugin>[@marketplace]` (`i`) | Flags `-s user/project/local` (default user), `--marketplace <source>`, `--config key=value`, `--json`, `-y` |
| `uninstall` (`remove`), `enable`, `disable`, `update` | `uninstall --keep-data` preserves the data directory; `update` needs a restart or `/reload-plugins` |
| `list` | `--json`, `--available`, `--data-size` |
| `validate <path>` | `--strict`, `--json`, `--profile directory`. Exit 0 pass, 1 fail, 2 validator error. Checks manifest, skill, agent and command frontmatter, hooks file, MCP entries |
| `details <name>` | Component inventory and projected always-on token cost |
| `eval [target]`, `eval init` | Runs `<eval dir>/**/case.yaml` or `prompt.md` + `graders/*.md` (default dir `evals/`) with and without the plugin; `--json`, `-j`, `--case`, `--max-cost-usd`, `--mocks` |
| `init <name>` (`new`) | Scaffolds `~/.claude/skills/<name>/` as `<name>@skills-dir`; `--with skills agents hooks mcp lsp output-style channel` |
| `configure`, `tag`, `test`, `prune`, `restore-set-aside` | Options, release tag `<name>--v<version>`, mod tests, dependency cleanup |
| `marketplace add / list / remove / update` | `add --scope`, `--sparse <paths>` |

Local development flow [D:plugins/create#develop-without-a-marketplace] [D:plugins/create#test-and-debug]:

1. `claude plugin validate ./asdd --strict`.
2. `claude --plugin-dir ./asdd` (repeatable; accepts a directory, a `.zip`, or a folder of plugins). Loads in place for that session as `<name>@inline` and overrides an installed plugin of the same manifest name. `--plugin-url <zip-url>` and the env var `CLAUDE_CODE_PLUGIN_DIRS` are equivalents.
3. Edit, then `/reload-plugins` in the session (a reload that adds or removes MCP tools needs `--force`). Inspect `/plugin` (Installed and Errors tabs), `/hooks`, `/mcp`.
4. `claude --plugin-dir ./asdd plugin list` and `claude --plugin-dir ./asdd plugin details asdd`.
5. Hook debugging: `claude --debug` writes `~/.claude/debug/<session-id>.txt`; `claude --debug-file <path>` picks the file. [D:hooks#debug-hooks]
6. Persistent without a marketplace: a folder with `.claude-plugin/plugin.json` under `~/.claude/skills/<name>/` (or `<project>/.claude/skills/<name>/`, trust required) auto-loads as `<name>@skills-dir`.
7. A relative-path plugin in a marketplace added from a local path also loads in place, so edits apply at the next session or reload without a version bump. [D:plugins/loading#in-place-and-copied-plugins]

On-disk layout, root `~/.claude/plugins` (override `CLAUDE_CODE_PLUGIN_CACHE_DIR`) [D:plugins/loading#find-plugins-on-disk] [L:ls ~/.claude/plugins]:

| Path | Content |
| :- | :- |
| `cache/<marketplace>/<plugin>/<version>/` | Installed copy; this is `${CLAUDE_PLUGIN_ROOT}` |
| `data/<plugin-id>/` | `${CLAUDE_PLUGIN_DATA}`; id is `name@marketplace` with other characters turned into `-` (locally `zanker-zanker`) |
| `marketplaces/<name>/` | Clone of each git or URL marketplace (not for local-path marketplaces) |
| `installed_plugins.json` | `{ "version": 2, "plugins": { "<name>@<marketplace>": [ { "scope", "installPath", "version", "installedAt", "lastUpdated", "gitCommitSha", "projectPath" } ] } }` |
| `known_marketplaces.json` | `{ "<name>": { "source": {...}, "installLocation", "lastUpdated" } }` |
| `synced/`, `mcpb/`, `.trash/` | Plugins synced from claude.ai, extracted MCP bundles, removed synced plugins |

- Enablement: `enabledPlugins` in any settings file, keyed `"<plugin>@<marketplace>": true/false`. [D:settings-reference#enabledplugins]
- Version resolution: `plugin.json` `version`, then the marketplace entry `version`, then the 12-character commit SHA (git sources), the archive SHA-256, or `unknown` (npm, non-git local directory). `claude plugin update` and auto-update do nothing when the computed version is unchanged, so a pinned `version` freezes users until bumped. [D:plugins/loading#how-claude-code-computes-the-version]
- Auto-update is ON by default only for official Anthropic marketplaces and OFF for third-party ones (`autoUpdate: true` on the marketplace entry turns it on). Old version directories are removed 14 days after an update. [D:plugins/loading#when-auto-update-runs] [D:plugins/loading#cleanup-of-previous-versions]
- Caching: copied plugins contain only the plugin directory; files outside it (for example `../shared`) are not copied and symlinks that leave the root are rejected. [D:plugins/loading#in-place-and-copied-plugins]
- `--bare` skips plugin hooks and plugin sync; `--safe-mode` disables installed plugins. `CLAUDE_CODE_SYNC_PLUGIN_INSTALL=1` makes `-p` wait for plugin installs. [L:claude --help] [D:env-vars]

## 9. Filesystem discovery (harness-discovery)

| What | Where | Source |
| :- | :- | :- |
| Binary, macOS and Linux native | `~/.local/bin/claude`, a symlink into `~/.local/share/claude/versions/<version>` | [D:setup] [L:readlink] |
| Binary, Windows native | `%USERPROFILE%\.local\bin\claude.exe` | [D:troubleshoot-install] |
| Other installs | Homebrew cask `claude-code`, WinGet `Anthropic.ClaudeCode`, apt, dnf, apk, npm global package | [D:setup] |
| Version probe | `claude --version` prints `2.1.346 (Claude Code)` | [L:claude --version] |
| User config dir | `~/.claude` (Windows `%USERPROFILE%\.claude`), override `CLAUDE_CONFIG_DIR` | [D:claude-directory#directory-locations] |
| State file | `~/.claude.json`: account state, per-project trust, user and local scope MCP servers (`mcpServers`, `projects.<path>.mcpServers`) | [D:mcp#mcp-installation-scopes] |
| Settings | `~/.claude/settings.json`, `<project>/.claude/settings.json`, `<project>/.claude/settings.local.json` | [D:settings] |
| Managed settings | `/Library/Application Support/ClaudeCode/`, `/etc/claude-code/`, `C:\Program Files\ClaudeCode\` (`managed-settings.json`, `managed-settings.d/`, `managed-mcp.json`) | [D:managed-settings] |
| Agents | `~/.claude/agents/`, `<project>/.claude/agents/` (recursive; project ones found walking up from cwd) | [D:sub-agents#choose-the-subagent-scope] |
| Skills | `~/.claude/skills/<name>/SKILL.md`, `<project>/.claude/skills/<name>/SKILL.md`, nested `<subdir>/.claude/skills/` | [D:skills#choose-where-skills-load] |
| Commands (legacy) | `~/.claude/commands/`, `<project>/.claude/commands/` | [D:claude-directory] |
| Hooks | The `hooks` key of the settings files above, plugin `hooks/hooks.json`, skill and agent frontmatter. No standalone hooks directory is read | [D:hooks#hook-locations] |
| MCP servers | `<project>/.mcp.json` (project scope), `~/.claude.json` (user and local scope), plugins, managed | [D:mcp#mcp-installation-scopes] |
| Other | `output-styles/`, `workflows/`, `rules/`, `agent-memory/` under both `.claude` dirs; `CLAUDE.md`, `CLAUDE.local.md`, `AGENTS.md`, `.worktreeinclude` at the project root | [D:claude-directory#file-reference] |
| Plugins | `~/.claude/plugins/installed_plugins.json` and `known_marketplaces.json` (section 8) | [D:plugins/loading] |

- Runtime detection from inside a subprocess: `CLAUDECODE=1` and `CLAUDE_CODE_SESSION_ID` in Bash tool, hook and stdio MCP processes. [D:env-vars]
- Reserved skill folder names: `synced` and `anthropic-skills`. Claude Code does not scan `<project>/.claude/plugins/`. [D:skills#choose-where-skills-load] [D:plugins/loading#plugins-shared-through-a-repository]

## 10. Capability summary

- Subagents: yes. Markdown agents in `agents/`, `Agent` tool, 3 nesting layers. [D:sub-agents]
- Parallel execution: yes. At least 20 concurrent subagents per session; `PostToolBatch` fires after a batch of parallel tool calls; workflows run dozens to hundreds of agents. [D:sub-agents#concurrent-subagent-limit] [D:workflows]
- Skills: yes. `SKILL.md` with progressive disclosure, plugin namespace `plugin:skill`. [D:skills]
- Native hooks: yes. 35 lifecycle events, five handler types, plugin `hooks/hooks.json`. [D:hooks]
- MCP: yes. stdio, http, sse, ws; plugin servers through `.mcp.json` or `plugin.json`. [D:mcp#plugin-provided-mcp-servers]
- Worktree isolation: yes. `isolation: worktree` in agent frontmatter, `claude --worktree`, `EnterWorktree` tool, worktrees under `.claude/worktrees/<name>/` on branch `worktree-<name>`, `WorktreeCreate` hook to replace git. [D:worktrees]
- Background execution: yes. Subagents start in the background by default; `claude --bg` plus `claude agents`, `attach`, `logs`, `stop`; `run_in_background` on Bash; `Monitor` tool; async hooks. [D:sub-agents#run-subagents-in-foreground-or-background] [L:claude --help]
- Headless: `claude -p` with `--output-format json` or `stream-json`, `--include-hook-events`. In `-p` the workspace trust dialog is skipped. [L:claude --help]

## UNVERIFIED items

1. Whether a plugin `bin/` directory is on the `PATH` of hook processes (docs only state the Bash tool shell).
2. Semantics of the hook fields `holdsTools`, `rewakeMessage`, `rewakeSummary` (seen in an official plugin and in the binary, absent from the docs).
3. Exact file name, location and remaining lifetime of the deprecated plugin-level settings (`agent`, `subagentStatusLine`); only deprecation strings were found.
4. Whether the name of a skill with `disable-model-invocation: true` still appears in the model listing (docs only say its description is not in context).
5. Whether reading files under `~/.claude/plugins/cache/...` with the Read tool triggers a permission prompt in default mode.
6. Optional input fields beyond the docs examples for the less common hook events (section 4.4 table).
7. The npm package name and the Windows behavior of `bin/` executables (not checked).
8. Behavior on claude.ai and Cowork, which load a different component subset (out of scope; see https://claude.com/docs/plugins/platform-support).
