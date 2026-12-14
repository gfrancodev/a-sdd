package responses

import (
	"fmt"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/discovery"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	discoveryNextInitialize = "run asdd init to continue once the refused gate passes"
	discoveryNextRecognize  = "run asdd discover --scope project, then asdd governance drift"
	discoveryNextBaseline   = "no fingerprint is recorded; run asdd discover --scope project"
	discoveryNoRemedy       = ""
	discoveryListSeparator  = ", "
)

// DiscoverySourceResponse is the evidence of a finding: what was seen and where.
type DiscoverySourceResponse struct {
	Path       string `json:"path,omitempty"`
	Executable string `json:"executable,omitempty"`
	Text       string `json:"text,omitempty"`
}

// DiscoveryFindingResponse is one recorded fact.
type DiscoveryFindingResponse struct {
	ID          string                    `json:"id"`
	Domain      string                    `json:"domain"`
	Detector    string                    `json:"detector"`
	Confidence  string                    `json:"confidence"`
	Status      string                    `json:"status"`
	Strategy    string                    `json:"strategy"`
	Version     string                    `json:"version,omitempty"`
	Description string                    `json:"description"`
	Sources     []DiscoverySourceResponse `json:"sources"`
}

// Lines renders the finding as text, with the first piece of its evidence.
func (r DiscoveryFindingResponse) Lines() []string {
	version := ""
	if r.Version != "" {
		version = " " + r.Version
	}
	lines := []string{fmt.Sprintf("%s%s [%s, %s, %s] %s", r.ID, version, r.Confidence, r.Status, r.Strategy, r.Description)}
	if len(r.Sources) == 0 {
		return lines
	}
	more := ""
	if len(r.Sources) > 1 {
		more = fmt.Sprintf(" (+%d more)", len(r.Sources)-1)
	}
	return append(lines, "  evidence: "+strings.TrimSpace(r.Sources[0].Path+r.Sources[0].Executable+" "+r.Sources[0].Text)+more+", detector "+r.Detector)
}

// DiscoveryRecordResponse is the record of one scope.
type DiscoveryRecordResponse struct {
	Scope       string                     `json:"scope"`
	GeneratedAt string                     `json:"generated_at"`
	Fingerprint string                     `json:"fingerprint,omitempty"`
	Findings    []DiscoveryFindingResponse `json:"findings"`
}

// DiscoveryCapabilityResponse tells what happened to the commands found for a capability.
type DiscoveryCapabilityResponse struct {
	Capability string   `json:"capability"`
	Action     string   `json:"action"`
	Detector   string   `json:"detector,omitempty"`
	Command    []string `json:"command,omitempty"`
	Candidates int      `json:"candidates"`
}

// DiscoveryAlternativeResponse is a value that was found for a policy and not applied.
type DiscoveryAlternativeResponse struct {
	Value      string   `json:"value"`
	Confidence string   `json:"confidence"`
	Detectors  []string `json:"detectors"`
}

// DiscoveryPolicyResponse tells what happened to the detected value of a policy.
type DiscoveryPolicyResponse struct {
	Policy       string                         `json:"policy"`
	Value        string                         `json:"value,omitempty"`
	Confidence   string                         `json:"confidence,omitempty"`
	Action       string                         `json:"action"`
	Reason       string                         `json:"reason"`
	Detectors    []string                       `json:"detectors"`
	Alternatives []DiscoveryAlternativeResponse `json:"alternatives"`
}

// DiscoveryResponse is the result of a discovery.
type DiscoveryResponse struct {
	Records            []DiscoveryRecordResponse     `json:"records"`
	DetectorsEvaluated int                           `json:"detectors_evaluated"`
	DetectorsMatched   int                           `json:"detectors_matched"`
	Fingerprint        string                        `json:"fingerprint,omitempty"`
	WatchedFiles       int                           `json:"watched_files"`
	CapabilitiesSaved  bool                          `json:"capabilities_changed"`
	Capabilities       []DiscoveryCapabilityResponse `json:"capabilities"`
	GovernanceSaved    bool                          `json:"governance_changed"`
	Policies           []DiscoveryPolicyResponse     `json:"policies"`
	ProjectState       string                        `json:"project_state,omitempty"`
	Transitions        []TransitionResponse          `json:"transitions"`
}

