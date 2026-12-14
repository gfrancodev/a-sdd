package control

import (
	"context"
	"sort"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// ListGatesUseCase lists the gates the protocol declares.
type ListGatesUseCase struct {
	protocol interfaces.ProtocolRepository
}

// NewListGatesUseCase creates the use case.
func NewListGatesUseCase(protocol interfaces.ProtocolRepository) *ListGatesUseCase {
	return &ListGatesUseCase{protocol: protocol}
}

// Execute lists the gates.
func (u *ListGatesUseCase) Execute(ctx context.Context) ([]entities.Gate, error) {
	declared, err := u.protocol.Gates(ctx)
	if err != nil {
		return nil, err
	}
	gates := []entities.Gate{}
	for _, gate := range declared {
		gates = append(gates, gate)
	}
	sort.Slice(gates, func(left int, right int) bool { return gates[left].ID < gates[right].ID })
	return gates, nil
}

// EvaluateGateInput names the gate to evaluate.
type EvaluateGateInput struct {
	Gate  string
	Scope ControlScope
}

// EvaluateGateUseCase evaluates one gate without moving anything.
type EvaluateGateUseCase struct {
	gates  *services.GateService
	scopes *ScopeResolver
}

// NewEvaluateGateUseCase creates the use case.
func NewEvaluateGateUseCase(gates *services.GateService, scopes *ScopeResolver) *EvaluateGateUseCase {
	return &EvaluateGateUseCase{gates: gates, scopes: scopes}
}

// Execute evaluates the gate.
func (u *EvaluateGateUseCase) Execute(ctx context.Context, input EvaluateGateInput) (entities.GateResult, error) {
	scope, err := u.scopes.Resolve(ctx, input.Scope)
	if err != nil {
		return entities.GateResult{}, err
	}
	return u.gates.Evaluate(ctx, input.Gate, scope)
}
