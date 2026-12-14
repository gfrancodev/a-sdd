package entities

// State is one state of a state machine.
type State struct {
	ID          string
	Initial     bool
	Terminal    bool
	Exceptional bool
}

// Transition moves an entity between states when its gates pass.
type Transition struct {
	ID        string
	From      []string
	To        string
	Authority string
	Gates     []string
	Events    []string
}

// StateMachine is the lifecycle of one kind of entity.
type StateMachine struct {
	Entity      string
	States      []State
	Transitions []Transition
}

// Initial returns the initial state.
func (m StateMachine) Initial() string {
	for _, state := range m.States {
		if state.Initial {
			return state.ID
		}
	}
	return ""
}

// State returns a state by identifier.
func (m StateMachine) State(id string) (State, bool) {
	for _, state := range m.States {
		if state.ID == id {
			return state, true
		}
	}
	return State{}, false
}

// Find returns the transition between two states.
func (m StateMachine) Find(from string, to string) (Transition, bool) {
	for _, transition := range m.Transitions {
		if transition.To == to && containsText(transition.From, from) {
			return transition, true
		}
	}
	return Transition{}, false
}

// ByID returns a transition by identifier, when it may start from the given state.
func (m StateMachine) ByID(id string, from string) (Transition, bool) {
	for _, transition := range m.Transitions {
		if transition.ID == id && containsText(transition.From, from) {
			return transition, true
		}
	}
	return Transition{}, false
}

// Phase is one step of a workflow, bound to a state of the entity.
type Phase struct {
	ID           string
	Title        string
	State        string
	Gates        []string
	Skills       []string
	Instructions string
}

// Workflow is an ordered list of phases for one entity.
type Workflow struct {
	ID            string
	Entity        string
	EntersFrom    string
	ContinuesWith string
	Condition     string
	Description   string
	Phases        []Phase
}

// PhaseFor returns the phase bound to a state and its position.
func (w Workflow) PhaseFor(state string) (Phase, int, bool) {
	for index, phase := range w.Phases {
		if phase.State == state {
			return phase, index, true
		}
	}
	return Phase{}, -1, false
}

// WorkflowCase selects a workflow when a condition holds.
type WorkflowCase struct {
	Condition string
	Workflow  string
}

// WorkflowSelection is the ordered rule that picks the workflow of a demand.
type WorkflowSelection struct {
	Cases   []WorkflowCase
	Default string
}

// LifecycleEvent is an event hooks may listen to.
type LifecycleEvent struct {
	ID       string
	Scope    string
	Source   string
	Blocking bool
}

// HookCondition restricts when a hook runs.
type HookCondition struct {
	Policy    string
	Equals    string
	Condition string
}

// HookStep runs one capability.
type HookStep struct {
	Capability string
	Optional   bool
}

// Hook binds capabilities to a lifecycle event.
type Hook struct {
	ID            string
	Event         string
	Order         int
	Blocking      bool
	Origin        string
	Description   string
	Conditions    []HookCondition
	Steps         []HookStep
	FailureAction string
	MaxRetries    int
}

// Provider is one way of performing a capability.
type Provider struct {
	Type             string
	Reference        string
	Priority         int
	Origin           string
	Confidence       string
	TimeoutSeconds   int
	Shell            bool
	Command          []string
	WorkingDirectory string
}

// Capability is something the runtime or an agent can do for a hook, a gate or a task.
type Capability struct {
	ID          string
	Category    string
	Evidence    bool
	Description string
	Providers   []Provider
}

// Best returns the provider with the highest priority.
func (c Capability) Best() (Provider, bool) {
	if len(c.Providers) == 0 {
		return Provider{}, false
	}
	best := c.Providers[0]
	for _, provider := range c.Providers[1:] {
		if provider.Priority > best.Priority {
			best = provider
		}
	}
	return best, true
}

// GateCheck is one check of a gate.
type GateCheck struct {
	Kind        string
	ID          string
	Description string
	When        string
	Collection  string
	Bind        string
	Test        string
	Event       string
	Subject     string
	Authority   string
	Entity      string
	In          []string
	Policy      string
	Equals      string
	Resolved    bool
	Ref         string
	Probe       string
}

// Gate is a named set of checks that guards a transition.
type Gate struct {
	ID          string
	Scope       string
	Evaluation  string
	Enforcement string
	Title       string
	Description string
	Checks      []GateCheck
	OnFailure   []string
}

// Guard denies or asks before a command or a path is used.
type Guard struct {
	ID           string
	Target       string
	Pattern      string
	Decision     string
	UnlessPolicy string
	Equals       string
	Reason       string
	Source       string
}

// SecretPattern recognizes one kind of secret.
type SecretPattern struct {
	ID         string
	Kind       string
	Expression string
}

// ProtocolPolicy is a behavioural policy with its machine readable parts.
type ProtocolPolicy struct {
	ID         string
	Parameters map[string]string
	Guards     []Guard
	Patterns   []SecretPattern
}

func containsText(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}
