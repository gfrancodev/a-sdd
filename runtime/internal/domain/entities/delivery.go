package entities

// ProjectRecord is the record of an initialized project.
type ProjectRecord struct {
	ID            string
	Name          string
	Protocol      string
	Profile       string
	State         string
	InitializedAt string
	VCS           string
	DefaultBranch string
	Provider      string
}

// SpecifiedRequirement is a requirement of the master specification with what it links to.
type SpecifiedRequirement struct {
	ID         string
	Objectives []string
	Criteria   []string
}

// SpecificationOutline is what traceability reads from a master specification.
type SpecificationOutline struct {
	ID           string
	Status       string
	Objectives   []string
	Requirements []SpecifiedRequirement
}

// TraceLink points a trace to an objective, a task, a criterion or an evidence.
type TraceLink struct {
	Kind   string
	Ref    string
	Status string
}

// Trace follows one requirement from its objective to its evidence.
type Trace struct {
	Requirement string
	Status      string
	Links       []TraceLink
}

// Traceability is the traceability matrix of a demand.
type Traceability struct {
	Demand      string
	GeneratedAt string
	Revision    string
	Traces      []Trace
}

// ClosureObjective is the final status of an objective.
type ClosureObjective struct {
	Ref    string
	Status string
	Text   string
}

// ClosureGate is the final status of a gate.
type ClosureGate struct {
	Ref    string
	Status string
}

// ClosureGap is something the demand leaves open, stated honestly.
type ClosureGap struct {
	ID       string
	Severity string
	Text     string
}

// Closure is the closing record of a demand.
type Closure struct {
	Demand     string
	Delivery   string
	Revision   string
	ClosedAt   string
	Summary    string
	Objectives []ClosureObjective
	Gates      []ClosureGate
	Gaps       []ClosureGap
}
