package policies

import (
	"sort"
	"strconv"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	// AgentTaskExecution is the capability an executor needs to implement a task.
	AgentTaskExecution = "task.execution"

	agentSecurityReview   = "security.review"
	agentQualityReview    = "quality.review"
	agentFastPath         = "fast-path"
	agentSmallDemands     = "XS S"
	agentReviewedRisks    = "high critical"
	agentRuntimeExecutor  = "runtime"
	agentSkillDelegation  = "delegation"
	agentSkillConcurrency = "concurrency-management"
	agentSkillSecurity    = "security"

	agentRuleCapability   = "deterministic-capability"
	agentRuleGovernance   = "governance-enables"
	agentRuleDependencies = "dependent-tasks-in-sequence"
	agentRuleOverlap      = "overlapping-delegations"
	agentRuleTrivial      = "trivial-or-localized"
	agentRuleParallel     = "parallel-limit"
	agentRuleSpecialist   = "capability-match"
	agentRuleExisting     = "existing-agent-first"
	agentRuleIndependent  = "independent-tasks"
	agentRuleDefault      = "default"

	agentCommandStart      = "asdd task start "
	agentCommandOwner      = " --owner "
	agentCommandNext       = "asdd task next"
	agentCommandCapability = "asdd capability run "
)

// agentPreference orders the kinds of agent a delegation prefers: an agent the project
// declares, then a native agent of the harness, then a temporary agent.
var agentPreference = map[string]int{entities.AgentProject: 1, entities.AgentNative: 2, entities.AgentTemporary: 3}

// agentRouteCase is one rule of the delegation policy the router can decide without judgment.
type agentRouteCase struct {
	rule   string
	decide func(router AgentRouter, request entities.RoutingRequest, registry entities.AgentRegistry) (entities.RoutingDecision, bool)
}

// AgentRouter chooses who should take a piece of work from what the task, the demand, the
// governance and the agent registry state. It recommends. It never starts an agent.
type AgentRouter struct {
	rules TaskRules
}

// Route returns the recommendation of the first rule that applies, in the order of the
// delegation policy, with the reason and the agents that were considered.
func (r AgentRouter) Route(request entities.RoutingRequest, registry entities.AgentRegistry) entities.RoutingDecision {
	request.Capability = r.capability(request)
	for _, routeCase := range r.cases() {
		decision, decided := routeCase.decide(r, request, registry)
		if decided {
			return r.complete(decision, routeCase.rule, request, registry)
		}
	}
	return r.complete(r.self("no rule of the delegation policy asks for another executor"), agentRuleDefault, request, registry)
}

// Merge joins the registry of the plugin with the one of the project. An entry of the
// project replaces the entry of the plugin with the same identifier.
func (AgentRouter) Merge(plugin entities.AgentRegistry, project entities.AgentRegistry) entities.AgentRegistry {
	replaced := map[string]bool{}
	for _, agent := range project.Agents {
		replaced[agent.ID] = true
	}
	merged := entities.AgentRegistry{}
	for _, agent := range plugin.Agents {
		if !replaced[agent.ID] {
			merged.Agents = append(merged.Agents, agent)
		}
	}
	merged.Agents = append(merged.Agents, project.Agents...)
	return merged
}

func (AgentRouter) cases() []agentRouteCase {
	return []agentRouteCase{
		{rule: agentRuleCapability, decide: AgentRouter.byDeterministicCapability},
		{rule: agentRuleGovernance, decide: AgentRouter.byGovernance},
		{rule: agentRuleDependencies, decide: AgentRouter.byDependencies},
		{rule: agentRuleOverlap, decide: AgentRouter.byOverlap},
		{rule: agentRuleSpecialist, decide: AgentRouter.bySpecialist},
		{rule: agentRuleTrivial, decide: AgentRouter.byTriviality},
		{rule: agentRuleParallel, decide: AgentRouter.byParallelLimit},
		{rule: agentRuleExisting, decide: AgentRouter.byExistingAgent},
		{rule: agentRuleIndependent, decide: AgentRouter.byIndependence},
	}
}

func (AgentRouter) capability(request entities.RoutingRequest) string {
	if request.Capability != "" {
		return request.Capability
	}
	return AgentTaskExecution
}

func (AgentRouter) byDeterministicCapability(request entities.RoutingRequest, _ entities.AgentRegistry) (entities.RoutingDecision, bool) {
	decision := entities.RoutingDecision{Strategy: entities.RouteCapability, Executor: agentRuntimeExecutor, Reason: "a deterministic provider performs " + request.Capability + ", so no agent is needed", Command: agentCommandCapability + request.Capability}
	return decision, request.Deterministic
}

