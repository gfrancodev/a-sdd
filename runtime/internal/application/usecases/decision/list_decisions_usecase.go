package decision

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// ListDecisionsInput selects the decisions to list.
type ListDecisionsInput struct {
	Demand string
	Open   bool
}

// DecisionListing is the decisions of a demand and how many of the critical ones are open.
type DecisionListing struct {
	Demand       string
	Location     string
	Decisions    []entities.Decision
	Total        int
	OpenCritical int
}

// ListDecisionsUseCase reads the decision register of a demand.
type ListDecisionsUseCase struct {
	locator   *Locator
	registers interfaces.DecisionRegisterRepository
}

// NewListDecisionsUseCase creates the use case.
func NewListDecisionsUseCase(locator *Locator, registers interfaces.DecisionRegisterRepository) *ListDecisionsUseCase {
	return &ListDecisionsUseCase{locator: locator, registers: registers}
}

// Execute lists the decisions.
func (u *ListDecisionsUseCase) Execute(ctx context.Context, input ListDecisionsInput) (DecisionListing, error) {
	register, err := u.locate(ctx, input)
	if err != nil {
		return DecisionListing{}, err
	}
	return u.filter(register, input), nil
}

func (u *ListDecisionsUseCase) locate(ctx context.Context, input ListDecisionsInput) (entities.DecisionRegister, error) {
	return u.locator.Register(ctx, input.Demand)
}

func (u *ListDecisionsUseCase) filter(register entities.DecisionRegister, input ListDecisionsInput) DecisionListing {
	listing := DecisionListing{
		Demand: register.Scope.Demand, Location: u.registers.Location(register.Scope), Decisions: []entities.Decision{},
		Total: len(register.Decisions), OpenCritical: len(register.OpenCritical()),
	}
	for _, decision := range register.Decisions {
		if !input.Open || decision.Open() {
			listing.Decisions = append(listing.Decisions, decision)
		}
	}
	return listing
}
