package storage

import (
	"context"
	"database/sql"
	"fmt"
)

// Budget tracks run-level consumption caps.
type Budget struct {
	RunID               string
	MaxAttempts         int64
	MaxReplans          int64
	MaxWallSeconds      int64
	UsedInputTokens     int64
	UsedOutputTokens    int64
	UsedCost            float64
	MaxInputTokens      int64
	MaxOutputTokens     int64
	MaxCostUSD          float64
	RecoveryReserveUSD  float64
	UnknownRequests     int64
	WallSemantics       string
	WallConsumedSeconds int64
	WallAccountedAt     string
	WallPaused          bool
	UpdatedAt           string
}

// CreateBudget initializes caps for a run.
func (db *DB) CreateBudget(ctx context.Context, conn Conn, b Budget) error {
	_, err := conn.ExecContext(ctx,
		`INSERT INTO budgets(run_id, max_attempts, max_replans, max_wall_seconds, wall_semantics, wall_consumed_seconds, wall_accounted_at, wall_paused, updated_at)
		 VALUES(?, ?, ?, ?, ?, 0, ?, 0, ?)`,
		b.RunID, b.MaxAttempts, b.MaxReplans, b.MaxWallSeconds, b.WallSemantics, db.now(), db.now())
	if err != nil {
		return fmt.Errorf("storage: create budget: %w", err)
	}
	_, err = conn.ExecContext(ctx,
		`INSERT INTO run_budget_caps(run_id, max_input_tokens, max_output_tokens, max_cost_usd, recovery_reserve_usd)
		 VALUES(?, ?, ?, ?, ?) ON CONFLICT(run_id) DO NOTHING`,
		b.RunID, b.MaxInputTokens, b.MaxOutputTokens, b.MaxCostUSD, b.RecoveryReserveUSD)
	if err != nil {
		return fmt.Errorf("storage: create budget caps: %w", err)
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
		`SELECT b.run_id, b.max_attempts, b.max_replans, b.max_wall_seconds,
		        b.used_input_tokens, b.used_output_tokens, b.used_cost,
		        COALESCE(c.max_input_tokens,0), COALESCE(c.max_output_tokens,0),
		        COALESCE(c.max_cost_usd,0), COALESCE(c.recovery_reserve_usd,0),
		        COALESCE(c.unknown_requests,0), b.updated_at,
		        b.wall_semantics, b.wall_consumed_seconds, b.wall_accounted_at, b.wall_paused
		 FROM budgets b LEFT JOIN run_budget_caps c ON c.run_id=b.run_id WHERE b.run_id = ?`, runID).
		Scan(&b.RunID, &b.MaxAttempts, &b.MaxReplans, &b.MaxWallSeconds,
			&b.UsedInputTokens, &b.UsedOutputTokens, &b.UsedCost,
			&b.MaxInputTokens, &b.MaxOutputTokens, &b.MaxCostUSD, &b.RecoveryReserveUSD, &b.UnknownRequests, &b.UpdatedAt,
			&b.WallSemantics, &b.WallConsumedSeconds, &b.WallAccountedAt, &b.WallPaused)
	if err == sql.ErrNoRows {
		return b, ErrNotFound
	}
	if err != nil {
		return b, fmt.Errorf("storage: get budget: %w", err)
	}
	return b, nil
}
