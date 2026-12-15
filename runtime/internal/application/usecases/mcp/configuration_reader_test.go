package mcp

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	testProjectRoot = "/work/project"
	plantedAddress  = "https://user:pass@mcp.example.test/v1?token=PLANTED-SECRET#PLANTED-FRAGMENT"
)

// expectedServer is what the allow-list must keep of one entry.
type expectedServer struct {
	name       string
	transport  string
	executable string
	host       string
	enabled    bool
	asdd       bool
}

func TestConfigurationReaderReadsEveryFormat(t *testing.T) {
	cases := []struct {
		name     string
		location serverLocation
		content  string
		expected []expectedServer
	}{
		{
			name:     "json object of Claude Code",
			location: serverLocation{harness: harnessClaudeCode, scope: entities.McpServerScopeUser, path: ".claude.json", format: formatJSON, keys: []string{keyServersCamel}},
			content: `{"mcpServers": {
				"context7": {"type": "stdio", "command": "npx", "args": ["-y", "@upstash/context7-mcp", "--api-key=PLANTED-SECRET"], "env": {"API_TOKEN": "PLANTED-SECRET"}, "cwd": "/PLANTED-SECRET"},
				"remote": {"type": "http", "url": "` + plantedAddress + `", "headers": {"Authorization": "Bearer PLANTED-SECRET"}},
				"events": {"type": "sse", "url": "https://events.example.test/sse"},
				"asdd": {"command": "${CLAUDE_PLUGIN_ROOT}/bin/asdd", "args": ["mcp", "serve"]}
			}, "oauthAccount": {"token": "PLANTED-SECRET"}}`,
			expected: []expectedServer{
				{name: "asdd", transport: entities.McpTransportStdio, executable: "asdd", enabled: true, asdd: true},
				{name: "context7", transport: entities.McpTransportStdio, executable: "npx", enabled: true},
				{name: "events", transport: entities.McpTransportSSE, host: "events.example.test", enabled: true},
				{name: "remote", transport: entities.McpTransportHTTP, host: "mcp.example.test", enabled: true},
			},
		},
		{
			name:     "json local scope of Claude Code keyed by the project root",
			location: serverLocation{harness: harnessClaudeCode, scope: entities.McpServerScopeLocal, path: ".claude.json", format: formatJSON, keys: []string{keyProjects, projectRootKey, keyServersCamel}},
			content: `{"projects": {
				"/work/other": {"mcpServers": {"elsewhere": {"command": "node"}}},
				"/work/project": {"mcpServers": {"private": {"command": "uvx", "args": ["--token", "PLANTED-SECRET"]}}}
			}}`,
			expected: []expectedServer{{name: "private", transport: entities.McpTransportStdio, executable: "uvx", enabled: true}},
		},
		{
			name:     "jsonc of OpenCode with comments, trailing commas and a command list",
			location: serverLocation{harness: harnessOpenCode, scope: entities.McpServerScopeUser, path: ".config/opencode/opencode.jsonc", format: formatJSONC, keys: []string{keyServerGroup}},
			content: `{
				// servers of OpenCode
				"mcp": {
					"local": {"type": "local", "command": ["bunx", "server", "--api-key=PLANTED-SECRET"], "environment": {"API_TOKEN": "PLANTED-SECRET"}, "enabled": false,},
					/* a remote one */
					"remote": {"type": "remote", "url": "` + plantedAddress + `", "headers": {"Authorization": "Bearer PLANTED-SECRET"},},
					"quoted": {"type": "remote", "url": "https://slashes.example.test/a//b"},
				},
			}`,
			expected: []expectedServer{
				{name: "local", transport: entities.McpTransportStdio, executable: "bunx", enabled: false},
				{name: "quoted", transport: entities.McpTransportHTTP, host: "slashes.example.test", enabled: true},
				{name: "remote", transport: entities.McpTransportHTTP, host: "mcp.example.test", enabled: true},
			},
		},
		{
			name:     "json object of OpenClaw",
			location: serverLocation{harness: harnessOpenClaw, scope: entities.McpServerScopeUser, path: ".openclaw/openclaw.json", format: formatJSON, keys: []string{keyServerGroup, keyServerList}},
			content:  `{"mcp": {"servers": {"files": {"command": "/opt/tools/files-mcp", "args": ["--api-key=PLANTED-SECRET"], "env": {"API_TOKEN": "PLANTED-SECRET"}}, "remote": {"transport": "streamable-http", "url": "` + plantedAddress + `"}}}}`,
			expected: []expectedServer{
				{name: "files", transport: entities.McpTransportStdio, executable: "files-mcp", enabled: true},
				{name: "remote", transport: entities.McpTransportStreamableHTTP, host: "mcp.example.test", enabled: true},
			},
		},
		{
			name:     "json list of OpenClaw, entries without a name skipped",
			location: serverLocation{harness: harnessOpenClaw, scope: entities.McpServerScopeUser, path: ".openclaw/openclaw.json", format: formatJSON, keys: []string{keyServerGroup, keyServerList}},
			content:  `{"mcp": {"servers": [{"name": "files", "command": "files-mcp", "disabled": true}, {"command": "anonymous"}, "text", {"name": "remote", "url": "` + plantedAddress + `"}]}}`,
			expected: []expectedServer{
				{name: "files", transport: entities.McpTransportStdio, executable: "files-mcp", enabled: false},
				{name: "remote", transport: entities.McpTransportHTTP, host: "mcp.example.test", enabled: true},
			},
		},
		{
			name:     "toml tables of Codex with quoted names and nested tables",
			location: serverLocation{harness: harnessCodex, scope: entities.McpServerScopeUser, path: ".codex/config.toml", format: formatTOMLTables, keys: []string{keyServersSnake}},
			content: `model = "gpt"  # a comment with [mcp_servers.fake]

[mcp_servers.context7]
command = "npx"
args = [
  "-y",
  "@upstash/context7-mcp", # comment inside a list
  "--api-key=PLANTED-SECRET",
]
env = { "API_TOKEN" = "PLANTED-SECRET" }
name = "ignored"

[mcp_servers.context7.env]
OTHER = "PLANTED-SECRET"
command = "not-a-server"

[mcp_servers."remote server"]
url = "` + plantedAddress + `"
http_headers = { Authorization = "Bearer PLANTED-SECRET" }
enabled = false

[mcp_servers.'asdd']
command = 'C:\tools\asdd.exe'
args = ["mcp", "serve"]

[profiles.default]
command = "elsewhere"
`,
			expected: []expectedServer{
				{name: "asdd", transport: entities.McpTransportStdio, executable: "asdd.exe", enabled: true, asdd: true},
				{name: "context7", transport: entities.McpTransportStdio, executable: "npx", enabled: true},
				{name: "remote server", transport: entities.McpTransportHTTP, host: "mcp.example.test", enabled: false},
			},
		},
		{
			name:     "toml array of ZeroClaw",
			location: serverLocation{harness: harnessZeroClaw, scope: entities.McpServerScopeUser, path: ".zeroclaw/config.toml", format: formatTOMLArray, keys: []string{keyServerGroup, keyServerList}},
			content: `[mcp]
enabled = true

[[mcp.servers]]
name = "files"
transport = "stdio"
command = "files-mcp"
args = ["--api-key=PLANTED-SECRET"]

[mcp.servers.env]
API_TOKEN = "PLANTED-SECRET"

[[mcp.servers]]
name = "remote"
transport = "sse"
url = "` + plantedAddress + `"

[[mcp.servers]]
command = "nameless"
`,
			expected: []expectedServer{
				{name: "files", transport: entities.McpTransportStdio, executable: "files-mcp", enabled: true},
				{name: "remote", transport: entities.McpTransportSSE, host: "mcp.example.test", enabled: true},
			},
		},
		{
			name:     "json object of Antigravity with serverUrl, url and a disabled server",
			location: serverLocation{harness: harnessAntigravity, scope: entities.McpServerScopeUser, path: ".gemini/config/mcp_config.json", format: formatJSON, keys: []string{keyServersCamel}},
			content: `{"mcpServers": {
				"searxng": {"command": "uvx", "args": ["mcp-searxng", "--token=PLANTED-SECRET"], "env": {"API_TOKEN": "PLANTED-SECRET"}},
				"docs": {"serverUrl": "` + plantedAddress + `", "headers": {"Authorization": "Bearer PLANTED-SECRET"}, "timeoutSeconds": 600},
				"memory": {"url": "https://memory.example.test/mcp", "disabled": true},
				"asdd": {"command": "asdd", "args": ["mcp", "serve"]}
			}}`,
			expected: []expectedServer{
				{name: "asdd", transport: entities.McpTransportStdio, executable: "asdd", enabled: true, asdd: true},
				{name: "docs", transport: entities.McpTransportHTTP, host: "mcp.example.test", enabled: true},
				{name: "memory", transport: entities.McpTransportHTTP, host: "memory.example.test", enabled: false},
				{name: "searxng", transport: entities.McpTransportStdio, executable: "uvx", enabled: true},
			},
		},
		{
			name:     "a file without the servers key declares none",
			location: serverLocation{harness: harnessCursor, scope: entities.McpServerScopeUser, path: ".cursor/mcp.json", format: formatJSON, keys: []string{keyServersCamel}},
			content:  `{"theme": "dark"}`,
			expected: []expectedServer{},
		},
	}
	reader := newConfigurationReader(testProjectRoot)
	for _, current := range cases {
		t.Run(current.name, func(t *testing.T) {
			entries, parsed := reader.Entries([]byte(current.content), current.location)
			if !parsed {
				t.Fatalf("the content did not parse")
			}
			servers := reader.Servers(entries, current.location, policies.SecretFirewall{})
			if len(servers) != len(current.expected) {
				t.Fatalf("expected %d servers, found %+v", len(current.expected), servers)
			}
			for index, expected := range current.expected {
				server := servers[index]
				found := expectedServer{name: server.Name, transport: server.Transport, executable: server.Executable, host: server.Host, enabled: server.Enabled, asdd: server.Asdd}
				if found != expected {
					t.Fatalf("server %d: expected %+v, found %+v", index, expected, found)
				}
				if server.Harness != current.location.harness || server.Scope != current.location.scope || server.Source != current.location.display() {
					t.Fatalf("server %d has the wrong origin: %+v", index, server)
				}
			}
			encoded, err := json.Marshal(servers)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			for _, planted := range []string{"PLANTED", "SECRET", "pass", "/v1", "token", "Bearer", "API_TOKEN", "api-key", "ignored", "not-a-server", "elsewhere"} {
				if strings.Contains(string(encoded), planted) {
					t.Fatalf("the servers carry %q: %s", planted, encoded)
				}
			}
		})
	}
}

