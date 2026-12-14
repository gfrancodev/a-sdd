package sqlitestore_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/sqlitestore"
)

const (
	entityTask = "task"
	demandOne  = "DEMAND-001"
	instantOne = "2026-12-14T10:00:00Z"
	instantTwo = "2026-12-14T10:30:00Z"
	instantSix = "2026-12-14T16:00:00Z"
)

func openStore(t *testing.T, path string) *sqlitestore.StateStore {
	t.Helper()
	store := sqlitestore.NewStateStore(path)
	t.Cleanup(func() { _ = store.Close() })
	if _, _, err := store.Setting(context.Background(), "warm-up"); err != nil {
		t.Fatalf("open the store at %s: %v", path, err)
	}
	return store
}

func newStore(t *testing.T) (*sqlitestore.StateStore, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".sdd", "state", "asdd.db")
	return openStore(t, path), path
}

func move(from string, to string) entities.StateChange {
	return entities.StateChange{Entity: entityTask, Scope: demandOne, ID: "TASK-001", From: from, To: to, Transition: from + "-to-" + to, Actor: "agent", At: instantOne}
}

func TestStateStoreTransitions(t *testing.T) {
	ctx := context.Background()
	store, _ := newStore(t)

	if _, found, err := store.State(ctx, entityTask, demandOne, "TASK-001"); err != nil || found {
		t.Fatalf("a task nobody recorded has no state: found=%v err=%v", found, err)
	}
	if err := store.Transition(ctx, move("", "pending")); err != nil {
		t.Fatalf("first transition: %v", err)
	}
	if err := store.Transition(ctx, move("pending", "ready")); err != nil {
		t.Fatalf("second transition: %v", err)
	}
	state, found, err := store.State(ctx, entityTask, demandOne, "TASK-001")
	if err != nil || !found || state != "ready" {
		t.Fatalf("state %q found=%v err=%v, expected ready", state, found, err)
	}

	stale := store.Transition(ctx, move("pending", "implementing"))
	if !domainerrors.Is(stale, domainerrors.StateConflict) {
		t.Fatalf("a transition from a state the task left must be a state conflict, got %v", stale)
	}
	fresh := store.Transition(ctx, move("", "pending"))
	if !domainerrors.Is(fresh, domainerrors.StateConflict) {
		t.Fatalf("a first transition of a task that already has a state must be a state conflict, got %v", fresh)
	}
	if state, _, _ := store.State(ctx, entityTask, demandOne, "TASK-001"); state != "ready" {
		t.Fatalf("a refused transition must not change the state, got %q", state)
	}

	history, err := store.History(ctx, entityTask, demandOne, "TASK-001")
	if err != nil || len(history) != 2 {
		t.Fatalf("history has the two accepted changes, got %d (%v)", len(history), err)
	}
	if history[0].To != "pending" || history[1].From != "pending" || history[1].To != "ready" || history[1].Transition != "pending-to-ready" || history[1].Actor != "agent" || history[1].At != instantOne {
		t.Fatalf("history in order with every field, got %+v", history)
	}

	other := move("", "pending")
	other.Scope = "DEMAND-002"
	if err := store.Transition(ctx, other); err != nil {
		t.Fatalf("the same task identifier in another demand is another task: %v", err)
	}
	states, err := store.States(ctx, entityTask, demandOne)
	if err != nil || len(states) != 1 || states["TASK-001"] != "ready" {
		t.Fatalf("states of one demand only, got %v (%v)", states, err)
	}
	empty, err := store.States(ctx, entityTask, "DEMAND-404")
	if err != nil || len(empty) != 0 {
		t.Fatalf("a demand without tasks has no states, got %v (%v)", empty, err)
	}
}

