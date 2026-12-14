package services

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	DemandCreated   = "created"
	DemandExecution = "execution"
	DemandBlocked   = "blocked"
	DemandClosed    = "closed"
	DemandCancelled = "cancelled"
)

// DemandPosition is where a demand is in its workflow and what leaving the phase requires.
type DemandPosition struct {
	Demand   entities.Demand
	State    string
	Delivery string
	Workflow entities.Workflow
	Phase    entities.Phase
	InPhase  bool
	Target   string
	Gates    []string
}

// Scope returns the scope of the demand.
func (p DemandPosition) Scope() entities.ScopeContext {
	return entities.ScopeContext{DemandID: p.Demand.ID}
}

// Settings that remember why a demand was blocked and where it returns to.
const (
	SettingBlockedFrom   = "demand.blocked-from."
	SettingBlockedReason = "demand.blocked-reason."
	payloadBlockReason   = "reason"
)

// DemandFlowService locates demands in their workflows.
type DemandFlowService struct {
	protocol    interfaces.ProtocolRepository
	project     interfaces.ProjectRepository
	store       interfaces.StateStore
	transitions *TransitionService
	navigator   policies.WorkflowNavigator
}

// NewDemandFlowService creates the service.
func NewDemandFlowService(protocol interfaces.ProtocolRepository, project interfaces.ProjectRepository, store interfaces.StateStore, transitions *TransitionService) *DemandFlowService {
	return &DemandFlowService{protocol: protocol, project: project, store: store, transitions: transitions}
}

// Active returns the demand a command applies to: the one named, or the active one.
func (s *DemandFlowService) Active(ctx context.Context, named string) (string, error) {
	if !s.project.Initialized(ctx) {
		return "", domainerrors.New(domainerrors.ProjectNotInitialized, "run asdd init")
	}
	if named != "" {
		return named, nil
	}
	active, found, err := s.store.Setting(ctx, SettingActiveDemand)
	if err != nil {
		return "", err
	}
	if !found || active == "" {
		return "", domainerrors.New(domainerrors.DemandNotSelected, "create a demand or select one with asdd demand use")
	}
	return active, nil
}

// Position locates a demand in its workflow.
func (s *DemandFlowService) Position(ctx context.Context, id string) (DemandPosition, error) {
	demand, err := s.project.Demand(ctx, id)
	if err != nil {
		return DemandPosition{}, err
	}
	scope := entities.ScopeContext{DemandID: id}
	state, err := s.transitions.Current(ctx, EntityDemand, scope, id)
	if err != nil {
		return DemandPosition{}, err
	}
	delivery, err := s.transitions.Current(ctx, EntityDelivery, scope, id)
	if err != nil {
		return DemandPosition{}, err
	}
	position := DemandPosition{Demand: demand, State: state, Delivery: delivery}
	if demand.Classification.Workflow == "" {
		return position, nil
	}
	chain, err := s.chain(ctx, demand.Classification.Workflow)
	if err != nil {
		return DemandPosition{}, err
	}
	located := s.navigator.Locate(chain, state)
	position.Workflow, position.Phase, position.InPhase, position.Target = located.Workflow, located.Phase, located.InPhase, located.Target
	gates, err := s.exitGates(ctx, position)
	position.Gates = gates
	return position, err
}

// chain returns a workflow followed by its continuations.
func (s *DemandFlowService) chain(ctx context.Context, id string) ([]entities.Workflow, error) {
	chain := []entities.Workflow{}
	visited := map[string]bool{}
	for next := id; next != "" && !visited[next]; {
		workflow, err := s.protocol.Workflow(ctx, next)
		if err != nil {
			return nil, err
		}
		visited[next] = true
		chain = append(chain, workflow)
		next = workflow.ContinuesWith
	}
	return chain, nil
}

// exitGates returns the gates that leaving the phase requires: the gates of the phase that
// judge the demand, and the gates of the transition to the next state.
func (s *DemandFlowService) exitGates(ctx context.Context, position DemandPosition) ([]string, error) {
	if position.Target == "" {
		return []string{}, nil
	}
	gates, err := s.protocol.Gates(ctx)
	if err != nil {
		return nil, err
	}
	machine, err := s.protocol.StateMachine(ctx, EntityDemand)
	if err != nil {
		return nil, err
	}
	phaseGates := []string{}
	for _, id := range position.Phase.Gates {
		if gates[id].Scope != gateScopeTask {
			phaseGates = append(phaseGates, id)
		}
	}
	transition, _ := machine.Find(position.State, position.Target)
	return uniqueTexts(phaseGates, transition.Gates), nil
}

// Block parks a demand with the reason it cannot continue and remembers the state it returns to.
func (s *DemandFlowService) Block(ctx context.Context, position DemandPosition, reason string, actor string) (TransitionOutcome, error) {
	if position.State == DemandBlocked {
		// Blocking again would replace the state to return to with "blocked" and the demand could never resume.
		return TransitionOutcome{}, domainerrors.New(domainerrors.DemandStateInvalid, "the demand is already blocked")
	}
	if err := s.store.SetSetting(ctx, SettingBlockedFrom+position.Demand.ID, position.State); err != nil {
		return TransitionOutcome{}, err
	}
	if err := s.store.SetSetting(ctx, SettingBlockedReason+position.Demand.ID, reason); err != nil {
		return TransitionOutcome{}, err
	}
	return s.transitions.Move(ctx, TransitionRequest{Entity: EntityDemand, ID: position.Demand.ID, Target: DemandBlocked, Scope: position.Scope(), Actor: actor, Payload: map[string]string{payloadBlockReason: reason}})
}