func TestConfigurationReaderRefusesMalformedContent(t *testing.T) {
	cases := map[string]struct {
		format  serverFormat
		content string
	}{
		"json cut short":              {format: formatJSON, content: `{"mcpServers": {"a": {"command": "npx"}`},
		"json with a comment":         {format: formatJSON, content: "{\"mcpServers\": {} // no comments in JSON\n}"},
		"jsonc with an open comment":  {format: formatJSONC, content: `{"mcp": {}} /* never closed`},
		"jsonc that is not json":      {format: formatJSONC, content: `mcp: {}`},
		"toml with an open string":    {format: formatTOMLTables, content: "[mcp_servers.a]\ncommand = \"npx\nargs = []\n"},
		"toml with an open list":      {format: formatTOMLTables, content: "[mcp_servers.a]\nargs = [\"x\",\n"},
		"toml with an open header":    {format: formatTOMLTables, content: "[mcp_servers.a\ncommand = \"npx\"\n"},
		"toml with a line of garbage": {format: formatTOMLTables, content: "[mcp_servers.a]\nthis is not toml\n"},
		"toml with an empty value":    {format: formatTOMLArray, content: "[[mcp.servers]]\nname =\n"},
		"toml with a closing bracket": {format: formatTOMLArray, content: "[[mcp.servers]]\nname = \"a\" ]\n"},
	}
	reader := newConfigurationReader(testProjectRoot)
	for name, current := range cases {
		t.Run(name, func(t *testing.T) {
			location := serverLocation{harness: harnessCodex, scope: entities.McpServerScopeUser, format: current.format, keys: []string{keyServersSnake}}
			if _, parsed := reader.Entries([]byte(current.content), location); parsed {
				t.Fatalf("malformed content parsed: %q", current.content)
			}
		})
	}
}

