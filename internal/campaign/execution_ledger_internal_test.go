package campaign

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func replicaSetup(t *testing.T, clock *mutableClock, slots int, capUSD float64) (*Ledger, Config, string, string) {
	t.Helper()
	ctx := context.Background()
	l, _ := openLedgerWithClock(t, clock)
	cfg := isolationConfig(clock, slots)
	cfg.GlobalCapUSD, cfg.PerRunCapUSD = capUSD, capUSD
	if err := l.Start(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	root1, root2 := privateRoot(t), privateRoot(t)
	admitOriginal(t, l, "iso", 1, "exec-1", "run-1", root1, "fix-1")
	digest := strings.Repeat("a", 64)
	if err := l.InvalidateOriginalExecution(ctx, "iso", "exec-1", digest); err != nil {
		t.Fatal(err)
	}
	proof := ReplicaProof{NoProviderRequestSent: true, NoUncertainEffects: true, NoProductiveWork: true, NoUnknownCost: true, ReservationReleased: true, EvidenceDigest: digest}
	if err := l.RegisterReplicaExecution(ctx, "iso", "exec-1", "rep-1", "run-1r", root2, "fix-r1", proof); err != nil {
		t.Fatal(err)
	}
	return l, cfg, root1, root2
}

func TestExecutionCallsShareGlobalBudgetAndNeverDoubleCharge(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l, cfg, _, _ := replicaSetup(t, clock, 2, 2.0)
	if err := l.AdmitRunWithRoot(ctx, cfg.ID, 2, "run-2", privateRoot(t), "fix-2"); err != nil {
		t.Fatal(err)
	}
	// Replica reservation consumes the global budget; original slot 2 sees it.
	if err := l.ReserveExecutionCall(ctx, cfg.ID, "rep-1", "rcall-1", "model", 1.5); err != nil {
		t.Fatal(err)
	}
	if err := l.ReserveCall(ctx, cfg.ID, "run-2", "call-2", "model", 0.6); !errors.Is(err, ErrBudgetExhausted) {
		t.Fatalf("global cap ignored replica reservation: %v", err)
	}
	// Duplicate reservation id is refused; release is allowed only while expected.
	if err := l.ReserveExecutionCall(ctx, cfg.ID, "rep-1", "rcall-1", "model", 1.5); !errors.Is(err, ErrCallReserved) {
		t.Fatalf("duplicate execution call reserved: %v", err)
	}
	cost := 0.9
	if err := l.ObserveExecutionCall(ctx, cfg.ID, "rep-1", "rcall-1", Usage{CostUSD: &cost, BillingSource: "go"}); err != nil {
		t.Fatal(err)
	}
	if err := l.ObserveExecutionCall(ctx, cfg.ID, "rep-1", "rcall-1", Usage{CostUSD: &cost, BillingSource: "go"}); !errors.Is(err, ErrCallObserved) {
		t.Fatalf("double settlement accepted: %v", err)
	}
	if err := l.ReleaseExecutionCall(ctx, cfg.ID, "rep-1", "rcall-1"); !errors.Is(err, ErrCallNotExpected) {
		t.Fatalf("observed execution call released: %v", err)
	}
	snap, err := l.Snapshot(ctx, cfg.ID)
	if err != nil {
		t.Fatal(err)
	}
	if snap.Usage.Observed != 1 || snap.Usage.CostUSD != 0.9 || snap.Usage.ReservedUSD != 0 || snap.Usage.Calls != 1 {
		t.Fatalf("global snapshot missed replica cost: %+v", snap.Usage)
	}
	// Remaining global headroom allows 1.1, not 1.2.
	if err := l.ReserveExecutionCall(ctx, cfg.ID, "rep-1", "rcall-2", "model", 1.2); !errors.Is(err, ErrBudgetExhausted) {
		t.Fatalf("cap exceeded after replica settlement: %v", err)
	}
	if err := l.ReserveExecutionCall(ctx, cfg.ID, "rep-1", "rcall-2", "model", 1.1); err != nil {
		t.Fatal(err)
	}
	if err := l.ReleaseExecutionCall(ctx, cfg.ID, "rep-1", "rcall-2"); err != nil {
		t.Fatalf("expected release refused: %v", err)
	}
	// Invalid inputs refused.
	if err := l.ReserveExecutionCall(ctx, cfg.ID, "missing", "c", "m", 1); !errors.Is(err, ErrExecutionNotFound) {
		t.Fatal("missing execution accepted")
	}
	if err := l.ReleaseExecutionCall(ctx, cfg.ID, "rep-1", "missing"); !errors.Is(err, ErrCallNotFound) {
		t.Fatal("missing release accepted")
	}
	if err := l.ObserveExecutionCall(ctx, cfg.ID, "rep-1", "missing", Usage{}); !errors.Is(err, ErrCallNotFound) {
		t.Fatal("missing observation accepted")
	}
}

func TestExecutionUnknownBlocksCompletionAndRequiresSingleUseEvidence(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l, cfg, _, _ := replicaSetup(t, clock, 1, 3.21)
	if err := l.ReserveExecutionCall(ctx, cfg.ID, "rep-1", "rcall-1", "model", 0.5); err != nil {
		t.Fatal(err)
	}
	if err := l.ObserveExecutionCall(ctx, cfg.ID, "rep-1", "rcall-1", Usage{}); err != nil {
		t.Fatal(err)
	}
	// Unknown replica reservation retains exposure and blocks new calls.
	if err := l.ReserveExecutionCall(ctx, cfg.ID, "rep-1", "rcall-2", "model", 0.1); !errors.Is(err, ErrCostUnknown) {
		t.Fatalf("unknown did not block execution admission: %v", err)
	}
	if err := l.CompleteRun(ctx, cfg.ID, "run-1", RunCompleted); !errors.Is(err, ErrCostUnknown) {
		t.Fatalf("unknown replica call allowed false completion: %v", err)
	}
	if err := l.ObserveExecutionCall(ctx, cfg.ID, "rep-1", "rcall-1", Usage{CostUSD: func() *float64 { v := 0.2; return &v }(), BillingSource: "go"}); !errors.Is(err, ErrCallReconciliationRequired) {
		t.Fatalf("unknown inferred observed: %v", err)
	}
	evidence := strings.Repeat("b", 64)
	if err := l.ReconcileExecutionCall(ctx, cfg.ID, "rep-1", "rcall-1", Usage{CostUSD: func() *float64 { v := 0.2; return &v }(), Provenance: ProvenanceEstimated, BillingSource: "go"}, evidence); !errors.Is(err, ErrInvalid) {
		t.Fatalf("estimated reconciliation accepted: %v", err)
	}
	cost := 0.2
	if err := l.ReconcileExecutionCall(ctx, cfg.ID, "rep-1", "rcall-1", Usage{CostUSD: &cost, Provenance: ProvenanceMeasured, BillingSource: "go"}, evidence); err != nil {
		t.Fatal(err)
	}
	if err := l.ReconcileExecutionCall(ctx, cfg.ID, "rep-1", "rcall-1", Usage{CostUSD: &cost, Provenance: ProvenanceMeasured, BillingSource: "go"}, evidence); !errors.Is(err, ErrCallObserved) {
		t.Fatalf("second reconciliation accepted: %v", err)
	}
	// The same evidence digest cannot settle a second physical call.
	if err := l.ReserveCall(ctx, cfg.ID, "run-1", "call-1", "model", 0.5); err != nil {
		t.Fatal(err)
	}
	if err := l.ObserveCall(ctx, cfg.ID, "run-1", "call-1", Usage{}); err != nil {
		t.Fatal(err)
	}
	if err := l.ReconcileCall(ctx, cfg.ID, "run-1", "call-1", Usage{CostUSD: &cost, Provenance: ProvenanceMeasured, BillingSource: "go"}, evidence); !errors.Is(err, ErrReconciliationEvidence) {
		t.Fatalf("reused evidence accepted: %v", err)
	}
	if err := l.ReconcileCall(ctx, cfg.ID, "run-1", "call-1", Usage{CostUSD: &cost, Provenance: ProvenanceMeasured, BillingSource: "go"}, strings.Repeat("c", 64)); err != nil {
		t.Fatal(err)
	}
	if err := l.CompleteRun(ctx, cfg.ID, "run-1", RunCompleted); err != nil {
		t.Fatalf("completion after reconciliation refused: %v", err)
	}
	// Observed rows are immutable at the database as well as in Go.
	if _, err := l.db.ExecContext(ctx, `UPDATE campaign_execution_calls SET cost_usd=9 WHERE campaign_id=? AND execution_id='rep-1' AND call_id='rcall-1'`, cfg.ID); err == nil {
		t.Fatal("observed execution call mutated")
	}
	if _, err := l.db.ExecContext(ctx, `UPDATE campaign_calls SET cost_usd=9 WHERE campaign_id=? AND run_id='run-1' AND call_id='call-1'`, cfg.ID); err == nil {
		t.Fatal("observed call mutated")
	}
}
