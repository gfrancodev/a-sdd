package policies_test

import (
	"testing"
	"time"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

func leaf(operator string, field string, value string) entities.ConditionNode {
	return entities.ConditionNode{Operator: operator, Field: field, Value: value}
}

func group(operator string, children ...entities.ConditionNode) entities.ConditionNode {
	return entities.ConditionNode{Operator: operator, Children: children}
}

func reference(id string) entities.ConditionNode {
	return entities.ConditionNode{Operator: "condition-ref", Ref: id}
}

func single(node entities.ConditionNode) policies.ConditionEvaluator {
	return policies.NewConditionEvaluator(entities.ConditionSet{Conditions: map[string]entities.Condition{"subject": {ID: "subject", Root: &node}}})
}

func TestConditionEvaluatorOperators(t *testing.T) {
	facts := entities.Facts{"risk": "low", "count": "3", "empty": "", "text": "feature-development", "negative": "-2.5"}
	yes, no, unknown := entities.VerdictTrue, entities.VerdictFalse, entities.VerdictUnknown
	cases := []struct {
		name     string
		node     entities.ConditionNode
		expected entities.Verdict
	}{
		{"equals holds", leaf("equals", "risk", "low"), yes},
		{"equals fails", leaf("equals", "risk", "high"), no},
		{"equals is case sensitive", leaf("equals", "risk", "LOW"), no},
		{"equals on a missing fact is unknown", leaf("equals", "absent", "low"), unknown},
		{"equals on an empty fact compares the empty text", leaf("equals", "empty", ""), yes},
		{"not-equals holds", leaf("not-equals", "risk", "high"), yes},
		{"not-equals on a missing fact is unknown", leaf("not-equals", "absent", "high"), unknown},
		{"greater-than holds", leaf("greater-than", "count", "2"), yes},
		{"greater-than fails on equality", leaf("greater-than", "count", "3"), no},
		{"less-than holds for a negative number", leaf("less-than", "negative", "0"), yes},
		{"at-least holds on equality", leaf("at-least", "count", "3"), yes},
		{"at-most fails", leaf("at-most", "count", "2"), no},
		{"a number comparison on a missing fact is unknown", leaf("at-least", "absent", "1"), unknown},
		{"a number comparison on text is unknown", leaf("at-least", "risk", "1"), unknown},
		{"a number comparison with a bad bound is unknown", leaf("at-least", "count", "many"), unknown},
		{"a number comparison on an empty fact is unknown", leaf("at-most", "empty", "1"), unknown},
		{"in holds", entities.ConditionNode{Operator: "in", Field: "risk", Values: "low medium"}, yes},
		{"in tolerates any white space", entities.ConditionNode{Operator: "in", Field: "risk", Values: " medium\n\tlow "}, yes},
		{"in fails", entities.ConditionNode{Operator: "in", Field: "risk", Values: "high critical"}, no},
		{"in with no values fails", entities.ConditionNode{Operator: "in", Field: "risk"}, no},
		{"in on a missing fact is unknown", entities.ConditionNode{Operator: "in", Field: "absent", Values: "low"}, unknown},
		{"exists holds", leaf("exists", "risk", ""), yes},
		{"exists fails on a missing fact", leaf("exists", "absent", ""), no},
		{"exists fails on an empty fact", leaf("exists", "empty", ""), no},
		{"matches holds", entities.ConditionNode{Operator: "matches", Field: "text", Pattern: "^feature-"}, yes},
		{"matches fails", entities.ConditionNode{Operator: "matches", Field: "text", Pattern: "^bug"}, no},
		{"matches with a broken expression is unknown", entities.ConditionNode{Operator: "matches", Field: "text", Pattern: "("}, unknown},
		{"matches on a missing fact is unknown", entities.ConditionNode{Operator: "matches", Field: "absent", Pattern: "."}, unknown},
		{"an unknown operator is unknown", leaf("resembles", "risk", "low"), unknown},
		{"an empty operator is unknown", leaf("", "risk", "low"), unknown},
		{"all of nothing holds", group("all"), yes},
		{"any of nothing fails", group("any"), no},
		{"all holds", group("all", leaf("equals", "risk", "low"), leaf("at-least", "count", "3")), yes},
		{"all fails when one fails even with an unknown", group("all", leaf("equals", "absent", "x"), leaf("equals", "risk", "high")), no},
		{"all is unknown when nothing fails and one is unknown", group("all", leaf("equals", "risk", "low"), leaf("equals", "absent", "x")), unknown},
		{"any holds when one holds even with an unknown", group("any", leaf("equals", "absent", "x"), leaf("equals", "risk", "low")), yes},
		{"any is unknown when nothing holds and one is unknown", group("any", leaf("equals", "risk", "high"), leaf("equals", "absent", "x")), unknown},
		{"any fails", group("any", leaf("equals", "risk", "high"), leaf("equals", "risk", "medium")), no},
		{"not inverts true", group("not", leaf("equals", "risk", "low")), no},
		{"not inverts false", group("not", leaf("equals", "risk", "high")), yes},
		{"not keeps unknown", group("not", leaf("equals", "absent", "x")), unknown},
		{"nesting", group("all", group("any", leaf("equals", "risk", "high"), leaf("equals", "risk", "low")), group("not", leaf("greater-than", "count", "5"))), yes},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			evaluator := single(item.node)
			verdict := evaluator.Evaluate("subject", facts)
			if verdict != item.expected {
				t.Fatalf("verdict %s, expected %s", verdict, item.expected)
			}
			if evaluator.Holds("subject", facts) != (item.expected == yes) {
				t.Fatalf("Holds disagrees with the verdict %s", verdict)
			}
		})
	}
}

