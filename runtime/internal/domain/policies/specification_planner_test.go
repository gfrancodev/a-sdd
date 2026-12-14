package policies_test

import (
	"strings"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

func plannerGraph() entities.TaskGraph {
	return entities.TaskGraph{Demand: "DEMAND-001", Tasks: []entities.Task{
		{ID: "TASK-001", Title: "first", Objective: "first", Priority: "medium", Deliverables: []string{"first"}},
		{ID: "TASK-002", Title: "second", Objective: "second", Priority: "medium", Deliverables: []string{"second"}, Dependencies: []string{"TASK-001"}},
		{ID: "TASK-003", Title: "third", Objective: "third", Priority: "medium", Deliverables: []string{"third"}, Dependencies: []string{"TASK-002"}},
	}}
}

func plannerStates() map[string]string {
	return map[string]string{"TASK-001": policies.TaskPending, "TASK-002": policies.TaskPending, "TASK-003": policies.TaskPending}
}

func plannedTask(dependencies []string, requiredBy []string) entities.PlannedTask {
	return entities.PlannedTask{
		Task:       entities.Task{ID: "TASK-004", Title: "new", Objective: "new", Priority: "medium", Status: policies.TaskPending, Deliverables: []string{"new"}, Dependencies: dependencies},
		RequiredBy: requiredBy,
	}
}

func TestSpecificationPlannerRefusesCycles(t *testing.T) {
	cases := []struct {
		name         string
		dependencies []string
		requiredBy   []string
		refusal      domainerrors.Identifier
		detail       string
	}{
		{name: "no dependency is accepted"},
		{name: "depending on the last task is accepted", dependencies: []string{"TASK-003"}},
		{name: "being required by the first task is accepted", requiredBy: []string{"TASK-001"}},
		{name: "a task between two others is accepted", dependencies: []string{"TASK-001"}, requiredBy: []string{"TASK-003"}},
		{name: "depending on a task that waits for the new one is a cycle", dependencies: []string{"TASK-003"}, requiredBy: []string{"TASK-001"}, refusal: domainerrors.TaskGraphCycle, detail: "TASK-001 -> TASK-004 -> TASK-003 -> TASK-002 -> TASK-001"},
		{name: "depending on and being required by the same task is a cycle", dependencies: []string{"TASK-002"}, requiredBy: []string{"TASK-002"}, refusal: domainerrors.TaskGraphCycle, detail: "TASK-004"},
		{name: "depending on itself is a cycle", dependencies: []string{"TASK-004"}, refusal: domainerrors.TaskGraphCycle, detail: "TASK-004 -> TASK-004"},
		{name: "an unknown dependency is refused", dependencies: []string{"TASK-009"}, refusal: domainerrors.TaskDependencyUnknown, detail: "TASK-009"},
		{name: "an unknown dependent is refused", requiredBy: []string{"TASK-009"}, refusal: domainerrors.TaskDependencyUnknown, detail: "TASK-009"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			graph, err := policies.SpecificationPlanner{}.AddTask(plannerGraph(), plannedTask(testCase.dependencies, testCase.requiredBy), plannerStates())
			if testCase.refusal == "" {
				if err != nil {
					t.Fatalf("expected the task to be accepted, got %v", err)
				}
				if _, added := graph.Task("TASK-004"); !added {
					t.Fatalf("expected TASK-004 in the graph, got %v", taskIdentifiers(graph.Tasks))
				}
				return
			}
			if !domainerrors.Is(err, testCase.refusal) {
				t.Fatalf("expected %s, got %v", testCase.refusal, err)
			}
			if !strings.Contains(domainerrors.From(err).Detail(), testCase.detail) {
				t.Fatalf("expected the detail to name %q, got %q", testCase.detail, domainerrors.From(err).Detail())
			}
		})
	}
}

