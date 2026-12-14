package composition

import (
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/knowledge"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/query"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/validation"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/index"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/queryengine"
)

// QueryUseCases are the use cases of the query context.
type QueryUseCases struct {
	List          *query.ListQueriesUseCase
	Run           *query.RunQueryUseCase
	RunExpression *query.RunExpressionUseCase
}

// KnowledgeUseCases are the use cases that read skills, resources and the index.
type KnowledgeUseCases struct {
	ListSkills   *knowledge.ListSkillsUseCase
	ShowSkill    *knowledge.ShowSkillUseCase
	ShowResource *knowledge.ShowResourceUseCase
	BuildIndex   *knowledge.BuildIndexUseCase
	WriteIndex   *knowledge.WriteIndexUseCase
	CheckIndex   *knowledge.CheckIndexUseCase
	SearchIndex  *knowledge.SearchIndexUseCase
}

// queryParts are the adapters and collaborators the query and knowledge use cases share.
type queryParts struct {
	limits    policies.QueryLimits
	registry  *queryengine.RegistryRepository
	inspector *queryengine.HeliumExpressionInspector
	engine    *query.Engine
	skills    *index.SkillRegistryRepository
	documents *knowledge.PluginDocuments
	generator *knowledge.IndexGenerator
	project   *knowledge.ProjectCatalog
	index     *index.DocumentRepository
}

func (c *Container) queryParts() queryParts {
	parts := queryParts{
		limits:    policies.DefaultQueryLimits(),
		registry:  queryengine.NewRegistryRepository(c.Resources),
		inspector: queryengine.NewHeliumExpressionInspector(),
		skills:    index.NewSkillRegistryRepository(c.Resources),
		documents: knowledge.NewPluginDocuments(c.Resources, c.Engine, c.Frontmatter, c.Collections),
		project:   knowledge.NewProjectCatalog(c.Collections, c.Kernel.Resolver, c.Project, c.Engine),
		index:     index.NewDocumentRepository(c.Resources),
	}
	parts.engine = query.NewEngine(c.Collections, c.Kernel.Resolver, c.Engine, parts.inspector, c.Kernel.Flow, parts.limits)
	parts.generator = knowledge.NewIndexGenerator(parts.documents, c.Engine, parts.skills)
	return parts
}

// Query builds the use cases of the query context.
func (c *Container) Query() QueryUseCases {
	parts := c.queryParts()
	return QueryUseCases{
		List:          query.NewListQueriesUseCase(parts.registry),
		Run:           query.NewRunQueryUseCase(parts.registry, parts.engine, parts.limits),
		RunExpression: query.NewRunExpressionUseCase(parts.engine, parts.limits),
	}
}

// Knowledge builds the use cases that read skills, resources and the index.
func (c *Container) Knowledge() KnowledgeUseCases {
	parts := c.queryParts()
	origin := c.Resources.Origin()
	return KnowledgeUseCases{
		ListSkills:   knowledge.NewListSkillsUseCase(parts.skills),
		ShowSkill:    knowledge.NewShowSkillUseCase(parts.skills, parts.documents, c.Engine, parts.limits),
		ShowResource: knowledge.NewShowResourceUseCase(parts.registry, c.Collections, c.Kernel.Resolver, parts.index, parts.generator, parts.documents, c.Engine, parts.engine, parts.limits),
		BuildIndex:   knowledge.NewBuildIndexUseCase(parts.generator, parts.project, parts.index, origin),
		WriteIndex:   knowledge.NewWriteIndexUseCase(parts.generator, parts.index, index.NewDirectoryWriter(c.PluginRoot), origin),
		CheckIndex:   knowledge.NewCheckIndexUseCase(parts.generator, parts.index, c.Kernel.Resolver),
		SearchIndex:  knowledge.NewSearchIndexUseCase(parts.generator, parts.project),
	}
}

// QueryCheckers returns the self validations of the query registry and of the index file,
// ready to be added to the checkers of the plugin validation.
func (c *Container) QueryCheckers() []validation.PluginChecker {
	parts := c.queryParts()
	return []validation.PluginChecker{
		query.NewRegistryChecker(parts.registry, parts.inspector, parts.limits),
		knowledge.NewIndexDriftChecker(knowledge.NewCheckIndexUseCase(parts.generator, parts.index, c.Kernel.Resolver)),
	}
}
