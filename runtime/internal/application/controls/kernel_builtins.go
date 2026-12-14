// Package controls holds the controls the runtime performs itself: the builtin providers
// of capabilities and the probes that gates read.
package controls

import (
	"context"
	"sort"
	"strconv"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	payloadCommand    = "command"
	payloadPath       = "path"
	payloadPaths      = "paths"
	payloadAccess     = "access"
	payloadTask       = "task"
	payloadObjective  = "objective"
	payloadAcceptance = "acceptance"

	secretPolicy          = "policy.secret-protection"
	maximumBytesParameter = "scan.max-file-bytes"
	skippedParameter      = "scan.skip-directories"
	defaultMaximumBytes   = 1 << 20
	maximumListed         = 10
)

// statesAfterVerification are the demand states that prove the demand was verified.
var statesAfterVerification = map[string]bool{"delivery": true, "cleanup": true, "closed": true}

// statesThatStarted are the task states of a task that may already have written files.
var statesThatStarted = map[string]bool{
	policies.TaskSpecifying: true, policies.TaskSpecified: true, policies.TaskImplementing: true, policies.TaskVerifying: true,
	policies.TaskVerified: true, policies.TaskCompleted: true, policies.TaskReworkRequired: true, policies.TaskFailed: true,
}

// Kernel builds the builtins and the probes that need nothing but the kernel.
type Kernel struct {
	protocol    interfaces.ProtocolRepository
	project     interfaces.ProjectRepository
	store       interfaces.StateStore
	state       interfaces.WorkspaceStore
	sources     interfaces.WorkspaceStore
	governance  *services.GovernanceService
	tasks       *services.TaskStateService
	evidence    *services.EvidenceService
	guards      *services.GuardService
	transitions *services.TransitionService
	revisions   interfaces.RevisionProvider
	clock       interfaces.Clock
	rules       policies.TaskRules
}

// KernelDependencies are what the kernel controls read.
type KernelDependencies struct {
	Protocol    interfaces.ProtocolRepository
	Project     interfaces.ProjectRepository
	Store       interfaces.StateStore
	State       interfaces.WorkspaceStore
	Sources     interfaces.WorkspaceStore
	Governance  *services.GovernanceService
	Tasks       *services.TaskStateService
	Evidence    *services.EvidenceService
	Guards      *services.GuardService
	Transitions *services.TransitionService
	Revisions   interfaces.RevisionProvider
	Clock       interfaces.Clock
}

// NewKernel creates the kernel controls.
func NewKernel(dependencies KernelDependencies) *Kernel {
	return &Kernel{
		protocol: dependencies.Protocol, project: dependencies.Project, store: dependencies.Store, state: dependencies.State, sources: dependencies.Sources,
		governance: dependencies.Governance, tasks: dependencies.Tasks, evidence: dependencies.Evidence, guards: dependencies.Guards,
		transitions: dependencies.Transitions, revisions: dependencies.Revisions, clock: dependencies.Clock,
	}
}

// Builtins returns the builtin providers by reference.
func (k *Kernel) Builtins() map[string]interfaces.Builtin {
	return map[string]interfaces.Builtin{
		"guard.tool-use":          k.guardToolUse,
		"guard.completion":        k.guardCompletion,
		"guard.delegation":        k.guardDelegation,
		"guard.delivery-verified": k.guardDeliveryVerified,
		"workspace.scope-check":   k.scopeCheck,
		"security.secrets":        k.secretScan,
	}
}

func (k *Kernel) guardToolUse(ctx context.Context, input interfaces.BuiltinInput) (interfaces.BuiltinResult, error) {
	decision, err := k.guards.ToolUse(ctx, input.Demand, services.ToolUse{Command: input.Payload[payloadCommand], Path: input.Payload[payloadPath], Access: input.Payload[payloadAccess]})
	return decisionResult(decision), err
}

func (k *Kernel) guardCompletion(ctx context.Context, input interfaces.BuiltinInput) (interfaces.BuiltinResult, error) {
	decision, err := k.guards.Completion(ctx, input.Demand)
	return decisionResult(decision), err
}

func (k *Kernel) guardDelegation(ctx context.Context, input interfaces.BuiltinInput) (interfaces.BuiltinResult, error) {
	decision, err := k.guards.Delegation(ctx, input.Demand, services.DelegationContract{Task: input.Payload[payloadTask], Objective: input.Payload[payloadObjective], Acceptance: input.Payload[payloadAcceptance]})
	return decisionResult(decision), err
}

func (k *Kernel) guardDeliveryVerified(ctx context.Context, input interfaces.BuiltinInput) (interfaces.BuiltinResult, error) {
	state, err := k.transitions.Current(ctx, services.EntityDemand, entities.ScopeContext{DemandID: input.Demand}, input.Demand)
	if err != nil {
		return interfaces.BuiltinResult{}, err
	}
	if !statesAfterVerification[state] {
		return interfaces.BuiltinResult{Status: entities.OutcomeFailed, Summary: "the demand is in " + state + ": it was not verified yet"}, nil
	}
	return interfaces.BuiltinResult{Status: entities.OutcomePassed, Summary: "the demand was verified"}, nil
}

