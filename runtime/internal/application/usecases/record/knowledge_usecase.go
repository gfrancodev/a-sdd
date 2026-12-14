package record

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/factories"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const initializeFirst = "run asdd init"

// AddKnowledgeInput states a durable fact about the project learned during work.
type AddKnowledgeInput struct {
	Domain     string
	ID         string
	Title      string
	Text       string
	Source     string
	Confidence string
}

// KnowledgeRecorded is a knowledge entry and where it was written.
type KnowledgeRecorded struct {
	Entry entities.KnowledgeEntry
	Path  string
}

// AddKnowledgeUseCase records a durable fact about the project in its knowledge base, so
// that later demands start from it instead of discovering it again.
type AddKnowledgeUseCase struct {
	project   interfaces.ProjectRepository
	evidence  *services.EvidenceService
	knowledge interfaces.KnowledgeRepository
	rules     policies.KnowledgeRules
	factory   factories.KnowledgeFactory
}

// NewAddKnowledgeUseCase creates the use case.
func NewAddKnowledgeUseCase(project interfaces.ProjectRepository, evidence *services.EvidenceService, knowledge interfaces.KnowledgeRepository) *AddKnowledgeUseCase {
	return &AddKnowledgeUseCase{project: project, evidence: evidence, knowledge: knowledge}
}

// Execute records the entry.
func (u *AddKnowledgeUseCase) Execute(ctx context.Context, input AddKnowledgeInput) (KnowledgeRecorded, error) {
	entry, err := u.describe(ctx, input)
	if err != nil {
		return KnowledgeRecorded{}, err
	}
	base, err := u.append(ctx, entry)
	if err != nil {
		return KnowledgeRecorded{}, err
	}
	location, err := u.knowledge.Save(ctx, base)
	return KnowledgeRecorded{Entry: entry, Path: location}, err
}

func (u *AddKnowledgeUseCase) describe(ctx context.Context, input AddKnowledgeInput) (entities.KnowledgeEntry, error) {
	if !u.project.Initialized(ctx) {
		return entities.KnowledgeEntry{}, domainerrors.New(domainerrors.ProjectNotInitialized, initializeFirst)
	}
	firewall, err := u.evidence.Firewall(ctx)
	if err != nil {
		return entities.KnowledgeEntry{}, err
	}
	return u.factory.Entry(entities.KnowledgeEntry{Domain: input.Domain, ID: input.ID, Title: firewall.Redact(input.Title), Text: firewall.Redact(input.Text), Source: input.Source, Confidence: input.Confidence}), nil
}

func (u *AddKnowledgeUseCase) append(ctx context.Context, entry entities.KnowledgeEntry) (entities.KnowledgeBase, error) {
	base, err := u.knowledge.Base(ctx, entry.Domain)
	if err != nil {
		return entities.KnowledgeBase{}, err
	}
	return u.rules.Add(base, entry)
}

// ListKnowledgeInput selects one domain or, when empty, every domain.
type ListKnowledgeInput struct {
	Domain string
}

// ListKnowledgeUseCase reads the knowledge base of the project.
type ListKnowledgeUseCase struct {
	knowledge interfaces.KnowledgeRepository
	factory   factories.KnowledgeFactory
}

// NewListKnowledgeUseCase creates the use case.
func NewListKnowledgeUseCase(knowledge interfaces.KnowledgeRepository) *ListKnowledgeUseCase {
	return &ListKnowledgeUseCase{knowledge: knowledge}
}

// Execute returns the entries of one domain or of every domain.
func (u *ListKnowledgeUseCase) Execute(ctx context.Context, input ListKnowledgeInput) ([]entities.KnowledgeBase, error) {
	if input.Domain == "" {
		return u.knowledge.Bases(ctx)
	}
	base, err := u.knowledge.Base(ctx, u.factory.Domain(input.Domain))
	return []entities.KnowledgeBase{base}, err
}
