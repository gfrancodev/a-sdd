package mcp

import "github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"

// serverFormat names how a configuration file declares its servers.
type serverFormat string

const (
	formatJSON       serverFormat = "json"
	formatJSONC      serverFormat = "jsonc"
	formatTOMLTables serverFormat = "toml-tables"
	formatTOMLArray  serverFormat = "toml-array"

	harnessAntigravity = "antigravity"
	harnessClaudeCode  = "claude-code"
	harnessCodex       = "codex"
	harnessCopilot     = "copilot"
	harnessCursor      = "cursor"
	harnessGrokBuild   = "grok-build"
	harnessOpenCode    = "opencode"
	harnessOpenClaw    = "openclaw"
	harnessZeroClaw    = "zeroclaw"

	keyServersCamel = "mcpServers"
	keyServersSnake = "mcp_servers"
	keyServerGroup  = "mcp"
	keyServerList   = "servers"
	keyProjects     = "projects"

	// projectRootKey stands for the absolute root of the project among the keys of a location.
	projectRootKey = "{project-root}"

	homeDisplayPrefix = "~/"
)

// serverLocation is one file where a harness declares MCP servers. The path is relative to the
// home of the user, or to the project root for the project scope. The keys lead to the servers:
// object members for JSON, the table prefix for TOML.
type serverLocation struct {
	harness string
	scope   entities.McpServerScope
	path    string
	format  serverFormat
	keys    []string
}

// display tells where the location is, with the home of the user written as ~/.
func (l serverLocation) display() string {
	if l.scope == entities.McpServerScopeProject {
		return l.path
	}
	return homeDisplayPrefix + l.path
}

// serverLocations are the locations the detectors of discovery/detectors/mcp-servers.xml and the
// project-mcp detectors of discovery/detectors/frameworks.xml declare, in the order they are examined.
var serverLocations = []serverLocation{
	{harness: harnessAntigravity, scope: entities.McpServerScopeUser, path: ".gemini/config/mcp_config.json", format: formatJSON, keys: []string{keyServersCamel}},
	{harness: harnessClaudeCode, scope: entities.McpServerScopeUser, path: ".claude.json", format: formatJSON, keys: []string{keyServersCamel}},
	{harness: harnessClaudeCode, scope: entities.McpServerScopeLocal, path: ".claude.json", format: formatJSON, keys: []string{keyProjects, projectRootKey, keyServersCamel}},
	{harness: harnessCodex, scope: entities.McpServerScopeUser, path: ".codex/config.toml", format: formatTOMLTables, keys: []string{keyServersSnake}},
	{harness: harnessCopilot, scope: entities.McpServerScopeUser, path: ".copilot/mcp-config.json", format: formatJSON, keys: []string{keyServersCamel}},
	{harness: harnessCursor, scope: entities.McpServerScopeUser, path: ".cursor/mcp.json", format: formatJSON, keys: []string{keyServersCamel}},
	{harness: harnessGrokBuild, scope: entities.McpServerScopeUser, path: ".grok/config.toml", format: formatTOMLTables, keys: []string{keyServersSnake}},
	{harness: harnessOpenCode, scope: entities.McpServerScopeUser, path: ".config/opencode/opencode.json", format: formatJSONC, keys: []string{keyServerGroup}},
	{harness: harnessOpenCode, scope: entities.McpServerScopeUser, path: ".config/opencode/opencode.jsonc", format: formatJSONC, keys: []string{keyServerGroup}},
	{harness: harnessOpenClaw, scope: entities.McpServerScopeUser, path: ".openclaw/openclaw.json", format: formatJSON, keys: []string{keyServerGroup, keyServerList}},
	{harness: harnessZeroClaw, scope: entities.McpServerScopeUser, path: ".zeroclaw/config.toml", format: formatTOMLArray, keys: []string{keyServerGroup, keyServerList}},
	{harness: harnessAntigravity, scope: entities.McpServerScopeProject, path: ".agents/mcp_config.json", format: formatJSON, keys: []string{keyServersCamel}},
	{harness: harnessClaudeCode, scope: entities.McpServerScopeProject, path: ".mcp.json", format: formatJSON, keys: []string{keyServersCamel}},
	{harness: harnessCopilot, scope: entities.McpServerScopeProject, path: ".github/mcp.json", format: formatJSON, keys: []string{keyServersCamel}},
	{harness: harnessCursor, scope: entities.McpServerScopeProject, path: ".cursor/mcp.json", format: formatJSON, keys: []string{keyServersCamel}},
	{harness: harnessCodex, scope: entities.McpServerScopeProject, path: ".codex/config.toml", format: formatTOMLTables, keys: []string{keyServersSnake}},
	{harness: harnessOpenCode, scope: entities.McpServerScopeProject, path: "opencode.json", format: formatJSONC, keys: []string{keyServerGroup}},
	{harness: harnessOpenCode, scope: entities.McpServerScopeProject, path: "opencode.jsonc", format: formatJSONC, keys: []string{keyServerGroup}},
}

// managedLists are the files through which an organization imposes the MCP servers of a harness.
var managedLists = []entities.McpManagedList{
	{Harness: harnessClaudeCode, Path: "/etc/claude-code/managed-mcp.json"},
	{Harness: harnessClaudeCode, Path: "/Library/Application Support/ClaudeCode/managed-mcp.json"},
	{Harness: harnessClaudeCode, Path: "C:/Program Files/ClaudeCode/managed-mcp.json"},
}
