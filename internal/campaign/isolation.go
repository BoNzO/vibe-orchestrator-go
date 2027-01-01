package campaign

import (
	"context"
	"database/sql"
	"errors"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

const maxReplicasPerCampaign = 2

func validateReplicaProof(p ReplicaProof) error {
	if !p.NoProviderRequestSent || !p.NoUncertainEffects || !p.NoProductiveWork || !p.NoUnknownCost || !p.ReservationReleased || !validDigest(p.EvidenceDigest) {
		return ErrReplicaNotAllowed
	}
	return nil
}

func scanExecution(row interface{ Scan(...any) error }) (Execution, error) {
	var e Execution
	var kind string
	err := row.Scan(&e.CampaignID, &e.ExecutionID, &e.LogicalSlot, &e.RunID, &kind, &e.OriginalExecutionID,
		&e.Root, &e.FixtureIdentity, &e.CandidateDigest, &e.ConfigDigest, &e.Project, &e.Repetition,
		&e.Status, &e.InvalidEvidence, &e.CreatedAt)
	e.Kind = ExecutionKind(kind)
	return e, err
}

const executionColumns = `campaign_id,execution_id,logical_slot,run_id,kind,original_execution_id,root,fixture_identity,candidate_digest,config_digest,project,repetition,status,invalid_evidence_digest,created_at`

func campaignBlocked(ctx context.Context, conn storage.Conn, _ string) (bool, error) {
	// Any open execution/domain quarantine blocks all new campaign admission
	// and reservations: a quarantine is never bypassed by selecting another
	// run, slot or campaign. Only an independently authorized diagnostic
	// continuation with its own journal could operate outside this stop, and
	// none is enabled here.
	var blocked int
	err := conn.QueryRowContext(ctx, `SELECT
		(SELECT COUNT(*) FROM campaign_domain_quarantine WHERE status='open')
		+(SELECT COUNT(*) FROM execution_incidents WHERE status='open')
		+(SELECT COUNT(*) FROM execution_domain_incidents WHERE status='open')`).Scan(&blocked)
	return blocked != 0, err
}

// RegisterOriginalExecution binds one running C slot to its own immutable
// physical execution domain, root and fixture identity. The root must be the
// exact one registered atomically at admission.
func (l *Ledger) RegisterOriginalExecution(ctx context.Context, campaignID string, slot int, executionID, runID, root, fixtureIdentity, candidateDigest, configDigest string) error {
	if l == nil || l.db == nil || !validID(campaignID) || !validID(executionID) || !validID(runID) ||
		slot < 1 || !validAuthorizedRoot(root) || !fixtureIdentityPattern.MatchString(fixtureIdentity) ||
		!validDigest(candidateDigest) || !validDigest(configDigest) {
		return ErrInvalid
	}
	return l.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		c, err := getCampaign(ctx, conn, campaignID)
		if err != nil {
			return err
		}
		c, expired, err := l.expireIfNeeded(ctx, conn, c, l.db.Now())
		if err != nil {
			return err
		}
		if expired {
			return ErrCampaignDeadline
		}
		if c.status != "open" {
			return ErrCampaignClosed
		}
		var runIDRow, status, arm, project string
		var repetition int
		err = conn.QueryRowContext(ctx, `SELECT COALESCE(run_id,''),status,arm,project,repetition FROM campaign_runs WHERE campaign_id=? AND slot=?`, campaignID, slot).
			Scan(&runIDRow, &status, &arm, &project, &repetition)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrRunNotFound
		}
		if err != nil {
			return err
		}
		if status != string(RunRunning) || runIDRow != runID || arm != "C" {
			return ErrReplicaNotAllowed
		}
		var registeredRoot, registeredFixture string
		err = conn.QueryRowContext(ctx, `SELECT root,fixture_identity FROM campaign_authorized_roots WHERE campaign_id=? AND run_id=? AND slot=?`, campaignID, runID, slot).
			Scan(&registeredRoot, &registeredFixture)
		if errors.Is(err, sql.ErrNoRows) || err != nil || registeredRoot != root || registeredFixture != fixtureIdentity {
			return ErrReplicaNotAllowed
		}
		var existing int
		if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_executions WHERE campaign_id=? AND (execution_id=? OR run_id=? OR root=? OR fixture_identity=? OR (logical_slot=? AND kind='original'))`,
			campaignID, executionID, runID, root, fixtureIdentity, slot).Scan(&existing); err != nil {
			return err
		}
		if existing != 0 {
			return ErrExecutionExists
		}
		_, err = conn.ExecContext(ctx, `INSERT INTO campaign_executions(campaign_id,execution_id,logical_slot,run_id,kind,original_execution_id,root,fixture_identity,candidate_digest,config_digest,project,repetition,status,invalid_evidence_digest,created_at)
			VALUES(?,?,?,?,'original','',?,?,?,?,?,?,'active','',?)`,
			campaignID, executionID, slot, runID, root, fixtureIdentity, candidateDigest, configDigest, project, repetition, formatTime(l.db.Now()))
		return err
	})
}

// InvalidateOriginalExecution records an infrastructure-invalid original
// before any bounded replacement. It refuses if the domain was quarantined,
// if any provider call or gateway request could have been sent or if any
// reservation/cost is still pending or unknown: a new root or VM alone is
// never proof that a request was not executed.
func (l *Ledger) InvalidateOriginalExecution(ctx context.Context, campaignID, executionID, evidenceDigest string) error {
	if l == nil || l.db == nil || !validID(campaignID) || !validID(executionID) || !validDigest(evidenceDigest) {
		return ErrInvalid
	}
	return l.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		e, err := scanExecution(conn.QueryRowContext(ctx, `SELECT `+executionColumns+` FROM campaign_executions WHERE campaign_id=? AND execution_id=?`, campaignID, executionID))
		if errors.Is(err, sql.ErrNoRows) {
			return ErrExecutionNotFound
		}
		if err != nil {
			return err
		}
		if e.Kind != ExecutionOriginal || e.Status != "active" {
			return ErrReplicaNotAllowed
		}
		var quarantined int
		if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_domain_quarantine WHERE campaign_id=? AND execution_id=?`, campaignID, executionID).Scan(&quarantined); err != nil {
			return err
		}
		if quarantined != 0 {
			return ErrDomainQuarantined
		}
		// Any recorded call (expected, unknown or observed) contradicts the
		// "no provider request sent / no cost unknown / no productive work" proof.
		var calls int
		if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_calls WHERE campaign_id=? AND run_id=?`, campaignID, e.RunID).Scan(&calls); err != nil {
			return err
		}
		if calls != 0 {
			return ErrReplicaNotAllowed
		}
		var gatewayRows int
		if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM gateway_requests r JOIN execution_intents i ON i.id=r.intent_id WHERE i.run_id=?`, e.RunID).Scan(&gatewayRows); err != nil {
			return err
		}
		if gatewayRows != 0 {
			return ErrReplicaNotAllowed
		}
		var authRows int
		if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM gateway_authorizations a JOIN execution_intents i ON i.id=a.intent_id WHERE i.run_id=?`, e.RunID).Scan(&authRows); err != nil {
			return err
		}
		if authRows != 0 {
			return ErrReplicaNotAllowed
		}
		_, err = conn.ExecContext(ctx, `UPDATE campaign_executions SET status='infrastructure_invalid',invalid_evidence_digest=? WHERE campaign_id=? AND execution_id=? AND status='active'`, evidenceDigest, campaignID, executionID)
		return err
	})
}

// RegisterReplicaExecution creates the single authorized physical replica of
// an infrastructure-invalid original. Limits are checked under the same
// transaction: at most one replica per logical slot and two per qualification.
// The replica keeps the same candidate/config/project/repetition and points
// immutably to the invalid original; it never resets the campaign deadline.
func (l *Ledger) RegisterReplicaExecution(ctx context.Context, campaignID, originalExecutionID, replicaExecutionID, runID, root, fixtureIdentity string, proof ReplicaProof) error {
	if l == nil || l.db == nil || !validID(campaignID) || !validID(originalExecutionID) || !validID(replicaExecutionID) ||
		!validID(runID) || !validAuthorizedRoot(root) || !fixtureIdentityPattern.MatchString(fixtureIdentity) ||
		validateReplicaProof(proof) != nil || originalExecutionID == replicaExecutionID {
		return ErrReplicaNotAllowed
	}
	return l.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		c, err := getCampaign(ctx, conn, campaignID)
		if err != nil {
			return err
		}
		c, expired, err := l.expireIfNeeded(ctx, conn, c, l.db.Now())
		if err != nil {
			return err
		}
		if expired {
			return ErrCampaignDeadline
		}
		if c.status != "open" {
			return ErrCampaignClosed
		}
		blocked, err := campaignBlocked(ctx, conn, campaignID)
		if err != nil {
			return err
		}
		if blocked {
			return ErrDomainQuarantined
		}
		if err := requireProviderQuota(ctx, conn, campaignID, l.db.Now()); err != nil {
			return err
		}
		orig, err := scanExecution(conn.QueryRowContext(ctx, `SELECT `+executionColumns+` FROM campaign_executions WHERE campaign_id=? AND execution_id=?`, campaignID, originalExecutionID))
		if errors.Is(err, sql.ErrNoRows) {
			return ErrExecutionNotFound
		}
		if err != nil {
			return err
		}
		if orig.Kind != ExecutionOriginal || orig.Status != "infrastructure_invalid" || orig.InvalidEvidence == "" {
			return ErrReplicaNotAllowed
		}
		if proof.EvidenceDigest != orig.InvalidEvidence {
			return ErrReplicaNotAllowed
		}
		var slotReplicas, campaignReplicas int
		if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_executions WHERE campaign_id=? AND logical_slot=? AND kind='replica'`, campaignID, orig.LogicalSlot).Scan(&slotReplicas); err != nil {
			return err
		}
		if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_executions WHERE campaign_id=? AND kind='replica'`, campaignID).Scan(&campaignReplicas); err != nil {
			return err
		}
		if slotReplicas >= 1 || campaignReplicas >= maxReplicasPerCampaign {
			return ErrReplicaLimit
		}
		var collisions int
		if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_executions WHERE campaign_id=? AND (execution_id=? OR run_id=? OR root=? OR fixture_identity=?)`,
			campaignID, replicaExecutionID, runID, root, fixtureIdentity).Scan(&collisions); err != nil {
			return err
		}
		if collisions != 0 {
			return ErrReplicaNotAllowed
		}
		now := formatTime(l.db.Now())
		if _, err := conn.ExecContext(ctx, `INSERT INTO campaign_executions(campaign_id,execution_id,logical_slot,run_id,kind,original_execution_id,root,fixture_identity,candidate_digest,config_digest,project,repetition,status,invalid_evidence_digest,created_at)
			VALUES(?,?,?,?,'replica',?,?,?,?,?,?,?,'active','',?)`,
			campaignID, replicaExecutionID, orig.LogicalSlot, runID, originalExecutionID, root, fixtureIdentity,
			orig.CandidateDigest, orig.ConfigDigest, orig.Project, orig.Repetition, now); err != nil {
			return err
		}
		_, err = conn.ExecContext(ctx, `INSERT INTO campaign_replica_proofs(campaign_id,replica_execution_id,original_execution_id,no_provider_request_sent,no_uncertain_effects,no_productive_work,no_unknown_cost,reservation_released,evidence_digest,created_at)
			VALUES(?,?,?,?,?,?,?,?,?,?)`, campaignID, replicaExecutionID, originalExecutionID, 1, 1, 1, 1, 1, proof.EvidenceDigest, now)
		return err
	})
}

