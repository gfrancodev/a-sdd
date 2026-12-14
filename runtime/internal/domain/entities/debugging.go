package entities

const (
	DebugStatusOpen      = "open"
	DebugStatusDiagnosed = "diagnosed"
	DebugStatusResolved  = "resolved"
	DebugStatusVerified  = "verified"
	DebugStatusBlocked   = "blocked"

	ReproductionConfirmed     = "confirmed"
	ReproductionNotReproduced = "not-reproduced"

	HypothesisProposed     = "proposed"
	HypothesisConfirmed    = "confirmed"
	HypothesisRefuted      = "refuted"
	HypothesisInconclusive = "inconclusive"
)

// DebugStrategy is a way to investigate one family of failures.
type DebugStrategy struct {
	ID           string
	Workflow     string
	Description  string
	Signals      []string
	Capabilities []string
	Steps        []DebugStep
}

// DebugStep is one step of a strategy.
type DebugStep struct {
	ID   string
	Text string
}

// DebugProhibition is something a debugging agent never does.
type DebugProhibition struct {
	ID   string
	Text string
}

// DebugCatalog is the strategies and prohibitions of the protocol.
type DebugCatalog struct {
	Prohibitions []DebugProhibition
	Strategies   []DebugStrategy
}

// DebugReproduction tells whether the failure was reproduced and with which evidence.
type DebugReproduction struct {
	Status   string
	Evidence []string
	Note     string
}

// DebugHypothesis is one candidate cause and what testing it showed.
type DebugHypothesis struct {
	ID          string
	Status      string
	Description string
	Evidence    []string
	Note        string
}

// DebugRootCause is the cause a confirmed hypothesis established.
type DebugRootCause struct {
	Hypothesis string
	Text       string
	At         string
}

// DebugResolution is the correction and the test that keeps the failure from coming back.
type DebugResolution struct {
	Text           string
	RegressionTest string
	At             string
}

// DebugSession is one hypothesis-driven investigation of a failure.
type DebugSession struct {
	ID           string
	Demand       string
	Task         string
	Strategy     string
	Status       string
	CreatedAt    string
	Version      string
	Symptom      string
	Expected     string
	Reproduction *DebugReproduction
	Hypotheses   []DebugHypothesis
	RootCause    *DebugRootCause
	Resolution   *DebugResolution
	Verification []string
	VerifiedAt   string
	Blocked      string
}

// InvestigationRequest is a failed verification of a task that may need a debug session.
type InvestigationRequest struct {
	Demand   string
	Task     string
	Symptom  string
	Failures int
}

// ToolPreference is a capability a need prefers, in order, and why.
type ToolPreference struct {
	Capability string
	Reason     string
}

// ToolNeed is something an agent needs to do and the capabilities that do it best.
type ToolNeed struct {
	ID          string
	Description string
	Prefer      []ToolPreference
	Fallback    string
}

// ToolRouteOption is a preferred capability and whether a provider performs it here.
type ToolRouteOption struct {
	Capability string
	Reason     string
	Resolved   bool
	Provider   string
}

// ToolRoute is the answer for a need: the first capability the project can perform, or the fallback.
type ToolRoute struct {
	Need     ToolNeed
	Chosen   string
	Options  []ToolRouteOption
	Fallback bool
}

// ToolCandidate is a tool that could provide a missing capability.
type ToolCandidate struct {
	Name   string
	Kind   string
	Reason string
}

// ToolRecommendation suggests a capability the project would use but cannot perform yet.
type ToolRecommendation struct {
	ID           string
	Capability   string
	WhenFindings []string
	Reason       string
	Candidates   []ToolCandidate
}

// ToolRecommendationMatch is a recommendation the findings of the project trigger.
type ToolRecommendationMatch struct {
	Recommendation ToolRecommendation
	Findings       []string
}

// ToolRecommendationReport is what the findings recommend and how tools.installation lets an agent
// install it. The runtime never installs anything.
type ToolRecommendationReport struct {
	Installation string
	Matches      []ToolRecommendationMatch
}
