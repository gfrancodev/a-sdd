package control

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// ResolvedCapability is a capability with the provider that would perform it.
type ResolvedCapability struct {
	Capability entities.Capability
	Provider   entities.Provider
	Resolved   bool
}

// ListCapabilitiesUseCase lists every capability with its best provider.
type ListCapabilitiesUseCase struct {
	capabilities *services.CapabilityService
}

// NewListCapabilitiesUseCase creates the use case.
func NewListCapabilitiesUseCase(capabilities *services.CapabilityService) *ListCapabilitiesUseCase {
	return &ListCapabilitiesUseCase{capabilities: capabilities}
}

// Execute lists the capabilities.
func (u *ListCapabilitiesUseCase) Execute(ctx context.Context) ([]ResolvedCapability, error) {
	catalog, err := u.capabilities.Catalog(ctx)
	if err != nil {
		return nil, err
	}
	resolved := []ResolvedCapability{}
	for _, capability := range catalog {
		provider, found := capability.Best()
		resolved = append(resolved, ResolvedCapability{Capability: capability, Provider: provider, Resolved: found})
	}
	return resolved, nil
}

// ResolveCapabilityUseCase tells which provider performs a capability in this project.
type ResolveCapabilityUseCase struct {
	capabilities *services.CapabilityService
}

// NewResolveCapabilityUseCase creates the use case.
func NewResolveCapabilityUseCase(capabilities *services.CapabilityService) *ResolveCapabilityUseCase {
	return &ResolveCapabilityUseCase{capabilities: capabilities}
}

// Execute resolves the capability.
func (u *ResolveCapabilityUseCase) Execute(ctx context.Context, id string) (ResolvedCapability, error) {
	capability, provider, resolved, err := u.capabilities.Resolve(ctx, id)
	return ResolvedCapability{Capability: capability, Provider: provider, Resolved: resolved}, err
}

// RunCapabilityInput names the capability to perform.
type RunCapabilityInput struct {
	Capability string
	Scope      ControlScope
	Payload    map[string]string
}

// CapabilityResult is a run with the evidence it left.
type CapabilityResult struct {
	Run      entities.CapabilityRun
	Evidence entities.Evidence
}

// RunCapabilityUseCase performs a capability and records the evidence of the run.
type RunCapabilityUseCase struct {
	capabilities *services.CapabilityService
	governance   *services.GovernanceService
	evidence     *services.EvidenceService
	revisions    interfaces.RevisionProvider
	scopes       *ScopeResolver
}

// NewRunCapabilityUseCase creates the use case.
func NewRunCapabilityUseCase(capabilities *services.CapabilityService, governance *services.GovernanceService, evidence *services.EvidenceService, revisions interfaces.RevisionProvider, scopes *ScopeResolver) *RunCapabilityUseCase {
	return &RunCapabilityUseCase{capabilities: capabilities, governance: governance, evidence: evidence, revisions: revisions, scopes: scopes}
}

// Execute performs the capability.
func (u *RunCapabilityUseCase) Execute(ctx context.Context, input RunCapabilityInput) (CapabilityResult, error) {
	scope, err := u.scopes.Resolve(ctx, input.Scope)
	if err != nil {
		return CapabilityResult{}, err
	}
	run, revision, err := u.perform(ctx, input, scope)
	if err != nil {
		return CapabilityResult{}, err
	}
	return u.record(ctx, scope, run, revision)
}

func (u *RunCapabilityUseCase) perform(ctx context.Context, input RunCapabilityInput, scope entities.ScopeContext) (entities.CapabilityRun, entities.Revision, error) {
	revision, err := u.revisions.Current(ctx)
	if err != nil {
		return entities.CapabilityRun{}, entities.Revision{}, err
	}
	governance, err := u.governance.Effective(ctx, scope.DemandID)
	if err != nil {
		return entities.CapabilityRun{}, entities.Revision{}, err
	}
	run, err := u.capabilities.Run(ctx, input.Capability, interfaces.BuiltinInput{Demand: scope.DemandID, Task: scope.TaskID, Revision: revision, Governance: governance, Payload: input.Payload})
	return run, revision, err
}

func (u *RunCapabilityUseCase) record(ctx context.Context, scope entities.ScopeContext, run entities.CapabilityRun, revision entities.Revision) (CapabilityResult, error) {
	recorded, err := u.evidence.RecordRun(ctx, services.RunRecord{Scope: scope, Run: run, Revision: revision})
	if err != nil {
		return CapabilityResult{}, err
	}
	return CapabilityResult{Run: run, Evidence: recorded}, u.evidence.Publish(ctx, scope.DemandID)
}
