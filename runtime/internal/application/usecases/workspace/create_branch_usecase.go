package workspace

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// CreateBranchInput asks for the branch of a demand.
type CreateBranchInput struct {
	Demand string
	Name   string
	Base   string
	Stay   bool
}

// BranchCreation is the branch that was created.
type BranchCreation struct {
	Branch     string
	Base       string
	StartPoint string
	Switched   bool
	Resource   entities.WorkspaceResource
}

// branchPlan is a validated request for a branch.
type branchPlan struct {
	demand     entities.Demand
	recorded   bool
	demandID   string
	branch     string
	base       string
	startPoint string
}

// CreateBranchUseCase creates the branch of a demand from its base, with the name pattern of
// governance, and registers it as a resource of the runtime. It is how a demand gets its
// branch when governance uses no worktree.
type CreateBranchUseCase struct {
	scopes   *Scopes
	reader   interfaces.WorkingCopyReader
	writer   interfaces.WorkingCopyWriter
	register *ResourceRegister
	locator  *Locator
	branches policies.WorkspaceBranchRules
}

// NewCreateBranchUseCase creates the use case.
func NewCreateBranchUseCase(scopes *Scopes, reader interfaces.WorkingCopyReader, writer interfaces.WorkingCopyWriter, register *ResourceRegister, locator *Locator) *CreateBranchUseCase {
	return &CreateBranchUseCase{scopes: scopes, reader: reader, writer: writer, register: register, locator: locator}
}

// Execute creates the branch.
func (u *CreateBranchUseCase) Execute(ctx context.Context, input CreateBranchInput) (BranchCreation, error) {
	plan, err := u.plan(ctx, input)
	if err != nil {
		return BranchCreation{}, err
	}
	plan, err = u.base(ctx, plan)
	if err != nil {
		return BranchCreation{}, err
	}
	creation, err := u.create(ctx, plan, input)
	if err != nil {
		return creation, err
	}
	return u.record(ctx, plan, creation)
}

// plan validates the name: a valid reference, not protected, following the pattern, not taken.
func (u *CreateBranchUseCase) plan(ctx context.Context, input CreateBranchInput) (branchPlan, error) {
	if !u.reader.Repository(ctx) {
		return branchPlan{}, domainerrors.New(domainerrors.NotARepository, "a branch needs a Git repository")
	}
	demandID, governance, err := u.scopes.Resolve(ctx, input.Demand)
	if err != nil {
		return branchPlan{}, err
	}
	if demandID == "" {
		return branchPlan{}, domainerrors.New(domainerrors.WorkspaceOperationRefused, "a branch of the runtime belongs to a demand: create or select one first")
	}
	plan := branchPlan{demandID: demandID}
	plan.demand, plan.recorded = u.locator.Demand(ctx, demandID)
	rules := settings{governance}
	pattern := rules.text(PolicyBranchPattern, defaultBranchPattern)
	plan.branch = firstText(input.Name, u.branches.Compose(pattern, plan.demand.Classification.Type, demandID, plan.demand.Title))
	plan.base = firstText(input.Base, plan.demand.Workspace.BaseBranch, rules.text(PolicyBranchBase, defaultBaseBranch))
	if !u.reader.ValidBranchName(ctx, plan.branch) {
		return plan, domainerrors.New(domainerrors.BranchNameInvalid, plan.branch+" is not a valid reference name")
	}
	if u.locator.Protected(plan.branch, governance) {
		return plan, domainerrors.New(domainerrors.BranchNameInvalid, plan.branch+" is a protected branch")
	}
	if !u.branches.Follows(pattern, plan.branch) {
		return plan, domainerrors.New(domainerrors.BranchNameInvalid, plan.branch+" does not follow the pattern of governance "+pattern)
	}
	if _, taken := u.reader.Resolve(ctx, branchReference(plan.branch)); taken {
		return plan, domainerrors.New(domainerrors.WorkspaceOperationRefused, "the branch "+plan.branch+" already exists")
	}
	return plan, nil
}

// base finds the freshest known revision of the base branch.
func (u *CreateBranchUseCase) base(ctx context.Context, plan branchPlan) (branchPlan, error) {
	if remote, _, configured := u.reader.Remote(ctx); configured {
		_, _ = u.writer.Fetch(ctx, remote)
	}
	startPoint, known := u.locator.BaseRevision(ctx, plan.base)
	if !known {
		return plan, domainerrors.New(domainerrors.WorkspaceOperationRefused, "the base branch "+plan.base+" does not exist")
	}
	plan.startPoint = startPoint
	return plan, nil
}

func (u *CreateBranchUseCase) create(ctx context.Context, plan branchPlan, input CreateBranchInput) (BranchCreation, error) {
	creation := BranchCreation{Branch: plan.branch, Base: plan.base, StartPoint: plan.startPoint}
	if _, err := u.writer.CreateBranch(ctx, plan.branch, plan.startPoint); err != nil {
		return creation, err
	}
	if input.Stay {
		return creation, nil
	}
	_, err := u.writer.SwitchBranch(ctx, "", plan.branch)
	creation.Switched = err == nil
	return creation, nil
}

func (u *CreateBranchUseCase) record(ctx context.Context, plan branchPlan, creation BranchCreation) (BranchCreation, error) {
	draft := entities.WorkspaceResource{Kind: entities.ResourceKindBranch, Demand: plan.demandID, Location: plan.branch, Branch: plan.branch, BaseBranch: plan.base}
	resource, err := u.register.Record(ctx, draft, entities.ResourceOriginRuntime)
	creation.Resource = resource
	if err != nil || !plan.recorded {
		return creation, err
	}
	plan.demand.Workspace.Branch, plan.demand.Workspace.BaseBranch = plan.branch, plan.base
	return creation, u.locator.documents.SaveDemand(ctx, plan.demand)
}
