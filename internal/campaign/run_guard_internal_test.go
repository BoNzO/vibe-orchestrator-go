package campaign

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
)

func TestRunGuardReservesObservesAndReleasesForFixedRun(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l, _ := openLedgerWithClock(t, clock)
	if _, err := l.RunGuard("bad id", "run-a", "A"); !errors.Is(err, ErrInvalid) {
		t.Fatal("invalid run guard accepted")
	}
	if _, err := l.RunGuard("m5", "run-a", "D"); !errors.Is(err, ErrInvalid) {
		t.Fatal("invalid arm accepted")
	}
	cfg := testConfig(clock)
	cfg.Slots = cfg.Slots[:1]
	mustStart(t, l, cfg)
	mustAdmit(t, l, "m5", 1, "run-a")
	guard, err := l.RunGuard("m5", "run-a", "A")
	if err != nil {
		t.Fatal(err)
	}
	callID, err := guard.Reserve(ctx, "ignored", "deepseek-v4.1-flash", 1.0)
	if err != nil || callID == "" {
		t.Fatalf("reserve: %q %v", callID, err)
	}
	if err := guard.Release(ctx, "ignored", callID); err != nil {
		t.Fatal(err)
	}
	callID, err = guard.Reserve(ctx, "ignored", "deepseek-v4.1-flash", 1.0)
	if err != nil {
		t.Fatal(err)
	}
	if err := guard.Observe(ctx, "ignored", callID, gateway.Usage{MonetaryCostUSD: 0.00001005, AllowanceUSD: 0.00000603, BillingSource: "go", InputTokens: 35, OutputTokens: 8}); err != nil {
		t.Fatal(err)
	}
	second, err := guard.Reserve(ctx, "ignored", "deepseek-v4.1-flash", 1.0)
	if err != nil {
		t.Fatal(err)
	}
	if err := guard.ObserveUnknown(ctx, "ignored", second); err != nil {
		t.Fatal(err)
	}
	snap, err := l.Snapshot(ctx, "m5")
	if err != nil {
		t.Fatal(err)
	}
	if snap.Usage.Observed != 1 || snap.Usage.Unknown != 1 || snap.Usage.CostUSD != 0.00001005 || snap.Usage.Provenance != ProvenanceUnknown {
		t.Fatalf("run guard snapshot: %+v", snap.Usage)
	}
	var nilGuard *RunGuard
	if _, err := nilGuard.Reserve(ctx, "x", "model", 1); !errors.Is(err, ErrInvalid) {
		t.Fatal("nil reserve accepted")
	}
	if err := nilGuard.Release(ctx, "x", "c"); !errors.Is(err, ErrInvalid) {
		t.Fatal("nil release accepted")
	}
	if err := nilGuard.Observe(ctx, "x", "c", gateway.Usage{}); !errors.Is(err, ErrInvalid) {
		t.Fatal("nil observe accepted")
	}
	if err := nilGuard.ObserveUnknown(ctx, "x", "c"); !errors.Is(err, ErrInvalid) {
		t.Fatal("nil unknown accepted")
	}
}
