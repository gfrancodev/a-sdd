package entities

const (
	AgentCentral   = "central"
	AgentNative    = "native"
	AgentProject   = "project"
	AgentTemporary = "temporary"

	RouteSelf       = "self"
	RouteDelegate   = "delegate"
	RouteSequence   = "sequence"
	RouteCapability = "capability"
)

// AgentProfile is one executor of the agent registry.
type AgentProfile struct {
	ID           string
	Type         string
	Harness      string
	Path         string
	Origin       string
	Description  string
	Capabilities []string
	Registry     string
}

// Provides reports whether the agent declares a capability.
func (p AgentProfile) Provides(capability string) bool {
	for _, declared := range p.Capabilities {
		if declared == capability {
			return true
		}
	}
	return false
}

// AgentRegistry is the catalog of the agents available for routing and delegation.
type AgentRegistry struct {
	Agents []AgentProfile
}

// RoutingRequest is what the router knows about the work to place.
type RoutingRequest struct {
	Demand            string
	Harness           string
	Task              Task
	Capability        string
	Deterministic     bool
	Complexity        string
	Risk              string
	Workflow          string
	SecuritySensitive bool
	DelegationEnabled bool
	MaximumParallel   int
	PendingDependency []string
	Leases            []Lease
	ParallelWork      int
	PhaseSkills       []string
}

// RoutingCandidate is an agent the router considered and why it was or was not chosen.
type RoutingCandidate struct {
	Agent  AgentProfile
	Chosen bool
	Reason string
}

// RoutingDecision is the recommendation of the router. It names an executor, never starts one.
type RoutingDecision struct {
	Demand     string
	Task       string
	Capability string
	Strategy   string
	Executor   string
	Agent      AgentProfile
	Rule       string
	Reason     string
	Reviewer   string
	Skills     []string
	Command    string
	Candidates []RoutingCandidate
}
