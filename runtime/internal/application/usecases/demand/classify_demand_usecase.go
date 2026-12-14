package demand

import (
	"context"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	demandClassified  = "classified"
	workflowUndecided = "undecided"
)

var (
	complexities = map[string]bool{"XS": true, "S": true, "M": true, "L": true, "XL": true}
	riskLevels   = map[string]bool{"low": true, "medium": true, "high": true, "critical": true}
)

// ClassifyDemandInput is the classification an agent judged.
type ClassifyDemandInput struct {
	Demand     string
	Type       string
	Complexity string
	Risk       string
	Fields     map[string]string
	Rationale  string
}

// ClassifyDemandUseCase records the classification of a demand and selects its workflow.
// The agent judges type, complexity and risk; the runtime picks the workflow.
type ClassifyDemandUseCase struct {
	protocol    interfaces.ProtocolRepository
	project     interfaces.ProjectRepository
	flow        *services.DemandFlowService
	facts       *services.FactService
	transitions *services.TransitionService
	readiness   *services.ReadinessService
	clock       interfaces.Clock
	navigator   policies.WorkflowNavigator
}

// NewClassifyDemandUseCase creates the use case.
func NewClassifyDemandUseCase(protocol interfaces.ProtocolRepository, project interfaces.ProjectRepository, flow *services.DemandFlowService, facts *services.FactService, transitions *services.TransitionService, readiness *services.ReadinessService, clock interfaces.Clock) *ClassifyDemandUseCase {
	return &ClassifyDemandUseCase{protocol: protocol, project: project, flow: flow, facts: facts, transitions: transitions, readiness: readiness, clock: clock}
}

// Execute classifies the demand.
func (u *ClassifyDemandUseCase) Execute(ctx context.Context, input ClassifyDemandInput) (services.TransitionOutcome, error) {
	demand, err := u.readDemand(ctx, input)
	if err != nil {
		return services.TransitionOutcome{}, err
	}
	provisional, err := u.saveClassification(ctx, demand, input, workflowUndecided)
	if err != nil {
		return services.TransitionOutcome{}, err
	}
	workflow, err := u.selectWorkflow(ctx, provisional)
	if err != nil {
		return services.TransitionOutcome{}, err
	}
	classified, err := u.saveClassification(ctx, provisional, input, workflow)
	if err != nil {
		return services.TransitionOutcome{}, err
	}
	outcome, err := u.move(ctx, classified)
	if err != nil {
		return services.TransitionOutcome{}, err
	}
	return outcome, u.prepareFastPath(ctx, classified, outcome)
}

// prepareFastPath gives a demand that skips planning its baseline and its single task.
func (u *ClassifyDemandUseCase) prepareFastPath(ctx context.Context, demand entities.Demand, outcome services.TransitionOutcome) error {
	if !outcome.Moved || demand.Classification.Workflow != workflowFastPath {
		return nil
	}
	if err := u.readiness.EnsureBaseline(ctx, demand.ID); err != nil {
		return err
	}
	return u.readiness.EnsureSingleTask(ctx, demand)
}

func (u *ClassifyDemandUseCase) readDemand(ctx context.Context, input ClassifyDemandInput) (entities.Demand, error) {
	if !complexities[input.Complexity] || !riskLevels[input.Risk] || strings.TrimSpace(input.Type) == "" {
		return entities.Demand{}, domainerrors.New(domainerrors.ClassificationInvalid, "type is required, complexity is one of XS S M L XL and risk is one of low medium high critical")
	}
	id, err := u.flow.Active(ctx, input.Demand)
	if err != nil {
		return entities.Demand{}, err
	}
	position, err := u.flow.Position(ctx, id)
	if err != nil {
		return entities.Demand{}, err
	}
	if position.State != services.DemandCreated && position.State != demandClassified {
		return entities.Demand{}, domainerrors.New(domainerrors.DemandStateInvalid, "the demand is in "+position.State+"; a scope change goes through change control")
	}
	position.Demand.State = position.State
	return position.Demand, nil
}

func (u *ClassifyDemandUseCase) saveClassification(ctx context.Context, demand entities.Demand, input ClassifyDemandInput, workflow string) (entities.Demand, error) {
	demand.Classification = entities.Classification{Type: input.Type, Complexity: input.Complexity, Risk: input.Risk, Workflow: workflow, Fields: input.Fields, Rationale: strings.TrimSpace(input.Rationale)}
	demand.UpdatedAt = u.clock.Now().Format(services.TimeFormat)
	return demand, u.project.SaveDemand(ctx, demand)
}

func (u *ClassifyDemandUseCase) selectWorkflow(ctx context.Context, demand entities.Demand) (string, error) {
	selection, err := u.protocol.WorkflowSelection(ctx)
	if err != nil {
		return "", err
	}
	evaluator, err := u.facts.Evaluator(ctx)
	if err != nil {
		return "", err
	}
	facts, err := u.facts.Facts(ctx, entities.ScopeContext{DemandID: demand.ID})
	if err != nil {
		return "", err
	}
	return u.navigator.SelectWorkflow(selection, func(condition string) bool { return evaluator.Holds(condition, facts) }), nil
}

func (u *ClassifyDemandUseCase) move(ctx context.Context, demand entities.Demand) (services.TransitionOutcome, error) {
	scope := entities.ScopeContext{DemandID: demand.ID}
	if demand.State == demandClassified {
		return services.TransitionOutcome{Entity: services.EntityDemand, ID: demand.ID, From: demandClassified, To: demandClassified, Moved: true}, u.transitions.Project(ctx, services.EntityDemand, scope)
	}
	return u.transitions.Move(ctx, services.TransitionRequest{Entity: services.EntityDemand, ID: demand.ID, Target: demandClassified, Scope: scope, Actor: services.ActorAgent})
}
