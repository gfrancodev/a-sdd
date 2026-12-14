package factories

import (
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	specificationPrefix            = "SPEC-"
	specificationDemandPrefix      = "DEMAND-"
	specificationFirstObjective    = "OBJ-001"
	specificationFirstRequirement  = "REQ-001"
	specificationFirstCriterion    = "AC-001"
	specificationListSeparator     = " "
	specificationPlannedSeparator  = ", "
	specificationObjectiveText     = " state the outcome the demand must reach."
	specificationRequirementText   = " state what the system must do, in a way that can be verified."
	specificationPlannedIn         = " Planned in "
	specificationScopeText         = " list what this demand delivers."
	specificationCriterionText     = " state the observable result that proves the work, and name the capability that proves it when one exists."
	specificationDeliverableText   = " name what exists when the task is done."
	specificationTaskObjectiveText = " state the single outcome of the task."
	specificationDefaultPriority   = "medium"
)

// SpecificationFactory builds the skeletons of specification documents from what the
// runtime already knows, marking what the agent must still write.
type SpecificationFactory struct{}

// MasterIdentifier returns the identifier of the master specification of a demand.
func (SpecificationFactory) MasterIdentifier(demand string) string {
	return specificationPrefix + strings.TrimPrefix(demand, specificationDemandPrefix)
}

// TaskIdentifier returns the identifier of the specification of a task.
func (SpecificationFactory) TaskIdentifier(task string) string {
	return specificationPrefix + task
}

// MasterDraft builds the skeleton of a master specification. The objective and the
// acceptance criteria come from the demand, the requirements from what the task graph
// references and the scope from the titles of the planned tasks.
func (f SpecificationFactory) MasterDraft(demand entities.Demand, graph entities.TaskGraph, planned bool, decisions bool, at string) entities.MasterSpecificationDraft {
	draft := entities.MasterSpecificationDraft{
		ID: f.MasterIdentifier(demand.ID), Demand: demand.ID, Title: demand.Title, Request: demand.Request, CreatedAt: at,
		Complexity: demand.Classification.Complexity, Risk: demand.Classification.Risk, Workflow: demand.Classification.Workflow,
		Marker: entities.SpecificationMarker, TaskGraph: planned, Decisions: decisions,
		Objectives: []entities.SpecificationRecord{{ID: specificationFirstObjective, Text: f.textOr(demand.Objective, specificationObjectiveText)}},
	}
	for _, requirement := range f.plannedRequirements(graph) {
		draft.Requirements = append(draft.Requirements, entities.SpecificationRequirement{ID: requirement, Objectives: specificationFirstObjective, Text: entities.SpecificationMarker + specificationRequirementText + f.plannedIn(graph, requirement)})
	}
	for _, task := range graph.Tasks {
		draft.Scope = append(draft.Scope, task.Title)
	}
	if len(draft.Scope) == 0 {
		draft.Scope = []string{entities.SpecificationMarker + specificationScopeText}
	}
	draft.Criteria = f.masterCriteria(demand, draft.Requirements)
	return draft
}

// TaskDraft builds the skeleton of a task specification. Title, objective, dependencies,
// requirements, write scope and deliverables come from the task graph. The acceptance
// criteria are the ones of the master specification that prove the requirements of the task.
func (f SpecificationFactory) TaskDraft(demand string, task entities.Task, parent string, masterCriteria []entities.Criterion) entities.TaskSpecificationDraft {
	draft := entities.TaskSpecificationDraft{
		ID: f.TaskIdentifier(task.ID), Task: task.ID, Demand: demand, Parent: parent, Title: task.Title,
		Objective: f.textOr(task.Objective, specificationTaskObjectiveText), Marker: entities.SpecificationMarker,
		Dependencies: task.Dependencies, Requirements: task.Requirements, WriteScope: task.WriteScope, Deliverables: task.Deliverables,
	}
	if len(draft.Deliverables) == 0 {
		draft.Deliverables = []string{entities.SpecificationMarker + specificationDeliverableText}
	}
	for _, criterion := range masterCriteria {
		shared := f.shared(strings.Fields(criterion.Requirement), task.Requirements)
		if len(shared) > 0 {
			draft.Criteria = append(draft.Criteria, entities.SpecificationCriterion{ID: criterion.ID, Requirements: strings.Join(shared, specificationListSeparator), Capability: criterion.Capability, Text: criterion.Text})
		}
	}
	if len(draft.Criteria) == 0 {
		draft.Criteria = []entities.SpecificationCriterion{{ID: specificationFirstCriterion, Requirements: strings.Join(task.Requirements, specificationListSeparator), Text: entities.SpecificationMarker + specificationCriterionText}}
	}
	return draft
}