func TestSpecificationPlannerLinksDependents(t *testing.T) {
	graph, err := policies.SpecificationPlanner{}.AddTask(plannerGraph(), plannedTask([]string{"TASK-001"}, []string{"TASK-003"}), plannerStates())
	if err != nil {
		t.Fatalf("unexpected refusal: %v", err)
	}
	dependent, _ := graph.Task("TASK-003")
	if !sameTexts(dependent.Dependencies, []string{"TASK-002", "TASK-004"}) {
		t.Fatalf("expected TASK-003 to wait for TASK-002 and TASK-004, got %v", dependent.Dependencies)
	}
	original := plannerGraph()
	if !sameTexts(original.Tasks[2].Dependencies, []string{"TASK-002"}) {
		t.Fatalf("the graph that was passed in must not change")
	}
}

func TestSpecificationPlannerRefusesStartedDependents(t *testing.T) {
	states := plannerStates()
	states["TASK-003"] = policies.TaskImplementing
	_, err := policies.SpecificationPlanner{}.AddTask(plannerGraph(), plannedTask(nil, []string{"TASK-003"}), states)
	if !domainerrors.Is(err, domainerrors.TaskStateInvalid) {
		t.Fatalf("expected a started task not to receive a new dependency, got %v", err)
	}
}

func TestSpecificationPlannerRefusesDuplicatesAndIncompleteTasks(t *testing.T) {
	duplicate := plannedTask(nil, nil)
	duplicate.Task.ID = "TASK-002"
	if _, err := (policies.SpecificationPlanner{}).AddTask(plannerGraph(), duplicate, plannerStates()); !domainerrors.Is(err, domainerrors.RecordDuplicate) {
		t.Fatalf("expected a duplicate identifier to be refused, got %v", err)
	}
	cases := []struct {
		name string
		task entities.Task
	}{
		{name: "no title", task: entities.Task{Objective: "o", Priority: "medium", Deliverables: []string{"d"}}},
		{name: "no objective", task: entities.Task{Title: "t", Priority: "medium", Deliverables: []string{"d"}}},
		{name: "no deliverable", task: entities.Task{Title: "t", Objective: "o", Priority: "medium"}},
		{name: "unknown priority", task: entities.Task{Title: "t", Objective: "o", Priority: "urgent", Deliverables: []string{"d"}}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if err := (policies.SpecificationPlanner{}).Check(testCase.task); !domainerrors.Is(err, domainerrors.ArgumentInvalid) {
				t.Fatalf("expected the task to be refused, got %v", err)
			}
		})
	}
}

func TestSpecificationPlannerNumbersTasksAndAsksForChanges(t *testing.T) {
	planner := policies.SpecificationPlanner{}
	if next := planner.NextTaskIdentifier(entities.TaskGraph{}); next != "TASK-001" {
		t.Fatalf("expected TASK-001 in an empty graph, got %s", next)
	}
	if next := planner.NextTaskIdentifier(plannerGraph()); next != "TASK-004" {
		t.Fatalf("expected TASK-004 after three tasks, got %s", next)
	}
	sparse := entities.TaskGraph{Tasks: []entities.Task{{ID: "TASK-010"}, {ID: "TASK-002"}}}
	if next := planner.NextTaskIdentifier(sparse); next != "TASK-011" {
		t.Fatalf("expected the number after the highest one, got %s", next)
	}
	cases := []struct {
		name    string
		outline entities.SpecificationOutline
		found   bool
		wanted  bool
	}{
		{name: "no master specification", wanted: false},
		{name: "a draft", outline: entities.SpecificationOutline{Status: "draft"}, found: true, wanted: false},
		{name: "an approved specification", outline: entities.SpecificationOutline{Status: "approved"}, found: true, wanted: true},
	}
	for _, testCase := range cases {
		if planner.RequiresChange(testCase.outline, testCase.found) != testCase.wanted {
			t.Fatalf("%s: expected RequiresChange to be %t", testCase.name, testCase.wanted)
		}
	}
}
