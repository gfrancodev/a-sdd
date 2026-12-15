package composition

import (
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/mcp"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/xmlstore"
)

// McpUseCases are the use cases over the MCP servers the harnesses and the project configure.
type McpUseCases struct {
	Servers *mcp.ListServersUseCase
}

// Mcp builds the use cases of the MCP context. The configuration files are read through the
// inspectors of discovery, so the home of the user is resolved the same way and never written.
func (c *Container) Mcp() McpUseCases {
	k := c.Kernel
	inspectors := c.discoveryInspectors()
	return McpUseCases{
		Servers: mcp.NewListServersUseCase(mcp.ListServersDependencies{
			Home: inspectors[entities.DiscoveryScopeHarness], Project: inspectors[entities.DiscoveryScopeProject],
			Tools: xmlstore.NewToolRepository(c.Resources), Governance: k.Governance, Evidence: k.Evidence, ProjectRoot: c.ProjectRoot,
		}),
	}
}
