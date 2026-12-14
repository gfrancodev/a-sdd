package task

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
	commitStrategyPolicy  = "git.commits.strategy"
	commitPerTask         = "per-task"
	commitCapability      = "task.commit"
	skipSubject           = "task-skip"
	payloadReason         = "reason"
	instructionNextTask   = "run asdd task next, or asdd demand advance when no task is left"
	instructionNotDone    = "the definition of done refused the task; read the failed checks"
	instructionCommitFail = "the task is completed but its commit failed; read the evidence and commit through the commit skill"
)

// CompleteTaskInput selects the verified task to complete.
type CompleteTaskInput struct {
	Demand string
	Task   string
}

// CompleteTaskUseCase closes a verified task: definition of done, lease released and, when
// governance commits per task, the commit of its changes.
type CompleteTaskUseCase struct {
	locator      *TaskLocator
	store        interfaces.StateStore
	governance   *services.GovernanceService
	transitions  *services.TransitionService
	capabilities *services.CapabilityService
	evidence     *services.EvidenceService
	revisions    interfaces.RevisionProvider
}

// NewCompleteTaskUseCase creates the use case.
func NewCompleteTaskUseCase(locator *TaskLocator, store interfaces.StateStore, governance *services.GovernanceService, transitions *services.TransitionService, capabilities *services.CapabilityService, evidence *services.EvidenceService, revisions interfaces.RevisionProvider) *CompleteTaskUseCase {
	return &CompleteTaskUseCase{locator: locator, store: store, governance: governance, transitions: transitions, capabilities: capabilities, evidence: evidence, revisions: revisions}
}

// Execute completes the task.
func (u *CompleteTaskUseCase) Execute(ctx context.Context, input CompleteTaskInput) (TaskOutcome, error) {
	target, err := u.locate(ctx, input)
	if err != nil {
		return TaskOutcome{}, err
	}
	outcome, err := u.complete(ctx, target)
	if err != nil || outcome.State != policies.TaskCompleted {
		return outcome, err
	}
	if err := u.store.ReleaseLease(ctx, outcome.Demand, target.Task.ID); err != nil {
		return TaskOutcome{}, err
	}
	return u.commit(ctx, target, outcome)
}

func (u *CompleteTaskUseCase) locate(ctx context.Context, input CompleteTaskInput) (TaskTarget, error) {
	target, err := u.locator.Task(ctx, input.Demand, input.Task)
	if err != nil {
		return TaskTarget{}, err
	}
	if target.State != policies.TaskVerified {
		return TaskTarget{}, domainerrors.New(domainerrors.TaskStateInvalid, "the task is "+target.State+"; only a verified task can be completed")
	}
	return target, nil
}

func (u *CompleteTaskUseCase) complete(ctx context.Context, target TaskTarget) (TaskOutcome, error) {
	outcome := TaskOutcome{Demand: target.Position.Demand.ID, Task: target.Task, From: target.State, State: target.State, Instruction: instructionNotDone}
	moved, err := u.transitions.Move(ctx, services.TransitionRequest{Entity: services.EntityTask, ID: target.Task.ID, Target: policies.TaskCompleted, Scope: target.Scope(), Actor: services.ActorAgent})
	if err != nil {
		return TaskOutcome{}, err
	}
	outcome.Transitions = append(outcome.Transitions, moved)
	if moved.Moved {
		outcome.State, outcome.Instruction = moved.To, instructionNextTask
	}
	return outcome, nil
}

func (u *CompleteTaskUseCase) commit(ctx context.Context, target TaskTarget, outcome TaskOutcome) (TaskOutcome, error) {
	governance, err := u.governance.Effective(ctx, outcome.Demand)
	if err != nil {
		return TaskOutcome{}, err
	}
	if !governance.Is(commitStrategyPolicy, commitPerTask) || !u.revisions.Repository(ctx) {
		return outcome, nil
	}
	revision, err := u.revisions.Current(ctx)
	if err != nil {
		return TaskOutcome{}, err
	}
	run, err := u.capabilities.Run(ctx, commitCapability, interfaces.BuiltinInput{Demand: outcome.Demand, Task: target.Task.ID, Revision: revision, Governance: governance, Payload: map[string]string{"title": target.Task.Title}})
	if err != nil {
		return TaskOutcome{}, err
	}
	if _, err := u.evidence.RecordRun(ctx, services.RunRecord{Scope: target.Scope(), Run: run, Revision: revision}); err != nil {
		return TaskOutcome{}, err
	}
	if run.Status != entities.OutcomePassed {
		outcome.Instruction = instructionCommitFail
	}
	return outcome, u.evidence.Publish(ctx, outcome.Demand)
}

