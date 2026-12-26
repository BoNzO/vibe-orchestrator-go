package campaign

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func evidenceUsed(ctx context.Context, conn storage.Conn, digest string) (bool, error) {
	var n int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_call_reconciliations WHERE evidence_digest=?`, digest).Scan(&n); err != nil {
		return false, err
	}
	return n != 0, nil
}

// ReconcileCall is the only transition from unknown to observed. It requires
// measured usage and a single-use authoritative evidence digest; inference
// from a new root, VM, retry or local success is refused.
func (l *Ledger) ReconcileCall(ctx context.Context, campaignID, runID, callID string, usage Usage, evidenceDigest string) error {
	if l == nil || l.db == nil || !validID(campaignID) || !validID(runID) || !validID(callID) || !validDigest(evidenceDigest) ||
		usage.CostUSD == nil || usage.Provenance == ProvenanceEstimated || usage.Provenance == ProvenanceUnknown || usage.BillingSource == "" {
		return ErrInvalid
	}
	state, cost, provenance, err := normalizeUsage(usage)
	if err != nil || state != CallObserved || cost == nil || provenance != ProvenanceMeasured {
		return ErrInvalid
	}
	return l.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		var current string
		err := conn.QueryRowContext(ctx, `SELECT state FROM campaign_calls WHERE campaign_id=? AND run_id=? AND call_id=?`, campaignID, runID, callID).Scan(&current)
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
		used, err := evidenceUsed(ctx, conn, evidenceDigest)
		if err != nil {
			return err
		}
		if used {
			return ErrReconciliationEvidence
		}
		if _, err := conn.ExecContext(ctx, `INSERT INTO campaign_call_reconciliations(campaign_id,run_id,execution_id,call_id,evidence_digest,created_at) VALUES(?,?,?,?,?,?)`,
			campaignID, runID, "", callID, evidenceDigest, formatTime(l.db.Now())); err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "unique") {
				return ErrReconciliationEvidence
			}
			return err
		}
		res, err := conn.ExecContext(ctx, `UPDATE campaign_calls SET state='observed',cost_usd=?,cost_provenance=?,input_tokens=?,output_tokens=?,allowance_usd=?,billing_source=?,updated_at=? WHERE campaign_id=? AND run_id=? AND call_id=? AND state='unknown'`,
			*cost, string(provenance), usage.InputTokens, usage.OutputTokens, usage.AllowanceUSD, usage.BillingSource, formatTime(l.db.Now()), campaignID, runID, callID)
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
func (l *Ledger) ReconcileExecutionCall(ctx context.Context, campaignID, executionID, callID string, usage Usage, evidenceDigest string) error {
	if l == nil || l.db == nil || !validID(campaignID) || !validID(executionID) || !validID(callID) || !validDigest(evidenceDigest) ||
		usage.CostUSD == nil || usage.Provenance == ProvenanceEstimated || usage.Provenance == ProvenanceUnknown || usage.BillingSource == "" {
		return ErrInvalid
	}
	state, cost, provenance, err := normalizeUsage(usage)
	if err != nil || state != CallObserved || cost == nil || provenance != ProvenanceMeasured {
		return ErrInvalid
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
		switch {
		case current == string(CallObserved):
			return ErrCallObserved
		case current != string(CallUnknown):
			return ErrCallNotUnknown
		}
		used, err := evidenceUsed(ctx, conn, evidenceDigest)
		if err != nil {
			return err
		}
		if used {
			return ErrReconciliationEvidence
		}
		if _, err := conn.ExecContext(ctx, `INSERT INTO campaign_call_reconciliations(campaign_id,run_id,execution_id,call_id,evidence_digest,created_at) VALUES(?,?,?,?,?,?)`,
			campaignID, "", executionID, callID, evidenceDigest, formatTime(l.db.Now())); err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "unique") {
				return ErrReconciliationEvidence
			}
			return err
		}
		res, err := conn.ExecContext(ctx, `UPDATE campaign_execution_calls SET state='observed',cost_usd=?,cost_provenance=?,input_tokens=?,output_tokens=?,allowance_usd=?,billing_source=?,updated_at=? WHERE campaign_id=? AND execution_id=? AND call_id=? AND state='unknown'`,
			*cost, string(provenance), usage.InputTokens, usage.OutputTokens, usage.AllowanceUSD, usage.BillingSource, formatTime(l.db.Now()), campaignID, executionID, callID)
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
