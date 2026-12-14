// Package audit reads what happened in the project: state changes and lifecycle events.
package audit

import (
	"context"
	"strconv"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	// DefaultLimit is how many changes and how many events an audit reads when none is asked.
	DefaultLimit = 300
	// MaximumLimit bounds one reading, so an old project cannot flood the caller.
	MaximumLimit = 5000
)

// ShowAuditInput selects the demand and how many records of each kind to read.
type ShowAuditInput struct {
	Demand string
	Limit  int
}

// ShowAuditUseCase reads the audit trail of the project or of one demand.
type ShowAuditUseCase struct {
	store interfaces.StateStore
}

// NewShowAuditUseCase creates the use case.
func NewShowAuditUseCase(store interfaces.StateStore) *ShowAuditUseCase {
	return &ShowAuditUseCase{store: store}
}

// Execute checks the input, reads the changes and the events, and joins them.
func (u *ShowAuditUseCase) Execute(ctx context.Context, input ShowAuditInput) (entities.AuditTrail, error) {
	limit, err := u.checkInput(input)
	if err != nil {
		return entities.AuditTrail{}, err
	}
	changes, err := u.readTransitions(ctx, input.Demand, limit)
	if err != nil {
		return entities.AuditTrail{}, err
	}
	events, err := u.readEvents(ctx, input.Demand, limit)
	if err != nil {
		return entities.AuditTrail{}, err
	}
	return u.assemble(changes, events), nil
}

func (u *ShowAuditUseCase) checkInput(input ShowAuditInput) (int, error) {
	if input.Limit < 0 || input.Limit > MaximumLimit {
		return 0, domainerrors.New(domainerrors.ArgumentInvalid, "the limit goes from 1 to "+strconv.Itoa(MaximumLimit)+"; 0 reads the default of "+strconv.Itoa(DefaultLimit))
	}
	if input.Limit == 0 {
		return DefaultLimit, nil
	}
	return input.Limit, nil
}

func (u *ShowAuditUseCase) readTransitions(ctx context.Context, demand string, limit int) ([]entities.StateChange, error) {
	return u.store.Transitions(ctx, demand, limit)
}

func (u *ShowAuditUseCase) readEvents(ctx context.Context, demand string, limit int) ([]entities.EventRecord, error) {
	return u.store.Events(ctx, demand, limit)
}

func (u *ShowAuditUseCase) assemble(changes []entities.StateChange, events []entities.EventRecord) entities.AuditTrail {
	trail := entities.AuditTrail{Transitions: make([]entities.AuditTransition, 0, len(changes)), Events: events}
	for _, change := range changes {
		trail.Transitions = append(trail.Transitions, entities.AuditTransition{StateChange: change, Demand: owningDemand(change)})
	}
	return trail
}

// owningDemand names the demand of a change: a task keeps it in its scope and a demand is its
// own identifier. Changes of the project itself have none.
func owningDemand(change entities.StateChange) string {
	if change.Entity == services.EntityDemand {
		return change.ID
	}
	return change.Scope
}
