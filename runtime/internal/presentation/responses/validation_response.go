package responses

import (
	"fmt"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// ValidationIssueResponse is one issue of a validation report.
type ValidationIssueResponse struct {
	Check    string `json:"check"`
	Severity string `json:"severity"`
	Path     string `json:"path"`
	Line     int    `json:"line,omitempty"`
	Message  string `json:"message"`
}

// ValidationResponse is the output contract of a validation run.
type ValidationResponse struct {
	Subject   string                    `json:"subject"`
	Passed    bool                      `json:"passed"`
	Documents int                       `json:"documents"`
	Checks    []string                  `json:"checks"`
	Blocking  int                       `json:"blocking"`
	Issues    []ValidationIssueResponse `json:"issues"`
}

// Lines renders the report as text.
func (r ValidationResponse) Lines() []string {
	lines := []string{}
	for _, issue := range r.Issues {
		lines = append(lines, fmt.Sprintf("%s:%d: [%s] %s", issue.Path, issue.Line, issue.Check, issue.Message))
	}
	verdict := map[bool]string{true: "passed", false: "failed"}[r.Passed]
	return append(lines, fmt.Sprintf("%s: %s, %d documents, %d checks, %d blocking issues", r.Subject, verdict, r.Documents, len(r.Checks), r.Blocking))
}

// ValidationReportMapper builds the output contract of validation reports.
type ValidationReportMapper struct{}

// ToResponse maps a report to its output contract.
func (ValidationReportMapper) ToResponse(report entities.ValidationReport) ValidationResponse {
	issues := make([]ValidationIssueResponse, 0, len(report.Issues))
	for _, issue := range report.Issues {
		issues = append(issues, ValidationIssueResponse{Check: issue.Check, Severity: string(issue.Severity), Path: issue.Path, Line: issue.Line, Message: issue.Message})
	}
	return ValidationResponse{Subject: report.Subject, Passed: report.Passed(), Documents: report.Documents, Checks: report.Checks, Blocking: report.BlockingCount(), Issues: issues}
}
