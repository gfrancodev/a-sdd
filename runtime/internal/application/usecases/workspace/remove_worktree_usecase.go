package workspace

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

// RemoveWorktreeInput names a registered worktree by resource identifier or by path.
type RemoveWorktreeInput struct {
	Target    string
	DryRun    bool
	Authority string
}

// RemoveWorktreeUseCase removes one worktree the runtime owns, only when the safe cleanup
// gate passes for it. A worktree the register does not know is never touched.
type RemoveWorktreeUseCase struct {
	scopes   *Scopes
	register *ResourceRegister
	cleaner  *Cleaner
	locator  *Locator
}

// NewRemoveWorktreeUseCase creates the use case.
func NewRemoveWorktreeUseCase(scopes *Scopes, register *ResourceRegister, cleaner *Cleaner, locator *Locator) *RemoveWorktreeUseCase {
	return &RemoveWorktreeUseCase{scopes: scopes, register: register, cleaner: cleaner, locator: locator}
}

// Execute removes the worktree or says why it stays.
func (u *RemoveWorktreeUseCase) Execute(ctx context.Context, input RemoveWorktreeInput) (CleanupReport, error) {
	resource, err := u.find(ctx, input)
	if err != nil {
		return CleanupReport{}, err
	}
	request, err := u.resolve(ctx, resource, input)
	if err != nil {
		return CleanupReport{}, err
	}
	return u.remove(ctx, request)
}

func (u *RemoveWorktreeUseCase) find(ctx context.Context, input RemoveWorktreeInput) (entities.WorkspaceResource, error) {
	resource, found, err := u.register.Find(ctx, input.Target, u.locator.Relative(u.locator.Absolute(input.Target)))
	if err != nil {
		return resource, err
	}
	if !found {
		return resource, domainerrors.New(domainerrors.ResourceNotOwned, input.Target+" is not in the register: the runtime did not create it and does not remove it")
	}
	if resource.Kind != entities.ResourceKindWorktree {
		return resource, domainerrors.New(domainerrors.ArgumentInvalid, resource.ID+" is a "+resource.Kind+", not a worktree")
	}
	return resource, nil
}

func (u *RemoveWorktreeUseCase) resolve(ctx context.Context, resource entities.WorkspaceResource, input RemoveWorktreeInput) (CleanupRequest, error) {
	_, governance, err := u.scopes.Resolve(ctx, resource.Demand)
	return CleanupRequest{Demand: resource.Demand, Target: resource.ID, DryRun: input.DryRun, OwnerAsked: input.Authority == services.ActorUser, Governance: governance}, err
}

func (u *RemoveWorktreeUseCase) remove(ctx context.Context, request CleanupRequest) (CleanupReport, error) {
	return u.cleaner.Clean(ctx, request)
}
