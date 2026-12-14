// Package task holds the use cases that drive a task through its state machine.
package task

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

// TaskTarget is a task located in its demand.
type TaskTarget struct {
	Position services.DemandPosition
	Graph    entities.TaskGraph
	States   map[string]string
	Task     entities.Task
	State    string
}

// Scope returns the scope of the task.
func (t TaskTarget) Scope() entities.ScopeContext {
	return entities.ScopeContext{DemandID: t.Position.Demand.ID, TaskID: t.Task.ID}
}

// TaskOutcome is what a command did to a task.
type TaskOutcome struct {
	Demand      string
	Task        entities.Task
	From        string
	State       string
	Transitions []services.TransitionOutcome
	Record      entities.VerificationRecord
	Instruction string
	// Investigation is the debug session the runtime opened for a failed verification.
	Investigation string
}

// Refusals returns the gates that refused the last transition attempted.
func (o TaskOutcome) Refusals() []entities.GateResult {
	if len(o.Transitions) == 0 {
		return []entities.GateResult{}
	}
	return o.Transitions[len(o.Transitions)-1].Failures()
}

// TaskLocator finds a task of the active demand.
type TaskLocator struct {
	flow  *services.DemandFlowService
	tasks *services.TaskStateService
}

// NewTaskLocator creates the locator.
func NewTaskLocator(flow *services.DemandFlowService, tasks *services.TaskStateService) *TaskLocator {
	return &TaskLocator{flow: flow, tasks: tasks}
}

// Demand locates the active demand with its task graph.
func (l *TaskLocator) Demand(ctx context.Context, demand string) (TaskTarget, error) {
	id, err := l.flow.Active(ctx, demand)
	if err != nil {
		return TaskTarget{}, err
	}
	position, err := l.flow.Position(ctx, id)
	if err != nil {
		return TaskTarget{}, err
	}
	graph, states, err := l.tasks.Snapshot(ctx, id)
	if err != nil {
		return TaskTarget{}, err
	}
	if len(graph.Tasks) == 0 {
		return TaskTarget{}, domainerrors.New(domainerrors.TaskGraphMissing, "the demand "+id+" has no task graph yet")
	}
	return TaskTarget{Position: position, Graph: graph, States: states}, nil
}

// Task locates one task of the active demand.
func (l *TaskLocator) Task(ctx context.Context, demand string, task string) (TaskTarget, error) {
	target, err := l.Demand(ctx, demand)
	if err != nil {
		return TaskTarget{}, err
	}
	found, exists := target.Graph.Task(task)
	if !exists {
		return TaskTarget{}, domainerrors.New(domainerrors.TaskNotFound, task)
	}
	target.Task, target.State = found, target.States[task]
	return target, nil
}
