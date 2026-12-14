package policies

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	evaluationPathSeparator = "."
	evaluationOutputLimit   = 2000
	evaluationNull          = "null"
)

// EvaluationJudge compares what a step produced with what the scenario expects.
// It never interprets: an expectation holds or it does not.
type EvaluationJudge struct{}

// Step judges the exit code and the output of one step.
func (j EvaluationJudge) Step(step entities.EvalStep, exitCode int, output string) entities.EvalStepOutcome {
	outcome := entities.EvalStepOutcome{Step: step.ID, ExitCode: exitCode, Output: j.excerpt(output)}
	expectation := step.Expectation
	if exitCode != expectation.ExitCode {
		outcome.Reasons = append(outcome.Reasons, fmt.Sprintf("exit code %d, expected %d", exitCode, expectation.ExitCode))
	}
	for _, text := range expectation.Contains {
		if !strings.Contains(output, text) {
			outcome.Reasons = append(outcome.Reasons, fmt.Sprintf("the output does not contain %q", text))
		}
	}
	for _, text := range expectation.Excludes {
		if strings.Contains(output, text) {
			outcome.Reasons = append(outcome.Reasons, fmt.Sprintf("the output contains %q", text))
		}
	}
	outcome.Reasons = append(outcome.Reasons, j.fields(expectation.Fields, output)...)
	outcome.Passed = len(outcome.Reasons) == 0
	return outcome
}

// Regressions lists the scenarios that passed in the baseline and do not pass now.
func (EvaluationJudge) Regressions(baseline []entities.EvalResult, current []entities.EvalResult) []entities.EvalRegression {
	now := map[string]string{}
	for _, result := range current {
		now[result.Dataset+evaluationPathSeparator+result.Scenario] = result.Status
	}
	regressions := []entities.EvalRegression{}
	for _, result := range baseline {
		status, played := now[result.Dataset+evaluationPathSeparator+result.Scenario]
		if result.Status != entities.EvalPassed || !played || status == entities.EvalPassed {
			continue
		}
		regressions = append(regressions, entities.EvalRegression{Dataset: result.Dataset, Scenario: result.Scenario, Was: result.Status, Now: status})
	}
	return regressions
}

func (j EvaluationJudge) fields(fields []entities.EvalField, output string) []string {
	if len(fields) == 0 {
		return nil
	}
	document := json.RawMessage(strings.TrimSpace(output))
	if !json.Valid(document) {
		return []string{"the output is not JSON, so no field can be read"}
	}
	reasons := []string{}
	for _, field := range fields {
		value, found := j.lookup(document, field.Path)
		if !found {
			reasons = append(reasons, fmt.Sprintf("the field %s is missing", field.Path))
			continue
		}
		if value != field.Equals {
			reasons = append(reasons, fmt.Sprintf("the field %s is %q, expected %q", field.Path, value, field.Equals))
		}
	}
	return reasons
}

// lookup walks a dotted path. A number selects an item of a list. A list read as a value is its length.
func (EvaluationJudge) lookup(document json.RawMessage, path string) (string, bool) {
	current := document
	for _, segment := range strings.Split(path, evaluationPathSeparator) {
		object := map[string]json.RawMessage{}
		if json.Unmarshal(current, &object) == nil {
			next, found := object[segment]
			if !found {
				return "", false
			}
			current = next
			continue
		}
		list := []json.RawMessage{}
		position, err := strconv.Atoi(segment)
		if json.Unmarshal(current, &list) != nil || err != nil || position < 0 || position >= len(list) {
			return "", false
		}
		current = list[position]
	}
	return evaluationText(current), true
}

func evaluationText(value json.RawMessage) string {
	text := ""
	if json.Unmarshal(value, &text) == nil {
		return text
	}
	list := []json.RawMessage{}
	if json.Unmarshal(value, &list) == nil {
		return strconv.Itoa(len(list))
	}
	literal := strings.TrimSpace(string(value))
	if literal == evaluationNull {
		return ""
	}
	return literal
}

func (EvaluationJudge) excerpt(output string) string {
	if len(output) <= evaluationOutputLimit {
		return output
	}
	return output[len(output)-evaluationOutputLimit:]
}
