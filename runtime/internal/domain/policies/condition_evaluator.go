package policies

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const maximumConditionDepth = 32

// ConditionEvaluator evaluates named conditions against observed facts.
// A condition without operators is cognitive: its verdict is unknown unless
// a fact with the identifier of the condition states it.
type ConditionEvaluator struct {
	conditions entities.ConditionSet
}

type conditionOperator func(evaluator ConditionEvaluator, node entities.ConditionNode, facts entities.Facts, depth int) entities.Verdict

var conditionOperators map[string]conditionOperator

func init() {
	conditionOperators = map[string]conditionOperator{
		"all":           evaluateAll,
		"any":           evaluateAny,
		"not":           evaluateNot,
		"equals":        compareText(func(actual string, expected string) bool { return actual == expected }),
		"not-equals":    compareText(func(actual string, expected string) bool { return actual != expected }),
		"greater-than":  compareNumber(func(actual float64, expected float64) bool { return actual > expected }),
		"less-than":     compareNumber(func(actual float64, expected float64) bool { return actual < expected }),
		"at-least":      compareNumber(func(actual float64, expected float64) bool { return actual >= expected }),
		"at-most":       compareNumber(func(actual float64, expected float64) bool { return actual <= expected }),
		"in":            evaluateIn,
		"exists":        evaluateExists,
		"matches":       evaluateMatches,
		"condition-ref": evaluateReference,
	}
}

// NewConditionEvaluator creates an evaluator over a set of named conditions.
func NewConditionEvaluator(conditions entities.ConditionSet) ConditionEvaluator {
	return ConditionEvaluator{conditions: conditions}
}

// Evaluate returns the verdict of a named condition.
func (e ConditionEvaluator) Evaluate(id string, facts entities.Facts) entities.Verdict {
	return e.evaluateNamed(id, facts, 0)
}

// Holds reports whether a named condition is true.
func (e ConditionEvaluator) Holds(id string, facts entities.Facts) bool {
	return e.Evaluate(id, facts) == entities.VerdictTrue
}

func (e ConditionEvaluator) evaluateNamed(id string, facts entities.Facts, depth int) entities.Verdict {
	condition, known := e.conditions.Conditions[id]
	if !known || depth > maximumConditionDepth {
		return entities.VerdictUnknown
	}
	if condition.Root == nil {
		return verdictFromFact(facts, id)
	}
	return e.evaluateNode(*condition.Root, facts, depth)
}

func (e ConditionEvaluator) evaluateNode(node entities.ConditionNode, facts entities.Facts, depth int) entities.Verdict {
	operator, known := conditionOperators[node.Operator]
	if !known {
		return entities.VerdictUnknown
	}
	return operator(e, node, facts, depth)
}

func evaluateAll(evaluator ConditionEvaluator, node entities.ConditionNode, facts entities.Facts, depth int) entities.Verdict {
	verdict := entities.VerdictTrue
	for _, child := range node.Children {
		result := evaluator.evaluateNode(child, facts, depth+1)
		if result == entities.VerdictFalse {
			return entities.VerdictFalse
		}
		if result == entities.VerdictUnknown {
			verdict = entities.VerdictUnknown
		}
	}
	return verdict
}

func evaluateAny(evaluator ConditionEvaluator, node entities.ConditionNode, facts entities.Facts, depth int) entities.Verdict {
	verdict := entities.VerdictFalse
	for _, child := range node.Children {
		result := evaluator.evaluateNode(child, facts, depth+1)
		if result == entities.VerdictTrue {
			return entities.VerdictTrue
		}
		if result == entities.VerdictUnknown {
			verdict = entities.VerdictUnknown
		}
	}
	return verdict
}

func evaluateNot(evaluator ConditionEvaluator, node entities.ConditionNode, facts entities.Facts, depth int) entities.Verdict {
	inverse := map[entities.Verdict]entities.Verdict{
		entities.VerdictTrue:    entities.VerdictFalse,
		entities.VerdictFalse:   entities.VerdictTrue,
		entities.VerdictUnknown: entities.VerdictUnknown,
	}
	return inverse[evaluateAll(evaluator, node, facts, depth)]
}

func compareText(compare func(actual string, expected string) bool) conditionOperator {
	return func(_ ConditionEvaluator, node entities.ConditionNode, facts entities.Facts, _ int) entities.Verdict {
		actual, known := facts[node.Field]
		if !known {
			return entities.VerdictUnknown
		}
		return verdictOf(compare(actual, node.Value))
	}
}

func compareNumber(compare func(actual float64, expected float64) bool) conditionOperator {
	return func(_ ConditionEvaluator, node entities.ConditionNode, facts entities.Facts, _ int) entities.Verdict {
		actual, errActual := strconv.ParseFloat(facts[node.Field], 64)
		expected, errExpected := strconv.ParseFloat(node.Value, 64)
		if errActual != nil || errExpected != nil {
			return entities.VerdictUnknown
		}
		return verdictOf(compare(actual, expected))
	}
}

func evaluateIn(_ ConditionEvaluator, node entities.ConditionNode, facts entities.Facts, _ int) entities.Verdict {
	actual, known := facts[node.Field]
	if !known {
		return entities.VerdictUnknown
	}
	for _, accepted := range strings.Fields(node.Values) {
		if accepted == actual {
			return entities.VerdictTrue
		}
	}
	return entities.VerdictFalse
}

func evaluateExists(_ ConditionEvaluator, node entities.ConditionNode, facts entities.Facts, _ int) entities.Verdict {
	value, known := facts[node.Field]
	return verdictOf(known && value != "")
}

func evaluateMatches(_ ConditionEvaluator, node entities.ConditionNode, facts entities.Facts, _ int) entities.Verdict {
	actual, known := facts[node.Field]
	expression, err := regexp.Compile(node.Pattern)
	if !known || err != nil {
		return entities.VerdictUnknown
	}
	return verdictOf(expression.MatchString(actual))
}

func evaluateReference(evaluator ConditionEvaluator, node entities.ConditionNode, facts entities.Facts, depth int) entities.Verdict {
	return evaluator.evaluateNamed(node.Ref, facts, depth+1)
}

func verdictFromFact(facts entities.Facts, id string) entities.Verdict {
	value, known := facts[id]
	if !known {
		return entities.VerdictUnknown
	}
	return verdictOf(value == "true")
}

func verdictOf(holds bool) entities.Verdict {
	if holds {
		return entities.VerdictTrue
	}
	return entities.VerdictFalse
}
