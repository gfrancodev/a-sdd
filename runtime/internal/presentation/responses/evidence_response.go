package responses

import (
	"fmt"
	"sort"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/evidence"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// EvidenceResponse is one evidence.
type EvidenceResponse struct {
	ID         string   `json:"id"`
	Type       string   `json:"type"`
	Status     string   `json:"status"`
	Task       string   `json:"task,omitempty"`
	Event      string   `json:"event,omitempty"`
	Hook       string   `json:"hook,omitempty"`
	Capability string   `json:"capability,omitempty"`
	Subject    string   `json:"subject,omitempty"`
	Authority  string   `json:"authority,omitempty"`
	Command    []string `json:"command,omitempty"`
	ExitCode   int      `json:"exit_code"`
	StartedAt  string   `json:"started_at"`
	Revision   string   `json:"revision"`
	TreeState  string   `json:"tree_state"`
	Summary    string   `json:"summary,omitempty"`
	OutputPath string   `json:"output_path,omitempty"`
	Digest     string   `json:"sha256,omitempty"`
	Output     string   `json:"output,omitempty"`
}

// Lines renders the evidence as text.
func (r EvidenceResponse) Lines() []string {
	subject := r.Capability + r.Subject
	lines := []string{strings.TrimRight(fmt.Sprintf("%s %-11s %-12s %-28s %s %s", r.ID, r.Type, r.Status, subject, r.Task, r.Summary), " ")}
	if r.Output != "" {
		lines = append(lines, r.Output)
	}
	return lines
}

// EvidenceListResponse is the evidence of a demand.
type EvidenceListResponse struct {
	Evidence []EvidenceResponse `json:"evidence"`
}

// Lines renders the list as text.
func (r EvidenceListResponse) Lines() []string {
	lines := []string{}
	for _, item := range r.Evidence {
		lines = append(lines, item.Lines()[0])
	}
	return lines
}

// EvidenceMapper builds the output contracts of evidence.
type EvidenceMapper struct{}

// ToResponse maps one evidence.
func (EvidenceMapper) ToResponse(record entities.Evidence) EvidenceResponse {
	return EvidenceResponse{ID: record.ID, Type: record.Type, Status: record.Status, Task: record.Task, Event: record.Event, Hook: record.Hook, Capability: record.Capability, Subject: record.Subject, Authority: record.Authority, Command: record.Command, ExitCode: record.ExitCode, StartedAt: record.StartedAt, Revision: record.Revision, TreeState: record.TreeState, Summary: record.Summary, OutputPath: record.Output, Digest: record.Digest}
}

// ToDetail maps one evidence with its stored output.
func (m EvidenceMapper) ToDetail(detail evidence.EvidenceDetail) EvidenceResponse {
	response := m.ToResponse(detail.Evidence)
	response.Output = detail.Output
	return response
}

// ToList maps the evidence of a demand.
func (m EvidenceMapper) ToList(records []entities.Evidence) EvidenceListResponse {
	list := EvidenceListResponse{Evidence: []EvidenceResponse{}}
	for _, record := range records {
		list.Evidence = append(list.Evidence, m.ToResponse(record))
	}
	return list
}

// PolicyResponse is the effective value of a policy.
type PolicyResponse struct {
	ID        string `json:"id"`
	Value     string `json:"value"`
	Layer     string `json:"layer"`
	Status    string `json:"status"`
	Protected bool   `json:"protected"`
	Locked    bool   `json:"locked"`
	Type      string `json:"type"`
}

// ConflictResponse is a problem found while compiling governance.
type ConflictResponse struct {
	Policy   string `json:"policy"`
	Layer    string `json:"layer"`
	Blocking bool   `json:"blocking"`
	Message  string `json:"message"`
}

// GovernanceResponse is the effective governance.
type GovernanceResponse struct {
	Profile   string             `json:"profile,omitempty"`
	Hash      string             `json:"hash"`
	Valid     bool               `json:"valid"`
	Policies  []PolicyResponse   `json:"policies"`
	Conflicts []ConflictResponse `json:"conflicts"`
}

// Lines renders the governance as text.
func (r GovernanceResponse) Lines() []string {
	lines := []string{}
	for _, policy := range r.Policies {
		flags := map[bool]string{true: " protected", false: ""}[policy.Protected] + map[bool]string{true: " locked", false: ""}[policy.Locked]
		lines = append(lines, fmt.Sprintf("%-46s %-22s %-12s %s%s", policy.ID, policy.Value, policy.Layer, policy.Status, flags))
	}
	for _, conflict := range r.Conflicts {
		lines = append(lines, fmt.Sprintf("conflict in %s (%s, blocking=%t): %s", conflict.Policy, conflict.Layer, conflict.Blocking, conflict.Message))
	}
	return append(lines, fmt.Sprintf("governance: profile=%s hash=%s valid=%t policies=%d", r.Profile, r.Hash, r.Valid, len(r.Policies)))
}

// GovernanceMapper builds the output contract of governance.
type GovernanceMapper struct{}

// ToResponse maps the effective governance.
func (GovernanceMapper) ToResponse(governance entities.EffectiveGovernance) GovernanceResponse {
	response := GovernanceResponse{Profile: governance.Profile, Hash: governance.Hash, Valid: governance.Valid(), Policies: []PolicyResponse{}, Conflicts: []ConflictResponse{}}
	order := append([]string{}, governance.Order...)
	sort.Strings(order)
	for _, id := range order {
		policy := governance.Policies[id]
		response.Policies = append(response.Policies, PolicyResponse{ID: id, Value: policy.Value, Layer: string(policy.Layer), Status: string(policy.Status), Protected: policy.Definition.Protected, Locked: policy.Locked, Type: string(policy.Definition.Type)})
	}
	for _, conflict := range governance.Conflicts {
		response.Conflicts = append(response.Conflicts, ConflictResponse{Policy: conflict.Policy, Layer: string(conflict.Layer), Blocking: conflict.Blocking, Message: conflict.Message})
	}
	return response
}
