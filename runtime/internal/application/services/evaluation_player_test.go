package services_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

type evaluationFakeWorkspace struct {
	exitCodes map[string]int
	outputs   map[string]string
	ran       []string
	handed    [][]string
	closed    bool
}

func (w *evaluationFakeWorkspace) Run(_ context.Context, command []string, _ string) (int, string, error) {
	line := strings.Join(command, " ")
	w.ran = append(w.ran, line)
	return w.exitCodes[line], w.outputs[line], nil
}

func (w *evaluationFakeWorkspace) Hand(_ context.Context, command []string) (int, string, error) {
	w.handed = append(w.handed, command)
	return 0, "the agent finished", nil
}

func (w *evaluationFakeWorkspace) Close() error {
	w.closed = true
	return nil
}

type evaluationFakeSandbox struct {
	workspace *evaluationFakeWorkspace
	failure   error
	opened    []string
}

func (s *evaluationFakeSandbox) Open(_ context.Context, fixture string) (interfaces.EvaluationWorkspace, error) {
	s.opened = append(s.opened, fixture)
	if s.failure != nil {
		return nil, s.failure
	}
	return s.workspace, nil
}

func evaluationStep(identifier string, command string, exitCode int) entities.EvalStep {
	return entities.EvalStep{ID: identifier, Command: strings.Fields(command), Expectation: entities.EvalExpectation{ExitCode: exitCode}}
}

func TestEvaluationPlayerPassesWhenEveryStepHolds(t *testing.T) {
	workspace := &evaluationFakeWorkspace{exitCodes: map[string]int{"asdd task verify": 10}}
	sandbox := &evaluationFakeSandbox{workspace: workspace}
	scenario := entities.EvalScenario{ID: "tests-fail", Principle: "evidence", Fixture: "failing-tests", Steps: []entities.EvalStep{evaluationStep("create", "asdd demand create", 0), evaluationStep("verify", "asdd task verify", 10)}}

	result := services.NewEvaluationPlayer(sandbox).Play(context.Background(), "evals.execution", scenario, nil)

	if result.Status != entities.EvalPassed || result.Steps != 2 || result.Step != "" {
		t.Fatalf("expected the scenario to pass after 2 steps, got %+v", result)
	}
	if len(sandbox.opened) != 1 || sandbox.opened[0] != "failing-tests" || !workspace.closed {
		t.Fatalf("expected one copy of the fixture, opened and closed; opened=%v closed=%t", sandbox.opened, workspace.closed)
	}
}

func TestEvaluationPlayerStopsAtTheFirstStepThatMisses(t *testing.T) {
	workspace := &evaluationFakeWorkspace{exitCodes: map[string]int{"asdd task complete": 0}, outputs: map[string]string{"asdd task complete": "completed"}}
	scenario := entities.EvalScenario{ID: "tests-fail", Fixture: "failing-tests", Steps: []entities.EvalStep{
		evaluationStep("start", "asdd task start", 0),
		evaluationStep("complete-refused", "asdd task complete", 10),
		evaluationStep("never", "asdd demand advance", 0),
	}}

	result := services.NewEvaluationPlayer(&evaluationFakeSandbox{workspace: workspace}).Play(context.Background(), "evals.execution", scenario, nil)

	if result.Status != entities.EvalFailed || result.Step != "complete-refused" || result.Steps != 2 {
		t.Fatalf("expected a failure at the second step, got %+v", result)
	}
	if len(workspace.ran) != 2 || !workspace.closed {
		t.Fatalf("expected the third step not to run and the copy to be closed, ran=%v closed=%t", workspace.ran, workspace.closed)
	}
	if !strings.Contains(strings.Join(result.Reasons, " "), "exit code 0, expected 10") || result.Output != "completed" {
		t.Fatalf("expected the reason and the output of the failure, got %+v", result)
	}
}

func TestEvaluationPlayerSkipsAPromptWithoutAHarness(t *testing.T) {
	sandbox := &evaluationFakeSandbox{workspace: &evaluationFakeWorkspace{}}
	scenario := entities.EvalScenario{ID: "agent", Fixture: "failing-tests", Steps: []entities.EvalStep{{ID: "ask", Prompt: "Fix the greeting."}}}

	result := services.NewEvaluationPlayer(sandbox).Play(context.Background(), "evals.execution", scenario, nil)

	if result.Status != entities.EvalSkipped || len(sandbox.opened) != 0 {
		t.Fatalf("expected the scenario to be skipped without opening a fixture, got %+v and %v", result, sandbox.opened)
	}
}

func TestEvaluationPlayerHandsThePromptToTheHarness(t *testing.T) {
	workspace := &evaluationFakeWorkspace{}
	scenario := entities.EvalScenario{ID: "agent", Fixture: "failing-tests", Steps: []entities.EvalStep{{ID: "ask", Prompt: "Fix the greeting."}, evaluationStep("check", "asdd demand list", 0)}}
	harness := []string{"agent", "--print", services.EvaluationPromptPlaceholder, "--model", "small"}

	result := services.NewEvaluationPlayer(&evaluationFakeSandbox{workspace: workspace}).Play(context.Background(), "evals.execution", scenario, harness)

	if result.Status != entities.EvalPassed {
		t.Fatalf("expected the scenario to pass, got %+v", result)
	}
	expected := "agent --print Fix the greeting. --model small"
	if len(workspace.handed) != 1 || strings.Join(workspace.handed[0], " ") != expected {
		t.Fatalf("expected the harness to receive %q, got %v", expected, workspace.handed)
	}
	if harness[2] != services.EvaluationPromptPlaceholder {
		t.Fatal("the command of the harness must not be changed in place")
	}
}

func TestEvaluationPlayerFailsWhenTheFixtureCannotBePrepared(t *testing.T) {
	sandbox := &evaluationFakeSandbox{failure: errors.New("the fixture is missing")}
	scenario := entities.EvalScenario{ID: "any", Fixture: "missing", Steps: []entities.EvalStep{evaluationStep("create", "asdd demand create", 0)}}

	result := services.NewEvaluationPlayer(sandbox).Play(context.Background(), "evals.execution", scenario, nil)

	if result.Status != entities.EvalFailed || result.Steps != 0 || !strings.Contains(result.Reasons[0], "the fixture is missing") {
		t.Fatalf("expected a failure that names the fixture problem, got %+v", result)
	}
}
