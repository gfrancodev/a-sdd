package policies

import (
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

// DiscoveryScopeAll selects every scope.
const DiscoveryScopeAll = "all"

// DiscoveryScopeSelector turns the scope a caller names into the scopes to recognize.
type DiscoveryScopeSelector struct{}

// Select returns the scopes in recognition order. An empty name selects every scope.
func (DiscoveryScopeSelector) Select(name string) ([]entities.DiscoveryScope, error) {
	selections := map[string][]entities.DiscoveryScope{
		"":                                     entities.DiscoveryScopes,
		DiscoveryScopeAll:                      entities.DiscoveryScopes,
		string(entities.DiscoveryScopeMachine): {entities.DiscoveryScopeMachine},
		string(entities.DiscoveryScopeHarness): {entities.DiscoveryScopeHarness},
		string(entities.DiscoveryScopeProject): {entities.DiscoveryScopeProject},
	}
	scopes, known := selections[name]
	if !known {
		return nil, domainerrors.New(domainerrors.DiscoveryScopeUnknown, name+": use machine, harness, project or all")
	}
	return append([]entities.DiscoveryScope{}, scopes...), nil
}

// Includes reports whether a selection holds a scope.
func (DiscoveryScopeSelector) Includes(scopes []entities.DiscoveryScope, scope entities.DiscoveryScope) bool {
	for _, selected := range scopes {
		if selected == scope {
			return true
		}
	}
	return false
}
