// Package evaluation plays the behavior scenarios of the plugin against the runtime and,
// when a harness is named, against an agent.
package evaluation

import (
	"context"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// Catalog is what the plugin can evaluate and with what.
type Catalog struct {
	Datasets []entities.EvalDataset
	Matrix   entities.EvalMatrix
}

// ListEvaluationsUseCase lists the datasets, the harnesses and the models.
type ListEvaluationsUseCase struct {
	repository interfaces.EvaluationRepository
}

// NewListEvaluationsUseCase creates the use case.
func NewListEvaluationsUseCase(repository interfaces.EvaluationRepository) *ListEvaluationsUseCase {
	return &ListEvaluationsUseCase{repository: repository}
}

// Execute reads the datasets and the matrix.
func (u *ListEvaluationsUseCase) Execute(ctx context.Context) (Catalog, error) {
	datasets, err := u.repository.Datasets(ctx)
	if err != nil {
		return Catalog{}, err
	}
	matrix, err := u.repository.Matrix(ctx)
	if err != nil {
		return Catalog{}, err
	}
	return Catalog{Datasets: datasets, Matrix: matrix}, nil
}

// RunEvaluationInput selects what to play and what to compare it with.
type RunEvaluationInput struct {
	Dataset  string
	Scenario string
	Harness  string
	Model    string
	Baseline string
	Report   string
}

type selectedScenario struct {
	dataset  string
	scenario entities.EvalScenario
}

// RunEvaluationUseCase plays the selected scenarios and reports what held.
type RunEvaluationUseCase struct {
	repository interfaces.EvaluationRepository
	runner     interfaces.ProcessRunner
	player     *services.EvaluationPlayer
	judge      policies.EvaluationJudge
}

// NewRunEvaluationUseCase creates the use case.
func NewRunEvaluationUseCase(repository interfaces.EvaluationRepository, runner interfaces.ProcessRunner, player *services.EvaluationPlayer) *RunEvaluationUseCase {
	return &RunEvaluationUseCase{repository: repository, runner: runner, player: player}
}

// Execute selects the scenarios, resolves the harness, plays, compares with the baseline and
// writes the report.
func (u *RunEvaluationUseCase) Execute(ctx context.Context, input RunEvaluationInput) (entities.EvalReport, error) {
	scenarios, err := u.selectScenarios(ctx, input)
	if err != nil {
		return entities.EvalReport{}, err
	}
	harness, err := u.resolveHarness(ctx, input)
	if err != nil {
		return entities.EvalReport{}, err
	}
	report := u.play(ctx, input, scenarios, harness)
	if report, err = u.compare(ctx, input, report); err != nil {
		return entities.EvalReport{}, err
	}
	return u.persist(ctx, input, report)
}

func (u *RunEvaluationUseCase) selectScenarios(ctx context.Context, input RunEvaluationInput) ([]selectedScenario, error) {
	datasets, err := u.repository.Datasets(ctx)
	if err != nil {
		return nil, err
	}
	selected := []selectedScenario{}
	for _, dataset := range datasets {
		if input.Dataset != "" && dataset.ID != input.Dataset {
			continue
		}
		for _, scenario := range dataset.Scenarios {
			if input.Scenario != "" && scenario.ID != input.Scenario {
				continue
			}
			selected = append(selected, selectedScenario{dataset: dataset.ID, scenario: scenario})
		}
	}
	if len(selected) == 0 {
		return nil, domainerrors.New(domainerrors.EvalNotFound, strings.TrimSpace(input.Dataset+" "+input.Scenario))
	}
	return selected, nil
}

// resolveHarness returns the command that receives a prompt, with the model already in place.
func (u *RunEvaluationUseCase) resolveHarness(ctx context.Context, input RunEvaluationInput) ([]string, error) {
	if input.Harness == "" && input.Model != "" {
		return nil, domainerrors.New(domainerrors.EvalHarnessRequired, input.Model)
	}
	if input.Harness == "" {
		return nil, nil
	}
	matrix, err := u.repository.Matrix(ctx)
	if err != nil {
		return nil, err
	}
	for _, harness := range matrix.Harnesses {
		if harness.ID != input.Harness {
			continue
		}
		if len(harness.Command) == 0 || !u.runner.Available(harness.Command[0]) {
			return nil, domainerrors.New(domainerrors.EvalHarnessUnknown, input.Harness+": its executable is not installed")
		}
		return harnessCommand(harness, modelName(matrix, input)), nil
	}
	return nil, domainerrors.New(domainerrors.EvalHarnessUnknown, input.Harness)
}

func (u *RunEvaluationUseCase) play(ctx context.Context, input RunEvaluationInput, scenarios []selectedScenario, harness []string) entities.EvalReport {
	report := entities.EvalReport{Harness: input.Harness, Model: input.Model}
	for _, selected := range scenarios {
		report.Results = append(report.Results, u.player.Play(ctx, selected.dataset, selected.scenario, harness))
	}
	return report
}

func (u *RunEvaluationUseCase) compare(ctx context.Context, input RunEvaluationInput, report entities.EvalReport) (entities.EvalReport, error) {
	if input.Baseline == "" {
		return report, nil
	}
	baseline, err := u.repository.Report(ctx, input.Baseline)
	if err != nil {
		return entities.EvalReport{}, err
	}
	report.Regressions = u.judge.Regressions(baseline.Results, report.Results)
	return report, nil
}

func (u *RunEvaluationUseCase) persist(ctx context.Context, input RunEvaluationInput, report entities.EvalReport) (entities.EvalReport, error) {
	if input.Report == "" {
		return report, nil
	}
	return report, u.repository.Save(ctx, input.Report, report)
}

// modelName returns the name a harness knows the model by. A model that the matrix does not
// declare is passed as it was written.
func modelName(matrix entities.EvalMatrix, input RunEvaluationInput) string {
	for _, model := range matrix.Models {
		if model.ID == input.Model && model.Harness == input.Harness {
			return model.Name
		}
	}
	return input.Model
}

func harnessCommand(harness entities.EvalHarness, model string) []string {
	command := append([]string{}, harness.Command...)
	if model == "" {
		return command
	}
	for _, argument := range harness.ModelArguments {
		command = append(command, strings.ReplaceAll(argument, services.EvaluationModelPlaceholder, model))
	}
	return command
}
