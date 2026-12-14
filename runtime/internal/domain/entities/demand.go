package entities

// Classification is what is known about a demand after triage.
type Classification struct {
	Type       string
	Complexity string
	Risk       string
	Workflow   string
	Fields     map[string]string
	Rationale  string
}

// Criterion is one acceptance criterion.
type Criterion struct {
	ID          string
	Capability  string
	Requirement string
	Text        string
}

// DemandWorkspace is where the work of a demand happens.
type DemandWorkspace struct {
	Branch     string
	BaseBranch string
	Worktree   string
}

// Demand is a unit of requested work.
type Demand struct {
	ID             string
	Title          string
	Request        string
	Objective      string
	State          string
	Delivery       string
	DeliveryTarget string
	Classification Classification
	Criteria       []Criterion
	Workspace      DemandWorkspace
	CreatedAt      string
	UpdatedAt      string
}

// Task is one node of the task graph of a demand.
type Task struct {
	ID           string
	Title        string
	Objective    string
	Status       string
	Priority     string
	Required     bool
	Milestone    string
	Dependencies []string
	Requirements []string
	WriteScope   []string
	Deliverables []string
}

// TaskGraph is the plan of a demand.
type TaskGraph struct {
	Demand        string
	Specification string
	Tasks         []Task
}

// Task returns a task by identifier.
func (g TaskGraph) Task(id string) (Task, bool) {
	for _, task := range g.Tasks {
		if task.ID == id {
			return task, true
		}
	}
	return Task{}, false
}

// Revision identifies the content of the working tree.
type Revision struct {
	Head   string
	Tree   string
	Branch string
	Clean  bool
}

// TreeState names whether the working tree has uncommitted changes.
func (r Revision) TreeState() string {
	if r.Clean {
		return "clean"
	}
	return "dirty"
}

// Lease gives one executor the right to change a task.
type Lease struct {
	Demand     string
	Task       string
	Owner      string
	WriteScope []string
	AcquiredAt string
	ExpiresAt  string
}
