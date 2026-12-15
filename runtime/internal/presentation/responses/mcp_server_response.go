package responses

import (
	"fmt"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// McpServerResponse is one configured MCP server, with only the fields that are safe to show.
type McpServerResponse struct {
	Name       string `json:"name"`
	Harness    string `json:"harness"`
	Scope      string `json:"scope"`
	Source     string `json:"source"`
	Transport  string `json:"transport"`
	Executable string `json:"executable"`
	Host       string `json:"host"`
	Enabled    bool   `json:"enabled"`
	Asdd       bool   `json:"asdd"`
}

// McpServerSourceResponse is one location that was examined.
type McpServerSourceResponse struct {
	Harness  string `json:"harness"`
	Scope    string `json:"scope"`
	Path     string `json:"path"`
	Found    bool   `json:"found"`
	Readable bool   `json:"readable"`
	Servers  int    `json:"servers"`
}

// McpManagedListResponse is a managed list of servers that exists on the machine.
type McpManagedListResponse struct {
	Harness string `json:"harness"`
	Path    string `json:"path"`
}

// McpServerTrustResponse is what governance lets MCP output and credentials do.
type McpServerTrustResponse struct {
	OutputTrusted         bool `json:"output_trusted"`
	CredentialInheritance bool `json:"credential_inheritance"`
}

// McpServerListResponse is the output of asdd mcp servers.
type McpServerListResponse struct {
	Servers   []McpServerResponse       `json:"servers"`
	Sources   []McpServerSourceResponse `json:"sources"`
	Managed   []McpManagedListResponse  `json:"managed"`
	Trust     McpServerTrustResponse    `json:"trust"`
	AsddTools int                       `json:"asdd_tools"`
}

// McpServerMapper writes the MCP servers the harnesses and the project configure.
type McpServerMapper struct{}

// ToList maps the inventory, with empty lists written as lists.
func (McpServerMapper) ToList(inventory entities.McpServerInventory) McpServerListResponse {
	response := McpServerListResponse{
		Servers: []McpServerResponse{}, Sources: []McpServerSourceResponse{}, Managed: []McpManagedListResponse{},
		Trust:     McpServerTrustResponse{OutputTrusted: inventory.Trust.OutputTrusted, CredentialInheritance: inventory.Trust.CredentialInheritance},
		AsddTools: inventory.AsddTools,
	}
	for _, server := range inventory.Servers {
		response.Servers = append(response.Servers, McpServerResponse{
			Name: server.Name, Harness: server.Harness, Scope: string(server.Scope), Source: server.Source, Transport: server.Transport,
			Executable: server.Executable, Host: server.Host, Enabled: server.Enabled, Asdd: server.Asdd,
		})
	}
	for _, source := range inventory.Sources {
		response.Sources = append(response.Sources, McpServerSourceResponse{
			Harness: source.Harness, Scope: string(source.Scope), Path: source.Path, Found: source.Found, Readable: source.Readable, Servers: source.Servers,
		})
	}
	for _, list := range inventory.Managed {
		response.Managed = append(response.Managed, McpManagedListResponse{Harness: list.Harness, Path: list.Path})
	}
	return response
}

// Lines writes a table of the servers, then where discovery looked, the managed lists and the trust.
func (r McpServerListResponse) Lines() []string {
	lines := []string{fmt.Sprintf("MCP servers: %d, locations examined: %d, tools A-SDD serves: %d", len(r.Servers), len(r.Sources), r.AsddTools)}
	if len(r.Servers) > 0 {
		lines = append(lines, fmt.Sprintf("  %-24s %-12s %-8s %-16s %-28s %s", "NAME", "HARNESS", "SCOPE", "TRANSPORT", "TARGET", "SOURCE"))
	}
	for _, server := range r.Servers {
		lines = append(lines, fmt.Sprintf("  %-24s %-12s %-8s %-16s %-28s %s%s", server.Name, server.Harness, server.Scope, server.Transport, server.target(), server.Source, server.marks()))
	}
	lines = append(lines, "sources:")
	for _, source := range r.Sources {
		lines = append(lines, fmt.Sprintf("  %-12s %-8s %-36s %s", source.Harness, source.Scope, source.Path, source.state()))
	}
	lines = append(lines, "managed lists:")
	for _, list := range r.Managed {
		lines = append(lines, fmt.Sprintf("  %-12s %s", list.Harness, list.Path))
	}
	if len(r.Managed) == 0 {
		lines = append(lines, "  none")
	}
	return append(lines, fmt.Sprintf("trust: output trusted %t, credential inheritance %t", r.Trust.OutputTrusted, r.Trust.CredentialInheritance))
}

// target is the executable of a local server or the host of a remote one.
func (r McpServerResponse) target() string {
	if r.Executable != "" {
		return r.Executable
	}
	if r.Host != "" {
		return r.Host
	}
	return "-"
}

func (r McpServerResponse) marks() string {
	marks := map[bool]string{true: "", false: "  disabled"}[r.Enabled]
	if r.Asdd {
		marks += "  A-SDD"
	}
	return marks
}

func (r McpServerSourceResponse) state() string {
	if !r.Found {
		return "not found"
	}
	if !r.Readable {
		return "not readable"
	}
	return fmt.Sprintf("servers: %d", r.Servers)
}
