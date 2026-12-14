package demand

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// InspectDemandInput selects a demand and how deep to look.
type InspectDemandInput struct {
	Demand        string
	EvaluateGates bool
}

// DemandView is everything an agent needs to know what to do next in a demand.
type DemandView struct {
	Position services.DemandPosition
	Gates    []entities.GateResult
	Ready    bool
	Graph    entities.TaskGraph
	Workable []entities.Task
	Open     int
	Leases   []entities.Lease
}

// InspectDemandUseCase reads where a demand is and what leaving its phase requires.
type InspectDemandUseCase struct {
	flow  *services.DemandFlowService
	gates *services.GateService
	tasks *services.TaskStateService
	store interfaces.StateStore
	rules policies.TaskRules
}

// NewInspectDemandUseCase creates the use case.
func NewInspectDemandUseCase(flow *services.DemandFlowService, gates *services.GateService, tasks *services.TaskStateService, store interfaces.StateStore) *InspectDemandUseCase {
	return &InspectDemandUseCase{flow: flow, gates: gates, tasks: tasks, store: store}
}

// Execute reads the demand.
func (u *InspectDemandUseCase) Execute(ctx context.Context, input InspectDemandInput) (DemandView, error) {
	position, err := u.locate(ctx, input)
	if err != nil {
		return DemandView{}, err
	}
	view, err := u.readTasks(ctx, position)
	if err != nil {
		return DemandView{}, err
	}
	if !input.EvaluateGates {
		return view, nil
	}
	return u.evaluateGates(ctx, view)
}

func (u *InspectDemandUseCase) locate(ctx context.Context, input InspectDemandInput) (services.DemandPosition, error) {
	id, err := u.flow.Active(ctx, input.Demand)
	if err != nil {
		return services.DemandPosition{}, err
	}
	return u.flow.Position(ctx, id)
}

func (u *InspectDemandUseCase) readTasks(ctx context.Context, position services.DemandPosition) (DemandView, error) {
	graph, states, err := u.tasks.Snapshot(ctx, position.Demand.ID)
	if err != nil {
		return DemandView{}, err
	}
	leases, err := u.store.Leases(ctx, position.Demand.ID)
	if err != nil {
		return DemandView{}, err
	}
	workable := u.rules.Workable(graph, states)
	for _, task := range graph.Tasks {
		if states[task.ID] == policies.TaskPending && u.rules.DependenciesSatisfied(task, states) {
			workable = append(workable, task)
		}
	}
	return DemandView{Position: position, Graph: graph, Workable: workable, Open: len(u.rules.Open(graph, states)), Leases: leases}, nil
}

func (u *InspectDemandUseCase) evaluateGates(ctx context.Context, view DemandView) (DemandView, error) {
	results, passed, err := u.gates.EvaluateAll(ctx, view.Position.Gates, view.Position.Scope())
	view.Gates, view.Ready = results, passed && view.Position.Target != ""
	return view, err
}
