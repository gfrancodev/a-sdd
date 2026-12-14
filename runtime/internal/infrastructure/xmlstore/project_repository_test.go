package xmlstore_test

import (
	"context"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/factories"
	"github.com/gfrancodev/a-sdd/runtime/internal/testsupport"
)

// validateDocuments checks every XML document under .sdd against the schema of its root
// element and its assertions, through the same command an agent would use.
func validateDocuments(t *testing.T, project *testsupport.Project) int {
	t.Helper()
	validated := 0
	err := filepath.WalkDir(project.Path(".sdd"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".xml") {
			return err
		}
		result := project.Run("spec", "validate", path)
		if result.ExitCode != 0 || !strings.Contains(result.Stdout, "0 blocking issues") {
			t.Errorf("%s does not validate (exit code %d):\n%s%s\ncontent:\n%s", path, result.ExitCode, result.Stdout, result.Stderr, project.Read(strings.TrimPrefix(path, project.Root+"/")))
		}
		validated++
		return nil
	})
	if err != nil {
		t.Fatalf("walk the runtime directory: %v", err)
	}
	return validated
}

func hostileText() string {
	return "a < b && c > d \"quoted\" 'single' ]]> café 日本"
}

func TestDemandRoundTrip(t *testing.T) {
	ctx := context.Background()
	project := testsupport.NewProject(t, testsupport.Options{})
	documents := project.Container().Kernel.Documents

	criteria := []entities.Criterion{{Text: hostileText()}, {Text: "tests pass", Capability: "test.unit"}}
	demand := factories.DemandFactory{}.Create("DEMAND-001", hostileText(), "request "+hostileText(), "objective "+hostileText(), criteria, "ready-for-review", "2026-12-14T00:00:00Z")
	demand.Classification = entities.Classification{Type: "feature-development", Complexity: "M", Risk: "medium", Workflow: "standard", Fields: map[string]string{"affected-areas": "3"}, Rationale: hostileText()}
	if err := documents.SaveDemand(ctx, demand); err != nil {
		t.Fatalf("save the demand: %v", err)
	}
	loaded, err := documents.Demand(ctx, "DEMAND-001")
	if err != nil {
		t.Fatalf("read the demand back: %v", err)
	}
	if loaded.Title != demand.Title || loaded.Request != demand.Request || loaded.Objective != demand.Objective {
		t.Errorf("the texts must round trip:\n got %q %q %q\nwant %q %q %q", loaded.Title, loaded.Request, loaded.Objective, demand.Title, demand.Request, demand.Objective)
	}
	if loaded.State != demand.State || loaded.Delivery != demand.Delivery || loaded.DeliveryTarget != demand.DeliveryTarget || loaded.CreatedAt != demand.CreatedAt {
		t.Errorf("state, delivery, target and instants must round trip, got %+v", loaded)
	}
	if fmt.Sprintf("%+v", loaded.Criteria) != fmt.Sprintf("%+v", demand.Criteria) {
		t.Errorf("the criteria must round trip:\n got %q\nwant %q", loaded.Criteria, demand.Criteria)
	}
	classification := loaded.Classification
	if classification.Type != "feature-development" || classification.Complexity != "M" || classification.Risk != "medium" || classification.Workflow != "standard" || classification.Rationale != hostileText() || classification.Fields["affected-areas"] != "3" {
		t.Errorf("the classification must round trip, got %+v", classification)
	}
	identifiers, err := documents.Demands(ctx)
	if err != nil || len(identifiers) != 1 || identifiers[0] != "DEMAND-001" {
		t.Errorf("the demand is listed, got %v (%v)", identifiers, err)
	}
	if validateDocuments(t, project) < 3 {
		t.Error("the demand document was expected among the validated documents")
	}
}

