// Package query holds the query engine and the use cases that run registered and ad hoc queries.
package query

import (
	"context"
	"strconv"
	"time"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	itemKindElement  = "element"
	itemKindDocument = "document"

	windowPrefix = "subsequence(("
	windowMiddle = "), 1, "
	windowSuffix = ")"
)

// markupKinds are the node kinds whose value is their serialized markup.
var markupKinds = map[string]bool{
	itemKindElement:  true,
	itemKindDocument: true,
}

// Engine is the query engine. It reads only collections the registry declares, refuses an
// expression that could leave them before running it, binds every value as a variable,
// bounds the evaluation in time and operations and bounds the result in items and bytes.
type Engine struct {
	collections interfaces.CollectionRepository
	documents   interfaces.CollectionDocuments
	xml         interfaces.XMLEngine
	inspector   interfaces.QueryExpressionInspector
	demands     interfaces.QueryActiveDemand
	limits      policies.QueryLimits
}

// NewEngine creates the query engine.
func NewEngine(collections interfaces.CollectionRepository, documents interfaces.CollectionDocuments, xml interfaces.XMLEngine, inspector interfaces.QueryExpressionInspector, demands interfaces.QueryActiveDemand, limits policies.QueryLimits) *Engine {
	return &Engine{collections: collections, documents: documents, xml: xml, inspector: inspector, demands: demands, limits: limits}
}

// Run checks the expression, resolves the collection, evaluates and returns the bounded result.
func (e *Engine) Run(ctx context.Context, request entities.QueryRequest) (entities.QueryResult, error) {
	target, err := e.prepare(ctx, request)
	if err != nil {
		return entities.QueryResult{}, err
	}
	documents, err := e.documents.Documents(ctx, target.Collection.ID, target.Context)
	if err != nil {
		return entities.QueryResult{}, err
	}
	return e.answer(ctx, request, target, documents)
}

// RunDocuments does the same over documents the caller already read from the collection of
// the request, for a collection whose files are read one at a time.
func (e *Engine) RunDocuments(ctx context.Context, request entities.QueryRequest, documents []interfaces.XMLDocument) (entities.QueryResult, error) {
	target, err := e.prepare(ctx, request)
	if err != nil {
		return entities.QueryResult{}, err
	}
	return e.answer(ctx, request, target, documents)
}

// prepare refuses an unsafe expression and resolves the collection. Nothing is read before it.
func (e *Engine) prepare(ctx context.Context, request entities.QueryRequest) (entities.QueryTarget, error) {
	if err := e.admit(ctx, request); err != nil {
		return entities.QueryTarget{}, err
	}
	return e.locate(ctx, request)
}

// answer evaluates the expression over the documents and bounds what it found.
func (e *Engine) answer(ctx context.Context, request entities.QueryRequest, target entities.QueryTarget, documents []interfaces.XMLDocument) (entities.QueryResult, error) {
	bounds := entities.QueryBounds{Items: e.limits.Items(request.Declared, request.Requested), Bytes: e.limits.MaximumBytes}
	evaluation, err := e.evaluate(ctx, request, target, documents, bounds)
	if err != nil {
		return entities.QueryResult{}, err
	}
	return e.bound(request, evaluation, bounds), nil
}

// admit refuses the expression before anything is read: size, syntax, functions and variables.
func (e *Engine) admit(ctx context.Context, request entities.QueryRequest) error {
	guard := policies.QueryExpressionGuard{}
	if err := guard.Size(request.Expression, e.limits); err != nil {
		return err
	}
	profile, err := e.inspector.Inspect(ctx, request.Expression)
	if err != nil {
		return err
	}
	if err := guard.Functions(profile); err != nil {
		return err
	}
	return guard.Variables(profile, variableNames(request))
}

// locate finds the collection in the registry and the demand and task its documents belong to.
func (e *Engine) locate(ctx context.Context, request entities.QueryRequest) (entities.QueryTarget, error) {
	set, err := e.collections.Load(ctx)
	if err != nil {
		return entities.QueryTarget{}, err
	}
	collection, found := set.Find(request.Collection)
	if !found {
		return entities.QueryTarget{}, domainerrors.New(domainerrors.CollectionUnknown, request.Collection)
	}
	scopes := []entities.CollectionScope{collection.Scope}
	for _, binding := range request.Bindings {
		bound, declared := set.Find(binding.Collection)
		if !declared {
			return entities.QueryTarget{}, domainerrors.New(domainerrors.CollectionUnknown, binding.Collection)
		}
		scopes = append(scopes, bound.Scope)
	}
	target := entities.QueryTarget{Collection: collection}
	if !needs(scopes, entities.ScopeDemand) && !needs(scopes, entities.ScopeTask) {
		return target, nil
	}
	demand, err := e.demand(ctx, request)
	if err != nil {
		return entities.QueryTarget{}, err
	}
	target.Context.DemandID = demand
	if !needs(scopes, entities.ScopeTask) {
		return target, nil
	}
	if !(policies.QueryParameterBinder{}).Record(request.Scope.Task) {
		return entities.QueryTarget{}, domainerrors.New(domainerrors.QueryScopeUnresolved, "collection "+request.Collection+" is read for one task: pass --task with a task identifier such as TASK-001")
	}
	target.Context.TaskID = request.Scope.Task
	return target, nil
}

