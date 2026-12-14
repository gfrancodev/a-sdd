package entities

// Usage is what one piece of agent work consumed, as reported by the harness or the agent.
type Usage struct {
	Demand       string `json:"demand"`
	Task         string `json:"task,omitempty"`
	Model        string `json:"model,omitempty"`
	InputTokens  int64  `json:"input_tokens"`
	OutputTokens int64  `json:"output_tokens"`
	// CostMicros is the cost in millionths of a dollar, so that sums stay exact.
	CostMicros int64  `json:"cost_micros"`
	At         string `json:"at"`
}

// PhaseDuration is the time a demand spent in one state.
type PhaseDuration struct {
	State   string
	Seconds int64
	Visits  int
}

// TaskMetrics summarizes the tasks of a demand.
type TaskMetrics struct {
	Total             int
	Done              int
	Reworks           int
	FirstPassVerified int
	Verified          int
	Failed            int
	Blocked           int
}

// EvidenceMetrics summarizes the evidence of a demand.
type EvidenceMetrics struct {
	Passed         int
	Failed         int
	NotVerified    int
	CommandSeconds int64
}

// Budget states of a demand.
const (
	BudgetWithin    = "within"
	BudgetWarning   = "warning"
	BudgetExhausted = "exhausted"
)

// BudgetStatus compares what a demand consumed with what governance allows.
type BudgetStatus struct {
	Enforced    bool
	LimitMicros int64
	SpentMicros int64
	Percent     int
	State       string
}

// DemandMetrics is what the runtime measured about one demand.
type DemandMetrics struct {
	Demand        string
	State         string
	Phases        []PhaseDuration
	Tasks         TaskMetrics
	Evidence      EvidenceMetrics
	Interventions int
	Blocks        int
	InputTokens   int64
	OutputTokens  int64
	Budget        BudgetStatus
}
