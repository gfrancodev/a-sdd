# Agent Plugins specification: fact sheet

Verified on 2026-12-14 against codex-cli 0.167.1

Scope: what the open Agent Plugins format standardizes, what it leaves to each client, and which clients document support. Companion to `codex.md` in this folder.

Method: the spec, schemas, compatible clients page and the GitHub repository were fetched directly, then the docs page of most listed clients was opened to confirm what each one says. Codex behavior was checked in the source at tag `rust-v0.167.1`. Nothing was installed or executed.

## Source keys

| Key | Source |
| --- | --- |
| S1 | https://agent-plugins.org/specification (Spec Version 1.0.0, Status Published). Index for agents: https://agent-plugins.org/llms.txt |
| S2 | https://agent-plugins.org/compatible-clients |
| S3 | https://agent-plugins.org/schemas/1.0.0/plugin.schema.json and https://agent-plugins.org/schemas/1.0.0/mcp.schema.json |
| S4 | https://github.com/agentplugins/agent-plugins-spec (`spec/1.0.0.md`, `spec/1.1.0.md`, `schemas/1.1.0/`, `GOVERNANCE.md`, `MAINTAINERS.md`, `FUTURE_CONSIDERATIONS.md`) |
| S5 | https://github.com/agentplugins/agent-plugins-example |
| SRC | https://github.com/openai/codex/blob/rust-v0.167.1/codex-rs/ followed by the path given in the citation |

Section numbers such as "S1 5.2" point to sections of the specification.

## 1. Status, governance, license

- Version 1.0.0 is published (git tag `v1.0.0` in S4, no GitHub releases). The repository was created on 2026-04-03 and the site pages were last modified on 2026-09-11 `[S4]` `[S1]`.
- Version 1.1.0 exists as a Working Draft in `spec/1.1.0.md` `[S4]`. See section 8.
- Governance: a Technical Steering Committee described in `GOVERNANCE.md`. Core maintainers come from Amazon, Cursor, Google DeepMind, Microsoft, OpenAI and Vercel (lead) `[S4 MAINTAINERS.md]`.
- License: specification text under CC BY 4.0, schemas under Apache 2.0 `[S4]`.

## 2. What is standardized: the manifest

- File name and place: `plugin.json` at the plugin root. "The Agent Plugins core specification defines exactly one portable manifest per plugin. No other file can replace, supplement, or override the core fields in root `plugin.json`." `[S1 5.1]`
- A plugin is a directory. Every path the client reads or executes must resolve inside the plugin root, symlinks included. Plugin-relative paths begin with `./` `[S1 4.1]`.
- The schema is closed. The only permitted top-level fields are below `[S1 5.2]` `[S3]`.

| Field | Required | Notes |
| --- | --- | --- |
| `$schema` | Yes | Must be exactly `https://agent-plugins.org/schemas/1.0.0/plugin.schema.json` for 1.0.0 |
| `name` | Yes | 1 to 64 chars, pattern `^(?!.*(?:--|\.\.))[a-z0-9](?:[a-z0-9.-]*[a-z0-9])?$` (lowercase letters, digits, `.` and `-`) |
| `version` | No | SemVer recommended. Clients may use it for update checks and cache staleness `[S1 10.2]` |
| `description` | No | String |
| `author` | No | Object with `name`, `email`, `url` |
| `homepage`, `repository`, `license` | No | Strings |
| `keywords` | No | Array of strings |
| `extensions` | No | Object keyed by reverse-domain client namespace (section 7) |

- Error handling: an unknown top-level field, or an `extensions` value that is not an object, is reported and ignored. Any other schema violation is fatal and the client must not load any component of the plugin `[S1 5.2]`.
- Clients choose their validation rules from the `$schema` value and must not download a schema while loading. An unsupported version means the plugin is rejected `[S1 5.2]`.

Minimal manifest, copied from `[S1 5.2]`:

```json
{
  "$schema": "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json",
  "name": "minimal-plugin"
}
```

Full manifest, copied from `[S1 5.2]`:

```json
{
  "$schema": "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json",
  "name": "plugin-name",
  "version": "1.2.0",
  "description": "Brief plugin description",
  "author": {
    "name": "Author Name",
    "email": "author@example.com",
    "url": "https://example.com"
  },
  "homepage": "https://docs.example.com/plugin",
  "repository": "https://github.com/example/plugin",
  "license": "MIT",
  "keywords": ["keyword1", "keyword2"],
  "extensions": {
    "com.example.client": {
      "setting": true
    }
  }
}
```

