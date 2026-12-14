package adapter

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// BuildPackageInput names the harness to package and where the packages go.
type BuildPackageInput struct {
	Target string
	Output string
}

// BuildPackageUseCase builds the directory each harness loads, one directory for each
// harness under the output directory. The same input gives the same files.
type BuildPackageUseCase struct {
	assembler *PackageAssembler
	deployer  *PackageDeployer
}

// NewBuildPackageUseCase creates the use case.
func NewBuildPackageUseCase(assembler *PackageAssembler, deployer *PackageDeployer) *BuildPackageUseCase {
	return &BuildPackageUseCase{assembler: assembler, deployer: deployer}
}

// Execute builds the packages and returns what was written for each harness.
func (u *BuildPackageUseCase) Execute(ctx context.Context, input BuildPackageInput) ([]entities.AdapterDeployment, error) {
	if err := u.requireOutput(input); err != nil {
		return nil, err
	}
	adapters, err := u.assembler.Select(ctx, input.Target)
	if err != nil {
		return nil, err
	}
	version, err := u.assembler.Version(ctx)
	if err != nil {
		return nil, err
	}
	return u.write(ctx, input, adapters, version)
}

func (u *BuildPackageUseCase) requireOutput(input BuildPackageInput) error {
	if input.Output == "" {
		return domainerrors.New(domainerrors.PackageFailed, "the output directory is required")
	}
	return nil
}

func (u *BuildPackageUseCase) write(ctx context.Context, input BuildPackageInput, adapters []entities.Adapter, version string) ([]entities.AdapterDeployment, error) {
	deployments := make([]entities.AdapterDeployment, 0, len(adapters))
	for _, adapter := range adapters {
		assembled, err := u.assembler.Assemble(ctx, adapter)
		if err != nil {
			return nil, err
		}
		deployment, err := u.deployer.Deploy(ctx, deploymentRequest{
			Manifest: entities.AdapterManifest{Harness: adapter.Harness, Scope: entities.AdapterScopePackage, Version: version},
			Base:     input.Output, Prefix: adapter.Harness, Files: assembled.Files, Instructions: adapter.Instructions,
		})
		if err != nil {
			return nil, err
		}
		deployments = append(deployments, deployment)
	}
	return deployments, nil
}

// InstallPackageInput names the harness, the scope and the directory of an installation.
type InstallPackageInput struct {
	Target    string
	Scope     string
	Directory string
	DryRun    bool
}

// InstallPackageUseCase writes the package of one harness into a directory the caller
// names. It never chooses a directory: without one it refuses.
type InstallPackageUseCase struct {
	adapters  interfaces.AdapterRepository
	assembler *PackageAssembler
	deployer  *PackageDeployer
}

// NewInstallPackageUseCase creates the use case.
func NewInstallPackageUseCase(adapters interfaces.AdapterRepository, assembler *PackageAssembler, deployer *PackageDeployer) *InstallPackageUseCase {
	return &InstallPackageUseCase{adapters: adapters, assembler: assembler, deployer: deployer}
}

// Execute installs the package, or with a dry run only says what it would do.
func (u *InstallPackageUseCase) Execute(ctx context.Context, input InstallPackageInput) (entities.AdapterDeployment, error) {
	if err := requireDirectory(input.Directory); err != nil {
		return entities.AdapterDeployment{}, err
	}
	adapter, target, err := u.locate(ctx, input)
	if err != nil {
		return entities.AdapterDeployment{}, err
	}
	assembled, err := u.assembler.Assemble(ctx, adapter)
	if err != nil {
		return entities.AdapterDeployment{}, err
	}
	version, err := u.assembler.Version(ctx)
	if err != nil {
		return entities.AdapterDeployment{}, err
	}
	return u.deployer.Deploy(ctx, deploymentRequest{
		Manifest: entities.AdapterManifest{Harness: adapter.Harness, Scope: input.Scope, Version: version},
		Base:     input.Directory, Prefix: target.Path, Files: assembled.Files, DryRun: input.DryRun, Instructions: adapter.Instructions,
	})
}

func (u *InstallPackageUseCase) locate(ctx context.Context, input InstallPackageInput) (entities.Adapter, entities.AdapterTarget, error) {
	adapter, err := u.adapters.Load(ctx, input.Target)
	if err != nil {
		return entities.Adapter{}, entities.AdapterTarget{}, err
	}
	target, found := adapter.Target(input.Scope)
	if !found {
		return entities.Adapter{}, entities.AdapterTarget{}, domainerrors.New(domainerrors.InstallScopeUnsupported, adapter.Harness+" has no installation for the scope "+input.Scope)
	}
	return adapter, target, nil
}

// UninstallPackageInput names the harness and the directory of an installation.
type UninstallPackageInput struct {
	Target    string
	Directory string
}

// UninstallPackageUseCase removes what an installation wrote and restores what it replaced.
type UninstallPackageUseCase struct {
	adapters interfaces.AdapterRepository
	deployer *PackageDeployer
}

// NewUninstallPackageUseCase creates the use case.
func NewUninstallPackageUseCase(adapters interfaces.AdapterRepository, deployer *PackageDeployer) *UninstallPackageUseCase {
	return &UninstallPackageUseCase{adapters: adapters, deployer: deployer}
}

// Execute removes the installation of the harness from the directory.
func (u *UninstallPackageUseCase) Execute(ctx context.Context, input UninstallPackageInput) (entities.AdapterDeployment, error) {
	if err := requireDirectory(input.Directory); err != nil {
		return entities.AdapterDeployment{}, err
	}
	adapter, err := u.adapters.Load(ctx, input.Target)
	if err != nil {
		return entities.AdapterDeployment{}, err
	}
	return u.deployer.Remove(ctx, input.Directory, adapter.Harness)
}

func requireDirectory(directory string) error {
	if directory == "" {
		return domainerrors.New(domainerrors.InstallDirectoryRequired, "pass --dir with the directory to install into")
	}
	return nil
}
