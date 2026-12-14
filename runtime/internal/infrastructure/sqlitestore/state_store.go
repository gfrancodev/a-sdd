// Package sqlitestore keeps the authoritative state of a project in a SQLite database.
package sqlitestore

import (
	"context"
	"database/sql"
	stderrors "errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"

	// The pure Go SQLite driver registers itself as "sqlite".
	_ "modernc.org/sqlite"
)

const (
	driverName          = "sqlite"
	connectionOptions   = "?_txlock=immediate&_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=synchronous(NORMAL)"
	directoryPermission = 0o755
	evidencePrefix      = "EV-"
	evidenceSequence    = "evidence"
	scopeSeparator      = "\n"
)

var migrations = []string{
	`CREATE TABLE IF NOT EXISTS entity_state (entity TEXT NOT NULL, scope TEXT NOT NULL, id TEXT NOT NULL, state TEXT NOT NULL, updated_at TEXT NOT NULL, PRIMARY KEY (entity, scope, id))`,
	`CREATE TABLE IF NOT EXISTS transition_log (sequence INTEGER PRIMARY KEY AUTOINCREMENT, entity TEXT NOT NULL, scope TEXT NOT NULL, id TEXT NOT NULL, from_state TEXT NOT NULL, to_state TEXT NOT NULL, transition TEXT NOT NULL, actor TEXT NOT NULL, at TEXT NOT NULL)`,
	`CREATE INDEX IF NOT EXISTS transition_log_entity ON transition_log (entity, scope, id)`,
	`CREATE TABLE IF NOT EXISTS event_log (sequence INTEGER PRIMARY KEY AUTOINCREMENT, event TEXT NOT NULL, demand TEXT NOT NULL, task TEXT NOT NULL, payload TEXT NOT NULL, at TEXT NOT NULL)`,
	`CREATE INDEX IF NOT EXISTS event_log_demand ON event_log (demand, sequence)`,
	`CREATE TABLE IF NOT EXISTS evidence (sequence INTEGER PRIMARY KEY AUTOINCREMENT, id TEXT NOT NULL UNIQUE, demand TEXT NOT NULL, task TEXT NOT NULL, type TEXT NOT NULL, status TEXT NOT NULL, event TEXT NOT NULL, hook TEXT NOT NULL, capability TEXT NOT NULL, subject TEXT NOT NULL, authority TEXT NOT NULL, command TEXT NOT NULL, exit_code INTEGER NOT NULL, attempt INTEGER NOT NULL, started_at TEXT NOT NULL, duration_ms INTEGER NOT NULL, revision TEXT NOT NULL, tree_state TEXT NOT NULL, output TEXT NOT NULL, digest TEXT NOT NULL, summary TEXT NOT NULL, blocking INTEGER NOT NULL)`,
	`CREATE INDEX IF NOT EXISTS evidence_demand ON evidence (demand, task, sequence)`,
	`CREATE TABLE IF NOT EXISTS lease (demand TEXT NOT NULL, task TEXT NOT NULL, owner TEXT NOT NULL, write_scope TEXT NOT NULL, acquired_at TEXT NOT NULL, expires_at TEXT NOT NULL, PRIMARY KEY (demand, task))`,
	`CREATE TABLE IF NOT EXISTS counter (name TEXT PRIMARY KEY, value INTEGER NOT NULL)`,
	`CREATE TABLE IF NOT EXISTS setting (name TEXT PRIMARY KEY, value TEXT NOT NULL)`,
}

// uniformResourcePath keeps as part of the file name the characters a file locator gives a meaning to.
var uniformResourcePath = strings.NewReplacer("%", "%25", "?", "%3f", "#", "%23")

// StateStore implements the state store over SQLite. The database is opened on first use.
type StateStore struct {
	path     string
	database *sql.DB
}

// NewStateStore creates a store for the database at the given path.
func NewStateStore(path string) *StateStore {
	return &StateStore{path: path}
}

// State returns the state of an entity.
func (s *StateStore) State(ctx context.Context, entity string, scope string, id string) (string, bool, error) {
	database, err := s.open(ctx)
	if err != nil {
		return "", false, err
	}
	var state string
	err = database.QueryRowContext(ctx, `SELECT state FROM entity_state WHERE entity = ? AND scope = ? AND id = ?`, entity, scope, id).Scan(&state)
	if stderrors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return state, err == nil, unavailable(err)
}

