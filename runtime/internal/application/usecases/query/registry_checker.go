package query

import (
	"context"
	"regexp"
	"strconv"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/validation"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	registryCheckName = "queries"
	registryPath      = "semantic/queries.xml"
)

// RegistryChecker is the self validation of the query registry: every registered query must
// name a declared collection with its scope, stay inside the query policy, pass the
// expression guard and bind every variable it reads.
type RegistryChecker struct {
	registry  interfaces.QueryRegistryRepository
	inspector interfaces.QueryExpressionInspector
	limits    policies.QueryLimits
}

// NewRegistryChecker creates the checker.
func NewRegistryChecker(registry interfaces.QueryRegistryRepository, inspector interfaces.QueryExpressionInspector, limits policies.QueryLimits) *RegistryChecker {
	return &RegistryChecker{registry: registry, inspector: inspector, limits: limits}
}

// Name identifies the check in reports.
func (*RegistryChecker) Name() string { return registryCheckName }

// Check inspects every registered query and returns one blocking issue per defect.
func (c *RegistryChecker) Check(ctx context.Context, _ validation.PluginDocumentSet, collections entities.CollectionSet) ([]entities.ValidationIssue, error) {
	registry, err := c.registry.Load(ctx)
	if err != nil {
		return nil, err
	}
	issues := []entities.ValidationIssue{}
	for _, definition := range registry.Queries {
		for _, defect := range c.defects(ctx, definition, collections) {
			issues = append(issues, entities.NewBlockingIssue(registryCheckName, registryPath, 0, "query "+definition.ID+": "+defect))
		}
	}
	return issues, nil
}

// defects returns what is wrong with one registered query.
func (c *RegistryChecker) defects(ctx context.Context, definition entities.QueryDefinition, collections entities.CollectionSet) []string {
	defects := []string{}
	collection, declared := collections.Find(definition.Collection)
	if !declared {
		defects = append(defects, "collection "+definition.Collection+" is not declared")
	}
	if declared && definition.Scope != collection.Scope {
		defects = append(defects, "scope "+string(definition.Scope)+" differs from the scope "+string(collection.Scope)+" of collection "+collection.ID)
	}
	if definition.Limit < 1 || definition.Limit > c.limits.MaximumItems {
		defects = append(defects, "limit must be between 1 and "+strconv.Itoa(c.limits.MaximumItems))
	}
	if definition.Description == "" {
		defects = append(defects, "description is empty")
	}
	defects = append(defects, c.parameterDefects(definition)...)
	return append(defects, c.expressionDefects(ctx, definition)...)
}

func (c *RegistryChecker) parameterDefects(definition entities.QueryDefinition) []string {
	defects := []string{}
	names := map[string]bool{}
	for _, name := range definition.Variables() {
		if names[name] {
			defects = append(defects, "variable "+name+" is declared twice")
		}
		names[name] = true
	}
	binder := policies.QueryParameterBinder{}
	for _, parameter := range definition.Parameters {
		if _, err := regexp.Compile(parameter.Pattern); err != nil {
			defects = append(defects, "pattern of parameter "+parameter.Name+" does not compile")
			continue
		}
		if !parameter.HasDefault {
			continue
		}
		if _, err := binder.Bind([]entities.QueryParameter{parameter}, map[string]string{}, c.limits); err != nil {
			defects = append(defects, "default of parameter "+parameter.Name+" is not valid: "+domainerrors.From(err).Detail())
		}
	}
	if _, required := (policies.IndexReferences{}).Parameter(definition); definition.HasTag(policies.IndexReferenceTag) && !required {
		defects = append(defects, "a reference query needs one required parameter")
	}
	return defects
}

func (c *RegistryChecker) expressionDefects(ctx context.Context, definition entities.QueryDefinition) []string {
	guard := policies.QueryExpressionGuard{}
	if err := guard.Size(definition.Expression, c.limits); err != nil {
		return []string{domainerrors.From(err).Detail()}
	}
	profile, err := c.inspector.Inspect(ctx, definition.Expression)
	if err != nil {
		return []string{domainerrors.From(err).Detail()}
	}
	defects := []string{}
	for _, failure := range []error{guard.Functions(profile), guard.Variables(profile, definition.Variables())} {
		if failure != nil {
			defects = append(defects, domainerrors.From(failure).Detail())
		}
	}
	return defects
}
