// Package adapter holds the use cases of the compatibility layer: translating the hooks of
// a harness, building the package a harness loads, installing and removing it.
package adapter

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// HookControls is what a dispatched hook needs from the kernel for one project.
type HookControls interface {
	// Initialized reports whether the project has A-SDD state.
	Initialized(ctx context.Context) bool
	// Adopted reports whether the project took A-SDD: it has A-SDD state, or a package of
	// A-SDD was installed for the project itself. A package installed for the user reaches
	// every project, so on its own it adopts none.
	Adopted(ctx context.Context) bool
	// GuardToolUse judges a command or an access to a path.
	GuardToolUse(ctx context.Context, command string, path string, access string) (policies.GuardDecision, error)
	// GuardCompletion judges whether the agent may stop now.
	GuardCompletion(ctx context.Context) (policies.GuardDecision, error)
	// RunHooks emits a canonical event and runs the hooks bound to it.
	RunHooks(ctx context.Context, event string, payload map[string]string) (entities.HookRun, error)
	// Orient returns where the work of the project stands.
	Orient(ctx context.Context) (entities.AdapterOrientation, error)
	// Close releases what the controls opened.
	Close() error
}

// HookControlProvider binds the kernel to the project a harness event belongs to.
type HookControlProvider interface {
	For(ctx context.Context, projectDirectory string) (HookControls, error)
}
