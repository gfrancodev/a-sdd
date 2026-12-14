package task

import (
	"context"
	"strconv"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	eventAfterImplementation = "task.after-implementation"
	eventTaskVerify          = "task.verify"
	transitionStartVerify    = "start-verification"
	transitionPass           = "pass-verification"
	transitionFailVerify     = "fail-verification"
	transitionFail           = "fail"
	reworkLimitPolicy        = "quality.max-rework-attempts"
	defaultReworkLimit       = 3

	instructionComplete = "run asdd task complete %TASK%"
	instructionRework   = "read the failed checks, run asdd task start %TASK%, fix the cause and verify again"
	instructionEscalate = "the rework limit was reached; block the task with asdd task block %TASK% --reason and ask the owner"
	instructionDebug    = "; the failure is investigated in debug session %SESSION%, follow it with asdd debug show %SESSION%"
	sessionPlaceholder  = "%SESSION%"
	symptomSeparator    = "; "
	symptomPrefix       = "verification failed: "
)

// VerifyTaskInput selects the task to verify.
type VerifyTaskInput struct {
	Demand string
	Task   string
}

// VerifyTaskUseCase runs the controls of a task on the current revision, writes its
// verification record and lets the verification gate decide between verified and rework.
type VerifyTaskUseCase struct {
	locator      *TaskLocator
	store        interfaces.StateStore
	governance   *services.GovernanceService
	hooks        *services.HookService
	transitions  *services.TransitionService
	verification *services.VerificationService
	investigator interfaces.FailureInvestigator
}

// NewVerifyTaskUseCase creates the use case.
func NewVerifyTaskUseCase(locator *TaskLocator, store interfaces.StateStore, governance *services.GovernanceService, hooks *services.HookService, transitions *services.TransitionService, verification *services.VerificationService, investigator interfaces.FailureInvestigator) *VerifyTaskUseCase {
	return &VerifyTaskUseCase{locator: locator, store: store, governance: governance, hooks: hooks, transitions: transitions, verification: verification, investigator: investigator}
}

// Execute verifies the task.
func (u *VerifyTaskUseCase) Execute(ctx context.Context, input VerifyTaskInput) (TaskOutcome, error) {
	target, err := u.locate(ctx, input)
	if err != nil {
		return TaskOutcome{}, err
	}
	outcome, err := u.runControls(ctx, target)
	if err != nil {
		return TaskOutcome{}, err
	}
	outcome, err = u.record(ctx, target, outcome)
	if err != nil {
		return TaskOutcome{}, err
	}
	outcome, err = u.judge(ctx, target, outcome)
	if err != nil {
		return TaskOutcome{}, err
	}
	outcome, err = u.escalate(ctx, target, outcome)
	if err != nil {
		return TaskOutcome{}, err
	}
	return u.investigate(ctx, target, outcome)
}

func (u *VerifyTaskUseCase) locate(ctx context.Context, input VerifyTaskInput) (TaskTarget, error) {
	target, err := u.locator.Task(ctx, input.Demand, input.Task)
	if err != nil {
		return TaskTarget{}, err
	}
	if target.State != policies.TaskImplementing && target.State != policies.TaskVerifying {
		return TaskTarget{}, domainerrors.New(domainerrors.TaskStateInvalid, "the task is "+target.State+"; only a task being implemented can be verified")
	}
	return target, nil
}

// runControls emits the events whose hooks check the work. A task already in verification,
// left there by an interrupted run, has its controls run again.
func (u *VerifyTaskUseCase) runControls(ctx context.Context, target TaskTarget) (TaskOutcome, error) {
	outcome := TaskOutcome{Demand: target.Position.Demand.ID, Task: target.Task, From: target.State, State: target.State}
	if _, err := u.hooks.Emit(ctx, eventAfterImplementation, target.Scope(), nil); err != nil {
		return TaskOutcome{}, err
	}
	if target.State == policies.TaskVerifying {
		_, err := u.hooks.Emit(ctx, eventTaskVerify, target.Scope(), nil)
		return outcome, err
	}
	moved, err := u.transitions.Move(ctx, services.TransitionRequest{Entity: services.EntityTask, ID: target.Task.ID, Transition: transitionStartVerify, Scope: target.Scope(), Actor: services.ActorAgent})
	if err != nil {
		return TaskOutcome{}, err
	}
	outcome.Transitions = append(outcome.Transitions, moved)
	outcome.State = moved.To
	return outcome, nil
}

