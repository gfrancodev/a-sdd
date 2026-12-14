package xmlstore

import (
	"context"
	"fmt"
	"path"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	recordCheckpointDirectory = "checkpoints"
	recordCheckpointPattern   = "checkpoints/*.xml"
	recordCheckpointFormat    = "%06d.xml"
	recordChangesName         = "changes.xml"
	recordDebtName            = "debt.xml"
	recordKnowledgeDirectory  = "knowledge"
	recordKnowledgePattern    = "knowledge/*.xml"
	recordKnowledgePrefix     = "knowledge."
	recordDocumentExtension   = ".xml"
)

// CheckpointRepository keeps the checkpoints of a demand, one document per checkpoint.
type CheckpointRepository struct {
	documents specificationDocumentStore
}

// NewCheckpointRepository creates the repository over the state directory of a project.
func NewCheckpointRepository(project interfaces.WorkspaceStore, engine interfaces.XMLEngine, catalog interfaces.SchemaCatalogRepository) *CheckpointRepository {
	return &CheckpointRepository{documents: specificationDocumentStore{project: project, engine: engine, catalog: catalog}}
}

// Latest returns the checkpoint with the highest sequence of a demand.
func (r *CheckpointRepository) Latest(ctx context.Context, demand string) (entities.Checkpoint, bool, error) {
	locations, err := r.documents.project.List(ctx, demandPath(demand, recordCheckpointPattern))
	if err != nil || len(locations) == 0 {
		return entities.Checkpoint{}, false, err
	}
	model := recordCheckpointModel{}
	if _, err := r.documents.load(ctx, locations[len(locations)-1], &model); err != nil {
		return entities.Checkpoint{}, false, err
	}
	checkpoint := entities.Checkpoint{
		Demand: model.Demand, Sequence: model.Sequence, State: model.State, Workflow: model.Workflow, Phase: model.Phase, Revision: model.Revision,
		CreatedAt: model.CreatedAt, Harness: model.Harness, NextAction: strings.TrimSpace(model.NextAction), OpenTasks: model.OpenTasks,
		OpenDecisions: model.OpenDecisions, OpenQuestions: model.OpenQuestions, LastEvidence: model.LastEvidence, Notes: model.Notes,
	}
	for _, task := range model.Tasks {
		checkpoint.Tasks = append(checkpoint.Tasks, entities.CheckpointTask{ID: task.ID, State: task.State})
	}
	for _, lease := range model.Leases {
		checkpoint.Leases = append(checkpoint.Leases, entities.CheckpointLease{Task: lease.Task, Owner: lease.Owner, ExpiresAt: lease.ExpiresAt})
	}
	return checkpoint, true, nil
}

// Save writes a checkpoint under its sequence number.
func (r *CheckpointRepository) Save(ctx context.Context, checkpoint entities.Checkpoint) (string, error) {
	model := recordCheckpointModel{
		Demand: checkpoint.Demand, Version: documentVersion, Sequence: checkpoint.Sequence, State: checkpoint.State, Workflow: checkpoint.Workflow, Phase: checkpoint.Phase,
		Revision: checkpoint.Revision, CreatedAt: checkpoint.CreatedAt, Harness: checkpoint.Harness, NextAction: checkpoint.NextAction, OpenTasks: checkpoint.OpenTasks,
		OpenDecisions: checkpoint.OpenDecisions, OpenQuestions: checkpoint.OpenQuestions, LastEvidence: checkpoint.LastEvidence, Notes: checkpoint.Notes,
	}
	for _, task := range checkpoint.Tasks {
		model.Tasks = append(model.Tasks, recordCheckpointTaskModel{ID: task.ID, State: task.State})
	}
	for _, lease := range checkpoint.Leases {
		model.Leases = append(model.Leases, recordCheckpointLeaseModel{Task: lease.Task, Owner: lease.Owner, ExpiresAt: lease.ExpiresAt})
	}
	location := demandPath(checkpoint.Demand, path.Join(recordCheckpointDirectory, fmt.Sprintf(recordCheckpointFormat, checkpoint.Sequence)))
	return specificationProjectPath(location), r.documents.save(ctx, location, &model)
}

// ChangeRegisterRepository keeps the change control register of a demand.
type ChangeRegisterRepository struct {
	documents specificationDocumentStore
}

// NewChangeRegisterRepository creates the repository over the state directory of a project.
func NewChangeRegisterRepository(project interfaces.WorkspaceStore, engine interfaces.XMLEngine, catalog interfaces.SchemaCatalogRepository) *ChangeRegisterRepository {
	return &ChangeRegisterRepository{documents: specificationDocumentStore{project: project, engine: engine, catalog: catalog}}
}

// Register reads the register. A demand without one has an empty register.
func (r *ChangeRegisterRepository) Register(ctx context.Context, demand string) (entities.ChangeRegister, error) {
	model := recordChangeRegisterModel{}
	if _, err := r.documents.load(ctx, demandPath(demand, recordChangesName), &model); err != nil {
		return entities.ChangeRegister{}, err
	}
	register := entities.ChangeRegister{Demand: demand, Changes: []entities.ChangeRecord{}}
	for _, change := range model.Changes {
		register.Changes = append(register.Changes, entities.ChangeRecord{
			ID: change.ID, Type: change.Type, Status: change.Status, Authority: change.Authority, CreatedAt: change.CreatedAt,
			Description: strings.TrimSpace(change.Description), Impact: strings.TrimSpace(change.Impact), Resolution: strings.TrimSpace(change.Resolution),
		})
	}
	return register, nil
}

