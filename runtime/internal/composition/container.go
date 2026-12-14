// Package composition wires infrastructure into use cases. It is the only place
// that knows concrete implementations.
package composition

import (
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/status"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/validation"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/resources"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/xmlengine"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/xmlstore"
)

// Options are the locations chosen on the command line.
type Options struct {
	PluginRoot  string
	ProjectRoot string
}

// Container holds the wired dependencies of one process.
type Container struct {
	PluginRoot  string
	ProjectRoot string
	HomeRoot    string

	Resources   interfaces.ResourceStore
	Engine      interfaces.XMLEngine
	Frontmatter interfaces.FrontmatterReader
	Project     interfaces.WorkspaceStore
	Machine     interfaces.WorkspaceStore

	SchemaCatalog  interfaces.SchemaCatalogRepository
	Collections    interfaces.CollectionRepository
	ReferenceRules interfaces.ReferenceRuleRepository

	ValidatePlugin   *validation.ValidatePluginUseCase
	ValidateDocument *validation.ValidateDocumentUseCase

	Kernel     *Kernel
	Demand     DemandUseCases
	Task       TaskUseCases
	Control    ControlUseCases
	Governance GovernanceUseCases
	Orient     *status.OrientUseCase
}

// NewContainer builds the dependency graph.
func NewContainer(options Options) *Container {
	locations := resources.Locations{}
	container := &Container{
		PluginRoot:  locations.PluginRoot(options.PluginRoot),
		ProjectRoot: locations.ProjectRoot(options.ProjectRoot),
		HomeRoot:    locations.Home(),
	}
	container.wireInfrastructure(locations)
	container.wireValidation()
	container.wireKernel(locations)
	return container
}

func (c *Container) wireInfrastructure(locations resources.Locations) {
	c.Resources = pluginResources(c.PluginRoot)
	c.Engine = xmlengine.NewHeliumEngine(c.Resources.FileSystem())
	c.Frontmatter = resources.NewYAMLFrontmatterReader()
	c.Project = resources.NewDirectoryWorkspace(locations.ProjectState(c.ProjectRoot))
	c.Machine = resources.NewDirectoryWorkspace(c.HomeRoot)
	semantic := xmlstore.NewSemanticRepository(c.Resources)
	c.SchemaCatalog = xmlstore.SchemaCatalogRepository{SemanticRepository: semantic}
	c.Collections = xmlstore.CollectionRepository{SemanticRepository: semantic}
	c.ReferenceRules = xmlstore.ReferenceRuleRepository{SemanticRepository: semantic}
}

func (c *Container) wireValidation() {
	checkers := []validation.PluginChecker{
		validation.NewSchemaChecker(c.Engine, c.SchemaCatalog),
		validation.NewAssertionChecker(c.Engine),
		validation.NewExpressionChecker(c.Engine),
		validation.NewReferenceChecker(c.Engine, c.ReferenceRules),
		validation.NewBehaviorFlowChecker(c.Engine),
		validation.NewStateMachineChecker(c.Engine),
		validation.NewSkillChecker(c.Engine),
		validation.NewGlossaryChecker(c.Engine),
		validation.NewTypographyChecker(c.Resources),
	}
	c.ValidatePlugin = validation.NewValidatePluginUseCase(c.Resources, c.Engine, c.Frontmatter, c.Collections, checkers)
	c.ValidateDocument = validation.NewValidateDocumentUseCase(resources.NewOperatingSystemFileReader(), c.Resources, c.Engine, c.Frontmatter, c.SchemaCatalog)
}

func pluginResources(pluginRoot string) interfaces.ResourceStore {
	if pluginRoot == "" {
		return resources.NewEmbeddedStore()
	}
	return resources.NewDirectoryStore(pluginRoot)
}
