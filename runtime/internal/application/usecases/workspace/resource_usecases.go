package workspace

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

// ListResourcesInput selects the resources to list.
type ListResourcesInput struct {
	Demand         string
	IncludeRemoved bool
}

// ListResourcesUseCase lists the resources of the register with owner, origin and state.
type ListResourcesUseCase struct {
	register *ResourceRegister
}

// NewListResourcesUseCase creates the use case.
func NewListResourcesUseCase(register *ResourceRegister) *ListResourcesUseCase {
	return &ListResourcesUseCase{register: register}
}

// Execute lists the resources.
func (u *ListResourcesUseCase) Execute(ctx context.Context, input ListResourcesInput) ([]entities.WorkspaceResource, error) {
	resources, err := u.register.All(ctx)
	if err != nil {
		return nil, err
	}
	return u.filter(resources, input), nil
}

func (u *ListResourcesUseCase) filter(resources []entities.WorkspaceResource, input ListResourcesInput) []entities.WorkspaceResource {
	selected := []entities.WorkspaceResource{}
	for _, resource := range resources {
		wanted := input.Demand == "" || resource.Demand == input.Demand
		if wanted && (input.IncludeRemoved || resource.State != entities.ResourceRemoved) {
			selected = append(selected, resource)
		}
	}
	return selected
}

// RegisterResourceInput describes a resource the agent created outside the runtime.
type RegisterResourceInput struct {
	Kind      string
	Location  string
	Demand    string
	Task      string
	Branch    string
	ProcessID int
	Reason    string
}

// RegisterResourceUseCase adds to the register a resource that was created outside the
// runtime, so that it has an owner and an end. Its origin is adopted, never runtime.
type RegisterResourceUseCase struct {
	scopes   *Scopes
	register *ResourceRegister
	locator  *Locator
}

// NewRegisterResourceUseCase creates the use case.
func NewRegisterResourceUseCase(scopes *Scopes, register *ResourceRegister, locator *Locator) *RegisterResourceUseCase {
	return &RegisterResourceUseCase{scopes: scopes, register: register, locator: locator}
}

// Execute registers the resource.
func (u *RegisterResourceUseCase) Execute(ctx context.Context, input RegisterResourceInput) (entities.WorkspaceResource, error) {
	draft, err := u.describe(ctx, input)
	if err != nil {
		return entities.WorkspaceResource{}, err
	}
	if err := u.refuseDuplicate(ctx, draft); err != nil {
		return entities.WorkspaceResource{}, err
	}
	return u.register.Record(ctx, draft, entities.ResourceOriginAdopted)
}

func (u *RegisterResourceUseCase) describe(ctx context.Context, input RegisterResourceInput) (entities.WorkspaceResource, error) {
	demand, err := u.scopes.Demand(ctx, input.Demand)
	if err != nil {
		return entities.WorkspaceResource{}, err
	}
	draft := entities.WorkspaceResource{Kind: input.Kind, Demand: demand, Task: input.Task, Location: input.Location, Branch: input.Branch, ProcessID: input.ProcessID, Reason: input.Reason}
	pathKinds := map[string]bool{entities.ResourceKindWorktree: true, entities.ResourceKindTemporaryDirectory: true, entities.ResourceKindTemporaryFile: true}
	if pathKinds[input.Kind] && input.Location != "" {
		draft.Location = u.locator.Relative(u.locator.Absolute(input.Location))
	}
	if input.Kind == entities.ResourceKindBranch {
		draft.Branch = firstText(input.Branch, input.Location)
		draft.Location = draft.Branch
	}
	if input.Kind == entities.ResourceKindProcess && input.ProcessID <= 0 {
		return draft, domainerrors.New(domainerrors.ArgumentInvalid, "a process needs its process identifier")
	}
	return draft, nil
}

func (u *RegisterResourceUseCase) refuseDuplicate(ctx context.Context, draft entities.WorkspaceResource) error {
	existing, found, err := u.register.Find(ctx, "", draft.Location)
	if err != nil {
		return err
	}
	if found && existing.Kind == draft.Kind {
		return domainerrors.New(domainerrors.WorkspaceOperationRefused, draft.Location+" is already registered as "+existing.ID)
	}
	return nil
}

// ReleaseResourceInput names the resource whose use ended.
type ReleaseResourceInput struct {
	Resource string
	Removed  bool
}

// ReleaseResourceUseCase records that the work that used a resource ended. When the resource
// no longer exists it also records the removal, through the safe cleanup gate. It deletes nothing.
type ReleaseResourceUseCase struct {
	register *ResourceRegister
	checks   *SafetyChecks
}

// NewReleaseResourceUseCase creates the use case.
func NewReleaseResourceUseCase(register *ResourceRegister, checks *SafetyChecks) *ReleaseResourceUseCase {
	return &ReleaseResourceUseCase{register: register, checks: checks}
}

// Execute releases the resource.
func (u *ReleaseResourceUseCase) Execute(ctx context.Context, input ReleaseResourceInput) (entities.WorkspaceResource, error) {
	resource, err := u.find(ctx, input)
	if err != nil {
		return entities.WorkspaceResource{}, err
	}
	released, err := u.release(ctx, resource)
	if err != nil {
		return released, err
	}
	return u.settle(ctx, released, input)
}

func (u *ReleaseResourceUseCase) find(ctx context.Context, input ReleaseResourceInput) (entities.WorkspaceResource, error) {
	resource, found, err := u.register.Find(ctx, input.Resource, input.Resource)
	if err != nil {
		return entities.WorkspaceResource{}, err
	}
	if !found {
		return entities.WorkspaceResource{}, domainerrors.New(domainerrors.WorkspaceResourceNotFound, input.Resource)
	}
	if resource.State == entities.ResourceRemoved {
		return resource, domainerrors.New(domainerrors.WorkspaceResourceStateInvalid, resource.ID+" was already removed")
	}
	return resource, nil
}

func (u *ReleaseResourceUseCase) release(ctx context.Context, resource entities.WorkspaceResource) (entities.WorkspaceResource, error) {
	if resource.State != entities.ResourceActive {
		return resource, nil
	}
	released, _, err := u.register.Move(ctx, resource, transitionRelease, "")
	return released, err
}

// settle records the removal of a released resource that is gone. A resource the runtime can
// observe must really be gone; for the other kinds the declaration of the caller is the fact.
func (u *ReleaseResourceUseCase) settle(ctx context.Context, resource entities.WorkspaceResource, input ReleaseResourceInput) (entities.WorkspaceResource, error) {
	exists := u.checks.Exists(ctx, resource)
	observable := u.checks.Observable(resource)
	if input.Removed && observable && exists {
		return resource, domainerrors.New(domainerrors.WorkspaceResourceStateInvalid, resource.ID+" still exists at "+resource.Location+": it was released, not removed")
	}
	gone := (observable && !exists) || (!observable && input.Removed)
	if !gone || resource.State != entities.ResourceIdle {
		return resource, nil
	}
	removed, outcome, err := u.register.Move(ctx, resource, transitionRemove, "released and no longer present")
	if err != nil {
		return removed, err
	}
	if !outcome.Moved {
		return removed, domainerrors.New(domainerrors.WorkspaceUnsafe, "the gate "+GateSafeCleanup+" refused the removal of "+resource.ID+": "+failures(outcome.Failures()[0]))
	}
	return removed, nil
}
