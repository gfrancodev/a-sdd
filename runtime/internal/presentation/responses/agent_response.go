package responses

import (
	"fmt"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// AgentResponse is one executor of the agent registry.
type AgentResponse struct {
	ID           string   `json:"id"`
	Type         string   `json:"type"`
	Registry     string   `json:"registry"`
	Harness      string   `json:"harness,omitempty"`
	Path         string   `json:"path,omitempty"`
	Origin       string   `json:"origin,omitempty"`
	Description  string   `json:"description"`
	Capabilities []string `json:"capabilities"`
}

// AgentListResponse is the agent registry.
type AgentListResponse struct {
	Agents []AgentResponse `json:"agents"`
}

// Lines renders the registry as text.
func (r AgentListResponse) Lines() []string {
	lines := []string{fmt.Sprintf("%d agents", len(r.Agents))}
	for _, agent := range r.Agents {
		lines = append(lines, strings.TrimRight(fmt.Sprintf("  %-26s %-10s %-8s %s  %s", agent.ID, agent.Type, agent.Registry, strings.Join(agent.Capabilities, " "), agent.Harness), " "))
	}
	return lines
}

// AgentMapper builds the output contract of the agent registry.
type AgentMapper struct{}

// ToResponse maps an agent.
func (AgentMapper) ToResponse(agent entities.AgentProfile) AgentResponse {
	return AgentResponse{ID: agent.ID, Type: agent.Type, Registry: agent.Registry, Harness: agent.Harness, Path: agent.Path, Origin: agent.Origin, Description: agent.Description, Capabilities: append([]string{}, agent.Capabilities...)}
}

// ToList maps a registry.
func (m AgentMapper) ToList(registry entities.AgentRegistry) AgentListResponse {
	list := AgentListResponse{Agents: []AgentResponse{}}
	for _, agent := range registry.Agents {
		list.Agents = append(list.Agents, m.ToResponse(agent))
	}
	return list
}

// RoutingCandidateResponse is an agent the router considered.
type RoutingCandidateResponse struct {
	Agent  string `json:"agent"`
	Type   string `json:"type"`
	Chosen bool   `json:"chosen"`
	Reason string `json:"reason"`
}

// RoutingResponse is the recommendation of the router.
type RoutingResponse struct {
	Demand     string                     `json:"demand,omitempty"`
	Task       string                     `json:"task,omitempty"`
	Capability string                     `json:"capability"`
	Strategy   string                     `json:"strategy"`
	Executor   string                     `json:"executor"`
	Rule       string                     `json:"rule"`
	Reason     string                     `json:"reason"`
	Reviewer   string                     `json:"reviewer,omitempty"`
	Skills     []string                   `json:"skills"`
	Command    string                     `json:"command,omitempty"`
	Spawned    bool                       `json:"spawned"`
	Candidates []RoutingCandidateResponse `json:"candidates"`
}

// Lines renders the recommendation as text.
func (r RoutingResponse) Lines() []string {
	subject := strings.TrimSpace(r.Task + " " + r.Capability)
	lines := []string{fmt.Sprintf("route %s: %s, executor %s", subject, r.Strategy, r.Executor), "  rule " + r.Rule + ": " + r.Reason}
	optional := []struct {
		label string
		value string
	}{
		{label: "  reviewer: ", value: r.Reviewer},
		{label: "  skills: ", value: strings.Join(r.Skills, " ")},
	}
	for _, line := range optional {
		if line.value != "" {
			lines = append(lines, line.label+line.value)
		}
	}
	for _, candidate := range r.Candidates {
		marker := map[bool]string{true: "*", false: "-"}[candidate.Chosen]
		lines = append(lines, fmt.Sprintf("  %s %s (%s): %s", marker, candidate.Agent, candidate.Type, candidate.Reason))
	}
	if r.Command != "" {
		lines = append(lines, "next: "+r.Command)
	}
	return append(lines, "this is a recommendation: nothing was started and no task was leased")
}

// RoutingMapper builds the output contract of a routing recommendation.
type RoutingMapper struct{}

// ToResponse maps a routing decision.
func (RoutingMapper) ToResponse(decision entities.RoutingDecision) RoutingResponse {
	response := RoutingResponse{
		Demand: decision.Demand, Task: decision.Task, Capability: decision.Capability, Strategy: decision.Strategy, Executor: decision.Executor,
		Rule: decision.Rule, Reason: decision.Reason, Reviewer: decision.Reviewer, Skills: append([]string{}, decision.Skills...), Command: decision.Command,
		Candidates: []RoutingCandidateResponse{},
	}
	for _, candidate := range decision.Candidates {
		response.Candidates = append(response.Candidates, RoutingCandidateResponse{Agent: candidate.Agent.ID, Type: candidate.Agent.Type, Chosen: candidate.Chosen, Reason: candidate.Reason})
	}
	return response
}
