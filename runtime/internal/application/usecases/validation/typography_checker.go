package validation

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const typographyCheck = "typography"

// TypographyChecker refuses the characters that the repository conventions forbid in any text.
type TypographyChecker struct {
	resources  interfaces.ResourceStore
	typography policies.Typography
}

// NewTypographyChecker creates the checker.
func NewTypographyChecker(resources interfaces.ResourceStore) *TypographyChecker {
	return &TypographyChecker{resources: resources}
}

// Name identifies the check.
func (c *TypographyChecker) Name() string { return typographyCheck }

// Check scans every source file of the plugin.
func (c *TypographyChecker) Check(ctx context.Context, set PluginDocumentSet, _ entities.CollectionSet) ([]entities.ValidationIssue, error) {
	issues := []entities.ValidationIssue{}
	for _, file := range set.Files {
		content, err := c.resources.Read(ctx, file.Path)
		if err != nil {
			return nil, err
		}
		for _, violation := range c.typography.Violations(string(content)) {
			issues = append(issues, entities.NewBlockingIssue(typographyCheck, file.Path, violation.Line, "forbidden character: "+violation.Name))
		}
	}
	return issues, nil
}