func TestStateStoreIdentifiersAndSettings(t *testing.T) {
	ctx := context.Background()
	store, _ := newStore(t)
	for expected := 1; expected <= 3; expected++ {
		number, err := store.NextIdentifier(ctx, "demand")
		if err != nil || number != expected {
			t.Fatalf("sequence gave %d (%v), expected %d", number, err, expected)
		}
	}
	if number, _ := store.NextIdentifier(ctx, "other"); number != 1 {
		t.Fatalf("each sequence counts alone, got %d", number)
	}

	if _, found, err := store.Setting(ctx, "demand.active"); err != nil || found {
		t.Fatalf("a setting nobody wrote is not found: found=%v err=%v", found, err)
	}
	for _, value := range []string{"DEMAND-001", "DEMAND-002", ""} {
		if err := store.SetSetting(ctx, "demand.active", value); err != nil {
			t.Fatalf("set the setting: %v", err)
		}
		stored, found, err := store.Setting(ctx, "demand.active")
		if err != nil || !found || stored != value {
			t.Fatalf("setting %q found=%v err=%v, expected %q", stored, found, err, value)
		}
	}
	hostile := "'; DROP TABLE setting; --\x00\né"
	if err := store.SetSetting(ctx, hostile, hostile); err != nil {
		t.Fatalf("a hostile text is only text: %v", err)
	}
	if stored, found, _ := store.Setting(ctx, hostile); !found || stored != hostile {
		t.Fatalf("the hostile text must come back unchanged, got %q", stored)
	}
}

func TestStateStoreEvents(t *testing.T) {
	ctx := context.Background()
	store, _ := newStore(t)
	for index := 1; index <= 5; index++ {
		event := entities.EventRecord{Event: fmt.Sprintf("task.event-%d", index), Demand: demandOne, Task: "TASK-001", Payload: "k=v", At: instantOne}
		if err := store.RecordEvent(ctx, event); err != nil {
			t.Fatalf("record the event: %v", err)
		}
	}
	if err := store.RecordEvent(ctx, entities.EventRecord{Event: "demand.other", Demand: "DEMAND-002", At: instantOne}); err != nil {
		t.Fatalf("record the event: %v", err)
	}
	events, err := store.Events(ctx, demandOne, 3)
	if err != nil || len(events) != 3 {
		t.Fatalf("the limit bounds the events, got %d (%v)", len(events), err)
	}
	sequences := []int64{}
	for _, event := range events {
		if event.Demand != demandOne || event.Payload != "k=v" || event.Task != "TASK-001" {
			t.Fatalf("an event of another demand or without its fields: %+v", event)
		}
		sequences = append(sequences, event.Sequence)
	}
	ordered := sort.SliceIsSorted(sequences, func(first int, second int) bool { return sequences[first] < sequences[second] }) ||
		sort.SliceIsSorted(sequences, func(first int, second int) bool { return sequences[first] > sequences[second] })
	if !ordered {
		t.Fatalf("events come in sequence order, got %v", sequences)
	}
}

func TestStateStoreEvidence(t *testing.T) {
	ctx := context.Background()
	store, _ := newStore(t)
	records := []entities.Evidence{
		{Demand: demandOne, Task: "TASK-001", Type: "command", Status: "passed", Event: "task.verify", Hook: "task-tests", Capability: "test.unit", Command: []string{"go", "test", "./..."}, ExitCode: 0, Attempt: 1, StartedAt: instantOne, DurationMS: 12, Revision: "tree-a", TreeState: "dirty", Output: "ok", Digest: "abc", Summary: "exit code 0", Blocking: true},
		{Demand: demandOne, Task: "TASK-001", Type: "attestation", Status: "passed", Subject: "AC-001", Authority: "agent", Revision: "tree-a", Summary: "seen"},
		{Demand: demandOne, Task: "TASK-002", Type: "command", Status: "failed", Capability: "test.unit", ExitCode: 1, Revision: "tree-b"},
		{Demand: "DEMAND-002", Type: "command", Status: "passed", Capability: "test.unit", Revision: "tree-a"},
	}
	identifiers := []string{}
	for _, record := range records {
		stored, err := store.RecordEvidence(ctx, record)
		if err != nil {
			t.Fatalf("record the evidence: %v", err)
		}
		identifiers = append(identifiers, stored.ID)
	}
	if identifiers[0] != "EV-000001" || identifiers[3] != "EV-000004" {
		t.Fatalf("evidence is numbered in order, got %v", identifiers)
	}

	queries := []struct {
		name     string
		query    entities.EvidenceQuery
		expected []string
	}{
		{"everything of a demand, newest first", entities.EvidenceQuery{Demand: demandOne}, []string{"EV-000003", "EV-000002", "EV-000001"}},
		{"by task", entities.EvidenceQuery{Demand: demandOne, Task: "TASK-002"}, []string{"EV-000003"}},
		{"by capability and revision", entities.EvidenceQuery{Demand: demandOne, Capability: "test.unit", Revision: "tree-a"}, []string{"EV-000001"}},
		{"by subject", entities.EvidenceQuery{Demand: demandOne, Subject: "AC-001"}, []string{"EV-000002"}},
		{"by type", entities.EvidenceQuery{Demand: demandOne, Type: "attestation"}, []string{"EV-000002"}},
		{"by hook and event", entities.EvidenceQuery{Demand: demandOne, Event: "task.verify", Hook: "task-tests"}, []string{"EV-000001"}},
		{"nothing matches", entities.EvidenceQuery{Demand: demandOne, Revision: "tree-z"}, []string{}},
		{"a hostile filter is only text", entities.EvidenceQuery{Demand: "' OR '1'='1"}, []string{}},
	}
	for _, item := range queries {
		t.Run(item.name, func(t *testing.T) {
			found, err := store.Evidence(ctx, item.query)
			if err != nil {
				t.Fatalf("query: %v", err)
			}
			got := []string{}
			for _, record := range found {
				got = append(got, record.ID)
			}
			if fmt.Sprint(got) != fmt.Sprint(item.expected) {
				t.Fatalf("got %v, expected %v", got, item.expected)
			}
		})
	}

	found, _ := store.Evidence(ctx, entities.EvidenceQuery{Demand: demandOne, Hook: "task-tests"})
	if len(found) != 1 {
		t.Fatalf("expected the hook record, got %d", len(found))
	}
	stored := found[0]
	original := records[0]
	original.ID = "EV-000001"
	if fmt.Sprintf("%+v", stored) != fmt.Sprintf("%+v", original) {
		t.Fatalf("every field of the evidence must round trip:\n got %+v\nwant %+v", stored, original)
	}
}