func (r AgentRouter) byGovernance(request entities.RoutingRequest, _ entities.AgentRegistry) (entities.RoutingDecision, bool) {
	return r.self("the governance policy agents.delegation.enabled is false, so the current agent executes the tasks in sequence"), !request.DelegationEnabled
}

func (r AgentRouter) byDependencies(request entities.RoutingRequest, _ entities.AgentRegistry) (entities.RoutingDecision, bool) {
	decision := r.sequence("the task waits for " + strings.Join(request.PendingDependency, " ") + ": tasks that depend on each other run in sequence in the current agent")
	return decision, len(request.PendingDependency) > 0
}

func (r AgentRouter) byOverlap(request entities.RoutingRequest, _ entities.AgentRegistry) (entities.RoutingDecision, bool) {
	for _, lease := range r.otherLeases(request) {
		if r.rules.ScopesOverlap(request.Task.WriteScope, lease.WriteScope) {
			return r.sequence("the write scope intersects the one of " + lease.Task + ", leased to " + lease.Owner + ": tasks that write to the same files run one after the other"), request.Task.ID != ""
		}
	}
	return entities.RoutingDecision{}, false
}

// bySpecialist handles work the central agent does not declare, such as an independent
// review or a broad investigation: it goes to the best agent that declares it.
func (r AgentRouter) bySpecialist(request entities.RoutingRequest, registry entities.AgentRegistry) (entities.RoutingDecision, bool) {
	if request.Capability == AgentTaskExecution || r.centralProvides(request.Capability, registry) {
		return entities.RoutingDecision{}, false
	}
	specialists := r.eligible(request, registry, agentPreference[entities.AgentTemporary])
	if len(specialists) == 0 {
		return r.self("no registered agent declares " + request.Capability + ", so the current agent does the work"), true
	}
	return r.delegate(specialists[0], "the central agent does not declare "+request.Capability+" and "+specialists[0].ID+" does: a separate context does this work better than the author"), true
}

func (r AgentRouter) byTriviality(request entities.RoutingRequest, _ entities.AgentRegistry) (entities.RoutingDecision, bool) {
	trivial := specificationContains(strings.Fields(agentSmallDemands), request.Complexity) || request.Workflow == agentFastPath
	return r.self("the demand is trivial or the change is localized: briefing another agent costs more than the work"), trivial
}

func (r AgentRouter) byParallelLimit(request entities.RoutingRequest, _ entities.AgentRegistry) (entities.RoutingDecision, bool) {
	running := len(r.otherLeases(request))
	decision := r.sequence(strconv.Itoa(running) + " task is already leased and the governance policy agents.max-parallel-tasks allows " + strconv.Itoa(request.MaximumParallel))
	return decision, request.MaximumParallel > 0 && running >= request.MaximumParallel
}

func (r AgentRouter) byExistingAgent(request entities.RoutingRequest, registry entities.AgentRegistry) (entities.RoutingDecision, bool) {
	existing := r.eligible(request, registry, agentPreference[entities.AgentNative])
	if len(existing) == 0 {
		return entities.RoutingDecision{}, false
	}
	return r.delegate(existing[0], existing[0].ID+" is a "+existing[0].Type+" agent that declares "+request.Capability+": an existing agent is preferred to a temporary one"), true
}

func (r AgentRouter) byIndependence(request entities.RoutingRequest, registry entities.AgentRegistry) (entities.RoutingDecision, bool) {
	temporary := r.eligible(request, registry, agentPreference[entities.AgentTemporary])
	if request.ParallelWork == 0 || len(temporary) == 0 {
		return entities.RoutingDecision{}, false
	}
	return r.delegate(temporary[0], strconv.Itoa(request.ParallelWork)+" other task can run at the same time with a disjoint write scope: delegate in parallel under a contract"), true
}

// eligible returns the agents that declare the capability, exist in the session harness and
// are not the central agent, limited to a preference level and ordered by preference.
func (AgentRouter) eligible(request entities.RoutingRequest, registry entities.AgentRegistry, limit int) []entities.AgentProfile {
	eligible := []entities.AgentProfile{}
	for _, agent := range registry.Agents {
		preference, delegable := agentPreference[agent.Type]
		reachable := agent.Harness == "" || request.Harness == "" || agent.Harness == request.Harness
		if delegable && preference <= limit && reachable && agent.Provides(request.Capability) {
			eligible = append(eligible, agent)
		}
	}
	sort.SliceStable(eligible, func(left int, right int) bool {
		if agentPreference[eligible[left].Type] != agentPreference[eligible[right].Type] {
			return agentPreference[eligible[left].Type] < agentPreference[eligible[right].Type]
		}
		return eligible[left].ID < eligible[right].ID
	})
	return eligible
}

