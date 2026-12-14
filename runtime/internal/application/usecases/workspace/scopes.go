package workspace

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// Scopes resolves the demand a workspace command applies to and the governance in force for it.
type Scopes struct {
	documents  interfaces.ProjectRepository
	store      interfaces.StateStore
	governance *services.GovernanceService
}

// NewScopes creates the resolver.
func NewScopes(documents interfaces.ProjectRepository, store interfaces.StateStore, governance *services.GovernanceService) *Scopes {
	return &Scopes{documents: documents, store: store, governance: governance}
}

// Demand returns the demand named, or the active one, or nothing when the project has none.
func (s *Scopes) Demand(ctx context.Context, named string) (string, error) {
	if named != "" || !s.documents.Initialized(ctx) {
		return named, nil
	}
	active, _, err := s.store.Setting(ctx, services.SettingActiveDemand)
	return active, err
}

// Resolve returns the demand and the governance in force for it.
func (s *Scopes) Resolve(ctx context.Context, named string) (string, entities.EffectiveGovernance, error) {
	demand, err := s.Demand(ctx, named)
	if err != nil {
		return "", entities.EffectiveGovernance{}, err
	}
	governance, err := s.governance.Effective(ctx, demand)
	return demand, governance, err
}
