package storage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

// NetworkRecoveryProof is supplied only after the host has inspected the
// isolated runtime and persisted the evidence document outside the guest.
type NetworkRecoveryProof struct {
	IntentID, NetworkName, NetworkID string
	IncidentRevision                 int64
	EvidenceSHA256                   string
}

// RelayRecoveryProof records a host-attested empty container inventory while
// preserving the already observed private network identity.
type RelayRecoveryProof struct {
	IntentID, NetworkID, RelayName, ImageID string
	IncidentRevision                        int64
	EvidenceSHA256                          string
}

// ReconcileAbsentRelay classifies only the two pending relay creation rows.
// It does not imply that a container was observed or that work may resume.
func (db *DB) ReconcileAbsentRelay(ctx context.Context, p RelayRecoveryProof) error {
	h := sha256.Sum256([]byte(p.IntentID))
	suffix := hex.EncodeToString(h[:12])
	network := "vibe-m2-" + suffix
	if !validLedgerText(p.IntentID) || p.RelayName != "vibe-m2-relay-"+suffix || !canonicalDigest(p.NetworkID) || !canonicalDigest(p.EvidenceSHA256) || len(p.ImageID) != 71 || p.ImageID[:7] != "sha256:" || !canonicalDigest(p.ImageID[7:]) || p.IncidentRevision < 1 {
		return errors.New("storage: invalid relay recovery proof")
	}
	return db.Transact(ctx, func(ctx context.Context, c Conn) error {
		var runID, phase string
		if err := c.QueryRowContext(ctx, `SELECT run_id,phase FROM execution_intents WHERE id=?`, p.IntentID).Scan(&runID, &phase); err != nil {
			return err
		}
		if phase != "authorized" {
			return ErrIntentConflict
		}
		var pending, observed int
		if err := c.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM execution_effects WHERE intent_id=? AND state='expected') +
			(SELECT count(*) FROM gateway_requests WHERE intent_id=? AND state IN ('expected','uncertain')) +
			(SELECT count(*) FROM gateway_authorizations WHERE intent_id=? AND state<>'revoked')`, p.IntentID, p.IntentID, p.IntentID).Scan(&pending); err != nil {
			return err
		}
		if pending != 2 {
			return ErrIntentConflict
		}
		if err := c.QueryRowContext(ctx, `SELECT count(*) FROM execution_effects WHERE intent_id=? AND kind='runtime' AND state='observed' AND identity=? AND resource IN (?,?)`, p.IntentID, p.NetworkID, "network:"+network, "network-create:"+network).Scan(&observed); err != nil {
			return err
		}
		if observed != 2 {
			return ErrIntentConflict
		}
		incident, err := scanIncident(c.QueryRowContext(ctx, `SELECT `+incidentColumns+` FROM execution_incidents WHERE intent_id=?`, p.IntentID))
		if err != nil {
			return err
		}
		if incident.Code != "runtime_uncertain" || incident.Status != "open" || incident.Revision != p.IncidentRevision {
			return ErrIntentConflict
		}
		for _, v := range []struct{ resource, expected string }{{"relay:" + p.RelayName, p.ImageID}, {"relay-create:" + p.RelayName, p.RelayName}} {
			res, err := c.ExecContext(ctx, `UPDATE execution_effects SET state='absent',revision=revision+1,identity=?,updated_at=? WHERE intent_id=? AND kind='runtime' AND resource=? AND expected_identity=? AND state='expected' AND revision=1`, "sha256:"+p.EvidenceSHA256, db.now(), p.IntentID, v.resource, v.expected)
			if err != nil {
				return err
			}
			n, err := res.RowsAffected()
			if err != nil || n != 1 {
				return ErrIntentConflict
			}
			e, err := scanEffect(c.QueryRowContext(ctx, `SELECT `+effectColumns+` FROM execution_effects WHERE intent_id=? AND kind='runtime' AND resource=?`, p.IntentID, v.resource))
			if err != nil {
				return err
			}
			if err := db.auditEffect(ctx, c, runID, e); err != nil {
				return err
			}
		}
		res, err := c.ExecContext(ctx, `UPDATE execution_incidents SET status='resolved',revision=revision+1,resolution_evidence=?,updated_at=? WHERE intent_id=? AND status='open' AND revision=? AND code='runtime_uncertain'`, "sha256:"+p.EvidenceSHA256, db.now(), p.IntentID, p.IncidentRevision)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil || n != 1 {
			return ErrIntentConflict
		}
		incident, err = scanIncident(c.QueryRowContext(ctx, `SELECT `+incidentColumns+` FROM execution_incidents WHERE intent_id=?`, p.IntentID))
		if err != nil {
			return err
		}
		return db.auditIncident(ctx, c, runID, incident)
	})
}

func canonicalDigest(s string) bool {
	decoded, err := hex.DecodeString(s)
	return err == nil && len(decoded) == 32 && hex.EncodeToString(decoded) == s
}

// ReconcileCreatedNetwork atomically acknowledges the two expected rows left
// by a lost network-create response and resolves only its matching incident.
// This cannot authorize work or attest the runtime; its caller must perform
// the live host-side inspection before passing the evidence digest.
func (db *DB) ReconcileCreatedNetwork(ctx context.Context, p NetworkRecoveryProof) error {
	return db.reconcileNetwork(ctx, p, false)
}

// ReconcileAbsentNetwork classifies an interrupted network creation only when
// the host proved no network exists and preserved its partial config artifact.
// The absent state cannot be mistaken for an observed network identity.
func (db *DB) ReconcileAbsentNetwork(ctx context.Context, p NetworkRecoveryProof) error {
	return db.reconcileNetwork(ctx, p, true)
}

func (db *DB) reconcileNetwork(ctx context.Context, p NetworkRecoveryProof, absent bool) error {
	h := sha256.Sum256([]byte(p.IntentID))
	if !validLedgerText(p.IntentID) || p.NetworkName != "vibe-m2-"+hex.EncodeToString(h[:12]) || (!absent && !canonicalDigest(p.NetworkID)) || (absent && p.NetworkID != "") || !canonicalDigest(p.EvidenceSHA256) || p.IncidentRevision < 1 {
		return errors.New("storage: invalid network recovery proof")
	}
	state, identity := "observed", p.NetworkID
	if absent {
		state, identity = "absent", "sha256:"+p.EvidenceSHA256
	}
	return db.Transact(ctx, func(ctx context.Context, c Conn) error {
		var runID, phase string
		if err := c.QueryRowContext(ctx, `SELECT run_id,phase FROM execution_intents WHERE id=?`, p.IntentID).Scan(&runID, &phase); err != nil {
			return err
		}
		if phase != "authorized" {
			return ErrIntentConflict
		}
		var pending int
		if err := c.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM execution_effects WHERE intent_id=? AND state='expected') +
			(SELECT count(*) FROM gateway_requests WHERE intent_id=? AND state IN ('expected','uncertain')) +
			(SELECT count(*) FROM gateway_authorizations WHERE intent_id=? AND state<>'revoked')`, p.IntentID, p.IntentID, p.IntentID).Scan(&pending); err != nil {
			return err
		}
		if pending != 2 {
			return ErrIntentConflict
		}
		incident, err := scanIncident(c.QueryRowContext(ctx, `SELECT `+incidentColumns+` FROM execution_incidents WHERE intent_id=?`, p.IntentID))
		if err != nil {
			return err
		}
		if incident.Code != "runtime_uncertain" || incident.Status != "open" || incident.Revision != p.IncidentRevision {
			return ErrIntentConflict
		}
		for _, v := range []struct{ resource, expected string }{{"network:" + p.NetworkName, "internal-bridge"}, {"network-create:" + p.NetworkName, p.NetworkName}} {
			res, err := c.ExecContext(ctx, `UPDATE execution_effects SET state=?,revision=revision+1,identity=?,updated_at=? WHERE intent_id=? AND kind='runtime' AND resource=? AND expected_identity=? AND state='expected' AND revision=1`, state, identity, db.now(), p.IntentID, v.resource, v.expected)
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
			e, err := scanEffect(c.QueryRowContext(ctx, `SELECT `+effectColumns+` FROM execution_effects WHERE intent_id=? AND kind='runtime' AND resource=?`, p.IntentID, v.resource))
			if err != nil {
				return err
			}
			if err := db.auditEffect(ctx, c, runID, e); err != nil {
				return err
			}
		}
		res, err := c.ExecContext(ctx, `UPDATE execution_incidents SET status='resolved',revision=revision+1,resolution_evidence=?,updated_at=? WHERE intent_id=? AND status='open' AND revision=? AND code='runtime_uncertain'`, "sha256:"+p.EvidenceSHA256, db.now(), p.IntentID, p.IncidentRevision)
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
		incident, err = scanIncident(c.QueryRowContext(ctx, `SELECT `+incidentColumns+` FROM execution_incidents WHERE intent_id=?`, p.IntentID))
		if err != nil {
			return err
		}
		return db.auditIncident(ctx, c, runID, incident)
	})
}
