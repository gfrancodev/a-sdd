package workspace

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/factories"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// ResourceRegister records every temporary resource the runtime creates or adopts and moves
// each one through the resource state machine. The state store is the authority for the
// state; the register document is its projection, with owner, origin and location.
type ResourceRegister struct {
	repository  interfaces.WorkspaceResourceRepository
	store       interfaces.StateStore
	transitions *services.TransitionService
	clock       interfaces.Clock
	factory     factories.WorkspaceResourceFactory
}

// NewResourceRegister creates the register.
func NewResourceRegister(repository interfaces.WorkspaceResourceRepository, store interfaces.StateStore, transitions *services.TransitionService, clock interfaces.Clock) *ResourceRegister {
	return &ResourceRegister{repository: repository, store: store, transitions: transitions, clock: clock}
}

// All returns every registered resource with the state the store holds.
func (r *ResourceRegister) All(ctx context.Context) ([]entities.WorkspaceResource, error) {
	resources, err := r.repository.Load(ctx)
	if err != nil {
		return nil, err
	}
	states, err := r.store.States(ctx, EntityResource, "")
	if err != nil {
		return nil, err
	}
	for index := range resources {
		if state, moved := states[resources[index].ID]; moved {
			resources[index].State = state
		}
	}
	return resources, nil
}

// Of returns the resources of one demand. An empty demand selects the resources of the project.
func (r *ResourceRegister) Of(ctx context.Context, demand string) ([]entities.WorkspaceResource, error) {
	resources, err := r.All(ctx)
	if err != nil {
		return nil, err
	}
	owned := []entities.WorkspaceResource{}
	for _, resource := range resources {
		if resource.Demand == demand {
			owned = append(owned, resource)
		}
	}
	return owned, nil
}

// Find returns the live resource with an identifier, or the one registered at a location.
func (r *ResourceRegister) Find(ctx context.Context, reference string, location string) (entities.WorkspaceResource, bool, error) {
	resources, err := r.All(ctx)
	if err != nil {
		return entities.WorkspaceResource{}, false, err
	}
	for _, resource := range resources {
		if resource.ID == reference {
			return resource, true, nil
		}
	}
	for _, resource := range resources {
		if resource.State != entities.ResourceRemoved && resource.Location == location {
			return resource, true, nil
		}
	}
	return entities.WorkspaceResource{}, false, nil
}

// Record registers a resource that now exists and moves it to active.
func (r *ResourceRegister) Record(ctx context.Context, draft entities.WorkspaceResource, origin string) (entities.WorkspaceResource, error) {
	if !r.factory.KnownKind(draft.Kind) {
		return entities.WorkspaceResource{}, domainerrors.New(domainerrors.ArgumentInvalid, "unknown kind of resource: "+draft.Kind)
	}
	if draft.Location == "" {
		return entities.WorkspaceResource{}, domainerrors.New(domainerrors.ArgumentInvalid, "a resource needs a location")
	}
	sequence, err := r.store.NextIdentifier(ctx, resourceSequence)
	if err != nil {
		return entities.WorkspaceResource{}, err
	}
	resource := r.factory.Create(r.factory.Identifier(sequence), draft, origin, r.clock.Now().Format(services.TimeFormat))
	if err := r.write(ctx, resource); err != nil {
		return entities.WorkspaceResource{}, err
	}
	moved, _, err := r.Move(ctx, resource, transitionCreate, resource.Reason)
	return moved, err
}

// Move performs one transition of a resource. When a gate refuses it the resource stays
// where it is and the outcome carries the failed checks.
func (r *ResourceRegister) Move(ctx context.Context, resource entities.WorkspaceResource, transition string, reason string) (entities.WorkspaceResource, services.TransitionOutcome, error) {
	outcome, err := r.transitions.Move(ctx, services.TransitionRequest{
		Entity: EntityResource, ID: resource.ID, Transition: transition, Scope: entities.ScopeContext{DemandID: resource.Demand, ResourceID: resource.ID}, Actor: services.ActorRuntime,
		Payload: map[string]string{payloadResource: resource.ID, payloadKind: resource.Kind, payloadLocation: resource.Location, payloadReason: reason},
	})
	if !outcome.Moved {
		return resource, outcome, err
	}
	resource.State, resource.Reason = outcome.To, reason
	resource.UpdatedAt = r.clock.Now().Format(services.TimeFormat)
	if failure := r.write(ctx, resource); failure != nil {
		return resource, outcome, failure
	}
	return resource, outcome, err
}

// write stores one resource in the register document, replacing its previous record.
func (r *ResourceRegister) write(ctx context.Context, resource entities.WorkspaceResource) error {
	resources, err := r.repository.Load(ctx)
	if err != nil {
		return err
	}
	replaced := false
	for index := range resources {
		if resources[index].ID == resource.ID {
			resources[index], replaced = resource, true
		}
	}
	if !replaced {
		resources = append(resources, resource)
	}
	return r.repository.Save(ctx, resources, r.clock.Now().Format(services.TimeFormat))
}
