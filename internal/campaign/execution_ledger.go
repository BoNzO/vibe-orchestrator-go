package campaign

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func evidenceUsed(ctx context.Context, conn storage.Conn, digest string) (bool, error) {
	var n int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_call_reconciliation_evidence WHERE evidence_digest=?`, digest).Scan(&n); err != nil {
		return false, err
	}
	return n != 0, nil
}

func reconciliationFingerprint(campaignID, runID, executionID, callID, model string, reserved float64, createdAt string) string {
	raw := strings.Join([]string{campaignID, runID, executionID, callID, model, fmt.Sprintf("%.9f", reserved), createdAt}, "|")
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func validateVerified(o ReconciliationOriginal, c ReconciliationClaim, v VerifiedReconciliation, now time.Time) (*float64, Usage, error) {
	if v.CampaignID != o.CampaignID || v.RunID != o.RunID || v.ExecutionID != o.ExecutionID || v.CallID != o.CallID ||
		v.Provider != c.Provider || c.Provider == "" || v.RequestFingerprint != o.RequestFingerprint || c.RequestFingerprint != o.RequestFingerprint ||
		v.EvidenceDigest != c.EvidenceDigest || v.Authority != c.Authority || c.Authority == "" || !validDigest(c.EvidenceDigest) {
		return nil, Usage{}, ErrReconciliationRejected
	}
	if v.IssuedAt.IsZero() || c.IssuedAt.IsZero() || v.IssuedAt.After(now) || !v.IssuedAt.Equal(c.IssuedAt) {
		return nil, Usage{}, ErrReconciliationRejected
	}
	// Claim and verified evidence must agree on measured usage/cost; caller
	// cannot substitute a cost after authority verification.
	if c.Usage.CostUSD == nil || v.Usage.CostUSD == nil || c.Usage.Provenance != ProvenanceMeasured || v.Usage.Provenance != ProvenanceMeasured ||
		!finiteNonNegative(*c.Usage.CostUSD) || !finiteNonNegative(*v.Usage.CostUSD) || *c.Usage.CostUSD != *v.Usage.CostUSD ||
		c.Usage.BillingSource == "" || c.Usage.BillingSource != v.Usage.BillingSource || c.Usage.InputTokens != v.Usage.InputTokens || c.Usage.OutputTokens != v.Usage.OutputTokens || c.Usage.AllowanceUSD != v.Usage.AllowanceUSD {
		return nil, Usage{}, ErrReconciliationRejected
	}
	return v.Usage.CostUSD, v.Usage, nil
}

// ReconcileCall is the only transition from unknown to observed. Production
// installs no authoritative verifier (the provider exposes no reconciliation
// API), so this fails closed; hermetic tests may inject a simulated authority
// on the Ledger directly. The transition binds campaign/run/execution/call,
// provider, original request fingerprint, usage/cost and authority identity.
func (l *Ledger) ReconcileCall(ctx context.Context, campaignID, runID, callID string, claim ReconciliationClaim) error {
	if l == nil || l.db == nil || !validID(campaignID) || !validID(runID) || !validID(callID) {
		return ErrInvalid
	}
	if l.reconciler == nil {
		return ErrReconciliationUnavailable
	}
	return l.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		var current, model, created string
		var reserved float64
		err := conn.QueryRowContext(ctx, `SELECT state,model,reserved_cost_usd,created_at FROM campaign_calls WHERE campaign_id=? AND run_id=? AND call_id=?`, campaignID, runID, callID).Scan(&current, &model, &reserved, &created)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrCallNotFound
		}
		if err != nil {
			return err
		}
		switch {
		case current == string(CallObserved):
			return ErrCallObserved
		case current != string(CallUnknown):
			return ErrCallNotUnknown
		}
		fp := reconciliationFingerprint(campaignID, runID, "", callID, model, reserved, created)
		orig := ReconciliationOriginal{CampaignID: campaignID, RunID: runID, CallID: callID, Model: model, ReservedUSD: reserved, CreatedAt: created, RequestFingerprint: fp}
		if claim.CampaignID != campaignID || claim.RunID != runID || claim.ExecutionID != "" || claim.CallID != callID || claim.RequestFingerprint != fp {
			return ErrReconciliationRejected
		}
		verified, err := l.reconciler.VerifyReconciliation(ctx, orig, claim)
		if err != nil {
			return fmt.Errorf("%w: %v", ErrReconciliationRejected, err)
		}
		cost, usage, err := validateVerified(orig, claim, verified, l.db.Now())
		if err != nil {
			return err
		}
		used, err := evidenceUsed(ctx, conn, claim.EvidenceDigest)
		if err != nil {
			return err
		}
		if used {
			return ErrReconciliationEvidence
		}
		usageRaw, _ := json.Marshal(usage)
		if _, err := conn.ExecContext(ctx, `INSERT INTO campaign_call_reconciliation_evidence(campaign_id,run_id,execution_id,call_id,evidence_digest,authority,provider,request_fingerprint,evidence_usage_json,cost_usd,provenance,issued_at,created_at) VALUES(?,?,?,?,?,?,?,?,?,?,'measured',?,?)`,
			campaignID, runID, "", callID, claim.EvidenceDigest, verified.Authority, verified.Provider, fp, string(usageRaw), *cost, formatTime(verified.IssuedAt), formatTime(l.db.Now())); err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "unique") {
				return ErrReconciliationEvidence
			}
			return err
		}
		res, err := conn.ExecContext(ctx, `UPDATE campaign_calls SET state='observed',cost_usd=?,cost_provenance='measured',input_tokens=?,output_tokens=?,allowance_usd=?,billing_source=?,updated_at=? WHERE campaign_id=? AND run_id=? AND call_id=? AND state='unknown'`,
			*cost, usage.InputTokens, usage.OutputTokens, usage.AllowanceUSD, usage.BillingSource, formatTime(l.db.Now()), campaignID, runID, callID)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n != 1 {
			if err != nil {
				return err
			}
			return ErrCallNotUnknown
		}
		return nil
	})
}

func executionForCall(ctx context.Context, conn storage.Conn, campaignID, executionID string) (Execution, error) {
	e, err := scanExecution(conn.QueryRowContext(ctx, `SELECT `+executionColumns+` FROM campaign_executions WHERE campaign_id=? AND execution_id=?`, campaignID, executionID))
	if errors.Is(err, sql.ErrNoRows) {
		return Execution{}, ErrExecutionNotFound
	}
	return e, err
}

// ReserveExecutionCall reserves one physical provider call inside a replica
// execution domain, enforcing the same global cap, per-run cap, deadline,
// quarantine and unknown-cost stop as original calls.
func (l *Ledger) ReserveExecutionCall(ctx context.Context, campaignID, executionID, callID, model string, boundUSD float64) error {
	if l == nil || l.db == nil || !validID(campaignID) || !validID(executionID) || !validID(callID) || model == "" || !finitePositive(boundUSD) {
		return ErrInvalid
	}
	return l.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		c, err := getCampaign(ctx, conn, campaignID)
		if err != nil {
			return err
		}
		now := l.db.Now()
		c, expired, err := l.expireIfNeeded(ctx, conn, c, now)
		if err != nil {
			return err
		}
		if expired {
			return ErrCampaignDeadline
		}
		if c.status != "open" {
			return ErrCampaignClosed
		}
		if blocked, err := campaignBlocked(ctx, conn, campaignID); err != nil {
			return err
		} else if blocked {
			return ErrDomainQuarantined
		}
		e, err := executionForCall(ctx, conn, campaignID, executionID)
		if err != nil {
			return err
		}
		if e.Status != "active" {
			return ErrReplicaNotAllowed
		}
		var existing int
		if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_execution_calls WHERE campaign_id=? AND execution_id=? AND call_id=?`, campaignID, executionID, callID).Scan(&existing); err != nil {
			return err
		}
		if existing != 0 {
			return ErrCallReserved
		}
		runCommitted, runUnknown, err := committedUsage(ctx, conn, `campaign_id=? AND run_id=?`, campaignID, e.RunID)
		if err != nil {
			return err
		}
		if runUnknown != 0 {
			return ErrCostUnknown
		}
		globalCommitted, globalUnknown, err := committedUsage(ctx, conn, `campaign_id=?`, campaignID)
		if err != nil {
			return err
		}
		if globalUnknown != 0 {
			return ErrCostUnknown
		}
		if pendingGateway, err := uncertainGatewayRequest(ctx, conn); err != nil {
			return err
		} else if pendingGateway {
			return ErrCostUnknown
		}
		if exceeds(runCommitted, boundUSD, c.perRunCapUSD) || exceeds(globalCommitted, boundUSD, c.globalCapUSD) {
			return ErrBudgetExhausted
		}
		nowText := formatTime(now)
		_, err = conn.ExecContext(ctx, `INSERT INTO campaign_execution_calls(campaign_id,execution_id,call_id,model,state,reserved_cost_usd,created_at,updated_at) VALUES(?,?,?,?,'expected',?,?,?)`,
			campaignID, executionID, callID, model, boundUSD, nowText, nowText)
		return err
	})
}

