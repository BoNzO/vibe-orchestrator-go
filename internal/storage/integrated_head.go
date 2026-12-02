package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// IntegratedHeadRecord is the authorized integrated head and its execution repo.
type IntegratedHeadRecord struct {
	Commit    string
	Workspace string
}

// IntegratedHead returns the latest authorized integrated candidate for a run.
func (db *DB) IntegratedHead(ctx context.Context, conn Conn, runID string) (IntegratedHeadRecord, error) {
	var h IntegratedHeadRecord
	err := conn.QueryRowContext(ctx, `SELECT head_commit, workspace FROM run_integrated_heads WHERE run_id=?`, runID).Scan(&h.Commit, &h.Workspace)
	if errors.Is(err, sql.ErrNoRows) {
		return h, ErrNotFound
	}
	return h, err
}

// AdvanceIntegratedHead atomically advances the authorized integrated head from
// the expected task base. A missing row may be created only by the first valid
// approval. Conflicting advanced heads are rejected; the original baseline is
// never overwritten.
func (db *DB) AdvanceIntegratedHead(ctx context.Context, conn Conn, runID, expectedBase, candidate, workspace, taskID, attemptID, manifestID string) error {
	if runID == "" || expectedBase == "" || candidate == "" || workspace == "" || taskID == "" || attemptID == "" || manifestID == "" {
		return fmt.Errorf("storage: invalid integrated head identity")
	}
	var current string
	err := conn.QueryRowContext(ctx, `SELECT head_commit FROM run_integrated_heads WHERE run_id=?`, runID).Scan(&current)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		_, err = conn.ExecContext(ctx,
			`INSERT INTO run_integrated_heads(run_id, head_commit, base_commit, workspace, task_id, attempt_id, manifest_id, updated_at)
			 VALUES(?,?,?,?,?,?,?,?)`, runID, candidate, expectedBase, workspace, taskID, attemptID, manifestID, db.now())
		return err
	case err != nil:
		return err
	case current != expectedBase:
		return ErrIntentConflict
	}
	res, err := conn.ExecContext(ctx,
		`UPDATE run_integrated_heads SET head_commit=?, base_commit=?, workspace=?, task_id=?, attempt_id=?, manifest_id=?, updated_at=?
		 WHERE run_id=? AND head_commit=?`, candidate, expectedBase, workspace, taskID, attemptID, manifestID, db.now(), runID, expectedBase)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil || n != 1 {
		return ErrIntentConflict
	}
	return nil
}
