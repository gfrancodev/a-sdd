package interfaces

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// ToolRepository reads the tool registry of the plugin.
type ToolRepository interface {
	// Tools returns every tool of the registry, in the order it declares them.
	Tools(ctx context.Context) ([]entities.ToolDefinition, error)
}
