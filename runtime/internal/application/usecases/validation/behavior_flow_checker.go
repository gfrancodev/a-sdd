package validation

import (
	"context"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	behaviorCheck       = "behavior-flow"
	behaviorRoot        = "behavior"
	behaviorSteps       = `/behavior/flow/step/@id`
	behaviorEntrypoint  = `/behavior/entrypoint/@ref`
	behaviorEdges       = `for $step in /behavior/flow/step, $target in $step//next/@ref return concat($step/@id, ' ', $target)`
	behaviorOpenEnded   = `/behavior/flow/step[not(.//next or .//complete or .//return or .//block)]/@id`
	edgeSeparator       = " "
	edgeParts           = 2
	behaviorEntryNeeded = "the entrypoint does not name a step of the flow"
)

// BehaviorFlowChecker verifies that behavior flows are closed graphs: every transition resolves,
// every step is reachable from the entrypoint and every step ends in a transition.
type BehaviorFlowChecker struct {
	query services.DocumentQuery
	graph policies.Graph
}

// NewBehaviorFlowChecker creates the checker.
func NewBehaviorFlowChecker(engine interfaces.XMLEngine) *BehaviorFlowChecker {
	return &BehaviorFlowChecker{query: services.NewDocumentQuery(engine)}
}

// Name identifies the check.
func (c *BehaviorFlowChecker) Name() string { return behaviorCheck }

// Check inspects every behavior document.
func (c *BehaviorFlowChecker) Check(ctx context.Context, set PluginDocumentSet, _ entities.CollectionSet) ([]entities.ValidationIssue, error) {
	issues := []entities.ValidationIssue{}
	for _, document := range set.WithRoot(behaviorRoot) {
		steps, err := c.query.Values(ctx, document.Document, behaviorSteps)
		if err != nil {
			return nil, err
		}
		entry, err := c.query.Values(ctx, document.Document, behaviorEntrypoint)
		if err != nil {
			return nil, err
		}
		pairs, err := c.query.Values(ctx, document.Document, behaviorEdges)
		if err != nil {
			return nil, err
		}
		openEnded, err := c.query.Values(ctx, document.Document, behaviorOpenEnded)
		if err != nil {
			return nil, err
		}
		known := toSet(steps)
		edges := toEdges(pairs)
		if len(entry) != 1 || !known[entry[0]] {
			issues = append(issues, entities.NewBlockingIssue(behaviorCheck, document.Path, 0, behaviorEntryNeeded))
		}
		for source, targets := range edges {
			for _, target := range targets {
				if !known[target] {
					issues = append(issues, entities.NewBlockingIssue(behaviorCheck, document.Path, 0, "step "+source+" moves to unknown step "+target))
				}
			}
		}
		for _, step := range c.graph.Unreachable(steps, edges, entry) {
			issues = append(issues, entities.NewBlockingIssue(behaviorCheck, document.Path, 0, "step "+step+" is unreachable from the entrypoint"))
		}
		for _, step := range openEnded {
			issues = append(issues, entities.NewBlockingIssue(behaviorCheck, document.Path, 0, "step "+step+" has no next, complete, return or block"))
		}
	}
	return issues, nil
}

func toSet(values []string) map[string]bool {
	set := map[string]bool{}
	for _, value := range values {
		set[value] = true
	}
	return set
}

func toEdges(pairs []string) map[string][]string {
	edges := map[string][]string{}
	for _, pair := range pairs {
		parts := strings.SplitN(pair, edgeSeparator, edgeParts)
		if len(parts) != edgeParts {
			continue
		}
		edges[parts[0]] = append(edges[parts[0]], parts[1])
	}
	return edges
}
