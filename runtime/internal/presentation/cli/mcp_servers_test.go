package cli_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
	"github.com/gfrancodev/a-sdd/runtime/internal/testsupport"
)

const (
	plantedSecret  = "PLANTED-SECRET"
	plantedAddress = "https://user:pass@mcp.example.test/v1?token=PLANTED-SECRET#PLANTED-FRAGMENT"
	plantedHost    = "mcp.example.test"
)

// plantedJSONEntries are a local and a remote server that carry every kind of credential.
const plantedJSONEntries = `
	"local-planted": {"type": "stdio", "command": "npx", "args": ["-y", "pkg", "--api-key=PLANTED-SECRET"], "env": {"API_TOKEN": "PLANTED-SECRET"}, "cwd": "/PLANTED-SECRET"},
	"remote-planted": {"type": "http", "url": "` + plantedAddress + `", "headers": {"Authorization": "Bearer PLANTED-SECRET"}}`

// plantedAntigravityEntries are the same servers in the format of Antigravity, whose remote
// address is serverUrl.
const plantedAntigravityEntries = `
	"local-planted": {"command": "npx", "args": ["-y", "pkg", "--api-key=PLANTED-SECRET"], "env": {"API_TOKEN": "PLANTED-SECRET"}, "cwd": "/PLANTED-SECRET"},
	"remote-planted": {"serverUrl": "` + plantedAddress + `", "headers": {"Authorization": "Bearer PLANTED-SECRET"}}`

const plantedTOMLTables = `[mcp_servers.local-planted]
command = "npx"
args = ["-y", "pkg", "--api-key=PLANTED-SECRET"]
env = { API_TOKEN = "PLANTED-SECRET" }
cwd = "/PLANTED-SECRET"

[mcp_servers.local-planted.env]
API_TOKEN = "PLANTED-SECRET"

[mcp_servers."remote-planted"]
url = "` + plantedAddress + `"
http_headers = { Authorization = "Bearer PLANTED-SECRET" }
`

const plantedTOMLArray = `[mcp]
enabled = true

[[mcp.servers]]
name = "local-planted"
transport = "stdio"
command = "npx"
args = ["-y", "pkg", "--api-key=PLANTED-SECRET"]

[mcp.servers.env]
API_TOKEN = "PLANTED-SECRET"

[[mcp.servers]]
name = "remote-planted"
transport = "http"
url = "` + plantedAddress + `"

[mcp.servers.headers]
Authorization = "Bearer PLANTED-SECRET"
`

const plantedJSONC = `{
	// OpenCode accepts comments and trailing commas
	"mcp": {
		"local-planted": {"type": "local", "command": ["npx", "-y", "pkg", "--api-key=PLANTED-SECRET"], "environment": {"API_TOKEN": "PLANTED-SECRET"},},
		/* remote */
		"remote-planted": {"type": "remote", "url": "` + plantedAddress + `", "headers": {"Authorization": "Bearer PLANTED-SECRET"},},
	},
}`

const plantedOpenClawList = `{"mcp": {"servers": [
	{"name": "local-planted", "command": "npx", "args": ["--api-key=PLANTED-SECRET"], "env": {"API_TOKEN": "PLANTED-SECRET"}},
	{"name": "remote-planted", "url": "` + plantedAddress + `", "headers": {"Authorization": "Bearer PLANTED-SECRET"}}
]}}`

// writeFile creates a file and its directories under a root the test owns.
func writeFile(t *testing.T, root string, relative string, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create the directory of %s: %v", relative, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", relative, err)
	}
}

func decodeServers(t *testing.T, result testsupport.Result) responses.McpServerListResponse {
	t.Helper()
	decoded := responses.McpServerListResponse{}
	if err := json.Unmarshal([]byte(result.Stdout), &decoded); err != nil {
		t.Fatalf("the output is not the servers contract: %v\n%s", err, result.Stdout)
	}
	return decoded
}

func sourceOf(t *testing.T, decoded responses.McpServerListResponse, scope string, path string) responses.McpServerSourceResponse {
	t.Helper()
	for _, source := range decoded.Sources {
		if source.Scope == scope && source.Path == path {
			return source
		}
	}
	t.Fatalf("no source %s %s in %+v", scope, path, decoded.Sources)
	return responses.McpServerSourceResponse{}
}