// BlockTaskInput states why a task cannot continue.
type BlockTaskInput struct {
	Demand string
	Task   string
	Reason string
}

// BlockTaskUseCase parks a task that cannot continue and frees its lease.
type BlockTaskUseCase struct {
	locator     *TaskLocator
	store       interfaces.StateStore
	transitions *services.TransitionService
}

// NewBlockTaskUseCase creates the use case.
func NewBlockTaskUseCase(locator *TaskLocator, store interfaces.StateStore, transitions *services.TransitionService) *BlockTaskUseCase {
	return &BlockTaskUseCase{locator: locator, store: store, transitions: transitions}
}

// Execute blocks the task.
func (u *BlockTaskUseCase) Execute(ctx context.Context, input BlockTaskInput) (TaskOutcome, error) {
	if strings.TrimSpace(input.Reason) == "" {
		return TaskOutcome{}, domainerrors.New(domainerrors.ArgumentInvalid, "a block needs a reason")
	}
	target, err := u.locator.Task(ctx, input.Demand, input.Task)
	if err != nil {
		return TaskOutcome{}, err
	}
	moved, err := u.transitions.Move(ctx, services.TransitionRequest{Entity: services.EntityTask, ID: target.Task.ID, Target: policies.TaskBlocked, Scope: target.Scope(), Actor: services.ActorAgent, Payload: map[string]string{payloadReason: input.Reason}})
	if err != nil {
		return TaskOutcome{}, err
	}
	outcome := TaskOutcome{Demand: target.Position.Demand.ID, Task: target.Task, From: target.State, State: moved.To, Transitions: []services.TransitionOutcome{moved}, Instruction: input.Reason}
	return outcome, u.store.ReleaseLease(ctx, outcome.Demand, target.Task.ID)
}

// SkipTaskInput records who authorized skipping a task.
type SkipTaskInput struct {
	Demand    string
	Task      string
	Authority string
	Reason    string
}

// SkipTaskUseCase skips a task. Only the user can authorize it.
type SkipTaskUseCase struct {
	locator     *TaskLocator
	store       interfaces.StateStore
	transitions *services.TransitionService
	evidence    *services.EvidenceService
	revisions   interfaces.RevisionProvider
}

// NewSkipTaskUseCase creates the use case.
func NewSkipTaskUseCase(locator *TaskLocator, store interfaces.StateStore, transitions *services.TransitionService, evidence *services.EvidenceService, revisions interfaces.RevisionProvider) *SkipTaskUseCase {
	return &SkipTaskUseCase{locator: locator, store: store, transitions: transitions, evidence: evidence, revisions: revisions}
}

// Execute skips the task.
func (u *SkipTaskUseCase) Execute(ctx context.Context, input SkipTaskInput) (TaskOutcome, error) {
	target, err := u.locate(ctx, input)
	if err != nil {
		return TaskOutcome{}, err
	}
	if err := u.attest(ctx, target, input); err != nil {
		return TaskOutcome{}, err
	}
	moved, err := u.transitions.Move(ctx, services.TransitionRequest{Entity: services.EntityTask, ID: target.Task.ID, Target: policies.TaskSkipped, Scope: target.Scope(), Actor: services.ActorUser})
	if err != nil {
		return TaskOutcome{}, err
	}
	outcome := TaskOutcome{Demand: target.Position.Demand.ID, Task: target.Task, From: target.State, State: target.State, Transitions: []services.TransitionOutcome{moved}}
	if moved.Moved {
		outcome.State = moved.To
	}
	return outcome, u.store.ReleaseLease(ctx, outcome.Demand, target.Task.ID)
}

func (u *SkipTaskUseCase) locate(ctx context.Context, input SkipTaskInput) (TaskTarget, error) {
	if input.Authority != services.ActorUser {
		return TaskTarget{}, domainerrors.New(domainerrors.AuthorityRequired, "only the owner can skip a task; ask the owner and record it with --authority user")
	}
	return u.locator.Task(ctx, input.Demand, input.Task)
}

func (u *SkipTaskUseCase) attest(ctx context.Context, target TaskTarget, input SkipTaskInput) error {
	revision, err := u.revisions.Current(ctx)
	if err != nil {
		return err
	}
	_, err = u.evidence.Attest(ctx, target.Scope(), skipSubject, input.Authority, entities.OutcomePassed, input.Reason, revision)
	return err
}
