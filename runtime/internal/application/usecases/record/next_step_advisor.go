// Package record holds the use cases of the records a demand keeps while it runs:
// checkpoints, change requests, technical debt and knowledge, and the orientation across demands.
package record

import (
	"context"
	"strconv"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	settingBlockedReason = "demand.blocked-reason."
	demandOption         = " --demand "

	commandClassify       = "asdd demand classify --type <type> --complexity <XS|S|M|L|XL> --risk <low|medium|high|critical>"
	commandResume         = "asdd demand resume"
	commandAdvance        = "asdd demand advance"
	commandInspect        = "asdd demand next"
	commandTaskNext       = "asdd task next"
	commandTaskList       = "asdd task list"
	commandTaskStart      = "asdd task start "
	commandTaskVerify     = "asdd task verify "
	commandTaskComplete   = "asdd task complete "
	commandTaskSpecify    = "asdd spec new task "
	commandPlan           = "asdd task add --title <title> --objective <objective>"
	commandSpecify        = "asdd spec new master"
	commandApprove        = "asdd demand approve"
	commandApproveByOwner = "asdd demand approve --authority user"
	gatePlanning          = "planning.complete"
	gateMasterValid       = "master-spec.valid"
	gateAuthorized        = "demand.authorized"
	reasonUnclassified    = "the demand is not classified yet"
	reasonBlocked         = "the demand is blocked"
	reasonFinished        = "the demand is finished"
	reasonGatesPass       = "every exit gate passes"
	reasonTasksDone       = "every required task is verified"
	reasonPending         = " open tasks, none started: the runtime makes ready the ones whose dependencies are verified"
	reasonStuck           = " cannot continue: unblock it, retry it or ask the owner to skip it"
	reasonApprovalByOwner = "the owner approves the master specification; ask the owner before recording it"
)

// taskCommands states the command that moves a task forward from each state.
var taskCommands = map[string]string{
	policies.TaskReady:          commandTaskStart,
	policies.TaskSpecifying:     commandTaskStart,
	policies.TaskSpecified:      commandTaskStart,
	policies.TaskImplementing:   commandTaskVerify,
	policies.TaskVerifying:      commandTaskVerify,
	policies.TaskVerified:       commandTaskComplete,
	policies.TaskReworkRequired: commandTaskStart,
}

// NextStepAdvisor names what should be done now on a demand and the exact command that
// does it, from the state the runtime holds. It reads and never changes anything.
type NextStepAdvisor struct {
	flow           *services.DemandFlowService
	gates          *services.GateService
	tasks          *services.TaskStateService
	store          interfaces.StateStore
	governance     *services.GovernanceService
	specifications interfaces.SpecificationRepository
	rules          policies.TaskRules
}

// NewNextStepAdvisor creates the advisor.
func NewNextStepAdvisor(flow *services.DemandFlowService, gates *services.GateService, tasks *services.TaskStateService, store interfaces.StateStore, governance *services.GovernanceService, specifications interfaces.SpecificationRepository) *NextStepAdvisor {
	return &NextStepAdvisor{flow: flow, gates: gates, tasks: tasks, store: store, governance: governance, specifications: specifications}
}

// Advise returns the next step of a demand. The command names the demand when it is not the active one.
func (a *NextStepAdvisor) Advise(ctx context.Context, demand string) (entities.NextStep, error) {
	position, err := a.flow.Position(ctx, demand)
	if err != nil {
		return entities.NextStep{}, err
	}
	active, _, err := a.store.Setting(ctx, services.SettingActiveDemand)
	if err != nil {
		return entities.NextStep{}, err
	}
	step := entities.NextStep{Demand: demand, Title: position.Demand.Title, State: position.State, Workflow: position.Workflow.ID, Phase: position.Phase.ID, Active: demand == active}
	advisers := map[string]func(context.Context, services.DemandPosition, entities.NextStep) (entities.NextStep, error){
		services.DemandCreated:   a.unclassified,
		services.DemandBlocked:   a.blocked,
		services.DemandClosed:    a.finished,
		services.DemandCancelled: a.finished,
		services.DemandExecution: a.executing,
	}
	adviser, special := advisers[position.State]
	if !special {
		adviser = a.inPhase
	}
	step, err = adviser(ctx, position, step)
	if err != nil {
		return entities.NextStep{}, err
	}
	if step.Command != "" && !step.Active {
		step.Command += demandOption + demand
	}
	return step, nil
}

func (a *NextStepAdvisor) unclassified(_ context.Context, _ services.DemandPosition, step entities.NextStep) (entities.NextStep, error) {
	step.Command, step.Reason = commandClassify, reasonUnclassified
	return step, nil
}

