package entities

// DecisionStatus tells how far a decision is from being settled.
type DecisionStatus string

// DecisionRegisterKind says which register holds a decision.
type DecisionRegisterKind string

const (
	DecisionUnresolved    DecisionStatus = "unresolved"
	DecisionDetected      DecisionStatus = "detected"
	DecisionInferred      DecisionStatus = "inferred"
	DecisionConflicting   DecisionStatus = "conflicting"
	DecisionDelegated     DecisionStatus = "delegated"
	DecisionConfirmed     DecisionStatus = "confirmed"
	DecisionNotApplicable DecisionStatus = "not-applicable"

	DecisionRegisterDemand  DecisionRegisterKind = "demand"
	DecisionRegisterProject DecisionRegisterKind = "project"
	DecisionRegisterMachine DecisionRegisterKind = "machine"

	DecisionAuthorityUser         = "user"
	DecisionAuthorityOwner        = "owner"
	DecisionAuthorityMaintainer   = "maintainer"
	DecisionAuthorityOrganization = "organization"
	DecisionAuthorityAgent        = "agent"
	DecisionAuthorityRuntime      = "runtime"

	DecisionSeverityCritical = "critical"
)

// DecisionAlternative is one option that was weighed for a decision.
type DecisionAlternative struct {
	ID        string
	Name      string
	Benefits  []string
	TradeOffs []string
}

// DecisionSelection is the alternative that was chosen. A provisional selection is a
// recommendation the authority has not confirmed.
type DecisionSelection struct {
	Present     bool
	Ref         string
	Text        string
	Provisional bool
}

// Decision is one recorded choice among alternatives.
type Decision struct {
	ID            string
	Domain        string
	Severity      string
	Status        DecisionStatus
	Authority     string
	Question      string
	DecidedAt     string
	Title         string
	Context       string
	Alternatives  []DecisionAlternative
	Selected      DecisionSelection
	Justification string
	Evidence      []string
	Tasks         []string
	Policies      []string
}

// Open reports whether the decision still needs its authority: unresolved, conflicting or only inferred.
func (d Decision) Open() bool {
	return d.Status == DecisionUnresolved || d.Status == DecisionConflicting || d.Status == DecisionInferred
}

// Resolved reports whether the authority confirmed or delegated the decision.
func (d Decision) Resolved() bool {
	return d.Status == DecisionConfirmed || d.Status == DecisionDelegated
}

// Critical reports whether an open decision blocks the gates of its demand.
func (d Decision) Critical() bool {
	return d.Severity == DecisionSeverityCritical
}

// Alternative returns an alternative by identifier.
func (d Decision) Alternative(id string) (DecisionAlternative, bool) {
	for _, alternative := range d.Alternatives {
		if alternative.ID == id {
			return alternative, true
		}
	}
	return DecisionAlternative{}, false
}

// DecisionRegisterScope names one register: the one of a demand, of the project or of the machine.
type DecisionRegisterScope struct {
	Kind   DecisionRegisterKind
	Demand string
}

// Key returns the name of the register inside the state store.
func (s DecisionRegisterScope) Key() string {
	if s.Kind == DecisionRegisterDemand {
		return s.Demand
	}
	return string(s.Kind)
}

// DecisionRegister is the decisions of a demand, of the project or of the machine.
type DecisionRegister struct {
	Scope     DecisionRegisterScope
	Decisions []Decision
}

// Find returns a decision by identifier.
func (r DecisionRegister) Find(id string) (Decision, bool) {
	for _, decision := range r.Decisions {
		if decision.ID == id {
			return decision, true
		}
	}
	return Decision{}, false
}

// ForQuestion returns the decision that records the answer to a question.
func (r DecisionRegister) ForQuestion(question string) (Decision, bool) {
	for _, decision := range r.Decisions {
		if question != "" && decision.Question == question {
			return decision, true
		}
	}
	return Decision{}, false
}

// With returns the register with a decision added, or replaced when its identifier exists.
func (r DecisionRegister) With(decision Decision) DecisionRegister {
	updated := DecisionRegister{Scope: r.Scope, Decisions: []Decision{}}
	replaced := false
	for _, existing := range r.Decisions {
		if existing.ID == decision.ID {
			updated.Decisions = append(updated.Decisions, decision)
			replaced = true
			continue
		}
		updated.Decisions = append(updated.Decisions, existing)
	}
	if !replaced {
		updated.Decisions = append(updated.Decisions, decision)
	}
	return updated
}

// OpenCritical returns the critical decisions that still need their authority.
func (r DecisionRegister) OpenCritical() []Decision {
	open := []Decision{}
	for _, decision := range r.Decisions {
		if decision.Critical() && decision.Open() {
			open = append(open, decision)
		}
	}
	return open
}

// DecisionEntry is a decision after the runtime recorded a change to it.
type DecisionEntry struct {
	Decision Decision
	Register DecisionRegisterScope
	Location string
	Tracked  bool
	Note     string
}

// QuestionOpenCounts are the numbers the gates of governance and of decisions read.
type QuestionOpenCounts struct {
	Questions         int
	Decisions         int
	Demand            string
	OpenQuestions     []string
	OpenDecisions     []string
	GovernanceGaps    []string
	DecisionsRecorded bool
}