func (AgentRouter) centralProvides(capability string, registry entities.AgentRegistry) bool {
	for _, agent := range registry.Agents {
		if agent.Type == entities.AgentCentral && agent.Provides(capability) {
			return true
		}
	}
	return false
}

func (AgentRouter) otherLeases(request entities.RoutingRequest) []entities.Lease {
	others := []entities.Lease{}
	for _, lease := range request.Leases {
		if lease.Task != request.Task.ID {
			others = append(others, lease)
		}
	}
	return others
}

func (AgentRouter) self(reason string) entities.RoutingDecision {
	return entities.RoutingDecision{Strategy: entities.RouteSelf, Executor: entities.RouteSelf, Reason: reason}
}

func (AgentRouter) sequence(reason string) entities.RoutingDecision {
	return entities.RoutingDecision{Strategy: entities.RouteSequence, Executor: entities.RouteSelf, Reason: reason, Command: agentCommandNext}
}

func (AgentRouter) delegate(agent entities.AgentProfile, reason string) entities.RoutingDecision {
	return entities.RoutingDecision{Strategy: entities.RouteDelegate, Executor: agent.ID, Agent: agent, Reason: reason}
}

// complete fills what every decision carries: the rule, the command, the reviewer, the
// skills to load and the agents that were considered.
func (r AgentRouter) complete(decision entities.RoutingDecision, rule string, request entities.RoutingRequest, registry entities.AgentRegistry) entities.RoutingDecision {
	decision.Rule, decision.Demand, decision.Task, decision.Capability = rule, request.Demand, request.Task.ID, request.Capability
	decision.Command = r.command(decision, request)
	decision.Reviewer = r.reviewer(decision, request, registry)
	decision.Skills = r.skills(decision, request)
	for _, agent := range registry.Agents {
		if agent.Provides(request.Capability) {
			decision.Candidates = append(decision.Candidates, r.candidate(agent, decision, request))
		}
	}
	return decision
}

func (AgentRouter) command(decision entities.RoutingDecision, request entities.RoutingRequest) string {
	if decision.Command != "" || request.Task.ID == "" {
		return decision.Command
	}
	owners := map[string]string{entities.RouteSelf: "", entities.RouteDelegate: agentCommandOwner + decision.Executor}
	return agentCommandStart + request.Task.ID + owners[decision.Strategy]
}

// reviewer names the agent that should review the work when the demand is security
// sensitive or its risk is high. The reviewer is never the executor.
func (r AgentRouter) reviewer(decision entities.RoutingDecision, request entities.RoutingRequest, registry entities.AgentRegistry) string {
	wanted := map[bool]string{true: agentSecurityReview, false: agentQualityReview}[request.SecuritySensitive]
	if !request.SecuritySensitive && !specificationContains(strings.Fields(agentReviewedRisks), request.Risk) {
		return ""
	}
	if request.Task.ID == "" || decision.Strategy == entities.RouteCapability {
		return ""
	}
	review := request
	review.Capability = wanted
	for _, agent := range r.eligible(review, registry, agentPreference[entities.AgentTemporary]) {
		if agent.ID != decision.Executor {
			return agent.ID
		}
	}
	return ""
}

func (AgentRouter) skills(decision entities.RoutingDecision, request entities.RoutingRequest) []string {
	extra := map[string]string{entities.RouteDelegate: agentSkillDelegation, entities.RouteSequence: agentSkillConcurrency}
	wanted := append(append([]string{}, request.PhaseSkills...), extra[decision.Strategy])
	if request.SecuritySensitive {
		wanted = append(wanted, agentSkillSecurity)
	}
	skills := []string{}
	for _, skill := range wanted {
		if skill != "" && !specificationContains(skills, skill) {
			skills = append(skills, skill)
		}
	}
	return skills
}

func (AgentRouter) candidate(agent entities.AgentProfile, decision entities.RoutingDecision, request entities.RoutingRequest) entities.RoutingCandidate {
	candidate := entities.RoutingCandidate{Agent: agent, Chosen: agent.ID == decision.Executor, Reason: "not needed: " + decision.Rule + " decided before the registry was consulted"}
	reasons := []struct {
		applies bool
		reason  string
	}{
		{applies: decision.Strategy == entities.RouteDelegate, reason: "lower preference than " + decision.Executor},
		{applies: agent.Harness != "" && request.Harness != "" && agent.Harness != request.Harness, reason: "exists only in the harness " + agent.Harness},
		{applies: agent.Type == entities.AgentCentral, reason: "the central agent holds the demand and is the executor when the strategy is self"},
		{applies: candidate.Chosen, reason: decision.Reason},
	}
	for _, option := range reasons {
		if option.applies {
			candidate.Reason = option.reason
		}
	}
	return candidate
}
