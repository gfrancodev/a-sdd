# ZeroClaw: plugin and extension fact sheet for A-SDD

Verified on 2026-12-14 against docs.zeroclaw.com v0.9.1 and zeroclaw-labs/zeroclaw release v0.9.1 (commit 1748a3d0f9b7, branch master)

Research method: the `zeroclaw` binary is not on PATH on this machine, so nothing was executed. Facts come from the versioned docs (`https://docs.zeroclaw.com/v0.9.1/en/<page>.html`), from source files at the pinned commit, and from a names-only listing of the local `~/.zeroclaw` directory. SearXNG and the local Firecrawl instance did not respond, so pages were fetched directly over HTTPS and with `gh api`. Bracketed keys such as [PP] resolve to URLs in the Sources section. `UNVERIFIED` marks anything not confirmed in a primary source. `INFERENCE` marks a conclusion for A-SDD that the docs do not state.

## 1. Plugin package

A plugin is a directory with `manifest.toml` plus, for code plugins, one WebAssembly component (WASI Preview 2, target `wasm32-wasip2`) built against the WIT package `zeroclaw:plugin@0.1.0` under `wit/v0`. The host is the `zeroclaw-plugins` crate. The contract is marked unstable (`@unstable(feature = plugins-wit-v0)`) and the manifest carries no host or WIT version, so a plugin must be built against the WIT of the release that runs it [PP][WIT].

Capabilities and worlds [PP]:

| `capabilities` value | Meaning | Status |
| --- | --- | --- |
| `tool` | Exports world `tool-plugin` (one tool per plugin) | Works; fresh store per call |
| `channel` | Exports world `channel-plugin` | Works; bound with `zeroclaw plugin bind` |
| `memory` | Exports world `memory-plugin` | Adapter exists, runtime does not construct it as a backend yet |
| `observer` | Names an observability backend | Wiring UNVERIFIED |
| `skill` | Markdown-only skill bundle, no WASM | Works |

### 1.1 `manifest.toml` fields [PP][SB]

| Field | Required | Notes |
| --- | --- | --- |
| `name` | yes | 1 to 128 lowercase ASCII characters; starts and ends with `[a-z0-9]`, only `[a-z0-9._-]` between |
| `version` | yes | Plugin version |
| `description`, `author` | no | Display metadata |
| `wasm_path` | yes, unless the only capability is `skill` | Component file relative to the plugin directory |
| `wasm_sha256` | in strict signature mode | Digest of the component |
| `capabilities` | yes, non-empty | See table above |
| `provides` | no | Native channel a channel plugin mirrors |
| `permissions` | no | Enforced: `http_client`, `socket_client`, `websocket_client`, `config_read`, `state_read`, `state_write`, `agent_dispatch`. Accepted but inert: `file_read`, `file_write`, `memory_read`, `memory_write` |
| `config_schema` | exactly when `config_read` is requested | JSON Schema 2020-12; `x-secret = true` marks secrets |
| `signature`, `publisher_key` | no | base64url Ed25519 signature and hex public key |
| `[egress] hosts` | no | A declaration only; the operator grants reach in `plugins.entries[].egress_hosts` |

Tool plugin example from the docs [WT]:

```toml
name = "my-redact-plugin"
version = "0.1.0"
wasm_path = "my_redact_plugin.wasm"
capabilities = ["tool"]
permissions = ["config_read"]

[config_schema]
"$schema" = "https://json-schema.org/draft/2020-12/schema"
type = "object"
additionalProperties = false

[config_schema.properties.replacement]
type = "string"
```

The tool interface a component exports [WIT]:

```wit
interface tool {
    record tool-result { success: bool, output: string, error: option<string> }
    name: func() -> string;
    description: func() -> string;
    parameters-schema: func() -> json-string;
    execute: func(args: json-string) -> result<tool-result, string>;
}
```

### 1.2 Skill-only plugin (the closest fit for shipping the A-SDD skill)