// Lines renders the discovery as text.
func (r DiscoveryResponse) Lines() []string {
	lines := []string{fmt.Sprintf("detectors: %d matched of %d evaluated", r.DetectorsMatched, r.DetectorsEvaluated)}
	for _, record := range r.Records {
		lines = append(lines, fmt.Sprintf("%s: %d findings", record.Scope, len(record.Findings)))
		for _, finding := range record.Findings {
			lines = append(lines, indent(finding.Lines())...)
		}
	}
	for _, capability := range r.Capabilities {
		lines = append(lines, fmt.Sprintf("capability %s: %s (%d candidates) %s", capability.Capability, capability.Action, capability.Candidates, strings.Join(capability.Command, " ")))
	}
	for _, policy := range r.Policies {
		lines = append(lines, fmt.Sprintf("policy %s: %s %s", policy.Policy, policy.Action, policy.Value), "  "+policy.Reason)
	}
	if r.Fingerprint != "" {
		lines = append(lines, fmt.Sprintf("fingerprint: %s over %d watched files", r.Fingerprint, r.WatchedFiles))
	}
	for _, transition := range r.Transitions {
		lines = append(lines, transition.Lines()...)
	}
	if r.ProjectState != "" {
		lines = append(lines, "project state: "+r.ProjectState)
	}
	return lines
}

// DiscoveryMapper builds the output contract of a discovery.
type DiscoveryMapper struct{}

// ToResponse maps the result of a discovery.
func (m DiscoveryMapper) ToResponse(result discovery.DiscoverResult) DiscoveryResponse {
	response := m.ToRecognition(result.Recognition)
	response.ProjectState, response.Transitions = result.State, TransitionMapper{}.ToResponses(result.Transitions)
	return response
}

// ToRecognition maps what one run of the detectors found and derived.
func (m DiscoveryMapper) ToRecognition(recognition discovery.Recognition) DiscoveryResponse {
	response := DiscoveryResponse{Records: []DiscoveryRecordResponse{}, DetectorsEvaluated: recognition.Evaluated, DetectorsMatched: recognition.Matched, Fingerprint: recognition.Fingerprint, WatchedFiles: recognition.Watched, CapabilitiesSaved: recognition.Capabilities.Changed, Capabilities: []DiscoveryCapabilityResponse{}, GovernanceSaved: recognition.Governance.Changed, Policies: []DiscoveryPolicyResponse{}, Transitions: []TransitionResponse{}}
	for _, record := range recognition.Records {
		response.Records = append(response.Records, DiscoveryRecordResponse{Scope: string(record.Scope), GeneratedAt: record.GeneratedAt, Fingerprint: record.Fingerprint, Findings: m.ToFindings(record.Findings)})
	}
	for _, outcome := range recognition.Capabilities.Outcomes {
		response.Capabilities = append(response.Capabilities, DiscoveryCapabilityResponse{Capability: outcome.Capability, Action: outcome.Action, Detector: outcome.Detector, Command: outcome.Command, Candidates: outcome.Candidates})
	}
	for _, outcome := range recognition.Governance.Outcomes {
		policy := DiscoveryPolicyResponse{Policy: outcome.Policy, Value: outcome.Value, Confidence: outcome.Confidence, Action: outcome.Action, Reason: outcome.Reason, Detectors: append([]string{}, outcome.Detectors...), Alternatives: []DiscoveryAlternativeResponse{}}
		for _, alternative := range outcome.Alternatives {
			policy.Alternatives = append(policy.Alternatives, DiscoveryAlternativeResponse{Value: alternative.Value, Confidence: alternative.Confidence, Detectors: alternative.Detectors})
		}
		response.Policies = append(response.Policies, policy)
	}
	return response
}

