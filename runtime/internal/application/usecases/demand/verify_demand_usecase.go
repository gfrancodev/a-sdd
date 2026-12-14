package demand

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

const (
	demandVerification = "verification"
	eventDemandVerify  = "demand.verify"
)

// VerifyDemandInput selects the demand to verify.
type VerifyDemandInput struct {
	Demand string
}

// DemandVerification is the result of verifying a demand as a whole.
type DemandVerification struct {
	Demand string
	Hooks  entities.HookRun
	Record entities.VerificationRecord
	Gates  []entities.GateResult
	Passed bool
}

// VerifyDemandUseCase runs the controls of the whole demand on the current revision and
// writes the verification record and the traceability matrix.
type VerifyDemandUseCase struct {
	flow         *services.DemandFlowService
	hooks        *services.HookService
	verification *services.VerificationService
	gates        *services.GateService
}

// NewVerifyDemandUseCase creates the use case.
func NewVerifyDemandUseCase(flow *services.DemandFlowService, hooks *services.HookService, verification *services.VerificationService, gates *services.GateService) *VerifyDemandUseCase {
	return &VerifyDemandUseCase{flow: flow, hooks: hooks, verification: verification, gates: gates}
}

// Execute verifies the demand.
func (u *VerifyDemandUseCase) Execute(ctx context.Context, input VerifyDemandInput) (DemandVerification, error) {
	position, err := u.locate(ctx, input)
	if err != nil {
		return DemandVerification{}, err
	}
	run, err := u.runControls(ctx, position)
	if err != nil {
		return DemandVerification{}, err
	}
	record, err := u.record(ctx, position)
	if err != nil {
		return DemandVerification{}, err
	}
	return u.judge(ctx, position, run, record)
}

func (u *VerifyDemandUseCase) locate(ctx context.Context, input VerifyDemandInput) (services.DemandPosition, error) {
	id, err := u.flow.Active(ctx, input.Demand)
	if err != nil {
		return services.DemandPosition{}, err
	}
	position, err := u.flow.Position(ctx, id)
	if err != nil {
		return services.DemandPosition{}, err
	}
	if position.State != demandVerification {
		return services.DemandPosition{}, domainerrors.New(domainerrors.DemandStateInvalid, "the demand is in "+position.State+"; the whole demand is verified in the verification phase")
	}
	return position, nil
}

func (u *VerifyDemandUseCase) runControls(ctx context.Context, position services.DemandPosition) (entities.HookRun, error) {
	run, err := u.hooks.Emit(ctx, eventDemandVerify, position.Scope(), nil)
	if err != nil {
		return entities.HookRun{}, err
	}
	return run, u.verification.RunCriteria(ctx, position.Scope())
}

func (u *VerifyDemandUseCase) record(ctx context.Context, position services.DemandPosition) (entities.VerificationRecord, error) {
	return u.verification.Refresh(ctx, position.Scope())
}

func (u *VerifyDemandUseCase) judge(ctx context.Context, position services.DemandPosition, run entities.HookRun, record entities.VerificationRecord) (DemandVerification, error) {
	results, passed, err := u.gates.EvaluateAll(ctx, position.Gates, position.Scope())
	return DemandVerification{Demand: position.Demand.ID, Hooks: run, Record: record, Gates: results, Passed: passed}, err
}
