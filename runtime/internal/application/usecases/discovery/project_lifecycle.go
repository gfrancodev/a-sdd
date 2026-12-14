package discovery

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	projectEntityID = "project"

	// StateUninitialized, StateDiscovering, StateConfiguring, StateReady and StateDrifted are
	// the states of the project state machine.
	StateUninitialized = "uninitialized"
	StateDiscovering   = "discovering"
	StateConfiguring   = "configuring"
	StateReady         = "ready"
	StateDrifted       = "drifted"

	transitionBeginDiscovery     = "begin-discovery"
	transitionBeginConfiguration = "begin-configuration"
	transitionBecomeReady        = "become-ready"
	transitionDetectDrift        = "detect-drift"
	transitionRediscover         = "rediscover"

	eventDiscovered    = "project.discovered"
	eventDriftDetected = "project.drift-detected"
)

// ProjectLifecycle moves the project through its state machine. Every move goes through
// the transition service, so the gates decide and the events of a transition are emitted.
type ProjectLifecycle struct {
	transitions *services.TransitionService
	hooks       *services.HookService
	governance  *services.GovernanceService
	project     interfaces.ProjectRepository
	records     interfaces.DiscoveryRecords
	clock       interfaces.Clock
}

// NewProjectLifecycle creates the collaborator.
func NewProjectLifecycle(transitions *services.TransitionService, hooks *services.HookService, governance *services.GovernanceService, project interfaces.ProjectRepository, records interfaces.DiscoveryRecords, clock interfaces.Clock) *ProjectLifecycle {
	return &ProjectLifecycle{transitions: transitions, hooks: hooks, governance: governance, project: project, records: records, clock: clock}
}

// State returns the state of the project in the state store.
func (l *ProjectLifecycle) State(ctx context.Context) (string, error) {
	return l.transitions.Current(ctx, services.EntityProject, entities.ScopeContext{}, projectEntityID)
}

// Open moves the project into discovering when the given openings name its state.
func (l *ProjectLifecycle) Open(ctx context.Context, openings map[string]string) ([]services.TransitionOutcome, error) {
	state, err := l.State(ctx)
	if err != nil {
		return nil, err
	}
	transition, opens := openings[state]
	if !opens {
		return []services.TransitionOutcome{}, nil
	}
	outcome, err := l.move(ctx, transition, map[string]string{})
	return []services.TransitionOutcome{outcome}, err
}

// Settle moves the project forward as far as its gates allow: from discovering to
// configuring, then, with the governance compiled, to ready.
func (l *ProjectLifecycle) Settle(ctx context.Context) ([]services.TransitionOutcome, error) {
	outcomes := []services.TransitionOutcome{}
	state, err := l.State(ctx)
	if err != nil {
		return nil, err
	}
	if state == StateDiscovering {
		outcome, err := l.move(ctx, transitionBeginConfiguration, map[string]string{})
		if err != nil {
			return outcomes, err
		}
		outcomes = append(outcomes, outcome)
		state = outcome.To
		if !outcome.Moved {
			return outcomes, nil
		}
	}
	if state != StateConfiguring {
		return outcomes, nil
	}
	if err := l.Compile(ctx); err != nil {
		return outcomes, err
	}
	outcome, err := l.move(ctx, transitionBecomeReady, map[string]string{})
	if err != nil {
		return outcomes, err
	}
	return append(outcomes, outcome), nil
}

// Compile compiles the layers into the effective governance and writes it.
func (l *ProjectLifecycle) Compile(ctx context.Context) error {
	l.governance.Invalidate()
	effective, err := l.governance.Effective(ctx, "")
	if err != nil {
		return err
	}
	return l.project.SaveEffectiveGovernance(ctx, effective, l.clock.Now().Format(services.TimeFormat))
}

// Announce emits the discovered event when no transition of this run already did.
func (l *ProjectLifecycle) Announce(ctx context.Context, outcomes []services.TransitionOutcome, payload map[string]string) (bool, error) {
	if l.emitted(outcomes, eventDiscovered) {
		return false, nil
	}
	_, err := l.hooks.Emit(ctx, eventDiscovered, entities.ScopeContext{}, payload)
	return err == nil, err
}

// Drift records that the project drifted: through the transition when the project is ready,
// and with the event alone in any other state.
func (l *ProjectLifecycle) Drift(ctx context.Context, payload map[string]string) ([]services.TransitionOutcome, error) {
	state, err := l.State(ctx)
	if err != nil {
		return nil, err
	}
	if state == StateReady {
		outcome, err := l.move(ctx, transitionDetectDrift, payload)
		return []services.TransitionOutcome{outcome}, err
	}
	_, err = l.hooks.Emit(ctx, eventDriftDetected, entities.ScopeContext{}, payload)
	return []services.TransitionOutcome{}, err
}

// Project writes the state the store holds into the record of the project and returns it.
func (l *ProjectLifecycle) Project(ctx context.Context) (string, error) {
	state, err := l.State(ctx)
	if err != nil {
		return "", err
	}
	return state, l.records.SaveProjectState(ctx, state)
}

func (l *ProjectLifecycle) move(ctx context.Context, transition string, payload map[string]string) (services.TransitionOutcome, error) {
	return l.transitions.Move(ctx, services.TransitionRequest{Entity: services.EntityProject, ID: projectEntityID, Transition: transition, Actor: services.ActorRuntime, Payload: payload})
}

func (l *ProjectLifecycle) emitted(outcomes []services.TransitionOutcome, event string) bool {
	for _, outcome := range outcomes {
		if outcome.Moved && contains(outcome.Transition.Events, event) {
			return true
		}
	}
	return false
}
