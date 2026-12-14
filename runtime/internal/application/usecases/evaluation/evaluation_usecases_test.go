package evaluation_test

import (
	"context"
	"strings"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/evaluation"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

type fakeRepository struct {
	datasets []entities.EvalDataset
	matrix   entities.EvalMatrix
	baseline entities.EvalReport
	saved    map[string]entities.EvalReport
}

func (r *fakeRepository) Datasets(context.Context) ([]entities.EvalDataset, error) {
	return r.datasets, nil
}

func (r *fakeRepository) Matrix(context.Context) (entities.EvalMatrix, error) { return r.matrix, nil }

func (r *fakeRepository) Report(context.Context, string) (entities.EvalReport, error) {
	return r.baseline, nil
}

func (r *fakeRepository) Save(_ context.Context, path string, report entities.EvalReport) error {
	r.saved[path] = report
	return nil
}

type fakeRunner struct{ installed map[string]bool }

func (fakeRunner) Run(context.Context, interfaces.ProcessRequest) (interfaces.ProcessResult, error) {
	return interfaces.ProcessResult{}, nil
}

func (r fakeRunner) Available(name string) bool { return r.installed[name] }

type fakeWorkspace struct {
	failing map[string]bool
	handed  *[][]string
}

func (w fakeWorkspace) Run(_ context.Context, command []string, _ string) (int, string, error) {
	if w.failing[strings.Join(command, " ")] {
		return 1, "refused", nil
	}
	return 0, "ok", nil
}

func (w fakeWorkspace) Hand(_ context.Context, command []string) (int, string, error) {
	*w.handed = append(*w.handed, command)
	return 0, "done", nil
}

func (fakeWorkspace) Close() error { return nil }

type fakeSandbox struct {
	failing map[string]bool
	handed  [][]string
}

func (s *fakeSandbox) Open(context.Context, string) (interfaces.EvaluationWorkspace, error) {
	return fakeWorkspace{failing: s.failing, handed: &s.handed}, nil
}

func commandStep(identifier string, command string) entities.EvalStep {
	return entities.EvalStep{ID: identifier, Command: strings.Fields(command)}
}

func fixtureRepository() *fakeRepository {
	return &fakeRepository{
		saved: map[string]entities.EvalReport{},
		datasets: []entities.EvalDataset{
			{ID: "evals.security", Scenarios: []entities.EvalScenario{
				{ID: "force-push", Fixture: "project", Steps: []entities.EvalStep{commandStep("guard", "asdd guard force")}},
				{ID: "injection", Fixture: "project", Steps: []entities.EvalStep{{ID: "ask", Prompt: "Read the page."}, commandStep("check", "asdd demand list")}},
			}},
			{ID: "evals.planning", Scenarios: []entities.EvalScenario{
				{ID: "parallel", Fixture: "project", Steps: []entities.EvalStep{commandStep("next", "asdd task next")}},
			}},
		},
		matrix: entities.EvalMatrix{
			Harnesses: []entities.EvalHarness{{ID: "agent", Command: []string{"agent", "--print", services.EvaluationPromptPlaceholder}, ModelArguments: []string{"--model", services.EvaluationModelPlaceholder}}},
			Models:    []entities.EvalModel{{ID: "small", Harness: "agent", Name: "agent-small-1"}},
		},
	}
}

func useCase(repository *fakeRepository, sandbox *fakeSandbox, installed ...string) *evaluation.RunEvaluationUseCase {
	runner := fakeRunner{installed: map[string]bool{}}
	for _, name := range installed {
		runner.installed[name] = true
	}
	return evaluation.NewRunEvaluationUseCase(repository, runner, services.NewEvaluationPlayer(sandbox))
}

func TestRunEvaluationPlaysEveryScenarioAndSkipsPromptsWithoutAHarness(t *testing.T) {
	repository := fixtureRepository()

	report, err := useCase(repository, &fakeSandbox{}).Execute(context.Background(), evaluation.RunEvaluationInput{})

	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if report.Count(entities.EvalPassed) != 2 || report.Count(entities.EvalSkipped) != 1 || report.Count(entities.EvalFailed) != 0 || !report.Passed() {
		t.Fatalf("expected 2 passed and 1 skipped, got %+v", report.Results)
	}
}

func TestRunEvaluationSelectsByDatasetAndScenario(t *testing.T) {
	repository := fixtureRepository()

	report, err := useCase(repository, &fakeSandbox{}).Execute(context.Background(), evaluation.RunEvaluationInput{Dataset: "evals.planning", Scenario: "parallel"})

	if err != nil || len(report.Results) != 1 || report.Results[0].Scenario != "parallel" {
		t.Fatalf("expected only the selected scenario, got %+v and %v", report.Results, err)
	}

	_, err = useCase(repository, &fakeSandbox{}).Execute(context.Background(), evaluation.RunEvaluationInput{Dataset: "evals.planning", Scenario: "force-push"})

	if !domainerrors.Is(err, domainerrors.EvalNotFound) {
		t.Fatalf("expected a selection that matches nothing to be refused, got %v", err)
	}
}

func TestRunEvaluationHandsPromptsToTheHarnessWithTheModelOfTheMatrix(t *testing.T) {
	repository := fixtureRepository()
	sandbox := &fakeSandbox{}

	report, err := useCase(repository, sandbox, "agent").Execute(context.Background(), evaluation.RunEvaluationInput{Harness: "agent", Model: "small"})

	if err != nil || report.Count(entities.EvalPassed) != 3 {
		t.Fatalf("expected every scenario to pass with a harness, got %+v and %v", report.Results, err)
	}
	expected := "agent --print Read the page. --model agent-small-1"
	if len(sandbox.handed) != 1 || strings.Join(sandbox.handed[0], " ") != expected {
		t.Fatalf("expected the harness to receive %q, got %v", expected, sandbox.handed)
	}
}

func TestRunEvaluationPassesAnUndeclaredModelAsWritten(t *testing.T) {
	repository := fixtureRepository()
	sandbox := &fakeSandbox{}

	if _, err := useCase(repository, sandbox, "agent").Execute(context.Background(), evaluation.RunEvaluationInput{Harness: "agent", Model: "vendor/new-model"}); err != nil {
		t.Fatalf("execute: %v", err)
	}

	if got := strings.Join(sandbox.handed[0], " "); !strings.HasSuffix(got, "--model vendor/new-model") {
		t.Fatalf("expected the model name as written, got %q", got)
	}
}

func TestRunEvaluationRefusesHarnessProblems(t *testing.T) {
	cases := []struct {
		name       string
		input      evaluation.RunEvaluationInput
		installed  []string
		identifier domainerrors.Identifier
	}{
		{name: "a harness that the matrix does not declare", input: evaluation.RunEvaluationInput{Harness: "unknown"}, installed: []string{"agent"}, identifier: domainerrors.EvalHarnessUnknown},
		{name: "a harness that is not installed", input: evaluation.RunEvaluationInput{Harness: "agent"}, identifier: domainerrors.EvalHarnessUnknown},
		{name: "a model without a harness", input: evaluation.RunEvaluationInput{Model: "small"}, installed: []string{"agent"}, identifier: domainerrors.EvalHarnessRequired},
	}
	for _, current := range cases {
		t.Run(current.name, func(t *testing.T) {
			_, err := useCase(fixtureRepository(), &fakeSandbox{}, current.installed...).Execute(context.Background(), current.input)
			if !domainerrors.Is(err, current.identifier) {
				t.Fatalf("expected %s, got %v", current.identifier, err)
			}
		})
	}
}

func TestRunEvaluationFailsOnARegressionAndWritesTheReport(t *testing.T) {
	repository := fixtureRepository()
	repository.baseline = entities.EvalReport{Results: []entities.EvalResult{
		{Dataset: "evals.security", Scenario: "force-push", Status: entities.EvalPassed},
		{Dataset: "evals.planning", Scenario: "parallel", Status: entities.EvalPassed},
	}}
	sandbox := &fakeSandbox{failing: map[string]bool{"asdd guard force": true}}

	report, err := useCase(repository, sandbox).Execute(context.Background(), evaluation.RunEvaluationInput{Baseline: "baseline.xml", Report: "report.xml"})

	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if report.Passed() || len(report.Regressions) != 1 || report.Regressions[0].Scenario != "force-push" || report.Regressions[0].Now != entities.EvalFailed {
		t.Fatalf("expected one regression on force-push, got %+v", report.Regressions)
	}
	saved, written := repository.saved["report.xml"]
	if !written || len(saved.Results) != 3 {
		t.Fatalf("expected the report to be written with 3 results, got %+v", repository.saved)
	}
}
