package campaign

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
)

func TestGatewayGuardResolvesIntentAndDelegatesAccounting(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l, db := openLedgerWithClock(t, clock)
	if _, err := l.GatewayGuard("bad id"); !errors.Is(err, ErrInvalid) {
		t.Fatal("invalid campaign guard accepted")
	}
	cfg := testConfig(clock)
	cfg.Slots = cfg.Slots[:1]
	mustStart(t, l, cfg)
	mustAdmit(t, l, "m5", 1, "run-a")
	if err := db.CreateRun(ctx, db, "run-a", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run-b", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "intent-a", "run-a", t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "intent-b", "run-b", t.TempDir()); err != nil {
		t.Fatal(err)
	}
	guard, err := l.GatewayGuard("m5")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := guard.Reserve(ctx, "missing", "model", 1); !errors.Is(err, ErrIntentNotFound) {
		t.Fatalf("missing intent: %v", err)
	}
	if _, err := guard.Reserve(ctx, "intent-b", "model", 1); !errors.Is(err, ErrRunNotFound) {
		t.Fatalf("foreign run: %v", err)
	}
	callID, err := guard.Reserve(ctx, "intent-a", "model", 1.0)
	if err != nil || callID == "" {
		t.Fatalf("reserve: %q %v", callID, err)
	}
	if err := guard.Release(ctx, "intent-a", callID); err != nil {
		t.Fatalf("release: %v", err)
	}
	if err := guard.Release(ctx, "intent-a", callID); !errors.Is(err, ErrCallNotFound) {
		t.Fatalf("release missing: %v", err)
	}
	callID, err = guard.Reserve(ctx, "intent-a", "model", 1.0)
	if err != nil {
		t.Fatal(err)
	}
	if err := guard.Observe(ctx, "intent-a", callID, gateway.Usage{MonetaryCostUSD: 0.25, AllowanceUSD: 0.1, BillingSource: "go", InputTokens: 3, OutputTokens: 4}); err != nil {
		t.Fatal(err)
	}
	if err := guard.Release(ctx, "intent-a", callID); !errors.Is(err, ErrCallNotExpected) {
		t.Fatalf("release observed: %v", err)
	}
	second, err := guard.Reserve(ctx, "intent-a", "model", 1.0)
	if err != nil {
		t.Fatal(err)
	}
	if err := guard.ObserveUnknown(ctx, "intent-a", second); err != nil {
		t.Fatal(err)
	}
	snap, err := l.Snapshot(ctx, "m5")
	if err != nil {
		t.Fatal(err)
	}
	if snap.Usage.Observed != 1 || snap.Usage.Unknown != 1 || snap.Usage.CostUSD != 0.25 || snap.Usage.Provenance != ProvenanceUnknown {
		t.Fatalf("guard snapshot: %+v", snap.Usage)
	}
	if len(snap.Calls) != 2 || snap.Calls[0].Arm != "A" || snap.Calls[0].Model != "model" {
		t.Fatalf("calls: %+v", snap.Calls)
	}
	var nilGuard *GatewayGuard
	if _, err := nilGuard.Reserve(ctx, "intent-a", "model", 1); !errors.Is(err, ErrInvalid) {
		t.Fatal("nil guard reserve accepted")
	}
	if err := nilGuard.Release(ctx, "intent-a", callID); !errors.Is(err, ErrInvalid) {
		t.Fatal("nil guard release accepted")
	}
	if err := nilGuard.Observe(ctx, "intent-a", callID, gateway.Usage{}); !errors.Is(err, ErrInvalid) {
		t.Fatal("nil guard observe accepted")
	}
	if err := nilGuard.ObserveUnknown(ctx, "intent-a", callID); !errors.Is(err, ErrInvalid) {
		t.Fatal("nil guard unknown accepted")
	}
}

func TestReleaseCallValidatesState(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l, _ := openLedgerWithClock(t, clock)
	cfg := testConfig(clock)
	cfg.Slots = cfg.Slots[:1]
	mustStart(t, l, cfg)
	mustAdmit(t, l, "m5", 1, "run-a")
	mustReserve(t, l, "m5", "run-a", "call-1", "model", 1)
	if err := l.ReleaseCall(ctx, "bad id", "run-a", "call-1"); !errors.Is(err, ErrInvalid) {
		t.Fatal("invalid release accepted")
	}
	if err := l.ReleaseCall(ctx, "m5", "run-a", "missing"); !errors.Is(err, ErrCallNotFound) {
		t.Fatal("missing release accepted")
	}
	if err := l.ReleaseCall(ctx, "m5", "run-a", "call-1"); err != nil {
		t.Fatal(err)
	}
	mustReserve(t, l, "m5", "run-a", "call-1", "model", 1)
	cost := 0.1
	if err := l.ObserveCall(ctx, "m5", "run-a", "call-1", Usage{CostUSD: &cost}); err != nil {
		t.Fatal(err)
	}
	if err := l.ReleaseCall(ctx, "m5", "run-a", "call-1"); !errors.Is(err, ErrCallNotExpected) {
		t.Fatalf("observed call released: %v", err)
	}
}
