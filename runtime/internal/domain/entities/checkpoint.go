package entities

// CheckpointTask is the state of one task when a checkpoint was recorded.
type CheckpointTask struct {
	ID    string
	State string
}

// CheckpointLease is the reservation of a task when a checkpoint was recorded.
type CheckpointLease struct {
	Task      string
	Owner     string
	ExpiresAt string
}

// Checkpoint is a recorded point from which the execution of a demand can resume.
type Checkpoint struct {
	Demand        string
	Sequence      int
	State         string
	Workflow      string
	Phase         string
	Revision      string
	CreatedAt     string
	Harness       string
	NextAction    string
	OpenTasks     int
	OpenDecisions int
	OpenQuestions int
	LastEvidence  string
	Tasks         []CheckpointTask
	Leases        []CheckpointLease
	Notes         []string
}

// NextStep is what should be done now on a demand and the exact command that does it.
type NextStep struct {
	Demand   string
	Title    string
	State    string
	Workflow string
	Phase    string
	Command  string
	Reason   string
	Blocked  bool
	Finished bool
	Active   bool
}
