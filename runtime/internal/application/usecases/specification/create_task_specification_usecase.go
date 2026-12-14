package specification

import (
	"context"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/factories"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	masterFirst        = "write the master specification first with asdd spec new master"
	taskAlreadyWritten = "edit the document, or record a specification correction with asdd change add: "
	noneStated         = "none"
)

// CreateTaskSpecificationInput selects the task whose specification is started.
type CreateTaskSpecificationInput struct {
	Demand string
	Task   string
}

// taskSpecificationSubject is a task located with the master specification it belongs to.
type taskSpecificationSubject struct {
	demand  string
	task    entities.Task
	outline entities.SpecificationOutline
}

// CreateTaskSpecificationUseCase writes the skeleton of the specification of one task,
// filled from the task graph and from the master specification. It never overwrites one.
type CreateTaskSpecificationUseCase struct {
	flow           *services.DemandFlowService
	project        interfaces.ProjectRepository
	specifications interfaces.SpecificationRepository
	renderer       interfaces.SpecificationRenderer
	factory        factories.SpecificationFactory
}

// NewCreateTaskSpecificationUseCase creates the use case.
func NewCreateTaskSpecificationUseCase(flow *services.DemandFlowService, project interfaces.ProjectRepository, specifications interfaces.SpecificationRepository, renderer interfaces.SpecificationRenderer) *CreateTaskSpecificationUseCase {
	return &CreateTaskSpecificationUseCase{flow: flow, project: project, specifications: specifications, renderer: renderer}
}

// Execute writes the skeleton and tells where it is and what is left to fill.
func (u *CreateTaskSpecificationUseCase) Execute(ctx context.Context, input CreateTaskSpecificationInput) (entities.SpecificationSkeleton, error) {
	subject, err := u.locate(ctx, input)
	if err != nil {
		return entities.SpecificationSkeleton{}, err
	}
	draft, err := u.draft(ctx, subject)
	if err != nil {
		return entities.SpecificationSkeleton{}, err
	}
	content, err := u.renderer.Task(ctx, draft)
	if err != nil {
		return entities.SpecificationSkeleton{}, err
	}
	return u.write(ctx, draft, content)
}

func (u *CreateTaskSpecificationUseCase) locate(ctx context.Context, input CreateTaskSpecificationInput) (taskSpecificationSubject, error) {
	id, err := u.flow.Active(ctx, input.Demand)
	if err != nil {
		return taskSpecificationSubject{}, err
	}
	graph, _, err := u.project.TaskGraph(ctx, id)
	if err != nil {
		return taskSpecificationSubject{}, err
	}
	task, planned := graph.Task(input.Task)
	if !planned {
		return taskSpecificationSubject{}, domainerrors.New(domainerrors.TaskNotFound, input.Task)
	}
	outline, specified, err := u.project.Specification(ctx, id)
	if err != nil {
		return taskSpecificationSubject{}, err
	}
	if !specified {
		return taskSpecificationSubject{}, domainerrors.New(domainerrors.SpecificationMissing, masterFirst)
	}
	if u.specifications.TaskSpecificationExists(ctx, id, task.ID) {
		return taskSpecificationSubject{}, domainerrors.New(domainerrors.SpecificationExists, taskAlreadyWritten+task.ID)
	}
	return taskSpecificationSubject{demand: id, task: task, outline: outline}, nil
}

func (u *CreateTaskSpecificationUseCase) draft(ctx context.Context, subject taskSpecificationSubject) (entities.TaskSpecificationDraft, error) {
	criteria, err := u.project.Criteria(ctx, subject.demand, "")
	if err != nil {
		return entities.TaskSpecificationDraft{}, err
	}
	return u.factory.TaskDraft(subject.demand, subject.task, subject.outline.ID, criteria), nil
}

func (u *CreateTaskSpecificationUseCase) write(ctx context.Context, draft entities.TaskSpecificationDraft, content []byte) (entities.SpecificationSkeleton, error) {
	location, err := u.specifications.SaveTaskSpecification(ctx, draft.Demand, draft.Task, content)
	if err != nil {
		return entities.SpecificationSkeleton{}, err
	}
	criteria := []string{}
	for _, criterion := range draft.Criteria {
		criteria = append(criteria, criterion.ID)
	}
	return entities.SpecificationSkeleton{
		Kind: kindTask, ID: draft.ID, Demand: draft.Demand, Task: draft.Task, Path: location, Markers: countMarkers(content),
		Prefills: []string{
			"parent specification " + draft.Parent + ", title and objective of " + draft.Task,
			"dependencies: " + listed(draft.Dependencies),
			"requirements: " + listed(draft.Requirements),
			"write scope: " + listed(draft.WriteScope),
			"acceptance criteria: " + listed(criteria),
		},
	}, nil
}

func listed(values []string) string {
	if len(values) == 0 {
		return noneStated
	}
	return strings.Join(values, prefillSeparator)
}
