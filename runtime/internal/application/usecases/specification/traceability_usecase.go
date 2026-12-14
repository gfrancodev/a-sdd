package specification

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	noteNoMaster = "the demand has no master specification, so it has no traceability matrix"
	noteNotBuilt = "the traceability matrix was not built yet: run asdd trace build"
)

// BuildTraceabilityInput selects the demand whose matrix is built.
type BuildTraceabilityInput struct {
	Demand string
}

// BuildTraceabilityUseCase refreshes the verification record of a demand from the evidence
// on the current revision and writes its traceability matrix.
type BuildTraceabilityUseCase struct {
	flow           *services.DemandFlowService
	verification   *services.VerificationService
	specifications interfaces.SpecificationRepository
	trace          policies.SpecificationTrace
}

// NewBuildTraceabilityUseCase creates the use case.
func NewBuildTraceabilityUseCase(flow *services.DemandFlowService, verification *services.VerificationService, specifications interfaces.SpecificationRepository) *BuildTraceabilityUseCase {
	return &BuildTraceabilityUseCase{flow: flow, verification: verification, specifications: specifications}
}

// Execute builds the matrix and returns it.
func (u *BuildTraceabilityUseCase) Execute(ctx context.Context, input BuildTraceabilityInput) (entities.TraceReport, error) {
	demand, err := u.flow.Active(ctx, input.Demand)
	if err != nil {
		return entities.TraceReport{}, err
	}
	if err := u.refresh(ctx, demand); err != nil {
		return entities.TraceReport{}, err
	}
	return u.read(ctx, demand)
}

func (u *BuildTraceabilityUseCase) refresh(ctx context.Context, demand string) error {
	_, err := u.verification.Refresh(ctx, entities.ScopeContext{DemandID: demand})
	return err
}

func (u *BuildTraceabilityUseCase) read(ctx context.Context, demand string) (entities.TraceReport, error) {
	traceability, built, err := u.specifications.Traceability(ctx, demand)
	if err != nil {
		return entities.TraceReport{}, err
	}
	if !built {
		return entities.TraceReport{Demand: demand, Rows: []entities.TraceRow{}, Note: noteNoMaster}, nil
	}
	return u.trace.Report(traceability), nil
}

// ShowTraceabilityInput selects the demand and whether only what lacks proof is shown.
type ShowTraceabilityInput struct {
	Demand       string
	OnlyUnproven bool
}

// ShowTraceabilityUseCase reads the traceability matrix of a demand: objective, requirement,
// task, criterion and evidence, with what has no proof. It changes nothing.
type ShowTraceabilityUseCase struct {
	flow           *services.DemandFlowService
	specifications interfaces.SpecificationRepository
	trace          policies.SpecificationTrace
}

// NewShowTraceabilityUseCase creates the use case.
func NewShowTraceabilityUseCase(flow *services.DemandFlowService, specifications interfaces.SpecificationRepository) *ShowTraceabilityUseCase {
	return &ShowTraceabilityUseCase{flow: flow, specifications: specifications}
}

// Execute returns the matrix as it was last built.
func (u *ShowTraceabilityUseCase) Execute(ctx context.Context, input ShowTraceabilityInput) (entities.TraceReport, error) {
	demand, err := u.flow.Active(ctx, input.Demand)
	if err != nil {
		return entities.TraceReport{}, err
	}
	report, err := u.read(ctx, demand)
	if err != nil {
		return entities.TraceReport{}, err
	}
	return u.filter(report, input), nil
}

func (u *ShowTraceabilityUseCase) read(ctx context.Context, demand string) (entities.TraceReport, error) {
	traceability, built, err := u.specifications.Traceability(ctx, demand)
	if err != nil {
		return entities.TraceReport{}, err
	}
	if !built {
		notes := map[bool]string{true: noteNotBuilt, false: noteNoMaster}
		return entities.TraceReport{Demand: demand, Rows: []entities.TraceRow{}, Note: notes[u.specifications.MasterExists(ctx, demand)]}, nil
	}
	return u.trace.Report(traceability), nil
}

func (u *ShowTraceabilityUseCase) filter(report entities.TraceReport, input ShowTraceabilityInput) entities.TraceReport {
	if !input.OnlyUnproven {
		return report
	}
	return u.trace.Unproven(report)
}
