package services

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	EntityDelivery = "delivery"
	ActorRuntime   = "runtime"
	ActorAgent     = "agent"
	ActorUser      = "user"
)

// TransitionRequest asks to move an entity to another state.
type TransitionRequest struct {
	Entity     string
	ID         string
	Target     string
	Transition string
	Scope      entities.ScopeContext
	ExtraGates []string
	Actor      string
	Payload    map[string]string
}

// TransitionOutcome is what an attempt to move an entity produced.
type TransitionOutcome struct {
	Entity     string
	ID         string
	From       string
	To         string
	Transition entities.Transition
	Gates      []entities.GateResult
	Hooks      []entities.HookRun
	Moved      bool
}

// Failures returns the failed checks of the gates that refused the transition.
func (o TransitionOutcome) Failures() []entities.GateResult {
	failed := []entities.GateResult{}
	for _, gate := range o.Gates {
		if !gate.Passed() {
			failed = append(failed, gate)
		}
	}
	return failed
}

// transitionPlan is a transition located in a state machine.
type transitionPlan struct {
	stored     string
	current    string
	storeScope string
	transition entities.Transition
}

// TransitionService moves entities through their state machines. A transition happens only
// when its gates pass; its events are emitted after the move.
type TransitionService struct {
	protocol interfaces.ProtocolRepository
	project  interfaces.ProjectRepository
	store    interfaces.StateStore
	gates    *GateService
	hooks    *HookService
	clock    interfaces.Clock
}

// NewTransitionService creates the service.
func NewTransitionService(protocol interfaces.ProtocolRepository, project interfaces.ProjectRepository, store interfaces.StateStore, gates *GateService, hooks *HookService, clock interfaces.Clock) *TransitionService {
	return &TransitionService{protocol: protocol, project: project, store: store, gates: gates, hooks: hooks, clock: clock}
}

// Move performs a transition when it exists and its gates pass.
func (s *TransitionService) Move(ctx context.Context, request TransitionRequest) (TransitionOutcome, error) {
	plan, err := s.locate(ctx, request)
	if err != nil {
		return TransitionOutcome{}, err
	}
	outcome := TransitionOutcome{Entity: request.Entity, ID: request.ID, From: plan.current, To: plan.transition.To, Transition: plan.transition}
	results, passed, err := s.gates.EvaluateAll(ctx, uniqueTexts(request.ExtraGates, plan.transition.Gates), request.Scope)
	if err != nil {
		return TransitionOutcome{}, err
	}
	outcome.Gates = results
	if !passed {
		return outcome, nil
	}
	if err := s.commit(ctx, request, plan); err != nil {
		return TransitionOutcome{}, err
	}
	outcome.Moved = true
	if err := s.Project(ctx, request.Entity, request.Scope); err != nil {
		return TransitionOutcome{}, err
	}
	runs, err := s.emit(ctx, plan.transition.Events, request)
	outcome.Hooks = runs
	return outcome, err
}

// Current returns the state of an entity; an entity never moved is in the initial state.
func (s *TransitionService) Current(ctx context.Context, entity string, scope entities.ScopeContext, id string) (string, error) {
	machine, err := s.protocol.StateMachine(ctx, entity)
	if err != nil {
		return "", err
	}
	state, found, err := s.store.State(ctx, entity, storeScope(entity, scope), id)
	if err != nil {
		return "", err
	}
	if !found {
		return machine.Initial(), nil
	}
	return state, nil
}

// Project writes the state the store holds into the documents of the project.
func (s *TransitionService) Project(ctx context.Context, entity string, scope entities.ScopeContext) error {
	projections := map[string]func(context.Context, entities.ScopeContext) error{
		EntityDemand:   s.projectDemand,
		EntityDelivery: s.projectDemand,
		EntityTask:     s.projectTask,
	}
	projection, projected := projections[entity]
	if !projected {
		return nil
	}
	return projection(ctx, scope)
}

