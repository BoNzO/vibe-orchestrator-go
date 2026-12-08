package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// ExecutionEffect is a durable expectation and, later, an immutable observed
// identity. It never asserts success or ownership by itself.
type ExecutionEffect struct {
	IntentID, Kind, Resource, ExpectedIdentity, State string
	Revision                                          int64
	Identity, CreatedAt, UpdatedAt                    string
}

const effectColumns = `intent_id,kind,resource,expected_identity,state,revision,identity,created_at,updated_at`

func scanEffect(s intentScanner) (ExecutionEffect, error) {
	var e ExecutionEffect
	err := s.Scan(&e.IntentID, &e.Kind, &e.Resource, &e.ExpectedIdentity, &e.State, &e.Revision, &e.Identity, &e.CreatedAt, &e.UpdatedAt)
	return e, err
}

func validLedgerText(s string) bool {
	return s != "" && len(s) <= 4096 && utf8.ValidString(s) && !strings.ContainsAny(s, "\x00\r\n")
}

func validEffectKind(kind string) bool {
	switch kind {
	case "checkpoint", "staging", "container", "worktree", "candidate", "output", "runtime":
		return true
	default:
		return false
	}
}

// ExpectExecutionEffect commits the external operation's planned resource and
// its audit event together. Exact retries are read-only; conflicting identity
// or a settled intent fails closed.
func (db *DB) ExpectExecutionEffect(ctx context.Context, intentID, kind, resource, expectedIdentity string) (ExecutionEffect, error) {
	if !validLedgerText(intentID) || !validEffectKind(kind) || !validLedgerText(resource) || !validLedgerText(expectedIdentity) {
		return ExecutionEffect{}, errors.New("storage: invalid expected effect")
	}
	var result ExecutionEffect
	err := db.Transact(ctx, func(ctx context.Context, c Conn) error {
		var blocked int
		if err := c.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM execution_incidents WHERE status='open' UNION ALL SELECT 1 FROM execution_domain_incidents WHERE status='open' UNION ALL SELECT 1 FROM verification_runtime_effects WHERE state<>'observed')`).Scan(&blocked); err != nil {
			return err
		}
		if blocked != 0 {
			return ErrExecutionQuarantined
		}
		var runID, phase string
		if err := c.QueryRowContext(ctx, `SELECT run_id,phase FROM execution_intents WHERE id=?`, intentID).Scan(&runID, &phase); err != nil {
			return err
		}
		if phase == "settled" {
			return ErrIntentConflict
		}
		res, err := c.ExecContext(ctx, `INSERT INTO execution_effects(intent_id,kind,resource,expected_identity,state,revision,created_at,updated_at) VALUES(?,?,?,?,'expected',1,?,?) ON CONFLICT(intent_id,kind,resource) DO NOTHING`, intentID, kind, resource, expectedIdentity, db.now(), db.now())
		if err != nil {
			return err
		}
		result, err = scanEffect(c.QueryRowContext(ctx, `SELECT `+effectColumns+` FROM execution_effects WHERE intent_id=? AND kind=? AND resource=?`, intentID, kind, resource))
		if err != nil {
			return err
		}
		if result.ExpectedIdentity != expectedIdentity {
			return ErrIntentConflict
		}
		n, err := res.RowsAffected()
		if err == nil && n == 0 && kind == "runtime" {
			return ErrIntentConflict
		}
		if err != nil || n == 0 {
			return err
		}
		return db.auditEffect(ctx, c, runID, result)
	})
	return result, err
}

// ErrLogicalConflict reports the same logical effect attempted with different
// material parameters: a conflicting replay blocks instead of merging.
var ErrLogicalConflict = errors.New("storage: logical effect conflict")

// ExpectExecutionEffectWithLogical records an expected effect under a durable
// logical identity (domain and intent plus resource identity, chosen by the
// controller). Repeating the same logical effect is idempotent; different
// material parameters for one logical id conflict. Legacy rows carry no id.
func (db *DB) ExpectExecutionEffectWithLogical(ctx context.Context, intentID, kind, resource, expectedIdentity, logicalID string) (ExecutionEffect, error) {
	if logicalID == "" {
		return db.ExpectExecutionEffect(ctx, intentID, kind, resource, expectedIdentity)
	}
	if !validLedgerText(logicalID) {
		return ExecutionEffect{}, errors.New("storage: invalid logical effect identity")
	}
	var result ExecutionEffect
	err := db.Transact(ctx, func(ctx context.Context, c Conn) error {
		var blocked int
		if err := c.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM execution_incidents WHERE status='open' UNION ALL SELECT 1 FROM execution_domain_incidents WHERE status='open' UNION ALL SELECT 1 FROM verification_runtime_effects WHERE state<>'observed')`).Scan(&blocked); err != nil {
			return err
		}
		if blocked != 0 {
			return ErrExecutionQuarantined
		}
		var runID, phase string
		if err := c.QueryRowContext(ctx, `SELECT run_id,phase FROM execution_intents WHERE id=?`, intentID).Scan(&runID, &phase); err != nil {
			return err
		}
		if phase == "settled" {
			return ErrIntentConflict
		}
		var existing ExecutionEffect
		existing, err := scanEffect(c.QueryRowContext(ctx, `SELECT `+effectColumns+` FROM execution_effects WHERE intent_id=? AND kind=? AND logical_id=?`, intentID, kind, logicalID))
		switch {
		case err == nil:
			if existing.Resource != resource || existing.ExpectedIdentity != expectedIdentity {
				return ErrLogicalConflict
			}
			result = existing
			return nil
		case !errors.Is(err, ErrNotFound) && !errors.Is(err, sql.ErrNoRows):
			return err
		}
		if _, err := c.ExecContext(ctx, `INSERT INTO execution_effects(intent_id,kind,resource,expected_identity,state,revision,logical_id,created_at,updated_at) VALUES(?,?,?,?,'expected',1,?,?,?)`, intentID, kind, resource, expectedIdentity, logicalID, db.now(), db.now()); err != nil {
			return err
		}
		result, err = scanEffect(c.QueryRowContext(ctx, `SELECT `+effectColumns+` FROM execution_effects WHERE intent_id=? AND kind=? AND resource=?`, intentID, kind, resource))
		if err != nil {
			return err
		}
		return db.auditEffect(ctx, c, runID, result)
	})
	return result, err
}

