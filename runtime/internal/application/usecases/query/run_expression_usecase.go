package query

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// RunExpressionInput is an ad hoc query: an expression over one declared collection. Values
// in Parameters are bound to the variables of their names.
type RunExpressionInput struct {
	Collection string
	Expression string
	Parameters map[string]string
	Demand     string
	Task       string
	Limit      int
}

// RunExpressionUseCase runs an expression the caller wrote, under the same guard and the
// same bounds as a registered query.
type RunExpressionUseCase struct {
	runner interfaces.QueryRunner
	limits policies.QueryLimits
}

// NewRunExpressionUseCase creates the use case.
func NewRunExpressionUseCase(runner interfaces.QueryRunner, limits policies.QueryLimits) *RunExpressionUseCase {
	return &RunExpressionUseCase{runner: runner, limits: limits}
}

// Execute binds the values and returns the bounded result of the expression.
func (u *RunExpressionUseCase) Execute(ctx context.Context, input RunExpressionInput) (entities.QueryResult, error) {
	variables, err := u.bind(input)
	if err != nil {
		return entities.QueryResult{}, err
	}
	return u.run(ctx, variables, input)
}

func (u *RunExpressionUseCase) bind(input RunExpressionInput) (map[string]string, error) {
	return policies.QueryParameterBinder{}.BindFree(input.Parameters, u.limits)
}

func (u *RunExpressionUseCase) run(ctx context.Context, variables map[string]string, input RunExpressionInput) (entities.QueryResult, error) {
	return u.runner.Run(ctx, entities.QueryRequest{
		Collection: input.Collection,
		Scope:      entities.QueryScope{Demand: input.Demand, Task: input.Task},
		Expression: input.Expression,
		Variables:  variables,
		Requested:  input.Limit,
	})
}
