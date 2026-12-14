package demand

import (
	"context"
	"fmt"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/factories"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	objectiveAchieved    = "achieved"
	objectiveNotAchieved = "not-achieved"
	gapIdentifierFormat  = "GAP-%03d"
	gapSeverity          = "medium"
)

// closureGates are the gates whose final status the closing record states.
var closureGates = []string{"all-required-tasks-verified", "all-original-objectives-validated", "security.clean", "demand.delivery-satisfied"}

// WriteClosureInput is the summary and the gaps the agent states when closing a demand.
type WriteClosureInput struct {
	Demand  string
	Summary string
	Gaps    []string
}

// WriteClosureUseCase writes the closing record of a demand: what was achieved, the final
// status of the gates and what stays open.
type WriteClosureUseCase struct {
	project   interfaces.ProjectRepository
	flow      *services.DemandFlowService
	gates     *services.GateService
	revisions interfaces.RevisionProvider
	clock     interfaces.Clock
	factory   factories.DemandFactory
}

// NewWriteClosureUseCase creates the use case.
func NewWriteClosureUseCase(project interfaces.ProjectRepository, flow *services.DemandFlowService, gates *services.GateService, revisions interfaces.RevisionProvider, clock interfaces.Clock) *WriteClosureUseCase {
	return &WriteClosureUseCase{project: project, flow: flow, gates: gates, revisions: revisions, clock: clock}
}

// Execute writes the closing record.
func (u *WriteClosureUseCase) Execute(ctx context.Context, input WriteClosureInput) (entities.Closure, error) {
	position, err := u.locate(ctx, input)
	if err != nil {
		return entities.Closure{}, err
	}
	gates, validated, err := u.evaluateGates(ctx, position)
	if err != nil {
		return entities.Closure{}, err
	}
	objectives, err := u.readObjectives(ctx, position, validated)
	if err != nil {
		return entities.Closure{}, err
	}
	closure, err := u.build(ctx, position, input, gates, objectives)
	if err != nil {
		return entities.Closure{}, err
	}
	return closure, u.project.SaveClosure(ctx, closure)
}

func (u *WriteClosureUseCase) locate(ctx context.Context, input WriteClosureInput) (services.DemandPosition, error) {
	if strings.TrimSpace(input.Summary) == "" {
		return services.DemandPosition{}, domainerrors.New(domainerrors.ArgumentInvalid, "the closing record needs a summary")
	}
	id, err := u.flow.Active(ctx, input.Demand)
	if err != nil {
		return services.DemandPosition{}, err
	}
	return u.flow.Position(ctx, id)
}

func (u *WriteClosureUseCase) evaluateGates(ctx context.Context, position services.DemandPosition) ([]entities.ClosureGate, bool, error) {
	results, _, err := u.gates.EvaluateAll(ctx, closureGates, position.Scope())
	if err != nil {
		return nil, false, err
	}
	gates := []entities.ClosureGate{}
	validated := true
	for _, result := range results {
		gates = append(gates, entities.ClosureGate{Ref: result.Gate.ID, Status: result.Status})
		validated = validated && result.Status == entities.OutcomePassed
	}
	return gates, validated, nil
}

func (u *WriteClosureUseCase) readObjectives(ctx context.Context, position services.DemandPosition, validated bool) ([]entities.ClosureObjective, error) {
	status := map[bool]string{true: objectiveAchieved, false: objectiveNotAchieved}[validated]
	outline, specified, err := u.project.Specification(ctx, position.Demand.ID)
	if err != nil {
		return nil, err
	}
	if !specified {
		return []entities.ClosureObjective{{Ref: u.factory.ObjectiveIdentifier(), Status: status, Text: position.Demand.Objective}}, nil
	}
	objectives := []entities.ClosureObjective{}
	for _, objective := range outline.Objectives {
		objectives = append(objectives, entities.ClosureObjective{Ref: objective, Status: status})
	}
	return objectives, nil
}

func (u *WriteClosureUseCase) build(ctx context.Context, position services.DemandPosition, input WriteClosureInput, gates []entities.ClosureGate, objectives []entities.ClosureObjective) (entities.Closure, error) {
	revision, err := u.revisions.Current(ctx)
	if err != nil {
		return entities.Closure{}, err
	}
	closure := entities.Closure{Demand: position.Demand.ID, Delivery: position.Delivery, Revision: revision.Tree, ClosedAt: u.clock.Now().Format(services.TimeFormat), Summary: strings.TrimSpace(input.Summary), Objectives: objectives, Gates: gates}
	for index, gap := range input.Gaps {
		closure.Gaps = append(closure.Gaps, entities.ClosureGap{ID: fmt.Sprintf(gapIdentifierFormat, index+1), Severity: gapSeverity, Text: strings.TrimSpace(gap)})
	}
	return closure, nil
}