func (k *Kernel) scopeCheck(ctx context.Context, input interfaces.BuiltinInput) (interfaces.BuiltinResult, error) {
	graph, states, err := k.tasks.Snapshot(ctx, input.Demand)
	if err != nil {
		return interfaces.BuiltinResult{}, err
	}
	task, found := graph.Task(input.Task)
	if !found || len(task.WriteScope) == 0 {
		return interfaces.BuiltinResult{Status: entities.OutcomePassed, Summary: "the task declares no write scope"}, nil
	}
	changed, err := k.changedFiles(ctx, input)
	if err != nil {
		return interfaces.BuiltinResult{}, err
	}
	allowed := append([]string{}, task.WriteScope...)
	for _, other := range graph.Tasks {
		if other.ID != task.ID && statesThatStarted[states[other.ID]] {
			allowed = append(allowed, other.WriteScope...)
		}
	}
	outside := []string{}
	for _, file := range changed {
		if !k.rules.InScope(file, allowed) {
			outside = append(outside, file)
		}
	}
	if len(outside) > 0 {
		return interfaces.BuiltinResult{Status: entities.OutcomeFailed, Summary: strconv.Itoa(len(outside)) + " changed file(s) outside the write scope: " + listed(outside), Output: strings.Join(outside, "\n")}, nil
	}
	return interfaces.BuiltinResult{Status: entities.OutcomePassed, Summary: strconv.Itoa(len(changed)) + " changed file(s), all inside the write scope"}, nil
}

func (k *Kernel) secretScan(ctx context.Context, input interfaces.BuiltinInput) (interfaces.BuiltinResult, error) {
	firewall, err := k.evidence.Firewall(ctx)
	if err != nil {
		return interfaces.BuiltinResult{}, err
	}
	files := strings.Fields(input.Payload[payloadPaths])
	if len(files) == 0 {
		files, err = k.changedFiles(ctx, input)
	}
	if err != nil {
		return interfaces.BuiltinResult{}, err
	}
	limits, err := k.scanLimits(ctx)
	if err != nil {
		return interfaces.BuiltinResult{}, err
	}
	findings := []string{}
	scanned := 0
	for _, file := range files {
		if limits.skips(file) || !k.sources.Exists(ctx, file) {
			continue
		}
		content, err := k.sources.Read(ctx, file)
		if err != nil || len(content) > limits.maximumBytes {
			continue
		}
		scanned++
		for _, finding := range firewall.Scan(string(content)) {
			findings = append(findings, file+":"+strconv.Itoa(finding.Line)+" "+finding.Kind+" ("+finding.Pattern+")")
		}
	}
	if len(findings) > 0 {
		return interfaces.BuiltinResult{Status: entities.OutcomeFailed, Summary: strconv.Itoa(len(findings)) + " possible secret(s): " + listed(findings), Output: strings.Join(findings, "\n")}, nil
	}
	return interfaces.BuiltinResult{Status: entities.OutcomePassed, Summary: strconv.Itoa(scanned) + " changed file(s) scanned, no secret found"}, nil
}

// changedFiles returns the files changed since the task started, or since the baseline of
// the demand when the scope has no task.
func (k *Kernel) changedFiles(ctx context.Context, input interfaces.BuiltinInput) ([]string, error) {
	setting := services.SettingBaselineTree + input.Demand
	if input.Task != "" {
		setting = services.SettingTaskStartTree + input.Demand + "." + input.Task
	}
	tree, _, err := k.store.Setting(ctx, setting)
	if err != nil {
		return nil, err
	}
	files, err := k.revisions.ChangedFiles(ctx, tree)
	sort.Strings(files)
	return files, err
}

type scanLimits struct {
	maximumBytes int
	skipped      []string
}

func (l scanLimits) skips(file string) bool {
	for _, segment := range strings.Split(file, "/") {
		for _, skipped := range l.skipped {
			if segment == skipped {
				return true
			}
		}
	}
	return false
}

func (k *Kernel) scanLimits(ctx context.Context) (scanLimits, error) {
	protocolPolicies, err := k.protocol.Policies(ctx)
	if err != nil {
		return scanLimits{}, err
	}
	limits := scanLimits{maximumBytes: defaultMaximumBytes}
	for _, policy := range protocolPolicies {
		if policy.ID != secretPolicy {
			continue
		}
		limits.skipped = strings.Fields(policy.Parameters[skippedParameter])
		if maximum, err := strconv.Atoi(policy.Parameters[maximumBytesParameter]); err == nil && maximum > 0 {
			limits.maximumBytes = maximum
		}
	}
	return limits, nil
}

func decisionResult(decision policies.GuardDecision) interfaces.BuiltinResult {
	if decision.Decision == policies.GuardAllow {
		return interfaces.BuiltinResult{Status: entities.OutcomePassed, Summary: policies.GuardAllow}
	}
	return interfaces.BuiltinResult{Status: entities.OutcomeFailed, Summary: decision.Decision + " by " + decision.Guard + ": " + decision.Reason}
}

func listed(values []string) string {
	if len(values) <= maximumListed {
		return strings.Join(values, ", ")
	}
	return strings.Join(values[:maximumListed], ", ") + " and " + strconv.Itoa(len(values)-maximumListed) + " more"
}
