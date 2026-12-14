package adapter

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// UpdatePackagesInput names the directory whose installations are written again.
type UpdatePackagesInput struct {
	Directory string
	DryRun    bool
}

// UpdatePackagesUseCase writes again, with the sources of this binary, every package installed in
// a directory, each one in the scope it was installed with. The binary itself is replaced by the
// installer, which checks the download; this use case never reaches the network.
type UpdatePackagesUseCase struct {
	adapters interfaces.AdapterRepository
	deployer *PackageDeployer
	install  *InstallPackageUseCase
}

// NewUpdatePackagesUseCase creates the use case.
func NewUpdatePackagesUseCase(adapters interfaces.AdapterRepository, deployer *PackageDeployer, install *InstallPackageUseCase) *UpdatePackagesUseCase {
	return &UpdatePackagesUseCase{adapters: adapters, deployer: deployer, install: install}
}

// Execute finds the installations of the directory and installs each one again.
func (u *UpdatePackagesUseCase) Execute(ctx context.Context, input UpdatePackagesInput) ([]entities.AdapterDeployment, error) {
	if err := requireDirectory(input.Directory); err != nil {
		return nil, err
	}
	installed, err := u.findInstalled(ctx, input.Directory)
	if err != nil {
		return nil, err
	}
	return u.reinstall(ctx, input, installed)
}

func (u *UpdatePackagesUseCase) findInstalled(ctx context.Context, directory string) ([]entities.AdapterManifest, error) {
	adapters, err := u.adapters.List(ctx)
	if err != nil {
		return nil, err
	}
	installed := []entities.AdapterManifest{}
	for _, adapter := range adapters {
		manifest, found, err := u.deployer.Installed(ctx, directory, adapter.Harness)
		if err != nil {
			return nil, err
		}
		if found {
			installed = append(installed, manifest)
		}
	}
	return installed, nil
}

func (u *UpdatePackagesUseCase) reinstall(ctx context.Context, input UpdatePackagesInput, installed []entities.AdapterManifest) ([]entities.AdapterDeployment, error) {
	deployments := make([]entities.AdapterDeployment, 0, len(installed))
	for _, manifest := range installed {
		deployment, err := u.install.Execute(ctx, InstallPackageInput{Target: manifest.Harness, Scope: manifest.Scope, Directory: input.Directory, DryRun: input.DryRun})
		if err != nil {
			return deployments, err
		}
		deployments = append(deployments, deployment)
	}
	return deployments, nil
}