A skill bundle is "the one plugin kind that ships no WebAssembly": `capabilities = ["skill"]`, no `wasm_path`, usually no `permissions`, and a `skills/` directory in agentskills.io format [SB]:

```text
my-toolkit/
  manifest.toml           # capabilities = skill only, no wasm_path
  skills/
    design-review/
      SKILL.md
      scripts/            # optional
      references/         # optional
```

Discovery rejects the whole plugin unless `skills/` exists, has at least one subdirectory, every subdirectory has a `SKILL.md`, and each `SKILL.md` opens with YAML frontmatter declaring non-empty `name` and `description`. Loaded skills register as `plugin:<plugin-name>/<skill-name>` and get a `plugin:<plugin-name>` tag, so they never shadow user skills. A mixed `tool` plus `skill` plugin is legal [SB].

### 1.3 Install, enable, sign [SB][PI][DP]

```bash
zeroclaw plugin install ./my-plugin/           # local directory; validates manifest and signature policy
zeroclaw plugin install <name>[@version]       # registry install; flags --registry <url>, --no-verify
zeroclaw config set plugins.enabled true       # host on (default false)
zeroclaw config set plugins.auto_discover true # needed for tool and skill plugins (default false)
zeroclaw plugin list [--verify]
zeroclaw plugin info my-plugin
zeroclaw plugin update <name>[@version] | --all | <name> --from ./dir
zeroclaw plugin search | remove <name> | migrate
zeroclaw plugin bind <package> --channel-alias <alias> --egress declared   # channel plugins only
```

- Plugins live in `plugins.plugins_dir`, default `~/.zeroclaw/plugins/<name>/manifest.toml` [SB].
- Discovery is not activation: with only `plugins.enabled = true` a tool or skill package shows in `plugin list` and contributes nothing [SB].
- Signature policy `plugins.security.signature_mode` is `disabled` (default), `permissive` or `strict`, with `trusted_publisher_keys`. There is no `zeroclaw plugin sign`; signing uses the `sign_manifest` example of the `zeroclaw-plugins` crate. Official registry packages are unsigned today, so none install under `strict` [PP][DP].
- Default registry: `https://raw.githubusercontent.com/zeroclaw-labs/zeroclaw-plugins/main/registry.json` (override `ZEROCLAW_PLUGIN_REGISTRY_URL`); entries carry `name`, `version`, `description`, `author`, `capabilities`, `url` (zip), `sha256` [DP].
- Host availability: the plugin host is compiled into the 64-bit desktop and server release archives (x86_64 and aarch64 Linux, macOS, Windows x86_64) and desktop bundles. It is absent from 32-bit ARM, Android, `cargo install zeroclaw` and `install.sh --source` builds, where `zeroclaw plugin` is an unrecognized subcommand; opt in with `--features plugins-wasm-cranelift` [PP][SB].
- Build a tool plugin: `rustup target add wasm32-wasip2` then `cargo build --release --target wasm32-wasip2` with `wit-bindgen` 0.46 and crate type `cdylib` [WT].

## 2. Skills

Sources [SK]:

| Source | Path | Loaded when |
| --- | --- | --- |
| Per-agent workspace skills | `<install>/agents/<alias>/workspace/skills/<name>/` | Always for that agent |
| Shared skill bundles | `<install>/shared/skills/<bundle>/<name>/` | The agent lists the bundle in `agents.<alias>.skill_bundles` |
| Global skill directory | `<install>/data/skills/<name>/` | Not loaded automatically (CLI install fallback) |
| Plugin skills | `<plugins_dir>/<plugin>/skills/<name>/` | Plugin host on plus `auto_discover` |
| Built-in skills | Embedded in the binary | Runtime profile sets `builtin_skills = true` |

Precedence: built-in skills are lowest; a workspace, community or assigned-bundle skill with the same name overrides the built-in. Same-name skills from different sources are deduplicated by precedence and the losers are recorded as shadowed. Plugin skills use qualified names and stay out of that resolution [SK][SB]. UNVERIFIED: the exact ordering between workspace skills and bundle skills.

