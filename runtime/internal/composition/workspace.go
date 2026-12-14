package composition

import (
	"github.com/gfrancodev/a-sdd/runtime/internal/application/controls"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/workspace"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/gitworkspace"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/xmlstore"
)

func init() { controlExtensions = append(controlExtensions, extendWorkspaceControls) }

// workspaceAssembly holds the collaborators the workspace use cases and controls share.
// Building it starts no process and reads no file.
type workspaceAssembly struct {
	copy         *gitworkspace.WorkingCopy
	files        *gitworkspace.HookFiles
	inspector    *gitworkspace.LocalInspector
	scopes       *workspace.Scopes
	locator      *workspace.Locator
	register     *workspace.ResourceRegister
	checks       *workspace.SafetyChecks
	worktrees    *workspace.Worktrees
	synchronizer *workspace.Synchronizer
	cleaner      *workspace.Cleaner
	committer    *workspace.Committer
	observer     *workspace.DeliveryObserver
}

// WorkspaceUseCases are the use cases of the workspace context.
type WorkspaceUseCases struct {
	Status           *workspace.InspectWorkspaceUseCase
	Synchronize      *workspace.SynchronizeWorkspaceUseCase
	Cleanup          *workspace.CleanupWorkspaceUseCase
	Resources        *workspace.ListResourcesUseCase
	CreateWorktree   *workspace.CreateWorktreeUseCase
	ListWorktrees    *workspace.ListWorktreesUseCase
	RemoveWorktree   *workspace.RemoveWorktreeUseCase
	AdoptWorktree    *workspace.AdoptWorktreeUseCase
	CreateBranch     *workspace.CreateBranchUseCase
	RegisterResource *workspace.RegisterResourceUseCase
	ReleaseResource  *workspace.ReleaseResourceUseCase
	SynchronizeHooks *workspace.SynchronizeHooksUseCase
	Delivery         *workspace.AdvanceDeliveryUseCase
}

// extendWorkspaceControls registers the builtins and the probes of the workspace context.
func extendWorkspaceControls(c *Container) {
	assembly := c.assembleWorkspace()
	k := c.Kernel
	workspaceControls := controls.NewWorkspace(controls.WorkspaceDependencies{
		Worktrees: assembly.worktrees, Synchronizer: assembly.synchronizer, Cleaner: assembly.cleaner, Committer: assembly.committer,
		Observer: assembly.observer, Register: assembly.register, Checks: assembly.checks, Locator: assembly.locator,
		Reader: assembly.copy, Files: assembly.files, Gates: k.Gates, Store: k.Store,
	})
	for reference, builtin := range workspaceControls.Builtins() {
		k.Builtins[reference] = builtin
	}
	for id, probe := range workspaceControls.Probes() {
		k.Probes[id] = probe
	}
}

func (c *Container) assembleWorkspace() workspaceAssembly {
	k := c.Kernel
	assembly := workspaceAssembly{
		copy: gitworkspace.NewWorkingCopy(c.ProjectRoot, k.Runner), files: gitworkspace.NewHookFiles(), inspector: gitworkspace.NewLocalInspector(),
		scopes: workspace.NewScopes(k.Documents, k.Store, k.Governance),
	}
	provider := gitworkspace.NewChangeRequestProvider(k.Runner)
	assembly.locator = workspace.NewLocator(k.Documents, assembly.copy, assembly.inspector, c.ProjectRoot)
	assembly.register = workspace.NewResourceRegister(xmlstore.NewWorkspaceResourceRepository(c.Project), k.Store, k.Transitions, k.Clock)
	assembly.checks = workspace.NewSafetyChecks(assembly.copy, provider, assembly.inspector, k.Store, c.Project, k.Clock, assembly.locator)
	assembly.worktrees = workspace.NewWorktrees(assembly.copy, assembly.copy, assembly.register, assembly.checks, assembly.locator, k.Hooks, k.Clock)
	assembly.synchronizer = workspace.NewSynchronizer(assembly.copy, assembly.copy, assembly.locator)
	assembly.cleaner = workspace.NewCleaner(assembly.copy, assembly.copy, assembly.register, assembly.checks, assembly.locator, k.Gates, k.Hooks, k.Protocol, k.Store)
	assembly.committer = workspace.NewCommitter(assembly.copy, assembly.copy, k.Tasks, assembly.locator)
	assembly.observer = workspace.NewDeliveryObserver(assembly.copy, provider, assembly.locator)
	return assembly
}

// Workspace builds the use cases of the workspace context.
func (c *Container) Workspace() WorkspaceUseCases {
	k := c.Kernel
	assembly := c.assembleWorkspace()
	return WorkspaceUseCases{
		Status:           workspace.NewInspectWorkspaceUseCase(assembly.scopes, assembly.copy, assembly.worktrees, assembly.register, assembly.checks, assembly.locator),
		Synchronize:      workspace.NewSynchronizeWorkspaceUseCase(assembly.scopes, assembly.synchronizer),
		Cleanup:          workspace.NewCleanupWorkspaceUseCase(assembly.scopes, assembly.cleaner),
		Resources:        workspace.NewListResourcesUseCase(assembly.register),
		CreateWorktree:   workspace.NewCreateWorktreeUseCase(assembly.scopes, assembly.copy, assembly.worktrees),
		ListWorktrees:    workspace.NewListWorktreesUseCase(assembly.scopes, assembly.copy, assembly.worktrees),
		RemoveWorktree:   workspace.NewRemoveWorktreeUseCase(assembly.scopes, assembly.register, assembly.cleaner, assembly.locator),
		AdoptWorktree:    workspace.NewAdoptWorktreeUseCase(assembly.scopes, assembly.copy, assembly.worktrees, assembly.register, assembly.locator),
		CreateBranch:     workspace.NewCreateBranchUseCase(assembly.scopes, assembly.copy, assembly.copy, assembly.register, assembly.locator),
		RegisterResource: workspace.NewRegisterResourceUseCase(assembly.scopes, assembly.register, assembly.locator),
		ReleaseResource:  workspace.NewReleaseResourceUseCase(assembly.register, assembly.checks),
		SynchronizeHooks: workspace.NewSynchronizeHooksUseCase(assembly.copy, assembly.files, assembly.inspector, assembly.locator),
		Delivery:         workspace.NewAdvanceDeliveryUseCase(assembly.scopes, assembly.observer, k.Transitions, k.Hooks, k.Store),
	}
}
