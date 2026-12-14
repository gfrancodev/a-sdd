package policies_test

import (
	"strings"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

func routerRegistry() entities.AgentRegistry {
	return entities.AgentRegistry{Agents: []entities.AgentProfile{
		{ID: "a-sdd-orchestrator", Type: entities.AgentCentral, Capabilities: []string{"task.execution"}, Registry: "plugin"},
		{ID: "worker.implementer", Type: entities.AgentTemporary, Capabilities: []string{"task.execution"}, Registry: "plugin"},
		{ID: "worker.reviewer", Type: entities.AgentTemporary, Capabilities: []string{"quality.review"}, Registry: "plugin"},
		{ID: "worker.security-reviewer", Type: entities.AgentTemporary, Capabilities: []string{"security.review"}, Registry: "plugin"},
	}}
}

func routerRequest() entities.RoutingRequest {
	return entities.RoutingRequest{
		Demand: "DEMAND-001", Task: entities.Task{ID: "TASK-002", WriteScope: []string{"internal/billing"}}, Complexity: "L", Risk: "medium", Workflow: "standard",
		DelegationEnabled: true, MaximumParallel: 2, PhaseSkills: []string{"specification", "verification"},
	}
}

func TestAgentRouterChoosesByTheDelegationRules(t *testing.T) {
	native := entities.AgentProfile{ID: "backend-engineer", Type: entities.AgentNative, Harness: "claude-code", Capabilities: []string{"task.execution"}}
	foreign := entities.AgentProfile{ID: "cursor-engineer", Type: entities.AgentNative, Harness: "cursor", Capabilities: []string{"task.execution"}}
	project := entities.AgentProfile{ID: "billing-expert", Type: entities.AgentProject, Capabilities: []string{"task.execution"}, Registry: "project"}
	cases := []struct {
		name     string
		adjust   func(request entities.RoutingRequest) entities.RoutingRequest
		agents   []entities.AgentProfile
		strategy string
		executor string
		rule     string
		command  string
	}{
		{
			name: "a deterministic capability needs no agent",
			adjust: func(request entities.RoutingRequest) entities.RoutingRequest {
				request.Capability, request.Deterministic = "test.unit", true
				return request
			},
			agents: []entities.AgentProfile{project}, strategy: entities.RouteCapability, executor: "runtime", rule: "deterministic-capability", command: "asdd capability run test.unit",
		},
		{
			name: "delegation disabled keeps the work in the current agent",
			adjust: func(request entities.RoutingRequest) entities.RoutingRequest {
				request.DelegationEnabled, request.ParallelWork = false, 3
				return request
			},
			agents: []entities.AgentProfile{project}, strategy: entities.RouteSelf, executor: "self", rule: "governance-enables", command: "asdd task start TASK-002",
		},
		{
			name: "a task that waits for another runs in sequence",
			adjust: func(request entities.RoutingRequest) entities.RoutingRequest {
				request.PendingDependency = []string{"TASK-001"}
				return request
			},
			agents: []entities.AgentProfile{project}, strategy: entities.RouteSequence, executor: "self", rule: "dependent-tasks-in-sequence", command: "asdd task next",
		},
		{
			name: "a write scope another executor holds runs in sequence",
			adjust: func(request entities.RoutingRequest) entities.RoutingRequest {
				request.Leases = []entities.Lease{{Task: "TASK-001", Owner: "worker-a", WriteScope: []string{"internal/billing/invoice.go"}}}
				return request
			},
			agents: []entities.AgentProfile{project}, strategy: entities.RouteSequence, executor: "self", rule: "overlapping-delegations", command: "asdd task next",
		},
		{
			name: "the lease of the task itself is not an overlap",
			adjust: func(request entities.RoutingRequest) entities.RoutingRequest {
				request.Leases = []entities.Lease{{Task: "TASK-002", Owner: "worker-a", WriteScope: []string{"internal/billing"}}}
				return request
			},
			strategy: entities.RouteSelf, executor: "self", rule: "default", command: "asdd task start TASK-002",
		},
		{
			name: "a trivial demand stays in the current agent even with a project agent",
			adjust: func(request entities.RoutingRequest) entities.RoutingRequest {
				request.Complexity, request.ParallelWork = "S", 2
				return request
			},
			agents: []entities.AgentProfile{project}, strategy: entities.RouteSelf, executor: "self", rule: "trivial-or-localized", command: "asdd task start TASK-002",
		},
		{
			name: "the fast path stays in the current agent",
			adjust: func(request entities.RoutingRequest) entities.RoutingRequest {
				request.Workflow = "fast-path"
				return request
			},
			agents: []entities.AgentProfile{project}, strategy: entities.RouteSelf, executor: "self", rule: "trivial-or-localized", command: "asdd task start TASK-002",
		},
		{
			name: "the parallel limit holds new delegations",
			adjust: func(request entities.RoutingRequest) entities.RoutingRequest {
				request.Leases = []entities.Lease{{Task: "TASK-005", Owner: "worker-a", WriteScope: []string{"docs"}}, {Task: "TASK-006", Owner: "worker-b", WriteScope: []string{"web"}}}
				return request
			},
			agents: []entities.AgentProfile{project}, strategy: entities.RouteSequence, executor: "self", rule: "parallel-limit", command: "asdd task next",
		},
		{
			name: "an agent of the project comes before a native one and a temporary one",
			adjust: func(request entities.RoutingRequest) entities.RoutingRequest {
				request.Harness, request.ParallelWork = "claude-code", 1
				return request
			},
			agents: []entities.AgentProfile{native, project}, strategy: entities.RouteDelegate, executor: "billing-expert", rule: "existing-agent-first", command: "asdd task start TASK-002 --owner billing-expert",
		},
		{
			name: "a native agent of the session harness comes before a temporary one",
			adjust: func(request entities.RoutingRequest) entities.RoutingRequest {
				request.Harness = "claude-code"
				return request
			},
			agents: []entities.AgentProfile{foreign, native}, strategy: entities.RouteDelegate, executor: "backend-engineer", rule: "existing-agent-first", command: "asdd task start TASK-002 --owner backend-engineer",
		},
		{
			name: "a native agent of another harness is not reachable",
			adjust: func(request entities.RoutingRequest) entities.RoutingRequest {
				request.Harness = "claude-code"
				return request
			},
			agents: []entities.AgentProfile{foreign}, strategy: entities.RouteSelf, executor: "self", rule: "default", command: "asdd task start TASK-002",
		},
		{
			name: "independent tasks go to a temporary worker",
			adjust: func(request entities.RoutingRequest) entities.RoutingRequest {
				request.ParallelWork = 1
				return request
			},
			strategy: entities.RouteDelegate, executor: "worker.implementer", rule: "independent-tasks", command: "asdd task start TASK-002 --owner worker.implementer",
		},
		{
			name:     "a single task with nothing to run beside it stays in the current agent",
			adjust:   func(request entities.RoutingRequest) entities.RoutingRequest { return request },
			strategy: entities.RouteSelf, executor: "self", rule: "default", command: "asdd task start TASK-002",
		},
		{
			name: "work the central agent does not declare goes to the agent that declares it",
			adjust: func(request entities.RoutingRequest) entities.RoutingRequest {
				request.Task, request.Capability = entities.Task{}, "security.review"
				return request
			},
			strategy: entities.RouteDelegate, executor: "worker.security-reviewer", rule: "capability-match", command: "",
		},
		{
			name: "a capability nobody declares stays in the current agent",
			adjust: func(request entities.RoutingRequest) entities.RoutingRequest {
				request.Task, request.Capability = entities.Task{}, "data.migration"
				return request
			},
			strategy: entities.RouteSelf, executor: "self", rule: "capability-match", command: "",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			registry := routerRegistry()
			registry.Agents = append(registry.Agents, testCase.agents...)
			decision := policies.AgentRouter{}.Route(testCase.adjust(routerRequest()), registry)
			if decision.Strategy != testCase.strategy || decision.Executor != testCase.executor || decision.Rule != testCase.rule {
				t.Fatalf("expected %s by %s through %s, got %s by %s through %s (%s)", testCase.strategy, testCase.executor, testCase.rule, decision.Strategy, decision.Executor, decision.Rule, decision.Reason)
			}
			if decision.Command != testCase.command {
				t.Fatalf("expected the command %q, got %q", testCase.command, decision.Command)
			}
			if decision.Reason == "" {
				t.Fatalf("a routing decision always says why")
			}
		})
	}
}

