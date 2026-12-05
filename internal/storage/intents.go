package storage

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// ErrIntentConflict signals a stale revision or incompatible intent identity.
var ErrIntentConflict = errors.New("storage: execution intent conflict")

// ErrExecutionQuarantined prevents new work in a domain with an open incident.
var ErrExecutionQuarantined = errors.New("storage: execution domain quarantined")

// ExecutionIntent records the durable protocol, not proof of external effects.
// ID must be a globally unique attempt correlation ID chosen by the controller.
type ExecutionIntent struct {
	ID, RunID, Workspace, Phase                        string
	Revision                                           int64
	CheckpointRef, CheckpointCommit, Outcome, Evidence string
	CreatedAt, UpdatedAt                               string
}

const intentColumns = `id,run_id,workspace,phase,revision,checkpoint_ref,checkpoint_commit,outcome,evidence,created_at,updated_at`

type intentScanner interface{ Scan(...any) error }

func scanIntent(row intentScanner) (ExecutionIntent, error) {
	var i ExecutionIntent
	err := row.Scan(&i.ID, &i.RunID, &i.Workspace, &i.Phase, &i.Revision, &i.CheckpointRef, &i.CheckpointCommit, &i.Outcome, &i.Evidence, &i.CreatedAt, &i.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return i, ErrNotFound
	}
	return i, err
}

// GetExecutionIntent reads one journal entry.
func (db *DB) GetExecutionIntent(ctx context.Context, id string) (ExecutionIntent, error) {
	return scanIntent(db.QueryRowContext(ctx, `SELECT `+intentColumns+` FROM execution_intents WHERE id=?`, id))
}

