package interfaces

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// SpecificationRenderer renders the skeleton of a specification from a template of the plugin.
type SpecificationRenderer interface {
	// Master renders the skeleton of a master specification.
	Master(ctx context.Context, draft entities.MasterSpecificationDraft) ([]byte, error)
	// Task renders the skeleton of a task specification.
	Task(ctx context.Context, draft entities.TaskSpecificationDraft) ([]byte, error)
}

// SpecificationRepository reads and writes the specification documents of a demand that
// the agent authors: the master specification, the task specifications and the plan.
type SpecificationRepository interface {
	// MasterExists reports whether the demand has a master specification.
	MasterExists(ctx context.Context, demand string) bool
	// TaskSpecificationExists reports whether a task has a specification.
	TaskSpecificationExists(ctx context.Context, demand string, task string) bool
	// DecisionsExist reports whether the demand has a decision register.
	DecisionsExist(ctx context.Context, demand string) bool
	// SaveMaster writes a master specification after checking it against its schema and returns where.
	SaveMaster(ctx context.Context, demand string, content []byte) (string, error)
	// SaveTaskSpecification writes a task specification after checking it against its schema and returns where.
	SaveTaskSpecification(ctx context.Context, demand string, task string, content []byte) (string, error)
	// ReopenMaster marks an approved master specification as a draft again.
	ReopenMaster(ctx context.Context, demand string) error
	// Traceability reads the traceability matrix of a demand.
	Traceability(ctx context.Context, demand string) (entities.Traceability, bool, error)
	// AddTask writes a planned task into the task graph, creating the graph when the demand
	// has none, and adds it as a dependency of the tasks that must wait for it.
	AddTask(ctx context.Context, demand string, planned entities.PlannedTask) (string, error)
}
