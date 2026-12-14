package composition

import (
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/tool"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/xmlstore"
)

// ToolUseCases are the use cases of the tools served over MCP.
type ToolUseCases struct {
	List    *tool.ListToolsUseCase
	Prepare *tool.PrepareToolCallUseCase
}

// Tool builds the use cases of the tool context.
func (c *Container) Tool() ToolUseCases {
	return ToolUseCases{
		List:    tool.NewListToolsUseCase(xmlstore.NewToolRepository(c.Resources)),
		Prepare: tool.NewPrepareToolCallUseCase(),
	}
}