func TestStateStoreLeases(t *testing.T) {
	ctx := context.Background()
	store, _ := newStore(t)
	scope := []string{"src/a/**", "docs/with space, and comma.md"}
	lease := entities.Lease{Demand: demandOne, Task: "TASK-001", Owner: "alice", WriteScope: scope, AcquiredAt: instantOne, ExpiresAt: instantTwo}
	if err := store.AcquireLease(ctx, lease); err != nil {
		t.Fatalf("acquire: %v", err)
	}

	competitor := entities.Lease{Demand: demandOne, Task: "TASK-001", Owner: "bob", AcquiredAt: "2026-12-14T10:10:00Z", ExpiresAt: "2026-12-14T10:40:00Z"}
	if err := store.AcquireLease(ctx, competitor); !domainerrors.Is(err, domainerrors.LeaseHeld) {
		t.Fatalf("another owner must find the lease held, got %v", err)
	}
	renewal := lease
	renewal.AcquiredAt, renewal.ExpiresAt = "2026-12-14T10:20:00Z", "2026-12-14T10:50:00Z"
	if err := store.AcquireLease(ctx, renewal); err != nil {
		t.Fatalf("the owner renews its own lease: %v", err)
	}
	atExpiry := competitor
	atExpiry.AcquiredAt = "2026-12-14T10:50:00Z"
	if err := store.AcquireLease(ctx, atExpiry); !domainerrors.Is(err, domainerrors.LeaseHeld) {
		t.Fatalf("at the very instant of expiry the lease still holds, got %v", err)
	}

	leases, err := store.Leases(ctx, demandOne)
	if err != nil || len(leases) != 1 {
		t.Fatalf("one lease, got %d (%v)", len(leases), err)
	}
	if leases[0].Owner != "alice" || leases[0].ExpiresAt != "2026-12-14T10:50:00Z" || fmt.Sprint(leases[0].WriteScope) != fmt.Sprint(scope) {
		t.Fatalf("the lease keeps its owner, its renewal and its scope, got %+v", leases[0])
	}

	afterExpiry := competitor
	afterExpiry.AcquiredAt, afterExpiry.ExpiresAt = instantSix, "2026-12-14T16:30:00Z"
	if err := store.AcquireLease(ctx, afterExpiry); err != nil {
		t.Fatalf("an expired lease is taken by another owner: %v", err)
	}
	leases, _ = store.Leases(ctx, demandOne)
	if len(leases) != 1 || leases[0].Owner != "bob" || len(leases[0].WriteScope) != 0 {
		t.Fatalf("the new owner replaces the lease and its scope, got %+v", leases)
	}

	if err := store.AcquireLease(ctx, entities.Lease{Demand: "DEMAND-002", Task: "TASK-001", Owner: "carol", AcquiredAt: instantOne, ExpiresAt: instantTwo}); err != nil {
		t.Fatalf("the same task identifier in another demand is free: %v", err)
	}
	all, _ := store.Leases(ctx, "")
	if len(all) != 2 {
		t.Fatalf("without a demand every lease is listed, got %d", len(all))
	}
	if err := store.ReleaseLease(ctx, demandOne, "TASK-001"); err != nil {
		t.Fatalf("release: %v", err)
	}
	if err := store.ReleaseLease(ctx, demandOne, "TASK-001"); err != nil {
		t.Fatalf("releasing a free task is not an error: %v", err)
	}
	if leases, _ := store.Leases(ctx, demandOne); len(leases) != 0 {
		t.Fatalf("the released task is free, got %+v", leases)
	}
}

