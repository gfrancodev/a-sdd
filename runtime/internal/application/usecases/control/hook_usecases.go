// Package control holds the use cases that expose the controls of the runtime: hooks,
// gates, capabilities and guards.
package control

import (
	"context"
	"sort"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// ControlScope names the demand and the task a control applies to. Both may be empty.
type ControlScope struct {
	Demand string
	Task   string
}

// ScopeResolver turns what the caller named into a scope, falling back to the active demand.
type ScopeResolver struct {
	project interfaces.ProjectRepository
	store   interfaces.StateStore
}

// NewScopeResolver creates the resolver.
func NewScopeResolver(project interfaces.ProjectRepository, store interfaces.StateStore) *ScopeResolver {
	return &ScopeResolver{project: project, store: store}
}

// Resolve returns the scope. Without a demand named and without an active one the scope is the project.
func (r *ScopeResolver) Resolve(ctx context.Context, scope ControlScope) (entities.ScopeContext, error) {
	if scope.Demand != "" || !r.project.Initialized(ctx) {
		return entities.ScopeContext{DemandID: scope.Demand, TaskID: scope.Task}, nil
	}
	active, _, err := r.store.Setting(ctx, services.SettingActiveDemand)
	return entities.ScopeContext{DemandID: active, TaskID: scope.Task}, err
}

// HookListing is the hooks of the plugin and of the project with whether governance enables them.
type HookListing struct {
	Hooks   []entities.Hook
	Enabled map[string]bool
}

// ListHooksUseCase lists every hook and whether it applies in the scope.
type ListHooksUseCase struct {
	protocol interfaces.ProtocolRepository
	project  interfaces.ProjectRepository
	hooks    *services.HookService
	scopes   *ScopeResolver
}

// NewListHooksUseCase creates the use case.
func NewListHooksUseCase(protocol interfaces.ProtocolRepository, project interfaces.ProjectRepository, hooks *services.HookService, scopes *ScopeResolver) *ListHooksUseCase {
	return &ListHooksUseCase{protocol: protocol, project: project, hooks: hooks, scopes: scopes}
}

// Execute lists the hooks.
func (u *ListHooksUseCase) Execute(ctx context.Context, scope ControlScope) (HookListing, error) {
	resolved, err := u.scopes.Resolve(ctx, scope)
	if err != nil {
		return HookListing{}, err
	}
	hooks, err := u.readHooks(ctx)
	if err != nil {
		return HookListing{}, err
	}
	return u.markEnabled(ctx, hooks, resolved)
}

func (u *ListHooksUseCase) readHooks(ctx context.Context) ([]entities.Hook, error) {
	declared, err := u.protocol.Hooks(ctx)
	if err != nil {
		return nil, err
	}
	local, err := u.project.Hooks(ctx)
	if err != nil {
		return nil, err
	}
	hooks := append(declared, local...)
	sort.SliceStable(hooks, func(left int, right int) bool {
		if hooks[left].Event != hooks[right].Event {
			return hooks[left].Event < hooks[right].Event
		}
		return hooks[left].Order < hooks[right].Order
	})
	return hooks, nil
}

func (u *ListHooksUseCase) markEnabled(ctx context.Context, hooks []entities.Hook, scope entities.ScopeContext) (HookListing, error) {
	listing := HookListing{Hooks: hooks, Enabled: map[string]bool{}}
	events := map[string]bool{}
	for _, hook := range hooks {
		if events[hook.Event] {
			continue
		}
		events[hook.Event] = true
		applicable, err := u.hooks.Applicable(ctx, hook.Event, scope)
		if err != nil {
			return HookListing{}, err
		}
		for _, enabled := range applicable {
			listing.Enabled[enabled.ID] = true
		}
	}
	return listing, nil
}

// RunHooksInput names the event to emit.
type RunHooksInput struct {
	Event   string
	Scope   ControlScope
	Payload map[string]string
}

// RunHooksUseCase emits a lifecycle event and runs its hooks.
type RunHooksUseCase struct {
	hooks  *services.HookService
	scopes *ScopeResolver
}

// NewRunHooksUseCase creates the use case.
func NewRunHooksUseCase(hooks *services.HookService, scopes *ScopeResolver) *RunHooksUseCase {
	return &RunHooksUseCase{hooks: hooks, scopes: scopes}
}

// Execute emits the event.
func (u *RunHooksUseCase) Execute(ctx context.Context, input RunHooksInput) (entities.HookRun, error) {
	if input.Event == "" {
		return entities.HookRun{}, domainerrors.New(domainerrors.ArgumentInvalid, "an event is required")
	}
	scope, err := u.scopes.Resolve(ctx, input.Scope)
	if err != nil {
		return entities.HookRun{}, err
	}
	return u.hooks.Emit(ctx, input.Event, scope, input.Payload)
}
