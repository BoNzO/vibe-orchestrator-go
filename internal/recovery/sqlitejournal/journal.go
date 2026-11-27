// Package sqlitejournal connects the recovery protocol to SQLite.
package sqlitejournal

import (
	"context"
	"errors"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/discovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// Result projects a settled result claim and checks its journal evidence.
func (j Journal) Result(ctx context.Context, id string) (discovery.Result, bool, error) {
	r, err := j.DB.GetExecutionResult(ctx, id)
	if errors.Is(err, storage.ErrNotFound) {
		return discovery.Result{}, false, nil
	}
	if err != nil {
		return discovery.Result{}, false, err
	}
	i, err := j.DB.GetExecutionIntent(ctx, id)
	if err != nil {
		return discovery.Result{}, false, err
	}
	if i.Phase != "settled" || (i.Outcome != "reconciled" && i.Outcome != "completed") || i.Evidence != r.Evidence {
		return discovery.Result{}, false, storage.ErrIntentConflict
	}
	return discovery.Result{IntentID: r.IntentID, CandidateRef: r.CandidateRef, CandidateCommit: r.CandidateCommit, OutputHash: r.OutputHash, Evidence: r.Evidence}, true, nil
}

// Journal adapts the durable intent store. DB must be migrated and non-nil.
type Journal struct{ DB *storage.DB }

// AbortedSettlement exposes only a durable aborted receipt, not an arbitrary
// evidence string supplied by a caller.
func (j Journal) AbortedSettlement(ctx context.Context, id string) (string, bool, error) {
	i, err := j.DB.GetExecutionIntent(ctx, id)
	if err != nil {
		return "", false, err
	}
	if i.Phase != "settled" || i.Outcome != "aborted" || i.Evidence == "" {
		return "", false, nil
	}
	return i.Evidence, true, nil
}

// VerifiedAttemptClaim distinguishes a scheduler-created authorized intent
// from an unbound or forged journal row during no-stage reconciliation.
func (j Journal) VerifiedAttemptClaim(ctx context.Context, intentID, runID string) (bool, error) {
	var count int
	err := j.DB.QueryRowContext(ctx, `SELECT count(*) FROM execution_attempt_claims c JOIN attempts a ON a.id=c.attempt_id JOIN tasks t ON t.id=a.task_id JOIN runs r ON r.id=a.run_id WHERE c.intent_id=? AND c.run_id=? AND a.run_id=? AND a.status='running' AND t.status='running' AND r.status='running'`, intentID, runID, runID).Scan(&count)
	return count == 1, err
}

// CandidateScope reads the task file allowlist from the claimed attempt and
// current authorized plan. It is used only for a ref created before its
// journal acknowledgment.
func (j Journal) CandidateScope(ctx context.Context, intentID, runID string) ([]string, error) {
	var taskID string
	if err := j.DB.QueryRowContext(ctx, `SELECT a.task_id FROM execution_attempt_claims c JOIN attempts a ON a.id=c.attempt_id WHERE c.intent_id=? AND c.run_id=? AND a.run_id=?`, intentID, runID, runID).Scan(&taskID); err != nil {
		return nil, err
	}
	task, err := j.DB.GetTask(ctx, j.DB, taskID)
	if err != nil {
		return nil, err
	}
	run, err := j.DB.GetRun(ctx, j.DB, runID)
	if err != nil || task.RunID != runID || task.PlanVersionID != run.PlanVersionID || len(task.ExpectedFiles) == 0 {
		return nil, storage.ErrIntentConflict
	}
	return task.ExpectedFiles, nil
}

// Pending reads the complete set of unresolved intents.
func (j Journal) Pending(ctx context.Context) ([]recovery.Intent, error) {
	var uncertain int
	if err := j.DB.QueryRowContext(ctx, `SELECT count(*) FROM execution_effects WHERE kind='runtime' AND state='expected'`).Scan(&uncertain); err != nil {
		return nil, err
	}
	if uncertain != 0 {
		qctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_, err := j.DB.QuarantineDomain(qctx, "remote-operation", "runtime_uncertain")
		return nil, errors.Join(storage.ErrExecutionQuarantined, err)
	}
	rows, err := j.DB.PendingExecutionIntents(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]recovery.Intent, 0, len(rows))
	for _, i := range rows {
		result = append(result, recovery.Intent{ID: i.ID, RunID: i.RunID, Workspace: i.Workspace, Phase: i.Phase, Revision: i.Revision, CheckpointRef: i.CheckpointRef, CheckpointCommit: i.CheckpointCommit})
	}
	return result, nil
}

// History includes settled intents for direct discovery of retained effects.
func (j Journal) History(ctx context.Context) ([]recovery.Intent, error) {
	rows, err := j.DB.ExecutionIntentHistory(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]recovery.Intent, 0, len(rows))
	for _, i := range rows {
		result = append(result, recovery.Intent{ID: i.ID, RunID: i.RunID, Workspace: i.Workspace, Phase: i.Phase, Revision: i.Revision, CheckpointRef: i.CheckpointRef, CheckpointCommit: i.CheckpointCommit})
	}
	return result, nil
}

// Effects reads durable expectations and observed identities for discovery.
func (j Journal) Effects(ctx context.Context, id string) ([]discovery.Effect, error) {
	rows, err := j.DB.ListExecutionEffects(ctx, id)
	if err != nil {
		return nil, err
	}
	result := make([]discovery.Effect, 0, len(rows))
	for _, e := range rows {
		result = append(result, discovery.Effect{Kind: e.Kind, Resource: e.Resource, ExpectedIdentity: e.ExpectedIdentity, State: e.State, Identity: e.Identity})
	}
	return result, nil
}

// Settle records reconciliation, never successful task completion.
func (j Journal) Settle(ctx context.Context, i recovery.Intent, evidence string) error {
	_, err := j.DB.SettleExecutionIntent(ctx, i.ID, i.Revision, i.Phase, "reconciled", evidence)
	return err
}
