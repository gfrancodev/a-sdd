package control

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// GuardToolUseInput describes what a tool is about to do.
type GuardToolUseInput struct {
	Scope   ControlScope
	Command string
	Path    string
	Access  string
	// Owner is who makes the call. The leases this owner holds are renewed by the call.
	Owner string
}

// GuardToolUseUseCase decides whether a tool call is allowed, needs the user or is denied.
type GuardToolUseUseCase struct {
	guards *services.GuardService
	leases *services.LeaseService
	scopes *ScopeResolver
}

// NewGuardToolUseUseCase creates the use case.
func NewGuardToolUseUseCase(guards *services.GuardService, leases *services.LeaseService, scopes *ScopeResolver) *GuardToolUseUseCase {
	return &GuardToolUseUseCase{guards: guards, leases: leases, scopes: scopes}
}

// Execute judges the tool call. A call that is not denied counts as activity of its owner
// and renews the leases the owner holds.
func (u *GuardToolUseUseCase) Execute(ctx context.Context, input GuardToolUseInput) (policies.GuardDecision, error) {
	scope, err := u.scopes.Resolve(ctx, input.Scope)
	if err != nil {
		return policies.GuardDecision{}, err
	}
	decision, err := u.judge(ctx, scope.DemandID, input)
	if err != nil {
		return policies.GuardDecision{}, err
	}
	return decision, u.renew(ctx, scope.DemandID, input.Owner, decision)
}

func (u *GuardToolUseUseCase) judge(ctx context.Context, demand string, input GuardToolUseInput) (policies.GuardDecision, error) {
	access := input.Access
	if access == "" {
		access = policies.AccessRead
	}
	return u.guards.ToolUse(ctx, demand, services.ToolUse{Command: input.Command, Path: input.Path, Access: access})
}

func (u *GuardToolUseUseCase) renew(ctx context.Context, demand string, owner string, decision policies.GuardDecision) error {
	if decision.Decision == policies.GuardDeny {
		return nil
	}
	return u.leases.Renew(ctx, demand, owner)
}

// GuardCompletionUseCase decides whether the agent may stop now.
type GuardCompletionUseCase struct {
	guards *services.GuardService
	scopes *ScopeResolver
}

// NewGuardCompletionUseCase creates the use case.
func NewGuardCompletionUseCase(guards *services.GuardService, scopes *ScopeResolver) *GuardCompletionUseCase {
	return &GuardCompletionUseCase{guards: guards, scopes: scopes}
}

// Execute judges the stop.
func (u *GuardCompletionUseCase) Execute(ctx context.Context, scope ControlScope) (policies.GuardDecision, error) {
	resolved, err := u.scopes.Resolve(ctx, scope)
	if err != nil {
		return policies.GuardDecision{}, err
	}
	return u.guards.Completion(ctx, resolved.DemandID)
}
