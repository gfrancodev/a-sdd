package decision

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// Locator finds the decision register a command works on.
type Locator struct {
	project   interfaces.ProjectRepository
	flow      *services.DemandFlowService
	registers interfaces.DecisionRegisterRepository
}

// NewLocator creates the locator.
func NewLocator(project interfaces.ProjectRepository, flow *services.DemandFlowService, registers interfaces.DecisionRegisterRepository) *Locator {
	return &Locator{project: project, flow: flow, registers: registers}
}

// Register returns the register of the demand a command names, or of the active one.
func (l *Locator) Register(ctx context.Context, named string) (entities.DecisionRegister, error) {
	demand, err := l.flow.Active(ctx, named)
	if err != nil {
		return entities.DecisionRegister{}, err
	}
	if _, err := l.project.Demand(ctx, demand); err != nil {
		return entities.DecisionRegister{}, err
	}
	return l.registers.Load(ctx, entities.DecisionRegisterScope{Kind: entities.DecisionRegisterDemand, Demand: demand})
}

// Decision returns one decision of a register.
func (l *Locator) Decision(register entities.DecisionRegister, id string) (entities.Decision, error) {
	decision, found := register.Find(id)
	if !found {
		return entities.Decision{}, domainerrors.New(domainerrors.DecisionNotFound, id+" in "+l.registers.Location(register.Scope))
	}
	return decision, nil
}
