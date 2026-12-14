package policies

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

const (
	specificationTaskPrefix   = "TASK-"
	specificationTaskFormat   = "TASK-%03d"
	specificationApproved     = "approved"
	specificationCycleJoin    = " -> "
	specificationPriorityList = "critical high medium low"
)

// SpecificationPlanner holds the rules for changing the task graph of a demand after it was written.
type SpecificationPlanner struct {
	rules TaskRules
}

// NextTaskIdentifier returns the identifier that follows the highest task number of the graph.
func (SpecificationPlanner) NextTaskIdentifier(graph entities.TaskGraph) string {
	highest := 0
	for _, task := range graph.Tasks {
		number, err := strconv.Atoi(strings.TrimPrefix(task.ID, specificationTaskPrefix))
		if err == nil && number > highest {
			highest = number
		}
	}
	return fmt.Sprintf(specificationTaskFormat, highest+1)
}

// RequiresChange reports whether the plan changes only through an approved change request,
// which is the case once the master specification is approved.
func (SpecificationPlanner) RequiresChange(outline entities.SpecificationOutline, found bool) bool {
	return found && outline.Status == specificationApproved
}

// Check refuses a task that does not state what it is, what it delivers or how urgent it is.
func (SpecificationPlanner) Check(task entities.Task) error {
	if task.Title == "" || task.Objective == "" {
		return domainerrors.New(domainerrors.ArgumentInvalid, "a task needs a title and an objective")
	}
	if len(task.Deliverables) == 0 {
		return domainerrors.New(domainerrors.ArgumentInvalid, "a task needs at least one deliverable")
	}
	if !specificationContains(strings.Fields(specificationPriorityList), task.Priority) {
		return domainerrors.New(domainerrors.ArgumentInvalid, "priority is one of: "+specificationPriorityList)
	}
	return nil
}

// AddTask returns the graph with the planned task added and with the tasks that must wait
// for it depending on it. It refuses a duplicate, a task that does not exist, a dependent
// that already started and a dependency cycle.
func (p SpecificationPlanner) AddTask(graph entities.TaskGraph, planned entities.PlannedTask, states map[string]string) (entities.TaskGraph, error) {
	if _, exists := graph.Task(planned.Task.ID); exists {
		return entities.TaskGraph{}, domainerrors.New(domainerrors.RecordDuplicate, planned.Task.ID)
	}
	for _, reference := range append(append([]string{}, planned.Task.Dependencies...), planned.RequiredBy...) {
		if _, known := graph.Task(reference); !known && reference != planned.Task.ID {
			return entities.TaskGraph{}, domainerrors.New(domainerrors.TaskDependencyUnknown, reference)
		}
	}
	for _, dependent := range planned.RequiredBy {
		if state, moved := states[dependent]; moved && state != TaskPending {
			return entities.TaskGraph{}, domainerrors.New(domainerrors.TaskStateInvalid, dependent+" is "+state+"; only a pending task receives a new dependency")
		}
	}
	updated := entities.TaskGraph{Demand: graph.Demand, Specification: graph.Specification}
	milestones := []string{""}
	for _, task := range graph.Tasks {
		milestones = append(milestones, task.Milestone)
	}
	if !specificationContains(milestones, planned.Task.Milestone) {
		return entities.TaskGraph{}, domainerrors.New(domainerrors.ArgumentInvalid, "the task graph has no milestone "+planned.Task.Milestone)
	}
	for _, task := range graph.Tasks {
		if specificationContains(planned.RequiredBy, task.ID) {
			task.Dependencies = append(append([]string{}, task.Dependencies...), planned.Task.ID)
		}
		updated.Tasks = append(updated.Tasks, task)
	}
	updated.Tasks = append(updated.Tasks, planned.Task)
	if cycle := p.rules.Cycle(updated); len(cycle) > 0 {
		return entities.TaskGraph{}, domainerrors.New(domainerrors.TaskGraphCycle, strings.Join(cycle, specificationCycleJoin))
	}
	return updated, nil
}

func specificationContains(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}