Formats [SK]:

- `SKILL.md`: the directory name is the skill name; the first non-heading paragraph is the description when no frontmatter is present. Supported frontmatter fields are exactly `name`, `description`, `author`, `version`, `tags`, `always`, `slash_options`.
- `SKILL.toml`: the `[skill]` table requires `name` and `description`; `version` defaults to `0.1.0`; `author`, `tags`, `prompts`, `always` are optional. Tool entries may use `kind = "shell"`, `kind = "http"` or `kind = "script"`.

```markdown
---
name: release-check
description: Check release readiness before tagging
version: 0.1.0
author: zeroclaw_user
tags: [release, docs]
---
```

There is no `metadata` block and no required-binary, OS or env gating in the documented frontmatter, and `[skill]` in `SKILL.toml` rejects unknown keys (`deny_unknown_fields` on `SkillMeta`) [SK][SRC-SK]. INFERENCE: an A-SDD skill must check for the `asdd` binary in its own instructions.

`SKILL.toml` tools are how a skill wraps a CLI. The docs give no literal `[[tools]]` example; the layout below is adapted from the `SkillTool` struct and its tests (fields `name`, `description`, `kind`, `command`, `args`, `target`, `locked_args`, `timeout_secs`; `{{arg}}` placeholders; default timeout 60 seconds; the tool is exposed as `<skill>__<tool>`) [SRC-SK][SRC-ST]:

```toml
[skill]
name = "asdd"
description = "Run the Autonomous Spec-Driven Development workflow"

[[tools]]
name = "status"
description = "Print the state of the current A-SDD run"
kind = "shell"
command = "asdd status --format {{format}}"
timeout_secs = 120

[tools.args]
format = "Output format (json|text)"
```

A `shell` or `script` skill tool runs as a host subprocess under the shell policy of the agent's risk profile (so `asdd` must be in `allowed_commands`), not inside `runtime.kind = "docker"` [PY].

Other rules [SK]: script-like files (`.sh`, `.bash`, `.ps1`, shebang files) are blocked unless `skills.allow_scripts` is enabled; `prompt_injection_mode` is `full` (default) or `compact`, where `read_skill` loads instructions on demand and `always: true` keeps a skill inlined.

CLI [SK]:

```bash
zeroclaw skills bundle add ops
zeroclaw skills add release-check --bundle ops --description "Check release readiness before tagging" --edit
zeroclaw skills install ./release-check --bundle ops          # also a Git URL or a registry name
zeroclaw skills install https://example.com --well-known --skill code-review --bundle ops
zeroclaw skills list [--agent <alias>] [--bundle <alias>]
zeroclaw skills audit <name|path>
zeroclaw skills test [name] [--verbose]                       # runs the skill's TEST.sh
zeroclaw skills remove release-check --bundle ops
```

## 3. Agents and workspace files

An agent is not a file. It is an `[agents.<alias>]` block in `config.toml` that references a model provider, a `risk_profile`, a `runtime_profile`, `channels`, `skill_bundles`, `mcp_bundles`, `knowledge_bundles`, `cron_jobs` and `delegates`, plus a workspace directory at `<install>/agents/<alias>/workspace/` that the runtime creates on first agent-loop entry [AO][MAS][CFG]. There is no privileged default agent and no `[subagents.*]` block [AO][AD].

Workspace identity files, injected into the system prompt on every start when present [MAS][TS]:

| File | Role |
| --- | --- |
| `AGENTS.md`, `SOUL.md`, `TOOLS.md`, `IDENTITY.md`, `USER.md` | Operating rules, persona, tool notes, identity, user model |
| `BOOTSTRAP.md` | First-run ritual, removed afterwards |
| `MEMORY.md` | Injected on main-session turns only |
| `HEARTBEAT.md` | Task list read by the heartbeat engine [CFG] |

