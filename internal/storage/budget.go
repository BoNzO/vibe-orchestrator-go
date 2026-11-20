package storage

import (
	"context"
	"database/sql"
	"fmt"
)

// Budget tracks run-level consumption caps.
type Budget struct {
	RunID            string
	MaxAttempts      int64
	MaxReplans       int64
	MaxWallSeconds   int64
	UsedInputTokens  int64
	UsedOutputTokens int64
	UsedCost         float64
	UpdatedAt        string
}

// CreateBudget initializes caps for a run.
func (db *DB) CreateBudget(ctx context.Context, conn Conn, b Budget) error {
	_, err := conn.ExecContext(ctx,
		`INSERT INTO budgets(run_id, max_attempts, max_replans, max_wall_seconds, updated_at)
		 VALUES(?, ?, ?, ?, ?)`,
		b.RunID, b.MaxAttempts, b.MaxReplans, b.MaxWallSeconds, db.now())
	if err != nil {
		return fmt.Errorf("storage: create budget: %w", err)
	}
	return nil
}

// AddUsage accumulates token and cost usage.
func (db *DB) AddUsage(ctx context.Context, conn Conn, runID string, inputTokens, outputTokens int64, cost float64) error {
	res, err := conn.ExecContext(ctx,
		`UPDATE budgets SET used_input_tokens = used_input_tokens + ?,
		 used_output_tokens = used_output_tokens + ?, used_cost = used_cost + ?,
		 updated_at = ? WHERE run_id = ?`,
		inputTokens, outputTokens, cost, db.now(), runID)
	if err != nil {
		return fmt.Errorf("storage: add usage: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("storage: add usage: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// BumpAttemptCap raises the run-level attempt cap, never lowers it:
// a replan that adds tasks must not inherit a cap computed for a
// smaller plan. Plans that shrink keep the higher cap: it is only an
// upper bound. A missing budget row is left alone (runs created before
// StartRun have no configured caps).
func (db *DB) BumpAttemptCap(ctx context.Context, conn Conn, runID string, cap int64) error {
	if cap <= 0 {
		return nil
	}
	res, err := conn.ExecContext(ctx,
		`UPDATE budgets SET max_attempts = CASE WHEN max_attempts > ? THEN max_attempts ELSE ? END, updated_at = ? WHERE run_id = ?`,
		cap, cap, db.now(), runID)
	if err != nil {
		return fmt.Errorf("storage: bump attempt cap: %w", err)
	}
	if _, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("storage: bump attempt cap: %w", err)
	}
	return nil
}

// GetBudget loads the budget of a run.
func (db *DB) GetBudget(ctx context.Context, conn Conn, runID string) (Budget, error) {
	var b Budget
	err := conn.QueryRowContext(ctx,
		`SELECT run_id, max_attempts, max_replans, max_wall_seconds,
		        used_input_tokens, used_output_tokens, used_cost, updated_at
		 FROM budgets WHERE run_id = ?`, runID).
		Scan(&b.RunID, &b.MaxAttempts, &b.MaxReplans, &b.MaxWallSeconds,
			&b.UsedInputTokens, &b.UsedOutputTokens, &b.UsedCost, &b.UpdatedAt)
	if err == sql.ErrNoRows {
		return b, ErrNotFound
	}
	if err != nil {
		return b, fmt.Errorf("storage: get budget: %w", err)
	}
	return b, nil
}