func TestConfigurationReaderKeepsOnlyTheProgramOfACommand(t *testing.T) {
	cases := map[string]struct {
		command    []string
		executable string
	}{
		"a plain program":                    {command: []string{"npx"}, executable: "npx"},
		"an absolute path":                   {command: []string{"/usr/local/bin/asdd"}, executable: "asdd"},
		"a windows path":                     {command: []string{`C:\tools\server.exe`}, executable: "server.exe"},
		"a quoted path with spaces":          {command: []string{`"C:\Program Files\nodejs\npx.cmd" -y pkg`}, executable: "npx.cmd"},
		"a whole command line":               {command: []string{"npx -y @scope/pkg --api-key=PLANTED-SECRET"}, executable: "npx"},
		"a quoted program with a secret":     {command: []string{`"tool PLANTED-SECRET"`}, executable: "tool"},
		"a variable before the program":      {command: []string{"API_TOKEN=PLANTED-SECRET node"}, executable: ""},
		"a flag where the program should be": {command: []string{"--api-key=PLANTED-SECRET"}, executable: ""},
		"a command list":                     {command: []string{"bunx", "--api-key=PLANTED-SECRET"}, executable: "bunx"},
		"an empty command":                   {command: []string{"  "}, executable: ""},
		"no command at all":                  {command: nil, executable: ""},
		"a path that ends with a separator":  {command: []string{"/opt/tools/"}, executable: ""},
		"env as the program":                 {command: []string{"env"}, executable: "env"},
	}
	reader := newConfigurationReader(testProjectRoot)
	for name, current := range cases {
		t.Run(name, func(t *testing.T) {
			if executable, _ := reader.executable(current.command); executable != current.executable {
				t.Fatalf("expected %q, found %q", current.executable, executable)
			}
		})
	}
}

