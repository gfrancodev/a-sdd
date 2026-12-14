package workspace

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// ListWorktreesUseCase lists the working trees of the repository with their owner.
type ListWorktreesUseCase struct {
	scopes    *Scopes
	reader    interfaces.WorkingCopyReader
	worktrees *Worktrees
}

// NewListWorktreesUseCase creates the use case.
func NewListWorktreesUseCase(scopes *Scopes, reader interfaces.WorkingCopyReader, worktrees *Worktrees) *ListWorktreesUseCase {
	return &ListWorktreesUseCase{scopes: scopes, reader: reader, worktrees: worktrees}
}

// Execute lists the working trees.
func (u *ListWorktreesUseCase) Execute(ctx context.Context) ([]entities.WorkspaceWorktree, error) {
	governance, err := u.govern(ctx)
	if err != nil {
		return nil, err
	}
	return u.worktrees.Discover(ctx, governance)
}

func (u *ListWorktreesUseCase) govern(ctx context.Context) (entities.EffectiveGovernance, error) {
	if !u.reader.Repository(ctx) {
		return entities.EffectiveGovernance{}, domainerrors.New(domainerrors.NotARepository, "worktrees need a Git repository")
	}
	_, governance, err := u.scopes.Resolve(ctx, "")
	return governance, err
}

// AdoptWorktreeInput names an existing worktree the runtime takes over.
type AdoptWorktreeInput struct {
	Path   string
	Demand string
	Task   string
}

// AdoptWorktreeUseCase registers a worktree somebody else created, so that the runtime may
// manage it. Adoption is the explicit consent to treat it as a resource of the demand.
type AdoptWorktreeUseCase struct {
	scopes    *Scopes
	reader    interfaces.WorkingCopyReader
	worktrees *Worktrees
	register  *ResourceRegister
	locator   *Locator
}

// NewAdoptWorktreeUseCase creates the use case.
func NewAdoptWorktreeUseCase(scopes *Scopes, reader interfaces.WorkingCopyReader, worktrees *Worktrees, register *ResourceRegister, locator *Locator) *AdoptWorktreeUseCase {
	return &AdoptWorktreeUseCase{scopes: scopes, reader: reader, worktrees: worktrees, register: register, locator: locator}
}

// Execute adopts the worktree.
func (u *AdoptWorktreeUseCase) Execute(ctx context.Context, input AdoptWorktreeInput) (entities.WorkspaceResource, error) {
	draft, err := u.inspect(ctx, input)
	if err != nil {
		return entities.WorkspaceResource{}, err
	}
	if err := u.refuseRegistered(ctx, draft); err != nil {
		return entities.WorkspaceResource{}, err
	}
	return u.register.Record(ctx, draft, entities.ResourceOriginAdopted)
}

func (u *AdoptWorktreeUseCase) inspect(ctx context.Context, input AdoptWorktreeInput) (entities.WorkspaceResource, error) {
	if !u.reader.Repository(ctx) {
		return entities.WorkspaceResource{}, domainerrors.New(domainerrors.NotARepository, "worktrees need a Git repository")
	}
	demand, governance, err := u.scopes.Resolve(ctx, input.Demand)
	if err != nil {
		return entities.WorkspaceResource{}, err
	}
	worktree, refusal, err := u.worktrees.Adoptable(ctx, input.Path)
	if err != nil {
		return entities.WorkspaceResource{}, err
	}
	if refusal != "" {
		return entities.WorkspaceResource{}, domainerrors.New(domainerrors.WorkspaceOperationRefused, refusal)
	}
	record, _ := u.locator.Demand(ctx, demand)
	return entities.WorkspaceResource{
		Kind: entities.ResourceKindWorktree, Demand: demand, Task: input.Task, Location: u.locator.Relative(worktree.Path), Branch: worktree.Branch,
		BaseBranch: u.locator.BaseBranch(record, governance), Reason: "adopted from an existing worktree",
	}, nil
}

func (u *AdoptWorktreeUseCase) refuseRegistered(ctx context.Context, draft entities.WorkspaceResource) error {
	existing, found, err := u.register.Find(ctx, "", draft.Location)
	if err != nil {
		return err
	}
	if found {
		return domainerrors.New(domainerrors.WorkspaceOperationRefused, draft.Location+" is already registered as "+existing.ID)
	}
	return nil
}
