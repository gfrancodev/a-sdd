package specification

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/factories"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	changeNeeded      = "record the change with asdd change add --type plan-change, have it approved and pass --change <id>"
	changeNotApproved = " is not approved; a task enters an approved plan only through an approved change request"
	demandFinished    = "the demand is closed or cancelled, so its plan no longer changes"
)

// AddTaskInput states the task to add to the task graph of a demand.
type AddTaskInput struct {
	Demand       string
	Title        string
	Objective    string
	Priority     string
	Milestone    string
	Dependencies []string
	RequiredBy   []string
	Requirements []string
	WriteScope   []string
	Deliverables []string
	Change       string
}

// taskPlan is the task graph of a demand with what decides whether it may change.
type taskPlan struct {
	demand  string
	graph   entities.TaskGraph
	states  map[string]string
	guarded bool
}

// AddTaskUseCase adds a task to the task graph of a demand. It refuses a dependency cycle,
// and once the master specification is approved it requires an approved change request.
type AddTaskUseCase struct {
	flow           *services.DemandFlowService
	tasks          *services.TaskStateService
	project        interfaces.ProjectRepository
	changes        interfaces.ChangeRegisterRepository
	specifications interfaces.SpecificationRepository
	planner        policies.SpecificationPlanner
	factory        factories.SpecificationFactory
}

// NewAddTaskUseCase creates the use case.
func NewAddTaskUseCase(flow *services.DemandFlowService, tasks *services.TaskStateService, project interfaces.ProjectRepository, changes interfaces.ChangeRegisterRepository, specifications interfaces.SpecificationRepository) *AddTaskUseCase {
	return &AddTaskUseCase{flow: flow, tasks: tasks, project: project, changes: changes, specifications: specifications}
}

// Execute adds the task and returns it with its identifier.
func (u *AddTaskUseCase) Execute(ctx context.Context, input AddTaskInput) (entities.TaskAddition, error) {
	plan, err := u.locate(ctx, input)
	if err != nil {
		return entities.TaskAddition{}, err
	}
	if err := u.authorize(ctx, plan, input); err != nil {
		return entities.TaskAddition{}, err
	}
	planned, err := u.plan(plan, input)
	if err != nil {
		return entities.TaskAddition{}, err
	}
	return u.write(ctx, plan, planned)
}

func (u *AddTaskUseCase) locate(ctx context.Context, input AddTaskInput) (taskPlan, error) {
	id, err := u.flow.Active(ctx, input.Demand)
	if err != nil {
		return taskPlan{}, err
	}
	position, err := u.flow.Position(ctx, id)
	if err != nil {
		return taskPlan{}, err
	}
	if position.State == services.DemandClosed || position.State == services.DemandCancelled {
		return taskPlan{}, domainerrors.New(domainerrors.DemandStateInvalid, demandFinished)
	}
	graph, states, err := u.tasks.Snapshot(ctx, id)
	if err != nil {
		return taskPlan{}, err
	}
	outline, specified, err := u.project.Specification(ctx, id)
	if err != nil {
		return taskPlan{}, err
	}
	return taskPlan{demand: id, graph: graph, states: states, guarded: u.planner.RequiresChange(outline, specified)}, nil
}

func (u *AddTaskUseCase) authorize(ctx context.Context, plan taskPlan, input AddTaskInput) error {
	if !plan.guarded {
		return nil
	}
	if input.Change == "" {
		return domainerrors.New(domainerrors.ChangeRequired, changeNeeded)
	}
	register, err := u.changes.Register(ctx, plan.demand)
	if err != nil {
		return err
	}
	change, recorded := register.Change(input.Change)
	if !recorded {
		return domainerrors.New(domainerrors.ChangeNotFound, input.Change)
	}
	if change.Status != policies.ChangeApproved {
		return domainerrors.New(domainerrors.ChangeRequired, change.ID+changeNotApproved)
	}
	return nil
}

func (u *AddTaskUseCase) plan(plan taskPlan, input AddTaskInput) (entities.PlannedTask, error) {
	task := entities.Task{Title: input.Title, Objective: input.Objective, Priority: input.Priority, Milestone: input.Milestone, Dependencies: input.Dependencies, Requirements: input.Requirements, WriteScope: input.WriteScope, Deliverables: input.Deliverables}
	planned := u.factory.PlannedTask(u.planner.NextTaskIdentifier(plan.graph), task, input.RequiredBy, input.Change)
	if err := u.planner.Check(planned.Task); err != nil {
		return entities.PlannedTask{}, err
	}
	_, err := u.planner.AddTask(plan.graph, planned, plan.states)
	return planned, err
}

func (u *AddTaskUseCase) write(ctx context.Context, plan taskPlan, planned entities.PlannedTask) (entities.TaskAddition, error) {
	location, err := u.specifications.AddTask(ctx, plan.demand, planned)
	if err != nil {
		return entities.TaskAddition{}, err
	}
	return entities.TaskAddition{Demand: plan.demand, Task: planned.Task, RequiredBy: planned.RequiredBy, Change: planned.Change, Path: location}, nil
}