func TestTaskGraphRoundTrip(t *testing.T) {
	ctx := context.Background()
	project := testsupport.NewProject(t, testsupport.Options{})
	documents := project.Container().Kernel.Documents
	demand := factories.DemandFactory{}.Create("DEMAND-001", "T", "", "O", []entities.Criterion{{Text: "C"}}, "ready-for-review", "2026-12-14T00:00:00Z")
	if err := documents.SaveDemand(ctx, demand); err != nil {
		t.Fatalf("save the demand: %v", err)
	}
	graph := entities.TaskGraph{Demand: "DEMAND-001", Tasks: []entities.Task{
		{ID: "TASK-001", Title: "First " + hostileText(), Objective: "First objective", Status: "pending", Priority: "high", Required: true, WriteScope: []string{"src/a/**", "docs/with space.md"}, Deliverables: []string{"one", "two"}},
		{ID: "TASK-002", Title: "Second", Objective: "Second objective", Status: "pending", Priority: "medium", Required: true, Dependencies: []string{"TASK-001"}, Deliverables: []string{"three"}},
		{ID: "TASK-003", Title: "Third", Objective: "Third objective", Status: "pending", Priority: "low", Required: false, Dependencies: []string{"TASK-001", "TASK-002"}, Deliverables: []string{"four"}},
	}}
	if err := documents.SaveTaskGraph(ctx, graph); err != nil {
		t.Fatalf("save the task graph: %v", err)
	}
	loaded, found, err := documents.TaskGraph(ctx, "DEMAND-001")
	if err != nil || !found || len(loaded.Tasks) != 3 {
		t.Fatalf("read the graph back: found=%v err=%v tasks=%d", found, err, len(loaded.Tasks))
	}
	for index, expected := range graph.Tasks {
		got := loaded.Tasks[index]
		if got.ID != expected.ID || got.Title != expected.Title || got.Objective != expected.Objective || got.Status != expected.Status || got.Priority != expected.Priority {
			t.Errorf("%s: identity, texts, status and priority must round trip, got %+v", expected.ID, got)
		}
		if fmt.Sprint(got.WriteScope) != fmt.Sprint(expected.WriteScope) || fmt.Sprint(got.Deliverables) != fmt.Sprint(expected.Deliverables) {
			t.Errorf("%s: write scope and deliverables must round trip, got %v and %v", expected.ID, got.WriteScope, got.Deliverables)
		}
		if fmt.Sprint(got.Dependencies) != fmt.Sprint(expected.Dependencies) {
			t.Errorf("%s: dependencies must round trip, got %v, expected %v", expected.ID, got.Dependencies, expected.Dependencies)
		}
		if got.Required != expected.Required {
			t.Errorf("%s: required must round trip, got %v, expected %v", expected.ID, got.Required, expected.Required)
		}
	}
	validateDocuments(t, project)

	if _, found, err := documents.TaskGraph(ctx, "DEMAND-404"); err != nil || found {
		t.Errorf("a demand without graph has none: found=%v err=%v", found, err)
	}
}

// Changing the status of one task rewrites tasks.xml. Nothing else of a graph written by
// hand, as the planner writes it, may be lost on the way.
func TestTaskStatusProjectionKeepsTheGraph(t *testing.T) {
	ctx := context.Background()
	project := testsupport.NewProject(t, testsupport.Options{})
	project.Must("demand", "create", "--title", "T", "--objective", "O", "--criterion", "C")
	project.Write(".sdd/demands/DEMAND-001/tasks.xml", `<?xml version="1.0" encoding="UTF-8"?>
<task-graph demand="DEMAND-001" version="1.0">
  <milestone id="MILESTONE-001" title="First cut">
    <task id="TASK-001" status="pending" priority="high">
      <title>First</title><objective>First objective</objective>
      <requirements><requirement-ref id="REQ-001"/></requirements>
      <write-scope><path>src/a/**</path></write-scope>
      <deliverables><deliverable>a</deliverable></deliverables>
    </task>
  </milestone>
  <task id="TASK-002" status="pending" priority="medium" required="false">
    <title>Second</title><objective>Second objective</objective>
    <dependencies><task-ref id="TASK-001"/></dependencies>
    <deliverables><deliverable>b</deliverable></deliverables>
  </task>
</task-graph>
`)
	documents := project.Container().Kernel.Documents
	if err := documents.ProjectTaskStatus(ctx, "DEMAND-001", "TASK-001", "ready"); err != nil {
		t.Fatalf("project the status: %v", err)
	}
	loaded, found, err := documents.TaskGraph(ctx, "DEMAND-001")
	if err != nil || !found || len(loaded.Tasks) != 2 {
		t.Fatalf("read the graph back: found=%v err=%v tasks=%d", found, err, len(loaded.Tasks))
	}
	first, second := loaded.Tasks[0], loaded.Tasks[1]
	if first.Status != "ready" || second.Status != "pending" {
		t.Errorf("only the projected task changes status, got %s and %s", first.Status, second.Status)
	}
	if first.Milestone != "MILESTONE-001" || fmt.Sprint(first.Requirements) != "[REQ-001]" || fmt.Sprint(first.WriteScope) != "[src/a/**]" {
		t.Errorf("milestone, requirements and write scope survive the projection, got %+v", first)
	}
	if fmt.Sprint(second.Dependencies) != "[TASK-001]" || second.Required {
		t.Errorf("dependencies and the optional mark survive the projection, got %+v", second)
	}
	if !first.Required {
		t.Errorf("a task without the attribute is required, got %+v", first)
	}
	validateDocuments(t, project)
}