// AuthorizeExecutionEffect durably authorizes exactly one expected effect on an
// already-authorized intent. Unlike ExpectExecutionEffect, an exact retry is
// not accepted: the caller cannot mint a second authorization for the same
// resource or reuse a lost authorization response. The expected row itself is
// the one-shot capability; a lost acknowledgment leaves it reconcilable.
func (db *DB) AuthorizeExecutionEffect(ctx context.Context, intentID, kind, resource, expectedIdentity string) (ExecutionEffect, error) {
	if !validLedgerText(intentID) || !validEffectKind(kind) || !validLedgerText(resource) || !validLedgerText(expectedIdentity) {
		return ExecutionEffect{}, errors.New("storage: invalid authorized effect")
	}
	var result ExecutionEffect
	err := db.Transact(ctx, func(ctx context.Context, c Conn) error {
		var blocked int
		if err := c.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM execution_incidents WHERE status='open' UNION ALL SELECT 1 FROM execution_domain_incidents WHERE status='open' UNION ALL SELECT 1 FROM verification_runtime_effects WHERE state<>'observed')`).Scan(&blocked); err != nil {
			return err
		}
		if blocked != 0 {
			return ErrExecutionQuarantined
		}
		var runID, phase string
		if err := c.QueryRowContext(ctx, `SELECT run_id,phase FROM execution_intents WHERE id=?`, intentID).Scan(&runID, &phase); err != nil {
			return err
		}
		if phase != "authorized" {
			return ErrIntentConflict
		}
		res, err := c.ExecContext(ctx, `INSERT INTO execution_effects(intent_id,kind,resource,expected_identity,state,revision,created_at,updated_at) VALUES(?,?,?,?,'expected',1,?,?) ON CONFLICT(intent_id,kind,resource) DO NOTHING`, intentID, kind, resource, expectedIdentity, db.now(), db.now())
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrIntentConflict
		}
		result, err = scanEffect(c.QueryRowContext(ctx, `SELECT `+effectColumns+` FROM execution_effects WHERE intent_id=? AND kind=? AND resource=?`, intentID, kind, resource))
		if err != nil {
			return err
		}
		return db.auditEffect(ctx, c, runID, result)
	})
	return result, err
}

// RecordExecutionEffect attaches the immutable identity by revision CAS. A
// response lost after commit is resolved by reading the row, never replaying.
func (db *DB) RecordExecutionEffect(ctx context.Context, intentID, kind, resource string, revision int64, identity string) (ExecutionEffect, error) {
	if !validLedgerText(identity) || !validEffectKind(kind) || !validLedgerText(resource) || revision < 1 {
		return ExecutionEffect{}, errors.New("storage: invalid observed effect")
	}
	var result ExecutionEffect
	err := db.Transact(ctx, func(ctx context.Context, c Conn) error {
		res, err := c.ExecContext(ctx, `UPDATE execution_effects SET state='observed',revision=revision+1,identity=?,updated_at=? WHERE intent_id=? AND kind=? AND resource=? AND revision=? AND state='expected'`, identity, db.now(), intentID, kind, resource, revision)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrIntentConflict
		}
		var runID string
		if err := c.QueryRowContext(ctx, `SELECT run_id FROM execution_intents WHERE id=?`, intentID).Scan(&runID); err != nil {
			return err
		}
		result, err = scanEffect(c.QueryRowContext(ctx, `SELECT `+effectColumns+` FROM execution_effects WHERE intent_id=? AND kind=? AND resource=?`, intentID, kind, resource))
		if err != nil {
			return err
		}
		return db.auditEffect(ctx, c, runID, result)
	})
	return result, err
}

func (db *DB) auditEffect(ctx context.Context, c Conn, runID string, e ExecutionEffect) error {
	payload, err := json.Marshal(e)
	if err != nil {
		return err
	}
	return db.AppendEvent(ctx, c, runID, "", "execution.effect."+e.State, "orchestrator", string(payload), e.IntentID)
}

// ListExecutionEffects includes historical rows; callers must not infer that
// an absent row proves an external effect absent.
func (db *DB) ListExecutionEffects(ctx context.Context, intentID string) ([]ExecutionEffect, error) {
	rows, err := db.QueryContext(ctx, `SELECT `+effectColumns+` FROM execution_effects WHERE intent_id=? ORDER BY kind,resource`, intentID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var result []ExecutionEffect
	for rows.Next() {
		e, err := scanEffect(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, rows.Err()
}

// ExecutionIncident keeps a domain-wide admission block until an audited,
// evidence-backed resolution wins its revision CAS.
type ExecutionIncident struct {
	IntentID, Code, Status string
	Revision               int64
	ResolutionEvidence     string
	CreatedAt, UpdatedAt   string
}

const incidentColumns = `intent_id,code,status,revision,resolution_evidence,created_at,updated_at`

func scanIncident(s intentScanner) (ExecutionIncident, error) {
	var v ExecutionIncident
	err := s.Scan(&v.IntentID, &v.Code, &v.Status, &v.Revision, &v.ResolutionEvidence, &v.CreatedAt, &v.UpdatedAt)
	return v, err
}

// QuarantineExecution is idempotent for the same open incident. A different
// open reason requires investigation. A resolved incident may recur and is
// reopened with a new revision and audit event.
func (db *DB) QuarantineExecution(ctx context.Context, intentID, code string) (ExecutionIncident, error) {
	if !validLedgerText(intentID) || !validLedgerText(code) || strings.ContainsAny(code, " /\\") {
		return ExecutionIncident{}, errors.New("storage: invalid incident")
	}
	var result ExecutionIncident
	err := db.Transact(ctx, func(ctx context.Context, c Conn) error {
		var runID string
		if err := c.QueryRowContext(ctx, `SELECT run_id FROM execution_intents WHERE id=?`, intentID).Scan(&runID); err != nil {
			return err
		}
		res, err := c.ExecContext(ctx, `INSERT INTO execution_incidents(intent_id,code,status,revision,created_at,updated_at) VALUES(?,?,'open',1,?,?) ON CONFLICT(intent_id) DO NOTHING`, intentID, code, db.now(), db.now())
		if err != nil {
			return err
		}
		result, err = scanIncident(c.QueryRowContext(ctx, `SELECT `+incidentColumns+` FROM execution_incidents WHERE intent_id=?`, intentID))
		if err != nil {
			return err
		}
		if result.Status == "resolved" {
			res, err = c.ExecContext(ctx, `UPDATE execution_incidents SET code=?,status='open',revision=revision+1,resolution_evidence='',updated_at=? WHERE intent_id=? AND revision=? AND status='resolved'`, code, db.now(), intentID, result.Revision)
			if err != nil {
				return err
			}
			result, err = scanIncident(c.QueryRowContext(ctx, `SELECT `+incidentColumns+` FROM execution_incidents WHERE intent_id=?`, intentID))
			if err != nil {
				return err
			}
		}
		if result.Code != code || result.Status != "open" {
			return ErrIntentConflict
		}
		n, err := res.RowsAffected()
		if err != nil || n == 0 {
			return err
		}
		return db.auditIncident(ctx, c, runID, result)
	})
	return result, err
}

// UnresolvedExecutionIncidents reads all domain-wide admission blockers.
func (db *DB) UnresolvedExecutionIncidents(ctx context.Context) ([]ExecutionIncident, error) {
	rows, err := db.QueryContext(ctx, `SELECT `+incidentColumns+` FROM execution_incidents WHERE status='open' ORDER BY intent_id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var result []ExecutionIncident
	for rows.Next() {
		v, err := scanIncident(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, v)
	}
	return result, rows.Err()
}

// ResolveExecutionIncident is deliberately unavailable. A free-form evidence
// string cannot prove remote runtime fencing; quarantines stay open until a
// separately verified trusted resolution protocol exists.
func (db *DB) ResolveExecutionIncident(ctx context.Context, intentID string, revision int64, evidence string) error {
	return ErrExecutionQuarantined
}

func (db *DB) auditIncident(ctx context.Context, c Conn, runID string, v ExecutionIncident) error {
	payload, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("storage: incident audit: %w", err)
	}
	return db.AppendEvent(ctx, c, runID, "", "execution.incident."+v.Status, "orchestrator", string(payload), v.IntentID)
}
