package services

import (
	"context"
	"path/filepath"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	writeScopePolicy        = "engineering.enforce-write-scope"
	continueUntilDonePolicy = "agents.continue-until-done"
	delegationPolicy        = "agents.delegation.enabled"
	policyEnabled           = "true"
	runtimeDirectory        = ".sdd"
	writeScopeGuard         = "write-scope"
	completionGuard         = "completion"
	delegationGuard         = "delegation"
	parentDirectory         = ".."
)

// statesThatMustContinue are the demand states in which the agent has everything it needs
// to keep working, so stopping is an early stop.
var statesThatMustContinue = map[string]bool{"execution": true, "verification": true, "delivery": true, "cleanup": true}

// ToolUse describes what a tool is about to do.
type ToolUse struct {
	Command string
	Path    string
	Access  string
}

// DelegationContract is what a delegated task must carry.
type DelegationContract struct {
	Task       string
	Objective  string
	Acceptance string
}

// GuardService decides whether an action of the agent is allowed.
type GuardService struct {
	protocol    interfaces.ProtocolRepository
	store       interfaces.StateStore
	governance  *GovernanceService
	tasks       *TaskStateService
	flow        *DemandFlowService
	clock       interfaces.Clock
	projectRoot string
	rules       policies.TaskRules
}

// NewGuardService creates the service.
func NewGuardService(protocol interfaces.ProtocolRepository, store interfaces.StateStore, governance *GovernanceService, tasks *TaskStateService, flow *DemandFlowService, clock interfaces.Clock, projectRoot string) *GuardService {
	return &GuardService{protocol: protocol, store: store, governance: governance, tasks: tasks, flow: flow, clock: clock, projectRoot: projectRoot}
}

// ToolUse judges a command or a file access against the guards and the write scope.
func (s *GuardService) ToolUse(ctx context.Context, demand string, use ToolUse) (policies.GuardDecision, error) {
	evaluator, err := s.evaluator(ctx)
	if err != nil {
		return policies.GuardDecision{}, err
	}
	governance, err := s.governance.Effective(ctx, demand)
	if err != nil {
		return policies.GuardDecision{}, err
	}
	decision := policies.GuardDecision{Decision: policies.GuardAllow}
	if use.Command != "" {
		decision = evaluator.Command(use.Command, governance)
	}
	if use.Path == "" || decision.Decision == policies.GuardDeny {
		return decision, nil
	}
	relative, inside := s.relative(use.Path)
	pathDecision := evaluator.Path(relative, use.Access, governance)
	if pathDecision.Decision != policies.GuardAllow {
		return pathDecision, nil
	}
	if use.Access != policies.AccessWrite || !inside || demand == "" || !governance.Is(writeScopePolicy, policyEnabled) {
		return decision, nil
	}
	return s.writeScope(ctx, demand, relative, decision)
}

// Completion judges whether the agent may stop now.
func (s *GuardService) Completion(ctx context.Context, demand string) (policies.GuardDecision, error) {
	allow := policies.GuardDecision{Decision: policies.GuardAllow}
	if demand == "" {
		return allow, nil
	}
	governance, err := s.governance.Effective(ctx, demand)
	if err != nil {
		return policies.GuardDecision{}, err
	}
	position, err := s.flow.Position(ctx, demand)
	if err != nil {
		return policies.GuardDecision{}, err
	}
	if !governance.Is(continueUntilDonePolicy, policyEnabled) || !statesThatMustContinue[position.State] {
		return allow, nil
	}
	return policies.GuardDecision{Decision: policies.GuardDeny, Guard: completionGuard, Reason: "the demand " + demand + " is in " + position.State + " and is not closed; run asdd demand next and continue, or block it with asdd demand block --reason"}, nil
}

// Delegation judges whether a task may be handed to another agent.
func (s *GuardService) Delegation(ctx context.Context, demand string, contract DelegationContract) (policies.GuardDecision, error) {
	governance, err := s.governance.Effective(ctx, demand)
	if err != nil {
		return policies.GuardDecision{}, err
	}
	if !governance.Is(delegationPolicy, policyEnabled) {
		return policies.GuardDecision{Decision: policies.GuardDeny, Guard: delegationGuard, Reason: "governance does not allow delegation in this project"}, nil
	}
	for name, value := range map[string]string{"task": contract.Task, "objective": contract.Objective, "acceptance": contract.Acceptance} {
		if strings.TrimSpace(value) == "" {
			return policies.GuardDecision{Decision: policies.GuardDeny, Guard: delegationGuard, Reason: "the delegation contract has no " + name}, nil
		}
	}
	return policies.GuardDecision{Decision: policies.GuardAllow}, nil
}

func (s *GuardService) evaluator(ctx context.Context) (policies.GuardEvaluator, error) {
	protocolPolicies, err := s.protocol.Policies(ctx)
	if err != nil {
		return policies.GuardEvaluator{}, err
	}
	guards := []entities.Guard{}
	for _, policy := range protocolPolicies {
		guards = append(guards, policy.Guards...)
	}
	return policies.NewGuardEvaluator(guards), nil
}

// writeScope denies a write outside the write scope of the tasks being worked on. Documents
// of the runtime directory are judged by the path guards, not by the write scope.
func (s *GuardService) writeScope(ctx context.Context, demand string, relative string, decision policies.GuardDecision) (policies.GuardDecision, error) {
	if strings.HasPrefix(relative, runtimeDirectory+"/") {
		return decision, nil
	}
	leases, err := s.store.Leases(ctx, demand)
	if err != nil {
		return policies.GuardDecision{}, err
	}
	now := s.clock.Now().Format(TimeFormat)
	scoped, expired := false, ""
	for _, lease := range leases {
		if len(lease.WriteScope) == 0 {
			continue
		}
		scoped = true
		if lease.ExpiresAt < now {
			expired = lease.Task
			continue
		}
		if s.rules.InScope(relative, lease.WriteScope) {
			return decision, nil
		}
	}
	if !scoped {
		return decision, nil
	}
	if expired != "" {
		return policies.GuardDecision{Decision: policies.GuardDeny, Guard: writeScopeGuard, Reason: "the lease of " + expired + " expired; run asdd task start " + expired + " to take it again before writing " + relative}, nil
	}
	return policies.GuardDecision{Decision: policies.GuardDeny, Guard: writeScopeGuard, Reason: relative + " is outside the write scope of the tasks in progress"}, nil
}

// relative returns the path relative to the project and whether it is inside the project.
func (s *GuardService) relative(path string) (string, bool) {
	absolute := path
	if !filepath.IsAbs(path) {
		absolute = filepath.Join(s.projectRoot, path)
	}
	relative, err := filepath.Rel(s.projectRoot, filepath.Clean(absolute))
	if err != nil || relative == parentDirectory || strings.HasPrefix(relative, parentDirectory+string(filepath.Separator)) {
		return filepath.ToSlash(filepath.Clean(absolute)), false
	}
	return filepath.ToSlash(relative), true
}
