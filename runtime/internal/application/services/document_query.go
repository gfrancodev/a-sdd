// Package services holds application services shared by use cases.
package services

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// DocumentQuery evaluates fixed XPath expressions over one document.
type DocumentQuery struct {
	engine interfaces.XMLEngine
}

// NewDocumentQuery creates the service.
func NewDocumentQuery(engine interfaces.XMLEngine) DocumentQuery {
	return DocumentQuery{engine: engine}
}

// Items returns the items selected by the expression.
func (q DocumentQuery) Items(ctx context.Context, document interfaces.XMLDocument, expression string) ([]entities.XMLItem, error) {
	return q.engine.Evaluate(ctx, interfaces.XPathRequest{Expression: expression, Context: document})
}

// Values returns the string value of every item selected by the expression.
func (q DocumentQuery) Values(ctx context.Context, document interfaces.XMLDocument, expression string) ([]string, error) {
	items, err := q.Items(ctx, document, expression)
	if err != nil {
		return nil, err
	}
	values := make([]string, 0, len(items))
	for _, item := range items {
		values = append(values, item.Value)
	}
	return values, nil
}