func TestMcpServersNeverCarryCredentials(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{})
	home := os.Getenv("HOME")
	claude := map[string]json.RawMessage{
		"mcpServers":   json.RawMessage(`{` + plantedJSONEntries + `}`),
		"oauthAccount": json.RawMessage(`{"accessToken": "PLANTED-SECRET"}`),
		"projects":     json.RawMessage(`{` + mustQuote(t, project.Root) + `: {"mcpServers": {"private-planted": {"command": "uvx", "args": ["--token", "PLANTED-SECRET"], "env": {"API_TOKEN": "PLANTED-SECRET"}}}}}`),
	}
	writeFile(t, home, ".claude.json", string(mustMarshal(t, claude)))
	writeFile(t, home, ".codex/config.toml", plantedTOMLTables)
	writeFile(t, home, ".copilot/mcp-config.json", `{"mcpServers": {`+plantedJSONEntries+`}}`)
	writeFile(t, home, ".cursor/mcp.json", `{"mcpServers": {`+plantedJSONEntries+`}}`)
	writeFile(t, home, ".grok/config.toml", plantedTOMLTables)
	writeFile(t, home, ".config/opencode/opencode.jsonc", plantedJSONC)
	writeFile(t, home, ".openclaw/openclaw.json", plantedOpenClawList)
	writeFile(t, home, ".zeroclaw/config.toml", plantedTOMLArray)
	writeFile(t, home, ".gemini/config/mcp_config.json", `{"mcpServers": {`+plantedAntigravityEntries+`}}`)
	writeFile(t, project.Root, ".agents/mcp_config.json", `{"mcpServers": {`+plantedAntigravityEntries+`}}`)
	writeFile(t, project.Root, ".mcp.json", `{"mcpServers": {`+plantedJSONEntries+`, "asdd": {"command": "${CLAUDE_PLUGIN_ROOT}/bin/asdd", "args": ["mcp", "serve"]}}}`)
	writeFile(t, project.Root, ".github/mcp.json", `{"mcpServers": {`+plantedJSONEntries+`}}`)
	writeFile(t, project.Root, ".cursor/mcp.json", `{"mcpServers": {`+plantedJSONEntries+`}}`)
	writeFile(t, project.Root, ".codex/config.toml", plantedTOMLTables)
	writeFile(t, project.Root, "opencode.json", plantedJSONC)

	result := project.RunJSON("mcp", "servers").Expect(t, exitSuccess)

	compact := bytes.Buffer{}
	if err := json.Compact(&compact, []byte(result.Stdout)); err != nil {
		t.Fatalf("compact the output: %v", err)
	}
	withoutScopes := strings.ReplaceAll(compact.String(), `"scope":"user"`, "")
	rejectText(t, withoutScopes, plantedSecret, "PLANTED", "user", "pass", "/v1", "token", "Bearer", "Authorization",
		"API_TOKEN", "api-key", "cwd", "env", "headers", "args", "-y", "pkg", home, project.Root)

	decoded := decodeServers(t, result)
	if len(decoded.Sources) != 18 {
		t.Fatalf("expected one source for each of the 18 locations, found %d", len(decoded.Sources))
	}
	readable := map[string]int{
		"user ~/.claude.json": 2, "local ~/.claude.json": 1, "user ~/.codex/config.toml": 2, "user ~/.copilot/mcp-config.json": 2,
		"user ~/.cursor/mcp.json": 2, "user ~/.grok/config.toml": 2, "user ~/.config/opencode/opencode.jsonc": 2,
		"user ~/.openclaw/openclaw.json": 2, "user ~/.zeroclaw/config.toml": 2, "project .mcp.json": 3, "project .github/mcp.json": 2,
		"project .cursor/mcp.json": 2, "project .codex/config.toml": 2, "project opencode.json": 2,
		"user ~/.gemini/config/mcp_config.json": 2, "project .agents/mcp_config.json": 2,
	}
	total := 0
	for _, source := range decoded.Sources {
		servers, expected := readable[source.Scope+" "+source.Path]
		if source.Found != expected || source.Readable != expected || source.Servers != servers {
			t.Fatalf("source %+v: expected found and readable %t with %d servers", source, expected, servers)
		}
		total += servers
	}
	if len(decoded.Servers) != total {
		t.Fatalf("expected %d servers, found %d", total, len(decoded.Servers))
	}
	asdd := 0
	for _, server := range decoded.Servers {
		if strings.HasPrefix(server.Name, "remote") && (server.Host != plantedHost || server.Executable != "" || server.Transport != "http") {
			t.Fatalf("a remote server keeps more or less than its host: %+v", server)
		}
		if !strings.HasPrefix(server.Name, "remote") && server.Host != "" {
			t.Fatalf("a local server has a host: %+v", server)
		}
		if server.Asdd {
			asdd++
		}
	}
	if asdd != 1 {
		t.Fatalf("expected the A-SDD server once, found %d", asdd)
	}
	tools := map[string][]json.RawMessage{}
	if err := json.Unmarshal([]byte(project.RunJSON("mcp", "tools").Expect(t, exitSuccess).Stdout), &tools); err != nil {
		t.Fatalf("decode the tools: %v", err)
	}
	if decoded.AsddTools != len(tools["tools"]) || decoded.AsddTools == 0 {
		t.Fatalf("asdd_tools %d, asdd mcp tools lists %d", decoded.AsddTools, len(tools["tools"]))
	}
	if decoded.Trust.OutputTrusted || decoded.Trust.CredentialInheritance {
		t.Fatalf("the trust policies default to false: %+v", decoded.Trust)
	}
	expectText(t, result.Stdout, `"managed": [`, `"asdd_tools": `, `"output_trusted": false`, `"credential_inheritance": false`)
}

