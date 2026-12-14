package composition

import (
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/tool"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/xmlstore"
)

// ToolUseCases are the use cases of the tools served over MCP.
type ToolUseCases struct {
	List      *tool.ListToolsUseCase
	Prepare   *tool.PrepareToolCallUseCase
	Route     *tool.RouteToolUseCase
	Recommend *tool.RecommendToolsUseCase
}

// Tool builds the use cases of the tool context.
func (c *Container) Tool() ToolUseCases {
	return ToolUseCases{
		List:    tool.NewListToolsUseCase(xmlstore.NewToolRepository(c.Resources)),
		Prepare: tool.NewPrepareToolCallUseCase(),
	}
}

// ToolGuidance builds the use cases that route needs to capabilities and recommend tools.
func (c *Container) ToolGuidance() ToolUseCases {
	guidance := xmlstore.NewToolGuidanceRepository(c.Resources)
	records := xmlstore.NewDiscoveryStore(c.Project, c.Machine, c.Engine)
	return ToolUseCases{
		Route:     tool.NewRouteToolUseCase(guidance, c.Kernel.Capabilities, c.Kernel.Hooks),
		Recommend: tool.NewRecommendToolsUseCase(guidance, records, c.Kernel.Capabilities, c.Kernel.Governance, c.Kernel.Hooks),
	}
}
