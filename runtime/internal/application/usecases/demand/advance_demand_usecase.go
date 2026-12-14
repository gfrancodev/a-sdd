package demand

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

const (
	demandDelivery           = "delivery"
	demandSpecificationState = "specification"
	workflowFastPath         = "fast-path"
	deliveryImplemented      = "implemented"
	deliveryVerified         = "verified"
)

// AdvanceDemandInput selects the demand to advance.
type AdvanceDemandInput struct {
	Demand string
}

// AdvanceDemandUseCase moves a demand to the next phase of its workflow when the gates of
// the phase and of the transition pass.
type AdvanceDemandUseCase struct {
	flow         *services.DemandFlowService
	transitions  *services.TransitionService
	verification *services.VerificationService
	readiness    *services.ReadinessService
}

// NewAdvanceDemandUseCase creates the use case.
func NewAdvanceDemandUseCase(flow *services.DemandFlowService, transitions *services.TransitionService, verification *services.VerificationService, readiness *services.ReadinessService) *AdvanceDemandUseCase {
	return &AdvanceDemandUseCase{flow: flow, transitions: transitions, verification: verification, readiness: readiness}
}

// Execute advances the demand one phase.
func (u *AdvanceDemandUseCase) Execute(ctx context.Context, input AdvanceDemandInput) (services.TransitionOutcome, error) {
	position, err := u.locate(ctx, input)
	if err != nil {
		return services.TransitionOutcome{}, err
	}
	if err := u.prepare(ctx, position); err != nil {
		return services.TransitionOutcome{}, err
	}
	outcome, err := u.move(ctx, position)
	if err != nil {
		return services.TransitionOutcome{}, err
	}
	return outcome, u.settle(ctx, position, outcome)
}

func (u *AdvanceDemandUseCase) locate(ctx context.Context, input AdvanceDemandInput) (services.DemandPosition, error) {
	id, err := u.flow.Active(ctx, input.Demand)
	if err != nil {
		return services.DemandPosition{}, err
	}
	position, err := u.flow.Position(ctx, id)
	if err != nil {
		return services.DemandPosition{}, err
	}
	if position.Demand.Classification.Workflow == "" {
		return services.DemandPosition{}, domainerrors.New(domainerrors.DemandStateInvalid, "the demand is not classified; run asdd demand classify")
	}
	if position.Target == "" {
		return services.DemandPosition{}, domainerrors.New(domainerrors.TransitionNotAllowed, "the demand is in "+position.State+" and has no next phase")
	}
	return position, nil
}

// prepare writes what the runtime owes before the gates of the next state are read.
func (u *AdvanceDemandUseCase) prepare(ctx context.Context, position services.DemandPosition) error {
	preparations := map[string]func(context.Context, services.DemandPosition) error{
		services.DemandExecution: u.prepareExecution,
		demandDelivery:           u.prepareDelivery,
	}
	preparation, needed := preparations[position.Target]
	if !needed {
		return nil
	}
	return preparation(ctx, position)
}

func (u *AdvanceDemandUseCase) move(ctx context.Context, position services.DemandPosition) (services.TransitionOutcome, error) {
	return u.transitions.Move(ctx, services.TransitionRequest{Entity: services.EntityDemand, ID: position.Demand.ID, Target: position.Target, Scope: position.Scope(), ExtraGates: position.Gates, Actor: services.ActorAgent})
}

// settle does what entering the new state requires: the baseline when the specification
// starts, the delivery state when the demand is verified.
func (u *AdvanceDemandUseCase) settle(ctx context.Context, position services.DemandPosition, outcome services.TransitionOutcome) error {
	if outcome.Moved && outcome.To == demandSpecificationState {
		return u.readiness.EnsureBaseline(ctx, position.Demand.ID)
	}
	if !outcome.Moved || outcome.To != demandDelivery {
		return nil
	}
	for _, target := range []string{deliveryImplemented, deliveryVerified} {
		moved, err := u.transitions.Move(ctx, services.TransitionRequest{Entity: services.EntityDelivery, ID: position.Demand.ID, Target: target, Scope: position.Scope(), Actor: services.ActorRuntime})
		if err != nil || !moved.Moved {
			return err
		}
	}
	return nil
}

// prepareExecution makes sure the baseline exists and, in the fast path, the single task.
func (u *AdvanceDemandUseCase) prepareExecution(ctx context.Context, position services.DemandPosition) error {
	if err := u.readiness.EnsureBaseline(ctx, position.Demand.ID); err != nil {
		return err
	}
	if position.Demand.Classification.Workflow != workflowFastPath {
		return nil
	}
	return u.readiness.EnsureSingleTask(ctx, position.Demand)
}

// prepareDelivery refreshes the verification record and the traceability the gates read.
func (u *AdvanceDemandUseCase) prepareDelivery(ctx context.Context, position services.DemandPosition) error {
	_, err := u.verification.Refresh(ctx, position.Scope())
	return err
}