// evaluate runs the expression once per document, inside the time limit,
// and stops as soon as one item more than the result may carry was collected.
func (e *Engine) evaluate(ctx context.Context, request entities.QueryRequest, target entities.QueryTarget, documents []interfaces.XMLDocument, bounds entities.QueryBounds) (entities.QueryEvaluation, error) {
	bound := map[string][]interfaces.XMLDocument{}
	for _, binding := range request.Bindings {
		related, err := e.documents.Documents(ctx, binding.Collection, target.Context)
		if err != nil {
			return entities.QueryEvaluation{}, err
		}
		bound[binding.Variable] = related
	}
	deadline, cancel := context.WithTimeout(ctx, e.limits.Timeout)
	defer cancel()
	evaluation := entities.QueryEvaluation{Target: target, Documents: len(documents), Items: []entities.QueryItem{}, Exhausted: true}
	for _, document := range documents {
		missing := bounds.Items + 1 - len(evaluation.Items)
		if missing <= 0 {
			evaluation.Exhausted = false
			return evaluation, nil
		}
		found, err := e.xml.Evaluate(deadline, interfaces.XPathRequest{
			Expression:     window(request.Expression, missing),
			Context:        document,
			Texts:          request.Variables,
			Documents:      bound,
			OperationLimit: e.limits.Operations,
		})
		if err != nil {
			return entities.QueryEvaluation{}, e.failure(deadline, err)
		}
		evaluation.Items = append(evaluation.Items, queryItems(target.Collection, found)...)
	}
	evaluation.Exhausted = len(evaluation.Items) <= bounds.Items
	return evaluation, nil
}

// bound cuts the evaluation to the limits and builds the result.
func (e *Engine) bound(request entities.QueryRequest, evaluation entities.QueryEvaluation, bounds entities.QueryBounds) entities.QueryResult {
	items, size, truncation := policies.QueryResultLimiter{}.Apply(evaluation.Items, evaluation.Exhausted, bounds)
	return entities.QueryResult{
		Query:      request.Query,
		Collection: evaluation.Target.Collection.ID,
		Scope:      evaluation.Target.Collection.Scope,
		Demand:     evaluation.Target.Context.DemandID,
		Task:       evaluation.Target.Context.TaskID,
		Documents:  evaluation.Documents,
		Items:      items,
		Bytes:      size,
		Limit:      bounds.Items,
		Truncated:  truncation != "",
		Truncation: truncation,
	}
}

// demand returns the demand named in the request, or the active demand of the project.
func (e *Engine) demand(ctx context.Context, request entities.QueryRequest) (string, error) {
	named := request.Scope.Demand
	if named != "" && !(policies.QueryParameterBinder{}).Record(named) {
		return "", domainerrors.New(domainerrors.QueryScopeUnresolved, "the demand must be an identifier such as DEMAND-001")
	}
	if named != "" {
		return named, nil
	}
	active, err := e.demands.Active(ctx, named)
	if err != nil {
		return "", domainerrors.Wrap(domainerrors.QueryScopeUnresolved, err, "collection "+request.Collection+" is read for one demand and none is active: pass --demand")
	}
	return active, nil
}

// failure names the limit an evaluation passed, or returns the error of the engine.
func (e *Engine) failure(deadline context.Context, err error) error {
	if deadline.Err() != nil {
		return domainerrors.Wrap(domainerrors.QueryLimitExceeded, err, "the evaluation passed the time limit of "+e.limits.Timeout.Round(time.Millisecond).String())
	}
	if e.inspector.LimitReached(err) {
		return domainerrors.Wrap(domainerrors.QueryLimitExceeded, err, "the evaluation passed the limit of "+strconv.Itoa(e.limits.Operations)+" operations")
	}
	return err
}

// window wraps an expression the guard already accepted so that the engine materializes no
// more items than the result can still carry. The count is a number the runtime computed.
func window(expression string, count int) string {
	return windowPrefix + expression + windowMiddle + strconv.Itoa(count) + windowSuffix
}

func variableNames(request entities.QueryRequest) []string {
	names := make([]string, 0, len(request.Variables)+len(request.Bindings))
	for name := range request.Variables {
		names = append(names, name)
	}
	for _, binding := range request.Bindings {
		names = append(names, binding.Variable)
	}
	return names
}

func needs(scopes []entities.CollectionScope, wanted entities.CollectionScope) bool {
	for _, scope := range scopes {
		if scope == wanted {
			return true
		}
	}
	return false
}

func queryItems(collection entities.Collection, found []entities.XMLItem) []entities.QueryItem {
	items := make([]entities.QueryItem, 0, len(found))
	for _, item := range found {
		value := item.Value
		if markupKinds[item.Kind] {
			value = item.Markup
		}
		items = append(items, entities.QueryItem{
			Collection: collection.ID,
			Path:       policies.QueryPaths{}.Display(collection.Scope, item.Source),
			Line:       item.Line,
			Kind:       item.Kind,
			Name:       item.Name,
			Value:      value,
			Bytes:      len(value),
		})
	}
	return items
}
