package query_test

import (
	"context"
	"strings"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/query"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/validation"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// queryCase is what one registered query must answer over the fixture: how many items when
// the count is known, what the items hold and what they must not hold.
type queryCase struct {
	parameters map[string]string
	count      int
	holds      []string
	lacks      []string
}

const anyCount = -1

// registryCases has one case per query of semantic/queries.xml. The test fails when a
// query has no case, so a new query cannot be registered without proof that it answers.
var registryCases = map[string]queryCase{
	"tasks.pending":              {count: 2, holds: []string{`id="TASK-003"`, `id="TASK-004"`}},
	"tasks.workable":             {count: 2, holds: []string{`id="TASK-002"`, `id="TASK-005"`}},
	"tasks.unblocked":            {count: 1, holds: []string{`id="TASK-003"`}},
	"tasks.by-status":            {parameters: map[string]string{"status": "blocked"}, count: 1, holds: []string{`id="TASK-006"`}},
	"tasks.count-by-status":      {count: 5, holds: []string{"completed=1", "implementing=1", "pending=2", "ready=1", "blocked=1"}},
	"task.get":                   {parameters: map[string]string{"task": "TASK-002"}, count: 1, holds: []string{"Write the core schemas"}},
	"task.write-scope":           {parameters: map[string]string{"task": "TASK-002"}, count: 3, holds: []string{"schemas/xml/**", "schemas/catalog.xml", "glossary/**"}, lacks: []string{"go.mod"}},
	"task.dependencies":          {parameters: map[string]string{"task": "TASK-004"}, count: 2, holds: []string{`id="TASK-002"`, `id="TASK-003"`}},
	"task.acceptance-criteria":   {parameters: map[string]string{"task": "TASK-002"}, count: 2, holds: []string{`id="AC-201"`, `id="AC-202"`}, lacks: []string{"AC-301"}},
	"task.files":                 {parameters: map[string]string{"task": "TASK-003"}, count: 2, holds: []string{`path="schemas/xml/fixture-3.xsd"`, `change="modify"`}},
	"decisions.open-critical":    {count: 1, holds: []string{`id="DEC-900"`}},
	"decisions.open":             {count: 3, holds: []string{`id="DEC-009"`, `id="DEC-900"`, `id="DEC-901"`}},
	"decisions.for-task":         {parameters: map[string]string{"task": "TASK-002"}, count: 1, holds: []string{`id="DEC-900"`}},
	"decision.get":               {parameters: map[string]string{"id": "DEC-001"}, count: 1, holds: []string{"XML toolkit of the runtime"}},
	"master.objectives":          {count: anyCount, holds: []string{`id="OBJ-001"`}},
	"master.requirements":        {count: anyCount, holds: []string{`id="REQ-001"`, `id="NFR-001"`}, lacks: []string{"<objective "}},
	"master.acceptance-criteria": {count: anyCount, holds: []string{`id="AC-001"`}},
	"requirement.get":            {parameters: map[string]string{"id": "REQ-001"}, count: 1, holds: []string{`id="REQ-001"`}},
	"criterion.get":              {parameters: map[string]string{"id": "AC-001"}, count: 1, holds: []string{`id="AC-001"`}},
	"criterion.task":             {parameters: map[string]string{"id": "AC-201"}, count: 1, holds: []string{"The files of TASK-002 validate."}},
	"criteria.unproven":          {count: 3, holds: []string{`id="AC-202"`, `id="AC-301"`, `id="AC-302"`}, lacks: []string{`id="AC-201"`}},
	"verification.open":          {count: 1, holds: []string{`id="AC-202"`}},
	"traceability.unverified":    {count: 1, holds: []string{`requirement="REQ-002"`}},
	"evidence.failed":            {count: 1, holds: []string{`id="EV-002"`}},
	"policy.get":                 {parameters: map[string]string{"id": "quality.lint.enabled"}, count: 1, holds: []string{`<policy-definition id="quality.lint.enabled"`}},
	"policy.protocol":            {parameters: map[string]string{"id": "policy.recovery"}, count: 1, holds: []string{`<protocol-policy id="policy.recovery"`}},
	"policy.domain":              {parameters: map[string]string{"domain": "quality"}, count: anyCount, holds: []string{"quality.lint.enabled"}, lacks: []string{"git."}},
	"policy.rules":               {parameters: map[string]string{"id": "policy.recovery"}, count: anyCount, holds: []string{"<require ", "<prohibit "}, lacks: []string{"<parameter "}},
	"governance.effective":       {parameters: map[string]string{"id": "quality.lint.enabled"}, count: 1, holds: []string{`value="true"`, `origin="project"`}},
	"hooks.by-event":             {parameters: map[string]string{"event": "task.verify"}, count: anyCount, holds: []string{`event="task.verify"`}, lacks: []string{`event="tool.before"`}},
	"hooks.project":              {parameters: map[string]string{"event": "task.verify"}, count: 1, holds: []string{`id="project-lint"`}},
	"hook.get":                   {parameters: map[string]string{"id": "tool-guard"}, count: 1, holds: []string{`event="tool.before"`}},
	"event.get":                  {parameters: map[string]string{"id": "task.verify"}, count: 1, holds: []string{`<event id="task.verify"`}},
	"gates.by-phase":             {parameters: map[string]string{"workflow": "standard", "phase": "execution"}, count: anyCount, holds: []string{`<gate id="task.verification"`}, lacks: []string{"<workflow "}},
	"gate.get":                   {parameters: map[string]string{"id": "task.verification"}, count: 1, holds: []string{"<hooks-passed "}},
	"workflow.phases":            {parameters: map[string]string{"workflow": "standard"}, count: anyCount, holds: []string{`<phase id="execution"`, `<phase id="understanding"`}},
	"workflow.get":               {parameters: map[string]string{"id": "standard"}, count: 1, holds: []string{`<workflow id="standard"`}},
	"transitions.from":           {parameters: map[string]string{"entity": "task", "state": "implementing"}, count: anyCount, holds: []string{`id="start-verification"`}, lacks: []string{`id="make-ready"`}},
	"condition.get":              {parameters: map[string]string{"id": "bootstrap-required"}, count: 1, holds: []string{`<condition id="bootstrap-required"`}},
	"principle.get":              {parameters: map[string]string{"id": "discover-before-question"}, count: 1, holds: []string{"Never ask what can be discovered"}},
	"capability.get":             {parameters: map[string]string{"id": "quality.lint"}, count: 1, holds: []string{`<capability id="quality.lint"`}},
	"question.get":               {parameters: map[string]string{"id": "GOV-QA-001"}, count: 1, holds: []string{`policy="quality.lint.enabled"`}},
	"skill.entry":                {parameters: map[string]string{"id": "verification"}, count: 1, holds: []string{`path="skills/verification/SKILL.md"`}},
	"skill.summary":              {parameters: map[string]string{"skill": "verification"}, count: 2, holds: []string{"<identity>", "<purpose>"}, lacks: []string{"<rules>"}},
	"skill.rules":                {parameters: map[string]string{"skill": "verification"}, count: anyCount, holds: []string{`<require id="every-criterion"`, "<prohibit "}, lacks: []string{"<identity>", "<step "}},
	"skills.by-category":         {parameters: map[string]string{"category": "verification"}, count: anyCount, holds: []string{`<skill id="testing"`, `<skill id="verification"`}, lacks: []string{`category="git"`}},
	"skills.categories":          {count: anyCount, holds: []string{"verification=", "entry=1"}},
	"glossary.term":              {parameters: map[string]string{"term": "gate"}, count: 1, holds: []string{`<element name="gate"`, "<definition>"}},
	"index.kinds":                {count: anyCount, holds: []string{"skill=", "gates=", "schema="}},
	"index.by-kind":              {parameters: map[string]string{"kind": "gates"}, count: anyCount, holds: []string{`path="gates/task-verification.xml"`}, lacks: []string{`kind="skill"`}},
}

func TestEveryRegisteredQueryAnswersOverTheFixture(t *testing.T) {
	current := defaultFixture(t)
	registry, err := current.registry.Load(context.Background())
	if err != nil {
		t.Fatalf("the registry must load: %v", err)
	}
	if len(registry.Queries) < 14 {
		t.Fatalf("the registry must hold the queries of the context, got %d", len(registry.Queries))
	}
	for _, definition := range registry.Queries {
		expected, covered := registryCases[definition.ID]
		if !covered {
			t.Errorf("query %s has no case in registryCases", definition.ID)
			continue
		}
		t.Run(definition.ID, func(t *testing.T) {
			result, err := current.registered(definition.ID, expected.parameters)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(result.Items) == 0 {
				t.Fatalf("the query must return at least one item over the fixture")
			}
			if expected.count != anyCount && len(result.Items) != expected.count {
				t.Fatalf("expected %d items, got %d: %s", expected.count, len(result.Items), values(result))
			}
			if result.Truncated {
				t.Fatalf("the fixture must fit the limit of the query: %s", result.Truncation)
			}
			joined := values(result)
			for _, fragment := range expected.holds {
				if !strings.Contains(joined, fragment) {
					t.Errorf("the result must hold %s, got: %s", fragment, joined)
				}
			}
			for _, fragment := range expected.lacks {
				if strings.Contains(joined, fragment) {
					t.Errorf("the result must not hold %s, got: %s", fragment, joined)
				}
			}
			if result.Query != definition.ID || result.Collection != definition.Collection || result.Scope != definition.Scope {
				t.Errorf("the result must name its query, collection and scope, got %+v", result)
			}
			for _, item := range result.Items {
				if item.Path == "" || item.Kind == "" {
					t.Errorf("every item names its document and its kind, got %+v", item)
				}
			}
		})
	}
	for id := range registryCases {
		if _, registered := registry.Find(id); !registered {
			t.Errorf("case %s names a query that is not registered", id)
		}
	}
}

func TestRegistryHoldsTheQueriesAnAgentNeedsMost(t *testing.T) {
	current := defaultFixture(t)
	registry, err := current.registry.Load(context.Background())
	if err != nil {
		t.Fatalf("the registry must load: %v", err)
	}
	needed := []string{"tasks.pending", "tasks.workable", "decisions.open-critical", "policy.get", "hooks.by-event", "gates.by-phase", "skill.rules", "skill.summary", "glossary.term", "criteria.unproven", "tasks.count-by-status", "master.requirements", "task.write-scope", "task.acceptance-criteria", "skills.by-category", "workflow.phases"}
	for _, id := range needed {
		definition, found := registry.Find(id)
		if !found {
			t.Errorf("query %s is missing", id)
			continue
		}
		if definition.Collection == "" || definition.Scope == "" || definition.Limit < 1 || definition.Expression == "" || definition.Description == "" {
			t.Errorf("query %s must declare collection, scope, limit, expression and description: %+v", id, definition)
		}
		for _, parameter := range definition.Parameters {
			if parameter.Type == "" {
				t.Errorf("parameter %s of %s must declare its type", parameter.Name, id)
			}
		}
	}
}

func TestRegistryCheckerAcceptsTheRegistry(t *testing.T) {
	current := defaultFixture(t)
	collections, err := current.collections.Load(context.Background())
	if err != nil {
		t.Fatalf("collections must load: %v", err)
	}
	checker := query.NewRegistryChecker(current.registry, current.inspector, current.limits)
	issues, err := checker.Check(context.Background(), validation.PluginDocumentSet{}, collections)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, issue := range issues {
		t.Errorf("%s: %s", issue.Path, issue.Message)
	}
	if checker.Name() != "queries" {
		t.Errorf("unexpected check name %s", checker.Name())
	}
}

// staticRegistry is a registry held in memory.
type staticRegistry struct{ queries []entities.QueryDefinition }

func (s staticRegistry) Load(context.Context) (entities.QueryRegistry, error) {
	return entities.QueryRegistry{Queries: s.queries}, nil
}

func TestRegistryCheckerReportsDefects(t *testing.T) {
	current := defaultFixture(t)
	collections, err := current.collections.Load(context.Background())
	if err != nil {
		t.Fatalf("collections must load: %v", err)
	}
	valid := entities.QueryDefinition{ID: "ok", Collection: "demand.tasks", Scope: entities.ScopeDemand, Limit: 10, Description: "Valid.", Expression: "//task"}
	cases := map[string]struct {
		change func(entities.QueryDefinition) entities.QueryDefinition
		defect string
	}{
		"unknown collection": {func(q entities.QueryDefinition) entities.QueryDefinition { q.Collection = "nowhere"; return q }, "is not declared"},
		"wrong scope":        {func(q entities.QueryDefinition) entities.QueryDefinition { q.Scope = entities.ScopePlugin; return q }, "differs from the scope"},
		"no limit":           {func(q entities.QueryDefinition) entities.QueryDefinition { q.Limit = 0; return q }, "limit must be between"},
		"limit too high":     {func(q entities.QueryDefinition) entities.QueryDefinition { q.Limit = 100000; return q }, "limit must be between"},
		"no description":     {func(q entities.QueryDefinition) entities.QueryDefinition { q.Description = ""; return q }, "description is empty"},
		"unsafe function":    {func(q entities.QueryDefinition) entities.QueryDefinition { q.Expression = "doc('x')"; return q }, "function doc"},
		"unbound variable": {func(q entities.QueryDefinition) entities.QueryDefinition {
			q.Expression = "//task[@id = $task]"
			return q
		}, "$task"},
		"syntax error": {func(q entities.QueryDefinition) entities.QueryDefinition { q.Expression = "//task["; return q }, "xpath3"},
		"duplicate variable": {func(q entities.QueryDefinition) entities.QueryDefinition {
			q.Parameters = []entities.QueryParameter{{Name: "a", Type: entities.QueryParameterString}}
			q.Bindings = []entities.QueryBinding{{Variable: "a", Collection: "demand.master"}}
			return q
		}, "declared twice"},
		"broken pattern": {func(q entities.QueryDefinition) entities.QueryDefinition {
			q.Parameters = []entities.QueryParameter{{Name: "a", Type: entities.QueryParameterString, Pattern: "("}}
			return q
		}, "does not compile"},
		"invalid default": {func(q entities.QueryDefinition) entities.QueryDefinition {
			q.Parameters = []entities.QueryParameter{{Name: "a", Type: entities.QueryParameterInteger, HasDefault: true, Default: "many"}}
			return q
		}, "default of parameter a"},
		"reference without parameter": {func(q entities.QueryDefinition) entities.QueryDefinition {
			q.Tags = []string{policies.IndexReferenceTag}
			return q
		}, "needs one required parameter"},
	}
	for name, current2 := range cases {
		t.Run(name, func(t *testing.T) {
			checker := query.NewRegistryChecker(staticRegistry{queries: []entities.QueryDefinition{current2.change(valid)}}, current.inspector, current.limits)
			issues, err := checker.Check(context.Background(), validation.PluginDocumentSet{}, collections)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			found := false
			for _, issue := range issues {
				found = found || (strings.Contains(issue.Message, current2.defect) && issue.Severity == entities.IssueBlocking)
			}
			if !found {
				t.Fatalf("expected a blocking issue about %q, got %+v", current2.defect, issues)
			}
		})
	}
	clean := query.NewRegistryChecker(staticRegistry{queries: []entities.QueryDefinition{valid}}, current.inspector, current.limits)
	if issues, _ := clean.Check(context.Background(), validation.PluginDocumentSet{}, collections); len(issues) != 0 {
		t.Fatalf("a valid query must raise no issue, got %+v", issues)
	}
}

func values(result entities.QueryResult) string {
	parts := make([]string, 0, len(result.Items))
	for _, item := range result.Items {
		parts = append(parts, item.Value)
	}
	return strings.Join(parts, "\n")
}
