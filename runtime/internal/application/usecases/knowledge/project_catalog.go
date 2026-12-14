package knowledge

import (
	"context"
	"sort"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	demandDocumentsPattern = "demands/*/*.xml"
	demandSegment          = 1
	demandSegments         = 3
	pathSeparator          = "/"
)

// ProjectCatalog derives the search entries of a project from the documents its declared
// collections hold: the project documents and the documents of every demand.
type ProjectCatalog struct {
	collections interfaces.CollectionRepository
	documents   interfaces.CollectionDocuments
	project     interfaces.WorkspaceStore
	engine      interfaces.XMLEngine
}

// NewProjectCatalog creates the catalog.
func NewProjectCatalog(collections interfaces.CollectionRepository, documents interfaces.CollectionDocuments, project interfaces.WorkspaceStore, engine interfaces.XMLEngine) *ProjectCatalog {
	return &ProjectCatalog{collections: collections, documents: documents, project: project, engine: engine}
}

// Entries returns one entry per project document and one per record inside it. A project
// without state gives no entry.
func (c *ProjectCatalog) Entries(ctx context.Context) ([]entities.IndexEntry, error) {
	set, err := c.collections.Load(ctx)
	if err != nil {
		return nil, err
	}
	scopes := map[entities.CollectionScope][]entities.ScopeContext{
		entities.ScopeProject: {{}},
		entities.ScopeDemand:  c.demands(ctx),
	}
	seen := map[string]bool{}
	entries := []entities.IndexEntry{}
	for _, collection := range set.Collections {
		for _, scope := range scopes[collection.Scope] {
			documents, err := c.documents.Documents(ctx, collection.ID, scope)
			if err != nil {
				return nil, err
			}
			found, err := c.describe(ctx, documents, seen)
			if err != nil {
				return nil, err
			}
			entries = append(entries, found...)
		}
	}
	return entries, nil
}

// demands returns the scope of every demand that has a document.
func (c *ProjectCatalog) demands(ctx context.Context) []entities.ScopeContext {
	paths, err := c.project.List(ctx, demandDocumentsPattern)
	if err != nil {
		return []entities.ScopeContext{}
	}
	seen := map[string]bool{}
	identifiers := []string{}
	for _, path := range paths {
		segments := strings.Split(path, pathSeparator)
		if len(segments) != demandSegments || seen[segments[demandSegment]] {
			continue
		}
		if !(policies.QueryParameterBinder{}).Record(segments[demandSegment]) {
			continue
		}
		seen[segments[demandSegment]] = true
		identifiers = append(identifiers, segments[demandSegment])
	}
	sort.Strings(identifiers)
	scopes := make([]entities.ScopeContext, 0, len(identifiers))
	for _, identifier := range identifiers {
		scopes = append(scopes, entities.ScopeContext{DemandID: identifier})
	}
	return scopes
}

// describe returns the entries of the documents no other collection already gave.
func (c *ProjectCatalog) describe(ctx context.Context, documents []interfaces.XMLDocument, seen map[string]bool) ([]entities.IndexEntry, error) {
	entries := []entities.IndexEntry{}
	for _, document := range documents {
		if seen[document.Label()] {
			continue
		}
		seen[document.Label()] = true
		title, summary, err := describeDocument(ctx, c.engine, document)
		if err != nil {
			return nil, err
		}
		identifier, _ := document.RootAttribute(attributeID)
		entries = append(entries, entities.IndexEntry{
			ID:      firstText(identifier, document.Label()),
			Kind:    document.RootName(),
			Title:   title,
			Summary: shorten(summary, summaryLength),
			Path:    policies.QueryPaths{}.Display(entities.ScopeProject, document.Label()),
			Line:    1,
			Scope:   entities.IndexScopeProject,
			Level:   entities.IndexLevelDocument,
		})
		records, err := recordEntries(ctx, c.engine, document, entities.ScopeProject, entities.IndexScopeProject)
		if err != nil {
			return nil, err
		}
		entries = append(entries, records...)
	}
	return entries, nil
}