// Two agents are two processes: two store instances on the same file. Every writer must
// succeed or lose for a domain reason, never because the file was busy.
func TestStateStoreTwoInstancesCompete(t *testing.T) {
	ctx := context.Background()
	first, path := newStore(t)
	second := openStore(t, path)
	stores := []*sqlitestore.StateStore{first, second}
	const workers = 24

	t.Run("identifiers are unique", func(t *testing.T) {
		numbers := make(chan int, workers*5)
		failures := make(chan error, workers*5)
		group := sync.WaitGroup{}
		for worker := 0; worker < workers; worker++ {
			group.Add(1)
			go func(store *sqlitestore.StateStore) {
				defer group.Done()
				for round := 0; round < 5; round++ {
					number, err := store.NextIdentifier(ctx, "shared")
					if err != nil {
						failures <- err
						return
					}
					numbers <- number
				}
			}(stores[worker%2])
		}
		group.Wait()
		close(numbers)
		close(failures)
		for err := range failures {
			t.Fatalf("a concurrent identifier failed: %v", err)
		}
		seen := map[int]bool{}
		for number := range numbers {
			if seen[number] {
				t.Fatalf("the identifier %d was given twice", number)
			}
			seen[number] = true
		}
		if len(seen) != workers*5 {
			t.Fatalf("expected %d identifiers, got %d", workers*5, len(seen))
		}
	})

	t.Run("one owner wins a task", func(t *testing.T) {
		outcomes := make(chan error, workers)
		group := sync.WaitGroup{}
		for worker := 0; worker < workers; worker++ {
			group.Add(1)
			go func(worker int) {
				defer group.Done()
				outcomes <- stores[worker%2].AcquireLease(ctx, entities.Lease{Demand: demandOne, Task: "TASK-RACE", Owner: fmt.Sprintf("agent-%d", worker), AcquiredAt: instantOne, ExpiresAt: instantTwo})
			}(worker)
		}
		group.Wait()
		close(outcomes)
		winners := 0
		for err := range outcomes {
			if err == nil {
				winners++
				continue
			}
			if !domainerrors.Is(err, domainerrors.LeaseHeld) {
				t.Fatalf("a loser must find the lease held, got %v", err)
			}
		}
		if winners != 1 {
			t.Fatalf("exactly one owner wins the task, got %d", winners)
		}
	})

	t.Run("one writer wins a transition", func(t *testing.T) {
		for round := 0; round < 20; round++ {
			id := fmt.Sprintf("TASK-%03d", round)
			outcomes := make(chan error, 2)
			group := sync.WaitGroup{}
			for _, store := range stores {
				group.Add(1)
				go func(store *sqlitestore.StateStore) {
					defer group.Done()
					outcomes <- store.Transition(ctx, entities.StateChange{Entity: entityTask, Scope: "DEMAND-RACE", ID: id, From: "", To: "pending", Transition: "create", Actor: "agent", At: instantOne})
				}(store)
			}
			group.Wait()
			close(outcomes)
			winners := 0
			for err := range outcomes {
				if err == nil {
					winners++
					continue
				}
				if !domainerrors.Is(err, domainerrors.StateConflict) {
					t.Fatalf("round %d: the loser must see a state conflict, got %v", round, err)
				}
			}
			if winners != 1 {
				t.Fatalf("round %d: exactly one writer wins, got %d", round, winners)
			}
			history, _ := first.History(ctx, entityTask, "DEMAND-RACE", id)
			if len(history) != 1 {
				t.Fatalf("round %d: the history has one change, got %d", round, len(history))
			}
		}
	})

	t.Run("independent writers all succeed", func(t *testing.T) {
		failures := make(chan error, workers)
		group := sync.WaitGroup{}
		for worker := 0; worker < workers; worker++ {
			group.Add(1)
			go func(worker int) {
				defer group.Done()
				store := stores[worker%2]
				id := fmt.Sprintf("TASK-W%02d", worker)
				for _, change := range [][2]string{{"", "pending"}, {"pending", "ready"}, {"ready", "implementing"}} {
					if err := store.Transition(ctx, entities.StateChange{Entity: entityTask, Scope: "DEMAND-BUSY", ID: id, From: change[0], To: change[1], Transition: "step", Actor: "agent", At: instantOne}); err != nil {
						failures <- fmt.Errorf("%s %s to %s: %w", id, change[0], change[1], err)
						return
					}
					if _, err := store.RecordEvidence(ctx, entities.Evidence{Demand: "DEMAND-BUSY", Task: id, Type: "command", Status: "passed", Revision: "tree"}); err != nil {
						failures <- err
						return
					}
				}
			}(worker)
		}
		group.Wait()
		close(failures)
		for err := range failures {
			t.Fatalf("a writer on its own task must not fail: %v", err)
		}
		states, err := second.States(ctx, entityTask, "DEMAND-BUSY")
		if err != nil || len(states) != workers {
			t.Fatalf("every task was recorded, got %d (%v)", len(states), err)
		}
		records, _ := first.Evidence(ctx, entities.EvidenceQuery{Demand: "DEMAND-BUSY"})
		unique := map[string]bool{}
		for _, record := range records {
			unique[record.ID] = true
		}
		if len(records) != workers*3 || len(unique) != workers*3 {
			t.Fatalf("every evidence has its own identifier, got %d records and %d identifiers", len(records), len(unique))
		}
	})
}

