package agent

import (
	"context"
	"strconv"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	delegationPolicy      = "agents.delegation.enabled"
	parallelPolicy        = "agents.max-parallel-tasks"
	policyEnabled         = "true"
	securityFact          = "demand.security-sensitive"
	factTrue              = "true"
	executionState        = "execution"
	providerCommand       = "command"
	providerBuiltin       = "builtin"
	routeNeedsSubject     = "name what to route: a task (asdd agent route TASK-001) or --capability <capability>"
	defaultParallelLimit  = 1
	routingWithoutProject = ""
)

// RouteAgentInput names the work to place: a task of a demand, a capability, or both.
type RouteAgentInput struct {
	Demand     string
	Task       string
	Capability string
	Harness    string
}

// RouteAgentUseCase recommends who should take a task or a capability, from the task, the
// classification of the demand, the governance, the leases held and the agent registry.
// It reads and recommends. It never starts an agent and never leases a task.
type RouteAgentUseCase struct {
	flow         *services.DemandFlowService
	tasks        *services.TaskStateService
	governance   *services.GovernanceService
	facts        *services.FactService
	capabilities *services.CapabilityService
	protocol     interfaces.ProtocolRepository
	store        interfaces.StateStore
	clock        interfaces.Clock
	registries   interfaces.AgentRegistryRepository
	router       policies.AgentRouter
	rules        policies.TaskRules
}

// NewRouteAgentUseCase creates the use case.
func NewRouteAgentUseCase(flow *services.DemandFlowService, tasks *services.TaskStateService, governance *services.GovernanceService, facts *services.FactService, capabilities *services.CapabilityService, protocol interfaces.ProtocolRepository, store interfaces.StateStore, clock interfaces.Clock, registries interfaces.AgentRegistryRepository) *RouteAgentUseCase {
	return &RouteAgentUseCase{flow: flow, tasks: tasks, governance: governance, facts: facts, capabilities: capabilities, protocol: protocol, store: store, clock: clock, registries: registries}
}

// Execute returns the recommendation with its reason.
func (u *RouteAgentUseCase) Execute(ctx context.Context, input RouteAgentInput) (entities.RoutingDecision, error) {
	request, err := u.describeSubject(ctx, input)
	if err != nil {
		return entities.RoutingDecision{}, err
	}
	request, err = u.describeTask(ctx, request)
	if err != nil {
		return entities.RoutingDecision{}, err
	}
	request, err = u.describeDemand(ctx, request)
	if err != nil {
		return entities.RoutingDecision{}, err
	}
	registry, err := u.readRegistry(ctx)
	if err != nil {
		return entities.RoutingDecision{}, err
	}
	return u.router.Route(request, registry), nil
}

// describeSubject names the demand and tells whether a deterministic provider performs the capability.
func (u *RouteAgentUseCase) describeSubject(ctx context.Context, input RouteAgentInput) (entities.RoutingRequest, error) {
	if input.Task == "" && input.Capability == "" {
		return entities.RoutingRequest{}, domainerrors.New(domainerrors.ArgumentInvalid, routeNeedsSubject)
	}
	request := entities.RoutingRequest{Demand: input.Demand, Harness: input.Harness, Capability: input.Capability, Task: entities.Task{ID: input.Task}, MaximumParallel: defaultParallelLimit}
	if input.Task != "" {
		id, err := u.flow.Active(ctx, input.Demand)
		request.Demand = id
		return request, err
	}
	active, _, err := u.store.Setting(ctx, services.SettingActiveDemand)
	if request.Demand == routingWithoutProject && err == nil {
		request.Demand = active
	}
	_, provider, resolved, _ := u.capabilities.Resolve(ctx, input.Capability)
	request.Deterministic = resolved && (provider.Type == providerCommand || provider.Type == providerBuiltin)
	return request, nil
}

// describeTask reads the task, the dependencies it still waits for, the leases other
// executors hold and how many other tasks could run at the same time.
func (u *RouteAgentUseCase) describeTask(ctx context.Context, request entities.RoutingRequest) (entities.RoutingRequest, error) {
	if request.Task.ID == "" {
		return request, nil
	}
	graph, states, err := u.tasks.Snapshot(ctx, request.Demand)
	if err != nil {
		return entities.RoutingRequest{}, err
	}
	task, planned := graph.Task(request.Task.ID)
	if !planned {
		return entities.RoutingRequest{}, domainerrors.New(domainerrors.TaskNotFound, request.Task.ID)
	}
	leases, err := u.store.Leases(ctx, request.Demand)
	if err != nil {
		return entities.RoutingRequest{}, err
	}
	request.Task = task
	for _, dependency := range task.Dependencies {
		if !u.rules.DependenciesSatisfied(entities.Task{Dependencies: []string{dependency}}, states) {
			request.PendingDependency = append(request.PendingDependency, dependency)
		}
	}
	now := u.clock.Now().Format(services.TimeFormat)
	for _, lease := range leases {
		if lease.ExpiresAt >= now {
			request.Leases = append(request.Leases, lease)
		}
	}
	for _, other := range graph.Tasks {
		if other.ID != task.ID && states[other.ID] == policies.TaskReady && !u.rules.ScopesOverlap(task.WriteScope, other.WriteScope) {
			request.ParallelWork++
		}
	}
	return request, nil
}

// describeDemand reads the classification of the demand, the governance of delegation and
// the skills the execution phase of its workflow loads.
func (u *RouteAgentUseCase) describeDemand(ctx context.Context, request entities.RoutingRequest) (entities.RoutingRequest, error) {
	governance, err := u.governance.Effective(ctx, request.Demand)
	if err != nil {
		return entities.RoutingRequest{}, err
	}
	request.DelegationEnabled = governance.Is(delegationPolicy, policyEnabled)
	if limit, declared := governance.Value(parallelPolicy); declared {
		request.MaximumParallel = parallelLimit(limit)
	}
	if request.Demand == routingWithoutProject {
		return request, nil
	}
	facts, err := u.facts.Facts(ctx, entities.ScopeContext{DemandID: request.Demand})
	if err != nil {
		return entities.RoutingRequest{}, err
	}
	request.Complexity, request.Risk, request.Workflow = facts["demand.complexity"], facts["demand.risk"], facts["demand.workflow"]
	request.SecuritySensitive = facts[securityFact] == factTrue
	if request.Workflow == "" {
		return request, nil
	}
	workflow, err := u.protocol.Workflow(ctx, request.Workflow)
	if err != nil {
		return entities.RoutingRequest{}, err
	}
	for _, phase := range workflow.Phases {
		if phase.State == executionState {
			request.PhaseSkills = phase.Skills
		}
	}
	return request, nil
}

func (u *RouteAgentUseCase) readRegistry(ctx context.Context) (entities.AgentRegistry, error) {
	plugin, err := u.registries.Plugin(ctx)
	if err != nil {
		return entities.AgentRegistry{}, err
	}
	project, err := u.registries.Project(ctx)
	if err != nil {
		return entities.AgentRegistry{}, err
	}
	return u.router.Merge(plugin, project), nil
}

func parallelLimit(value string) int {
	limit, err := strconv.Atoi(value)
	if err != nil || limit < 1 {
		return defaultParallelLimit
	}
	return limit
}
