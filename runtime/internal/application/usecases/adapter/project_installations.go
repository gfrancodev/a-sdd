package adapter

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// ProjectInstallations tells whether a package of A-SDD was installed for one project, as
// opposed to a package installed for the user, which every project sees.
type ProjectInstallations struct {
	adapters interfaces.AdapterRepository
	deployer *PackageDeployer
}

// NewProjectInstallations creates the reader of the installations of a project.
func NewProjectInstallations(adapters interfaces.AdapterRepository, deployer *PackageDeployer) ProjectInstallations {
	return ProjectInstallations{adapters: adapters, deployer: deployer}
}

// Present reports whether the directory holds the manifest of a package of any harness
// installed with the project scope. A manifest that cannot be read counts as absent.
func (p ProjectInstallations) Present(ctx context.Context, directory string) bool {
	if directory == "" {
		return false
	}
	adapters, err := p.adapters.List(ctx)
	if err != nil {
		return false
	}
	for _, adapter := range adapters {
		if p.installed(ctx, directory, adapter.Harness) {
			return true
		}
	}
	return false
}

func (p ProjectInstallations) installed(ctx context.Context, directory string, harness string) bool {
	manifest, found, err := p.deployer.manifest(ctx, directory, harness)
	return err == nil && found && manifest.Scope == entities.AdapterScopeProject
}
