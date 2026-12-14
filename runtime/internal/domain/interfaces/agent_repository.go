package interfaces

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// AgentRegistryRepository reads the agent registries: the one the plugin ships and the one
// the project keeps.
type AgentRegistryRepository interface {
	// Plugin reads the registry of the plugin.
	Plugin(ctx context.Context) (entities.AgentRegistry, error)
	// Project reads the registry of the project. A project without one has no agents of its own.
	Project(ctx context.Context) (entities.AgentRegistry, error)
}
