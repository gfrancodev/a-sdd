// Package studio reads what the studio shows besides the output of the other commands:
// the documents of the project and of the plugin, the vocabulary and the recent events.
package studio

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	maximumDocumentBytes = 2 << 20
	maximumEvents        = 500
	latestOnly           = -1
)

// ListDocumentsUseCase lists the documents the studio can open.
type ListDocumentsUseCase struct {
	repository interfaces.StudioRepository
}

// NewListDocumentsUseCase creates the use case.
func NewListDocumentsUseCase(repository interfaces.StudioRepository) *ListDocumentsUseCase {
	return &ListDocumentsUseCase{repository: repository}
}

// Execute lists the documents of a scope.
func (u *ListDocumentsUseCase) Execute(ctx context.Context, scope string) ([]entities.StudioDocument, error) {
	if scope != entities.StudioScopeProject && scope != entities.StudioScopePlugin {
		return nil, domainerrors.New(domainerrors.ArgumentInvalid, "the scope is project or plugin")
	}
	return u.repository.Documents(ctx, scope)
}

// ReadDocumentInput names one listed document.
type ReadDocumentInput struct {
	Scope string
	Path  string
}

// DocumentContent is one document as the studio may show it.
type DocumentContent struct {
	Document entities.StudioDocument
	Content  string
}

// ReadDocumentUseCase returns one document with every secret redacted.
type ReadDocumentUseCase struct {
	repository interfaces.StudioRepository
	evidence   *services.EvidenceService
}

// NewReadDocumentUseCase creates the use case.
func NewReadDocumentUseCase(repository interfaces.StudioRepository, evidence *services.EvidenceService) *ReadDocumentUseCase {
	return &ReadDocumentUseCase{repository: repository, evidence: evidence}
}

// Execute locates the document among the listed ones, reads it and redacts it.
func (u *ReadDocumentUseCase) Execute(ctx context.Context, input ReadDocumentInput) (DocumentContent, error) {
	document, err := u.locate(ctx, input)
	if err != nil {
		return DocumentContent{}, err
	}
	content, err := u.read(ctx, document)
	if err != nil {
		return DocumentContent{}, err
	}
	return u.redact(ctx, document, content)
}

// locate accepts only a path the listing returned, so no request reaches another file.
func (u *ReadDocumentUseCase) locate(ctx context.Context, input ReadDocumentInput) (entities.StudioDocument, error) {
	if input.Scope != entities.StudioScopeProject && input.Scope != entities.StudioScopePlugin {
		return entities.StudioDocument{}, domainerrors.New(domainerrors.ArgumentInvalid, "the scope is project or plugin")
	}
	documents, err := u.repository.Documents(ctx, input.Scope)
	if err != nil {
		return entities.StudioDocument{}, err
	}
	for _, document := range documents {
		if document.Path == input.Path {
			return document, nil
		}
	}
	return entities.StudioDocument{}, domainerrors.New(domainerrors.StudioDocumentNotFound, input.Path)
}

func (u *ReadDocumentUseCase) read(ctx context.Context, document entities.StudioDocument) ([]byte, error) {
	content, err := u.repository.Content(ctx, document)
	if err != nil {
		return nil, err
	}
	if len(content) > maximumDocumentBytes {
		return nil, domainerrors.New(domainerrors.StudioDocumentTooLarge, document.Path)
	}
	return content, nil
}

func (u *ReadDocumentUseCase) redact(ctx context.Context, document entities.StudioDocument, content []byte) (DocumentContent, error) {
	firewall, err := u.evidence.Firewall(ctx)
	if err != nil {
		return DocumentContent{}, err
	}
	return DocumentContent{Document: document, Content: firewall.Redact(string(content))}, nil
}

// ReadGlossaryUseCase returns the vocabulary of the plugin.
type ReadGlossaryUseCase struct {
	repository interfaces.StudioRepository
}

// NewReadGlossaryUseCase creates the use case.
func NewReadGlossaryUseCase(repository interfaces.StudioRepository) *ReadGlossaryUseCase {
	return &ReadGlossaryUseCase{repository: repository}
}

// Execute reads the glossary.
func (u *ReadGlossaryUseCase) Execute(ctx context.Context) (entities.Glossary, error) {
	return u.repository.Glossary(ctx)
}

// ListRenderersUseCase returns the renderer registry.
type ListRenderersUseCase struct {
	repository interfaces.StudioRepository
}

// NewListRenderersUseCase creates the use case.
func NewListRenderersUseCase(repository interfaces.StudioRepository) *ListRenderersUseCase {
	return &ListRenderersUseCase{repository: repository}
}

// Execute reads the registry.
func (u *ListRenderersUseCase) Execute(ctx context.Context) (entities.StudioRenderers, error) {
	return u.repository.Renderers(ctx)
}

// ListEventsUseCase returns the lifecycle events recorded after a sequence.
type ListEventsUseCase struct {
	store interfaces.StateStore
}

// NewListEventsUseCase creates the use case.
func NewListEventsUseCase(store interfaces.StateStore) *ListEventsUseCase {
	return &ListEventsUseCase{store: store}
}

// Execute returns the events after a sequence, oldest first. A negative sequence returns only
// the newest event, which is how a reader finds where to start.
func (u *ListEventsUseCase) Execute(ctx context.Context, after int64) ([]entities.EventRecord, error) {
	limit := maximumEvents
	if after <= latestOnly {
		limit = 1
	}
	recent, err := u.store.Events(ctx, "", limit)
	if err != nil {
		return nil, err
	}
	events := []entities.EventRecord{}
	for index := len(recent) - 1; index >= 0; index-- {
		if recent[index].Sequence > after {
			events = append(events, recent[index])
		}
	}
	return events, nil
}
