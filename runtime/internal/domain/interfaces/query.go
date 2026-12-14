package interfaces

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// QueryRegistryRepository loads the registry of named queries of the plugin.
type QueryRegistryRepository interface {
	// Load returns every registered query.
	Load(ctx context.Context) (entities.QueryRegistry, error)
}

// QueryExpressionInspector analyses an XPath expression without evaluating it.
// It exists beside the XML engine because the engine only tells whether an expression compiles.
type QueryExpressionInspector interface {
	// Inspect compiles the expression and returns the functions it references and its free variables.
	Inspect(ctx context.Context, expression string) (entities.QueryExpressionProfile, error)
	// LimitReached reports whether an evaluation failed because it passed the operation limit.
	LimitReached(err error) bool
}

// QueryActiveDemand names the demand a scoped collection is read for.
type QueryActiveDemand interface {
	// Active returns the demand named, or the active one when none is named.
	Active(ctx context.Context, named string) (string, error)
}

// QueryRunner evaluates one expression over a declared collection under the query policy:
// the expression is checked first, values are bound as variables and the result is bounded.
type QueryRunner interface {
	// Run returns the bounded result of the request over the documents of its collection.
	Run(ctx context.Context, request entities.QueryRequest) (entities.QueryResult, error)
	// RunDocuments returns the bounded result of the request over documents the caller
	// already read from the collection the request names.
	RunDocuments(ctx context.Context, request entities.QueryRequest, documents []XMLDocument) (entities.QueryResult, error)
}