The names match OpenClaw on purpose: `[agents.<alias>.identity]` selects the identity format, `format = "openclaw"` (default) or `"aieos"`, and `zeroclaw migrate openclaw` imports an OpenClaw layout [CFG][AF][HM]. Unlike current OpenClaw, ZeroClaw still reads `TOOLS.md` and `HEARTBEAT.md`. With `compact_context` on (the default), each file is cut at 6,000 characters [TS][HM].

Workspace keys: `workspace.path`, `workspace.access` (cross-agent grants), `workspace.read_memory_from`. Agents are jailed to their own workspace unless access is granted [AF].

Multi-agent routing: each agent lists the channel aliases it handles in `agents.<alias>.channels` (for example `["telegram.<alias>"]`) [CFG]. Agents can be published to other deployments through A2A with `agents.<alias>.a2a.published = true` [CFG][A2A].

Portable agent bundle [AP]: `zeroclaw agents export <alias> --out ./my-agent` writes

```text
<bundle>/
  zeroclaw-agent.toml    manifest: format version, root alias, required secrets, carried skill bundles
  config.toml            config fragment the agent needs (providers carried keyless)
  workspace/             the agent's workspace tree
  skills/<alias>/        content of each referenced skill bundle
```

The docs call `zeroclaw agents import` a future command; today the import is manual [AP]. INFERENCE: the A-SDD orchestrator ships as an `[agents.asdd]` config fragment plus a workspace with `AGENTS.md` and `SOUL.md`, in the agent bundle layout.

## 4. Hooks and events

Hooks are a compiled-in Rust trait, not a file or manifest format. `HookHandler` in `crates/zeroclaw-api/src/hook.rs` [SRC-HK]:

```rust
pub enum HookResult<T> { Continue(T), Cancel(String) }

pub trait HookHandler: Send + Sync {   // abridged; every method has a default body
    async fn on_after_tool_call(&self, _tool: &str, _result: &ToolResult, _duration: Duration) {}
    async fn before_tool_call(&self, name: String, args: Value) -> HookResult<(String, Value)>;
}
```

Full method list: observe-only `on_gateway_start`, `on_gateway_stop`, `on_session_start`, `on_session_end`, `on_llm_input`, `on_llm_output`, `on_after_tool_call` (plus context variants), `on_tool_call_abandoned`, `on_message_sent`, `on_heartbeat_tick`; modifying `before_model_resolve`, `before_prompt_build`, `before_llm_call`, `before_tool_call`, `on_message_received`, `on_message_sending` [SRC-HK]. A modifying hook returns `Cancel(reason)` to block or `Continue(value)` to pass or rewrite.

What an operator can configure [CFG]:

```toml
[hooks]
enabled = true                 # default
[hooks.builtin]
command_logger = false         # logs tool calls for auditing
[hooks.builtin.webhook_audit]
enabled = false
url = ""                       # receives an HTTP POST per matching tool call
tool_patterns = ["Bash", "Write"]
include_args = false
max_args_bytes = 4096
```

UNVERIFIED: any way to register a custom hook from a plugin manifest, a skill or a script directory. None is documented; the only external surface found is the observe-only `webhook_audit` POST. INFERENCE: A-SDD lifecycle gates cannot be shipped as native hooks on ZeroClaw. Enforcement has to live in the `asdd` CLI or MCP server, in risk-profile approvals, or (for the `claude_code_runner` path) in the delegated harness's own hooks.

## 5. MCP servers

ZeroClaw is an MCP client. Servers are declared once and granted to agents through bundles [MCP]:

```toml
[[mcp.servers]]
name = "filesystem"
command = "npx"
args = ["-y", "@modelcontextprotocol/server-filesystem", "/home/me"]

[mcp_bundles.files]
servers = ["filesystem"]

[agents.assistant]
mcp_bundles = ["files"]
```

