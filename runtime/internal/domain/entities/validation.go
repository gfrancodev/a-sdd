// Package entities holds the domain model of the runtime.
package entities

// IssueSeverity grades a validation issue.
type IssueSeverity string

const (
	IssueBlocking IssueSeverity = "blocking"
	IssueAdvisory IssueSeverity = "advisory"
)

// ValidationIssue is one problem found in a document or in the semantic base.
type ValidationIssue struct {
	Check    string
	Severity IssueSeverity
	Path     string
	Line     int
	Message  string
}

// ValidationReport is the result of a validation run.
type ValidationReport struct {
	Subject   string
	Documents int
	Checks    []string
	Issues    []ValidationIssue
}

// NewValidationReport creates an empty report for a subject.
func NewValidationReport(subject string) ValidationReport {
	return ValidationReport{Subject: subject, Checks: []string{}, Issues: []ValidationIssue{}}
}

// WithCheck returns the report with the issues of one named check appended.
func (r ValidationReport) WithCheck(check string, issues []ValidationIssue) ValidationReport {
	r.Checks = append(r.Checks, check)
	r.Issues = append(r.Issues, issues...)
	return r
}

// Passed reports whether the run found no blocking issue.
func (r ValidationReport) Passed() bool {
	return r.BlockingCount() == 0
}

// BlockingCount returns how many issues block the subject.
func (r ValidationReport) BlockingCount() int {
	count := 0
	for _, issue := range r.Issues {
		if issue.Severity == IssueBlocking {
			count++
		}
	}
	return count
}

// NewBlockingIssue creates an issue that blocks the subject.
func NewBlockingIssue(check string, path string, line int, message string) ValidationIssue {
	return ValidationIssue{Check: check, Severity: IssueBlocking, Path: path, Line: line, Message: message}
}

// NewAdvisoryIssue creates an issue that informs without blocking.
func NewAdvisoryIssue(check string, path string, line int, message string) ValidationIssue {
	return ValidationIssue{Check: check, Severity: IssueAdvisory, Path: path, Line: line, Message: message}
}
