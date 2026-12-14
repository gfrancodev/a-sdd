package xmlstore

import (
	"context"
	"encoding/xml"
	"sort"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	evaluationDatasetPattern = "evals/datasets/**/*.xml"
	evaluationHarnessPattern = "evals/harness-matrix/*.xml"
	evaluationModelPattern   = "evals/model-matrix/*.xml"
	evaluationReportID       = "evals.report"
	evaluationReportVersion  = "1.0"
)

type evaluationCommandModel struct {
	Arguments []string `xml:"arg"`
}

type evaluationStepModel struct {
	ID     string                 `xml:"id,attr"`
	Run    evaluationCommandModel `xml:"run"`
	Prompt string                 `xml:"prompt"`
	Input  string                 `xml:"stdin"`
	Expect struct {
		ExitCode int      `xml:"exit-code,attr"`
		Contains []string `xml:"output-contains"`
		Excludes []string `xml:"output-excludes"`
		Fields   []struct {
			Path   string `xml:"path,attr"`
			Equals string `xml:"equals,attr"`
		} `xml:"field"`
	} `xml:"expect"`
}

type evaluationDatasetModel struct {
	modelMarker
	XMLName     xml.Name `xml:"eval-dataset"`
	ID          string   `xml:"id,attr"`
	Description string   `xml:"description"`
	Scenarios   []struct {
		ID          string                `xml:"id,attr"`
		Principle   string                `xml:"principle,attr"`
		Description string                `xml:"description"`
		Fixture     referenceModel        `xml:"fixture"`
		Steps       []evaluationStepModel `xml:"step"`
	} `xml:"scenario"`
}

type evaluationMatrixModel struct {
	modelMarker
	XMLName   xml.Name `xml:"eval-matrix"`
	Harnesses []struct {
		ID             string                 `xml:"id,attr"`
		Description    string                 `xml:"description"`
		Command        evaluationCommandModel `xml:"command"`
		ModelArguments evaluationCommandModel `xml:"model-arguments"`
	} `xml:"harness"`
	Models []struct {
		ID      string `xml:"id,attr"`
		Harness string `xml:"harness,attr"`
		Name    string `xml:"name,attr"`
	} `xml:"model"`
}

type evaluationResultModel struct {
	Dataset  string `xml:"dataset,attr"`
	Scenario string `xml:"scenario,attr"`
	Status   string `xml:"status,attr"`
	Step     string `xml:"step,attr,omitempty"`
	Reason   string `xml:",chardata"`
}

type evaluationReportModel struct {
	modelMarker
	XMLName xml.Name                `xml:"eval-report"`
	ID      string                  `xml:"id,attr"`
	Version string                  `xml:"version,attr"`
	Harness string                  `xml:"harness,attr,omitempty"`
	Model   string                  `xml:"model,attr,omitempty"`
	Results []evaluationResultModel `xml:"result"`
}

// EvaluationRepository reads the evaluation sources of the plugin and the reports of earlier runs.
type EvaluationRepository struct {
	resources interfaces.ResourceStore
	files     interfaces.LocalFileReader
	writer    interfaces.EvaluationReportWriter
}

// NewEvaluationRepository creates the repository.
func NewEvaluationRepository(resources interfaces.ResourceStore, files interfaces.LocalFileReader, writer interfaces.EvaluationReportWriter) *EvaluationRepository {
	return &EvaluationRepository{resources: resources, files: files, writer: writer}
}

// Datasets returns every dataset of the plugin, ordered by path.
func (r *EvaluationRepository) Datasets(ctx context.Context) ([]entities.EvalDataset, error) {
	paths, err := r.resources.List(ctx, evaluationDatasetPattern)
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	datasets := make([]entities.EvalDataset, 0, len(paths))
	for _, path := range paths {
		model := &evaluationDatasetModel{}
		if err := decodeResource(ctx, r.resources, path, model); err != nil {
			return nil, err
		}
		datasets = append(datasets, evaluationDataset(model))
	}
	return datasets, nil
}

