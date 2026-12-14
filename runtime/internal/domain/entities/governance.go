package entities

// PolicyType is the value type of a governance policy.
type PolicyType string

// PolicyStatus tells how a policy value was obtained.
type PolicyStatus string

// GovernanceLayer names a layer of the governance inheritance.
type GovernanceLayer string

const (
	PolicyBoolean PolicyType = "boolean"
	PolicyEnum    PolicyType = "enum"
	PolicyInteger PolicyType = "integer"
	PolicyString  PolicyType = "string"
	PolicyList    PolicyType = "list"

	StatusDefault       PolicyStatus = "default"
	StatusDetected      PolicyStatus = "detected"
	StatusInferred      PolicyStatus = "inferred"
	StatusConfirmed     PolicyStatus = "confirmed"
	StatusDelegated     PolicyStatus = "delegated"
	StatusUnresolved    PolicyStatus = "unresolved"
	StatusConflicting   PolicyStatus = "conflicting"
	StatusNotApplicable PolicyStatus = "not-applicable"

	LayerPlugin       GovernanceLayer = "plugin"
	LayerProfile      GovernanceLayer = "profile"
	LayerGlobal       GovernanceLayer = "global"
	LayerOrganization GovernanceLayer = "organization"
	LayerWorkspace    GovernanceLayer = "workspace"
	LayerRepository   GovernanceLayer = "repository"
	LayerDemand       GovernanceLayer = "demand"
	LayerEffective    GovernanceLayer = "effective"
)

// PolicyOption is one accepted value of an enumerated policy.
type PolicyOption struct {
	Value       string
	Description string
}

// PolicyDefinition declares a policy, its type and its default.
type PolicyDefinition struct {
	ID          string
	Domain      string
	Type        PolicyType
	Default     string
	Protected   bool
	HasMinimum  bool
	Minimum     int
	HasMaximum  bool
	Maximum     int
	Options     []PolicyOption
	Description string
}

// Accepts reports whether an enumerated policy lists the value.
func (d PolicyDefinition) Accepts(value string) bool {
	for _, option := range d.Options {
		if option.Value == value {
			return true
		}
	}
	return false
}

// PolicyAssignment is a value a layer gives to a policy.
type PolicyAssignment struct {
	ID       string
	Value    string
	Locked   bool
	Status   PolicyStatus
	Origin   string
	Decision string
}

// GovernanceLayerDocument is one layer with its assignments.
type GovernanceLayerDocument struct {
	Layer       GovernanceLayer
	Source      string
	Profile     string
	Assignments []PolicyAssignment
}

// EffectivePolicy is the value of a policy after every layer was applied.
type EffectivePolicy struct {
	Definition PolicyDefinition
	Value      string
	Layer      GovernanceLayer
	Status     PolicyStatus
	Locked     bool
	Origin     string
	Decision   string
}

// GovernanceConflict is a problem found while compiling the layers.
type GovernanceConflict struct {
	Policy   string
	Layer    GovernanceLayer
	Blocking bool
	Message  string
}

// EffectiveGovernance is the compiled governance of a project or of a demand.
type EffectiveGovernance struct {
	Profile   string
	Policies  map[string]EffectivePolicy
	Order     []string
	Conflicts []GovernanceConflict
	Hash      string
}

// Value returns the effective value of a policy.
func (g EffectiveGovernance) Value(policy string) (string, bool) {
	effective, found := g.Policies[policy]
	return effective.Value, found
}

// Is reports whether a policy has the given value.
func (g EffectiveGovernance) Is(policy string, value string) bool {
	current, found := g.Value(policy)
	return found && current == value
}

// Valid reports whether no blocking conflict was found.
func (g EffectiveGovernance) Valid() bool {
	for _, conflict := range g.Conflicts {
		if conflict.Blocking {
			return false
		}
	}
	return true
}
