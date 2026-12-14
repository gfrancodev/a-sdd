package knowledge

import (
	"context"
	"strconv"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/validation"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	indexCheckName    = "index"
	driftSampleLength = 5
	driftRemedy       = "generate it with asdd index build --plugin-root DIRECTORY --write"
)

// IndexDriftChecker is the self validation of the index file: it fails when the committed
// file is missing, invalid or different from the one the sources give.
type IndexDriftChecker struct {
	check *CheckIndexUseCase
}

// NewIndexDriftChecker creates the checker.
func NewIndexDriftChecker(check *CheckIndexUseCase) *IndexDriftChecker {
	return &IndexDriftChecker{check: check}
}

// Name identifies the check in reports.
func (*IndexDriftChecker) Name() string { return indexCheckName }

// Check compares the committed index with the generated one.
func (c *IndexDriftChecker) Check(ctx context.Context, _ validation.PluginDocumentSet, _ entities.CollectionSet) ([]entities.ValidationIssue, error) {
	drift, err := c.check.Execute(ctx)
	if err != nil {
		return nil, err
	}
	return DriftIssues(drift), nil
}

// DriftIssues turns a comparison into the blocking issues a validation reports.
func DriftIssues(drift entities.IndexDrift) []entities.ValidationIssue {
	issues := []entities.ValidationIssue{}
	if !drift.Committed {
		return append(issues, entities.NewBlockingIssue(indexCheckName, drift.Path, 0, "the index file is missing: "+driftRemedy))
	}
	if !drift.Current {
		issues = append(issues, entities.NewBlockingIssue(indexCheckName, drift.Path, 0, "the index file differs from the sources ("+DriftDetail(drift)+"): "+driftRemedy))
	}
	return append(issues, drift.Issues...)
}

// DriftDetail says in one line what differs between the committed and the generated index.
func DriftDetail(drift entities.IndexDrift) string {
	parts := []string{}
	for _, group := range []struct {
		label string
		paths []string
	}{{"not listed", drift.Missing}, {"no longer exists", drift.Stale}, {"changed", drift.Changed}} {
		if len(group.paths) == 0 {
			continue
		}
		sample := group.paths
		if len(sample) > driftSampleLength {
			sample = sample[:driftSampleLength]
		}
		parts = append(parts, strconv.Itoa(len(group.paths))+" "+group.label+": "+strings.Join(sample, ", "))
	}
	if len(parts) == 0 {
		return "same resources, different text"
	}
	return strings.Join(parts, "; ")
}