// PendingExecutionIntents includes every unresolved phase, even prepared.
// An empty result is not proof that no unjournaled processes exist.
func (db *DB) PendingExecutionIntents(ctx context.Context) ([]ExecutionIntent, error) {
	rows, err := db.QueryContext(ctx, `SELECT `+intentColumns+` FROM execution_intents WHERE phase<>'settled' ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var result []ExecutionIntent
	for rows.Next() {
		i, err := scanIntent(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, i)
	}
	return result, rows.Err()
}

// ExecutionIntentsForRun returns every intent of one run, settled rows
// included, oldest first. Read-only projection for the dashboard.
func (db *DB) ExecutionIntentsForRun(ctx context.Context, runID string) ([]ExecutionIntent, error) {
	rows, err := db.QueryContext(ctx, `SELECT `+intentColumns+` FROM execution_intents WHERE run_id=? ORDER BY created_at,id`, runID)
	if err != nil {
		return nil, fmt.Errorf("storage: list intents: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var result []ExecutionIntent
	for rows.Next() {
		i, err := scanIntent(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, i)
	}
	return result, rows.Err()
}

// ExecutionIntentHistory includes settled rows so later runs can distinguish
// retained historical resources from effects belonging to the current intent.
func (db *DB) ExecutionIntentHistory(ctx context.Context) ([]ExecutionIntent, error) {
	rows, err := db.QueryContext(ctx, `SELECT `+intentColumns+` FROM execution_intents ORDER BY created_at,id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var result []ExecutionIntent
	for rows.Next() {
		i, err := scanIntent(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, i)
	}
	return result, rows.Err()
}

// PrepareExecutionIntent durably records intent before any external effect.
// Repeating the same identity reads its current state, never authorizes work.
// workspace must already be canonicalized by the trusted controller.
// Reconciled executions remain an admission block until a trusted result
// verifier can complete them; a syntactic result claim is not that proof.
func (db *DB) PrepareExecutionIntent(ctx context.Context, id, runID, workspace string) (ExecutionIntent, error) {
	return db.prepareExecutionIntent(ctx, id, runID, workspace, "")
}

// PrepareExecutionIntentForAttempt atomically claims an existing running
// attempt while preparing its intent. The claim survives settlement and
// controller restart, so the same attempt cannot launch twice.
func (db *DB) PrepareExecutionIntentForAttempt(ctx context.Context, id, runID, workspace, attemptID string) (ExecutionIntent, error) {
	if !validLedgerText(attemptID) {
		return ExecutionIntent{}, ErrIntentConflict
	}
	return db.prepareExecutionIntent(ctx, id, runID, workspace, attemptID)
}

func (db *DB) prepareExecutionIntent(ctx context.Context, id, runID, workspace, attemptID string) (ExecutionIntent, error) {
	if id == "" || runID == "" || !filepath.IsAbs(workspace) || filepath.Clean(workspace) != workspace || strings.ContainsRune(workspace, 0) {
		return ExecutionIntent{}, fmt.Errorf("storage: invalid intent identity")
	}
	var i ExecutionIntent
	err := db.Transact(ctx, func(ctx context.Context, c Conn) error {
		var blocked int
		if err := c.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM execution_incidents WHERE status='open' UNION ALL SELECT 1 FROM execution_domain_incidents WHERE status='open' UNION ALL SELECT 1 FROM verification_runtime_effects WHERE state<>'observed' UNION ALL SELECT 1 FROM execution_effects WHERE kind='runtime' AND state='expected' UNION ALL SELECT 1 FROM gateway_requests WHERE state IN ('expected','uncertain') UNION ALL SELECT 1 FROM gateway_authorizations WHERE state='uncertain' UNION ALL SELECT 1 FROM execution_intents i WHERE i.phase='settled' AND i.outcome='reconciled')`).Scan(&blocked); err != nil {
			return err
		}
		if blocked != 0 {
			return ErrExecutionQuarantined
		}
		res, err := c.ExecContext(ctx, `INSERT INTO execution_intents(id,run_id,workspace,phase,revision,created_at,updated_at) VALUES(?,?,?,'prepared',1,?,?) ON CONFLICT(id) DO NOTHING`, id, runID, workspace, db.now(), db.now())
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		i, err = scanIntent(c.QueryRowContext(ctx, `SELECT `+intentColumns+` FROM execution_intents WHERE id=?`, id))
		if err != nil {
			return err
		}
		if i.RunID != runID || i.Workspace != workspace {
			return ErrIntentConflict
		}
		if n == 0 {
			if attemptID != "" {
				var claimed string
				if err := c.QueryRowContext(ctx, `SELECT attempt_id FROM execution_attempt_claims WHERE intent_id=?`, id).Scan(&claimed); err != nil || claimed != attemptID {
					return ErrIntentConflict
				}
			}
			return nil
		}
		if attemptID != "" {
			var attemptRun, attemptStatus, taskStatus, runStatus string
			err := c.QueryRowContext(ctx, `SELECT a.run_id,a.status,t.status,r.status FROM attempts a JOIN tasks t ON t.id=a.task_id JOIN runs r ON r.id=a.run_id WHERE a.id=?`, attemptID).Scan(&attemptRun, &attemptStatus, &taskStatus, &runStatus)
			if err != nil || attemptRun != runID || attemptStatus != "running" || taskStatus != "running" || runStatus != "running" {
				return ErrIntentConflict
			}
			claim, err := c.ExecContext(ctx, `INSERT INTO execution_attempt_claims(attempt_id,intent_id,run_id,created_at) VALUES(?,?,?,?) ON CONFLICT(attempt_id) DO NOTHING`, attemptID, id, runID, db.now())
			if err != nil {
				return err
			}
			claimed, err := claim.RowsAffected()
			if err != nil {
				return err
			}
			if claimed != 1 {
				return ErrIntentConflict
			}
			payload, err := json.Marshal(map[string]string{"attempt_id": attemptID, "intent_id": id})
			if err != nil {
				return err
			}
			if err := db.AppendEvent(ctx, c, runID, "", "execution.attempt.claimed", "orchestrator", string(payload), id); err != nil {
				return err
			}
		}
		return db.auditIntent(ctx, c, i)
	})
	if err != nil {
		return ExecutionIntent{}, err
	}
	return i, nil
}

// RecordIntentCheckpoint records an independently verified private Git ref and SHA.
func (db *DB) RecordIntentCheckpoint(ctx context.Context, id string, revision int64, ref, commit string) (ExecutionIntent, error) {
	_, err := hex.DecodeString(commit)
	if !strings.HasPrefix(ref, "refs/vibe/checkpoints/") || len(ref) <= len("refs/vibe/checkpoints/") || (len(commit) != 40 && len(commit) != 64) || err != nil || strings.ToLower(commit) != commit {
		return ExecutionIntent{}, fmt.Errorf("storage: invalid checkpoint identity")
	}
	return db.advanceIntent(ctx, id, revision, "prepared", "checkpointed", ref, commit, "", "")
}

// AuthorizeExecutionIntent is a one-shot CAS, not a process launch or lease.
func (db *DB) AuthorizeExecutionIntent(ctx context.Context, id string, revision int64) (ExecutionIntent, error) {
	return db.advanceIntent(ctx, id, revision, "checkpointed", "authorized", "", "", "", "")
}

// SettleExecutionIntent records preservation or reconciliation only. It cannot
// mark an attempt completed: that requires an atomic, independently verified
// result protocol. Storage cannot prove external effects from an evidence ID.
func (db *DB) SettleExecutionIntent(ctx context.Context, id string, revision int64, phase, outcome, evidence string) (ExecutionIntent, error) {
	if strings.TrimSpace(evidence) == "" || len(evidence) > 4096 || (phase != "prepared" && phase != "checkpointed" && phase != "authorized") || (outcome != "aborted" && outcome != "reconciled") {
		return ExecutionIntent{}, fmt.Errorf("storage: invalid settlement")
	}
	return db.advanceIntent(ctx, id, revision, phase, "settled", "", "", outcome, evidence)
}

func (db *DB) advanceIntent(ctx context.Context, id string, revision int64, from, to, ref, commit, outcome, evidence string) (ExecutionIntent, error) {
	var i ExecutionIntent
	err := db.Transact(ctx, func(ctx context.Context, c Conn) error {
		query := `UPDATE execution_intents SET phase=?, revision=revision+1, checkpoint_ref=CASE WHEN ?<>'' THEN ? ELSE checkpoint_ref END, checkpoint_commit=CASE WHEN ?<>'' THEN ? ELSE checkpoint_commit END, outcome=?, evidence=?, updated_at=? WHERE id=? AND revision=? AND phase=?`
		if to != "settled" {
			query += ` AND NOT EXISTS(SELECT 1 FROM execution_incidents WHERE status='open' UNION ALL SELECT 1 FROM execution_domain_incidents WHERE status='open' UNION ALL SELECT 1 FROM verification_runtime_effects WHERE state<>'observed' UNION ALL SELECT 1 FROM execution_effects WHERE kind='runtime' AND state='expected')`
		} else {
			if outcome != "aborted" {
				query += ` AND NOT EXISTS(SELECT 1 FROM execution_effects WHERE intent_id=execution_intents.id AND state='expected')`
			}
			query += ` AND NOT EXISTS(SELECT 1 FROM gateway_authorizations WHERE intent_id=execution_intents.id AND state<>'revoked') AND NOT EXISTS(SELECT 1 FROM gateway_requests WHERE intent_id=execution_intents.id AND state<>'observed')`
		}
		res, err := c.ExecContext(ctx, query, to, ref, ref, commit, commit, outcome, evidence, db.now(), id, revision, from)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			if to == "settled" {
				if outcome != "aborted" {
					var effects int
					if err := c.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM execution_effects WHERE intent_id=? AND state='expected')`, id).Scan(&effects); err != nil {
						return err
					}
					if effects != 0 {
						return ErrExecutionQuarantined
					}
				}
				var blocked int
				if err := c.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM gateway_authorizations WHERE intent_id=? AND state<>'revoked' UNION ALL SELECT 1 FROM gateway_requests WHERE intent_id=? AND state<>'observed')`, id, id).Scan(&blocked); err != nil {
					return err
				}
				if blocked != 0 {
					return ErrGatewayConflict
				}
			}
			if to != "settled" {
				var blocked int
				if err := c.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM execution_incidents WHERE status='open' UNION ALL SELECT 1 FROM execution_domain_incidents WHERE status='open' UNION ALL SELECT 1 FROM verification_runtime_effects WHERE state<>'observed' UNION ALL SELECT 1 FROM execution_effects WHERE kind='runtime' AND state='expected')`).Scan(&blocked); err != nil {
					return err
				}
				if blocked != 0 {
					return ErrExecutionQuarantined
				}
			}
			return ErrIntentConflict
		}
		i, err = scanIntent(c.QueryRowContext(ctx, `SELECT `+intentColumns+` FROM execution_intents WHERE id=?`, id))
		if err != nil {
			return err
		}
		return db.auditIntent(ctx, c, i)
	})
	if err != nil {
		return ExecutionIntent{}, err
	}
	return i, nil
}

func (db *DB) auditIntent(ctx context.Context, c Conn, i ExecutionIntent) error {
	payload, err := json.Marshal(i)
	if err != nil {
		return err
	}
	return db.AppendEvent(ctx, c, i.RunID, "", "execution.intent."+i.Phase, "orchestrator", string(payload), i.ID)
}
