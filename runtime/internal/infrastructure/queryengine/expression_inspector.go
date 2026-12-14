// Package queryengine holds the adapters of the query context: the registry of named queries
// and the static inspection of XPath expressions.
package queryengine

import (
	"context"
	"errors"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/lestrrat-go/helium/xpath3"
)

// HeliumExpressionInspector compiles an XPath 3.1 expression with the helium toolkit and
// reads its static references. Nothing is evaluated.
type HeliumExpressionInspector struct{}

// NewHeliumExpressionInspector creates the inspector.
func NewHeliumExpressionInspector() *HeliumExpressionInspector {
	return &HeliumExpressionInspector{}
}

// Inspect returns the functions the expression references, with their resolved namespace,
// and the variables it reads without binding them itself.
func (*HeliumExpressionInspector) Inspect(_ context.Context, expression string) (entities.QueryExpressionProfile, error) {
	compiled, err := xpath3.NewCompiler().Compile(expression)
	if err != nil {
		return entities.QueryExpressionProfile{}, domainerrors.Wrap(domainerrors.XMLExpressionInvalid, err, err.Error())
	}
	references := compiled.StaticReferences(nil)
	profile := entities.QueryExpressionProfile{
		Functions:     make([]entities.QueryFunctionReference, 0, len(references.FunctionNames)),
		FreeVariables: append([]string{}, references.FreeVariables...),
	}
	for _, function := range references.FunctionNames {
		profile.Functions = append(profile.Functions, entities.QueryFunctionReference{
			Namespace: function.URI,
			Name:      function.Name,
			Arity:     function.Arity,
			Standard:  xpath3.StandardFunctionAcceptsArity(function.URI, function.Name, function.Arity),
		})
	}
	return profile, nil
}

// LimitReached reports whether an evaluation failed because it passed the operation limit.
func (*HeliumExpressionInspector) LimitReached(err error) bool {
	return errors.Is(err, xpath3.ErrOpLimit)
}