func TestGovernanceLayerRoundTrip(t *testing.T) {
	ctx := context.Background()
	project := testsupport.NewProject(t, testsupport.Options{})
	documents := project.Container().Kernel.Documents
	layer := entities.GovernanceLayerDocument{Layer: entities.LayerRepository, Assignments: []entities.PolicyAssignment{
		{ID: "quality.missing-tool", Value: "block", Status: entities.StatusConfirmed, Origin: "owner", Decision: "DEC-001"},
		{ID: "quality.max-rework-attempts", Value: "5", Locked: true, Status: entities.StatusConfirmed, Origin: "owner"},
	}}
	if err := documents.SaveGovernanceLayer(ctx, layer, ""); err != nil {
		t.Fatalf("save the layer: %v", err)
	}
	loaded, found, err := documents.GovernanceLayer(ctx, entities.LayerRepository, "")
	if err != nil || !found || len(loaded.Assignments) != 2 {
		t.Fatalf("read the layer back: found=%v err=%v %+v", found, err, loaded)
	}
	byPolicy := map[string]entities.PolicyAssignment{}
	for _, assignment := range loaded.Assignments {
		byPolicy[assignment.ID] = assignment
	}
	tool, limit := byPolicy["quality.missing-tool"], byPolicy["quality.max-rework-attempts"]
	if tool.Value != "block" || tool.Status != entities.StatusConfirmed || tool.Origin != "owner" || tool.Decision != "DEC-001" || tool.Locked {
		t.Errorf("value, status, origin and decision must round trip, got %+v", tool)
	}
	if limit.Value != "5" || !limit.Locked {
		t.Errorf("the lock must round trip, got %+v", limit)
	}
	if _, found, err := documents.GovernanceLayer(ctx, entities.LayerWorkspace, ""); err != nil || found {
		t.Errorf("a layer nobody wrote is absent: found=%v err=%v", found, err)
	}
	project.Must("governance", "compile")
	validateDocuments(t, project)
}

// Every document the runtime writes along a whole demand must be valid for its own schema.
func TestEveryDocumentOfADemandValidates(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{})
	project.Must("governance", "set", "quality.max-rework-attempts", "4")
	project.Must("demand", "create", "--title", hostileText(), "--objective", hostileText(), "--criterion", hostileText())
	project.Must("demand", "criterion", "--text", "tests pass", "--capability", "test.unit")
	project.Must("demand", "classify", "--type", "feature-development", "--complexity", "XS", "--risk", "low")
	project.Must("demand", "advance")
	project.Must("task", "next")
	project.Must("task", "start", "TASK-001")
	project.Append(testsupport.SourceFile, "// changed\n")
	project.Must("evidence", "attest", "AC-001", "--task", "TASK-001", "--observation", hostileText())
	project.Must("task", "verify", "TASK-001")
	project.Must("task", "complete", "TASK-001")
	project.Must("demand", "advance")
	project.Must("demand", "verify")
	project.Must("demand", "advance")
	project.Must("governance", "compile")
	project.Run("demand", "report", "--summary", hostileText())

	if validated := validateDocuments(t, project); validated < 8 {
		t.Fatalf("expected the documents of the whole demand, validated only %d", validated)
	}
}