// Matrix returns the harnesses and the models the scenarios can be played with.
func (r *EvaluationRepository) Matrix(ctx context.Context) (entities.EvalMatrix, error) {
	matrix := entities.EvalMatrix{}
	for _, pattern := range []string{evaluationHarnessPattern, evaluationModelPattern} {
		paths, err := r.resources.List(ctx, pattern)
		if err != nil {
			return entities.EvalMatrix{}, err
		}
		sort.Strings(paths)
		for _, path := range paths {
			model := &evaluationMatrixModel{}
			if err := decodeResource(ctx, r.resources, path, model); err != nil {
				return entities.EvalMatrix{}, err
			}
			matrix = evaluationMatrix(matrix, model)
		}
	}
	return matrix, nil
}

// Report reads a report from a file, or from the plugin when no such file exists.
func (r *EvaluationRepository) Report(ctx context.Context, path string) (entities.EvalReport, error) {
	content, err := r.files.Read(ctx, path)
	if domainerrors.Is(err, domainerrors.ResourceNotFound) && r.resources.Exists(ctx, path) {
		content, err = r.resources.Read(ctx, path)
	}
	if err != nil {
		return entities.EvalReport{}, err
	}
	model := &evaluationReportModel{}
	if err := decodeContent(path, content, model); err != nil {
		return entities.EvalReport{}, err
	}
	report := entities.EvalReport{Harness: model.Harness, Model: model.Model}
	for _, result := range model.Results {
		report.Results = append(report.Results, entities.EvalResult{Dataset: result.Dataset, Scenario: result.Scenario, Status: result.Status, Step: result.Step})
	}
	return report, nil
}

// Save writes a report to a file. It keeps what compares between runs and leaves out times and output.
func (r *EvaluationRepository) Save(ctx context.Context, path string, report entities.EvalReport) error {
	model := &evaluationReportModel{ID: evaluationReportID, Version: evaluationReportVersion, Harness: report.Harness, Model: report.Model}
	for _, result := range report.Results {
		reason := ""
		if len(result.Reasons) > 0 {
			reason = result.Reasons[0]
		}
		model.Results = append(model.Results, evaluationResultModel{Dataset: result.Dataset, Scenario: result.Scenario, Status: result.Status, Step: result.Step, Reason: reason})
	}
	content, err := encodeDocument(path, model)
	if err != nil {
		return err
	}
	return r.writer.Write(ctx, path, content)
}

func evaluationDataset(model *evaluationDatasetModel) entities.EvalDataset {
	dataset := entities.EvalDataset{ID: model.ID, Description: clean(model.Description)}
	for _, scenario := range model.Scenarios {
		mapped := entities.EvalScenario{ID: scenario.ID, Principle: scenario.Principle, Description: clean(scenario.Description), Fixture: scenario.Fixture.Ref}
		for _, step := range scenario.Steps {
			expectation := entities.EvalExpectation{ExitCode: step.Expect.ExitCode, Contains: step.Expect.Contains, Excludes: step.Expect.Excludes}
			for _, field := range step.Expect.Fields {
				expectation.Fields = append(expectation.Fields, entities.EvalField{Path: field.Path, Equals: field.Equals})
			}
			mapped.Steps = append(mapped.Steps, entities.EvalStep{ID: step.ID, Command: step.Run.Arguments, Prompt: clean(step.Prompt), Input: step.Input, Expectation: expectation})
		}
		dataset.Scenarios = append(dataset.Scenarios, mapped)
	}
	return dataset
}

func evaluationMatrix(matrix entities.EvalMatrix, model *evaluationMatrixModel) entities.EvalMatrix {
	for _, harness := range model.Harnesses {
		matrix.Harnesses = append(matrix.Harnesses, entities.EvalHarness{ID: harness.ID, Description: clean(harness.Description), Command: harness.Command.Arguments, ModelArguments: harness.ModelArguments.Arguments})
	}
	for _, entry := range model.Models {
		matrix.Models = append(matrix.Models, entities.EvalModel{ID: entry.ID, Harness: entry.Harness, Name: entry.Name})
	}
	return matrix
}
