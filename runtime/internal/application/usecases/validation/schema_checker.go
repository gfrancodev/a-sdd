package validation

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const schemaCheck = "schema"

// SchemaChecker compiles every schema and validates every document against the schema of its root element.
type SchemaChecker struct {
	engine  interfaces.XMLEngine
	catalog interfaces.SchemaCatalogRepository
}

// NewSchemaChecker creates the checker.
func NewSchemaChecker(engine interfaces.XMLEngine, catalog interfaces.SchemaCatalogRepository) *SchemaChecker {
	return &SchemaChecker{engine: engine, catalog: catalog}
}

// Name identifies the check.
func (c *SchemaChecker) Name() string { return schemaCheck }

// Check validates schemas and documents.
func (c *SchemaChecker) Check(ctx context.Context, set PluginDocumentSet, _ entities.CollectionSet) ([]entities.ValidationIssue, error) {
	catalog, err := c.catalog.Load(ctx)
	if err != nil {
		return nil, err
	}
	issues := []entities.ValidationIssue{}
	for _, file := range set.FilesWithFormat(policies.FormatSchema) {
		if err := c.engine.CheckSchema(ctx, file.Path); err != nil {
			issues = append(issues, entities.NewBlockingIssue(schemaCheck, file.Path, 0, err.Error()))
		}
	}
	for _, document := range set.Documents {
		schemaPath, found := catalog.Resolve(document.Document.RootName(), document.Document.RootAttribute)
		if !found {
			issues = append(issues, entities.NewBlockingIssue(schemaCheck, document.Path, 0, "no schema is registered for root element "+document.Document.RootName()))
			continue
		}
		schemaIssues, err := c.engine.ValidateSchema(ctx, document.Document, schemaPath)
		if err != nil {
			issues = append(issues, entities.NewBlockingIssue(schemaCheck, document.Path, 0, err.Error()))
			continue
		}
		issues = append(issues, schemaIssues...)
	}
	return issues, nil
}