// ToFinding maps one finding.
func (DiscoveryMapper) ToFinding(finding entities.DiscoveryFinding) DiscoveryFindingResponse {
	response := DiscoveryFindingResponse{ID: finding.ID, Domain: finding.Domain, Detector: finding.Detector, Confidence: finding.Confidence, Status: finding.Status, Strategy: finding.Strategy, Version: finding.Version, Description: finding.Description, Sources: []DiscoverySourceResponse{}}
	for _, source := range finding.Sources {
		response.Sources = append(response.Sources, DiscoverySourceResponse{Path: source.Path, Executable: source.Executable, Text: source.Text})
	}
	return response
}

// ToFindings maps several findings.
func (m DiscoveryMapper) ToFindings(findings []entities.DiscoveryFinding) []DiscoveryFindingResponse {
	responses := make([]DiscoveryFindingResponse, 0, len(findings))
	for _, finding := range findings {
		responses = append(responses, m.ToFinding(finding))
	}
	return responses
}

// DiscoveryRecordedFindingResponse is the result of recording a finding on the word of an agent.
type DiscoveryRecordedFindingResponse struct {
	Finding  DiscoveryFindingResponse `json:"finding"`
	Replaced bool                     `json:"replaced"`
	Recorded int                      `json:"recorded"`
}

// Lines renders the recorded finding as text.
func (r DiscoveryRecordedFindingResponse) Lines() []string {
	verb := map[bool]string{true: "replaced", false: "recorded"}[r.Replaced]
	return append([]string{fmt.Sprintf("%s as inferred; %d findings recorded by agents", verb, r.Recorded)}, indent(r.Finding.Lines())...)
}

// DiscoveryRecordedFindingMapper builds the output contract of a recorded finding.
type DiscoveryRecordedFindingMapper struct{}

// ToResponse maps the result of recording a finding.
func (DiscoveryRecordedFindingMapper) ToResponse(result discovery.RecordFindingResult) DiscoveryRecordedFindingResponse {
	return DiscoveryRecordedFindingResponse{Finding: DiscoveryMapper{}.ToFinding(result.Finding), Replaced: result.Replaced, Recorded: result.Recorded}
}

// DiscoveryInitializationResponse is the result of initializing a project.
type DiscoveryInitializationResponse struct {
	Project     string               `json:"project"`
	Name        string               `json:"name"`
	Profile     string               `json:"profile"`
	State       string               `json:"state"`
	Ready       bool                 `json:"ready"`
	Created     bool                 `json:"created"`
	Written     []string             `json:"written"`
	Recognized  bool                 `json:"recognized"`
	Discovery   DiscoveryResponse    `json:"discovery"`
	Transitions []TransitionResponse `json:"transitions"`
	Next        string               `json:"next,omitempty"`
}

// Lines renders the initialization as text.
func (r DiscoveryInitializationResponse) Lines() []string {
	verb := map[bool]string{true: "created", false: "kept"}[r.Created]
	lines := []string{fmt.Sprintf("project %s (%s), profile %s: record %s", r.Project, r.Name, r.Profile, verb)}
	if len(r.Written) > 0 {
		lines = append(lines, "written under .sdd: "+strings.Join(r.Written, discoveryListSeparator))
	}
	if r.Recognized {
		lines = append(lines, fmt.Sprintf("discovery: %d detectors matched of %d, %d capabilities derived, %d policies reconciled", r.Discovery.DetectorsMatched, r.Discovery.DetectorsEvaluated, len(r.Discovery.Capabilities), len(r.Discovery.Policies)))
	}
	for _, record := range r.Discovery.Records {
		lines = append(lines, fmt.Sprintf("  %s: %d findings", record.Scope, len(record.Findings)))
	}
	for _, transition := range r.Transitions {
		lines = append(lines, transition.Lines()...)
	}
	lines = append(lines, "project state: "+r.State)
	if r.Next != "" {
		lines = append(lines, "next: "+r.Next)
	}
	return lines
}

// DiscoveryInitializationMapper builds the output contract of an initialization.
type DiscoveryInitializationMapper struct{}

