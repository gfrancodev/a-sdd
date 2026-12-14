package interfaces

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// StateStore is the authority for states, transitions, events, leases and evidence of a project.
type StateStore interface {
	// State returns the state of an entity. Scope is the demand for tasks and empty otherwise.
	State(ctx context.Context, entity string, scope string, id string) (string, bool, error)
	// States returns the state of every entity of a kind inside a scope.
	States(ctx context.Context, entity string, scope string) (map[string]string, error)
	// Transition records a state change, failing when the stored state is not the expected one.
	Transition(ctx context.Context, change entities.StateChange) error
	// History returns the recorded state changes of an entity.
	History(ctx context.Context, entity string, scope string, id string) ([]entities.StateChange, error)
	// Transitions returns the most recent state changes, newest first. A demand keeps the
	// changes of that demand and of its tasks; an empty demand keeps them all.
	Transitions(ctx context.Context, demand string, limit int) ([]entities.StateChange, error)

	// NextIdentifier returns the next number of a named sequence.
	NextIdentifier(ctx context.Context, sequence string) (int, error)
	// Setting reads a named value of the project.
	Setting(ctx context.Context, name string) (string, bool, error)
	// SetSetting stores a named value of the project.
	SetSetting(ctx context.Context, name string, value string) error

	// RecordEvent appends a lifecycle event.
	RecordEvent(ctx context.Context, event entities.EventRecord) error
	// Events returns the most recent events of a demand, newest first.
	Events(ctx context.Context, demand string, limit int) ([]entities.EventRecord, error)

	// RecordEvidence stores evidence and returns it with its identifier.
	RecordEvidence(ctx context.Context, evidence entities.Evidence) (entities.Evidence, error)
	// Evidence returns the records that match a query, newest first.
	Evidence(ctx context.Context, query entities.EvidenceQuery) ([]entities.Evidence, error)

	// AcquireLease gives a task to an owner, failing when another owner holds it.
	AcquireLease(ctx context.Context, lease entities.Lease) error
	// ReleaseLease frees a task.
	ReleaseLease(ctx context.Context, demand string, task string) error
	// Leases returns the active leases. An empty demand returns every lease of the project.
	Leases(ctx context.Context, demand string) ([]entities.Lease, error)

	// Close releases the store.
	Close() error
}
