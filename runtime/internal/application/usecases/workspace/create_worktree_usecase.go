package workspace

import (
	"context"

	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// CreateWorktreeInput asks for the isolated working tree of a demand or of one of its tasks.
type CreateWorktreeInput struct {
	Demand string
	Task   string
	Branch string
	Base   string
}

// CreateWorktreeUseCase gives a demand its worktree under the strategy, the root and the limit
// of governance, and registers worktree and branch as resources of the runtime.
type CreateWorktreeUseCase struct {
	scopes    *Scopes
	reader    interfaces.WorkingCopyReader
	worktrees *Worktrees
}

// NewCreateWorktreeUseCase creates the use case.
func NewCreateWorktreeUseCase(scopes *Scopes, reader interfaces.WorkingCopyReader, worktrees *Worktrees) *CreateWorktreeUseCase {
	return &CreateWorktreeUseCase{scopes: scopes, reader: reader, worktrees: worktrees}
}

// Execute creates or reuses the worktree.
func (u *CreateWorktreeUseCase) Execute(ctx context.Context, input CreateWorktreeInput) (WorktreeProvision, error) {
	request, err := u.resolve(ctx, input)
	if err != nil {
		return WorktreeProvision{}, err
	}
	provision, err := u.create(ctx, request)
	if err != nil {
		return provision, err
	}
	return provision, u.refuse(provision)
}

func (u *CreateWorktreeUseCase) resolve(ctx context.Context, input CreateWorktreeInput) (WorktreeRequest, error) {
	if !u.reader.Repository(ctx) {
		return WorktreeRequest{}, domainerrors.New(domainerrors.NotARepository, "worktrees need a Git repository")
	}
	demand, governance, err := u.scopes.Resolve(ctx, input.Demand)
	return WorktreeRequest{Demand: demand, Task: input.Task, Branch: input.Branch, Base: input.Base, Governance: governance}, err
}

func (u *CreateWorktreeUseCase) create(ctx context.Context, request WorktreeRequest) (WorktreeProvision, error) {
	return u.worktrees.Create(ctx, request)
}

func (u *CreateWorktreeUseCase) refuse(provision WorktreeProvision) error {
	if provision.Refusal == "" {
		return nil
	}
	return domainerrors.New(domainerrors.WorkspaceOperationRefused, provision.Refusal)
}