// ToResponse maps the result of an initialization.
func (DiscoveryInitializationMapper) ToResponse(result discovery.InitializeProjectResult) DiscoveryInitializationResponse {
	response := DiscoveryInitializationResponse{Project: result.Record.ID, Name: result.Record.Name, Profile: result.Record.Profile, State: result.State, Ready: result.Ready(), Created: result.Created, Written: append([]string{}, result.Written...), Recognized: result.Recognized, Discovery: DiscoveryMapper{}.ToRecognition(result.Recognition), Transitions: TransitionMapper{}.ToResponses(result.Transitions)}
	if !result.Ready() {
		response.Next = discoveryNextInitialize
	}
	return response
}

// DiscoveryCheckResponse is one check of the doctor.
type DiscoveryCheckResponse struct {
	ID       string `json:"id"`
	Group    string `json:"group"`
	Status   string `json:"status"`
	Blocking bool   `json:"blocking"`
	Observed string `json:"observed"`
	Remedy   string `json:"remedy,omitempty"`
}

// DiscoveryDiagnosisResponse is the health report of the doctor.
type DiscoveryDiagnosisResponse struct {
	Healthy  bool                     `json:"healthy"`
	Passed   int                      `json:"passed"`
	Warnings int                      `json:"warnings"`
	Failed   int                      `json:"failed"`
	Checks   []DiscoveryCheckResponse `json:"checks"`
	// Harnesses are the harnesses the plugin has an adapter for, found or not on this machine.
	Harnesses []DiscoveryHarnessResponse `json:"harnesses"`
}

// DiscoveryHarnessResponse is one harness: whether discovery found it and what its adapter
// enforces. Integration is the compatibility level of the adapter, L1 to L5.
type DiscoveryHarnessResponse struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Detected     bool     `json:"detected"`
	Version      string   `json:"version,omitempty"`
	Integration  string   `json:"integration"`
	Verification string   `json:"verification"`
	Enforces     []string `json:"enforces"`
	Missing      []string `json:"missing"`
	Limitations  []string `json:"limitations"`
}

// Lines renders the harness as text.
func (r DiscoveryHarnessResponse) Lines() []string {
	found := map[bool]string{true: "detected " + r.Version, false: "not found"}[r.Detected]
	return []string{fmt.Sprintf("%-8s %-24s %s, adapter %s %s", "harness", r.ID, strings.TrimSpace(found), r.Integration, r.Verification)}
}

// Lines renders the diagnosis as text.
func (r DiscoveryDiagnosisResponse) Lines() []string {
	lines := []string{}
	for _, check := range r.Checks {
		lines = append(lines, fmt.Sprintf("%-8s %-24s %s", check.Status, check.ID, check.Observed))
		if check.Remedy != discoveryNoRemedy {
			lines = append(lines, "         fix: "+check.Remedy)
		}
	}
	for _, harness := range r.Harnesses {
		lines = append(lines, harness.Lines()...)
	}
	verdict := map[bool]string{true: "healthy", false: "a blocking check failed"}[r.Healthy]
	return append(lines, fmt.Sprintf("doctor: %s (%d passed, %d warnings, %d failed)", verdict, r.Passed, r.Warnings, r.Failed))
}

// DiscoveryDiagnosisMapper builds the output contract of the doctor.
type DiscoveryDiagnosisMapper struct{}

// ToResponse maps a diagnosis.
func (DiscoveryDiagnosisMapper) ToResponse(diagnosis entities.DiscoveryDiagnosis) DiscoveryDiagnosisResponse {
	response := DiscoveryDiagnosisResponse{Healthy: diagnosis.Healthy(), Passed: diagnosis.Count(entities.DiscoveryCheckPassed), Warnings: diagnosis.Count(entities.DiscoveryCheckWarning), Failed: diagnosis.Count(entities.DiscoveryCheckFailed), Checks: []DiscoveryCheckResponse{}, Harnesses: []DiscoveryHarnessResponse{}}
	for _, check := range diagnosis.Checks {
		response.Checks = append(response.Checks, DiscoveryCheckResponse{ID: check.ID, Group: check.Group, Status: check.Status, Blocking: check.Blocking, Observed: check.Observed, Remedy: check.Remedy})
	}
	for _, harness := range diagnosis.Harnesses {
		response.Harnesses = append(response.Harnesses, DiscoveryHarnessResponse{
			ID: harness.Harness, Name: harness.Name, Detected: harness.Detected, Version: harness.Version, Integration: harness.Level, Verification: harness.Verification,
			Enforces: append([]string{}, harness.Supported...), Missing: append([]string{}, harness.Unsupported...), Limitations: append([]string{}, harness.Limitations...),
		})
	}
	return response
}