// PlannedTask builds a task to add to a task graph: trimmed, pending, required and with the
// objective as its deliverable when none was stated.
func (SpecificationFactory) PlannedTask(id string, task entities.Task, requiredBy []string, change string) entities.PlannedTask {
	task.ID, task.Status, task.Required = id, policies.TaskPending, true
	task.Title, task.Objective, task.Priority = strings.TrimSpace(task.Title), strings.TrimSpace(task.Objective), strings.TrimSpace(task.Priority)
	if task.Priority == "" {
		task.Priority = specificationDefaultPriority
	}
	if len(task.Deliverables) == 0 && task.Objective != "" {
		task.Deliverables = []string{task.Objective}
	}
	return entities.PlannedTask{Task: task, RequiredBy: requiredBy, Change: strings.TrimSpace(change)}
}

func (SpecificationFactory) textOr(known string, instruction string) string {
	if strings.TrimSpace(known) != "" {
		return strings.TrimSpace(known)
	}
	return entities.SpecificationMarker + instruction
}

// plannedRequirements returns the requirements the task graph references, in the order they
// first appear, or one requirement to write when the graph references none.
func (SpecificationFactory) plannedRequirements(graph entities.TaskGraph) []string {
	seen := map[string]bool{}
	requirements := []string{}
	for _, task := range graph.Tasks {
		for _, requirement := range task.Requirements {
			if !seen[requirement] {
				seen[requirement] = true
				requirements = append(requirements, requirement)
			}
		}
	}
	if len(requirements) == 0 {
		return []string{specificationFirstRequirement}
	}
	return requirements
}

func (SpecificationFactory) plannedIn(graph entities.TaskGraph, requirement string) string {
	tasks := []string{}
	for _, task := range graph.Tasks {
		for _, reference := range task.Requirements {
			if reference == requirement {
				tasks = append(tasks, task.ID)
			}
		}
	}
	if len(tasks) == 0 {
		return ""
	}
	return specificationPlannedIn + strings.Join(tasks, specificationPlannedSeparator) + "."
}

// masterCriteria carries the acceptance criteria of the demand into the skeleton. With one
// requirement every criterion proves it. With several the agent links each criterion, and the
// gate of the master specification refuses a requirement that no criterion proves.
func (SpecificationFactory) masterCriteria(demand entities.Demand, requirements []entities.SpecificationRequirement) []entities.SpecificationCriterion {
	link := ""
	if len(requirements) == 1 {
		link = requirements[0].ID
	}
	criteria := []entities.SpecificationCriterion{}
	for _, criterion := range demand.Criteria {
		criteria = append(criteria, entities.SpecificationCriterion{ID: criterion.ID, Requirements: link, Capability: criterion.Capability, Text: criterion.Text})
	}
	if len(criteria) == 0 {
		criteria = append(criteria, entities.SpecificationCriterion{ID: specificationFirstCriterion, Requirements: link, Text: entities.SpecificationMarker + specificationCriterionText})
	}
	return criteria
}

func (SpecificationFactory) shared(first []string, second []string) []string {
	shared := []string{}
	for _, left := range first {
		for _, right := range second {
			if left == right {
				shared = append(shared, left)
			}
		}
	}
	return shared
}