func (l *Ledger) ObserveExecutionCall(ctx context.Context, campaignID, executionID, callID string, usage Usage) error {
	if l == nil || l.db == nil || !validID(campaignID) || !validID(executionID) || !validID(callID) {
		return ErrInvalid
	}
	state, cost, provenance, err := normalizeUsage(usage)
	if err != nil {
		return err
	}
	return l.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		var current string
		err := conn.QueryRowContext(ctx, `SELECT state FROM campaign_execution_calls WHERE campaign_id=? AND execution_id=? AND call_id=?`, campaignID, executionID, callID).Scan(&current)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrCallNotFound
		}
		if err != nil {
			return err
		}
		if current == string(CallObserved) {
			return ErrCallObserved
		}
		if current == string(CallUnknown) {
			return ErrCallReconciliationRequired
		}
		var costValue any
		if cost != nil {
			costValue = *cost
		}
		_, err = conn.ExecContext(ctx, `UPDATE campaign_execution_calls SET state=?,cost_usd=?,cost_provenance=?,input_tokens=?,output_tokens=?,allowance_usd=?,billing_source=?,updated_at=? WHERE campaign_id=? AND execution_id=? AND call_id=?`,
			string(state), costValue, string(provenance), usage.InputTokens, usage.OutputTokens, usage.AllowanceUSD, usage.BillingSource, formatTime(l.db.Now()), campaignID, executionID, callID)
		return err
	})
}