// Save writes the register.
func (r *ChangeRegisterRepository) Save(ctx context.Context, register entities.ChangeRegister) (string, error) {
	model := recordChangeRegisterModel{Demand: register.Demand, Version: documentVersion}
	for _, change := range register.Changes {
		model.Changes = append(model.Changes, recordChangeModel{ID: change.ID, Type: change.Type, Status: change.Status, Authority: change.Authority, CreatedAt: change.CreatedAt, Description: change.Description, Impact: change.Impact, Resolution: change.Resolution})
	}
	location := demandPath(register.Demand, recordChangesName)
	return specificationProjectPath(location), r.documents.save(ctx, location, &model)
}

// DebtRegisterRepository keeps the technical debt register of a demand.
type DebtRegisterRepository struct {
	documents specificationDocumentStore
}

// NewDebtRegisterRepository creates the repository over the state directory of a project.
func NewDebtRegisterRepository(project interfaces.WorkspaceStore, engine interfaces.XMLEngine, catalog interfaces.SchemaCatalogRepository) *DebtRegisterRepository {
	return &DebtRegisterRepository{documents: specificationDocumentStore{project: project, engine: engine, catalog: catalog}}
}

// Register reads the register. A demand without one has an empty register.
func (r *DebtRegisterRepository) Register(ctx context.Context, demand string) (entities.DebtRegister, error) {
	model := recordDebtRegisterModel{}
	if _, err := r.documents.load(ctx, demandPath(demand, recordDebtName), &model); err != nil {
		return entities.DebtRegister{}, err
	}
	register := entities.DebtRegister{Demand: demand, Items: []entities.DebtItem{}}
	for _, item := range model.Items {
		register.Items = append(register.Items, entities.DebtItem{
			ID: item.ID, Severity: item.Severity, Origin: item.Origin, Demand: item.Demand, Status: item.Status,
			Description: strings.TrimSpace(item.Description), Locations: item.Locations, Remediation: strings.TrimSpace(item.Remediation),
		})
	}
	return register, nil
}

// Save writes the register.
func (r *DebtRegisterRepository) Save(ctx context.Context, register entities.DebtRegister) (string, error) {
	model := recordDebtRegisterModel{Version: documentVersion}
	for _, item := range register.Items {
		model.Items = append(model.Items, recordDebtModel{ID: item.ID, Severity: item.Severity, Origin: item.Origin, Demand: item.Demand, Status: item.Status, Description: item.Description, Locations: item.Locations, Remediation: item.Remediation})
	}
	location := demandPath(register.Demand, recordDebtName)
	return specificationProjectPath(location), r.documents.save(ctx, location, &model)
}

// KnowledgeRepository keeps what was learned about a project, one document per domain.
type KnowledgeRepository struct {
	documents specificationDocumentStore
}

// NewKnowledgeRepository creates the repository over the state directory of a project.
func NewKnowledgeRepository(project interfaces.WorkspaceStore, engine interfaces.XMLEngine, catalog interfaces.SchemaCatalogRepository) *KnowledgeRepository {
	return &KnowledgeRepository{documents: specificationDocumentStore{project: project, engine: engine, catalog: catalog}}
}

// Base reads the entries of one domain. A domain without a document is empty.
func (r *KnowledgeRepository) Base(ctx context.Context, domain string) (entities.KnowledgeBase, error) {
	return r.read(ctx, recordKnowledgePath(domain), domain)
}

// Bases reads every domain of the project, ordered by name.
func (r *KnowledgeRepository) Bases(ctx context.Context) ([]entities.KnowledgeBase, error) {
	locations, err := r.documents.project.List(ctx, recordKnowledgePattern)
	if err != nil {
		return nil, err
	}
	bases := []entities.KnowledgeBase{}
	for _, location := range locations {
		base, err := r.read(ctx, location, strings.TrimSuffix(path.Base(location), recordDocumentExtension))
		if err != nil {
			return nil, err
		}
		bases = append(bases, base)
	}
	return bases, nil
}

// Save writes the entries of one domain.
func (r *KnowledgeRepository) Save(ctx context.Context, base entities.KnowledgeBase) (string, error) {
	model := recordKnowledgeModel{ID: recordKnowledgePrefix + base.Domain, Version: documentVersion, Domain: base.Domain}
	for _, entry := range base.Entries {
		model.Entries = append(model.Entries, recordKnowledgeEntryModel{ID: entry.ID, Title: entry.Title, Source: entry.Source, Confidence: entry.Confidence, Text: entry.Text})
	}
	location := recordKnowledgePath(base.Domain)
	return specificationProjectPath(location), r.documents.save(ctx, location, &model)
}

func (r *KnowledgeRepository) read(ctx context.Context, location string, domain string) (entities.KnowledgeBase, error) {
	model := recordKnowledgeModel{Domain: domain}
	if _, err := r.documents.load(ctx, location, &model); err != nil {
		return entities.KnowledgeBase{}, err
	}
	base := entities.KnowledgeBase{Domain: model.Domain, Entries: []entities.KnowledgeEntry{}}
	for _, entry := range model.Entries {
		base.Entries = append(base.Entries, entities.KnowledgeEntry{ID: entry.ID, Domain: model.Domain, Title: entry.Title, Source: entry.Source, Confidence: entry.Confidence, Text: strings.TrimSpace(entry.Text)})
	}
	return base, nil
}

func recordKnowledgePath(domain string) string {
	return path.Join(recordKnowledgeDirectory, domain+recordDocumentExtension)
}
