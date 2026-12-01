package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Event is one append-only audit record.
type Event struct {
	ID            int64
	RunID         string
	TaskID        string
	Type          string
	Actor         string
	Payload       string
	CorrelationID string
	CreatedAt     string
}

// AppendEvent inserts an audit record. Callers pass already-redacted
// payloads; the store never sees secrets. The events table rejects
// UPDATE and DELETE via triggers (see migrations).
func (db *DB) AppendEvent(ctx context.Context, conn Conn, runID, taskID, typ, actor, payload, correlationID string) error {
	_, err := conn.ExecContext(ctx,
		`INSERT INTO events(run_id, task_id, type, actor, payload_json, correlation_id, created_at)
		 VALUES(?, NULLIF(?, ''), ?, ?, ?, ?, ?)`,
		runID, taskID, typ, actor, payload, correlationID, db.now())
	if err != nil {
		return fmt.Errorf("storage: append event: %w", err)
	}
	return nil
}

// ListEvents returns the audit trail of a run in insertion order.
func (db *DB) ListEvents(ctx context.Context, conn Conn, runID string, limit int) ([]Event, error) {
	return db.ListEventsAfter(ctx, conn, runID, 0, limit)
}

// ListEventsAfter returns a page of events after the global event ID.
// The cursor is applied in SQL so long-running streams can reach events
// beyond the first page without repeatedly reading the full history.
func (db *DB) ListEventsAfter(ctx context.Context, conn Conn, runID string, after int64, limit int) ([]Event, error) {
	if limit <= 0 {
		limit = 1000
	}
	rows, err := conn.QueryContext(ctx,
		`SELECT id, run_id, COALESCE(task_id, ''), type, actor,
		        payload_json, correlation_id, created_at
		 FROM events WHERE run_id = ? AND id > ? ORDER BY id LIMIT ?`, runID, after, limit)
	if err != nil {
		return nil, fmt.Errorf("storage: list events: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []Event
	for rows.Next() {
		var e Event
		if err := rows.Scan(&e.ID, &e.RunID, &e.TaskID, &e.Type, &e.Actor,
			&e.Payload, &e.CorrelationID, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("storage: list events: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// LastEvent returns the most recent event of a run, or ErrNotFound.
func (db *DB) LastEvent(ctx context.Context, conn Conn, runID string) (Event, error) {
	var e Event
	err := conn.QueryRowContext(ctx,
		`SELECT id, run_id, COALESCE(task_id, ''), type, actor, payload_json, correlation_id, created_at
		 FROM events WHERE run_id = ? ORDER BY id DESC LIMIT 1`, runID).
		Scan(&e.ID, &e.RunID, &e.TaskID, &e.Type, &e.Actor, &e.Payload, &e.CorrelationID, &e.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return e, ErrNotFound
	}
	if err != nil {
		return e, fmt.Errorf("storage: last event: %w", err)
	}
	return e, nil
}

// CountEvents returns how many audit records a run has. Reports and
// dashboards need the number, not the history: loading a whole trail to
// call len() is O(events) per poll on long runs.
func (db *DB) CountEvents(ctx context.Context, conn Conn, runID string) (int, error) {
	var n int
	if err := conn.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM events WHERE run_id = ?`, runID).Scan(&n); err != nil {
		return 0, fmt.Errorf("storage: count events: %w", err)
	}
	return n, nil
}
