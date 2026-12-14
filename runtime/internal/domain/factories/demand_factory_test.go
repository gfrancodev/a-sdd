package factories_test

import (
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/factories"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

func TestDemandFactoryIdentifier(t *testing.T) {
	factory := factories.DemandFactory{}
	cases := map[int]string{1: "DEMAND-001", 42: "DEMAND-042", 999: "DEMAND-999", 1000: "DEMAND-1000"}
	for sequence, expected := range cases {
		if identifier := factory.Identifier(sequence); identifier != expected {
			t.Errorf("Identifier(%d) = %s, expected %s", sequence, identifier, expected)
		}
	}
	if factory.ObjectiveIdentifier() != "OBJ-001" {
		t.Errorf("the objective of a demand without specification is OBJ-001, got %s", factory.ObjectiveIdentifier())
	}
}

func TestDemandFactoryCreate(t *testing.T) {
	factory := factories.DemandFactory{}
	criteria := []entities.Criterion{{ID: "IGNORED", Text: "  first  "}, {Text: "second", Capability: "test.unit"}}
	demand := factory.Create("DEMAND-007", "  Title  ", "", "  Objective  ", criteria, "ready-for-review", "2026-12-14T00:00:00Z")

	if demand.ID != "DEMAND-007" || demand.Title != "Title" || demand.Objective != "Objective" {
		t.Fatalf("texts are trimmed, got %+v", demand)
	}
	if demand.Request != "Title" {
		t.Errorf("an empty request takes the title, got %q", demand.Request)
	}
	if demand.State != "created" || demand.Delivery != "not-started" || demand.DeliveryTarget != "ready-for-review" {
		t.Errorf("initial state, delivery and target: got %s, %s, %s", demand.State, demand.Delivery, demand.DeliveryTarget)
	}
	if demand.CreatedAt != demand.UpdatedAt || demand.CreatedAt != "2026-12-14T00:00:00Z" {
		t.Errorf("both instants are the creation instant, got %s and %s", demand.CreatedAt, demand.UpdatedAt)
	}
	if demand.Classification.Fields == nil {
		t.Error("the classification fields are ready to receive values")
	}
	if len(demand.Criteria) != 2 || demand.Criteria[0].ID != "AC-001" || demand.Criteria[0].Text != "first" || demand.Criteria[1].ID != "AC-002" || demand.Criteria[1].Capability != "test.unit" {
		t.Fatalf("criteria are numbered in order and trimmed, got %+v", demand.Criteria)
	}
	explicit := factory.Create("DEMAND-008", "Title", "  the request  ", "Objective", nil, "verified", "now")
	if explicit.Request != "the request" || len(explicit.Criteria) != 0 {
		t.Errorf("a given request is kept and trimmed, got %+v", explicit)
	}
}

func TestDemandFactoryAddCriterionDoesNotShareMemory(t *testing.T) {
	factory := factories.DemandFactory{}
	original := factory.Create("DEMAND-001", "T", "", "O", []entities.Criterion{{Text: "one"}}, "verified", "now")
	first := factory.AddCriterion(original, entities.Criterion{Text: "branch A"})
	second := factory.AddCriterion(original, entities.Criterion{Text: "branch B"})

	if len(original.Criteria) != 1 {
		t.Fatalf("the original demand must not change, got %+v", original.Criteria)
	}
	if first.Criteria[1].Text != "branch A" || second.Criteria[1].Text != "branch B" {
		t.Fatalf("two demands derived from one must not share criteria, got %q and %q", first.Criteria[1].Text, second.Criteria[1].Text)
	}
	if first.Criteria[1].ID != "AC-002" || second.Criteria[1].ID != "AC-002" {
		t.Errorf("each derived demand numbers its own criterion, got %s and %s", first.Criteria[1].ID, second.Criteria[1].ID)
	}
}

func TestDemandFactorySingleTaskGraph(t *testing.T) {
	factory := factories.DemandFactory{}
	demand := factory.Create("DEMAND-003", "Title", "", "Objective", nil, "verified", "now")
	graph := factory.SingleTaskGraph(demand)

	if graph.Demand != "DEMAND-003" || len(graph.Tasks) != 1 {
		t.Fatalf("one task for the demand, got %+v", graph)
	}
	task := graph.Tasks[0]
	if task.ID != "TASK-001" || task.Status != policies.TaskPending || !task.Required || task.Priority != "medium" {
		t.Errorf("the task starts pending, required and of medium priority, got %+v", task)
	}
	if task.Title != "Title" || task.Objective != "Objective" || len(task.Deliverables) != 1 || task.Deliverables[0] != "Objective" {
		t.Errorf("the task carries the objective of the demand, got %+v", task)
	}
	if len(task.Dependencies) != 0 || len(task.WriteScope) != 0 {
		t.Errorf("a single task depends on nothing and declares no scope, got %+v", task)
	}
	if found, known := graph.Task("TASK-001"); !known || found.ID != "TASK-001" {
		t.Error("the task is found by its identifier")
	}
	if _, known := graph.Task("TASK-002"); known {
		t.Error("an unknown task is not found")
	}
}