func TestConditionEvaluatorNamedConditions(t *testing.T) {
	low := leaf("equals", "risk", "low")
	viaReference := reference("is-low")
	missingReference := reference("no-such-condition")
	set := entities.ConditionSet{Conditions: map[string]entities.Condition{
		"is-low":        {ID: "is-low", Root: &low},
		"via-reference": {ID: "via-reference", Root: &viaReference},
		"dangling":      {ID: "dangling", Root: &missingReference},
		"fact-backed":   {ID: "fact-backed"},
	}}
	evaluator := policies.NewConditionEvaluator(set)
	cases := []struct {
		name     string
		id       string
		facts    entities.Facts
		expected entities.Verdict
	}{
		{"an unknown condition is unknown", "nope", entities.Facts{"risk": "low"}, entities.VerdictUnknown},
		{"the empty identifier is unknown", "", entities.Facts{"": "true"}, entities.VerdictUnknown},
		{"a reference follows the named condition", "via-reference", entities.Facts{"risk": "low"}, entities.VerdictTrue},
		{"a reference to nothing is unknown", "dangling", entities.Facts{"risk": "low"}, entities.VerdictUnknown},
		{"a condition without expression reads the fact of its name", "fact-backed", entities.Facts{"fact-backed": "true"}, entities.VerdictTrue},
		{"a fact that is not the word true is false", "fact-backed", entities.Facts{"fact-backed": "yes"}, entities.VerdictFalse},
		{"a condition without expression and without fact is unknown", "fact-backed", entities.Facts{}, entities.VerdictUnknown},
		{"nil facts are tolerated", "is-low", nil, entities.VerdictUnknown},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			if verdict := evaluator.Evaluate(item.id, item.facts); verdict != item.expected {
				t.Fatalf("verdict %s, expected %s", verdict, item.expected)
			}
		})
	}
}

// A condition that refers to itself must end as unknown instead of exhausting the stack, and
// it must end soon: a gate evaluates conditions on every transition.
func TestConditionEvaluatorCycles(t *testing.T) {
	selfReference := reference("self")
	first := reference("second")
	second := reference("first")
	branching := group("all", reference("branching"), reference("branching"))
	set := entities.ConditionSet{Conditions: map[string]entities.Condition{
		"self":      {ID: "self", Root: &selfReference},
		"first":     {ID: "first", Root: &first},
		"second":    {ID: "second", Root: &second},
		"branching": {ID: "branching", Root: &branching},
	}}
	evaluator := policies.NewConditionEvaluator(set)
	for _, id := range []string{"self", "first", "branching"} {
		t.Run(id, func(t *testing.T) {
			finished := make(chan entities.Verdict, 1)
			go func() { finished <- evaluator.Evaluate(id, entities.Facts{}) }()
			select {
			case verdict := <-finished:
				if verdict != entities.VerdictUnknown {
					t.Fatalf("a cyclic condition must be unknown, got %s", verdict)
				}
			case <-time.After(20 * time.Second):
				t.Fatal("the evaluation of a cyclic condition did not end")
			}
		})
	}
}

func TestConditionEvaluatorDeepNesting(t *testing.T) {
	node := leaf("equals", "risk", "low")
	for depth := 0; depth < 200; depth++ {
		node = group("all", node)
	}
	if verdict := single(node).Evaluate("subject", entities.Facts{"risk": "low"}); verdict != entities.VerdictTrue {
		t.Fatalf("nesting of groups is bounded only for references, got %s", verdict)
	}
}

func FuzzConditionEvaluator(f *testing.F) {
	operators := []string{"all", "any", "not", "equals", "not-equals", "greater-than", "less-than", "at-least", "at-most", "in", "exists", "matches", "condition-ref", "bogus"}
	f.Add(uint8(3), "risk", "low", "low", true)
	f.Add(uint8(11), "risk", "(", "low", true)
	f.Add(uint8(5), "count", "1e309", "NaN", true)
	f.Add(uint8(12), "subject", "subject", "", false)
	f.Fuzz(func(t *testing.T, operatorIndex uint8, field string, value string, fact string, present bool) {
		node := entities.ConditionNode{Operator: operators[int(operatorIndex)%len(operators)], Field: field, Value: value, Values: value, Pattern: value, Ref: value}
		facts := entities.Facts{}
		if present {
			facts[field] = fact
		}
		verdict := single(node).Evaluate("subject", facts)
		valid := map[entities.Verdict]bool{entities.VerdictTrue: true, entities.VerdictFalse: true, entities.VerdictUnknown: true}
		if !valid[verdict] {
			t.Fatalf("verdict %q is not one of the three", verdict)
		}
		inverse := map[entities.Verdict]entities.Verdict{entities.VerdictTrue: entities.VerdictFalse, entities.VerdictFalse: entities.VerdictTrue, entities.VerdictUnknown: entities.VerdictUnknown}
		if negated := single(group("not", node)).Evaluate("subject", facts); negated != inverse[verdict] {
			t.Fatalf("not(%s) gave %s", verdict, negated)
		}
		if doubled := single(group("not", group("not", node))).Evaluate("subject", facts); doubled != verdict {
			t.Fatalf("double negation changed %s into %s", verdict, doubled)
		}
		if wrapped := single(group("all", node)).Evaluate("subject", facts); wrapped != verdict {
			t.Fatalf("all of one changed %s into %s", verdict, wrapped)
		}
		if wrapped := single(group("any", node)).Evaluate("subject", facts); wrapped != verdict {
			t.Fatalf("any of one changed %s into %s", verdict, wrapped)
		}
	})
}
