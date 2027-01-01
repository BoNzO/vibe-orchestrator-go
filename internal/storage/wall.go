package storage

import (
	"context"
	"fmt"
	"time"
)

// WallSemanticsActiveV2 is the versioned cumulative active-time budget. Legacy
// rows (empty semantics) keep the historical created_at-based interpretation.
const WallSemanticsActiveV2 = "active-v2"

// AccountWall advances the cumulative active-time budget to now. While paused
// (a verified quiescent owner wait) no time is consumed; an unreadable or
// backwards timestamp fails closed instead of granting budget.
func (db *DB) AccountWall(ctx context.Context, conn Conn, runID string, now time.Time) (Budget, error) {
	b, err := db.GetBudget(ctx, conn, runID)
	if err == ErrNotFound {
		return Budget{}, nil
	}
	if err != nil {
		return Budget{}, err
	}
	if b.WallSemantics != WallSemanticsActiveV2 {
		return b, nil
	}
	accounted := now
	if b.WallAccountedAt != "" {
		parsed, err := time.Parse(time.RFC3339Nano, b.WallAccountedAt)
		if err != nil {
			return Budget{}, fmt.Errorf("storage: unreadable wall accounting timestamp: %w", err)
		}
		accounted = parsed
	}
	if now.Before(accounted) {
		return Budget{}, fmt.Errorf("storage: wall accounting clock moved backwards")
	}
	consumed := b.WallConsumedSeconds
	advanced := accounted
	if !b.WallPaused {
		whole := int64(now.Sub(accounted) / time.Second)
		consumed += whole
		advanced = accounted.Add(time.Duration(whole) * time.Second)
	}
	if _, err := conn.ExecContext(ctx, `UPDATE budgets SET wall_consumed_seconds=?,wall_accounted_at=?,updated_at=? WHERE run_id=?`, consumed, advanced.UTC().Format(time.RFC3339Nano), db.now(), runID); err != nil {
		return Budget{}, err
	}
	b.WallConsumedSeconds = consumed
	b.WallAccountedAt = advanced.UTC().Format(time.RFC3339Nano)
	return b, nil
}

// PauseWallBudget durably suspends wall consumption after the caller has
// established the quiescence required by the contract. The awaiting state
// alone is never sufficient: the caller passes the proof reason it verified.
func (db *DB) PauseWallBudget(ctx context.Context, runID, reason string) error {
	if reason == "" {
		return fmt.Errorf("storage: wall pause requires a quiescence proof")
	}
	return db.Transact(ctx, func(ctx context.Context, conn Conn) error {
		b, err := db.AccountWall(ctx, conn, runID, db.Now())
		if err != nil {
			return err
		}
		if b.WallSemantics != WallSemanticsActiveV2 || b.WallPaused {
			return nil
		}
		now := db.Now().UTC().Format(time.RFC3339Nano)
		if _, err := conn.ExecContext(ctx, `UPDATE budgets SET wall_paused=1,wall_accounted_at=?,updated_at=? WHERE run_id=?`, now, db.now(), runID); err != nil {
			return err
		}
		run, err := db.GetRun(ctx, conn, runID)
		if err != nil {
			return err
		}
		calendar := int64(0)
		if created, err := time.Parse(time.RFC3339Nano, run.CreatedAt); err == nil {
			calendar = int64(db.Now().Sub(created) / time.Second)
		}
		payload := fmt.Sprintf(`{"reason":%q,"wall_consumed_seconds":%d,"calendar_seconds":%d}`, reason, b.WallConsumedSeconds, calendar)
		return db.AppendEvent(ctx, conn, runID, "", "run.wall_paused", "orchestrator", payload, "wall")
	})
}

// ResumeWall starts consuming again without renewing the consumed total.
func (db *DB) ResumeWall(ctx context.Context, conn Conn, runID string) error {
	b, err := db.AccountWall(ctx, conn, runID, db.Now())
	if err != nil {
		return err
	}
	if b.WallSemantics != WallSemanticsActiveV2 || !b.WallPaused {
		return nil
	}
	_, err = conn.ExecContext(ctx, `UPDATE budgets SET wall_paused=0,wall_accounted_at=?,updated_at=? WHERE run_id=?`, db.Now().UTC().Format(time.RFC3339Nano), db.now(), runID)
	return err
}