- Transports: `stdio` (default), `http`, `sse` (with `url`, `headers`). Tools are namespaced `<server>__<tool>` [MCP].
- An agent without `mcp_bundles` connects to no servers; `mcp.enabled = false` disables MCP; changes apply on session restart [MCP].
- Set through `zeroclaw config set mcp.servers.<name>.command npx`, `zeroclaw onboard mcp.servers`, the gateway dashboard or zerocode [MCP].
- ACP sessions initialize the agent's MCP tools only when `agents.<alias>.acp_enable_mcp = true` (default false) [CFG].
- UNVERIFIED: no documentation of ZeroClaw acting as an MCP server, and no way for a plugin manifest to register an MCP server. INFERENCE: the A-SDD MCP server is registered by writing `[[mcp.servers]]` and an `[mcp_bundles.asdd]` entry.

## 6. Tools and permissions

Ways to expose a capability [PP][SK][MCP]: a WASM tool plugin (sandboxed, cannot spawn processes), a `SKILL.toml` tool (`shell`, `http`, `script`), an MCP server, or the built-in `shell` tool. A WASM plugin has no filesystem preopens, no ambient network and cannot run a host binary, so the `asdd` CLI is reachable only through the shell policy, a skill tool or MCP [PP][PY].

Risk profiles `[risk_profiles.<alias>]` [CFG][AU]:

| Key | Default | Meaning |
| --- | --- | --- |
| `level` | `supervised` | Autonomy: `readonly`, `supervised`, `full` |
| `allowed_commands` | `git`, `npm`, `cargo`, `ls`, `cat`, `grep`, `find`, `python`, `node` and others | Allowlist of executable names for shell execution |
| `block_high_risk_commands` | `true` | Blocks high-risk commands even when allowlisted |
| `allowed_tools`, `excluded_tools`, `deny_all_tools` | empty | Tool gates |
| `auto_approve`, `always_ask` | read-only tools, empty | Approval behavior per tool |
| `workspace_only`, `allowed_roots`, `forbidden_paths` | `true` (the description text says false), empty, system paths | Filesystem scope |
| `sandbox_enabled`, `sandbox_backend` | inherit | OS sandbox selection |
| `shell_env_passthrough` | empty | Env vars passed to shell subprocesses |

- Sandbox backends: `auto`, `landlock`, `firejail`, `bubblewrap`, `docker`, `sandbox-exec`, `none` [SBX].
- Plugin tool calls need operator approval unless the risk profile pre-approves them (`auto_approve`, including `*`, or `level = "full"`); tools in `always_ask` prompt every time [PP].
- Unattended runs (cron agent jobs, heartbeat phases, headless SOP steps, `spawn_subagent` children) have no operator: anything that would need a decision is denied, so the tool must be in `auto_approve`. Approving a tool does not approve the command it carries: on a `supervised` profile with `require_approval_for_medium_risk` (default true) a medium-risk `shell` command is still refused [AU].
- WASM limits: `plugins.limits.call_fuel`, `call_timeout_ms`, `max_memory_mb` [PP].

INFERENCE: A-SDD needs `asdd` in `allowed_commands` and its tools in `auto_approve`; unattended shell use of `asdd` also depends on how ZeroClaw classifies the command's risk, so an MCP server is the safer unattended surface.

## 7. Distribution and testing

- Install ZeroClaw: `curl -fsSL https://raw.githubusercontent.com/zeroclaw-labs/zeroclaw/master/install.sh | sh` (flags `--cli-only`, `--source`, `--skip-quickstart`, `--uninstall`), `brew install zeroclaw`, or `cargo install --locked --path .` [QS][LNX].
- Top-level subcommands: `quickstart`, `onboard`, `agent`, `gateway`, `acp`, `daemon`, `service`, `doctor`, `status`, `estop`, `cron`, `models`, `providers`, `channel`, `channels`, `agents`, `integrations`, `skills`, `browse`, `sop`, `migrate`, `auth`, `hardware`, `peripheral`, `memory`, `config`, `update`, `self-test`, `completions`, `desktop`, `locales` [CLI]. `plugin` exists only in builds with the plugin host [SB].
- Validation: `zeroclaw plugin list --verify`, `zeroclaw plugin info <name>`, `zeroclaw skills audit <name|path>`, `zeroclaw skills test`, `zeroclaw doctor`, `zeroclaw status` (reports the active config file), `zeroclaw self-test`, `zeroclaw config schema|get|set|list` [SB][SK][CLI][SVC].
- Service: `zeroclaw service install|start|stop|status|logs` writes `~/.config/systemd/user/zeroclaw.service` on Linux, `~/Library/LaunchAgents/com.zeroclaw.daemon.plist` on macOS, and a per-user ONLOGON task on Windows [SVC][MAC].
- Channels to ship A-SDD: plugin registry (skill bundle), `zeroclaw skills install <git URL>`, or an agent bundle directory [DP][SK][AP].

