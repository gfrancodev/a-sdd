// Package factories builds domain entities in a valid initial shape.
package factories

import (
	"fmt"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	demandIdentifierFormat    = "DEMAND-%03d"
	criterionIdentifierFormat = "AC-%03d"
	taskIdentifierFormat      = "TASK-%03d"
	deliveryNotStarted        = "not-started"
	demandCreated             = "created"
	priorityMedium            = "medium"
	objectiveIdentifier       = "OBJ-001"
)

// DemandFactory builds demands and what the runtime synthesizes for them.
type DemandFactory struct{}

// Identifier returns the identifier of the demand with a sequence number.
func (DemandFactory) Identifier(sequence int) string {
	return fmt.Sprintf(demandIdentifierFormat, sequence)
}

// Create builds a demand in its initial state.
func (f DemandFactory) Create(id string, title string, request string, objective string, criteria []entities.Criterion, deliveryTarget string, at string) entities.Demand {
	demand := entities.Demand{
		ID: id, Title: strings.TrimSpace(title), Request: strings.TrimSpace(request), Objective: strings.TrimSpace(objective),
		State: demandCreated, Delivery: deliveryNotStarted, DeliveryTarget: deliveryTarget, CreatedAt: at, UpdatedAt: at,
		Classification: entities.Classification{Fields: map[string]string{}},
	}
	if demand.Request == "" {
		demand.Request = demand.Title
	}
	for _, criterion := range criteria {
		demand = f.AddCriterion(demand, criterion)
	}
	return demand
}

// AddCriterion appends an acceptance criterion with the next identifier.
func (DemandFactory) AddCriterion(demand entities.Demand, criterion entities.Criterion) entities.Demand {
	criterion.ID = fmt.Sprintf(criterionIdentifierFormat, len(demand.Criteria)+1)
	criterion.Text = strings.TrimSpace(criterion.Text)
	demand.Criteria = append(append([]entities.Criterion{}, demand.Criteria...), criterion)
	return demand
}

// SingleTaskGraph builds the task graph of a demand that needs no planning: one task that
// carries the objective of the demand.
func (DemandFactory) SingleTaskGraph(demand entities.Demand) entities.TaskGraph {
	task := entities.Task{
		ID: fmt.Sprintf(taskIdentifierFormat, 1), Title: demand.Title, Objective: demand.Objective, Status: policies.TaskPending,
		Priority: priorityMedium, Required: true, Deliverables: []string{demand.Objective},
	}
	return entities.TaskGraph{Demand: demand.ID, Tasks: []entities.Task{task}}
}

// ObjectiveIdentifier returns the identifier of the objective of a demand without a specification.
func (DemandFactory) ObjectiveIdentifier() string {
	return objectiveIdentifier
}
