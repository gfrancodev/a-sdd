package query

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	parameterDemand = "demand"
	parameterTask   = "task"
)

// RunQueryInput names a registered query, the values of its parameters, the demand and the
// task its collection is read for, and how many items the caller wants at most.
type RunQueryInput struct {
	ID         string
	Parameters map[string]string
	Demand     string
	Task       string
	Limit      int
}

// RunQueryUseCase runs one registered query.
type RunQueryUseCase struct {
	registry interfaces.QueryRegistryRepository
	runner   interfaces.QueryRunner
	limits   policies.QueryLimits
}

// NewRunQueryUseCase creates the use case.
func NewRunQueryUseCase(registry interfaces.QueryRegistryRepository, runner interfaces.QueryRunner, limits policies.QueryLimits) *RunQueryUseCase {
	return &RunQueryUseCase{registry: registry, runner: runner, limits: limits}
}

// Execute finds the query, binds its parameters and returns the bounded result.
func (u *RunQueryUseCase) Execute(ctx context.Context, input RunQueryInput) (entities.QueryResult, error) {
	definition, err := u.find(ctx, input)
	if err != nil {
		return entities.QueryResult{}, err
	}
	variables, err := u.bind(definition, input)
	if err != nil {
		return entities.QueryResult{}, err
	}
	return u.run(ctx, definition, variables, input)
}

func (u *RunQueryUseCase) find(ctx context.Context, input RunQueryInput) (entities.QueryDefinition, error) {
	registry, err := u.registry.Load(ctx)
	if err != nil {
		return entities.QueryDefinition{}, err
	}
	definition, found := registry.Find(input.ID)
	if !found {
		return entities.QueryDefinition{}, domainerrors.New(domainerrors.QueryUnknown, input.ID+": list the registered queries with asdd query list")
	}
	return definition, nil
}

// bind validates the supplied values. A parameter named demand or task that was not given
// takes the value of the scope flag of the same name.
func (u *RunQueryUseCase) bind(definition entities.QueryDefinition, input RunQueryInput) (map[string]string, error) {
	supplied := map[string]string{}
	scoped := map[string]string{parameterDemand: input.Demand, parameterTask: input.Task}
	for _, parameter := range definition.Parameters {
		if scoped[parameter.Name] != "" {
			supplied[parameter.Name] = scoped[parameter.Name]
		}
	}
	for name, value := range input.Parameters {
		supplied[name] = value
	}
	return policies.QueryParameterBinder{}.Bind(definition.Parameters, supplied, u.limits)
}

func (u *RunQueryUseCase) run(ctx context.Context, definition entities.QueryDefinition, variables map[string]string, input RunQueryInput) (entities.QueryResult, error) {
	return u.runner.Run(ctx, entities.QueryRequest{
		Query:      definition.ID,
		Collection: definition.Collection,
		Scope:      entities.QueryScope{Demand: input.Demand, Task: input.Task},
		Expression: definition.Expression,
		Variables:  variables,
		Bindings:   definition.Bindings,
		Declared:   definition.Limit,
		Requested:  input.Limit,
	})
}
