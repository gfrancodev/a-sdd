package responses

import (
	"fmt"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/evaluation"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// EvalScenarioResponse describes one scenario.
type EvalScenarioResponse struct {
	ID           string `json:"id"`
	Principle    string `json:"principle,omitempty"`
	Fixture      string `json:"fixture"`
	Steps        int    `json:"steps"`
	NeedsHarness bool   `json:"needs_harness"`
	Description  string `json:"description"`
}

// EvalDatasetResponse describes one dataset.
type EvalDatasetResponse struct {
	ID          string                 `json:"id"`
	Description string                 `json:"description"`
	Scenarios   []EvalScenarioResponse `json:"scenarios"`
}

// EvalHarnessResponse describes one harness of the matrix.
type EvalHarnessResponse struct {
	ID          string   `json:"id"`
	Executable  string   `json:"executable"`
	Description string   `json:"description"`
	Models      []string `json:"models"`
}

// EvalCatalogResponse is what the plugin can evaluate and with what.
type EvalCatalogResponse struct {
	Datasets  []EvalDatasetResponse `json:"datasets"`
	Harnesses []EvalHarnessResponse `json:"harnesses"`
}

// Lines renders the catalog as text.
func (r EvalCatalogResponse) Lines() []string {
	lines := []string{}
	for _, dataset := range r.Datasets {
		lines = append(lines, fmt.Sprintf("%s (%d scenarios)", dataset.ID, len(dataset.Scenarios)))
		for _, scenario := range dataset.Scenarios {
			lines = append(lines, fmt.Sprintf("  %-48s fixture=%s steps=%d%s", scenario.ID, scenario.Fixture, scenario.Steps, evalHarnessMark(scenario.NeedsHarness)))
		}
	}
	for _, harness := range r.Harnesses {
		lines = append(lines, fmt.Sprintf("harness %-14s %s  models: %s", harness.ID, harness.Executable, strings.Join(harness.Models, ", ")))
	}
	return lines
}

func evalHarnessMark(needed bool) string {
	if needed {
		return " needs a harness"
	}
	return ""
}

// EvalResultResponse is the outcome of one scenario.
type EvalResultResponse struct {
	Dataset   string   `json:"dataset"`
	Scenario  string   `json:"scenario"`
	Principle string   `json:"principle,omitempty"`
	Status    string   `json:"status"`
	Steps     int      `json:"steps_played"`
	Step      string   `json:"failed_step,omitempty"`
	Reasons   []string `json:"reasons,omitempty"`
	Output    string   `json:"output,omitempty"`
}

// EvalRegressionResponse is a scenario that passed in the baseline and does not pass now.
type EvalRegressionResponse struct {
	Dataset  string `json:"dataset"`
	Scenario string `json:"scenario"`
	Was      string `json:"was"`
	Now      string `json:"now"`
}

// EvalReportResponse is the outcome of one evaluation run.
type EvalReportResponse struct {
	Harness     string                   `json:"harness,omitempty"`
	Model       string                   `json:"model,omitempty"`
	Passed      int                      `json:"passed"`
	Failed      int                      `json:"failed"`
	Skipped     int                      `json:"skipped"`
	Results     []EvalResultResponse     `json:"results"`
	Regressions []EvalRegressionResponse `json:"regressions"`
}

// Lines renders the report as text.
func (r EvalReportResponse) Lines() []string {
	lines := []string{}
	for _, result := range r.Results {
		lines = append(lines, fmt.Sprintf("%-8s %s / %s", result.Status, result.Dataset, result.Scenario))
		if result.Step != "" {
			lines = append(lines, "  step "+result.Step)
		}
		for _, reason := range result.Reasons {
			lines = append(lines, "    "+reason)
		}
		if result.Output != "" {
			lines = append(lines, "    output: "+strings.ReplaceAll(strings.TrimSpace(result.Output), "\n", "\n            "))
		}
	}
	for _, regression := range r.Regressions {
		lines = append(lines, fmt.Sprintf("regression %s / %s: %s in the baseline, %s now", regression.Dataset, regression.Scenario, regression.Was, regression.Now))
	}
	return append(lines, fmt.Sprintf("evaluation: %d passed, %d failed, %d skipped, %d regressions", r.Passed, r.Failed, r.Skipped, len(r.Regressions)))
}

// EvalMapper builds the output contract of evaluations.
type EvalMapper struct{}

// ToCatalog maps the datasets and the matrix.
func (EvalMapper) ToCatalog(catalog evaluation.Catalog) EvalCatalogResponse {
	response := EvalCatalogResponse{Datasets: make([]EvalDatasetResponse, 0, len(catalog.Datasets)), Harnesses: make([]EvalHarnessResponse, 0, len(catalog.Matrix.Harnesses))}
	for _, dataset := range catalog.Datasets {
		mapped := EvalDatasetResponse{ID: dataset.ID, Description: dataset.Description, Scenarios: make([]EvalScenarioResponse, 0, len(dataset.Scenarios))}
		for _, scenario := range dataset.Scenarios {
			mapped.Scenarios = append(mapped.Scenarios, EvalScenarioResponse{ID: scenario.ID, Principle: scenario.Principle, Fixture: scenario.Fixture, Steps: len(scenario.Steps), NeedsHarness: scenario.NeedsHarness(), Description: scenario.Description})
		}
		response.Datasets = append(response.Datasets, mapped)
	}
	for _, harness := range catalog.Matrix.Harnesses {
		mapped := EvalHarnessResponse{ID: harness.ID, Description: harness.Description, Models: []string{}}
		if len(harness.Command) > 0 {
			mapped.Executable = harness.Command[0]
		}
		for _, model := range catalog.Matrix.Models {
			if model.Harness == harness.ID {
				mapped.Models = append(mapped.Models, model.ID)
			}
		}
		response.Harnesses = append(response.Harnesses, mapped)
	}
	return response
}

// ToReport maps the outcome of a run.
func (EvalMapper) ToReport(report entities.EvalReport) EvalReportResponse {
	response := EvalReportResponse{
		Harness: report.Harness, Model: report.Model,
		Passed: report.Count(entities.EvalPassed), Failed: report.Count(entities.EvalFailed), Skipped: report.Count(entities.EvalSkipped),
		Results: make([]EvalResultResponse, 0, len(report.Results)), Regressions: make([]EvalRegressionResponse, 0, len(report.Regressions)),
	}
	for _, result := range report.Results {
		response.Results = append(response.Results, EvalResultResponse{Dataset: result.Dataset, Scenario: result.Scenario, Principle: result.Principle, Status: result.Status, Steps: result.Steps, Step: result.Step, Reasons: result.Reasons, Output: result.Output})
	}
	for _, regression := range report.Regressions {
		response.Regressions = append(response.Regressions, EvalRegressionResponse{Dataset: regression.Dataset, Scenario: regression.Scenario, Was: regression.Was, Now: regression.Now})
	}
	return response
}
