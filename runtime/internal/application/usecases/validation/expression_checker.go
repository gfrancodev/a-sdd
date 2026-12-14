package validation

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	expressionCheck     = "expressions"
	embeddedExpressions = `//query/expression/text() | //assert/@test | //reference-rules/target/@select | //reference-rules/rule/@select`
)

// ExpressionChecker compiles every XPath expression carried by the documents.
type ExpressionChecker struct {
	engine interfaces.XMLEngine
	query  services.DocumentQuery
}

// NewExpressionChecker creates the checker.
func NewExpressionChecker(engine interfaces.XMLEngine) *ExpressionChecker {
	return &ExpressionChecker{engine: engine, query: services.NewDocumentQuery(engine)}
}

// Name identifies the check.
func (c *ExpressionChecker) Name() string { return expressionCheck }

// Check compiles the embedded expressions.
func (c *ExpressionChecker) Check(ctx context.Context, set PluginDocumentSet, _ entities.CollectionSet) ([]entities.ValidationIssue, error) {
	issues := []entities.ValidationIssue{}
	for _, document := range set.Documents {
		items, err := c.query.Items(ctx, document.Document, embeddedExpressions)
		if err != nil {
			return nil, err
		}
		for _, item := range items {
			if err := c.engine.CheckExpression(ctx, item.Value); err != nil {
				issues = append(issues, entities.NewBlockingIssue(expressionCheck, document.Path, item.Line, err.Error()))
			}
		}
	}
	return issues, nil
}
