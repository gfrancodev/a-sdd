package responses

import (
	"fmt"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/control"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// CheckResponse is one check of a gate.
type CheckResponse struct {
	Kind        string `json:"kind"`
	ID          string `json:"id,omitempty"`
	Status      string `json:"status"`
	Message     string `json:"message,omitempty"`
	Description string `json:"description,omitempty"`
}

// GateResponse is the result of evaluating a gate.
type GateResponse struct {
	ID          string          `json:"id"`
	Title       string          `json:"title,omitempty"`
	Scope       string          `json:"scope"`
	Enforcement string          `json:"enforcement"`
	Status      string          `json:"status"`
	Passed      bool            `json:"passed"`
	Checks      []CheckResponse `json:"checks"`
}

// Lines renders the gate as text.
func (r GateResponse) Lines() []string {
	lines := []string{fmt.Sprintf("gate %s: %s", r.ID, r.Status)}
	for _, check := range r.Checks {
		if check.Status == entities.OutcomeFailed {
			lines = append(lines, "  failed "+check.Kind+": "+check.Message)
		}
	}
	return lines
}

// GateListResponse is the list of declared gates.
type GateListResponse struct {
	Gates []GateResponse `json:"gates"`
}

// Lines renders the list as text.
func (r GateListResponse) Lines() []string {
	lines := []string{}
	for _, gate := range r.Gates {
		lines = append(lines, fmt.Sprintf("%-40s %-8s %s", gate.ID, gate.Scope, gate.Title))
	}
	return lines
}

// GateMapper builds the output contracts of gates.
type GateMapper struct{}

// ToResponse maps a gate result.
func (GateMapper) ToResponse(result entities.GateResult) GateResponse {
	response := GateResponse{ID: result.Gate.ID, Title: result.Gate.Title, Scope: result.Gate.Scope, Enforcement: result.Gate.Enforcement, Status: result.Status, Passed: result.Passed(), Checks: []CheckResponse{}}
	for _, check := range result.Checks {
		response.Checks = append(response.Checks, CheckResponse{Kind: check.Check.Kind, ID: check.Check.ID, Status: check.Status, Message: check.Message, Description: check.Check.Description})
	}
	return response
}

// ToResponses maps several gate results.
func (m GateMapper) ToResponses(results []entities.GateResult) []GateResponse {
	responses := make([]GateResponse, 0, len(results))
	for _, result := range results {
		responses = append(responses, m.ToResponse(result))
	}
	return responses
}

// ToList maps the declared gates.
func (GateMapper) ToList(gates []entities.Gate) GateListResponse {
	list := GateListResponse{Gates: []GateResponse{}}
	for _, gate := range gates {
		list.Gates = append(list.Gates, GateResponse{ID: gate.ID, Title: gate.Title, Scope: gate.Scope, Enforcement: gate.Enforcement, Checks: []CheckResponse{}})
	}
	return list
}

// HookResultResponse is the result of one hook.
type HookResultResponse struct {
	Hook      string   `json:"hook"`
	Status    string   `json:"status"`
	Mandatory bool     `json:"mandatory"`
	Message   string   `json:"message,omitempty"`
	Evidence  []string `json:"evidence"`
}

// HookRunResponse is the result of emitting an event.
type HookRunResponse struct {
	Event    string               `json:"event"`
	Revision string               `json:"revision"`
	Blocked  bool                 `json:"blocked"`
	Results  []HookResultResponse `json:"results"`
}

// Lines renders the run as text.
func (r HookRunResponse) Lines() []string {
	lines := []string{fmt.Sprintf("event %s: %d hooks, blocked=%t", r.Event, len(r.Results), r.Blocked)}
	for _, result := range r.Results {
		lines = append(lines, strings.TrimRight(fmt.Sprintf("  %-8s %s %s", result.Status, result.Hook, result.Message), " "))
	}
	return lines
}

// HookRunMapper builds the output contract of hook runs.
type HookRunMapper struct{}

// ToResponse maps a hook run.
func (HookRunMapper) ToResponse(run entities.HookRun) HookRunResponse {
	response := HookRunResponse{Event: run.Event, Revision: run.Revision.Tree, Blocked: run.Blocked(), Results: []HookResultResponse{}}
	for _, result := range run.Results {
		item := HookResultResponse{Hook: result.Hook.ID, Status: result.Status, Mandatory: result.Mandatory, Message: result.Message, Evidence: []string{}}
		for _, evidence := range result.Evidence {
			item.Evidence = append(item.Evidence, evidence.ID)
		}
		response.Results = append(response.Results, item)
	}
	return response
}

// ToResponses maps several hook runs.
func (m HookRunMapper) ToResponses(runs []entities.HookRun) []HookRunResponse {
	responses := make([]HookRunResponse, 0, len(runs))
	for _, run := range runs {
		responses = append(responses, m.ToResponse(run))
	}
	return responses
}

// HookResponse is a declared hook.
type HookResponse struct {
	ID           string   `json:"id"`
	Event        string   `json:"event"`
	Order        int      `json:"order"`
	Blocking     bool     `json:"blocking"`
	Origin       string   `json:"origin"`
	Enabled      bool     `json:"enabled"`
	Capabilities []string `json:"capabilities"`
}

// HookListResponse is the list of hooks.
type HookListResponse struct {
	Hooks []HookResponse `json:"hooks"`
}

// Lines renders the list as text.
func (r HookListResponse) Lines() []string {
	lines := []string{}
	for _, hook := range r.Hooks {
		state := map[bool]string{true: "on", false: "off"}[hook.Enabled]
		lines = append(lines, fmt.Sprintf("%-3s %-28s %-26s %s", state, hook.Event, hook.ID, strings.Join(hook.Capabilities, " ")))
	}
	return lines
}

// HookListMapper builds the output contract of the list of hooks.
type HookListMapper struct{}

// ToResponse maps the listing.
func (HookListMapper) ToResponse(listing control.HookListing) HookListResponse {
	response := HookListResponse{Hooks: []HookResponse{}}
	for _, hook := range listing.Hooks {
		item := HookResponse{ID: hook.ID, Event: hook.Event, Order: hook.Order, Blocking: hook.Blocking, Origin: hook.Origin, Enabled: listing.Enabled[hook.ID], Capabilities: []string{}}
		for _, step := range hook.Steps {
			item.Capabilities = append(item.Capabilities, step.Capability)
		}
		response.Hooks = append(response.Hooks, item)
	}
	return response
}

// TransitionResponse is the result of trying to move an entity.
type TransitionResponse struct {
	Entity     string            `json:"entity"`
	ID         string            `json:"id"`
	From       string            `json:"from"`
	To         string            `json:"to"`
	Transition string            `json:"transition,omitempty"`
	Moved      bool              `json:"moved"`
	Gates      []GateResponse    `json:"gates"`
	Hooks      []HookRunResponse `json:"hooks"`
}

// Lines renders the transition as text.
func (r TransitionResponse) Lines() []string {
	verdict := map[bool]string{true: "moved", false: "refused"}[r.Moved]
	lines := []string{fmt.Sprintf("%s %s: %s -> %s (%s)", r.Entity, r.ID, r.From, r.To, verdict)}
	for _, gate := range r.Gates {
		lines = append(lines, indent(gate.Lines())...)
	}
	for _, run := range r.Hooks {
		lines = append(lines, indent(run.Lines())...)
	}
	return lines
}

// TransitionMapper builds the output contract of transitions.
type TransitionMapper struct{}

// ToResponse maps a transition outcome.
func (TransitionMapper) ToResponse(outcome services.TransitionOutcome) TransitionResponse {
	return TransitionResponse{Entity: outcome.Entity, ID: outcome.ID, From: outcome.From, To: outcome.To, Transition: outcome.Transition.ID, Moved: outcome.Moved, Gates: GateMapper{}.ToResponses(outcome.Gates), Hooks: HookRunMapper{}.ToResponses(outcome.Hooks)}
}

// ToResponses maps several transition outcomes.
func (m TransitionMapper) ToResponses(outcomes []services.TransitionOutcome) []TransitionResponse {
	responses := make([]TransitionResponse, 0, len(outcomes))
	for _, outcome := range outcomes {
		responses = append(responses, m.ToResponse(outcome))
	}
	return responses
}

// CapabilityResponse is a capability with the provider that performs it.
type CapabilityResponse struct {
	ID       string   `json:"id"`
	Category string   `json:"category"`
	Resolved bool     `json:"resolved"`
	Provider string   `json:"provider,omitempty"`
	Origin   string   `json:"origin,omitempty"`
	Command  []string `json:"command,omitempty"`
}

// Lines renders the capability as text.
func (r CapabilityResponse) Lines() []string {
	if !r.Resolved {
		return []string{fmt.Sprintf("%-32s unresolved", r.ID)}
	}
	return []string{strings.TrimRight(fmt.Sprintf("%-32s %-9s %s", r.ID, r.Provider, strings.Join(r.Command, " ")), " ")}
}

// CapabilityListResponse is the list of capabilities.
type CapabilityListResponse struct {
	Capabilities []CapabilityResponse `json:"capabilities"`
}

// Lines renders the list as text.
func (r CapabilityListResponse) Lines() []string {
	lines := []string{}
	for _, capability := range r.Capabilities {
		lines = append(lines, capability.Lines()...)
	}
	return lines
}

// CapabilityMapper builds the output contracts of capabilities.
type CapabilityMapper struct{}

// ToResponse maps a resolved capability.
func (CapabilityMapper) ToResponse(resolved control.ResolvedCapability) CapabilityResponse {
	return CapabilityResponse{ID: resolved.Capability.ID, Category: resolved.Capability.Category, Resolved: resolved.Resolved, Provider: resolved.Provider.Type, Origin: resolved.Provider.Origin, Command: resolved.Provider.Command}
}

// ToList maps the catalog.
func (m CapabilityMapper) ToList(resolved []control.ResolvedCapability) CapabilityListResponse {
	list := CapabilityListResponse{Capabilities: []CapabilityResponse{}}
	for _, capability := range resolved {
		list.Capabilities = append(list.Capabilities, m.ToResponse(capability))
	}
	return list
}

// CapabilityRunResponse is the result of performing a capability.
type CapabilityRunResponse struct {
	Capability string   `json:"capability"`
	Resolved   bool     `json:"resolved"`
	Status     string   `json:"status"`
	ExitCode   int      `json:"exit_code"`
	Summary    string   `json:"summary"`
	Command    []string `json:"command,omitempty"`
	DurationMS int64    `json:"duration_ms"`
	Evidence   string   `json:"evidence,omitempty"`
	Output     string   `json:"output,omitempty"`
}

// Lines renders the run as text.
func (r CapabilityRunResponse) Lines() []string {
	return []string{fmt.Sprintf("%s: %s (%s) evidence %s", r.Capability, r.Status, r.Summary, r.Evidence)}
}

// CapabilityRunMapper builds the output contract of capability runs.
type CapabilityRunMapper struct{}

// ToResponse maps a run and its evidence.
func (CapabilityRunMapper) ToResponse(result control.CapabilityResult) CapabilityRunResponse {
	return CapabilityRunResponse{Capability: result.Run.Capability, Resolved: result.Run.Resolved, Status: result.Run.Status, ExitCode: result.Run.ExitCode, Summary: result.Evidence.Summary, Command: result.Run.Provider.Command, DurationMS: result.Run.DurationMS, Evidence: result.Evidence.ID, Output: result.Evidence.Output}
}

// GuardDecisionResponse is the decision of a guard.
type GuardDecisionResponse struct {
	Decision string `json:"decision"`
	Guard    string `json:"guard,omitempty"`
	Reason   string `json:"reason,omitempty"`
}

// Lines renders the decision as text.
func (r GuardDecisionResponse) Lines() []string {
	if r.Guard == "" {
		return []string{r.Decision}
	}
	return []string{r.Decision + " by " + r.Guard + ": " + r.Reason}
}

// GuardDecisionMapper builds the output contract of guard decisions.
type GuardDecisionMapper struct{}

// ToResponse maps a decision.
func (GuardDecisionMapper) ToResponse(decision policies.GuardDecision) GuardDecisionResponse {
	return GuardDecisionResponse{Decision: decision.Decision, Guard: decision.Guard, Reason: decision.Reason}
}

func indent(lines []string) []string {
	indented := make([]string, 0, len(lines))
	for _, line := range lines {
		indented = append(indented, "  "+line)
	}
	return indented
}