func TestConfigurationReaderKeepsOnlyTheHostOfAnAddress(t *testing.T) {
	cases := map[string]string{
		plantedAddress:                          "mcp.example.test",
		"http://localhost:8080/mcp?key=PLANTED": "localhost:8080",
		"mcp.example.test/v1?token=PLANTED":     "",
		"https://[PLANTED":                      "",
		"":                                      "",
	}
	reader := newConfigurationReader(testProjectRoot)
	for address, expected := range cases {
		if host := reader.host(address); host != expected {
			t.Fatalf("%q: expected host %q, found %q", address, expected, host)
		}
	}
}

func TestConfigurationReaderRecognizesTheAsddServer(t *testing.T) {
	cases := map[string]struct {
		entry string
		asdd  bool
	}{
		"the plugin manifest":            {entry: `{"command": "${CLAUDE_PLUGIN_ROOT}/bin/asdd", "args": ["mcp", "serve"]}`, asdd: true},
		"a windows build":                {entry: `{"command": "C:\\tools\\ASDD.exe", "args": ["mcp", "serve", "--project=x"]}`, asdd: true},
		"one command line":               {entry: `{"command": "asdd mcp serve"}`, asdd: true},
		"a command list":                 {entry: `{"command": ["asdd", "mcp", "serve"]}`, asdd: true},
		"another subcommand":             {entry: `{"command": "asdd", "args": ["mcp", "tools"]}`, asdd: false},
		"another program that runs asdd": {entry: `{"command": "node", "args": ["asdd", "mcp", "serve"]}`, asdd: false},
		"a remote server":                {entry: `{"url": "https://asdd.example.test/mcp/serve"}`, asdd: false},
	}
	reader := newConfigurationReader(testProjectRoot)
	location := serverLocation{harness: harnessClaudeCode, scope: entities.McpServerScopeProject, path: ".mcp.json", format: formatJSON, keys: []string{keyServersCamel}}
	for name, current := range cases {
		t.Run(name, func(t *testing.T) {
			entries, parsed := reader.Entries([]byte(`{"mcpServers": {"server": `+current.entry+`}}`), location)
			if !parsed || len(entries) != 1 {
				t.Fatalf("the entry did not parse: %v %+v", parsed, entries)
			}
			if server := reader.Servers(entries, location, policies.SecretFirewall{})[0]; server.Asdd != current.asdd {
				t.Fatalf("expected asdd %t, found %+v", current.asdd, server)
			}
		})
	}
}

func TestConfigurationReaderDropsControlCharacters(t *testing.T) {
	reader := newConfigurationReader(testProjectRoot)
	location := serverLocation{harness: harnessCursor, scope: entities.McpServerScopeProject, path: ".cursor/mcp.json", format: formatJSON, keys: []string{keyServersCamel}}
	entries, parsed := reader.Entries([]byte(`{"mcpServers": {"red\u001b[31m\u0007name": {"command": "to\u001bol"}}}`), location)
	if !parsed || len(entries) != 1 {
		t.Fatalf("the entry did not parse: %v %+v", parsed, entries)
	}
	server := reader.Servers(entries, location, policies.SecretFirewall{})[0]
	if server.Name != "red[31mname" || server.Executable != "tool" {
		t.Fatalf("control characters reached the output: %q %q", server.Name, server.Executable)
	}
}

func TestJSONCStripperKeepsStrings(t *testing.T) {
	content := `{"url": "https://a.test/x//y", "text": "/* not a comment */", "escaped": "a \"// b\"", } // tail`
	stripped := jsoncStripper{}.Strip([]byte(content))
	decoded := map[string]string{}
	if err := json.Unmarshal(stripped, &decoded); err != nil {
		t.Fatalf("the stripped text is not JSON: %v\n%s", err, stripped)
	}
	if decoded["url"] != "https://a.test/x//y" || decoded["text"] != "/* not a comment */" || decoded["escaped"] != `a "// b"` {
		t.Fatalf("a string changed: %+v", decoded)
	}
}