func (a *NextStepAdvisor) blocked(ctx context.Context, position services.DemandPosition, step entities.NextStep) (entities.NextStep, error) {
	reason, recorded, err := a.store.Setting(ctx, settingBlockedReason+position.Demand.ID)
	step.Blocked, step.Command, step.Reason = true, commandResume, reasonBlocked
	if recorded && reason != "" {
		step.Reason = reason
	}
	return step, err
}

func (a *NextStepAdvisor) finished(_ context.Context, _ services.DemandPosition, step entities.NextStep) (entities.NextStep, error) {
	step.Finished, step.Reason = true, reasonFinished
	return step, nil
}

// executing looks at the tasks: work in progress comes first, then a ready task, then the
// tasks the runtime can make ready, and the demand advances when nothing is open.
func (a *NextStepAdvisor) executing(ctx context.Context, position services.DemandPosition, step entities.NextStep) (entities.NextStep, error) {
	graph, states, err := a.tasks.Snapshot(ctx, position.Demand.ID)
	if err != nil {
		return entities.NextStep{}, err
	}
	workable, open := a.rules.Workable(graph, states), a.rules.Open(graph, states)
	if len(workable) > 0 {
		return a.onTask(ctx, a.preferred(workable, states), states, step), nil
	}
	if len(open) == 0 {
		step.Command, step.Reason = commandAdvance, reasonTasksDone
		return step, nil
	}
	for _, task := range open {
		if states[task.ID] == policies.TaskPending {
			step.Command, step.Reason = commandTaskNext, strconv.Itoa(len(open))+reasonPending
			return step, nil
		}
	}
	step.Blocked, step.Command, step.Reason = true, commandTaskList, open[0].ID+" is "+states[open[0].ID]+reasonStuck
	return step, nil
}

// preferred picks the task to act on: one already in progress before one that is only ready.
func (NextStepAdvisor) preferred(workable []entities.Task, states map[string]string) entities.Task {
	for _, task := range workable {
		if states[task.ID] != policies.TaskReady {
			return task
		}
	}
	return workable[0]
}

func (a *NextStepAdvisor) onTask(ctx context.Context, task entities.Task, states map[string]string, step entities.NextStep) entities.NextStep {
	command := taskCommands[states[task.ID]]
	if states[task.ID] == policies.TaskSpecifying && !a.specifications.TaskSpecificationExists(ctx, step.Demand, task.ID) {
		command = commandTaskSpecify
	}
	step.Command, step.Reason = command+task.ID, task.ID+" is "+states[task.ID]
	return step
}

// inPhase evaluates the exit gates of the phase: the demand advances when they pass, and the
// first gate that fails names what is missing.
func (a *NextStepAdvisor) inPhase(ctx context.Context, position services.DemandPosition, step entities.NextStep) (entities.NextStep, error) {
	results, passed, err := a.gates.EvaluateAll(ctx, position.Gates, position.Scope())
	if err != nil {
		return entities.NextStep{}, err
	}
	if passed {
		step.Command, step.Reason = commandAdvance, reasonGatesPass
		return step, nil
	}
	governance, err := a.governance.Effective(ctx, position.Demand.ID)
	if err != nil {
		return entities.NextStep{}, err
	}
	for _, result := range results {
		if !result.Passed() {
			return a.onGate(ctx, result, governance.Is(approvalPolicy, approvalByOwner), step), nil
		}
	}
	step.Command = commandInspect
	return step, nil
}

// onGate names the command that produces what the failing gate misses. The approval of the
// master specification belongs to the owner when governance says so.
func (a *NextStepAdvisor) onGate(ctx context.Context, result entities.GateResult, approvalByOwner bool, step entities.NextStep) entities.NextStep {
	commands := map[string]string{gatePlanning: commandPlan, gateMasterValid: commandSpecify, gateAuthorized: commandApprove}
	command, known := commands[result.Gate.ID]
	if !known || (result.Gate.ID == gateMasterValid && a.specifications.MasterExists(ctx, step.Demand)) {
		command = commandInspect
	}
	step.Command, step.Reason = command, "gate "+result.Gate.ID+" fails"
	if failures := result.Failures(); len(failures) > 0 {
		step.Reason = "gate " + result.Gate.ID + ": " + failures[0].Message
	}
	if result.Gate.ID == gateAuthorized && approvalByOwner {
		step.Command, step.Reason = commandApproveByOwner, reasonApprovalByOwner
	}
	return step
}
