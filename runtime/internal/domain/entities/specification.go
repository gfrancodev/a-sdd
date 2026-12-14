package entities

// SpecificationMarker opens every text of a specification skeleton that the agent must replace.
const SpecificationMarker = "TODO:"

// SpecificationRecord is one identified statement of a specification skeleton.
type SpecificationRecord struct {
	ID   string
	Text string
}

// SpecificationRequirement is a functional requirement of a specification skeleton.
type SpecificationRequirement struct {
	ID         string
	Objectives string
	Text       string
}

// SpecificationCriterion is an acceptance criterion of a specification skeleton.
type SpecificationCriterion struct {
	ID           string
	Requirements string
	Capability   string
	Text         string
}

// MasterSpecificationDraft is what the runtime already knows about the master specification of a demand.
type MasterSpecificationDraft struct {
	ID           string
	Demand       string
	Title        string
	Request      string
	CreatedAt    string
	Complexity   string
	Risk         string
	Workflow     string
	Marker       string
	Objectives   []SpecificationRecord
	Scope        []string
	Requirements []SpecificationRequirement
	Criteria     []SpecificationCriterion
	TaskGraph    bool
	Decisions    bool
}

// TaskSpecificationDraft is what the runtime already knows about the specification of a task.
type TaskSpecificationDraft struct {
	ID           string
	Task         string
	Demand       string
	Parent       string
	Title        string
	Objective    string
	Marker       string
	Dependencies []string
	Requirements []string
	WriteScope   []string
	Deliverables []string
	Criteria     []SpecificationCriterion
}

// SpecificationSkeleton is a specification document the runtime wrote for the agent to fill.
type SpecificationSkeleton struct {
	Kind     string
	ID       string
	Demand   string
	Task     string
	Path     string
	Markers  int
	Prefills []string
}

// TraceRow is one requirement of the traceability matrix, read from end to end.
type TraceRow struct {
	Requirement string
	Status      string
	Objectives  []TraceLink
	Tasks       []TraceLink
	Criteria    []TraceLink
	Evidence    []TraceLink
	Missing     []string
}

// TraceReport is the traceability matrix of a demand with what has no proof.
type TraceReport struct {
	Demand      string
	GeneratedAt string
	Revision    string
	Rows        []TraceRow
	Unproven    int
	Note        string
}

// PlannedTask is a task being added to the task graph of a demand.
type PlannedTask struct {
	Task       Task
	RequiredBy []string
	Change     string
}

// TaskAddition is a task that was added to the task graph of a demand.
type TaskAddition struct {
	Demand     string
	Task       Task
	RequiredBy []string
	Change     string
	Path       string
}
