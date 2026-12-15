package entities

// McpServerScope tells where an MCP server is configured: the home configuration of a harness,
// the private entry of one project in that home configuration, or a file of the repository.
type McpServerScope string

const (
	McpServerScopeUser    McpServerScope = "user"
	McpServerScopeLocal   McpServerScope = "local"
	McpServerScopeProject McpServerScope = "project"

	McpTransportStdio          = "stdio"
	McpTransportHTTP           = "http"
	McpTransportSSE            = "sse"
	McpTransportStreamableHTTP = "streamable-http"
	McpTransportUnknown        = "unknown"
)

// McpServer is one configured MCP server reduced to the fields that are safe to show. Nothing
// else of the entry is ever kept: no environment, header, argument, working directory, nor the
// credentials, path, query or fragment of an address.
type McpServer struct {
	Name       string
	Harness    string
	Scope      McpServerScope
	Source     string
	Transport  string
	Executable string
	Host       string
	Enabled    bool
	Asdd       bool
}

// McpServerSource is one configuration location that was examined, found or not.
type McpServerSource struct {
	Harness  string
	Scope    McpServerScope
	Path     string
	Found    bool
	Readable bool
	Servers  int
}

// McpManagedList is a list of MCP servers an organization imposes on a harness.
type McpManagedList struct {
	Harness string
	Path    string
}

// McpServerTrust is what governance lets MCP output and credentials do.
type McpServerTrust struct {
	OutputTrusted         bool
	CredentialInheritance bool
}

// McpServerInventory is every recognized MCP server, where discovery looked, the managed lists,
// the trust governance grants and how many tools A-SDD itself serves.
type McpServerInventory struct {
	Servers   []McpServer
	Sources   []McpServerSource
	Managed   []McpManagedList
	Trust     McpServerTrust
	AsddTools int
}