// ReconcileExecutionCall is the execution-domain counterpart of ReconcileCall.
func (l *Ledger) ReconcileExecutionCall(ctx context.Context, campaignID, executionID, callID string, claim ReconciliationClaim) error {
	if l == nil || l.db == nil || !validID(campaignID) || !validID(executionID) || !validID(callID) {
		return ErrInvalid
	}
	if l.reconciler == nil {
		return ErrReconciliationUnavailable
	}
	return l.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		var current, model, runID, created string
		var reserved float64
		err := conn.QueryRowContext(ctx, `SELECT c.state,c.model,c.reserved_cost_usd,c.created_at,e.run_id FROM campaign_execution_calls c JOIN campaign_executions e ON e.campaign_id=c.campaign_id AND e.execution_id=c.execution_id WHERE c.campaign_id=? AND c.execution_id=? AND c.call_id=?`, campaignID, executionID, callID).Scan(&current, &model, &reserved, &created, &runID)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrCallNotFound
		}
		if err != nil {
			return err
		}
		switch {
		case current == string(CallObserved):
			return ErrCallObserved
		case current != string(CallUnknown):
			return ErrCallNotUnknown
		}
		fp := reconciliationFingerprint(campaignID, runID, executionID, callID, model, reserved, created)
		orig := ReconciliationOriginal{CampaignID: campaignID, RunID: runID, ExecutionID: executionID, CallID: callID, Model: model, ReservedUSD: reserved, CreatedAt: created, RequestFingerprint: fp}
		if claim.CampaignID != campaignID || claim.RunID != runID || claim.ExecutionID != executionID || claim.CallID != callID || claim.RequestFingerprint != fp {
			return ErrReconciliationRejected
		}
		verified, err := l.reconciler.VerifyReconciliation(ctx, orig, claim)
		if err != nil {
			return fmt.Errorf("%w: %v", ErrReconciliationRejected, err)
		}
		cost, usage, err := validateVerified(orig, claim, verified, l.db.Now())
		if err != nil {
			return err
		}
		used, err := evidenceUsed(ctx, conn, claim.EvidenceDigest)
		if err != nil {
			return err
		}
		if used {
			return ErrReconciliationEvidence
		}
		usageRaw, _ := json.Marshal(usage)
		if _, err := conn.ExecContext(ctx, `INSERT INTO campaign_call_reconciliation_evidence(campaign_id,run_id,execution_id,call_id,evidence_digest,authority,provider,request_fingerprint,evidence_usage_json,cost_usd,provenance,issued_at,created_at) VALUES(?,?,?,?,?,?,?,?,?,?,'measured',?,?)`,
			campaignID, runID, executionID, callID, claim.EvidenceDigest, verified.Authority, verified.Provider, fp, string(usageRaw), *cost, formatTime(verified.IssuedAt), formatTime(l.db.Now())); err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "unique") {
				return ErrReconciliationEvidence
			}
			return err
		}
		res, err := conn.ExecContext(ctx, `UPDATE campaign_execution_calls SET state='observed',cost_usd=?,cost_provenance='measured',input_tokens=?,output_tokens=?,allowance_usd=?,billing_source=?,updated_at=? WHERE campaign_id=? AND execution_id=? AND call_id=? AND state='unknown'`,
			*cost, usage.InputTokens, usage.OutputTokens, usage.AllowanceUSD, usage.BillingSource, formatTime(l.db.Now()), campaignID, executionID, callID)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n != 1 {
			if err != nil {
				return err
			}
			return ErrCallNotUnknown
		}
		return nil
	})
}

func (l *Ledger) ReleaseExecutionCall(ctx context.Context, campaignID, executionID, callID string) error {
	if l == nil || l.db == nil || !validID(campaignID) || !validID(executionID) || !validID(callID) {
		return ErrInvalid
	}
	return l.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		var state string
		err := conn.QueryRowContext(ctx, `SELECT state FROM campaign_execution_calls WHERE campaign_id=? AND execution_id=? AND call_id=?`, campaignID, executionID, callID).Scan(&state)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrCallNotFound
		}
		if err != nil {
			return err
		}
		if state != string(CallExpected) {
			return ErrCallNotExpected
		}
		_, err = conn.ExecContext(ctx, `DELETE FROM campaign_execution_calls WHERE campaign_id=? AND execution_id=? AND call_id=?`, campaignID, executionID, callID)
		return err
	})
}
