package interfaces

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// EvaluationRepository reads the evaluation datasets, the matrix and the reports.
type EvaluationRepository interface {
	// Datasets returns every dataset of the plugin, in a stable order.
	Datasets(ctx context.Context) ([]entities.EvalDataset, error)
	// Matrix returns the harnesses and the models the scenarios can be played with.
	Matrix(ctx context.Context) (entities.EvalMatrix, error)
	// Report reads a report written by an earlier run, from a file or from the plugin.
	Report(ctx context.Context, path string) (entities.EvalReport, error)
	// Save writes a report to a file.
	Save(ctx context.Context, path string, report entities.EvalReport) error
}

// EvaluationWorkspace is one disposable copy of a fixture, isolated from the machine.
type EvaluationWorkspace interface {
	// Run executes one command of a scenario in the copy and returns its exit code and output.
	Run(ctx context.Context, command []string, input string) (int, string, error)
	// Hand runs the command of a harness in the copy, with the same isolation.
	Hand(ctx context.Context, command []string) (int, string, error)
	// Close removes the copy.
	Close() error
}

// EvaluationSandbox prepares disposable copies of the fixtures.
type EvaluationSandbox interface {
	// Open copies a fixture into a new directory and commits it to a new repository.
	Open(ctx context.Context, fixture string) (EvaluationWorkspace, error)
}

// EvaluationReportWriter writes a report to a file the user names on the command line.
type EvaluationReportWriter interface {
	// Write replaces the content of the file.
	Write(ctx context.Context, path string, content []byte) error
}