// QuarantineExecutionDomain preserves an open incident for one execution
// domain. There is no API to clear it or to filter it per run: active
// admission paths refuse while any domain quarantine is open in the campaign.
func (l *Ledger) QuarantineExecutionDomain(ctx context.Context, campaignID, executionID, code string) error {
	if l == nil || l.db == nil || !validID(campaignID) || !validID(executionID) || !validID(code) {
		return ErrInvalid
	}
	return l.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		var exists string
		err := conn.QueryRowContext(ctx, `SELECT execution_id FROM campaign_executions WHERE campaign_id=? AND execution_id=?`, campaignID, executionID).Scan(&exists)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrExecutionNotFound
		}
		if err != nil {
			return err
		}
		now := formatTime(l.db.Now())
		var currentCode string
		err = conn.QueryRowContext(ctx, `SELECT code FROM campaign_domain_quarantine WHERE campaign_id=? AND execution_id=?`, campaignID, executionID).Scan(&currentCode)
		if errors.Is(err, sql.ErrNoRows) {
			_, err = conn.ExecContext(ctx, `INSERT INTO campaign_domain_quarantine(campaign_id,execution_id,code,status,revision,evidence_digest,created_at,updated_at) VALUES(?,?,?,'open',1,'',?,?)`, campaignID, executionID, code, now, now)
			return err
		}
		if err != nil {
			return err
		}
		if currentCode != code {
			// Preserve the original incident; record recurrence with a new revision.
			_, err = conn.ExecContext(ctx, `UPDATE campaign_domain_quarantine SET revision=revision+1,updated_at=? WHERE campaign_id=? AND execution_id=? AND status='open'`, now, campaignID, executionID)
		}
		return err
	})
}