// States returns the state of every entity of a kind inside a scope.
func (s *StateStore) States(ctx context.Context, entity string, scope string) (map[string]string, error) {
	database, err := s.open(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := database.QueryContext(ctx, `SELECT id, state FROM entity_state WHERE entity = ? AND scope = ?`, entity, scope)
	if err != nil {
		return nil, unavailable(err)
	}
	defer rows.Close()
	states := map[string]string{}
	for rows.Next() {
		var id, state string
		if err := rows.Scan(&id, &state); err != nil {
			return nil, unavailable(err)
		}
		states[id] = state
	}
	return states, unavailable(rows.Err())
}

// Transition records a state change when the stored state is the expected one.
func (s *StateStore) Transition(ctx context.Context, change entities.StateChange) error {
	database, err := s.open(ctx)
	if err != nil {
		return err
	}
	transaction, err := database.BeginTx(ctx, nil)
	if err != nil {
		return unavailable(err)
	}
	defer func() { _ = transaction.Rollback() }()
	var current string
	err = transaction.QueryRowContext(ctx, `SELECT state FROM entity_state WHERE entity = ? AND scope = ? AND id = ?`, change.Entity, change.Scope, change.ID).Scan(&current)
	if err != nil && !stderrors.Is(err, sql.ErrNoRows) {
		return unavailable(err)
	}
	if current != change.From {
		return domainerrors.New(domainerrors.StateConflict, fmt.Sprintf("%s %s is %q, expected %q", change.Entity, change.ID, current, change.From))
	}
	if _, err := transaction.ExecContext(ctx, `INSERT INTO entity_state (entity, scope, id, state, updated_at) VALUES (?, ?, ?, ?, ?) ON CONFLICT (entity, scope, id) DO UPDATE SET state = excluded.state, updated_at = excluded.updated_at`, change.Entity, change.Scope, change.ID, change.To, change.At); err != nil {
		return unavailable(err)
	}
	if _, err := transaction.ExecContext(ctx, `INSERT INTO transition_log (entity, scope, id, from_state, to_state, transition, actor, at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, change.Entity, change.Scope, change.ID, change.From, change.To, change.Transition, change.Actor, change.At); err != nil {
		return unavailable(err)
	}
	return unavailable(transaction.Commit())
}

// History returns the recorded state changes of an entity.
func (s *StateStore) History(ctx context.Context, entity string, scope string, id string) ([]entities.StateChange, error) {
	database, err := s.open(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := database.QueryContext(ctx, `SELECT from_state, to_state, transition, actor, at FROM transition_log WHERE entity = ? AND scope = ? AND id = ? ORDER BY sequence`, entity, scope, id)
	if err != nil {
		return nil, unavailable(err)
	}
	defer rows.Close()
	history := []entities.StateChange{}
	for rows.Next() {
		change := entities.StateChange{Entity: entity, Scope: scope, ID: id}
		if err := rows.Scan(&change.From, &change.To, &change.Transition, &change.Actor, &change.At); err != nil {
			return nil, unavailable(err)
		}
		history = append(history, change)
	}
	return history, unavailable(rows.Err())
}

// Transitions returns the most recent state changes, newest first. Tasks keep their demand in
// the scope and a demand is its own identifier, so both are matched.
func (s *StateStore) Transitions(ctx context.Context, demand string, limit int) ([]entities.StateChange, error) {
	database, err := s.open(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := database.QueryContext(ctx, `SELECT sequence, entity, scope, id, from_state, to_state, transition, actor, at FROM transition_log WHERE (? = '' OR scope = ? OR (scope = '' AND id = ?)) ORDER BY sequence DESC LIMIT ?`, demand, demand, demand, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	defer rows.Close()
	changes := []entities.StateChange{}
	for rows.Next() {
		change := entities.StateChange{}
		if err := rows.Scan(&change.Sequence, &change.Entity, &change.Scope, &change.ID, &change.From, &change.To, &change.Transition, &change.Actor, &change.At); err != nil {
			return nil, unavailable(err)
		}
		changes = append(changes, change)
	}
	return changes, unavailable(rows.Err())
}

// NextIdentifier returns the next number of a named sequence.
func (s *StateStore) NextIdentifier(ctx context.Context, sequence string) (int, error) {
	database, err := s.open(ctx)
	if err != nil {
		return 0, err
	}
	var value int
	err = database.QueryRowContext(ctx, `INSERT INTO counter (name, value) VALUES (?, 1) ON CONFLICT (name) DO UPDATE SET value = value + 1 RETURNING value`, sequence).Scan(&value)
	return value, unavailable(err)
}

// Setting reads a named value of the project.
func (s *StateStore) Setting(ctx context.Context, name string) (string, bool, error) {
	database, err := s.open(ctx)
	if err != nil {
		return "", false, err
	}
	var value string
	err = database.QueryRowContext(ctx, `SELECT value FROM setting WHERE name = ?`, name).Scan(&value)
	if stderrors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return value, err == nil, unavailable(err)
}

// SetSetting stores a named value of the project.
func (s *StateStore) SetSetting(ctx context.Context, name string, value string) error {
	database, err := s.open(ctx)
	if err != nil {
		return err
	}
	_, err = database.ExecContext(ctx, `INSERT INTO setting (name, value) VALUES (?, ?) ON CONFLICT (name) DO UPDATE SET value = excluded.value`, name, value)
	return unavailable(err)
}

// RecordEvent appends a lifecycle event.
func (s *StateStore) RecordEvent(ctx context.Context, event entities.EventRecord) error {
	database, err := s.open(ctx)
	if err != nil {
		return err
	}
	_, err = database.ExecContext(ctx, `INSERT INTO event_log (event, demand, task, payload, at) VALUES (?, ?, ?, ?, ?)`, event.Event, event.Demand, event.Task, event.Payload, event.At)
	return unavailable(err)
}

// Events returns the most recent events of a demand, newest first.
func (s *StateStore) Events(ctx context.Context, demand string, limit int) ([]entities.EventRecord, error) {
	database, err := s.open(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := database.QueryContext(ctx, `SELECT sequence, event, demand, task, payload, at FROM event_log WHERE (? = '' OR demand = ?) ORDER BY sequence DESC LIMIT ?`, demand, demand, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	defer rows.Close()
	events := []entities.EventRecord{}
	for rows.Next() {
		var event entities.EventRecord
		if err := rows.Scan(&event.Sequence, &event.Event, &event.Demand, &event.Task, &event.Payload, &event.At); err != nil {
			return nil, unavailable(err)
		}
		events = append(events, event)
	}
	return events, unavailable(rows.Err())
}

// RecordEvidence stores evidence and returns it with its identifier.
func (s *StateStore) RecordEvidence(ctx context.Context, evidence entities.Evidence) (entities.Evidence, error) {
	database, err := s.open(ctx)
	if err != nil {
		return evidence, err
	}
	number, err := s.NextIdentifier(ctx, evidenceSequence)
	if err != nil {
		return evidence, err
	}
	evidence.ID = fmt.Sprintf("%s%06d", evidencePrefix, number)
	_, err = database.ExecContext(ctx, `INSERT INTO evidence (id, demand, task, type, status, event, hook, capability, subject, authority, command, exit_code, attempt, started_at, duration_ms, revision, tree_state, output, digest, summary, blocking) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		evidence.ID, evidence.Demand, evidence.Task, evidence.Type, evidence.Status, evidence.Event, evidence.Hook, evidence.Capability, evidence.Subject, evidence.Authority, strings.Join(evidence.Command, scopeSeparator), evidence.ExitCode, evidence.Attempt, evidence.StartedAt, evidence.DurationMS, evidence.Revision, evidence.TreeState, evidence.Output, evidence.Digest, evidence.Summary, evidence.Blocking)
	return evidence, unavailable(err)
}

// Evidence returns the records that match a query, newest first.
func (s *StateStore) Evidence(ctx context.Context, query entities.EvidenceQuery) ([]entities.Evidence, error) {
	database, err := s.open(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := database.QueryContext(ctx, `SELECT id, demand, task, type, status, event, hook, capability, subject, authority, command, exit_code, attempt, started_at, duration_ms, revision, tree_state, output, digest, summary, blocking FROM evidence
		WHERE (?1 = '' OR demand = ?1) AND (?2 = '' OR task = ?2) AND (?3 = '' OR event = ?3) AND (?4 = '' OR hook = ?4) AND (?5 = '' OR capability = ?5) AND (?6 = '' OR subject = ?6) AND (?7 = '' OR type = ?7) AND (?8 = '' OR revision = ?8)
		ORDER BY sequence DESC`, query.Demand, query.Task, query.Event, query.Hook, query.Capability, query.Subject, query.Type, query.Revision)
	if err != nil {
		return nil, unavailable(err)
	}
	defer rows.Close()
	records := []entities.Evidence{}
	for rows.Next() {
		var record entities.Evidence
		var command string
		if err := rows.Scan(&record.ID, &record.Demand, &record.Task, &record.Type, &record.Status, &record.Event, &record.Hook, &record.Capability, &record.Subject, &record.Authority, &command, &record.ExitCode, &record.Attempt, &record.StartedAt, &record.DurationMS, &record.Revision, &record.TreeState, &record.Output, &record.Digest, &record.Summary, &record.Blocking); err != nil {
			return nil, unavailable(err)
		}
		record.Command = splitList(command)
		records = append(records, record)
	}
	return records, unavailable(rows.Err())
}

// AcquireLease gives a task to an owner, failing when another owner holds it.
func (s *StateStore) AcquireLease(ctx context.Context, lease entities.Lease) error {
	database, err := s.open(ctx)
	if err != nil {
		return err
	}
	result, err := database.ExecContext(ctx, `INSERT INTO lease (demand, task, owner, write_scope, acquired_at, expires_at) VALUES (?1, ?2, ?3, ?4, ?5, ?6)
		ON CONFLICT (demand, task) DO UPDATE SET owner = excluded.owner, write_scope = excluded.write_scope, acquired_at = excluded.acquired_at, expires_at = excluded.expires_at
		WHERE lease.owner = excluded.owner OR lease.expires_at < excluded.acquired_at`, lease.Demand, lease.Task, lease.Owner, strings.Join(lease.WriteScope, scopeSeparator), lease.AcquiredAt, lease.ExpiresAt)
	if err != nil {
		return unavailable(err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return unavailable(err)
	}
	if affected == 0 {
		return domainerrors.New(domainerrors.LeaseHeld, lease.Task)
	}
	return nil
}

// ReleaseLease frees a task.
func (s *StateStore) ReleaseLease(ctx context.Context, demand string, task string) error {
	database, err := s.open(ctx)
	if err != nil {
		return err
	}
	_, err = database.ExecContext(ctx, `DELETE FROM lease WHERE demand = ? AND task = ?`, demand, task)
	return unavailable(err)
}

// Leases returns the active leases.
func (s *StateStore) Leases(ctx context.Context, demand string) ([]entities.Lease, error) {
	database, err := s.open(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := database.QueryContext(ctx, `SELECT demand, task, owner, write_scope, acquired_at, expires_at FROM lease WHERE (? = '' OR demand = ?) ORDER BY acquired_at`, demand, demand)
	if err != nil {
		return nil, unavailable(err)
	}
	defer rows.Close()
	leases := []entities.Lease{}
	for rows.Next() {
		var lease entities.Lease
		var scope string
		if err := rows.Scan(&lease.Demand, &lease.Task, &lease.Owner, &scope, &lease.AcquiredAt, &lease.ExpiresAt); err != nil {
			return nil, unavailable(err)
		}
		lease.WriteScope = splitList(scope)
		leases = append(leases, lease)
	}
	return leases, unavailable(rows.Err())
}

// Close releases the database.
func (s *StateStore) Close() error {
	if s.database == nil {
		return nil
	}
	return s.database.Close()
}

func (s *StateStore) open(ctx context.Context) (*sql.DB, error) {
	if s.database != nil {
		return s.database, nil
	}
	if err := os.MkdirAll(filepath.Dir(s.path), directoryPermission); err != nil {
		return nil, domainerrors.Wrap(domainerrors.StateStoreUnavailable, err, s.path)
	}
	database, err := sql.Open(driverName, "file:"+uniformResourcePath.Replace(filepath.ToSlash(s.path))+connectionOptions)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.StateStoreUnavailable, err, s.path)
	}
	database.SetMaxOpenConns(1)
	for _, statement := range migrations {
		if _, err := database.ExecContext(ctx, statement); err != nil {
			_ = database.Close()
			return nil, domainerrors.Wrap(domainerrors.StateStoreUnavailable, err, s.path)
		}
	}
	s.database = database
	return database, nil
}

func unavailable(err error) error {
	if err == nil {
		return nil
	}
	return domainerrors.Wrap(domainerrors.StateStoreUnavailable, err, err.Error())
}

func splitList(value string) []string {
	if value == "" {
		return nil
	}
	return strings.Split(value, scopeSeparator)
}