func (s *TransitionService) locate(ctx context.Context, request TransitionRequest) (transitionPlan, error) {
	machine, err := s.protocol.StateMachine(ctx, request.Entity)
	if err != nil {
		return transitionPlan{}, err
	}
	if err := s.declared(ctx, request); err != nil {
		return transitionPlan{}, err
	}
	plan := transitionPlan{storeScope: storeScope(request.Entity, request.Scope), current: machine.Initial()}
	stored, found, err := s.store.State(ctx, request.Entity, plan.storeScope, request.ID)
	if err != nil {
		return transitionPlan{}, err
	}
	if found {
		plan.stored, plan.current = stored, stored
	}
	transition, exists := machine.Find(plan.current, request.Target)
	if request.Transition != "" {
		transition, exists = machine.ByID(request.Transition, plan.current)
	}
	if !exists {
		return transitionPlan{}, domainerrors.New(domainerrors.TransitionNotAllowed, request.Entity+" "+request.ID+" cannot go from "+plan.current+" to "+request.Target+request.Transition)
	}
	if transition.Authority == ActorUser && request.Actor != ActorUser {
		return transitionPlan{}, domainerrors.New(domainerrors.AuthorityRequired, "the transition "+transition.ID+" belongs to the user")
	}
	plan.transition = transition
	return plan, nil
}

// declared refuses a task the graph of its demand does not hold: the state store never keeps
// a state for something nobody planned.
func (s *TransitionService) declared(ctx context.Context, request TransitionRequest) error {
	if request.Entity != EntityTask {
		return nil
	}
	graph, found, err := s.project.TaskGraph(ctx, request.Scope.DemandID)
	if err != nil {
		return err
	}
	if _, exists := graph.Task(request.ID); !found || !exists {
		return domainerrors.New(domainerrors.TaskNotFound, request.ID)
	}
	return nil
}

func (s *TransitionService) commit(ctx context.Context, request TransitionRequest, plan transitionPlan) error {
	return s.store.Transition(ctx, entities.StateChange{Entity: request.Entity, Scope: plan.storeScope, ID: request.ID, From: plan.stored, To: plan.transition.To, Transition: plan.transition.ID, Actor: request.Actor, At: s.clock.Now().Format(TimeFormat)})
}

func (s *TransitionService) emit(ctx context.Context, events []string, request TransitionRequest) ([]entities.HookRun, error) {
	runs := []entities.HookRun{}
	for _, event := range events {
		run, err := s.hooks.Emit(ctx, event, request.Scope, request.Payload)
		if err != nil {
			return runs, err
		}
		runs = append(runs, run)
	}
	return runs, nil
}

func (s *TransitionService) projectDemand(ctx context.Context, scope entities.ScopeContext) error {
	state, err := s.Current(ctx, EntityDemand, scope, scope.DemandID)
	if err != nil {
		return err
	}
	delivery, err := s.Current(ctx, EntityDelivery, scope, scope.DemandID)
	if err != nil {
		return err
	}
	return s.project.ProjectDemandState(ctx, scope.DemandID, state, delivery, s.clock.Now().Format(TimeFormat))
}

func (s *TransitionService) projectTask(ctx context.Context, scope entities.ScopeContext) error {
	state, err := s.Current(ctx, EntityTask, scope, scope.TaskID)
	if err != nil {
		return err
	}
	return s.project.ProjectTaskStatus(ctx, scope.DemandID, scope.TaskID, state)
}

// storeScope is the namespace of an entity in the state store: tasks live inside their demand.
func storeScope(entity string, scope entities.ScopeContext) string {
	scopes := map[string]string{EntityTask: scope.DemandID}
	return scopes[entity]
}

func uniqueTexts(groups ...[]string) []string {
	seen := map[string]bool{}
	unique := []string{}
	for _, group := range groups {
		for _, value := range group {
			if seen[value] {
				continue
			}
			seen[value] = true
			unique = append(unique, value)
		}
	}
	return unique
}