## 3. What is standardized: component locations

"Clients MUST discover each supported component type from its fixed location. `plugin.json` cannot override these locations or contain inline component configuration." `[S1 6.1]`

| Component type | Fixed location | Pattern |
| --- | --- | --- |
| Skills | `skills/` | Subdirectories containing `SKILL.md` |
| MCP servers | `mcp.json` | JSON configuration |

- A missing location is not an error. A location of the wrong kind (for example `skills` is a file) invalidates only that component type `[S1 6.2]`.
- Skills: each immediate child directory of `skills/` that holds a `SKILL.md` is one skill, in the Agent Skills format (https://agentskills.io/specification). No recursion into deeper levels `[S1 7.1]`.
- Agent Skills frontmatter for reference: `name` and `description` are required. `license`, `compatibility`, `metadata` and the experimental `allowed-tools` are optional `[https://agentskills.io/specification]`.

Standard layout, from `[S1 4.2]` (redrawn with plain indentation):

```text
my-plugin/
  plugin.json
  skills/
    summarize/
      SKILL.md
      scripts/
        analyze.sh
      references/
        checklist.md
  mcp.json
  com.example.client/
    hooks/
  LICENSE
  CHANGELOG.md
```

## 4. What is standardized: `mcp.json`

- Only `mcp.json` at the plugin root. No inline MCP config in `plugin.json` and no alternative path `[S1 7.2.1]`.
- Top level: exactly `$schema` (`https://agent-plugins.org/schemas/1.0.0/mcp.schema.json`) and `mcpServers`. An empty `mcpServers` is valid `[S1 7.2.1]`.
- Each server must have a `type` and match one closed variant. An unknown field makes that server entry invalid `[S1 7.2.1]`.

| Variant | Fields | Rules |
| --- | --- | --- |
| `stdio` | `type`, `command` (required), `args`, `env`, `cwd` | `command` is a single token: a bare executable name or a `./` plugin-relative path. No placeholder expansion in `command`. Default `cwd` is the plugin root |
| `streamable-http` | `type`, `url` (required), `headers` | Absolute URL, HTTPS unless loopback, no user info, no fragment. No expansion in `url` or `headers` |
| `sse` | `type`, `url` (required), `headers` | Deprecated HTTP+SSE transport of MCP 2024-11-05. Client support is optional |

- "A plugin that bundles an executable in the package MUST use a plugin-relative `command`." `[S1 7.2.1]`
- No secrets in `env` or `headers`. "Agent Plugins v1 defines no OAuth configuration or portable credential-reference fields." Authorization is client-managed `[S1 7.2.1]`.
- A client that supports MCP must support at least one of `stdio` or `streamable-http` and should support both `[S1 7.2.1]`.
- Failure isolation: an invalid `mcp.json` disables MCP for the plugin only. An invalid or unsupported server entry is skipped. Other components keep loading `[S1 7.2.2]`.

Example copied from `[S1 7.2.1]`:

```json
{
  "$schema": "https://agent-plugins.org/schemas/1.0.0/mcp.schema.json",
  "mcpServers": {
    "local-validator": {
      "type": "stdio",
      "command": "./bin/validator",
      "args": ["--data", "${PLUGIN_DATA}/validator"],
      "env": {
        "CONFIG": "${PLUGIN_ROOT}/config.json"
      },
      "cwd": "${PLUGIN_ROOT}"
    },
    "deployment-api": {
      "type": "streamable-http",
      "url": "https://deploy.example.com/mcp",
      "headers": {
        "X-Tenant": "public-tenant"
      }
    },
    "legacy-events": {
      "type": "sse",
      "url": "https://legacy.example.com/sse"
    }
  }
}
```

## 5. What is standardized: environment and placeholders

- Clients that launch plugin subprocesses (stdio MCP servers) must set `PLUGIN_ROOT` (absolute plugin root) and `PLUGIN_DATA` (client-managed persistent directory for that installed plugin, created before launch, writable, preserved across updates) `[S1 9.1]`.
- `${PLUGIN_ROOT}` and `${PLUGIN_DATA}` expand in every `args` element, every `env` value and `cwd`. They do not expand in `env` keys, `command`, `url`, `headers` or fixed locations. Expansion is one non-recursive textual pass. No other variable expansion is allowed `[S1 9.2]`.
- `env` must not define `PLUGIN_ROOT` or `PLUGIN_DATA` `[S1 9.2]`.
- Plugins must not rely on ambient environment variables, apart from the executable search used for a bare `command` `[S1 9.1]`.

## 6. What the spec explicitly leaves to clients

- "Agent Plugins v1 defines exactly two component types: skills and MCP servers. Other component types are outside the v1 format and do not affect conformance." `[S1 7]`
- Design note: "Other proposed component types such as commands, hooks, agents, rules, and LSP servers remain too client-specific for a stable portable contract and are outside the v1 format until their formats converge." `[S1 Design Decisions]` (the original sentence uses dashes around the list).
- So in 1.0.0 there is **no portable format for agents or subagents, hooks, slash commands, rules or always-on instructions, LSP servers**. Each client reads those from its own namespace (section 7) or its native plugin format.
- Also left to clients: install sources, registries and marketplaces, enable and update UX, caching, permission prompts and trust policy, sandboxing, OAuth and credential storage, how skills are presented, and all behavior inside an extension namespace `[S1 8]` `[S1 7.2.1]`.
- Open topics listed as non-normative future work: permissions, provenance, secrets, enterprise controls, audit, dependencies, platform-specific subprocess selection, validation tooling `[S4 FUTURE_CONSIDERATIONS.md]`. Consequence: the format has no way to pick a binary per OS or CPU, and "No test harness or validation tool is specified."

## 7. Client extension mechanism

- Two representations, usable separately or together `[S1 8]`:
  1. Manifest data: `extensions.<namespace>` in `plugin.json`, where each value is an object `[S1 8.1]`.
  2. Files: a top-level directory named exactly after the namespace, for example `com.example.client/hooks/hooks.json` `[S1 8.2]`.
- Namespaces are reverse-domain identifiers based on a domain the client controls. There is no central registry `[S1 8]` `[S1 Design Decisions]`.
- "A client MUST ignore manifest entries for namespaces it does not implement without validating the contents of their values." `[S1 8.1]`
- The spec assigns no discovery, validation or failure semantics to extension content. Each client documents its own `[S1 8]`.

Namespaces confirmed in client documentation:

| Namespace | Client | Used for | Source |
| --- | --- | --- | --- |
| `com.openai` | ChatGPT and Codex | `extensions.com.openai` with `apps`, `hooks`, `onboardingSkill`, `interface` | https://developers.openai.com/plugins/build/plugins, `[SRC core-plugins/src/agent_plugin_manifest.rs]` |
| `com.github.copilot` | GitHub Copilot (VS Code, CLI, app) | directory `com.github.copilot/` with `agents/*.agent.md`, `commands/`, `rules/`, `hooks/hooks.json`, `lsp.json` | https://docs.github.com/en/copilot/concepts/agents/about-plugins |
| `com.google.antigravity` | Google Antigravity | "`com.google.antigravity` overlays" | https://antigravity.google/docs/plugins |
| `com.nousresearch.hermes` | Hermes Agent | `extensions` data, for example per-server `trust` and cost limits | https://hermes-agent.nousresearch.com/docs/developer-guide/plugins |

Example of a file-only extension, from `[S1 8.2]` (redrawn):

```text
my-plugin/
  plugin.json
  skills/
    summarize/
      SKILL.md
  com.example.client/
    hooks/
      hooks.json
```

## 8. Versioning and the 1.1.0 draft

- One version covers the spec text and both schemas. Every release publishes both schemas under the same version `[S1 10.1]`.
- The `$schema` in `plugin.json` declares the targeted version. The version in `mcp.json` must match, otherwise MCP is disabled for that plugin while other components still load `[S1 10.1]`.
- Published schema identifiers are never reassigned. Plugins may keep targeting an older version. Clients decide support from the declared identifier `[S1 10.1]`.
- 1.1.0 Working Draft `[S4 spec/1.1.0.md, schemas/1.1.0/]` adds:
  - Portable hooks in a root `hooks.json` (schema `hooks.schema.json`). Events: `SessionStart`, `UserPromptSubmit`, `PreToolUse`, `PostToolUse`, `Stop`. Handlers are `{command, args, extensions}`. Results are JSON such as `{"additional_context": "text"}`, `{"decision": "deny", "reason": "text"}`, `{"decision": "allow"}`, `{"decision": "continue", "reason": "text"}`. A nonzero exit is a failure, not a decision.
  - Manifest fields `displayName`, `privacyPolicyUrl`, `termsOfServiceUrl`, and a conventional `assets/icon.png`.
  - `extensions` objects on individual MCP servers and hook handlers.
- Client status for 1.1.0: Codex 0.167.1 accepts only the 1.0.0 identifier and rejects other versions `[SRC utils/plugins/src/plugin_namespace.rs]`. Google Antigravity documents "Agent Plugins 1.0.0 and 1.1.0" including "1.1.0 portable hooks.json" `[https://antigravity.google/docs/plugins]`. The draft still defines no agent or subagent component type (subagents appear only inside hook semantics).

## 9. Conformance summary

A conformant client `[S1 11]`:

1. Loads a plugin from a directory path.
2. Validates the closed `plugin.json` schema selected by `$schema`, with the two non-fatal exceptions of section 2.
3. Ignores extension namespaces it does not implement.
4. Discovers each supported component type in its fixed location.
5. Supports at least one component type (skills or MCP). A skills-only client conforms.
6. If it supports MCP: at least one of `stdio` or `streamable-http`, `PLUGIN_ROOT` and `PLUGIN_DATA` provided and expanded, `command` treated as one token, plugin root as default `cwd`.
7. Keeps component failures isolated and should report them.

## 10. Clients that document support

Transports are those listed on `[S2]`. All listed clients support Agent Skills and MCP. "Confirmed" means the client page was opened on 2026-12-14.

| Client | Docs | Transports | Confirmed on the client page |
| --- | --- | --- | --- |
| VS Code | https://code.visualstudio.com/docs/agent-customization/agent-plugins | stdio, Streamable HTTP, legacy SSE | Calls Agent Plugins "an open standard for packaging skills and MCP servers across compatible clients". Agents, commands, rules, hooks are client-specific. Also reads Copilot, Claude and legacy OpenPlugin formats. Setting `chat.plugins.enabled` |
| GitHub Copilot | https://docs.github.com/en/copilot/concepts/agents/about-plugins | all three | Root `plugin.json` with the 1.0 `$schema`, `skills/`, root `mcp.json`, plus `com.github.copilot/` for Copilot components |
| Cursor | https://cursor.com/docs/plugins | all three | Spec-conformant plugins load. Native `.cursor-plugin/plugin.json` adds rules, agents, commands, hooks. Does not expand `${PLUGIN_ROOT}` or `${PLUGIN_DATA}` in `mcp.json` and tells authors to use `${CURSOR_PLUGIN_ROOT}` |
| ChatGPT and Codex | https://developers.openai.com/plugins | stdio, Streamable HTTP | Root `plugin.json` recommended, `extensions.com.openai`. Details in `codex.md` |
| Kiro | https://kiro.dev/docs/powers/ | all three | "Powers follow the Agent Plugins specification". Older `POWER.md` powers keep working |
| Hermes Agent | https://hermes-agent.nousresearch.com/docs/developer-guide/plugins#portable-agent-plugins-v1-packages | stdio, Streamable HTTP | Loads 1.0.0 packages through a compatibility adapter. Namespace `com.nousresearch.hermes` |
| OpenClaw | https://docs.openclaw.ai/plugins/bundles | all three | Bundles page covers the Agent Plugins standard next to Codex, Claude and Cursor layouts |
| Grok Bot | https://docs.x.ai/grok-bot/skills-routines-and-automations | all three | Not opened |
| NanoClaw | https://github.com/nanocoai/nanoclaw/blob/main/docs/templates.md | stdio, Streamable HTTP | Not opened |
| OpenHands | https://docs.openhands.dev/overview/agent-plugins | stdio, Streamable HTTP | Page implements the portable format and cites both 1.0.0 schema URLs |
| Perplexity Computer | https://www.perplexity.ai/help-center/en/articles/2026100802-create-or-upload-a-custom-plugin | Streamable HTTP, legacy SSE | Not opened |
| Google Antigravity | https://antigravity.google/docs/plugins | stdio, Streamable HTTP | Cites 1.0.0 and 1.1.0, `com.google.antigravity` overlays, portable `hooks.json` |
| Devin | https://docs.devin.ai/cli/extensibility/plugins/overview#compatible-formats | all three | Manifest precedence `.devin-plugin/plugin.json`, then `.claude-plugin/plugin.json`, then root `plugin.json`. Root `mcp.json` is read after `.mcp.json` |
| Command Code | https://commandcode.ai/docs/plugins | all three | Page cites both 1.0.0 schema URLs |

Claude Code is not on the compatible clients list `[S2]`. Its native plugin format (`.claude-plugin/plugin.json`) is read as a compatibility format by Codex `[SRC utils/plugins/src/plugin_namespace.rs]` and by Devin (row above).

Portability caveats found while reading client docs:

- Codex rejects `sse` servers and any schema version other than 1.0.0 `[SRC codex-mcp/src/agent_plugin_config.rs, utils/plugins/src/plugin_namespace.rs]`.
- Cursor does not expand the standard placeholders in `mcp.json` (row above), so `${PLUGIN_DATA}` arguments are not portable to it.
- A root `plugin.json` can lose to a native manifest in the same folder (Devin precedence above).

## 11. Minimal complete package

Directory layout and files for the smallest package that carries one skill and one stdio MCP server, built only from rules in `[S1]`:

```text
asdd-minimal/
  plugin.json
  mcp.json
  skills/
    asdd/
      SKILL.md
  bin/
    asdd-mcp
```

`plugin.json`:

```json
{
  "$schema": "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json",
  "name": "asdd-minimal",
  "version": "0.1.0",
  "description": "Spec-driven development workflow"
}
```

`mcp.json`:

```json
{
  "$schema": "https://agent-plugins.org/schemas/1.0.0/mcp.schema.json",
  "mcpServers": {
    "asdd": {
      "type": "stdio",
      "command": "./bin/asdd-mcp",
      "args": ["--state", "${PLUGIN_DATA}"]
    }
  }
}
```

`skills/asdd/SKILL.md`:

```md
---
name: asdd
description: Plan and deliver a change from a written spec. Use when the user asks for spec-driven development.
---

Follow the A-SDD workflow using the tools of the `asdd` MCP server.
```

## 12. Implications for A-SDD (inference, not a spec statement)

- The portable core covers two of the five A-SDD parts: the public skill and the MCP server. One root `plugin.json` plus `skills/` and `mcp.json` reaches every client in section 10.
- The orchestrator agent and the lifecycle hooks need one adapter per client: `extensions.<namespace>` data or a `<namespace>/` directory (for example `extensions.com.openai.hooks` for Codex, `com.github.copilot/agents/` and `com.github.copilot/hooks/` for Copilot), or the client's native format where no namespace exists.
- The `asdd` binary: a bundled executable must be referenced as `./bin/...`, and the format cannot select a binary per platform. Options are a small launcher script per platform family, or a bare `command` such as `asdd` that assumes a prior install on PATH.
- Target 1.0.0 in `$schema` today. Portable hooks arrive only with 1.1.0, which is still a draft and which Codex 0.167.1 does not load.
- Keep secrets and OAuth out of `mcp.json`. Use `PLUGIN_DATA` for state that must survive plugin updates.

## UNVERIFIED

- Client pages not opened: Grok Bot, NanoClaw, Perplexity Computer. Their rows repeat `[S2]` only.
- The page served at `cursor.com/docs/plugins` on 2026-12-14 was titled "Plugins | SpaceXSI Docs" and named the product "Grok Build" while describing the `.cursor-plugin/plugin.json` format. The facts in the Cursor row come from that page. The product naming was not investigated.
- No client was run against a test package. Every compatibility statement comes from documentation, plus source reading for Codex.
- Extension namespaces of VS Code itself, Cursor, Kiro, OpenClaw, OpenHands, Devin and Command Code: none seen in the pages read.
- Details of the 1.1.0 draft can change before publication. No publication date was found.
- Whether any client other than Antigravity already loads 1.1.0 packages.
- Research tooling: the SearXNG MCP search and the local Firecrawl instance did not respond. Pages were fetched directly from the URLs listed above.