func (u *VerifyTaskUseCase) record(ctx context.Context, target TaskTarget, outcome TaskOutcome) (TaskOutcome, error) {
	if err := u.verification.RunCriteria(ctx, target.Scope()); err != nil {
		return TaskOutcome{}, err
	}
	record, err := u.verification.Refresh(ctx, target.Scope())
	outcome.Record = record
	return outcome, err
}

func (u *VerifyTaskUseCase) judge(ctx context.Context, target TaskTarget, outcome TaskOutcome) (TaskOutcome, error) {
	passed, err := u.transitions.Move(ctx, services.TransitionRequest{Entity: services.EntityTask, ID: target.Task.ID, Transition: transitionPass, Scope: target.Scope(), Actor: services.ActorRuntime})
	if err != nil {
		return TaskOutcome{}, err
	}
	outcome.Transitions = append(outcome.Transitions, passed)
	if passed.Moved {
		outcome.State, outcome.Instruction = passed.To, instructionComplete
		return outcome, nil
	}
	failed, err := u.transitions.Move(ctx, services.TransitionRequest{Entity: services.EntityTask, ID: target.Task.ID, Transition: transitionFailVerify, Scope: target.Scope(), Actor: services.ActorRuntime})
	if err != nil {
		return TaskOutcome{}, err
	}
	outcome.State, outcome.Instruction = failed.To, instructionRework
	return outcome, nil
}

// escalate fails a task that was sent to rework more times than governance allows.
func (u *VerifyTaskUseCase) escalate(ctx context.Context, target TaskTarget, outcome TaskOutcome) (TaskOutcome, error) {
	if outcome.State != policies.TaskReworkRequired {
		return outcome, nil
	}
	history, err := u.store.History(ctx, services.EntityTask, outcome.Demand, target.Task.ID)
	if err != nil {
		return TaskOutcome{}, err
	}
	governance, err := u.governance.Effective(ctx, outcome.Demand)
	if err != nil {
		return TaskOutcome{}, err
	}
	limit := defaultReworkLimit
	if value, defined := governance.Value(reworkLimitPolicy); defined {
		if parsed, err := strconv.Atoi(value); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	if countFailures(history) < limit {
		return outcome, nil
	}
	failed, err := u.transitions.Move(ctx, services.TransitionRequest{Entity: services.EntityTask, ID: target.Task.ID, Transition: transitionFail, Scope: target.Scope(), Actor: services.ActorRuntime})
	if err != nil {
		return TaskOutcome{}, err
	}
	outcome.State, outcome.Instruction = failed.To, instructionEscalate
	return outcome, nil
}

// investigate opens, as governance decides, the debug session of a verification that failed,
// and points the instruction to it.
func (u *VerifyTaskUseCase) investigate(ctx context.Context, target TaskTarget, outcome TaskOutcome) (TaskOutcome, error) {
	if outcome.State != policies.TaskReworkRequired && outcome.State != policies.TaskFailed {
		return outcome, nil
	}
	history, err := u.store.History(ctx, services.EntityTask, outcome.Demand, target.Task.ID)
	if err != nil {
		return TaskOutcome{}, err
	}
	request := entities.InvestigationRequest{Demand: outcome.Demand, Task: target.Task.ID, Symptom: failedSymptom(outcome.Record), Failures: countFailures(history)}
	session, err := u.investigator.Execute(ctx, request)
	if err != nil || session == "" {
		return outcome, err
	}
	outcome.Investigation = session
	outcome.Instruction += strings.ReplaceAll(instructionDebug, sessionPlaceholder, session)
	return outcome, nil
}

// countFailures counts the failed verifications in the history of a task.
func countFailures(history []entities.StateChange) int {
	failures := 0
	for _, change := range history {
		if change.Transition == transitionFailVerify {
			failures++
		}
	}
	return failures
}

// failedSymptom describes the criteria that did not pass.
func failedSymptom(record entities.VerificationRecord) string {
	failed := []string{}
	for _, criterion := range record.Criteria {
		if criterion.Status == entities.OutcomePassed {
			continue
		}
		failed = append(failed, strings.TrimSpace(criterion.Criterion.ID+" "+criterion.Status+" "+criterion.Notes))
	}
	if len(failed) == 0 {
		return symptomPrefix + "a control of the task refused it"
	}
	return symptomPrefix + strings.Join(failed, symptomSeparator)
}
