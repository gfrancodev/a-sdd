package services

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// TaskStateService joins the task graph of a demand with the states the store holds.
type TaskStateService struct {
	project interfaces.ProjectRepository
	store   interfaces.StateStore
}

// NewTaskStateService creates the service.
func NewTaskStateService(project interfaces.ProjectRepository, store interfaces.StateStore) *TaskStateService {
	return &TaskStateService{project: project, store: store}
}

// Snapshot returns the task graph and the state of every task. A task the runtime never
// moved is pending. The status of each task in the graph is the state of the store.
func (s *TaskStateService) Snapshot(ctx context.Context, demand string) (entities.TaskGraph, map[string]string, error) {
	graph, _, err := s.project.TaskGraph(ctx, demand)
	if err != nil {
		return entities.TaskGraph{}, nil, err
	}
	stored, err := s.store.States(ctx, EntityTask, demand)
	if err != nil {
		return entities.TaskGraph{}, nil, err
	}
	states := map[string]string{}
	for index, task := range graph.Tasks {
		states[task.ID] = policies.TaskPending
		if state, moved := stored[task.ID]; moved {
			states[task.ID] = state
		}
		graph.Tasks[index].Status = states[task.ID]
	}
	return graph, states, nil
}
