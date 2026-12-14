package xmlstore

import (
	"context"
	"path"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	specificationDecisionsName = "decisions.xml"
	specificationDraftStatus   = "draft"
	specificationStatusName    = "status"
	specificationStateRoot     = ".sdd"
)

// SpecificationRepository reads and writes the specification documents an agent authors.
type SpecificationRepository struct {
	documents specificationDocumentStore
}

// NewSpecificationRepository creates the repository over the state directory of a project.
func NewSpecificationRepository(project interfaces.WorkspaceStore, engine interfaces.XMLEngine, catalog interfaces.SchemaCatalogRepository) *SpecificationRepository {
	return &SpecificationRepository{documents: specificationDocumentStore{project: project, engine: engine, catalog: catalog}}
}

// MasterExists reports whether the demand has a master specification.
func (r *SpecificationRepository) MasterExists(ctx context.Context, demand string) bool {
	return r.documents.project.Exists(ctx, demandPath(demand, masterName))
}

// TaskSpecificationExists reports whether a task has a specification.
func (r *SpecificationRepository) TaskSpecificationExists(ctx context.Context, demand string, task string) bool {
	return r.documents.project.Exists(ctx, specificationTaskPath(demand, task))
}

// DecisionsExist reports whether the demand has a decision register.
func (r *SpecificationRepository) DecisionsExist(ctx context.Context, demand string) bool {
	return r.documents.project.Exists(ctx, demandPath(demand, specificationDecisionsName))
}

// SaveMaster writes a master specification after checking it against its schema.
func (r *SpecificationRepository) SaveMaster(ctx context.Context, demand string, content []byte) (string, error) {
	location := demandPath(demand, masterName)
	return specificationProjectPath(location), r.documents.write(ctx, location, content, domainerrors.TemplateInvalid)
}

// SaveTaskSpecification writes a task specification after checking it against its schema.
func (r *SpecificationRepository) SaveTaskSpecification(ctx context.Context, demand string, task string, content []byte) (string, error) {
	location := specificationTaskPath(demand, task)
	return specificationProjectPath(location), r.documents.write(ctx, location, content, domainerrors.TemplateInvalid)
}

// ReopenMaster marks an approved master specification as a draft again.
func (r *SpecificationRepository) ReopenMaster(ctx context.Context, demand string) error {
	location := demandPath(demand, masterName)
	content, err := r.documents.project.Read(ctx, location)
	if err != nil {
		return err
	}
	document, err := r.documents.engine.Parse(ctx, entities.DocumentSource{Label: location, Content: content})
	if err != nil {
		return err
	}
	if _, err := r.documents.engine.UpdateAttributes(ctx, document, interfaces.AttributeUpdate{Expression: specificationElement, Attribute: specificationStatusName, Value: specificationDraftStatus}); err != nil {
		return err
	}
	serialized, err := r.documents.engine.Serialize(ctx, document)
	if err != nil {
		return err
	}
	return r.documents.project.Write(ctx, location, serialized)
}

// Traceability reads the traceability matrix of a demand.
func (r *SpecificationRepository) Traceability(ctx context.Context, demand string) (entities.Traceability, bool, error) {
	model := specificationTraceabilityModel{}
	found, err := r.documents.load(ctx, demandPath(demand, traceabilityName), &model)
	if err != nil || !found {
		return entities.Traceability{}, false, err
	}
	traceability := entities.Traceability{Demand: model.Demand, GeneratedAt: model.GeneratedAt, Revision: model.Revision}
	for _, trace := range model.Traces {
		item := entities.Trace{Requirement: trace.Requirement, Status: trace.Status}
		for _, link := range trace.Links {
			item.Links = append(item.Links, entities.TraceLink{Kind: link.XMLName.Local, Ref: link.Ref, Status: link.Status})
		}
		traceability.Traces = append(traceability.Traces, item)
	}
	return traceability, true, nil
}

// AddTask writes a planned task into the task graph. The task joins the milestone it names,
// or the last milestone of a graph organized in milestones, or the tasks of the graph.
func (r *SpecificationRepository) AddTask(ctx context.Context, demand string, planned entities.PlannedTask) (string, error) {
	location := demandPath(demand, taskGraphName)
	model := specificationTaskGraphModel{Demand: demand, Version: documentVersion}
	if _, err := r.documents.load(ctx, location, &model); err != nil {
		return "", err
	}
	for index := range model.Tasks {
		model.Tasks[index] = specificationWithDependency(model.Tasks[index], planned)
	}
	for _, milestone := range model.Milestones {
		for index := range milestone.Tasks {
			milestone.Tasks[index] = specificationWithDependency(milestone.Tasks[index], planned)
		}
	}
	model = specificationPlace(model, planned.Task)
	return specificationProjectPath(location), r.documents.save(ctx, location, &model)
}

// specificationPlace puts a task in the milestone it names, in the last milestone when the
// graph has milestones and the task names none, or among the tasks of the graph.
func specificationPlace(model specificationTaskGraphModel, task entities.Task) specificationTaskGraphModel {
	target := len(model.Milestones) - 1
	for index, milestone := range model.Milestones {
		if milestone.ID == task.Milestone {
			target = index
		}
	}
	if target < 0 || (task.Milestone == "" && len(model.Tasks) > 0) {
		model.Tasks = append(model.Tasks, specificationTaskToModel(task))
		return model
	}
	model.Milestones[target].Tasks = append(model.Milestones[target].Tasks, specificationTaskToModel(task))
	return model
}

func specificationWithDependency(model specificationTaskModel, planned entities.PlannedTask) specificationTaskModel {
	for _, dependent := range planned.RequiredBy {
		if dependent != model.ID {
			continue
		}
		dependencies := specificationDependenciesModel{}
		if model.Dependencies != nil {
			dependencies = *model.Dependencies
		}
		dependencies.Items = append(dependencies.Items, specificationReferenceModel{ID: planned.Task.ID})
		model.Dependencies = &dependencies
	}
	return model
}

func specificationTaskToModel(task entities.Task) specificationTaskModel {
	model := specificationTaskModel{ID: task.ID, Status: task.Status, Priority: task.Priority, Title: task.Title, Objective: task.Objective, Deliverables: specificationDeliverablesModel{Items: task.Deliverables}}
	if !task.Required {
		optional := false
		model.Required = &optional
	}
	if len(task.Dependencies) > 0 {
		model.Dependencies = &specificationDependenciesModel{Items: specificationReferences(task.Dependencies)}
	}
	if len(task.Requirements) > 0 {
		model.Requirements = &specificationRequirementsModel{Items: specificationReferences(task.Requirements)}
	}
	if len(task.WriteScope) > 0 {
		model.WriteScope = &specificationWriteScopeModel{Paths: task.WriteScope}
	}
	return model
}

func specificationReferences(identifiers []string) []specificationReferenceModel {
	references := []specificationReferenceModel{}
	for _, identifier := range identifiers {
		references = append(references, specificationReferenceModel{ID: identifier})
	}
	return references
}

func specificationTaskPath(demand string, task string) string {
	return demandPath(demand, path.Join(taskDirectory, task, taskSpecificationName))
}

// specificationProjectPath returns the location of a document as seen from the project root.
func specificationProjectPath(location string) string {
	return path.Join(specificationStateRoot, location)
}
