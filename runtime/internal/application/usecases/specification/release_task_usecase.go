package specification

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	releasePayloadReason = "reason"
	releaseReason        = "released by "
	releaseNothing       = "; there is no work in progress and no lease to give up"
	releaseForeign       = " holds the task until its lease expires; only that executor gives it up, or the owner of the project with --force --authority user"
)

// releaseRoutes lists, for every state in which a task is being worked on, the states it
// goes through to become startable again. The task state machine has no direct way back to
// ready, so a released task is parked and unparked.
var releaseRoutes = map[string][]string{
	policies.TaskSpecifying:     {policies.TaskBlocked, policies.TaskReady},
	policies.TaskSpecified:      {policies.TaskBlocked, policies.TaskReady},
	policies.TaskImplementing:   {policies.TaskBlocked, policies.TaskReady},
	policies.TaskVerifying:      {policies.TaskBlocked, policies.TaskReady},
	policies.TaskReworkRequired: {policies.TaskBlocked, policies.TaskReady},
}

// ReleaseTaskInput names the task to give up and who gives it up.
type ReleaseTaskInput struct {
	Demand    string
	Task      string
	Owner     string
	Force     bool
	Authority string
}

// TaskRelease is what giving up a task did.
type TaskRelease struct {
	Demand      string
	Task        entities.Task
	From        string
	State       string
	Owner       string
	Leased      bool
	Expired     bool
	Transitions []services.TransitionOutcome
}

// Refused reports whether a gate stopped the task before it became startable.
func (r TaskRelease) Refused() bool {
	return len(r.Transitions) > 0 && !r.Transitions[len(r.Transitions)-1].Moved
}

// ReleaseTaskUseCase gives up the lease of a task so that another executor can take it.
// A task that was being worked on returns to ready through the task state machine.
type ReleaseTaskUseCase struct {
	flow        *services.DemandFlowService
	tasks       *services.TaskStateService
	store       interfaces.StateStore
	transitions *services.TransitionService
	clock       interfaces.Clock
}

// NewReleaseTaskUseCase creates the use case.
func NewReleaseTaskUseCase(flow *services.DemandFlowService, tasks *services.TaskStateService, store interfaces.StateStore, transitions *services.TransitionService, clock interfaces.Clock) *ReleaseTaskUseCase {
	return &ReleaseTaskUseCase{flow: flow, tasks: tasks, store: store, transitions: transitions, clock: clock}
}

// Execute releases the task.
func (u *ReleaseTaskUseCase) Execute(ctx context.Context, input ReleaseTaskInput) (TaskRelease, error) {
	release, err := u.locate(ctx, input)
	if err != nil {
		return TaskRelease{}, err
	}
	if err := u.checkHolder(release, input); err != nil {
		return TaskRelease{}, err
	}
	release, err = u.makeStartable(ctx, release, input)
	if err != nil || release.Refused() {
		return release, err
	}
	return release, u.store.ReleaseLease(ctx, release.Demand, release.Task.ID)
}

func (u *ReleaseTaskUseCase) locate(ctx context.Context, input ReleaseTaskInput) (TaskRelease, error) {
	id, err := u.flow.Active(ctx, input.Demand)
	if err != nil {
		return TaskRelease{}, err
	}
	graph, states, err := u.tasks.Snapshot(ctx, id)
	if err != nil {
		return TaskRelease{}, err
	}
	task, planned := graph.Task(input.Task)
	if !planned {
		return TaskRelease{}, domainerrors.New(domainerrors.TaskNotFound, input.Task)
	}
	leases, err := u.store.Leases(ctx, id)
	if err != nil {
		return TaskRelease{}, err
	}
	release := TaskRelease{Demand: id, Task: task, From: states[task.ID], State: states[task.ID]}
	for _, lease := range leases {
		if lease.Task == task.ID {
			release.Owner, release.Leased, release.Expired = lease.Owner, true, lease.ExpiresAt < u.clock.Now().Format(services.TimeFormat)
		}
	}
	return release, nil
}

func (u *ReleaseTaskUseCase) checkHolder(release TaskRelease, input ReleaseTaskInput) error {
	_, working := releaseRoutes[release.From]
	if !working && !release.Leased {
		return domainerrors.New(domainerrors.TaskStateInvalid, release.Task.ID+" is "+release.From+releaseNothing)
	}
	forced := input.Force && input.Authority == services.ActorUser
	if release.Leased && !release.Expired && release.Owner != input.Owner && !forced {
		return domainerrors.New(domainerrors.LeaseHeld, release.Owner+releaseForeign)
	}
	return nil
}

func (u *ReleaseTaskUseCase) makeStartable(ctx context.Context, release TaskRelease, input ReleaseTaskInput) (TaskRelease, error) {
	scope := entities.ScopeContext{DemandID: release.Demand, TaskID: release.Task.ID}
	for _, target := range releaseRoutes[release.From] {
		moved, err := u.transitions.Move(ctx, services.TransitionRequest{Entity: services.EntityTask, ID: release.Task.ID, Target: target, Scope: scope, Actor: services.ActorAgent, Payload: map[string]string{releasePayloadReason: releaseReason + input.Owner}})
		if err != nil {
			return TaskRelease{}, err
		}
		release.Transitions = append(release.Transitions, moved)
		if !moved.Moved {
			return release, nil
		}
		release.State = moved.To
	}
	return release, nil
}
