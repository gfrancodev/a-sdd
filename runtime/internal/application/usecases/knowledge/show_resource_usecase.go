package knowledge

import (
	"context"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	locationRecord     = "record"
	locationCollection = "collection"
	locationDocument   = "document"

	wholeExpression = "/*"
	partsExpression = "/*/*"
	textKind        = "text"
)

// ShowResourceInput names a resource by reference and, optionally, the fragment wanted.
type ShowResourceInput struct {
	Reference  string
	Expression string
	Demand     string
	Task       string
	Limit      int
}

// resourceLocation is where a reference was found.
type resourceLocation struct {
	kind       string
	queries    []entities.QueryDefinition
	collection entities.Collection
	path       string
}

type resourceResolver func(context.Context, entities.KnowledgeReference) (resourceLocation, bool, error)

type resourceReader func(context.Context, resourceLocation, entities.KnowledgeReference, ShowResourceInput) (entities.KnowledgeResourceView, error)

// ShowResourceUseCase returns a document or a record of the semantic base by reference: a
// typed reference such as gate:task.verification, a collection, an identifier of the index
// or a path of the plugin. What does not fit the byte limit comes back as an outline.
type ShowResourceUseCase struct {
	registry    interfaces.QueryRegistryRepository
	collections interfaces.CollectionRepository
	resolver    interfaces.CollectionDocuments
	index       interfaces.IndexDocumentRepository
	generator   *IndexGenerator
	documents   *PluginDocuments
	engine      interfaces.XMLEngine
	runner      interfaces.QueryRunner
	limits      policies.QueryLimits
}

// NewShowResourceUseCase creates the use case.
func NewShowResourceUseCase(registry interfaces.QueryRegistryRepository, collections interfaces.CollectionRepository, resolver interfaces.CollectionDocuments, index interfaces.IndexDocumentRepository, generator *IndexGenerator, documents *PluginDocuments, engine interfaces.XMLEngine, runner interfaces.QueryRunner, limits policies.QueryLimits) *ShowResourceUseCase {
	return &ShowResourceUseCase{registry: registry, collections: collections, resolver: resolver, index: index, generator: generator, documents: documents, engine: engine, runner: runner, limits: limits}
}

// Execute parses the reference, finds what it names and reads it within the limits.
func (u *ShowResourceUseCase) Execute(ctx context.Context, input ShowResourceInput) (entities.KnowledgeResourceView, error) {
	reference, err := u.parse(input)
	if err != nil {
		return entities.KnowledgeResourceView{}, err
	}
	location, err := u.resolve(ctx, reference)
	if err != nil {
		return entities.KnowledgeResourceView{}, err
	}
	return u.read(ctx, location, reference, input)
}

func (*ShowResourceUseCase) parse(input ShowResourceInput) (entities.KnowledgeReference, error) {
	reference := policies.IndexReferences{}.Parse(input.Reference)
	if reference.Text == "" {
		return entities.KnowledgeReference{}, domainerrors.New(domainerrors.ArgumentInvalid, "give a reference: a collection, an index identifier, a path of the plugin or TYPE:ID")
	}
	return reference, nil
}

// resolve tries each way a reference can name something, the most specific first.
func (u *ShowResourceUseCase) resolve(ctx context.Context, reference entities.KnowledgeReference) (resourceLocation, error) {
	for _, resolver := range []resourceResolver{u.typed, u.collection, u.indexed, u.path} {
		location, found, err := resolver(ctx, reference)
		if err != nil {
			return resourceLocation{}, err
		}
		if found {
			return location, nil
		}
	}
	registry, err := u.registry.Load(ctx)
	if err != nil {
		return resourceLocation{}, err
	}
	types := strings.Join(policies.IndexReferences{}.Types(registry), ", ")
	return resourceLocation{}, domainerrors.New(domainerrors.ResourceNotFound, reference.Text+": give a collection, an index identifier, a path of the plugin or TYPE:ID where TYPE is one of "+types)
}

func (u *ShowResourceUseCase) read(ctx context.Context, location resourceLocation, reference entities.KnowledgeReference, input ShowResourceInput) (entities.KnowledgeResourceView, error) {
	readers := map[string]resourceReader{
		locationRecord:     u.readRecord,
		locationCollection: u.readCollection,
		locationDocument:   u.readDocument,
	}
	return readers[location.kind](ctx, location, reference, input)
}

// typed resolves TYPE:ID through the registered queries tagged as references.
func (u *ShowResourceUseCase) typed(ctx context.Context, reference entities.KnowledgeReference) (resourceLocation, bool, error) {
	if !reference.Typed() {
		return resourceLocation{}, false, nil
	}
	registry, err := u.registry.Load(ctx)
	if err != nil {
		return resourceLocation{}, false, err
	}
	queries := policies.IndexReferences{}.Queries(registry, reference.Type)
	return resourceLocation{kind: locationRecord, queries: queries}, len(queries) > 0, nil
}

