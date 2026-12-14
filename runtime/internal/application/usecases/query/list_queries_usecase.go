package query

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// ListQueriesInput selects the registered queries to list. An empty tag lists every query.
type ListQueriesInput struct {
	Tag string
}

// ListQueriesUseCase lists the registered queries, so an agent finds the one that answers
// its question without reading the registry.
type ListQueriesUseCase struct {
	registry interfaces.QueryRegistryRepository
}

// NewListQueriesUseCase creates the use case.
func NewListQueriesUseCase(registry interfaces.QueryRegistryRepository) *ListQueriesUseCase {
	return &ListQueriesUseCase{registry: registry}
}

// Execute returns the registered queries that carry the tag, in registry order.
func (u *ListQueriesUseCase) Execute(ctx context.Context, input ListQueriesInput) ([]entities.QueryDefinition, error) {
	registry, err := u.load(ctx)
	if err != nil {
		return nil, err
	}
	return u.filter(registry, input), nil
}

func (u *ListQueriesUseCase) load(ctx context.Context) (entities.QueryRegistry, error) {
	return u.registry.Load(ctx)
}

func (*ListQueriesUseCase) filter(registry entities.QueryRegistry, input ListQueriesInput) []entities.QueryDefinition {
	return registry.Tagged(input.Tag)
}
