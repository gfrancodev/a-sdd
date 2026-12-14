package xmlstore

import (
	"context"
	"path"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	schemaCheckName    = "schema"
	wellFormedCheck    = "well-formed"
	taskDirectoryName  = "tasks"
	formatMarkdownBody = "markdown-xml"
)

// documentReader reads files of one storage.
type documentReader interface {
	Read(ctx context.Context, path string) ([]byte, error)
	List(ctx context.Context, pattern string) ([]string, error)
}

// CollectionResolver turns a collection and a scope into parsed documents.
type CollectionResolver struct {
	collections interfaces.CollectionRepository
	catalog     interfaces.SchemaCatalogRepository
	engine      interfaces.XMLEngine
	frontmatter interfaces.FrontmatterReader
	plugin      interfaces.ResourceStore
	project     interfaces.WorkspaceStore
	machine     interfaces.WorkspaceStore
}

// NewCollectionResolver creates the resolver.
func NewCollectionResolver(collections interfaces.CollectionRepository, catalog interfaces.SchemaCatalogRepository, engine interfaces.XMLEngine, frontmatter interfaces.FrontmatterReader, plugin interfaces.ResourceStore, project interfaces.WorkspaceStore, machine interfaces.WorkspaceStore) *CollectionResolver {
	return &CollectionResolver{collections: collections, catalog: catalog, engine: engine, frontmatter: frontmatter, plugin: plugin, project: project, machine: machine}
}

// Documents parses every document of a collection. Missing files are not an error.
func (r *CollectionResolver) Documents(ctx context.Context, collectionID string, scope entities.ScopeContext) ([]interfaces.XMLDocument, error) {
	collection, reader, prefix, err := r.locate(ctx, collectionID, scope)
	if err != nil {
		return nil, err
	}
	paths, err := reader.List(ctx, path.Join(prefix, collection.Pattern))
	if err != nil {
		return nil, err
	}
	documents := []interfaces.XMLDocument{}
	for _, location := range paths {
		document, err := r.parse(ctx, reader, location, collection.Format)
		if err != nil {
			return nil, err
		}
		documents = append(documents, document)
	}
	return documents, nil
}

// Validate checks every document of a collection against its schema.
func (r *CollectionResolver) Validate(ctx context.Context, collectionID string, scope entities.ScopeContext) (int, []entities.ValidationIssue, error) {
	collection, reader, prefix, err := r.locate(ctx, collectionID, scope)
	if err != nil {
		return 0, nil, err
	}
	paths, err := reader.List(ctx, path.Join(prefix, collection.Pattern))
	if err != nil {
		return 0, nil, err
	}
	catalog, err := r.catalog.Load(ctx)
	if err != nil {
		return 0, nil, err
	}
	issues := []entities.ValidationIssue{}
	for _, location := range paths {
		document, err := r.parse(ctx, reader, location, collection.Format)
		if err != nil {
			issues = append(issues, entities.NewBlockingIssue(wellFormedCheck, location, 0, err.Error()))
			continue
		}
		schemaPath, found := catalog.Resolve(document.RootName(), document.RootAttribute)
		if !found {
			issues = append(issues, entities.NewBlockingIssue(schemaCheckName, location, 0, "no schema is registered for root element "+document.RootName()))
			continue
		}
		schemaIssues, err := r.engine.ValidateSchema(ctx, document, schemaPath)
		if err != nil {
			return 0, nil, err
		}
		issues = append(issues, schemaIssues...)
	}
	return len(paths), issues, nil
}

func (r *CollectionResolver) locate(ctx context.Context, collectionID string, scope entities.ScopeContext) (entities.Collection, documentReader, string, error) {
	set, err := r.collections.Load(ctx)
	if err != nil {
		return entities.Collection{}, nil, "", err
	}
	collection, found := set.Find(collectionID)
	if !found {
		return entities.Collection{}, nil, "", domainerrors.New(domainerrors.CollectionUnknown, collectionID)
	}
	readers := map[entities.CollectionScope]documentReader{
		entities.ScopePlugin:  r.plugin,
		entities.ScopeMachine: r.machine,
		entities.ScopeProject: r.project,
		entities.ScopeDemand:  r.project,
		entities.ScopeTask:    r.project,
	}
	prefixes := map[entities.CollectionScope]string{
		entities.ScopeDemand: path.Join(demandsDirectory, scope.DemandID),
		entities.ScopeTask:   path.Join(demandsDirectory, scope.DemandID, taskDirectoryName, scope.TaskID),
	}
	return collection, readers[collection.Scope], prefixes[collection.Scope], nil
}

func (r *CollectionResolver) parse(ctx context.Context, reader documentReader, location string, format string) (interfaces.XMLDocument, error) {
	content, err := reader.Read(ctx, location)
	if err != nil {
		return nil, err
	}
	source := entities.DocumentSource{Label: location, Content: content}
	if format == formatMarkdownBody {
		_, body, err := r.frontmatter.Read(ctx, location, content)
		if err != nil {
			return nil, err
		}
		source = body
	}
	return r.engine.Parse(ctx, source)
}