func (u *ShowResourceUseCase) collection(ctx context.Context, reference entities.KnowledgeReference) (resourceLocation, bool, error) {
	set, err := u.collections.Load(ctx)
	if err != nil {
		return resourceLocation{}, false, err
	}
	collection, found := set.Find(reference.Text)
	if collection.ID == policies.IndexSourcesCollection {
		return resourceLocation{}, false, nil
	}
	return resourceLocation{kind: locationCollection, collection: collection}, found, nil
}

// indexed resolves an identifier of the index. It reads the committed index file and falls
// back to the index the sources give when the plugin has none.
func (u *ShowResourceUseCase) indexed(ctx context.Context, reference entities.KnowledgeReference) (resourceLocation, bool, error) {
	if reference.Text == (policies.IndexLayout{}).Identifier(policies.IndexPath) && u.documents.Exists(ctx, policies.IndexPath) {
		return resourceLocation{kind: locationDocument, path: policies.IndexPath}, true, nil
	}
	_, resources, found, err := u.index.Read(ctx)
	if err != nil || !found {
		resources, err = u.generator.Resources(ctx)
	}
	if err != nil {
		return resourceLocation{}, false, err
	}
	for _, resource := range resources {
		if resource.ID == reference.Text {
			return resourceLocation{kind: locationDocument, path: resource.Path}, true, nil
		}
	}
	return resourceLocation{}, false, nil
}

func (u *ShowResourceUseCase) path(ctx context.Context, reference entities.KnowledgeReference) (resourceLocation, bool, error) {
	declared, err := u.documents.Declared(ctx, reference.Text)
	if err != nil {
		return resourceLocation{}, false, err
	}
	return resourceLocation{kind: locationDocument, path: reference.Text}, declared, nil
}

// readRecord runs the reference queries of the type in registry order and returns the first
// record found.
func (u *ShowResourceUseCase) readRecord(ctx context.Context, location resourceLocation, reference entities.KnowledgeReference, input ShowResourceInput) (entities.KnowledgeResourceView, error) {
	if input.Expression != "" {
		return entities.KnowledgeResourceView{}, domainerrors.New(domainerrors.ArgumentInvalid, reference.Text+" already names one record: --xpath applies to a collection or a document")
	}
	references := policies.IndexReferences{}
	for _, query := range location.queries {
		parameter, declared := references.Parameter(query)
		if !declared {
			continue
		}
		variables, err := policies.QueryParameterBinder{}.Bind(query.Parameters, map[string]string{parameter: reference.ID}, u.limits)
		if domainerrors.Is(err, domainerrors.QueryParameterInvalid) {
			continue
		}
		if err != nil {
			return entities.KnowledgeResourceView{}, err
		}
		result, err := u.runner.Run(ctx, entities.QueryRequest{
			Query:      query.ID,
			Collection: query.Collection,
			Scope:      entities.QueryScope{Demand: input.Demand, Task: input.Task},
			Expression: query.Expression,
			Variables:  variables,
			Bindings:   query.Bindings,
			Declared:   query.Limit,
			Requested:  input.Limit,
		})
		if err != nil {
			return entities.KnowledgeResourceView{}, err
		}
		if len(result.Items) > 0 {
			return entities.KnowledgeResourceView{Reference: reference.Text, Resolution: "query " + query.ID, Mode: entities.KnowledgeModeFragment, DocumentBytes: u.documentBytes(ctx, result), Result: result}, nil
		}
	}
	return entities.KnowledgeResourceView{}, domainerrors.New(domainerrors.ResourceNotFound, reference.Text+": no "+reference.Type+" has this identifier")
}

// readCollection returns the fragment asked of a collection, or its documents when they fit
// the limits, or their outline.
func (u *ShowResourceUseCase) readCollection(ctx context.Context, location resourceLocation, reference entities.KnowledgeReference, input ShowResourceInput) (entities.KnowledgeResourceView, error) {
	request := entities.QueryRequest{
		Collection: location.collection.ID,
		Scope:      entities.QueryScope{Demand: input.Demand, Task: input.Task},
		Expression: firstText(input.Expression, wholeExpression),
		Requested:  input.Limit,
	}
	result, err := u.runner.Run(ctx, request)
	if err != nil {
		return entities.KnowledgeResourceView{}, err
	}
	view := entities.KnowledgeResourceView{Reference: reference.Text, Resolution: "collection " + location.collection.ID, Mode: entities.KnowledgeModeFragment, Result: result}
	if input.Expression != "" {
		return view, nil
	}
	view.Mode = entities.KnowledgeModeDocument
	view.DocumentBytes = result.Bytes
	if !result.Truncated {
		return view, nil
	}
	documents, err := u.resolver.Documents(ctx, location.collection.ID, entities.ScopeContext{DemandID: result.Demand, TaskID: result.Task})
	if err != nil {
		return entities.KnowledgeResourceView{}, err
	}
	return u.outline(ctx, view, documents, location.collection.Scope)
}

