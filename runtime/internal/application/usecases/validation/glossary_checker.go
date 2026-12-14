package validation

import (
	"context"
	"sort"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	glossaryCheck    = "glossary-coverage"
	glossaryRoot     = "glossary"
	glossaryElements = `/glossary/element/@name`
	usedElements     = `distinct-values(//*[namespace-uri() = '']/local-name())`
)

// GlossaryChecker verifies that every element used by the plugin has an operational definition in the glossary.
type GlossaryChecker struct {
	query services.DocumentQuery
}

// NewGlossaryChecker creates the checker.
func NewGlossaryChecker(engine interfaces.XMLEngine) *GlossaryChecker {
	return &GlossaryChecker{query: services.NewDocumentQuery(engine)}
}

// Name identifies the check.
func (c *GlossaryChecker) Name() string { return glossaryCheck }

// Check compares the elements in use with the elements defined.
func (c *GlossaryChecker) Check(ctx context.Context, set PluginDocumentSet, _ entities.CollectionSet) ([]entities.ValidationIssue, error) {
	defined := map[string]bool{}
	for _, document := range set.WithRoot(glossaryRoot) {
		names, err := c.query.Values(ctx, document.Document, glossaryElements)
		if err != nil {
			return nil, err
		}
		for _, name := range names {
			defined[name] = true
		}
	}
	firstUse := map[string]string{}
	for _, document := range set.Documents {
		names, err := c.query.Values(ctx, document.Document, usedElements)
		if err != nil {
			return nil, err
		}
		for _, name := range names {
			if _, seen := firstUse[name]; !seen {
				firstUse[name] = document.Path
			}
		}
	}
	missing := []string{}
	for name := range firstUse {
		if !defined[name] {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	issues := []entities.ValidationIssue{}
	for _, name := range missing {
		issues = append(issues, entities.NewBlockingIssue(glossaryCheck, firstUse[name], 0, "element "+name+" is used but the glossary does not define it"))
	}
	return issues, nil
}
