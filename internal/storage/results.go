package storage

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
)

// ExecutionResult is a durable claim linking an intent to candidate, output
// hash and preservation evidence. Syntax and relational checks here do not
// establish that the referenced external artifacts exist or are authentic.
type ExecutionResult struct {
	IntentID, AttemptID, CandidateRef, CandidateCommit string
	OutputHash, Evidence, CreatedAt                    string
}

const resultColumns = `intent_id,attempt_id,candidate_ref,candidate_commit,output_hash,evidence,created_at`

func validHex(s string, lengths ...int) bool {
	if s != strings.ToLower(s) {
		return false
	}
	validLength := false
	for _, n := range lengths {
		validLength = validLength || len(s) == n
	}
	_, err := hex.DecodeString(s)
	return validLength && err == nil
}

func scanResult(s intentScanner) (ExecutionResult, error) {
	var r ExecutionResult
	err := s.Scan(&r.IntentID, &r.AttemptID, &r.CandidateRef, &r.CandidateCommit, &r.OutputHash, &r.Evidence, &r.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return r, ErrNotFound
	}
	return r, err
}

// GetExecutionResult reads a binding after settlement or recovery.
func (db *DB) GetExecutionResult(ctx context.Context, intentID string) (ExecutionResult, error) {
	return scanResult(db.QueryRowContext(ctx, `SELECT `+resultColumns+` FROM execution_results WHERE intent_id=?`, intentID))
}

// BindExecutionResult records an immutable result claim. It does not mark the
// execution completed or release admission: only a trusted verifier that reads
// Git, output bytes and evidence can do that in a future atomic protocol.
func (db *DB) BindExecutionResult(ctx context.Context, r ExecutionResult) error {
	if !validLedgerText(r.IntentID) || !validLedgerText(r.CandidateRef) || !validHex(r.CandidateCommit, 40, 64) || !validHex(r.OutputHash, 64) || !validHex(r.Evidence, 64) {
		return errors.New("storage: invalid execution result")
	}
	return db.Transact(ctx, func(ctx context.Context, c Conn) error {
		var runID, phase, outcome, evidence string
		if err := c.QueryRowContext(ctx, `SELECT run_id,phase,outcome,evidence FROM execution_intents WHERE id=?`, r.IntentID).Scan(&runID, &phase, &outcome, &evidence); err != nil {
			return err
		}
		if phase != "settled" || (outcome != "reconciled" && outcome != "completed") || evidence != r.Evidence || !strings.HasPrefix(r.CandidateRef, "refs/vibe/checkpoints/"+runID+"/") {
			return ErrIntentConflict
		}
		var claimedAttempt string
		claimErr := c.QueryRowContext(ctx, `SELECT attempt_id FROM execution_attempt_claims WHERE intent_id=?`, r.IntentID).Scan(&claimedAttempt)
		if claimErr == nil && claimedAttempt != r.AttemptID {
			return ErrIntentConflict
		}
		if claimErr != nil && !errors.Is(claimErr, sql.ErrNoRows) {
			return claimErr
		}
		if r.AttemptID != "" {
			var attemptRun string
			if err := c.QueryRowContext(ctx, `SELECT run_id FROM attempts WHERE id=?`, r.AttemptID).Scan(&attemptRun); err != nil || attemptRun != runID {
				return ErrIntentConflict
			}
		}
		res, err := c.ExecContext(ctx, `INSERT INTO execution_results(intent_id,attempt_id,candidate_ref,candidate_commit,output_hash,evidence,created_at) VALUES(?,?,?,?,?,?,?) ON CONFLICT(intent_id) DO NOTHING`, r.IntentID, r.AttemptID, r.CandidateRef, r.CandidateCommit, r.OutputHash, r.Evidence, db.now())
		if err != nil {
			return err
		}
		got, err := scanResult(c.QueryRowContext(ctx, `SELECT `+resultColumns+` FROM execution_results WHERE intent_id=?`, r.IntentID))
		if err != nil {
			return err
		}
		if got.IntentID != r.IntentID || got.AttemptID != r.AttemptID || got.CandidateRef != r.CandidateRef || got.CandidateCommit != r.CandidateCommit || got.OutputHash != r.OutputHash || got.Evidence != r.Evidence {
			return ErrIntentConflict
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return nil
		}
		if outcome != "reconciled" {
			return ErrIntentConflict
		}
		payload, err := json.Marshal(got)
		if err != nil {
			return err
		}
		return db.AppendEvent(ctx, c, runID, "", "execution.result.bound", "orchestrator", string(payload), r.IntentID)
	})
}

// CompleteVerifiedExecutionResult is the final CAS after a trusted controller
// has independently checked Git, captured stdout, quiescence and evidence.
// A crash before this transaction leaves outcome=reconciled, which blocks new
// admission. A lost response after commit can be read back and retried.
func (db *DB) CompleteVerifiedExecutionResult(ctx context.Context, r ExecutionResult, revision int64) error {
	if revision < 1 || r.IntentID == "" {
		return ErrIntentConflict
	}
	return db.Transact(ctx, func(ctx context.Context, c Conn) error {
		var blocked int
		if err := c.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM execution_incidents WHERE status='open' UNION ALL SELECT 1 FROM execution_domain_incidents WHERE status='open' UNION ALL SELECT 1 FROM execution_effects WHERE kind='runtime' AND state='expected')`).Scan(&blocked); err != nil {
			return err
		}
		if blocked != 0 {
			return ErrExecutionQuarantined
		}

		claim, err := scanResult(c.QueryRowContext(ctx, `SELECT `+resultColumns+` FROM execution_results WHERE intent_id=?`, r.IntentID))
		if err != nil {
			return err
		}
		if claim.IntentID != r.IntentID || claim.AttemptID != r.AttemptID || claim.CandidateRef != r.CandidateRef || claim.CandidateCommit != r.CandidateCommit || claim.OutputHash != r.OutputHash || claim.Evidence != r.Evidence {
			return ErrIntentConflict
		}
		i, err := scanIntent(c.QueryRowContext(ctx, `SELECT `+intentColumns+` FROM execution_intents WHERE id=?`, r.IntentID))
		if err != nil {
			return err
		}
		if i.Phase != "settled" || i.Evidence != r.Evidence {
			return ErrIntentConflict
		}
		if i.Outcome == "completed" && i.Revision == revision+1 {
			return nil
		}
		if i.Outcome != "reconciled" || i.Revision != revision {
			return ErrIntentConflict
		}
		res, err := c.ExecContext(ctx, `UPDATE execution_intents SET outcome='completed',revision=revision+1,updated_at=? WHERE id=? AND revision=? AND phase='settled' AND outcome='reconciled' AND NOT EXISTS(SELECT 1 FROM execution_incidents WHERE status='open' UNION ALL SELECT 1 FROM execution_domain_incidents WHERE status='open')`, db.now(), r.IntentID, revision)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrExecutionQuarantined
		}
		payload, err := json.Marshal(claim)
		if err != nil {
			return err
		}
		return db.AppendEvent(ctx, c, i.RunID, "", "execution.result.verified", "orchestrator", string(payload), r.IntentID)
	})
}
