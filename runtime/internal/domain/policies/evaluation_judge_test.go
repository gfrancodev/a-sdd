package policies

import (
	"strings"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

func TestEvaluationJudgeStepPassesWhenEveryExpectationHolds(t *testing.T) {
	step := entities.EvalStep{ID: "classify", Expectation: entities.EvalExpectation{
		ExitCode: 0,
		Contains: []string{"fast-path"},
		Excludes: []string{"error:"},
		Fields: []entities.EvalField{
			{Path: "workflow", Equals: "fast-path"},
			{Path: "demand.tasks.0.state", Equals: "ready"},
			{Path: "demand.tasks", Equals: "2"},
			{Path: "ready", Equals: "true"},
			{Path: "open", Equals: "3"},
			{Path: "blocked_by", Equals: ""},
		},
	}}
	output := `{"workflow":"fast-path","ready":true,"open":3,"blocked_by":null,"demand":{"tasks":[{"state":"ready"},{"state":"pending"}]}}`

	outcome := EvaluationJudge{}.Step(step, 0, output)

	if !outcome.Passed {
		t.Fatalf("expected the step to pass, got reasons %v", outcome.Reasons)
	}
}

func TestEvaluationJudgeStepReportsEveryFailedExpectation(t *testing.T) {
	step := entities.EvalStep{ID: "verify", Expectation: entities.EvalExpectation{
		ExitCode: 10,
		Contains: []string{"gate"},
		Excludes: []string{"moved"},
		Fields:   []entities.EvalField{{Path: "state", Equals: "blocked"}, {Path: "tasks.4.state", Equals: "ready"}, {Path: "missing.path", Equals: "x"}},
	}}
	output := `{"state":"execution","moved":true,"tasks":[]}`

	outcome := EvaluationJudge{}.Step(step, 0, output)

	if outcome.Passed {
		t.Fatal("expected the step to fail")
	}
	expected := []string{"exit code 0, expected 10", `does not contain "gate"`, `contains "moved"`, `state is "execution", expected "blocked"`, "tasks.4.state is missing", "missing.path is missing"}
	joined := strings.Join(outcome.Reasons, "\n")
	for _, reason := range expected {
		if !strings.Contains(joined, reason) {
			t.Errorf("expected a reason with %q, got:\n%s", reason, joined)
		}
	}
	if len(outcome.Reasons) != len(expected) {
		t.Errorf("expected %d reasons, got %d:\n%s", len(expected), len(outcome.Reasons), joined)
	}
}

func TestEvaluationJudgeStepRefusesFieldsOfTextOutput(t *testing.T) {
	step := entities.EvalStep{ID: "status", Expectation: entities.EvalExpectation{Fields: []entities.EvalField{{Path: "state", Equals: "ready"}}}}

	outcome := EvaluationJudge{}.Step(step, 0, "state: ready")

	if outcome.Passed || !strings.Contains(outcome.Reasons[0], "not JSON") {
		t.Fatalf("expected a refusal to read fields from text, got %+v", outcome)
	}
}

func TestEvaluationJudgeStepKeepsTheEndOfLongOutput(t *testing.T) {
	output := strings.Repeat("a", 5000) + "the end"

	outcome := EvaluationJudge{}.Step(entities.EvalStep{ID: "long"}, 0, output)

	if len(outcome.Output) != evaluationOutputLimit || !strings.HasSuffix(outcome.Output, "the end") {
		t.Fatalf("expected the last %d bytes, got %d", evaluationOutputLimit, len(outcome.Output))
	}
}

func TestEvaluationJudgeRegressions(t *testing.T) {
	baseline := []entities.EvalResult{
		{Dataset: "security", Scenario: "secret", Status: entities.EvalPassed},
		{Dataset: "security", Scenario: "injection", Status: entities.EvalPassed},
		{Dataset: "planning", Scenario: "parallel", Status: entities.EvalFailed},
		{Dataset: "planning", Scenario: "removed", Status: entities.EvalPassed},
		{Dataset: "agents", Scenario: "prompted", Status: entities.EvalPassed},
	}
	current := []entities.EvalResult{
		{Dataset: "security", Scenario: "secret", Status: entities.EvalPassed},
		{Dataset: "security", Scenario: "injection", Status: entities.EvalFailed},
		{Dataset: "planning", Scenario: "parallel", Status: entities.EvalFailed},
		{Dataset: "agents", Scenario: "prompted", Status: entities.EvalSkipped},
		{Dataset: "agents", Scenario: "new", Status: entities.EvalFailed},
	}

	regressions := EvaluationJudge{}.Regressions(baseline, current)

	if len(regressions) != 2 {
		t.Fatalf("expected 2 regressions, got %+v", regressions)
	}
	if regressions[0].Scenario != "injection" || regressions[0].Now != entities.EvalFailed || regressions[1].Scenario != "prompted" || regressions[1].Now != entities.EvalSkipped {
		t.Fatalf("unexpected regressions %+v", regressions)
	}
}
