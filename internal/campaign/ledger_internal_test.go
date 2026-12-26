package campaign

import (
	"context"
	"errors"
	"math"
	"strings"
	"sync"
	"testing"
	"time"
)

func mustStart(t *testing.T, l *Ledger, cfg Config) {
	t.Helper()
	if err := l.Start(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
}

func mustAdmit(t *testing.T, l *Ledger, campaignID string, slot int, runID string) {
	t.Helper()
	if err := l.AdmitRun(context.Background(), campaignID, slot, runID); err != nil {
		t.Fatal(err)
	}
}

func mustReserve(t *testing.T, l *Ledger, campaignID, runID, callID, model string, bound float64) {
	t.Helper()
	if err := l.ReserveCall(context.Background(), campaignID, runID, callID, model, bound); err != nil {
		t.Fatal(err)
	}
}

func TestCampaignStartAndAdmissionOrder(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l, _ := openLedgerWithClock(t, clock)
	if _, err := New(nil); !errors.Is(err, ErrInvalid) {
		t.Fatal("nil database accepted")
	}
	cfg := testConfig(clock)
	if err := l.Start(ctx, Config{}); !errors.Is(err, ErrInvalid) {
		t.Fatal("invalid config accepted")
	}
	past := testConfig(clock)
	past.Deadline = clock.t.Add(-time.Second)
	if err := l.Start(ctx, past); !errors.Is(err, ErrInvalid) {
		t.Fatal("past deadline accepted")
	}
	if err := l.Start(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	if err := l.Start(ctx, cfg); !errors.Is(err, ErrCampaignExists) {
		t.Fatalf("duplicate campaign: %v", err)
	}
	if err := l.AdmitRun(ctx, "bad id", 1, "run-a"); !errors.Is(err, ErrInvalid) {
		t.Fatal("invalid campaign accepted")
	}
	if err := l.AdmitRun(ctx, "m5", 2, "run-b"); !errors.Is(err, ErrRunOutOfOrder) {
		t.Fatalf("slot 2 before slot 1: %v", err)
	}
	mustAdmit(t, l, "m5", 1, "run-a")
	if err := l.AdmitRun(ctx, "m5", 1, "run-a2"); !errors.Is(err, ErrRunAlreadyStarted) {
		t.Fatalf("duplicate slot: %v", err)
	}
	if err := l.AdmitRun(ctx, "m5", 2, "run-a"); !errors.Is(err, ErrRunAlreadyStarted) {
		t.Fatalf("duplicate run id: %v", err)
	}
	mustAdmit(t, l, "m5", 2, "run-b")
	mustAdmit(t, l, "m5", 3, "run-c")
	if err := l.AdmitRun(ctx, "m5", 4, "run-d"); !errors.Is(err, ErrRunNotFound) {
		t.Fatalf("missing slot: %v", err)
	}
}

func TestCampaignDeadlineTransition(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l, _ := openLedgerWithClock(t, clock)
	cfg := testConfig(clock)
	cfg.Slots = cfg.Slots[:2]
	mustStart(t, l, cfg)
	mustAdmit(t, l, "m5", 1, "run-a")
	mustReserve(t, l, "m5", "run-a", "call-a", "model", 1.0)
	expired, err := l.EnforceDeadline(ctx, "m5")
	if err != nil || expired {
		t.Fatalf("premature deadline: expired=%v err=%v", expired, err)
	}
	if _, err := l.EnforceDeadline(ctx, "bad id"); !errors.Is(err, ErrInvalid) {
		t.Fatal("invalid deadline id accepted")
	}
	clock.t = clock.t.Add(time.Hour + time.Second)
	if err := l.AdmitRun(ctx, "m5", 2, "run-b"); !errors.Is(err, ErrCampaignDeadline) {
		t.Fatalf("admission after deadline: %v", err)
	}
	if err := l.ReserveCall(ctx, "m5", "run-a", "call-b", "model", 1.0); !errors.Is(err, ErrCampaignDeadline) {
		t.Fatalf("reservation after deadline: %v", err)
	}
	expired, err = l.EnforceDeadline(ctx, "m5")
	if err != nil || !expired {
		t.Fatalf("deadline not enforced: expired=%v err=%v", expired, err)
	}
	again, err := l.EnforceDeadline(ctx, "m5")
	if err != nil || !again {
		t.Fatalf("expired campaign not idempotent: %v %v", again, err)
	}
	if _, err := l.EnforceDeadline(ctx, "missing"); !errors.Is(err, ErrCampaignNotFound) {
		t.Fatalf("missing campaign deadline: %v", err)
	}
	snap, err := l.Snapshot(ctx, "m5")
	if err != nil {
		t.Fatal(err)
	}
	if snap.Status != "expired" || snap.Runs[0].Status != RunTimedOut || snap.Runs[1].Status != RunCampaignTimeout {
		t.Fatalf("deadline statuses: %+v", snap.Runs)
	}
	if len(snap.Calls) != 1 || snap.Calls[0].State != CallUnknown || snap.Calls[0].Provenance != ProvenanceUnknown {
		t.Fatalf("pending call not marked unknown: %+v", snap.Calls)
	}
}

func TestCampaignPerCallAccountingAndCaps(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l, _ := openLedgerWithClock(t, clock)
	cfg := testConfig(clock)
	cfg.Slots = cfg.Slots[:1]
	mustStart(t, l, cfg)
	mustAdmit(t, l, "m5", 1, "run-a")
	invalid := Usage{}
	if _, _, _, err := normalizeUsage(invalid); err != nil {
		t.Fatal("empty usage rejected")
	}
	for _, g := range []struct {
		campaign, run, call, model string
		bound                      float64
	}{
		{"bad id", "run-a", "c", "model", 1}, {"m5", "bad id", "c", "model", 1}, {"m5", "run-a", "bad id", "model", 1},
		{"m5", "run-a", "c", " ", 1}, {"m5", "run-a", "c", "model", 0}, {"m5", "run-a", "c", "model", math.NaN()}, {"m5", "run-a", "c", "model", math.Inf(1)},
	} {
		if err := l.ReserveCall(ctx, g.campaign, g.run, g.call, g.model, g.bound); !errors.Is(err, ErrInvalid) {
			t.Fatalf("invalid reservation accepted: %+v err=%v", g, err)
		}
	}
	if err := l.ReserveCall(ctx, "m5", "missing", "c", "model", 1); !errors.Is(err, ErrRunNotFound) {
		t.Fatal("unknown run reservation")
	}
	mustReserve(t, l, "m5", "run-a", "call-1", "model", 2.0)
	mustReserve(t, l, "m5", "run-a", "call-2", "model", 1.21)
	if err := l.ReserveCall(ctx, "m5", "run-a", "call-3", "model", 0.01); !errors.Is(err, ErrBudgetExhausted) {
		t.Fatalf("per-run cap exceeded: %v", err)
	}
	if err := l.ReserveCall(ctx, "m5", "run-a", "call-1", "model", 0.01); !errors.Is(err, ErrCallReserved) {
		t.Fatalf("duplicate call: %v", err)
	}
	if err := l.ObserveCall(ctx, "bad id", "run-a", "call-1", Usage{}); !errors.Is(err, ErrInvalid) {
		t.Fatal("invalid observe id accepted")
	}
	if err := l.ObserveCall(ctx, "m5", "missing", "call-1", Usage{}); !errors.Is(err, ErrCallNotFound) {
		t.Fatal("missing call accepted")
	}
	cost := 1.5
	if err := l.ObserveCall(ctx, "m5", "run-a", "call-1", Usage{CostUSD: &cost, AllowanceUSD: 0.1, BillingSource: "go", InputTokens: 10, OutputTokens: 5}); err != nil {
		t.Fatal(err)
	}
	if err := l.ObserveCall(ctx, "m5", "run-a", "call-1", Usage{CostUSD: &cost}); !errors.Is(err, ErrCallObserved) {
		t.Fatalf("second observation: %v", err)
	}
	if err := l.ObserveCall(ctx, "m5", "run-a", "call-2", Usage{}); err != nil {
		t.Fatal(err)
	}
	if err := l.ReserveCall(ctx, "m5", "run-a", "call-4", "model", 0.01); !errors.Is(err, ErrCostUnknown) {
		t.Fatalf("unknown cost did not block: %v", err)
	}
	snap, err := l.Snapshot(ctx, "m5")
	if err != nil {
		t.Fatal(err)
	}
	if snap.Usage.Unknown != 1 || snap.Usage.Observed != 1 || snap.Usage.CostUSD != 1.5 || snap.Usage.ReservedUSD != 1.21 || snap.Usage.Provenance != ProvenanceUnknown {
		t.Fatalf("campaign usage: %+v", snap.Usage)
	}
	if err := l.CompleteRun(ctx, "m5", "run-a", RunCompleted); !errors.Is(err, ErrCostUnknown) {
		t.Fatalf("unknown call allowed completion: %v", err)
	}
	if err := l.ObserveCall(ctx, "m5", "run-a", "call-2", Usage{CostUSD: func() *float64 { v := 0.5; return &v }(), BillingSource: "go"}); !errors.Is(err, ErrCallReconciliationRequired) {
		t.Fatalf("unknown inferred observed without evidence: %v", err)
	}
	reconciled := 0.5
	if err := l.ReconcileCall(ctx, "m5", "run-a", "call-2", Usage{CostUSD: &reconciled, Provenance: ProvenanceMeasured, BillingSource: "go"}, strings.Repeat("f", 64)); err != nil {
		t.Fatalf("authoritative reconciliation refused: %v", err)
	}
	if err := l.ReconcileCall(ctx, "m5", "run-a", "call-2", Usage{CostUSD: &reconciled, Provenance: ProvenanceMeasured, BillingSource: "go"}, strings.Repeat("f", 64)); !errors.Is(err, ErrCallObserved) {
		t.Fatalf("double settlement accepted: %v", err)
	}
	if err := l.CompleteRun(ctx, "m5", "run-a", RunCompleted); err != nil {
		t.Fatal(err)
	}
	if err := l.ReserveCall(ctx, "m5", "run-a", "call-5", "model", 0.01); !errors.Is(err, ErrRunNotRunning) {
		t.Fatalf("reserve after completion: %v", err)
	}
}

func TestCampaignObserveValidationAndCompletePending(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l, _ := openLedgerWithClock(t, clock)
	cfg := testConfig(clock)
	cfg.Slots = cfg.Slots[:1]
	mustStart(t, l, cfg)
	mustAdmit(t, l, "m5", 1, "run-a")
	mustReserve(t, l, "m5", "run-a", "call-1", "model", 1.0)
	if err := l.CompleteRun(ctx, "m5", "run-a", RunCompleted); !errors.Is(err, ErrCallPending) {
		t.Fatalf("pending call did not block completion: %v", err)
	}
	if err := l.CompleteRun(ctx, "m5", "run-a", RunPending); !errors.Is(err, ErrInvalid) {
		t.Fatal("non-terminal completion accepted")
	}
	if err := l.CompleteRun(ctx, "m5", "missing", RunCompleted); !errors.Is(err, ErrRunNotFound) {
		t.Fatal("missing run completion accepted")
	}
	badCosts := []Usage{
		{CostUSD: func() *float64 { v := -1.0; return &v }(), Provenance: ProvenanceMeasured},
		{CostUSD: func() *float64 { v := math.NaN(); return &v }()},
		{AllowanceUSD: -1}, {InputTokens: -1}, {OutputTokens: -1},
		{CostUSD: func() *float64 { v := 1.0; return &v }(), Provenance: ProvenanceUnknown},
		{CostUSD: func() *float64 { v := 1.0; return &v }(), Provenance: "other"},
	}
	for _, u := range badCosts {
		if err := l.ObserveCall(ctx, "m5", "run-a", "call-1", u); !errors.Is(err, ErrInvalid) {
			t.Fatalf("invalid usage accepted: %+v err=%v", u, err)
		}
	}
	if err := l.ObserveCall(ctx, "m5", "run-a", "call-1", Usage{}); err != nil {
		t.Fatal(err)
	}
	if err := l.CompleteRun(ctx, "m5", "run-a", RunCompleted); !errors.Is(err, ErrCostUnknown) {
		t.Fatalf("unknown call allowed completion: %v", err)
	}
	if err := l.ReconcileCall(ctx, "m5", "run-a", "call-1", Usage{}, strings.Repeat("a", 64)); !errors.Is(err, ErrInvalid) {
		t.Fatalf("reconciliation without cost accepted: %v", err)
	}
	zero := 0.0
	if err := l.ReconcileCall(ctx, "m5", "run-a", "call-1", Usage{CostUSD: &zero, Provenance: ProvenanceMeasured, BillingSource: "go"}, strings.Repeat("a", 64)); err != nil {
		t.Fatal(err)
	}
	if err := l.CompleteRun(ctx, "m5", "run-a", RunCompleted); err != nil {
		t.Fatal(err)
	}
	if err := l.CompleteRun(ctx, "m5", "run-a", RunCompleted); !errors.Is(err, ErrRunNotRunning) {
		t.Fatal("completed run completed twice")
	}
}

func TestCampaignGlobalCapAndConcurrency(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l, _ := openLedgerWithClock(t, clock)
	cfg := testConfig(clock)
	cfg.Slots = append(cfg.Slots, Slot{Slot: 4, Block: "P1-R2", Project: "P1", Repetition: 2, Position: 1, Arm: "A"})
	mustStart(t, l, cfg)
	runs := []string{"run-a", "run-b", "run-c", "run-d"}
	for i, run := range runs {
		mustAdmit(t, l, "m5", i+1, run)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 16)
	successes := 0
	var mu sync.Mutex
	for _, run := range runs {
		for i := 0; i < 4; i++ {
			wg.Add(1)
			go func(run string, i int) {
				defer wg.Done()
				err := l.ReserveCall(ctx, "m5", run, "call-"+run+"-"+string(rune('0'+i)), "model", 1.0)
				if err == nil {
					mu.Lock()
					successes++
					mu.Unlock()
					return
				}
				if !errors.Is(err, ErrBudgetExhausted) {
					errs <- err
				}
			}(run, i)
		}
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("unexpected concurrent error: %v", err)
	}
	if successes != 10 {
		t.Fatalf("successful reservations = %d, want 10", successes)
	}
	snap, err := l.Snapshot(ctx, "m5")
	if err != nil {
		t.Fatal(err)
	}
	if snap.Usage.ReservedUSD != 10.0 || snap.Usage.Calls != 10 {
		t.Fatalf("global cap snapshot: %+v", snap.Usage)
	}
}

func TestCampaignAdmissionGlobalCapAndClosedStatus(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l, db := openLedgerWithClock(t, clock)
	cfg := testConfig(clock)
	cfg.GlobalCapUSD, cfg.PerRunCapUSD = 2.0, 2.0
	cfg.Slots = cfg.Slots[:2]
	mustStart(t, l, cfg)
	mustAdmit(t, l, "m5", 1, "run-a")
	mustReserve(t, l, "m5", "run-a", "call-1", "model", 2.0)
	cost := 2.0
	if err := l.ObserveCall(ctx, "m5", "run-a", "call-1", Usage{CostUSD: &cost}); err != nil {
		t.Fatal(err)
	}
	if err := l.AdmitRun(ctx, "m5", 2, "run-b"); !errors.Is(err, ErrBudgetExhausted) {
		t.Fatalf("admission after global cap: %v", err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE campaigns SET status='closed' WHERE id='m5'`); err != nil {
		t.Fatal(err)
	}
	if err := l.AdmitRun(ctx, "m5", 2, "run-b"); !errors.Is(err, ErrCampaignClosed) {
		t.Fatalf("closed campaign admission: %v", err)
	}
}

func TestCampaignSnapshotAggregatesAndValidation(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l, _ := openLedgerWithClock(t, clock)
	mustStart(t, l, testConfig(clock))
	mustAdmit(t, l, "m5", 1, "run-a")
	mustAdmit(t, l, "m5", 2, "run-b")
	mustAdmit(t, l, "m5", 3, "run-c")
	mustReserve(t, l, "m5", "run-a", "call-a1", "deepseek", 2.0)
	mustReserve(t, l, "m5", "run-a", "call-a2", "deepseek", 1.0)
	mustReserve(t, l, "m5", "run-b", "call-b1", "deepseek", 0.75)
	mustReserve(t, l, "m5", "run-c", "call-c1", "haiku", 0.5)
	costA1 := 1.25
	if err := l.ObserveCall(ctx, "m5", "run-a", "call-a1", Usage{CostUSD: &costA1, AllowanceUSD: 0.1, BillingSource: "go", InputTokens: 10, OutputTokens: 5}); err != nil {
		t.Fatal(err)
	}
	costA2 := 0.5
	if err := l.ObserveCall(ctx, "m5", "run-a", "call-a2", Usage{CostUSD: &costA2, Provenance: ProvenanceEstimated, InputTokens: 2, OutputTokens: 3}); err != nil {
		t.Fatal(err)
	}
	if err := l.ObserveCall(ctx, "m5", "run-c", "call-c1", Usage{}); err != nil {
		t.Fatal(err)
	}
	snap, err := l.Snapshot(ctx, "m5")
	if err != nil {
		t.Fatal(err)
	}
	if snap.Usage.Calls != 4 || snap.Usage.Expected != 1 || snap.Usage.Observed != 2 || snap.Usage.Unknown != 1 || snap.Usage.CostUSD != 1.75 || snap.Usage.ReservedUSD != 1.25 || snap.Usage.AllowanceUSD != 0.1 || snap.Usage.InputTokens != 12 || snap.Usage.OutputTokens != 8 || snap.Usage.Provenance != ProvenanceUnknown {
		t.Fatalf("campaign usage: %+v", snap.Usage)
	}
	if len(snap.Runs) != 3 || len(snap.Arms) != 3 || len(snap.Calls) != 4 {
		t.Fatalf("snapshot sizes: %+v", snap)
	}
	if snap.Runs[0].Usage.Provenance != ProvenanceEstimated || snap.Runs[1].Usage.Expected != 1 || snap.Runs[2].Usage.Unknown != 1 {
		t.Fatalf("run usage: %+v", snap.Runs)
	}
	if snap.Arms[0].Arm != "A" || snap.Arms[0].Usage.CostUSD != 1.75 || snap.Arms[1].Usage.Expected != 1 || snap.Arms[2].Usage.Unknown != 1 {
		t.Fatalf("arm usage: %+v", snap.Arms)
	}
	if _, err := l.Snapshot(ctx, "bad id"); !errors.Is(err, ErrInvalid) {
		t.Fatal("invalid snapshot id accepted")
	}
	if _, err := l.Snapshot(ctx, "missing"); !errors.Is(err, ErrCampaignNotFound) {
		t.Fatal("missing snapshot accepted")
	}
}

func TestCampaignUsageHelperBranches(t *testing.T) {
	var s UsageSummary
	recordUsage(&s, Call{State: CallObserved, ReservedUSD: 0.25})
	recordUsage(&s, Call{State: CallObserved, CostUSD: func() *float64 { v := 0.5; return &v }(), Provenance: ProvenanceEstimated})
	recordUsage(&s, Call{State: CallExpected, ReservedUSD: 0.5})
	recordUsage(&s, Call{State: CallUnknown, ReservedUSD: 0.75})
	finalizeUsage(&s)
	if s.Unknown != 2 || s.ReservedUSD != 1.5 || s.CostUSD != 0.5 || s.Provenance != ProvenanceUnknown {
		t.Fatalf("usage helper: %+v", s)
	}
}
