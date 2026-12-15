# MCP server

`asdd mcp serve` offers the runtime to a harness as native tool calls over the Model Context
Protocol, on standard input and output. Every package the plugin builds declares it, so a harness
that loads the plugin starts it on its own.

## How a call runs

1. The server reads `registries/tools.xml` at start and checks every tool before serving any. A
   tool whose command could let a value become a flag, or that names a parameter it does not
   declare, stops the server with `TOOL_DEFINITION_INVALID`.
2. A call is checked against the parameters of its tool: a missing required value, a parameter
   the tool does not declare, a value of the wrong type or an option the tool does not offer is
   refused with `TOOL_ARGUMENT_INVALID`, and nothing runs.
3. The values fill the command template of the tool. A value is placed only after the `=` of a
   flag or after the argument that ends the flags, so `--authority=user` sent as a task identifier
   is just an identifier that does not exist.
4. The command runs in the same process, with `--json`, on the project of the working directory.
   Calls run one at a time. The tool returns what the command printed; when the command refuses,
   the result is an error that carries the identifier of the catalog, such as `GATE_FAILED`.

A tool can therefore do exactly what its command does, under the same gates, guards, hooks and
authority. No tool records the authority of the user: decisions reserved to the owner, such as
approving a master specification or skipping a task, stay in the terminal or in the Studio.

## Tools

`asdd mcp tools` lists them with their input schema and the command each one runs. The registry
holds the 17 runtime tools of the design (status, discovery, governance, skills, capability and
agent resolution, context recovery, demands, tasks, specification validation, hooks, gates,
evidence, verification, workspace synchronization and cleanup), a separate tool to block a task
with its reason, and seven tools over the semantic base:

| Tool | Command |
|------|---------|
| `xml_query` | `query run --collection --xpath`, a read only XPath 3.1 expression |
| `xml_run_query` | `query run <name>`, a registered query |
| `xml_index` | `query list` |
| `xml_search` | `index search` |
| `xml_get` | `resource show <reference>`, which also resolves references between documents |
| `xml_glossary` | the registered query `glossary.term` |
| `xml_context` | the registered query `task.get` |

Five read only tools serve an investigation (see `docs/debugging.md`):

| Tool | Command |
|------|---------|
| `asdd_har_analyze` | `har summary`: requests, errors, slowest requests and anomalies of a capture |
| `asdd_har_query` | `har query` with method, status, address, duration, type and failure filters |
| `asdd_har_compare` | `har compare`: what changed between the capture before and after a fix |
| `asdd_route_tool` | `tool route`: the capability that answers a need, or its fallback |
| `asdd_debug_session` | `debug show`: a session with its hypotheses and the next step |

The design also names `xml_xquery`, `xml_describe`, `xml_resolve`, `xml_validate`, `xml_assert`,
`xml_aggregate`, `xml_diff` and `xml_transform`. They are not offered: the runtime has no XQuery
engine and no authorized transformation, `xml_get` resolves references, `asdd_validate_spec` and
`asdd_check_gate` validate and assert, and registered queries such as `tasks.count-by-status`
aggregate.

## Servers the harnesses configure

`asdd mcp servers` lists the MCP servers each harness and the project configure, without changing
anything. It reads the files the detectors of `discovery/detectors/mcp-servers.xml` and the
`project-mcp` detectors of `discovery/detectors/frameworks.xml` point at, with the same content
limit as discovery:

| Harness | Scope | File | Where the servers are |
|---------|-------|------|-----------------------|
| `antigravity` | user | `~/.gemini/config/mcp_config.json` | `mcpServers`, a remote address in `serverUrl` or `url` |
| `claude-code` | user | `~/.claude.json` | `mcpServers` |
| `claude-code` | local | `~/.claude.json` | `projects` entry of the project root, `mcpServers` |
| `codex` | user | `~/.codex/config.toml` | `[mcp_servers.NAME]` tables |
| `copilot` | user | `~/.copilot/mcp-config.json` | `mcpServers` |
| `cursor` | user | `~/.cursor/mcp.json` | `mcpServers` |
| `grok-build` | user | `~/.grok/config.toml` | `[mcp_servers.NAME]` tables |
| `opencode` | user | `~/.config/opencode/opencode.json` and `.jsonc` | `mcp`, comments allowed |
| `openclaw` | user | `~/.openclaw/openclaw.json` | `mcp.servers`, an object or a list of entries with `name` |
| `zeroclaw` | user | `~/.zeroclaw/config.toml` | `[[mcp.servers]]` with `name` |
| `antigravity` | project | `.agents/mcp_config.json` | `mcpServers`, a remote address in `serverUrl` or `url` |
| `claude-code` | project | `.mcp.json` | `mcpServers` |
| `copilot` | project | `.github/mcp.json` | `mcpServers` |
| `cursor` | project | `.cursor/mcp.json` | `mcpServers` |
| `codex` | project | `.codex/config.toml` | `[mcp_servers.NAME]` tables |
| `opencode` | project | `opencode.json` and `opencode.jsonc` | `mcp`, comments allowed |

Server entries hold credentials, so the reader keeps an allow-list and nothing else: the name,
the harness, the scope, the file (under the home written as `~/`), the transport, the base name of
the executable of a local server, the host of the address of a remote one and whether it is
enabled. Environment, headers, arguments, the working directory and the credentials, path, query
and fragment of an address never leave it. Arguments are looked at for one thing only: whether the
entry is the A-SDD server itself, the executable `asdd` with `mcp` and `serve`. A missing file is
listed as not found and a file that cannot be read or parsed as not readable; neither fails the
command.

```json
{
  "servers": [
    {"name": "context7", "harness": "claude-code", "scope": "user", "source": "~/.claude.json",
     "transport": "stdio", "executable": "npx", "host": "", "enabled": true, "asdd": false}
  ],
  "sources": [
    {"harness": "claude-code", "scope": "user", "path": "~/.claude.json", "found": true, "readable": true, "servers": 1}
  ],
  "managed": [{"harness": "claude-code", "path": "/etc/claude-code/managed-mcp.json"}],
  "trust": {"output_trusted": false, "credential_inheritance": false},
  "asdd_tools": 30
}
```

`sources` has one entry for every location examined, found or not. `managed` lists the managed
server lists of Claude Code that exist on the machine. `trust` carries the governance policies
`tools.mcp.output-trusted` and `tools.mcp.credential-inheritance`, and `asdd_tools` is the number
of tools `asdd mcp tools` lists. Without `--json` the command prints the same as a table.

## Adding a tool

Add the tool to `registries/tools.xml` with its parameters and its `run`. The tests check it:
`TestToolsRunExistingCommands` fails when the command or one of its flags does not exist, and
`TestCommandRegistryIsCurrent` fails until `registries/commands.xml` is generated again with
`ASDD_UPDATE_REGISTRY=1 go test ./runtime/internal/presentation/cli -run TestCommandRegistryIsCurrent`.