## 8. Filesystem discovery (for `harness-discovery`)

| Item | Location | Source |
| --- | --- | --- |
| Binaries | `zeroclaw`, plus the `zerocode` TUI. Typical paths `~/.cargo/bin/zeroclaw`, `/usr/local/bin/zeroclaw`, Windows `%USERPROFILE%\.zeroclaw\bin` | [LNX][BSD][WIN][ZC] |
| Config dir precedence | `$ZEROCLAW_CONFIG_DIR`, then `$ZEROCLAW_DATA_DIR`, then `$ZEROCLAW_WORKSPACE` (deprecated), then macOS Homebrew `$HOMEBREW_PREFIX/var/zeroclaw/`, then `~/.zeroclaw/` or `%USERPROFILE%\.zeroclaw\`; flag `--config-dir` | [SVC][BSD] |
| Config | `<install>/config.toml`; zerocode UI settings in `<install>/zerocode-config.toml` | [AO][ZC] |
| Agents | `[agents.<alias>]` in `config.toml`; data in `<install>/agents/<alias>/workspace/` | [AF] |
| Skills | `<install>/agents/<alias>/workspace/skills/`, `<install>/shared/skills/<bundle>/`, `<install>/data/skills/` | [SK] |
| Plugins | `<install>/plugins/<name>/manifest.toml` (`plugins.plugins_dir`) | [SB] |
| State | `<install>/data/sessions/sessions.db`, `acp-sessions.db`, `data/state/`, `data/memory/brain.db`, `data/devices.db`, `data/cron/jobs.db`, `data/control_plane.db` | [AF][BG] |
| Running daemon | Gateway on `127.0.0.1:42617` by default; local IPC socket `<install>/data/daemon.sock` (Unix) | [ZC] |

Local machine, names only (no file was opened):

```text
~/.zeroclaw/
  agents/<alias>/workspace/     11 aliases: agent-alpha, agent-beta, agentic, alpha, caller, finance,
                                only-agent, ops, process-message-reassembly-agent, target, test-agent
  data/memory/brain.db
  data/sessions/sessions.db, acp-sessions.db, archive/
  data/state/memory_hygiene_state.json
  tools/
  zerocode-config.toml