// readDocument returns the fragment asked of one plugin file, or the file when it fits the
// limits, or its outline.
func (u *ShowResourceUseCase) readDocument(ctx context.Context, location resourceLocation, reference entities.KnowledgeReference, input ShowResourceInput) (entities.KnowledgeResourceView, error) {
	source, err := u.documents.Load(ctx, location.path)
	if err != nil {
		return entities.KnowledgeResourceView{}, err
	}
	view := entities.KnowledgeResourceView{Reference: reference.Text, Resolution: "document " + location.path, Mode: entities.KnowledgeModeFragment, DocumentBytes: source.Bytes}
	if source.Document == nil && input.Expression != "" {
		return entities.KnowledgeResourceView{}, domainerrors.New(domainerrors.ArgumentInvalid, location.path+" is not an XML document: --xpath does not apply")
	}
	if source.Document == nil {
		return u.text(view, source), nil
	}
	documents := []interfaces.XMLDocument{source.Document}
	view.Result, err = u.runner.RunDocuments(ctx, entities.QueryRequest{
		Collection: sourceCollection(location.path),
		Expression: firstText(input.Expression, wholeExpression),
		Requested:  input.Limit,
	}, documents)
	if err != nil {
		return entities.KnowledgeResourceView{}, err
	}
	if input.Expression != "" {
		return view, nil
	}
	view.Mode = entities.KnowledgeModeDocument
	if !view.Result.Truncated {
		return view, nil
	}
	return u.outline(ctx, view, documents, entities.ScopePlugin)
}

// outline replaces a content that passed the limits by the list of its parts: the parts of
// the document when there is one, the documents when there are several.
func (u *ShowResourceUseCase) outline(ctx context.Context, view entities.KnowledgeResourceView, documents []interfaces.XMLDocument, scope entities.CollectionScope) (entities.KnowledgeResourceView, error) {
	expression := partsExpression
	view.Mode = entities.KnowledgeModeOutline
	if len(documents) > 1 {
		expression = wholeExpression
		view.Mode = entities.KnowledgeModeListing
	}
	view.Outline = []entities.KnowledgeOutlineEntry{}
	total := 0
	for _, document := range documents {
		items, err := u.engine.Evaluate(ctx, interfaces.XPathRequest{Expression: expression, Context: document})
		if err != nil {
			return entities.KnowledgeResourceView{}, err
		}
		for _, item := range items {
			identifier, _ := item.Attribute(attributeID)
			name, _ := item.Attribute(attributeName)
			total += len(item.Markup)
			if len(view.Outline) < u.limits.MaximumItems {
				view.Outline = append(view.Outline, entities.KnowledgeOutlineEntry{Path: policies.QueryPaths{}.Display(scope, item.Source), Name: item.Name, ID: firstText(identifier, name), Line: item.Line, Bytes: len(item.Markup)})
			}
		}
	}
	if view.DocumentBytes < total {
		view.DocumentBytes = total
	}
	view.Result.Items = []entities.QueryItem{}
	view.Result.Bytes = 0
	return view, nil
}

// text returns a plugin file that is not XML as bounded text.
func (u *ShowResourceUseCase) text(view entities.KnowledgeResourceView, source PluginSource) entities.KnowledgeResourceView {
	content := cutText(string(source.Content), u.limits.MaximumBytes)
	view.Mode = entities.KnowledgeModeText
	view.Result = entities.QueryResult{
		Collection: policies.IndexSourcesCollection,
		Scope:      entities.ScopePlugin,
		Documents:  1,
		Items:      []entities.QueryItem{{Collection: policies.IndexSourcesCollection, Path: source.Path, Line: 1, Kind: textKind, Value: content, Bytes: len(content), Truncated: len(content) < source.Bytes}},
		Bytes:      len(content),
		Limit:      1,
		Truncated:  len(content) < source.Bytes,
	}
	return view
}

// documentBytes returns the size of the plugin file a fragment came from, zero when the
// items come from several files or from outside the plugin.
func (u *ShowResourceUseCase) documentBytes(ctx context.Context, result entities.QueryResult) int {
	if result.Scope != entities.ScopePlugin || len(result.Items) == 0 {
		return 0
	}
	path := result.Items[0].Path
	for _, item := range result.Items {
		if item.Path != path {
			return 0
		}
	}
	source, err := u.documents.Load(ctx, path)
	if err != nil {
		return 0
	}
	return source.Bytes
}

// sourceCollection names the collection a plugin file is read from.
func sourceCollection(path string) string {
	if path == policies.IndexPath {
		return policies.IndexCollection
	}
	return policies.IndexSourcesCollection
}
