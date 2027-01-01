package sqlitejournal

import (
	"context"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// ReworkResult derives the predecessor on the authority, never from a guest
// path or a caller-selected ref. Only proven aborted launches may be skipped.
func (j Journal) ReworkResult(ctx context.Context, runID, intentID string) (storage.ExecutionResult, error) {
	var zero storage.ExecutionResult
	var attemptID string
	if err := j.DB.QueryRowContext(ctx, `SELECT c.attempt_id FROM execution_attempt_claims c
 JOIN execution_intents i ON i.id=c.intent_id AND i.run_id=c.run_id
 WHERE c.intent_id=? AND c.run_id=? AND i.phase='authorized'`, intentID, runID).Scan(&attemptID); err != nil {
		return zero, storage.ErrIntentConflict
	}
	a, err := j.DB.GetAttemptByID(ctx, j.DB, attemptID)
	if err != nil || a.RunID != runID || a.Status != "running" {
		return zero, storage.ErrIntentConflict
	}
	run, err := j.DB.GetRun(ctx, j.DB, runID)
	if err != nil {
		return zero, err
	}
	if !run.Hardened || a.N == 1 {
		return zero, nil
	}
	task, err := j.DB.GetTask(ctx, j.DB, a.TaskID)
	if run.Status != "running" || err != nil || task.RunID != runID || task.PlanVersionID == "" || task.PlanVersionID != run.PlanVersionID || task.AttemptCount != a.N || task.Status != "running" {
		return zero, storage.ErrIntentConflict
	}
	for n := a.N - 1; n > 0; n-- {
		prev, err := j.DB.GetAttempt(ctx, j.DB, task.ID, n)
		if err != nil || prev.RunID != runID {
			return zero, storage.ErrIntentConflict
		}
		var id, outcome string
		err = j.DB.QueryRowContext(ctx, `SELECT i.id,i.outcome FROM execution_attempt_claims c
 JOIN execution_intents i ON i.id=c.intent_id AND i.run_id=c.run_id
 WHERE c.attempt_id=? AND c.run_id=? AND i.phase='settled' AND i.evidence<>''
 AND NOT EXISTS(SELECT 1 FROM execution_incidents WHERE status='open')
 AND NOT EXISTS(SELECT 1 FROM execution_domain_incidents WHERE status='open')
 AND NOT EXISTS(SELECT 1 FROM execution_effects WHERE state<>'observed' AND intent_id=i.id)`, prev.ID, runID).Scan(&id, &outcome)
		if err != nil {
			return zero, storage.ErrIntentConflict
		}
		if prev.Status == "unknown" && outcome == "aborted" {
			continue
		}
		if prev.Status != "succeeded" || outcome != "completed" {
			return zero, storage.ErrIntentConflict
		}
		r, err := j.DB.GetExecutionResult(ctx, id)
		if err != nil || r.AttemptID != prev.ID || r.OutputHash != prev.OutputHash {
			return zero, storage.ErrIntentConflict
		}
		var count int
		err = j.DB.QueryRowContext(ctx, `SELECT count(*) FROM execution_intents i
 JOIN execution_effects c ON c.intent_id=i.id AND c.kind='candidate' AND c.resource=? AND c.identity=?
 JOIN execution_effects o ON o.intent_id=i.id AND o.kind='output' AND o.identity=?
 WHERE i.id=? AND i.evidence=? AND i.checkpoint_commit=COALESCE(
 (SELECT head_commit FROM run_integrated_heads WHERE run_id=i.run_id),
 (SELECT baseline FROM offline_run_scopes WHERE run_id=i.run_id))`, r.CandidateRef, r.CandidateCommit, r.OutputHash, id, r.Evidence).Scan(&count)
		if err != nil || count != 1 {
			return zero, storage.ErrIntentConflict
		}
		return r, nil
	}
	return zero, nil
}