```

Observations: the layout matches the documented `agents/` and `data/` scopes. There is no `config.toml`, `plugins/` or `shared/` at the top level, and no `zeroclaw` binary in `PATH`, `~/.cargo/bin` or `/usr/local/bin`. Discovery must therefore treat "directory present" and "runtime installed" as separate signals. The purpose of the top-level `tools/` directory is UNVERIFIED (not in the documented layout).

## 9. Capability summary

- Subagents: yes. `spawn_subagent` runs the same agent as an ephemeral child (synchronous, in-process, depth-1 cap, only the final message returns); `delegate` hands work to another agent alias and is gated by the caller's risk profile `delegation_policy` and the `delegates` roster [AD][CFG].
- Parallel execution: yes. `parallel_tools = true` in the runtime profile runs several `spawn_subagent` calls of one turn concurrently; `delegate` supports parallel targets and background tasks that return a task id [AD][BG].
- Skills: yes. `SKILL.md` and `SKILL.toml`, bundles, plugin skill packages; no binary gating [SK][SB].
- Native hooks: compiled-in `HookHandler` trait only; operators get an on or off switch, `command_logger` and `webhook_audit` [SRC-HK][CFG].
- MCP: client only, per-agent through `mcp_bundles` [MCP].
- Isolation: per-agent workspace jail, OS sandbox backends, WASM sandbox for plugins, optional `[runtime] kind = "docker"` [AF][SBX][PP][PY].
- Background and persistent execution: yes. `zeroclaw daemon`, `zeroclaw service`, `zeroclaw cron`, heartbeat, SOPs (`zeroclaw sop`), background delegation recorded in `data/control_plane.db`. A task id does not make execution restart-resumable [BG][SOP][CLI].
- Delegation to coding harnesses: yes, by built-in tools that are disabled by default: `[claude_code]` (`allowed_tools` default `["Read","Edit","Bash","Write"]`, `timeout_secs` 600), `[claude_code_runner]` (tmux sessions, `tmux_prefix` `zc-claude-`), `[codex_cli]` (`codex exec`), `[opencode_cli]` [CFG][TI].
- ACP: ZeroClaw is an ACP server, not a client. `zeroclaw acp` speaks JSON-RPC 2.0 over stdio, protocol version 1, so an editor or another harness can drive a ZeroClaw agent [ACP].

## UNVERIFIED items

- Wiring of the `observer` plugin capability, and any way to ship lifecycle hooks outside the compiled binary.
- Literal TOML layout of `SKILL.toml` `[[tools]]` (derived from source structs and tests, not from a docs example).
- Exact precedence between workspace skills and assigned bundle skills.
- ZeroClaw as an MCP server, and plugin-declared MCP servers (neither is documented).
- Purpose of the local `~/.zeroclaw/tools/` directory.
- Runtime behavior: nothing was executed, since the binary is not installed on this machine.

## Sources

Each key is a page under `https://docs.zeroclaw.com/v0.9.1/en/` (append `.html`) unless a full URL is shown.

- Plugins: [PP] `developing/plugin-protocol`, [PI] `plugins/index`, [WT] `plugins/writing-a-tool-plugin`, [DP] `plugins/distributing-plugins`, [SB] `tools/skill-bundles`, `developing/how-plugins-work`
- Skills: [SK] `tools/skills`, [PY] `tools/python-skills`
- Agents: [AO] `agents/overview`, [AF] `agents/filesystem`, [MAS] `agents/multi-agent-setup`, [AP] `agents/portability`, [AD] `agents/delegation`, [A2A] `gateway/a2a-discovery`
- Protocols: [MCP] `tools/mcp`, [ACP] `channels/acp`
- Security: [AU] `security/autonomy`, [SBX] `security/sandboxing`
- Reference: [CFG] `reference/config`, [CLI] `reference/cli`, [TI] `developing/tool-inventory`, [BG] `architecture/background-work-lifecycle`, [SOP] `sop/index`, [TS] `ops/troubleshooting`
- Setup: [QS] `getting-started/quickstart`, [HM] `getting-started/switch-from-hermes`, [LNX] `setup/linux`, [MAC] `setup/macos`, [WIN] `setup/windows`, [BSD] `setup/freebsd`, [SVC] `setup/service`, [ZC] `zerocode/overview`, `zerocode/running`, `zerocode/remote`, `zerocode/config`
- Source at commit 1748a3d0f9b74b9805635db0c78a6b698884985c under `https://github.com/zeroclaw-labs/zeroclaw/blob/<commit>/`: [SRC-HK] `crates/zeroclaw-api/src/hook.rs`, [SRC-SK] `crates/zeroclaw-runtime/src/skills/mod.rs`, [SRC-ST] `crates/zeroclaw-runtime/src/tools/skill_tool.rs`, [WIT] `wit/v0/tool.wit`
- Release: https://github.com/zeroclaw-labs/zeroclaw/releases/tag/v0.9.1
