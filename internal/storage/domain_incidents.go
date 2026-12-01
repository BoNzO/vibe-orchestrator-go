package storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// DomainIncident records an effect whose ownership cannot be tied to any
// known intent. It blocks all new intents until independently resolved.
type DomainIncident struct {
	Key, Code, Status    string
	Revision             int64
	ResolutionEvidence   string
	CreatedAt, UpdatedAt string
}

func scanDomainIncident(s intentScanner) (DomainIncident, error) {
	var v DomainIncident
	err := s.Scan(&v.Key, &v.Code, &v.Status, &v.Revision, &v.ResolutionEvidence, &v.CreatedAt, &v.UpdatedAt)
	return v, err
}

// OpenDomainIncidentCount reports unowned effects that still block admission.
// It is a read-only projection; it never resolves anything.
func (db *DB) OpenDomainIncidentCount(ctx context.Context) (int, error) {
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM execution_domain_incidents WHERE status='open'`).Scan(&n); err != nil {
		return 0, fmt.Errorf("storage: count domain incidents: %w", err)
	}
	return n, nil
}

// QuarantineDomain records an unowned effect without inventing a run or intent.
// A resolved incident can recur; reopening it advances the revision.
func (db *DB) QuarantineDomain(ctx context.Context, key, code string) (DomainIncident, error) {
	if !validLedgerText(key) || !validLedgerText(code) || strings.ContainsAny(key+code, " /\\") {
		return DomainIncident{}, errors.New("storage: invalid domain incident")
	}
	var result DomainIncident
	err := db.Transact(ctx, func(ctx context.Context, c Conn) error {
		res, err := c.ExecContext(ctx, `INSERT INTO execution_domain_incidents(key,code,status,revision,created_at,updated_at) VALUES(?,?,'open',1,?,?) ON CONFLICT(key) DO NOTHING`, key, code, db.now(), db.now())
		if err != nil {
			return err
		}
		result, err = scanDomainIncident(c.QueryRowContext(ctx, `SELECT key,code,status,revision,resolution_evidence,created_at,updated_at FROM execution_domain_incidents WHERE key=?`, key))
		if err != nil {
			return err
		}
		if result.Status == "resolved" {
			res, err = c.ExecContext(ctx, `UPDATE execution_domain_incidents SET code=?,status='open',revision=revision+1,resolution_evidence='',updated_at=? WHERE key=? AND revision=? AND status='resolved'`, code, db.now(), key, result.Revision)
			if err != nil {
				return err
			}
			result, err = scanDomainIncident(c.QueryRowContext(ctx, `SELECT key,code,status,revision,resolution_evidence,created_at,updated_at FROM execution_domain_incidents WHERE key=?`, key))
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
		return db.auditDomainIncident(ctx, c, result)
	})
	return result, err
}

// ResolveDomainIncident is unavailable until a trusted runtime fencing and
// evidence reconciliation protocol can independently prove quiescence.
func (db *DB) ResolveDomainIncident(ctx context.Context, key string, revision int64, evidence string) error {
	return ErrExecutionQuarantined
}

func (db *DB) auditDomainIncident(ctx context.Context, c Conn, v DomainIncident) error {
	payload, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return db.AppendEvent(ctx, c, "", "", "execution.domain_incident."+v.Status, "orchestrator", string(payload), v.Key)
}
