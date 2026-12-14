// Package agent holds the use cases of the agent registry and of routing: who exists and
// who should take a piece of work.
package agent

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// ListAgentsUseCase reads the agents available for routing: the registry of the plugin
// merged with the one of the project, whose entries win.
type ListAgentsUseCase struct {
	registries interfaces.AgentRegistryRepository
	router     policies.AgentRouter
}

// NewListAgentsUseCase creates the use case.
func NewListAgentsUseCase(registries interfaces.AgentRegistryRepository) *ListAgentsUseCase {
	return &ListAgentsUseCase{registries: registries}
}

// Execute returns the merged registry.
func (u *ListAgentsUseCase) Execute(ctx context.Context) (entities.AgentRegistry, error) {
	plugin, err := u.registries.Plugin(ctx)
	if err != nil {
		return entities.AgentRegistry{}, err
	}
	project, err := u.registries.Project(ctx)
	if err != nil {
		return entities.AgentRegistry{}, err
	}
	return u.router.Merge(plugin, project), nil
}
