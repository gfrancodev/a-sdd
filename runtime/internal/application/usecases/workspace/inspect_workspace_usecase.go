package workspace

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// InspectWorkspaceInput names the demand whose workspace is inspected.
type InspectWorkspaceInput struct {
	Demand string
}

// workspaceInspection carries what the steps of the inspection share.
type workspaceInspection struct {
	demand     string
	governance entities.EffectiveGovernance
	status     entities.WorkspaceStatus
}

// InspectWorkspaceUseCase reports the state of the repository and of the register: branch,
// upstream distance, uncommitted work, worktrees with their owner and the open resources.
// It changes nothing.
type InspectWorkspaceUseCase struct {
	scopes    *Scopes
	reader    interfaces.WorkingCopyReader
	worktrees *Worktrees
	register  *ResourceRegister
	checks    *SafetyChecks
	locator   *Locator
}

// NewInspectWorkspaceUseCase creates the use case.
func NewInspectWorkspaceUseCase(scopes *Scopes, reader interfaces.WorkingCopyReader, worktrees *Worktrees, register *ResourceRegister, checks *SafetyChecks, locator *Locator) *InspectWorkspaceUseCase {
	return &InspectWorkspaceUseCase{scopes: scopes, reader: reader, worktrees: worktrees, register: register, checks: checks, locator: locator}
}

// Execute inspects the workspace.
func (u *InspectWorkspaceUseCase) Execute(ctx context.Context, input InspectWorkspaceInput) (entities.WorkspaceStatus, error) {
	inspection, err := u.locate(ctx, input)
	if err != nil {
		return entities.WorkspaceStatus{}, err
	}
	inspection, err = u.observe(ctx, inspection)
	if err != nil {
		return entities.WorkspaceStatus{}, err
	}
	return u.account(ctx, inspection)
}

func (u *InspectWorkspaceUseCase) locate(ctx context.Context, input InspectWorkspaceInput) (workspaceInspection, error) {
	demand, governance, err := u.scopes.Resolve(ctx, input.Demand)
	return workspaceInspection{demand: demand, governance: governance, status: entities.WorkspaceStatus{Root: u.locator.Root(), Repository: u.reader.Repository(ctx)}}, err
}

func (u *InspectWorkspaceUseCase) observe(ctx context.Context, inspection workspaceInspection) (workspaceInspection, error) {
	if !inspection.status.Repository {
		return inspection, nil
	}
	current, err := u.reader.Status(ctx, "")
	if err != nil {
		return inspection, err
	}
	inspection.status.Current = current
	inspection.status.Remote, _, _ = u.reader.Remote(ctx)
	inspection.status.Worktrees, err = u.worktrees.Discover(ctx, inspection.governance)
	if err != nil {
		return inspection, err
	}
	inspection.status.Branches, err = u.reader.Branches(ctx)
	return inspection, err
}

func (u *InspectWorkspaceUseCase) account(ctx context.Context, inspection workspaceInspection) (entities.WorkspaceStatus, error) {
	resources, err := u.register.All(ctx)
	if err != nil {
		return inspection.status, err
	}
	status := inspection.status
	for _, resource := range resources {
		if !resource.Open() {
			continue
		}
		status.Resources = append(status.Resources, resource)
		if inspection.status.Repository && u.checks.Observable(resource) && !u.checks.Exists(ctx, resource) {
			status.Missing = append(status.Missing, resource)
		}
	}
	return status, nil
}