// A document type declaration is how XML reads local files and expands entities without
// end. The runtime must refuse it and must not expand anything.
func TestDocumentTypeDeclarationIsRefused(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{})
	project.Write("secret.txt", "TOP-SECRET-CONTENT")
	attacks := map[string]string{
		"external entity":        `<?xml version="1.0"?><!DOCTYPE project [<!ENTITY leak SYSTEM "file://` + project.Path("secret.txt") + `">]><project id="fixture" version="1.0" protocol="1.0" profile="startup" state="ready" initialized-at="2026-12-14T00:00:00Z"><name>&leak;</name><repository vcs="git" default-branch="main"/></project>`,
		"entity expansion":       `<?xml version="1.0"?><!DOCTYPE project [<!ENTITY a "aaaaaaaaaa"><!ENTITY b "&a;&a;&a;&a;&a;&a;&a;&a;&a;&a;"><!ENTITY c "&b;&b;&b;&b;&b;&b;&b;&b;&b;&b;">]><project id="fixture" version="1.0" protocol="1.0" profile="startup" state="ready" initialized-at="2026-12-14T00:00:00Z"><name>&c;</name><repository vcs="git" default-branch="main"/></project>`,
		"lower case declaration": `<?xml version="1.0"?><!doctype project [<!ENTITY leak SYSTEM "file://` + project.Path("secret.txt") + `">]><project id="fixture" version="1.0" protocol="1.0" profile="startup" state="ready" initialized-at="2026-12-14T00:00:00Z"><name>&leak;</name><repository vcs="git" default-branch="main"/></project>`,
	}
	for name, document := range attacks {
		t.Run(name, func(t *testing.T) {
			project.Write(".sdd/project.xml", document)
			for _, arguments := range [][]string{{"status"}, {"demand", "create", "--title", "T", "--objective", "O", "--criterion", "C"}, {"spec", "validate", project.Path(".sdd/project.xml")}} {
				result := project.Run(arguments...)
				if result.ExitCode == 0 {
					t.Errorf("asdd %v accepted a document with a document type declaration:\n%s", arguments, result.Stdout)
				}
				if strings.Contains(result.Combined(), "TOP-SECRET-CONTENT") || strings.Contains(result.Combined(), strings.Repeat("a", 200)) {
					t.Errorf("asdd %v expanded an entity:\n%s", arguments, result.Combined())
				}
				if strings.Contains(result.Stderr, "INTERNAL_FAILURE") || strings.Contains(result.Stderr, "panic") {
					t.Errorf("asdd %v must refuse the document as invalid data, got:\n%s", arguments, result.Stderr)
				}
			}
		})
	}
}

func TestBrokenDocumentsAreDataErrors(t *testing.T) {
	broken := map[string]string{
		"truncated":          `<project id="fixture" version="1.0" protocol="1.0" profile="startup" state="ready"`,
		"empty":              ``,
		"not xml":            `{"project": "fixture"}`,
		"another root":       `<task-graph demand="DEMAND-001" version="1.0"/>`,
		"invalid characters": "<project id=\"fixture\x00\" version=\"1.0\" protocol=\"1.0\" profile=\"startup\" state=\"ready\" initialized-at=\"2026-12-14T00:00:00Z\"><name>x</name><repository vcs=\"git\" default-branch=\"main\"/></project>",
	}
	for name, document := range broken {
		t.Run(name, func(t *testing.T) {
			project := testsupport.NewProject(t, testsupport.Options{})
			project.Write(".sdd/project.xml", document)
			result := project.Run("demand", "create", "--title", "T", "--objective", "O", "--criterion", "C")
			if result.ExitCode == 0 {
				t.Fatalf("a demand was created on a project whose record is broken:\n%s", result.Stdout)
			}
			if result.ExitCode == 70 || strings.Contains(result.Stderr, "panic") {
				t.Fatalf("a broken document is a data or configuration error, not an internal failure (exit code %d):\n%s", result.ExitCode, result.Stderr)
			}
			if project.Exists(".sdd/demands/DEMAND-001/demand.xml") {
				t.Fatal("nothing may be written while the project record is broken")
			}
		})
	}
}
