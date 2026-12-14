package policies

import (
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

func TestIndexLayoutIdentifier(t *testing.T) {
	cases := map[string]string{
		"skills/verification/SKILL.md":         "skill.verification",
		"skills/a-sdd/summary.xml":             "a-sdd.summary",
		"agents/orchestrator/AGENT.md":         "agent.orchestrator",
		"agents/orchestrator/behavior.xml":     "orchestrator.behavior",
		"protocol/constitution.xml":            "protocol.constitution",
		"protocol/workflow.xml":                "protocol.workflow",
		"protocol/workflows/standard.xml":      "workflow.standard",
		"protocol/state-machines/task.xml":     "state-machine.task",
		"protocol/contracts/task-contract.xml": "contract.task-contract",
		"policies/secret-protection.xml":       "policy.secret-protection",
		"registries/skills.xml":                "registry.skills",
		"glossary/core.xml":                    "glossary.core",
		"governance/defaults/quality.xml":      "governance.defaults.quality",
		"schemas/xml/query.xsd":                "schema.query",
		"semantic/queries.xml":                 "semantic.queries",
		"hooks/registry.xml":                   "hooks.registry",
	}
	for path, expected := range cases {
		if got := (IndexLayout{}).Identifier(path); got != expected {
			t.Errorf("Identifier(%s) = %s, expected %s", path, got, expected)
		}
	}
}

func TestIndexLayoutIndexedAndLoading(t *testing.T) {
	layout := IndexLayout{}
	plugin := PluginLayout{}
	indexed := map[string]bool{
		"skills/verification/SKILL.md":                 true,
		"schemas/xml/query.xsd":                        true,
		"gates/task-verification.xml":                  true,
		"index.xml":                                    false,
		"templates/specifications/master.xml.jinja":    false,
		"schemas/schematron/specification.sch":         false,
		"discovery/fingerprints/project-structure.txt": false,
	}
	for path, expected := range indexed {
		if layout.Indexed(path, plugin.Format(path)) != expected {
			t.Errorf("Indexed(%s) should be %v", path, expected)
		}
	}
	if layout.Loading("protocol/constitution.xml", entities.KnowledgeSkill{}) != entities.IndexLoadingMandatory {
		t.Errorf("the constitution is read at activation")
	}
	if layout.Loading("skills/a-sdd/SKILL.md", entities.KnowledgeSkill{Visibility: "public"}) != entities.IndexLoadingMandatory {
		t.Errorf("the public skill is read at activation")
	}
	if layout.Loading("skills/verification/SKILL.md", entities.KnowledgeSkill{Visibility: "library"}) != entities.IndexLoadingOnDemand {
		t.Errorf("a library skill is read on demand")
	}
}

func TestIndexReferences(t *testing.T) {
	references := IndexReferences{}
	typed := references.Parse(" gate:task.verification ")
	if !typed.Typed() || typed.Type != "gate" || typed.ID != "task.verification" || typed.Text != "gate:task.verification" {
		t.Fatalf("unexpected typed reference %+v", typed)
	}
	for _, text := range []string{"protocol.constitution", "protocol/workflows/standard.xml", "skills"} {
		if reference := references.Parse(text); reference.Typed() || reference.ID != text {
			t.Errorf("%s is not a typed reference, got %+v", text, reference)
		}
	}
	registry := entities.QueryRegistry{Queries: []entities.QueryDefinition{
		{ID: "policy.get", Tags: []string{"governance", IndexReferenceTag}, Parameters: []entities.QueryParameter{{Name: "id", Required: true}}},
		{ID: "policy.domain", Tags: []string{"governance"}},
		{ID: "policy.protocol", Tags: []string{IndexReferenceTag}, Parameters: []entities.QueryParameter{{Name: "id", Required: true}}},
		{ID: "glossary.term", Tags: []string{IndexReferenceTag}, Parameters: []entities.QueryParameter{{Name: "limit"}, {Name: "term", Required: true}}},
	}}
	queries := references.Queries(registry, "policy")
	if len(queries) != 2 || queries[0].ID != "policy.get" || queries[1].ID != "policy.protocol" {
		t.Fatalf("policy references resolve through two queries in registry order, got %+v", queries)
	}
	types := references.Types(registry)
	if len(types) != 2 || types[0] != "policy" || types[1] != "glossary" {
		t.Fatalf("expected the types policy and glossary, got %v", types)
	}
	if parameter, found := references.Parameter(registry.Queries[3]); !found || parameter != "term" {
		t.Fatalf("the identifier goes to the first required parameter, got %q %v", parameter, found)
	}
	if _, found := references.Parameter(registry.Queries[1]); found {
		t.Fatalf("a query without a required parameter cannot resolve a reference")
	}
}
