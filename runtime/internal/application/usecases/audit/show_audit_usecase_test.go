package audit_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/audit"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/sqlitestore"
)

func recordedStore(t *testing.T) *sqlitestore.StateStore {
	t.Helper()
	ctx := context.Background()
	store := sqlitestore.NewStateStore(filepath.Join(t.TempDir(), "state.db"))
	changes := []entities.StateChange{
		{Entity: "demand", ID: "DEMAND-001", From: "", To: "draft", Transition: "create", Actor: "agent", At: "2026-12-14T10:00:00Z"},
		{Entity: "task", Scope: "DEMAND-001", ID: "TASK-001", From: "", To: "ready", Transition: "plan", Actor: "runtime", At: "2026-12-14T10:01:00Z"},
		{Entity: "demand", ID: "DEMAND-002", From: "", To: "draft", Transition: "create", Actor: "agent", At: "2026-12-14T10:02:00Z"},
		{Entity: "task", Scope: "DEMAND-002", ID: "TASK-001", From: "", To: "ready", Transition: "plan", Actor: "runtime", At: "2026-12-14T10:03:00Z"},
	}
	for _, change := range changes {
		if err := store.Transition(ctx, change); err != nil {
			t.Fatalf("record %s %s: %v", change.Entity, change.ID, err)
		}
	}
	for _, event := range []entities.EventRecord{{Event: "demand.created", Demand: "DEMAND-001", At: "2026-12-14T10:00:00Z"}, {Event: "task.started", Demand: "DEMAND-002", Task: "TASK-001", At: "2026-12-14T10:04:00Z"}} {
		if err := store.RecordEvent(ctx, event); err != nil {
			t.Fatalf("record %s: %v", event.Event, err)
		}
	}
	return store
}

func TestAuditReadsEverythingNewestFirst(t *testing.T) {
	trail, err := audit.NewShowAuditUseCase(recordedStore(t)).Execute(context.Background(), audit.ShowAuditInput{})
	if err != nil {
		t.Fatal(err)
	}
	if len(trail.Transitions) != 4 || len(trail.Events) != 2 {
		t.Fatalf("expected 4 changes and 2 events, got %d and %d", len(trail.Transitions), len(trail.Events))
	}
	newest := trail.Transitions[0]
	if newest.Entity != "task" || newest.Demand != "DEMAND-002" || newest.Sequence <= trail.Transitions[1].Sequence {
		t.Fatalf("the newest change comes first with its demand, got %+v", newest)
	}
	if trail.Transitions[3].Demand != "DEMAND-001" || trail.Transitions[3].Entity != "demand" {
		t.Fatalf("a demand belongs to itself, got %+v", trail.Transitions[3])
	}
}

func TestAuditKeepsOneDemandAndItsTasks(t *testing.T) {
	trail, err := audit.NewShowAuditUseCase(recordedStore(t)).Execute(context.Background(), audit.ShowAuditInput{Demand: "DEMAND-001"})
	if err != nil {
		t.Fatal(err)
	}
	if len(trail.Transitions) != 2 || len(trail.Events) != 1 {
		t.Fatalf("expected the demand and its task, and one event, got %+v", trail)
	}
	for _, change := range trail.Transitions {
		if change.Demand != "DEMAND-001" {
			t.Fatalf("a change of another demand leaked: %+v", change)
		}
	}
}

func TestAuditBoundsTheLimit(t *testing.T) {
	useCase := audit.NewShowAuditUseCase(recordedStore(t))
	trail, err := useCase.Execute(context.Background(), audit.ShowAuditInput{Limit: 1})
	if err != nil || len(trail.Transitions) != 1 || len(trail.Events) != 1 {
		t.Fatalf("a limit of 1 reads one of each, got %+v (%v)", trail, err)
	}
	for _, limit := range []int{-1, audit.MaximumLimit + 1} {
		_, err := useCase.Execute(context.Background(), audit.ShowAuditInput{Limit: limit})
		if domainerrors.From(err).Definition().Identifier != domainerrors.ArgumentInvalid {
			t.Fatalf("limit %d must be refused with ARGUMENT_INVALID, got %v", limit, err)
		}
	}
}
