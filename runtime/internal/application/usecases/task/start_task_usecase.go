package task

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	workflowFastPath  = "fast-path"
	maximumStartSteps = 6

	transitionMakeReady           = "make-ready"
	transitionStartSpecification  = "start-specification"
	transitionFinishSpecification = "finish-specification"
	transitionStartImplementation = "start-implementation"
	transitionStartDirect         = "start-direct-implementation"
	transitionUnblock             = "unblock"
	transitionRetry               = "retry"

	instructionSpecify   = "write the task specification (asdd spec new task %TASK%), then run asdd task start %TASK% again"
	instructionImplement = "implement inside the write scope, then run asdd task verify %TASK%"
	instructionRefused   = "a gate refused the transition; fix what it reports and run asdd task start %TASK% again"
)

// startRoute is the transition a task takes from each state on its way to implementation.
var startRoute = map[string]string{
	policies.TaskPending:        transitionMakeReady,
	policies.TaskReady:          transitionStartSpecification,
	policies.TaskSpecifying:     transitionFinishSpecification,
	policies.TaskSpecified:      transitionStartImplementation,
	policies.TaskReworkRequired: transitionStartImplementation,
	policies.TaskBlocked:        transitionUnblock,
	policies.TaskFailed:         transitionRetry,
}

// statesThatKeepTheLease are the states in which the task stays reserved for its owner.
var statesThatKeepTheLease = map[string]bool{policies.TaskSpecifying: true, policies.TaskSpecified: true, policies.TaskImplementing: true}

// StartTaskInput selects the task to start and who works on it.
type StartTaskInput struct {
	Demand string
	Task   string
	Owner  string
}

// StartTaskUseCase reserves a task and moves it toward implementation: specification first,
// except in the fast path, where the criteria of the demand are the contract.
type StartTaskUseCase struct {
	locator     *TaskLocator
	store       interfaces.StateStore
	transitions *services.TransitionService
	leases      *services.LeaseService
	revisions   interfaces.RevisionProvider
	clock       interfaces.Clock
	rules       policies.TaskRules
}

// NewStartTaskUseCase creates the use case.
func NewStartTaskUseCase(locator *TaskLocator, store interfaces.StateStore, transitions *services.TransitionService, leases *services.LeaseService, revisions interfaces.RevisionProvider, clock interfaces.Clock) *StartTaskUseCase {
	return &StartTaskUseCase{locator: locator, store: store, transitions: transitions, leases: leases, revisions: revisions, clock: clock}
}

// Execute starts the task.
func (u *StartTaskUseCase) Execute(ctx context.Context, input StartTaskInput) (TaskOutcome, error) {
	target, err := u.locate(ctx, input)
	if err != nil {
		return TaskOutcome{}, err
	}
	if err := u.reserve(ctx, target, input); err != nil {
		return TaskOutcome{}, err
	}
	outcome, err := u.walk(ctx, target)
	if err != nil {
		return TaskOutcome{}, err
	}
	return u.settle(ctx, target, outcome)
}

func (u *StartTaskUseCase) locate(ctx context.Context, input StartTaskInput) (TaskTarget, error) {
	target, err := u.locator.Task(ctx, input.Demand, input.Task)
	if err != nil {
		return TaskTarget{}, err
	}
	if target.Position.State != services.DemandExecution {
		return TaskTarget{}, domainerrors.New(domainerrors.DemandStateInvalid, "the demand is in "+target.Position.State+"; tasks start in the execution phase")
	}
	if _, startable := startRoute[target.State]; !startable {
		return TaskTarget{}, domainerrors.New(domainerrors.TaskStateInvalid, "the task is "+target.State+" and cannot be started")
	}
	return target, nil
}

// reserve takes the lease of the task and refuses a write scope another task in progress holds.
func (u *StartTaskUseCase) reserve(ctx context.Context, target TaskTarget, input StartTaskInput) error {
	now := u.clock.Now()
	leases, err := u.store.Leases(ctx, target.Position.Demand.ID)
	if err != nil {
		return err
	}
	for _, lease := range leases {
		if lease.Task == target.Task.ID || lease.ExpiresAt < now.Format(services.TimeFormat) {
			continue
		}
		if u.rules.ScopesOverlap(lease.WriteScope, target.Task.WriteScope) {
			return domainerrors.New(domainerrors.TaskScopeConflict, "the write scope overlaps the task "+lease.Task+", in progress by "+lease.Owner)
		}
	}
	return u.leases.Acquire(ctx, target.Position.Demand.ID, target.Task.ID, input.Owner, target.Task.WriteScope)
}

// walk takes the transitions of the route until the task needs work from the agent or a gate refuses.
func (u *StartTaskUseCase) walk(ctx context.Context, target TaskTarget) (TaskOutcome, error) {
	outcome := TaskOutcome{Demand: target.Position.Demand.ID, Task: target.Task, From: target.State, State: target.State}
	route := map[string]string{}
	for state, transition := range startRoute {
		route[state] = transition
	}
	if target.Position.Demand.Classification.Workflow == workflowFastPath {
		route[policies.TaskReady] = transitionStartDirect
	}
	for step := 0; step < maximumStartSteps; step++ {
		transition, pending := route[outcome.State]
		if !pending {
			return outcome, nil
		}
		moved, err := u.transitions.Move(ctx, services.TransitionRequest{Entity: services.EntityTask, ID: target.Task.ID, Transition: transition, Scope: target.Scope(), Actor: services.ActorAgent})
		if err != nil {
			return TaskOutcome{}, err
		}
		outcome.Transitions = append(outcome.Transitions, moved)
		if !moved.Moved {
			return outcome, nil
		}
		outcome.State = moved.To
		if transition == transitionStartSpecification {
			return outcome, nil
		}
	}
	return outcome, nil
}

// settle records where the work of the task starts, or frees the task when it did not start.
func (u *StartTaskUseCase) settle(ctx context.Context, target TaskTarget, outcome TaskOutcome) (TaskOutcome, error) {
	instructions := map[string]string{policies.TaskSpecifying: instructionSpecify, policies.TaskImplementing: instructionImplement}
	outcome.Instruction = instructionRefused
	if instruction, known := instructions[outcome.State]; known && len(outcome.Refusals()) == 0 {
		outcome.Instruction = instruction
	}
	if !statesThatKeepTheLease[outcome.State] {
		return outcome, u.store.ReleaseLease(ctx, outcome.Demand, target.Task.ID)
	}
	setting := services.SettingTaskStartTree + outcome.Demand + "." + target.Task.ID
	if _, recorded, err := u.store.Setting(ctx, setting); err != nil || recorded {
		return outcome, err
	}
	revision, err := u.revisions.Current(ctx)
	if err != nil {
		return TaskOutcome{}, err
	}
	return outcome, u.store.SetSetting(ctx, setting, revision.Tree)
}
