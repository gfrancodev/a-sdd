package demand

import (
	"context"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// BlockDemandInput states why a demand cannot continue.
type BlockDemandInput struct {
	Demand string
	Reason string
}

// BlockDemandUseCase parks a demand that cannot continue without a decision or a resource
// the agent does not have. The reason is recorded.
type BlockDemandUseCase struct {
	store       interfaces.StateStore
	flow        *services.DemandFlowService
	transitions *services.TransitionService
}

// NewBlockDemandUseCase creates the use case.
func NewBlockDemandUseCase(store interfaces.StateStore, flow *services.DemandFlowService, transitions *services.TransitionService) *BlockDemandUseCase {
	return &BlockDemandUseCase{store: store, flow: flow, transitions: transitions}
}

// Execute blocks the demand.
func (u *BlockDemandUseCase) Execute(ctx context.Context, input BlockDemandInput) (services.TransitionOutcome, error) {
	position, err := u.locate(ctx, input)
	if err != nil {
		return services.TransitionOutcome{}, err
	}
	return u.flow.Block(ctx, position, strings.TrimSpace(input.Reason), services.ActorAgent)
}

func (u *BlockDemandUseCase) locate(ctx context.Context, input BlockDemandInput) (services.DemandPosition, error) {
	if strings.TrimSpace(input.Reason) == "" {
		return services.DemandPosition{}, domainerrors.New(domainerrors.ArgumentInvalid, "a block needs a reason")
	}
	id, err := u.flow.Active(ctx, input.Demand)
	if err != nil {
		return services.DemandPosition{}, err
	}
	return u.flow.Position(ctx, id)
}

// ResumeDemandInput selects the demand to resume.
type ResumeDemandInput struct {
	Demand string
}

// ResumeDemandUseCase returns a blocked demand to the state it was blocked in.
type ResumeDemandUseCase struct {
	store       interfaces.StateStore
	flow        *services.DemandFlowService
	transitions *services.TransitionService
}

// NewResumeDemandUseCase creates the use case.
func NewResumeDemandUseCase(store interfaces.StateStore, flow *services.DemandFlowService, transitions *services.TransitionService) *ResumeDemandUseCase {
	return &ResumeDemandUseCase{store: store, flow: flow, transitions: transitions}
}

// Execute resumes the demand.
func (u *ResumeDemandUseCase) Execute(ctx context.Context, input ResumeDemandInput) (services.TransitionOutcome, error) {
	position, err := u.locate(ctx, input)
	if err != nil {
		return services.TransitionOutcome{}, err
	}
	target, err := u.recall(ctx, position)
	if err != nil {
		return services.TransitionOutcome{}, err
	}
	return u.transitions.Move(ctx, services.TransitionRequest{Entity: services.EntityDemand, ID: position.Demand.ID, Target: target, Scope: position.Scope(), Actor: services.ActorAgent})
}

func (u *ResumeDemandUseCase) locate(ctx context.Context, input ResumeDemandInput) (services.DemandPosition, error) {
	id, err := u.flow.Active(ctx, input.Demand)
	if err != nil {
		return services.DemandPosition{}, err
	}
	position, err := u.flow.Position(ctx, id)
	if err != nil {
		return services.DemandPosition{}, err
	}
	if position.State != services.DemandBlocked {
		return services.DemandPosition{}, domainerrors.New(domainerrors.DemandStateInvalid, "the demand is in "+position.State+", not blocked")
	}
	return position, nil
}

func (u *ResumeDemandUseCase) recall(ctx context.Context, position services.DemandPosition) (string, error) {
	target, found, err := u.store.Setting(ctx, services.SettingBlockedFrom+position.Demand.ID)
	if err != nil {
		return "", err
	}
	if !found || target == "" {
		return "", domainerrors.New(domainerrors.DemandStateInvalid, "the runtime does not know the state the demand was blocked in")
	}
	return target, nil
}
