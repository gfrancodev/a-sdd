package validation

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	assertionCheck      = "assertions"
	assertionsDirectory = "semantic/assertions/"
	assertionsExtension = ".sch"
)

// AssertionChecker compiles every Schematron file and applies the one named after the root element of each document.
type AssertionChecker struct {
	engine interfaces.XMLEngine
}

// NewAssertionChecker creates the checker.
func NewAssertionChecker(engine interfaces.XMLEngine) *AssertionChecker {
	return &AssertionChecker{engine: engine}
}

// Name identifies the check.
func (c *AssertionChecker) Name() string { return assertionCheck }

// Check validates the assertion files and the documents they apply to.
func (c *AssertionChecker) Check(ctx context.Context, set PluginDocumentSet, _ entities.CollectionSet) ([]entities.ValidationIssue, error) {
	issues := []entities.ValidationIssue{}
	for _, file := range set.FilesWithFormat(policies.FormatAssertions) {
		if err := c.engine.CheckAssertions(ctx, file.Path); err != nil {
			issues = append(issues, entities.NewBlockingIssue(assertionCheck, file.Path, 0, err.Error()))
		}
	}
	if len(issues) > 0 {
		return issues, nil
	}
	for _, document := range set.Documents {
		assertionsPath := assertionsDirectory + document.Document.RootName() + assertionsExtension
		if !set.HasFile(assertionsPath) {
			continue
		}
		found, err := c.engine.ValidateAssertions(ctx, document.Document, assertionsPath)
		if err != nil {
			issues = append(issues, entities.NewBlockingIssue(assertionCheck, document.Path, 0, err.Error()))
			continue
		}
		issues = append(issues, found...)
	}
	return issues, nil
}