// Executions returns the immutable execution-domain registry for a campaign.
func (l *Ledger) Executions(ctx context.Context, campaignID string) ([]Execution, error) {
	if l == nil || l.db == nil || !validID(campaignID) {
		return nil, ErrInvalid
	}
	var out []Execution
	err := l.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if _, err := getCampaign(ctx, conn, campaignID); err != nil {
			return err
		}
		rows, err := conn.QueryContext(ctx, `SELECT `+executionColumns+` FROM campaign_executions WHERE campaign_id=? ORDER BY created_at,execution_id`, campaignID)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			e, err := scanExecution(rows)
			if err != nil {
				return err
			}
			out = append(out, e)
		}
		return rows.Err()
	})
	return out, err
}

// OpenDomainQuarantines reports the preserved quarantine rows for a campaign.
func (l *Ledger) OpenDomainQuarantines(ctx context.Context, campaignID string) (map[string]int, error) {
	if l == nil || l.db == nil || !validID(campaignID) {
		return nil, ErrInvalid
	}
	out := map[string]int{}
	err := l.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		rows, err := conn.QueryContext(ctx, `SELECT execution_id,revision FROM campaign_domain_quarantine WHERE campaign_id=? AND status='open'`, campaignID)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var id string
			var rev int
			if err := rows.Scan(&id, &rev); err != nil {
				return err
			}
			out[id] = rev
		}
		return rows.Err()
	})
	return out, err
}

func uncertainGatewayRequest(ctx context.Context, conn storage.Conn) (bool, error) {
	var n int
	err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM gateway_requests WHERE state IN ('expected','uncertain')`).Scan(&n)
	return n != 0, err
}
