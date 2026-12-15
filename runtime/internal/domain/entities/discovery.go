package entities

// DiscoveryScope names what a detector observes and where its findings are recorded.
type DiscoveryScope string

const (
	DiscoveryScopeMachine DiscoveryScope = "machine"
	DiscoveryScopeHarness DiscoveryScope = "harness"
	DiscoveryScopeProject DiscoveryScope = "project"

	DiscoveryModeAll = "all"
	DiscoveryModeAny = "any"

	DiscoveryMatcherExecutable  = "executable"
	DiscoveryMatcherFile        = "file"
	DiscoveryMatcherDirectory   = "directory"
	DiscoveryMatcherGlob        = "glob"
	DiscoveryMatcherJSONValue   = "json-value"
	DiscoveryMatcherTextMatch   = "text-match"
	DiscoveryMatcherEnvironment = "environment-variable"

	DiscoveryConfidenceHigh   = "high"
	DiscoveryConfidenceMedium = "medium"
	DiscoveryConfidenceLow    = "low"

	DiscoveryStatusDetected    = "detected"
	DiscoveryStatusInferred    = "inferred"
	DiscoveryStatusConfirmed   = "confirmed"
	DiscoveryStatusConflicting = "conflicting"

	DiscoveryStrategyAdopt      = "adopt"
	DiscoveryStrategyComplement = "complement"
	DiscoveryStrategyImprove    = "improve"
	DiscoveryStrategyNone       = "none"

	DiscoveryLevelRequired    = "required"
	DiscoveryLevelRecommended = "recommended"
	DiscoveryLevelOptional    = "optional"

	DiscoveryCheckPassed  = "passed"
	DiscoveryCheckWarning = "warning"
	DiscoveryCheckFailed  = "failed"

	DiscoveryPolicyAdopted     = "adopted"
	DiscoveryPolicyRecommended = "recommended"
	DiscoveryPolicyNoted       = "noted"
	DiscoveryPolicyKept        = "kept"
	DiscoveryPolicyProtected   = "protected"
	DiscoveryPolicyLocked      = "locked"
	DiscoveryPolicyConflicting = "conflicting"
	DiscoveryPolicyRejected    = "rejected"
	DiscoveryPolicyStale       = "stale"

	DiscoveryCapabilityDerived = "derived"
	DiscoveryCapabilityKept    = "kept"
	DiscoveryCapabilityUnknown = "unknown"

	DiscoveryChangeModified = "changed"
	DiscoveryChangeAdded    = "added"
	DiscoveryChangeRemoved  = "removed"

	DiscoveryOriginProvider = "discovery"

	// DiscoveryContentLimit is how many bytes of a file discovery reads at most.
	DiscoveryContentLimit = 8 << 20
)

// DiscoveryScopes lists the scopes in the order they are recognized.
var DiscoveryScopes = []DiscoveryScope{DiscoveryScopeMachine, DiscoveryScopeHarness, DiscoveryScopeProject}

// DiscoveryMatcher is one fact a detector looks for.
type DiscoveryMatcher struct {
	Kind            string
	Name            string
	Path            string
	Pattern         string
	NotPattern      string
	Pointer         string
	VersionArgument string
	VersionPattern  string
}

// ProbesVersion reports whether the matcher declares a version command and how to read it.
func (m DiscoveryMatcher) ProbesVersion() bool {
	return m.Kind == DiscoveryMatcherExecutable && m.VersionArgument != "" && m.VersionPattern != ""
}

// DiscoveryFindingYield is a finding a detector reports when it matches.
type DiscoveryFindingYield struct {
	ID          string
	Confidence  string
	Strategy    string
	Description string
}

// DiscoveryCapabilityYield is a command a detector proposes as the provider of a capability.
type DiscoveryCapabilityYield struct {
	ID         string
	Confidence string
	Priority   int
	Command    []string
}

// DiscoveryPolicyYield is a policy value a detector reads from the project.
type DiscoveryPolicyYield struct {
	ID         string
	Value      string
	Confidence string
}

// DiscoveryDetector recognizes one thing that already exists.
type DiscoveryDetector struct {
	ID           string
	Set          string
	Domain       string
	Scope        DiscoveryScope
	Description  string
	Mode         string
	Order        int
	Matchers     []DiscoveryMatcher
	Findings     []DiscoveryFindingYield
	Capabilities []DiscoveryCapabilityYield
	Policies     []DiscoveryPolicyYield
}

// Reads returns the paths and glob patterns the detector inspects.
func (d DiscoveryDetector) Reads() []string {
	reads := []string{}
	for _, matcher := range d.Matchers {
		for _, location := range []string{matcher.Path, globPattern(matcher)} {
			if location != "" {
				reads = append(reads, location)
			}
		}
	}
	return reads
}

func globPattern(matcher DiscoveryMatcher) string {
	if matcher.Kind != DiscoveryMatcherGlob {
		return ""
	}
	return matcher.Pattern
}

// DiscoverySource is the evidence of a finding: what was seen and where.
type DiscoverySource struct {
	Path       string
	Executable string
	Text       string
}

