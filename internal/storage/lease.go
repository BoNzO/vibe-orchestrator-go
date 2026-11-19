package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Lease is the single active execution claim on a task.
type Lease struct {
	TaskID     string
	Token      int64
	AttemptID  string
	Owner      string
	AcquiredAt string
	ExpiresAt  string
	ReleasedAt string
}

func parseLeaseTime(s string) (time.Time, error) {
	return time.Parse(time.RFC3339Nano, s)
}

// leaseExpired reports whether now is past the lease expiry.
// Unparseable timestamps are treated as expired so a corrupt lease can
// never block recovery forever; the takeover is still audited.
func leaseExpired(expiresAt string, now time.Time) bool {
	exp, err := parseLeaseTime(expiresAt)
	if err != nil {
		return true
	}
	return !now.Before(exp)
}

// AcquireLease claims the task for attemptID, or takes over when the
// previous lease was released or expired. Fencing is enforced on the
// token: it must be strictly greater than the stored token, so a stale
// worker holding an old token can never commit over a newer attempt.
// Call inside the same transaction as the attempt creation.
func (db *DB) AcquireLease(ctx context.Context, conn Conn, taskID, attemptID, owner string, token int64, ttl time.Duration) error {
	now := db.clock.Now().UTC()
	var task string
	var curToken int64
	var curAttempt, acquired, expires string
	var released sql.NullString
	err := conn.QueryRowContext(ctx,
		`SELECT task_id, token, attempt_id, acquired_at, expires_at, released_at
		 FROM leases WHERE task_id = ?`, taskID).
		Scan(&task, &curToken, &curAttempt, &acquired, &expires, &released)
	switch {
	case err == sql.ErrNoRows:
		_, err := conn.ExecContext(ctx,
			`INSERT INTO leases(task_id, token, attempt_id, owner, acquired_at, expires_at, released_at)
			 VALUES(?, ?, ?, ?, ?, ?, NULL)`,
			taskID, token, attemptID, owner, db.now(), now.Add(ttl).UTC().Format(time.RFC3339Nano))
		if err != nil {
			return fmt.Errorf("storage: acquire lease: %w", err)
		}
		return nil
	case err != nil:
		return fmt.Errorf("storage: read lease: %w", err)
	}
	if released.Valid || leaseExpired(expires, now) {
		if token <= curToken {
			return fmt.Errorf("%w: stored token %d, got %d", ErrLeaseMismatch, curToken, token)
		}
		// Compare-and-swap on the stored token: without it, two processes
		// could read the same released lease and both take it over. The
		// single-process engine serializes through one connection, but the
		// store must not depend on that.
		res, err := conn.ExecContext(ctx,
			`UPDATE leases SET token = ?, attempt_id = ?, owner = ?,
			 acquired_at = ?, expires_at = ?, released_at = NULL
			 WHERE task_id = ? AND token = ?`,
			token, attemptID, owner, db.now(), now.Add(ttl).UTC().Format(time.RFC3339Nano),
			taskID, curToken)
		if err != nil {
			return fmt.Errorf("storage: retake lease: %w", err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("storage: retake lease: %w", err)
		}
		if n == 0 {
			return fmt.Errorf("%w: lease changed concurrently", ErrLeaseMismatch)
		}
		return nil
	}
	return ErrLeaseHeld
}

// ReleaseLease frees the lease only when the token matches. A worker with
// a stale token fails instead of silently releasing a newer attempt.
func (db *DB) ReleaseLease(ctx context.Context, conn Conn, taskID string, token int64) error {
	res, err := conn.ExecContext(ctx,
		`UPDATE leases SET released_at = ? WHERE task_id = ? AND token = ? AND released_at IS NULL`,
		db.now(), taskID, token)
	if err != nil {
		return fmt.Errorf("storage: release lease: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("storage: release lease: %w", err)
	}
	if n == 0 {
		return ErrLeaseMismatch
	}
	return nil
}

// CheckLease verifies that attemptID still owns the lease with token.
func (db *DB) CheckLease(ctx context.Context, conn Conn, taskID, attemptID string, token int64) error {
	var curAttempt string
	var curToken int64
	var released sql.NullString
	err := conn.QueryRowContext(ctx,
		`SELECT attempt_id, token, released_at FROM leases WHERE task_id = ?`,
		taskID).Scan(&curAttempt, &curToken, &released)
	if err == sql.ErrNoRows {
		return ErrLeaseMismatch
	}
	if err != nil {
		return fmt.Errorf("storage: check lease: %w", err)
	}
	if released.Valid || curAttempt != attemptID || curToken != token {
		return ErrLeaseMismatch
	}
	return nil
}

// GetLease loads the current lease of a task for crash reconciliation.
// Recovery needs the fencing token to release a dead attempt's claim
// without touching a newer attempt that took over meanwhile.
func (db *DB) GetLease(ctx context.Context, conn Conn, taskID string) (Lease, error) {
	var l Lease
	err := conn.QueryRowContext(ctx,
		`SELECT task_id, token, attempt_id, owner, acquired_at, expires_at,
		        COALESCE(released_at, '') FROM leases WHERE task_id = ?`,
		taskID).
		Scan(&l.TaskID, &l.Token, &l.AttemptID, &l.Owner,
			&l.AcquiredAt, &l.ExpiresAt, &l.ReleasedAt)
	if err == sql.ErrNoRows {
		return l, ErrNotFound
	}
	if err != nil {
		return l, fmt.Errorf("storage: get lease: %w", err)
	}
	return l, nil
}
