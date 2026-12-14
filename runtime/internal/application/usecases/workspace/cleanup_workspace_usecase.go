package workspace

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
)

// CleanupWorkspaceInput asks to remove the temporary resources of a demand. Authority says
// who asked: the owner may order a removal that governance does not perform on its own.
type CleanupWorkspaceInput struct {
	Demand    string
	DryRun    bool
	Authority string
}

// CleanupWorkspaceUseCase removes the resources of a demand only through the safe cleanup
// gate: owned by the runtime, clean, integrated, unlocked and with evidence preserved.
// What fails a check is preserved with the reason. A dry run changes nothing.
type CleanupWorkspaceUseCase struct {
	scopes  *Scopes
	cleaner *Cleaner
}

// NewCleanupWorkspaceUseCase creates the use case.
func NewCleanupWorkspaceUseCase(scopes *Scopes, cleaner *Cleaner) *CleanupWorkspaceUseCase {
	return &CleanupWorkspaceUseCase{scopes: scopes, cleaner: cleaner}
}

// Execute cleans the workspace of the demand.
func (u *CleanupWorkspaceUseCase) Execute(ctx context.Context, input CleanupWorkspaceInput) (CleanupReport, error) {
	request, err := u.resolve(ctx, input)
	if err != nil {
		return CleanupReport{}, err
	}
	return u.clean(ctx, request)
}

func (u *CleanupWorkspaceUseCase) resolve(ctx context.Context, input CleanupWorkspaceInput) (CleanupRequest, error) {
	demand, governance, err := u.scopes.Resolve(ctx, input.Demand)
	return CleanupRequest{Demand: demand, DryRun: input.DryRun, OwnerAsked: input.Authority == services.ActorUser, Governance: governance}, err
}

func (u *CleanupWorkspaceUseCase) clean(ctx context.Context, request CleanupRequest) (CleanupReport, error) {
	return u.cleaner.Clean(ctx, request)
}