func TestStateStoreSurvivesReopening(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "asdd.db")
	first := sqlitestore.NewStateStore(path)
	if err := first.Transition(ctx, move("", "pending")); err != nil {
		t.Fatalf("transition: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	second := openStore(t, path)
	if state, found, err := second.State(ctx, entityTask, demandOne, "TASK-001"); err != nil || !found || state != "pending" {
		t.Fatalf("the state survives the process: %q found=%v err=%v", state, found, err)
	}
	if err := sqlitestore.NewStateStore(filepath.Join(t.TempDir(), "never-opened.db")).Close(); err != nil {
		t.Fatalf("closing a store that never opened is not an error: %v", err)
	}
}

// The database must be the file the runtime was told to use, whatever characters the
// project directory has in its name.
func TestStateStoreOddDirectoryNames(t *testing.T) {
	for _, name := range []string{"with space", "hash#tag", "question?mark", "percent%41encoded", "ampersand&equals=x"} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			directory := filepath.Join(t.TempDir(), name, ".sdd", "state")
			path := filepath.Join(directory, "asdd.db")
			store := openStore(t, path)
			if err := store.SetSetting(ctx, "probe", name); err != nil {
				t.Fatalf("write through the store: %v", err)
			}
			if _, err := os.Stat(path); err != nil {
				t.Fatalf("the database is not where the runtime was told to keep it: %v", err)
			}
			reopened := openStore(t, path)
			if value, found, err := reopened.Setting(ctx, "probe"); err != nil || !found || value != name {
				t.Fatalf("the value must be read back from the same file: %q found=%v err=%v", value, found, err)
			}
		})
	}
}

func TestStateStoreUnavailable(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("a file where a directory is needed"), 0o600); err != nil {
		t.Fatalf("prepare: %v", err)
	}
	store := sqlitestore.NewStateStore(filepath.Join(blocker, "state", "asdd.db"))
	_, _, err := store.Setting(context.Background(), "anything")
	if !domainerrors.Is(err, domainerrors.StateStoreUnavailable) {
		t.Fatalf("a store that cannot be opened is unavailable, got %v", err)
	}
	if store.Close() != nil {
		t.Fatal("closing a store that failed to open is not an error")
	}
}