func TestAgentRouterIsDeterministic(t *testing.T) {
	request := routerRequest()
	request.ParallelWork = 1
	registry := routerRegistry()
	registry.Agents = append(registry.Agents,
		entities.AgentProfile{ID: "zeta", Type: entities.AgentProject, Capabilities: []string{"task.execution"}},
		entities.AgentProfile{ID: "alpha", Type: entities.AgentProject, Capabilities: []string{"task.execution"}},
	)
	reversed := entities.AgentRegistry{}
	for index := len(registry.Agents) - 1; index >= 0; index-- {
		reversed.Agents = append(reversed.Agents, registry.Agents[index])
	}
	first, second := policies.AgentRouter{}.Route(request, registry), policies.AgentRouter{}.Route(request, reversed)
	if first.Executor != "alpha" || second.Executor != "alpha" {
		t.Fatalf("expected the same agent whatever the order of the registry, got %s and %s", first.Executor, second.Executor)
	}
}

func TestAgentRouterNamesAReviewerAndTheSkills(t *testing.T) {
	cases := []struct {
		name     string
		adjust   func(request entities.RoutingRequest) entities.RoutingRequest
		reviewer string
		skills   []string
	}{
		{
			name:   "medium risk needs no reviewer",
			adjust: func(request entities.RoutingRequest) entities.RoutingRequest { return request },
			skills: []string{"specification", "verification"},
		},
		{
			name:     "high risk asks for a quality review",
			adjust:   func(request entities.RoutingRequest) entities.RoutingRequest { request.Risk = "high"; return request },
			reviewer: "worker.reviewer", skills: []string{"specification", "verification"},
		},
		{
			name: "a security sensitive demand asks for a security review and loads the security skill",
			adjust: func(request entities.RoutingRequest) entities.RoutingRequest {
				request.SecuritySensitive = true
				return request
			},
			reviewer: "worker.security-reviewer", skills: []string{"specification", "verification", "security"},
		},
		{
			name: "a delegation loads the delegation skill",
			adjust: func(request entities.RoutingRequest) entities.RoutingRequest {
				request.ParallelWork, request.Risk = 1, "critical"
				return request
			},
			reviewer: "worker.reviewer", skills: []string{"specification", "verification", "delegation"},
		},
		{
			name: "a sequence loads the concurrency skill",
			adjust: func(request entities.RoutingRequest) entities.RoutingRequest {
				request.PendingDependency = []string{"TASK-001"}
				return request
			},
			skills: []string{"specification", "verification", "concurrency-management"},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			decision := policies.AgentRouter{}.Route(testCase.adjust(routerRequest()), routerRegistry())
			if decision.Reviewer != testCase.reviewer {
				t.Fatalf("expected the reviewer %q, got %q", testCase.reviewer, decision.Reviewer)
			}
			if decision.Reviewer != "" && decision.Reviewer == decision.Executor {
				t.Fatalf("the reviewer is never the executor")
			}
			if !sameTexts(decision.Skills, testCase.skills) {
				t.Fatalf("expected the skills %v, got %v", testCase.skills, decision.Skills)
			}
		})
	}
}

