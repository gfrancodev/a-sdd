package policies

import (
	"sort"
	"strconv"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

const (
	queryNamespaceFunctions = "http://www.w3.org/2005/xpath-functions"
	queryNamespaceMath      = "http://www.w3.org/2005/xpath-functions/math"
	queryNamespaceMap       = "http://www.w3.org/2005/xpath-functions/map"
	queryNamespaceArray     = "http://www.w3.org/2005/xpath-functions/array"
	queryNamespaceSchema    = "http://www.w3.org/2001/XMLSchema"
)

var queryAllowedNamespaces = map[string]bool{
	queryNamespaceFunctions: true,
	queryNamespaceMath:      true,
	queryNamespaceMap:       true,
	queryNamespaceArray:     true,
	queryNamespaceSchema:    true,
}

// queryForbiddenFunctions lists the standard functions a query may never call, with the reason.
// They read documents, text, the environment or code from outside the collection, look a
// function up by a computed name, or build new documents in memory.
var queryForbiddenFunctions = map[string]string{
	"doc":                             "reads a document outside the collection",
	"doc-available":                   "probes a document outside the collection",
	"document":                        "reads a document outside the collection",
	"collection":                      "reads a collection the registry does not declare",
	"uri-collection":                  "reads a collection the registry does not declare",
	"unparsed-text":                   "reads a file outside the collection",
	"unparsed-text-available":         "probes a file outside the collection",
	"unparsed-text-lines":             "reads a file outside the collection",
	"json-doc":                        "reads a file outside the collection",
	"environment-variable":            "reads the environment of the process",
	"available-environment-variables": "reads the environment of the process",
	"load-xquery-module":              "loads code from outside the query",
	"transform":                       "runs a stylesheet from outside the query",
	"function-lookup":                 "calls a function chosen at run time",
	"parse-xml":                       "builds a document outside the collection",
	"parse-xml-fragment":              "builds a document outside the collection",
	"put":                             "writes a document",
	"trace":                           "writes to the diagnostic stream",
	"random-number-generator":         "makes the result differ between runs",
}

// QueryExpressionGuard decides, before anything runs, whether an expression may be evaluated.
type QueryExpressionGuard struct{}

// Size refuses an expression that is empty or longer than the policy allows. It runs before
// the expression is compiled.
func (QueryExpressionGuard) Size(expression string, limits QueryLimits) error {
	if strings.TrimSpace(expression) == "" {
		return domainerrors.New(domainerrors.QueryExpressionUnsafe, "the expression is empty")
	}
	if len(expression) > limits.ExpressionLength {
		return domainerrors.New(domainerrors.QueryExpressionUnsafe, "the expression is longer than "+strconv.Itoa(limits.ExpressionLength)+" bytes")
	}
	return nil
}

// Functions refuses an expression that calls or names a function outside the standard
// library, or a standard function that leaves the collection.
func (QueryExpressionGuard) Functions(profile entities.QueryExpressionProfile) error {
	for _, function := range profile.Functions {
		if !queryAllowedNamespaces[function.Namespace] {
			return domainerrors.New(domainerrors.QueryExpressionUnsafe, "function "+function.Name+" is an extension function, only the standard library is allowed")
		}
		reason, forbidden := queryForbiddenFunctions[function.Name]
		if forbidden && function.Namespace == queryNamespaceFunctions {
			return domainerrors.New(domainerrors.QueryExpressionUnsafe, "function "+function.Name+" "+reason)
		}
		if !function.Standard {
			return domainerrors.New(domainerrors.QueryExpressionUnsafe, "function "+function.Name+" with "+strconv.Itoa(function.Arity)+" arguments is not in the standard library")
		}
	}
	return nil
}

// Variables refuses an expression that reads a variable nobody binds.
func (QueryExpressionGuard) Variables(profile entities.QueryExpressionProfile, bound []string) error {
	known := map[string]bool{}
	for _, name := range bound {
		known[name] = true
	}
	missing := []string{}
	for _, name := range profile.FreeVariables {
		if !known[name] {
			missing = append(missing, "$"+name)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	sort.Strings(missing)
	return domainerrors.New(domainerrors.QueryParameterInvalid, "the expression reads "+strings.Join(missing, ", ")+" and no parameter binds it")
}