// DiscoveryChangeResponse is one watched file that differs from its recorded hash.
type DiscoveryChangeResponse struct {
	Path string `json:"path"`
	Kind string `json:"kind"`
}

// DiscoveryDriftedPolicyResponse is a policy whose detected value depends on a changed file.
type DiscoveryDriftedPolicyResponse struct {
	Policy    string   `json:"policy"`
	Value     string   `json:"value"`
	Status    string   `json:"status"`
	Detectors []string `json:"detectors"`
}

// DiscoveryDriftResponse is the comparison of the recorded fingerprint with the current one.
type DiscoveryDriftResponse struct {
	Recorded           bool                             `json:"recorded"`
	Drifted            bool                             `json:"drifted"`
	Announced          bool                             `json:"announced"`
	StoredFingerprint  string                           `json:"stored_fingerprint,omitempty"`
	CurrentFingerprint string                           `json:"current_fingerprint,omitempty"`
	ProjectState       string                           `json:"project_state,omitempty"`
	Changes            []DiscoveryChangeResponse        `json:"changes"`
	Detectors          []string                         `json:"detectors"`
	Findings           []string                         `json:"findings"`
	Policies           []DiscoveryDriftedPolicyResponse `json:"policies"`
	Next               string                           `json:"next,omitempty"`
}

// Lines renders the drift as text.
func (r DiscoveryDriftResponse) Lines() []string {
	if !r.Recorded {
		return []string{"drift: unknown, " + r.Next}
	}
	if !r.Drifted {
		return []string{"drift: none, the fingerprint " + r.CurrentFingerprint + " is current", "project state: " + r.ProjectState}
	}
	lines := []string{fmt.Sprintf("drift: %d watched files changed", len(r.Changes))}
	for _, change := range r.Changes {
		lines = append(lines, fmt.Sprintf("  %-8s %s", change.Kind, change.Path))
	}
	lines = append(lines, fmt.Sprintf("detectors that read them: %d", len(r.Detectors)))
	for _, policy := range r.Policies {
		lines = append(lines, fmt.Sprintf("  policy %s = %s (%s) read by %s", policy.Policy, policy.Value, policy.Status, strings.Join(policy.Detectors, discoveryListSeparator)))
	}
	if len(r.Findings) > 0 {
		lines = append(lines, "findings to review: "+strings.Join(r.Findings, discoveryListSeparator))
	}
	announced := map[bool]string{true: "project.drift-detected emitted", false: "already announced"}[r.Announced]
	return append(lines, "event: "+announced, "project state: "+r.ProjectState, "next: "+r.Next)
}

// DiscoveryDriftMapper builds the output contract of the drift.
type DiscoveryDriftMapper struct{}

// ToResponse maps a drift.
func (DiscoveryDriftMapper) ToResponse(drift entities.DiscoveryDrift) DiscoveryDriftResponse {
	response := DiscoveryDriftResponse{Recorded: drift.Recorded, Drifted: drift.Drifted, Announced: drift.Announced, StoredFingerprint: drift.Stored, CurrentFingerprint: drift.Current, ProjectState: drift.State, Changes: []DiscoveryChangeResponse{}, Detectors: append([]string{}, drift.Detectors...), Findings: append([]string{}, drift.Findings...), Policies: []DiscoveryDriftedPolicyResponse{}}
	for _, change := range drift.Changes {
		response.Changes = append(response.Changes, DiscoveryChangeResponse{Path: change.Path, Kind: change.Kind})
	}
	for _, policy := range drift.Policies {
		response.Policies = append(response.Policies, DiscoveryDriftedPolicyResponse{Policy: policy.Policy, Value: policy.Value, Status: policy.Status, Detectors: policy.Detectors})
	}
	if !drift.Recorded {
		response.Next = discoveryNextBaseline
	}
	if drift.Drifted {
		response.Next = discoveryNextRecognize
	}
	return response
}
