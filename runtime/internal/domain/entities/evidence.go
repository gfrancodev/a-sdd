package entities

const (
	OutcomePassed      = "passed"
	OutcomeFailed      = "failed"
	OutcomeSkipped     = "skipped"
	OutcomeNotVerified = "not-verified"

	EvidenceCommand     = "command"
	EvidenceAttestation = "attestation"
	EvidenceGate        = "gate"
)

// Evidence is what a run or an attestation leaves behind, bound to a revision.
type Evidence struct {
	ID         string
	Demand     string
	Task       string
	Type       string
	Status     string
	Event      string
	Hook       string
	Capability string
	Subject    string
	Authority  string
	Command    []string
	ExitCode   int
	Attempt    int
	StartedAt  string
	DurationMS int64
	Revision   string
	TreeState  string
	Output     string
	Digest     string
	Summary    string
	Blocking   bool
}

// EvidenceQuery selects evidence records.
type EvidenceQuery struct {
	Demand     string
	Task       string
	Event      string
	Hook       string
	Capability string
	Subject    string
	Type       string
	Revision   string
}

// CapabilityRun is the result of performing a capability.
type CapabilityRun struct {
	Capability string
	Provider   Provider
	Resolved   bool
	Status     string
	ExitCode   int
	Output     string
	Summary    string
	DurationMS int64
	StartedAt  string
}

// HookResult is the result of one hook for one event.
type HookResult struct {
	Hook      Hook
	Status    string
	Evidence  []Evidence
	Message   string
	Mandatory bool
}

// HookRun is the result of every hook of an event.
type HookRun struct {
	Event    string
	Revision Revision
	Results  []HookResult
}

// Blocked reports whether a blocking hook failed.
func (r HookRun) Blocked() bool {
	for _, result := range r.Results {
		if result.Mandatory && result.Status == OutcomeFailed {
			return true
		}
	}
	return false
}

// CheckResult is the result of one gate check.
type CheckResult struct {
	Check   GateCheck
	Status  string
	Message string
}

// GateResult is the result of evaluating a gate.
type GateResult struct {
	Gate   Gate
	Status string
	Checks []CheckResult
}

// Passed reports whether the gate lets the transition happen.
func (r GateResult) Passed() bool {
	return r.Status != OutcomeFailed || r.Gate.Enforcement == "advisory"
}

// Failures returns the checks that did not pass.
func (r GateResult) Failures() []CheckResult {
	failures := []CheckResult{}
	for _, check := range r.Checks {
		if check.Status == OutcomeFailed {
			failures = append(failures, check)
		}
	}
	return failures
}

// CriterionResult is the verification status of one acceptance criterion.
type CriterionResult struct {
	Criterion Criterion
	Status    string
	Method    string
	Evidence  []string
	Notes     string
}

// VerificationRecord is the verification status of a task or of a demand.
type VerificationRecord struct {
	Demand   string
	Task     string
	Revision string
	Criteria []CriterionResult
}

// Complete reports whether every criterion passed.
func (r VerificationRecord) Complete() bool {
	for _, criterion := range r.Criteria {
		if criterion.Status != OutcomePassed {
			return false
		}
	}
	return true
}

// StateChange is one recorded transition of an entity.
type StateChange struct {
	Sequence   int64
	Entity     string
	Scope      string
	ID         string
	From       string
	To         string
	Transition string
	Actor      string
	At         string
}

// AuditTrail is what happened in the project, newest first: the state changes of every entity
// and the lifecycle events. Demand names the demand each change belongs to, when it has one.
type AuditTrail struct {
	Transitions []AuditTransition
	Events      []EventRecord
}

// AuditTransition is one recorded state change with the demand it belongs to.
type AuditTransition struct {
	StateChange
	Demand string
}

// EventRecord is one emitted lifecycle event.
type EventRecord struct {
	Sequence int64
	Event    string
	Demand   string
	Task     string
	Payload  string
	At       string
}
