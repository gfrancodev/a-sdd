package xmlstore

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// specificationDocumentStore reads the documents of a project into models and writes them
// only after they pass the schema the catalog binds to their root element.
type specificationDocumentStore struct {
	project interfaces.WorkspaceStore
	engine  interfaces.XMLEngine
	catalog interfaces.SchemaCatalogRepository
}

// load decodes a document into a model and reports whether the document exists.
func (s specificationDocumentStore) load(ctx context.Context, location string, model xmlModel) (bool, error) {
	if !s.project.Exists(ctx, location) {
		return false, nil
	}
	content, err := s.project.Read(ctx, location)
	if err != nil {
		return false, err
	}
	return true, decodeContent(location, content, model)
}

// save encodes a model and writes it when it is valid.
func (s specificationDocumentStore) save(ctx context.Context, location string, model xmlModel) error {
	content, err := encodeDocument(location, model)
	if err != nil {
		return err
	}
	return s.write(ctx, location, content, domainerrors.DocumentInvalid)
}

// write refuses content that is not a valid document of its kind, so the runtime never
// leaves an invalid document behind.
func (s specificationDocumentStore) write(ctx context.Context, location string, content []byte, failure domainerrors.Identifier) error {
	document, err := s.engine.Parse(ctx, entities.DocumentSource{Label: location, Content: content})
	if err != nil {
		return domainerrors.Wrap(failure, err, location+": "+err.Error())
	}
	catalog, err := s.catalog.Load(ctx)
	if err != nil {
		return err
	}
	schema, bound := catalog.Resolve(document.RootName(), document.RootAttribute)
	if !bound {
		return domainerrors.New(failure, location+": no schema is bound to the root element "+document.RootName())
	}
	issues, err := s.engine.ValidateSchema(ctx, document, schema)
	if err != nil {
		return err
	}
	for _, issue := range issues {
		if issue.Severity == entities.IssueBlocking {
			return domainerrors.New(failure, location+": "+issue.Message)
		}
	}
	return s.project.Write(ctx, location, content)
}
