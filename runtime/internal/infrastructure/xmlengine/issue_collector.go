package xmlengine

import (
	"context"
	"errors"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/lestrrat-go/helium/schematron"
	"github.com/lestrrat-go/helium/xsd"
)

// issueCollector receives the errors of a compiler or validator and turns them into issues.
type issueCollector struct {
	check      string
	path       string
	lineOffset int
	issues     []entities.ValidationIssue
}

func newIssueCollector(check string, path string, lineOffset int) *issueCollector {
	return &issueCollector{check: check, path: path, lineOffset: lineOffset, issues: []entities.ValidationIssue{}}
}

// Handle implements helium.ErrorHandler.
func (c *issueCollector) Handle(_ context.Context, err error) {
	c.issues = append(c.issues, entities.ValidationIssue{
		Check:    c.check,
		Severity: entities.IssueBlocking,
		Path:     c.path,
		Line:     c.line(err),
		Message:  c.message(err),
	})
}

func (c *issueCollector) line(err error) int {
	var schemaError *xsd.ValidationError
	if errors.As(err, &schemaError) {
		return schemaError.Line + c.lineOffset
	}
	var assertionError *schematron.ValidationError
	if errors.As(err, &assertionError) {
		return assertionError.Line + c.lineOffset
	}
	return 0
}

func (c *issueCollector) message(err error) string {
	var schemaError *xsd.ValidationError
	if errors.As(err, &schemaError) {
		return schemaError.Message
	}
	var assertionError *schematron.ValidationError
	if errors.As(err, &assertionError) {
		return assertionError.Message
	}
	return err.Error()
}