func TestMcpServersToleratesMissingAndMalformedFiles(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{})
	home := os.Getenv("HOME")
	writeFile(t, home, ".claude.json", `{"mcpServers": {"cut": {"command": "npx"`)
	writeFile(t, home, ".codex/config.toml", "[mcp_servers.open\ncommand = \"npx\n")
	writeFile(t, home, ".config/opencode/opencode.json", `{"mcp": {}} /* never closed`)
	writeFile(t, project.Root, ".mcp.json", `{"mcpServers": {"context7": {"command": "npx", "args": ["-y", "@upstash/context7-mcp"]}}}`)
	writeFile(t, project.Root, ".cursor/mcp.json", "not json at all")
	if err := os.MkdirAll(filepath.Join(project.Root, ".github", "mcp.json"), 0o755); err != nil {
		t.Fatalf("create a directory where a file is expected: %v", err)
	}

	decoded := decodeServers(t, project.RunJSON("mcp", "servers").Expect(t, exitSuccess))

	cases := []struct {
		scope    string
		path     string
		found    bool
		readable bool
		servers  int
	}{
		{scope: "user", path: "~/.claude.json", found: true},
		{scope: "local", path: "~/.claude.json", found: true},
		{scope: "user", path: "~/.codex/config.toml", found: true},
		{scope: "user", path: "~/.config/opencode/opencode.json", found: true},
		{scope: "user", path: "~/.cursor/mcp.json"},
		{scope: "user", path: "~/.zeroclaw/config.toml"},
		{scope: "user", path: "~/.gemini/config/mcp_config.json"},
		{scope: "project", path: ".agents/mcp_config.json"},
		{scope: "project", path: ".mcp.json", found: true, readable: true, servers: 1},
		{scope: "project", path: ".cursor/mcp.json", found: true},
		{scope: "project", path: ".github/mcp.json"},
		{scope: "project", path: "opencode.jsonc"},
	}
	for _, current := range cases {
		source := sourceOf(t, decoded, current.scope, current.path)
		if source.Found != current.found || source.Readable != current.readable || source.Servers != current.servers {
			t.Fatalf("source %+v: expected found %t, readable %t, %d servers", source, current.found, current.readable, current.servers)
		}
	}
	if len(decoded.Servers) != 1 || decoded.Servers[0].Name != "context7" || decoded.Servers[0].Executable != "npx" || decoded.Servers[0].Transport != "stdio" {
		t.Fatalf("expected only the server of the readable file: %+v", decoded.Servers)
	}

	text := project.Run("mcp", "servers").Expect(t, exitSuccess)
	expectText(t, text.Stdout, "MCP servers: 1, locations examined: 18", "context7", "not readable", "not found", "trust: output trusted false")
}

func mustQuote(t *testing.T, text string) string {
	t.Helper()
	encoded, err := json.Marshal(text)
	if err != nil {
		t.Fatalf("quote %s: %v", text, err)
	}
	return string(encoded)
}

func mustMarshal(t *testing.T, document map[string]json.RawMessage) []byte {
	t.Helper()
	encoded, err := json.Marshal(document)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return encoded
}
