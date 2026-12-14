package workspace

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// SynchronizeWorkspaceInput asks to synchronize the branches of a demand. Update also brings
// the base into the branch of the demand with the strategy of governance.
type SynchronizeWorkspaceInput struct {
	Demand string
	Update bool
}

// SynchronizeWorkspaceUseCase fetches, prunes and fast forwards the branches the demand
// follows, the same work the builtin git.branch.synchronize does. A conflict stops the
// synchronization with nothing changed, and it is reported, never forced.
type SynchronizeWorkspaceUseCase struct {
	scopes       *Scopes
	synchronizer *Synchronizer
}

// NewSynchronizeWorkspaceUseCase creates the use case.
func NewSynchronizeWorkspaceUseCase(scopes *Scopes, synchronizer *Synchronizer) *SynchronizeWorkspaceUseCase {
	return &SynchronizeWorkspaceUseCase{scopes: scopes, synchronizer: synchronizer}
}

// Execute synchronizes the branches.
func (u *SynchronizeWorkspaceUseCase) Execute(ctx context.Context, input SynchronizeWorkspaceInput) (entities.SynchronizationReport, error) {
	request, err := u.resolve(ctx, input)
	if err != nil {
		return entities.SynchronizationReport{}, err
	}
	return u.synchronize(ctx, request)
}

func (u *SynchronizeWorkspaceUseCase) resolve(ctx context.Context, input SynchronizeWorkspaceInput) (SynchronizationRequest, error) {
	demand, governance, err := u.scopes.Resolve(ctx, input.Demand)
	return SynchronizationRequest{Demand: demand, Update: input.Update, Governance: governance}, err
}

func (u *SynchronizeWorkspaceUseCase) synchronize(ctx context.Context, request SynchronizationRequest) (entities.SynchronizationReport, error) {
	return u.synchronizer.Synchronize(ctx, request)
}
