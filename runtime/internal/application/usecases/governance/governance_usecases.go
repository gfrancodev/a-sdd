// Package governance holds the use cases that read and change the governance of a project.
package governance

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// ShowGovernanceInput selects the governance to read.
type ShowGovernanceInput struct {
	Demand string
	Policy string
}

// ShowGovernanceUseCase reads the effective governance, or one policy of it.
type ShowGovernanceUseCase struct {
	governance *services.GovernanceService
}

// NewShowGovernanceUseCase creates the use case.
func NewShowGovernanceUseCase(governance *services.GovernanceService) *ShowGovernanceUseCase {
	return &ShowGovernanceUseCase{governance: governance}
}

// Execute reads the governance.
func (u *ShowGovernanceUseCase) Execute(ctx context.Context, input ShowGovernanceInput) (entities.EffectiveGovernance, error) {
	effective, err := u.governance.Effective(ctx, input.Demand)
	if err != nil || input.Policy == "" {
		return effective, err
	}
	policy, defined := effective.Policies[input.Policy]
	if !defined {
		return entities.EffectiveGovernance{}, domainerrors.New(domainerrors.PolicyUnknown, input.Policy)
	}
	return entities.EffectiveGovernance{Profile: effective.Profile, Hash: effective.Hash, Order: []string{input.Policy}, Policies: map[string]entities.EffectivePolicy{input.Policy: policy}}, nil
}

// CompileGovernanceUseCase compiles the layers into the effective governance and writes it.
type CompileGovernanceUseCase struct {
	project    interfaces.ProjectRepository
	governance *services.GovernanceService
	clock      interfaces.Clock
}

// NewCompileGovernanceUseCase creates the use case.
func NewCompileGovernanceUseCase(project interfaces.ProjectRepository, governance *services.GovernanceService, clock interfaces.Clock) *CompileGovernanceUseCase {
	return &CompileGovernanceUseCase{project: project, governance: governance, clock: clock}
}

// Execute compiles the governance.
func (u *CompileGovernanceUseCase) Execute(ctx context.Context) (entities.EffectiveGovernance, error) {
	if !u.project.Initialized(ctx) {
		return entities.EffectiveGovernance{}, domainerrors.New(domainerrors.ProjectNotInitialized, "run asdd init")
	}
	u.governance.Invalidate()
	effective, err := u.governance.Effective(ctx, "")
	if err != nil {
		return entities.EffectiveGovernance{}, err
	}
	return effective, u.project.SaveEffectiveGovernance(ctx, effective, u.clock.Now().Format(services.TimeFormat))
}

// SetPolicyInput is a value for a policy and who decided it.
type SetPolicyInput struct {
	Policy    string
	Value     string
	Authority string
	Status    string
	Decision  string
	Demand    string
}

// SetPolicyUseCase records the value of a policy in the layer of the project, or of a demand.
// A protected policy changes only by decision of the user.
type SetPolicyUseCase struct {
	project    interfaces.ProjectRepository
	governance *services.GovernanceService
	clock      interfaces.Clock
	compiler   policies.GovernanceCompiler
}

// NewSetPolicyUseCase creates the use case.
func NewSetPolicyUseCase(project interfaces.ProjectRepository, governance *services.GovernanceService, clock interfaces.Clock) *SetPolicyUseCase {
	return &SetPolicyUseCase{project: project, governance: governance, clock: clock}
}

// Execute records the policy.
func (u *SetPolicyUseCase) Execute(ctx context.Context, input SetPolicyInput) (entities.EffectiveGovernance, error) {
	if err := u.checkInput(ctx, input); err != nil {
		return entities.EffectiveGovernance{}, err
	}
	if err := u.writeLayer(ctx, input); err != nil {
		return entities.EffectiveGovernance{}, err
	}
	return u.recompile(ctx, input)
}

func (u *SetPolicyUseCase) checkInput(ctx context.Context, input SetPolicyInput) error {
	if !u.project.Initialized(ctx) {
		return domainerrors.New(domainerrors.ProjectNotInitialized, "run asdd init")
	}
	definition, defined, err := u.governance.Definition(ctx, input.Policy)
	if err != nil {
		return err
	}
	if !defined {
		return domainerrors.New(domainerrors.PolicyUnknown, input.Policy)
	}
	if !u.compiler.ValidValue(definition, input.Value) {
		return domainerrors.New(domainerrors.PolicyValueInvalid, input.Policy+" does not accept "+input.Value)
	}
	if definition.Protected && input.Authority != services.ActorUser {
		return domainerrors.New(domainerrors.AuthorityRequired, input.Policy+" is protected; ask the owner and record the answer with --authority user")
	}
	return nil
}

func (u *SetPolicyUseCase) writeLayer(ctx context.Context, input SetPolicyInput) error {
	target := entities.LayerRepository
	if input.Demand != "" {
		target = entities.LayerDemand
	}
	layer, _, err := u.project.GovernanceLayer(ctx, target, input.Demand)
	if err != nil {
		return err
	}
	status := entities.PolicyStatus(input.Status)
	if status == "" {
		status = map[bool]entities.PolicyStatus{true: entities.StatusConfirmed, false: entities.StatusDelegated}[input.Authority == services.ActorUser]
	}
	assignment := entities.PolicyAssignment{ID: input.Policy, Value: input.Value, Status: status, Origin: input.Authority, Decision: input.Decision}
	kept := []entities.PolicyAssignment{}
	for _, existing := range layer.Assignments {
		if existing.ID != input.Policy {
			kept = append(kept, existing)
		}
	}
	layer.Layer, layer.Assignments = target, append(kept, assignment)
	return u.project.SaveGovernanceLayer(ctx, layer, input.Demand)
}

func (u *SetPolicyUseCase) recompile(ctx context.Context, input SetPolicyInput) (entities.EffectiveGovernance, error) {
	u.governance.Invalidate()
	effective, err := u.governance.Effective(ctx, "")
	if err != nil {
		return entities.EffectiveGovernance{}, err
	}
	if err := u.project.SaveEffectiveGovernance(ctx, effective, u.clock.Now().Format(services.TimeFormat)); err != nil {
		return entities.EffectiveGovernance{}, err
	}
	return u.governance.Effective(ctx, input.Demand)
}
