package resources

import (
	"context"
	"os"
	"path/filepath"

	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

const (
	evaluationReportDirectoryMode = 0o755
	evaluationReportFileMode      = 0o644
)

// EvaluationReportFile writes evaluation reports to files named explicitly by the user.
type EvaluationReportFile struct{}

// NewEvaluationReportFile creates the writer.
func NewEvaluationReportFile() *EvaluationReportFile { return &EvaluationReportFile{} }

// Write replaces the content of the file and creates its directory when it is missing.
func (EvaluationReportFile) Write(_ context.Context, path string, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), evaluationReportDirectoryMode); err != nil {
		return domainerrors.Wrap(domainerrors.ResourceUnreadable, err, path)
	}
	if err := os.WriteFile(path, content, evaluationReportFileMode); err != nil {
		return domainerrors.Wrap(domainerrors.ResourceUnreadable, err, path)
	}
	return nil
}
