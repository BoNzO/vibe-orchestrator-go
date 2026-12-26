package campaign

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

var simulatedAuthorityKey = []byte("m5-hermetic-simulated-provider-authority")

type simulatedReconciliationAuthority struct{}

func reconciliationProof(orig ReconciliationOriginal, claim ReconciliationClaim) string {
	payload, _ := json.Marshal(struct {
		CampaignID, RunID, ExecutionID, CallID, Provider, Fingerprint, Digest, Authority string
		Cost                                                                             float64
		Input, Output                                                                    int64
		Allowance                                                                        float64
		Billing                                                                          string
		IssuedAt                                                                         string
	}{claim.CampaignID, claim.RunID, claim.ExecutionID, claim.CallID, claim.Provider, orig.RequestFingerprint, claim.EvidenceDigest, claim.Authority, *claim.Usage.CostUSD, claim.Usage.InputTokens, claim.Usage.OutputTokens, claim.Usage.AllowanceUSD, claim.Usage.BillingSource, claim.IssuedAt.UTC().Format(time.RFC3339Nano)})
	mac := hmac.New(sha256.New, simulatedAuthorityKey)
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

func (simulatedReconciliationAuthority) VerifyReconciliation(_ context.Context, original ReconciliationOriginal, claim ReconciliationClaim) (VerifiedReconciliation, error) {
	if claim.Proof == "" || !hmac.Equal([]byte(claim.Proof), []byte(reconciliationProof(original, claim))) {
		return VerifiedReconciliation{}, errors.New("provider evidence proof rejected")
	}
	return VerifiedReconciliation{
		CampaignID: claim.CampaignID, RunID: claim.RunID, ExecutionID: claim.ExecutionID, CallID: claim.CallID,
		Provider: claim.Provider, RequestFingerprint: original.RequestFingerprint, EvidenceDigest: claim.EvidenceDigest,
		Authority: claim.Authority, Usage: claim.Usage, IssuedAt: claim.IssuedAt,
	}, nil
}

// signedClaim builds an authoritative claim after deriving the original
// request identity from the persisted ledger row.
func signedClaim(t *testing.T, l *Ledger, campaignID, runID, executionID, callID, provider string, cost float64, digest string, issuedAt time.Time) ReconciliationClaim {
	t.Helper()
	ctx := context.Background()
	var model, created string
	var reserved float64
	var err error
	if executionID == "" {
		err = l.db.QueryRowContext(ctx, `SELECT model,reserved_cost_usd,created_at FROM campaign_calls WHERE campaign_id=? AND run_id=? AND call_id=?`, campaignID, runID, callID).Scan(&model, &reserved, &created)
	} else {
		err = l.db.QueryRowContext(ctx, `SELECT model,reserved_cost_usd,created_at FROM campaign_execution_calls WHERE campaign_id=? AND execution_id=? AND call_id=?`, campaignID, executionID, callID).Scan(&model, &reserved, &created)
	}
	if err != nil {
		t.Fatal(err)
	}
	fp := reconciliationFingerprint(campaignID, runID, executionID, callID, model, reserved, created)
	orig := ReconciliationOriginal{CampaignID: campaignID, RunID: runID, ExecutionID: executionID, CallID: callID, Model: model, ReservedUSD: reserved, CreatedAt: created, RequestFingerprint: fp}
	usage := Usage{CostUSD: &cost, Provenance: ProvenanceMeasured, BillingSource: "go", InputTokens: 11, OutputTokens: 7, AllowanceUSD: 0.1}
	claim := ReconciliationClaim{
		CampaignID: campaignID, RunID: runID, ExecutionID: executionID, CallID: callID,
		Provider: provider, RequestFingerprint: fp, EvidenceDigest: digest,
		Authority: "simulated-provider-billing", Usage: usage, IssuedAt: issuedAt,
	}
	claim.Proof = reconciliationProof(orig, claim)
	return claim
}

func installSimulatedAuthority(l *Ledger) { l.reconciler = simulatedReconciliationAuthority{} }

func TestReconciliationFailClosedWithoutAuthority(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l, _ := openLedgerWithClock(t, clock)
	cfg := isolationConfig(clock, 1)
	if err := l.Start(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	admitOriginal(t, l, cfg.ID, 1, "exec-1", "run-1", privateRoot(t), "fix-1")
	if err := l.ReserveCall(ctx, cfg.ID, "run-1", "call-1", "model", 0.5); err != nil {
		t.Fatal(err)
	}
	if err := l.ObserveCall(ctx, cfg.ID, "run-1", "call-1", Usage{}); err != nil {
		t.Fatal(err)
	}
	claim := signedClaim(t, l, cfg.ID, "run-1", "", "call-1", "opencode-go", 0.2, strings.Repeat("a", 64), clock.t)
	if err := l.ReconcileCall(ctx, cfg.ID, "run-1", "call-1", claim); !errors.Is(err, ErrReconciliationUnavailable) {
		t.Fatalf("production reconciliation not unavailable: %v", err)
	}
	snap, _ := l.Snapshot(ctx, cfg.ID)
	if snap.Usage.Unknown != 1 || snap.Usage.CostUSD != 0 || snap.Usage.ReservedUSD != 0.5 {
		t.Fatalf("failed reconciliation changed state: %+v", snap.Usage)
	}
}

func TestReconciliationAuthorityBindsIdentityCostUsageAndSingleUse(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l, db := openLedgerWithClock(t, clock)
	installSimulatedAuthority(l)
	cfg := isolationConfig(clock, 1)
	if err := l.Start(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	admitOriginal(t, l, cfg.ID, 1, "exec-1", "run-1", privateRoot(t), "fix-1")
	if err := l.ReserveCall(ctx, cfg.ID, "run-1", "call-1", "model", 0.5); err != nil {
		t.Fatal(err)
	}
	if err := l.ObserveCall(ctx, cfg.ID, "run-1", "call-1", Usage{}); err != nil {
		t.Fatal(err)
	}
	digest := strings.Repeat("b", 64)
	good := signedClaim(t, l, cfg.ID, "run-1", "", "call-1", "opencode-go", 0.2, digest, clock.t)
	// Invented proof / digest valid but false content rejected.
	badProof := good
	badProof.Proof = strings.Repeat("0", 64)
	if err := l.ReconcileCall(ctx, cfg.ID, "run-1", "call-1", badProof); !errors.Is(err, ErrReconciliationRejected) {
		t.Fatalf("forged proof accepted: %v", err)
	}
	// Cost altered after authority signature rejected.
	badCost := good
	other := 0.9
	badCost.Usage.CostUSD = &other
	if err := l.ReconcileCall(ctx, cfg.ID, "run-1", "call-1", badCost); !errors.Is(err, ErrReconciliationRejected) {
		t.Fatalf("altered cost accepted: %v", err)
	}
	// Wrong identity/provider/fingerprint rejected.
	for _, mut := range []func(*ReconciliationClaim){
		func(c *ReconciliationClaim) { c.CallID = "other-call" },
		func(c *ReconciliationClaim) { c.Provider = "other-provider" },
		func(c *ReconciliationClaim) { c.RequestFingerprint = strings.Repeat("c", 64) },
		func(c *ReconciliationClaim) { c.Authority = "" },
		func(c *ReconciliationClaim) { c.EvidenceDigest = "not-a-digest" },
		func(c *ReconciliationClaim) { c.Usage.Provenance = ProvenanceEstimated },
		func(c *ReconciliationClaim) { c.IssuedAt = clock.t.Add(time.Hour) },
	} {
		bad := good
		mut(&bad)
		if err := l.ReconcileCall(ctx, cfg.ID, "run-1", "call-1", bad); !errors.Is(err, ErrReconciliationRejected) && !errors.Is(err, ErrInvalid) {
			// Some mutations invalidate the HMAC first; ensure none accept.
			t.Fatalf("mutated claim accepted: %+v err=%v", bad, err)
		}
	}
	// Crash/failed update after evidence insert must roll back atomically.
	if _, err := db.ExecContext(ctx, `CREATE TRIGGER fault_reconcile_update BEFORE UPDATE ON campaign_calls BEGIN SELECT RAISE(ABORT, 'database or disk is full'); END;`); err != nil {
		t.Fatal(err)
	}
	if err := l.ReconcileCall(ctx, cfg.ID, "run-1", "call-1", good); err == nil || !strings.Contains(err.Error(), "database or disk is full") {
		t.Fatalf("failed transition not reported: %v", err)
	}
	snap, _ := l.Snapshot(ctx, cfg.ID)
	if snap.Usage.Unknown != 1 || snap.Usage.ReservedUSD != 0.5 {
		t.Fatalf("failed transition lost unknown reservation: %+v", snap.Usage)
	}
	var evidenceCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_call_reconciliation_evidence WHERE evidence_digest=?`, digest).Scan(&evidenceCount); err != nil || evidenceCount != 0 {
		t.Fatalf("failed transition consumed/kept evidence: %d err=%v", evidenceCount, err)
	}
	if _, err := db.ExecContext(ctx, `DROP TRIGGER fault_reconcile_update`); err != nil {
		t.Fatal(err)
	}
	if err := l.ReconcileCall(ctx, cfg.ID, "run-1", "call-1", good); err != nil {
		t.Fatalf("authoritative reconciliation refused: %v", err)
	}
	snap, _ = l.Snapshot(ctx, cfg.ID)
	if snap.Usage.Observed != 1 || snap.Usage.Unknown != 0 || snap.Usage.CostUSD != 0.2 || snap.Usage.ReservedUSD != 0 {
		t.Fatalf("reconciled state wrong: %+v", snap.Usage)
	}
	// Reusing evidence on another unknown call rejected.
	if err := l.ReserveCall(ctx, cfg.ID, "run-1", "call-2", "model", 0.5); err != nil {
		t.Fatal(err)
	}
	if err := l.ObserveCall(ctx, cfg.ID, "run-1", "call-2", Usage{}); err != nil {
		t.Fatal(err)
	}
	reuse := signedClaim(t, l, cfg.ID, "run-1", "", "call-2", "opencode-go", 0.2, digest, clock.t)
	if err := l.ReconcileCall(ctx, cfg.ID, "run-1", "call-2", reuse); !errors.Is(err, ErrReconciliationEvidence) {
		t.Fatalf("reused evidence accepted: %v", err)
	}
	// Evidence history is immutable.
	if _, err := db.ExecContext(ctx, `UPDATE campaign_call_reconciliation_evidence SET cost_usd=9 WHERE evidence_digest=?`, digest); err == nil {
		t.Fatal("evidence update accepted")
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM campaign_call_reconciliation_evidence WHERE evidence_digest=?`, digest); err == nil {
		t.Fatal("evidence delete accepted")
	}
}

func TestReconciliationExecutionDomainBinding(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l, _, _, _ := replicaSetup(t, clock, 1, 3.21)
	installSimulatedAuthority(l)
	if err := l.ReserveExecutionCall(ctx, "iso", "rep-1", "rcall-1", "model", 0.5); err != nil {
		t.Fatal(err)
	}
	if err := l.ObserveExecutionCall(ctx, "iso", "rep-1", "rcall-1", Usage{}); err != nil {
		t.Fatal(err)
	}
	claim := signedClaim(t, l, "iso", "run-1r", "rep-1", "rcall-1", "opencode-go", 0.25, strings.Repeat("d", 64), clock.t)
	if err := l.ReconcileExecutionCall(ctx, "iso", "rep-1", "rcall-1", claim); err != nil {
		t.Fatal(err)
	}
	snap, _ := l.Snapshot(ctx, "iso")
	if snap.Usage.Observed != 1 || snap.Usage.CostUSD != 0.25 || snap.Usage.ReservedUSD != 0 {
		t.Fatalf("execution reconciliation state: %+v", snap.Usage)
	}
	if err := l.ReconcileExecutionCall(ctx, "iso", "rep-1", "rcall-1", claim); !errors.Is(err, ErrCallObserved) {
		t.Fatalf("second execution reconciliation accepted: %v", err)
	}
	var fp string
	if err := l.db.QueryRowContext(ctx, `SELECT request_fingerprint FROM campaign_call_reconciliation_evidence WHERE execution_id='rep-1'`).Scan(&fp); err != nil || len(fp) != 64 {
		t.Fatalf("execution evidence binding missing: %q err=%v", fp, err)
	}
	if err := l.ReconcileCall(ctx, "iso", "missing", "missing", claim); !errors.Is(err, ErrCallNotFound) {
		t.Fatalf("missing call error: %v", err)
	}
	_ = fmt.Sprintf("%v", claim)
}