// DiscoveryMatch is a detector that matched, with the evidence of every matcher that held.
type DiscoveryMatch struct {
	Detector DiscoveryDetector
	Sources  []DiscoverySource
	Version  string
}

// DiscoveryFinding is one recorded fact about the machine, the harness or the project.
type DiscoveryFinding struct {
	ID          string
	Domain      string
	Detector    string
	Confidence  string
	Status      string
	Strategy    string
	Version     string
	Description string
	Sources     []DiscoverySource
}

// DiscoveryRecord is the record of the findings of one scope.
type DiscoveryRecord struct {
	Scope       DiscoveryScope
	GeneratedAt string
	Fingerprint string
	Findings    []DiscoveryFinding
}

// Finding returns one finding by identifier.
func (r DiscoveryRecord) Finding(id string) (DiscoveryFinding, bool) {
	for _, finding := range r.Findings {
		if finding.ID == id {
			return finding, true
		}
	}
	return DiscoveryFinding{}, false
}

// DiscoveryFileFingerprint is the recorded hash of one file governance was derived from.
type DiscoveryFileFingerprint struct {
	Path   string
	Digest string
}

// DiscoveryFingerprintSet is the hash of every watched file of a project.
type DiscoveryFingerprintSet struct {
	GeneratedAt string
	Files       []DiscoveryFileFingerprint
}

// DiscoveryFingerprintChange is one watched file that differs from its recorded hash.
type DiscoveryFingerprintChange struct {
	Path string
	Kind string
}

// DiscoveryRequirement is a tool the plugin needs from the machine and what it enables.
type DiscoveryRequirement struct {
	ID             string
	Detector       string
	Level          string
	MinimumVersion string
	Enables        []string
	Description    string
}

// DiscoveryReconciliation holds the parameters that settle detector yields that disagree.
type DiscoveryReconciliation struct {
	Refinements      map[string][]string
	ExclusiveAspects []string
}

// DiscoveryPolicyAlternative is one value detectors yielded for a policy.
type DiscoveryPolicyAlternative struct {
	Value      string
	Confidence string
	Detectors  []string
	Sources    []DiscoverySource
}

// DiscoveryPolicyOutcome tells what reconciliation did with the detected values of a policy.
type DiscoveryPolicyOutcome struct {
	Policy       string
	Value        string
	Confidence   string
	Action       string
	Reason       string
	Detectors    []string
	Sources      []DiscoverySource
	Alternatives []DiscoveryPolicyAlternative
}

// DiscoveryGovernanceDerivation is the repository layer after the detected values were reconciled.
type DiscoveryGovernanceDerivation struct {
	Layer    GovernanceLayerDocument
	Changed  bool
	Outcomes []DiscoveryPolicyOutcome
}

// DiscoveryCapabilityOutcome tells what derivation did with the candidates of a capability.
type DiscoveryCapabilityOutcome struct {
	Capability string
	Action     string
	Detector   string
	Command    []string
	Candidates int
}

// DiscoveryCapabilityDerivation is the project capability register after detection.
type DiscoveryCapabilityDerivation struct {
	Capabilities []Capability
	Changed      bool
	Outcomes     []DiscoveryCapabilityOutcome
}

// DiscoveryToolObservation is what a live probe of a required tool observed.
type DiscoveryToolObservation struct {
	Requirement DiscoveryRequirement
	Known       bool
	Available   bool
	Runs        bool
	Version     string
	Satisfied   bool
	Observed    string
}

// DiscoveryDiagnosisCheck is one check of the doctor.
type DiscoveryDiagnosisCheck struct {
	ID       string
	Group    string
	Status   string
	Blocking bool
	Observed string
	Remedy   string
}

// DiscoveryDiagnosis is the health report of the machine, the harness, the plugin and the project.
type DiscoveryDiagnosis struct {
	Checks    []DiscoveryDiagnosisCheck
	Harnesses []HarnessSupport
}

// HarnessSupport is one harness the plugin has an adapter for: whether harness discovery found
// it on this machine and what its adapter can and cannot enforce.
type HarnessSupport struct {
	Harness      string
	Name         string
	Detected     bool
	Version      string
	Level        string
	Verification string
	Supported    []string
	Unsupported  []string
	Limitations  []string
}

// Healthy reports whether no blocking check failed.
func (d DiscoveryDiagnosis) Healthy() bool {
	for _, check := range d.Checks {
		if check.Blocking && check.Status == DiscoveryCheckFailed {
			return false
		}
	}
	return true
}

// Count returns how many checks have a status.
func (d DiscoveryDiagnosis) Count(status string) int {
	count := 0
	for _, check := range d.Checks {
		if check.Status == status {
			count++
		}
	}
	return count
}

// DiscoveryDriftedPolicy is a policy whose detected value depends on a changed file.
type DiscoveryDriftedPolicy struct {
	Policy    string
	Value     string
	Status    string
	Detectors []string
}

// DiscoveryDrift compares the recorded fingerprint of a project with the current one.
type DiscoveryDrift struct {
	Recorded  bool
	Drifted   bool
	Announced bool
	Stored    string
	Current   string
	State     string
	Changes   []DiscoveryFingerprintChange
	Detectors []string
	Findings  []string
	Policies  []DiscoveryDriftedPolicy
}
