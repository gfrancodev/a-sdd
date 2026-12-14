package services

import (
	"context"
	"sort"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	missingToolPolicy     = "quality.missing-tool"
	missingToolSkip       = "skip-with-record"
	failureActionWarn     = "warn"
	unresolvedSkipSummary = "skipped: the project has no tool for this control"
)

// HookService runs the hooks of a lifecycle event and records their evidence.
type HookService struct {
	protocol     interfaces.ProtocolRepository
	project      interfaces.ProjectRepository
	store        interfaces.StateStore
	governance   *GovernanceService
	facts        *FactService
	capabilities *CapabilityService
	evidence     *EvidenceService
	revisions    interfaces.RevisionProvider
	clock        interfaces.Clock
}

// NewHookService creates the service.
func NewHookService(protocol interfaces.ProtocolRepository, project interfaces.ProjectRepository, store interfaces.StateStore, governance *GovernanceService, facts *FactService, capabilities *CapabilityService, evidence *EvidenceService, revisions interfaces.RevisionProvider, clock interfaces.Clock) *HookService {
	return &HookService{protocol: protocol, project: project, store: store, governance: governance, facts: facts, capabilities: capabilities, evidence: evidence, revisions: revisions, clock: clock}
}

// Applicable returns the hooks of an event that governance switches on, in execution order.
func (s *HookService) Applicable(ctx context.Context, event string, scope entities.ScopeContext) ([]entities.Hook, error) {
	events, err := s.protocol.Events(ctx)
	if err != nil {
		return nil, err
	}
	if _, declared := events[event]; !declared {
		return nil, domainerrors.New(domainerrors.EventUnknown, event)
	}
	declared, err := s.protocol.Hooks(ctx)
	if err != nil {
		return nil, err
	}
	local, err := s.project.Hooks(ctx)
	if err != nil {
		return nil, err
	}
	governance, err := s.governance.Effective(ctx, scope.DemandID)
	if err != nil {
		return nil, err
	}
	evaluator, err := s.facts.Evaluator(ctx)
	if err != nil {
		return nil, err
	}
	facts, err := s.facts.Facts(ctx, scope)
	if err != nil {
		return nil, err
	}
	applicable := []entities.Hook{}
	for _, hook := range append(declared, local...) {
		if hook.Event != event || !hookEnabled(hook, governance, func(condition string) bool { return evaluator.Holds(condition, facts) }) {
			continue
		}
		applicable = append(applicable, hook)
	}
	sort.SliceStable(applicable, func(left int, right int) bool { return applicable[left].Order < applicable[right].Order })
	return applicable, nil
}

// Emit records a lifecycle event and runs its hooks.
func (s *HookService) Emit(ctx context.Context, event string, scope entities.ScopeContext, payload map[string]string) (entities.HookRun, error) {
	hooks, err := s.Applicable(ctx, event, scope)
	if err != nil {
		return entities.HookRun{}, err
	}
	revision, err := s.revisions.Current(ctx)
	if err != nil {
		return entities.HookRun{}, err
	}
	governance, err := s.governance.Effective(ctx, scope.DemandID)
	if err != nil {
		return entities.HookRun{}, err
	}
	if err := s.store.RecordEvent(ctx, entities.EventRecord{Event: event, Demand: scope.DemandID, Task: scope.TaskID, At: s.clock.Now().Format(TimeFormat)}); err != nil {
		return entities.HookRun{}, err
	}
	run := entities.HookRun{Event: event, Revision: revision}
	input := interfaces.BuiltinInput{Demand: scope.DemandID, Task: scope.TaskID, Event: event, Revision: revision, Governance: governance, Payload: payload}
	for _, hook := range hooks {
		result, err := s.runHook(ctx, hook, scope, input)
		if err != nil {
			return entities.HookRun{}, err
		}
		run.Results = append(run.Results, result)
	}
	return run, s.evidence.Publish(ctx, scope.DemandID)
}

func (s *HookService) runHook(ctx context.Context, hook entities.Hook, scope entities.ScopeContext, input interfaces.BuiltinInput) (entities.HookResult, error) {
	result := entities.HookResult{Hook: hook, Status: entities.OutcomePassed, Mandatory: hook.Blocking && hook.FailureAction != failureActionWarn}
	for _, step := range hook.Steps {
		run, err := s.capabilities.Run(ctx, step.Capability, input)
		if err != nil {
			return entities.HookResult{}, err
		}
		run = s.settleUnresolved(run, step, input.Governance)
		recorded, err := s.evidence.RecordRun(ctx, RunRecord{Scope: scope, Event: hook.Event, Hook: hook.ID, Blocking: result.Mandatory, Run: run, Revision: input.Revision})
		if err != nil {
			return entities.HookResult{}, err
		}
		result.Evidence = append(result.Evidence, recorded)
		if run.Status == entities.OutcomePassed || run.Status == entities.OutcomeSkipped {
			continue
		}
		result.Status = entities.OutcomeFailed
		result.Message = run.Capability + ": " + run.Summary
		return result, nil
	}
	return result, nil
}

// settleUnresolved decides what a control without a provider means: an optional step or a
// project that records the gap is skipped; otherwise the control fails.
func (s *HookService) settleUnresolved(run entities.CapabilityRun, step entities.HookStep, governance entities.EffectiveGovernance) entities.CapabilityRun {
	if run.Resolved && run.Status != entities.OutcomeNotVerified {
		return run
	}
	if step.Optional || (!run.Resolved && governance.Is(missingToolPolicy, missingToolSkip)) {
		run.Status = entities.OutcomeSkipped
		run.Summary = unresolvedSkipSummary
		return run
	}
	run.Status = entities.OutcomeFailed
	return run
}

func hookEnabled(hook entities.Hook, governance entities.EffectiveGovernance, holds func(condition string) bool) bool {
	for _, condition := range hook.Conditions {
		if condition.Policy != "" && !governance.Is(condition.Policy, condition.Equals) {
			return false
		}
		if condition.Condition != "" && !holds(condition.Condition) {
			return false
		}
	}
	return true
}
