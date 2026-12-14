package policies

import (
	"strings"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

func standard(name string, arity int) entities.QueryFunctionReference {
	return entities.QueryFunctionReference{Namespace: queryNamespaceFunctions, Name: name, Arity: arity, Standard: true}
}

func TestQueryExpressionGuardSize(t *testing.T) {
	guard := QueryExpressionGuard{}
	limits := DefaultQueryLimits()
	if err := guard.Size("//task", limits); err != nil {
		t.Fatalf("a short expression must pass: %v", err)
	}
	for name, expression := range map[string]string{"empty": "  ", "long": strings.Repeat("/a", limits.ExpressionLength)} {
		if err := guard.Size(expression, limits); !domainerrors.Is(err, domainerrors.QueryExpressionUnsafe) {
			t.Errorf("%s expression must be refused, got %v", name, err)
		}
	}
}

func TestQueryExpressionGuardFunctions(t *testing.T) {
	guard := QueryExpressionGuard{}
	allowed := entities.QueryExpressionProfile{Functions: []entities.QueryFunctionReference{
		standard("count", 1), standard("distinct-values", 1), standard("concat", 3), standard("tokenize", 2),
		{Namespace: queryNamespaceMath, Name: "pi", Arity: 0, Standard: true},
		{Namespace: queryNamespaceSchema, Name: "integer", Arity: 1, Standard: true},
	}}
	if err := guard.Functions(allowed); err != nil {
		t.Fatalf("standard functions must pass: %v", err)
	}
	forbidden := []string{"doc", "doc-available", "document", "collection", "uri-collection", "unparsed-text", "unparsed-text-available", "unparsed-text-lines", "json-doc", "environment-variable", "available-environment-variables", "load-xquery-module", "transform", "function-lookup", "parse-xml", "parse-xml-fragment", "put", "trace", "random-number-generator"}
	for _, name := range forbidden {
		profile := entities.QueryExpressionProfile{Functions: []entities.QueryFunctionReference{standard("count", 1), standard(name, 1)}}
		if err := guard.Functions(profile); !domainerrors.Is(err, domainerrors.QueryExpressionUnsafe) {
			t.Errorf("function %s must be refused, got %v", name, err)
		}
	}
	extension := entities.QueryExpressionProfile{Functions: []entities.QueryFunctionReference{{Namespace: "http://example.org/extension", Name: "run", Arity: 1}}}
	if err := guard.Functions(extension); !domainerrors.Is(err, domainerrors.QueryExpressionUnsafe) {
		t.Errorf("an extension function must be refused, got %v", err)
	}
	unprefixed := entities.QueryExpressionProfile{Functions: []entities.QueryFunctionReference{{Namespace: "", Name: "run", Arity: 1}}}
	if err := guard.Functions(unprefixed); !domainerrors.Is(err, domainerrors.QueryExpressionUnsafe) {
		t.Errorf("a function of an unknown prefix must be refused, got %v", err)
	}
	unknown := entities.QueryExpressionProfile{Functions: []entities.QueryFunctionReference{{Namespace: queryNamespaceFunctions, Name: "no-such-function", Arity: 1}}}
	if err := guard.Functions(unknown); !domainerrors.Is(err, domainerrors.QueryExpressionUnsafe) {
		t.Errorf("a function the standard library does not have must be refused, got %v", err)
	}
}

func TestQueryExpressionGuardVariables(t *testing.T) {
	guard := QueryExpressionGuard{}
	profile := entities.QueryExpressionProfile{FreeVariables: []string{"task", "workflows"}}
	if err := guard.Variables(profile, []string{"task", "workflows", "unused"}); err != nil {
		t.Fatalf("bound variables must pass: %v", err)
	}
	err := guard.Variables(profile, []string{"task"})
	if !domainerrors.Is(err, domainerrors.QueryParameterInvalid) {
		t.Fatalf("an unbound variable must be refused, got %v", err)
	}
	if !strings.Contains(err.Error(), "$workflows") {
		t.Fatalf("the error must name the variable, got %v", err)
	}
}
