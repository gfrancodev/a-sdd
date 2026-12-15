package composition

import (
	"context"

	adapterusecases "github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/adapter"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/control"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
	adapterinfrastructure "github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/adapter"
)

// AdapterUseCases groups the use cases of the compatibility layer.
type AdapterUseCases struct {
	Dispatch  *adapterusecases.DispatchHookUseCase
	Package   *adapterusecases.BuildPackageUseCase
	Install   *adapterusecases.InstallPackageUseCase
	Uninstall *adapterusecases.UninstallPackageUseCase
	Update    *adapterusecases.UpdatePackagesUseCase
}

// Adapter wires the compatibility layer. The options are the locations chosen on the
// command line: an explicit project root pins the hook dispatch to that project, and
// without one the project comes from the payload of the harness.
func (c *Container) Adapter(options Options) AdapterUseCases {
	repository := adapterinfrastructure.NewXMLAdapterRepository(c.Resources)
	renderer := adapterinfrastructure.NewPongoTemplateRenderer(c.Resources)
	assembler := adapterusecases.NewPackageAssembler(repository, c.Resources, renderer, c.Frontmatter, c.Collections)
	deployer := adapterusecases.NewPackageDeployer(adapterinfrastructure.NewDirectoryDeploymentStore())
	installations := adapterusecases.NewProjectInstallations(repository, deployer)
	provider := adapterControlProvider{current: c, pinned: options.ProjectRoot != "", locator: adapterinfrastructure.NewEnvironmentProjectLocator(), installations: installations}
	install := adapterusecases.NewInstallPackageUseCase(repository, assembler, deployer)
	return AdapterUseCases{
		Dispatch:  adapterusecases.NewDispatchHookUseCase(repository, adapterinfrastructure.NewProtocolRegistry(), provider),
		Package:   adapterusecases.NewBuildPackageUseCase(assembler, deployer),
		Install:   install,
		Uninstall: adapterusecases.NewUninstallPackageUseCase(repository, deployer),
		Update:    adapterusecases.NewUpdatePackagesUseCase(repository, deployer, install),
	}
}

// adapterControlProvider binds the kernel to the project a harness event belongs to.
// A harness can run a hook from a directory that is not the project, so the project of
// the payload wins over the working directory of the process.
type adapterControlProvider struct {
	current       *Container
	pinned        bool
	locator       interfaces.AdapterProjectLocator
	installations adapterusecases.ProjectInstallations
}

// For returns the controls of the project that holds the directory.
func (p adapterControlProvider) For(_ context.Context, projectDirectory string) (adapterusecases.HookControls, error) {
	located := p.locator.Locate(projectDirectory)
	if p.pinned || located == "" || located == p.current.ProjectRoot {
		return adapterHookControls{container: p.current, installations: p.installations}, nil
	}
	return adapterHookControls{container: NewContainer(Options{PluginRoot: p.current.PluginRoot, ProjectRoot: located}), owned: true, installations: p.installations}, nil
}

// adapterHookControls exposes the guards, the hooks and the orientation of one container
// to the hook dispatch.
type adapterHookControls struct {
	container     *Container
	owned         bool
	installations adapterusecases.ProjectInstallations
}

// Initialized reports whether the project has A-SDD state.
func (a adapterHookControls) Initialized(ctx context.Context) bool {
	return a.container.Kernel.Documents.Initialized(ctx)
}

// Adopted reports whether the project has A-SDD state or a package installed for itself.
func (a adapterHookControls) Adopted(ctx context.Context) bool {
	return a.Initialized(ctx) || a.installations.Present(ctx, a.container.ProjectRoot)
}

// GuardToolUse judges a command or an access to a path.
func (a adapterHookControls) GuardToolUse(ctx context.Context, command string, path string, access string) (policies.GuardDecision, error) {
	return a.container.Control.GuardToolUse.Execute(ctx, control.GuardToolUseInput{Command: command, Path: path, Access: access})
}

// GuardCompletion judges whether the agent may stop now.
func (a adapterHookControls) GuardCompletion(ctx context.Context) (policies.GuardDecision, error) {
	return a.container.Control.GuardCompletion.Execute(ctx, control.ControlScope{})
}

// RunHooks emits a canonical event and runs the hooks bound to it.
func (a adapterHookControls) RunHooks(ctx context.Context, event string, payload map[string]string) (entities.HookRun, error) {
	return a.container.Control.RunHooks.Execute(ctx, control.RunHooksInput{Event: event, Payload: payload})
}

// Orient returns where the work of the project stands.
func (a adapterHookControls) Orient(ctx context.Context) (entities.AdapterOrientation, error) {
	orientation, err := a.container.Orient.Execute(ctx)
	if err != nil {
		return entities.AdapterOrientation{}, err
	}
	return entities.AdapterOrientation{
		Initialized: orientation.Initialized, ProjectRoot: orientation.ProjectRoot, Demand: orientation.Active,
		State: orientation.Position.State, Phase: orientation.Position.Phase.ID, OpenTasks: orientation.OpenTasks, Next: orientation.Next,
	}, nil
}

// Close releases a container that was opened for another project.
func (a adapterHookControls) Close() error {
	if !a.owned {
		return nil
	}
	return a.container.Close()
}
