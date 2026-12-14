package validation

import (
	"context"
	"fmt"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const referenceCheck = "references"

// ReferenceChecker applies the declarative reference rules: every selected value must exist in its target set.
type ReferenceChecker struct {
	rules interfaces.ReferenceRuleRepository
	query services.DocumentQuery
}

// NewReferenceChecker creates the checker.
func NewReferenceChecker(engine interfaces.XMLEngine, rules interfaces.ReferenceRuleRepository) *ReferenceChecker {
	return &ReferenceChecker{rules: rules, query: services.NewDocumentQuery(engine)}
}

// Name identifies the check.
func (c *ReferenceChecker) Name() string { return referenceCheck }

// Check resolves every reference of the plugin sources.
func (c *ReferenceChecker) Check(ctx context.Context, set PluginDocumentSet, collections entities.CollectionSet) ([]entities.ValidationIssue, error) {
	rules, err := c.rules.Load(ctx)
	if err != nil {
		return nil, err
	}
	issues := []entities.ValidationIssue{}
	targets := map[string]map[string]bool{}
	for _, target := range rules.Targets {
		collection, found := collections.Find(target.Collection)
		if !found {
			issues = append(issues, entities.NewBlockingIssue(referenceCheck, "semantic/references.xml", 0, "target "+target.ID+" uses unknown collection "+target.Collection))
			continue
		}
		values := map[string]bool{}
		for _, document := range set.InCollection(collection) {
			selected, err := c.query.Values(ctx, document.Document, target.Select)
			if err != nil {
				return nil, err
			}
			for _, value := range selected {
				values[value] = true
			}
		}
		targets[target.ID] = values
	}
	for _, rule := range rules.Rules {
		collection, found := collections.Find(rule.Collection)
		if !found {
			issues = append(issues, entities.NewBlockingIssue(referenceCheck, "semantic/references.xml", 0, "rule "+rule.ID+" uses unknown collection "+rule.Collection))
			continue
		}
		for _, document := range set.InCollection(collection) {
			items, err := c.query.Items(ctx, document.Document, rule.Select)
			if err != nil {
				return nil, err
			}
			for _, item := range items {
				if targets[rule.Target][item.Value] {
					continue
				}
				message := fmt.Sprintf("%s: %q does not resolve to any %s. %s", rule.ID, item.Value, rule.Target, rule.Message)
				issues = append(issues, entities.NewBlockingIssue(referenceCheck, document.Path, item.Line, message))
			}
		}
	}
	return issues, nil
}
