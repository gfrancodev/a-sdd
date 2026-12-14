package query_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/query"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/queryengine"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/resources"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/xmlengine"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/xmlstore"
)

const (
	fixtureDemand  = "DEMAND-001"
	fixtureProject = "testdata/project"
	stateDirectory = ".sdd"
)

// activeDemand is the demand the project has selected, empty when it has none.
type activeDemand string

func (a activeDemand) Active(_ context.Context, named string) (string, error) {
	if named != "" {
		return named, nil
	}
	if a == "" {
		return "", domainerrors.New(domainerrors.DemandNotSelected, "no demand is active")
	}
	return string(a), nil
}

// fixture wires the query engine over the embedded plugin and a project directory.
type fixture struct {
	collections interfaces.CollectionRepository
	registry    *queryengine.RegistryRepository
	inspector   *queryengine.HeliumExpressionInspector
	engine      *query.Engine
	limits      policies.QueryLimits
}

func newFixture(t *testing.T, project string, limits policies.QueryLimits, active activeDemand) fixture {
	t.Helper()
	t.Setenv("ASDD_HOME", t.TempDir())
	plugin := resources.NewEmbeddedStore()
	engine := xmlengine.NewHeliumEngine(plugin.FileSystem())
	semantic := xmlstore.NewSemanticRepository(plugin)
	collections := xmlstore.CollectionRepository{SemanticRepository: semantic}
	catalog := xmlstore.SchemaCatalogRepository{SemanticRepository: semantic}
	state := resources.NewDirectoryWorkspace(filepath.Join(project, stateDirectory))
	machine := resources.NewDirectoryWorkspace(t.TempDir())
	resolver := xmlstore.NewCollectionResolver(collections, catalog, engine, resources.NewYAMLFrontmatterReader(), plugin, state, machine)
	inspector := queryengine.NewHeliumExpressionInspector()
	return fixture{
		collections: collections,
		registry:    queryengine.NewRegistryRepository(plugin),
		inspector:   inspector,
		engine:      query.NewEngine(collections, resolver, engine, inspector, active, limits),
		limits:      limits,
	}
}

func defaultFixture(t *testing.T) fixture {
	t.Helper()
	return newFixture(t, fixtureProject, policies.DefaultQueryLimits(), "")
}

func (f fixture) expression(collection string, expression string, parameters map[string]string, limit int) (entities.QueryResult, error) {
	return query.NewRunExpressionUseCase(f.engine, f.limits).Execute(context.Background(), query.RunExpressionInput{Collection: collection, Expression: expression, Parameters: parameters, Demand: fixtureDemand, Limit: limit})
}

func (f fixture) registered(id string, parameters map[string]string) (entities.QueryResult, error) {
	return query.NewRunQueryUseCase(f.registry, f.engine, f.limits).Execute(context.Background(), query.RunQueryInput{ID: id, Parameters: parameters, Demand: fixtureDemand})
}