func TestAgentRouterExplainsEveryCandidate(t *testing.T) {
	request := routerRequest()
	request.Harness, request.ParallelWork = "claude-code", 1
	registry := routerRegistry()
	registry.Agents = append(registry.Agents,
		entities.AgentProfile{ID: "billing-expert", Type: entities.AgentProject, Capabilities: []string{"task.execution"}},
		entities.AgentProfile{ID: "cursor-engineer", Type: entities.AgentNative, Harness: "cursor", Capabilities: []string{"task.execution"}},
	)
	decision := policies.AgentRouter{}.Route(request, registry)
	reasons := map[string]entities.RoutingCandidate{}
	for _, candidate := range decision.Candidates {
		reasons[candidate.Agent.ID] = candidate
	}
	if len(reasons) != 4 {
		t.Fatalf("expected the four agents that declare task.execution, got %d", len(reasons))
	}
	if !reasons["billing-expert"].Chosen || reasons["worker.implementer"].Chosen {
		t.Fatalf("expected only billing-expert to be chosen")
	}
	expectations := map[string]string{"worker.implementer": "lower preference", "cursor-engineer": "harness cursor", "a-sdd-orchestrator": "central agent"}
	for agent, fragment := range expectations {
		if !strings.Contains(reasons[agent].Reason, fragment) {
			t.Fatalf("expected the reason of %s to mention %q, got %q", agent, fragment, reasons[agent].Reason)
		}
	}
}

func TestAgentRouterMergesTheProjectRegistryOverThePlugin(t *testing.T) {
	plugin := routerRegistry()
	project := entities.AgentRegistry{Agents: []entities.AgentProfile{
		{ID: "worker.reviewer", Type: entities.AgentProject, Capabilities: []string{"quality.review", "task.execution"}, Registry: "project"},
		{ID: "billing-expert", Type: entities.AgentProject, Capabilities: []string{"task.execution"}, Registry: "project"},
	}}
	merged := policies.AgentRouter{}.Merge(plugin, project)
	if len(merged.Agents) != 5 {
		t.Fatalf("expected five agents after the merge, got %d", len(merged.Agents))
	}
	for _, agent := range merged.Agents {
		if agent.ID == "worker.reviewer" && agent.Registry != "project" {
			t.Fatalf("expected the entry of the project to replace the one of the plugin")
		}
	}
}
