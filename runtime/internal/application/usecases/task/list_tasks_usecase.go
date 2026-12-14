package task

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// TaskBoard is the task graph of a demand with what can be worked on now.
type TaskBoard struct {
	Demand   string
	Graph    entities.TaskGraph
	Workable []entities.Task
	Open     int
}

// ListTasksUseCase reads the task graph of a demand.
type ListTasksUseCase struct {
	locator *TaskLocator
	rules   policies.TaskRules
}

// NewListTasksUseCase creates the use case.
func NewListTasksUseCase(locator *TaskLocator) *ListTasksUseCase {
	return &ListTasksUseCase{locator: locator}
}

// Execute reads the tasks.
func (u *ListTasksUseCase) Execute(ctx context.Context, demand string) (TaskBoard, error) {
	target, err := u.locator.Demand(ctx, demand)
	if err != nil {
		return TaskBoard{}, err
	}
	return TaskBoard{Demand: target.Position.Demand.ID, Graph: target.Graph, Workable: u.rules.Workable(target.Graph, target.States), Open: len(u.rules.Open(target.Graph, target.States))}, nil
}

// PrepareTasksUseCase makes ready every pending task whose dependencies are verified and
// returns what can be worked on now.
type PrepareTasksUseCase struct {
	locator     *TaskLocator
	transitions *services.TransitionService
	rules       policies.TaskRules
}

// NewPrepareTasksUseCase creates the use case.
func NewPrepareTasksUseCase(locator *TaskLocator, transitions *services.TransitionService) *PrepareTasksUseCase {
	return &PrepareTasksUseCase{locator: locator, transitions: transitions}
}

// Execute prepares the tasks.
func (u *PrepareTasksUseCase) Execute(ctx context.Context, demand string) (TaskBoard, error) {
	target, err := u.locator.Demand(ctx, demand)
	if err != nil {
		return TaskBoard{}, err
	}
	if err := u.makeReady(ctx, target); err != nil {
		return TaskBoard{}, err
	}
	refreshed, err := u.locator.Demand(ctx, target.Position.Demand.ID)
	if err != nil {
		return TaskBoard{}, err
	}
	return TaskBoard{Demand: refreshed.Position.Demand.ID, Graph: refreshed.Graph, Workable: u.rules.Workable(refreshed.Graph, refreshed.States), Open: len(u.rules.Open(refreshed.Graph, refreshed.States))}, nil
}

func (u *PrepareTasksUseCase) makeReady(ctx context.Context, target TaskTarget) error {
	for _, task := range target.Graph.Tasks {
		if target.States[task.ID] != policies.TaskPending || !u.rules.DependenciesSatisfied(task, target.States) {
			continue
		}
		scope := entities.ScopeContext{DemandID: target.Position.Demand.ID, TaskID: task.ID}
		if _, err := u.transitions.Move(ctx, services.TransitionRequest{Entity: services.EntityTask, ID: task.ID, Target: policies.TaskReady, Scope: scope, Actor: services.ActorRuntime}); err != nil {
			return err
		}
	}
	return nil
}
