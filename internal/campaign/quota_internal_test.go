package campaign

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
)

func quotaStatus(percent int) gateway.UsageStatus {
	return gateway.UsageStatus{
		Rolling: gateway.UsageMeter{Status: "ok", Percent: percent, ResetsAt: "2030-01-01T00:00:00Z"},
		Weekly:  gateway.UsageMeter{Status: "ok", Percent: percent, ResetsAt: "2030-01-06T00:00:00Z"},
		Monthly: gateway.UsageMeter{Status: "ok", Percent: percent, ResetsAt: "2030-02-01T00:00:00Z"},
	}
}

func quotaConfig(clock *mutableClock) Config {
	cfg := isolationConfig(clock, 2)
	cfg.RequireProviderQuota = true
	cfg.QuotaTTL = 10 * time.Minute
	cfg.QuotaMinFreePercent = 10
	return cfg
}

func TestProviderQuotaAdmissionRequiresFreshAvailableEvidence(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l, _ := openLedgerWithClock(t, clock)
	cfg := quotaConfig(clock)
	if err := l.Start(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	root := privateRoot(t)
	// No evidence -> fail closed.
	if err := l.AdmitRunWithRoot(ctx, cfg.ID, 1, "run-1", root, "fix-1"); !errors.Is(err, ErrQuotaBlocked) {
		t.Fatalf("admission without quota evidence accepted: %v", err)
	}
	// Insufficient headroom blocks and is recorded with classification.
	dec, err := l.RecordProviderQuotaCheck(ctx, cfg.ID, quotaStatus(95), nil, clock.t)
	if err != nil || dec.Status != gateway.QuotaInsufficient {
		t.Fatalf("insufficient decision = %+v err=%v", dec, err)
	}
	if err := l.AdmitRunWithRoot(ctx, cfg.ID, 1, "run-1", root, "fix-1"); !errors.Is(err, ErrQuotaBlocked) {
		t.Fatalf("admission with insufficient quota accepted: %v", err)
	}
	// Unknown, rate limit, auth, timeout, reset and pre-send errors block.
	for _, pe := range []error{
		&gateway.ProbeError{Class: gateway.RefusalQuotaExhausted, Message: "quota", PotentiallyReceived: true},
		&gateway.ProbeError{Class: gateway.RefusalRateLimit, Message: "rate", PotentiallyReceived: true},
		&gateway.ProbeError{Class: gateway.RefusalAuthentication, Message: "auth", PotentiallyReceived: true},
		&gateway.ProbeError{Class: gateway.RefusalTimeout, Message: "timeout", PotentiallyReceived: true},
		&gateway.ProbeError{Class: gateway.RefusalConnectionReset, Message: "reset", PotentiallyReceived: true},
		&gateway.ProbeError{Class: gateway.RefusalUnknown, Message: "pre-send", PotentiallyReceived: false},
	} {
		if _, err := l.RecordProviderQuotaCheck(ctx, cfg.ID, gateway.UsageStatus{}, pe, clock.t); err != nil {
			t.Fatal(err)
		}
		if err := l.AdmitRunWithRoot(ctx, cfg.ID, 1, "run-1", root, "fix-1"); !errors.Is(err, ErrQuotaBlocked) {
			t.Fatalf("%v did not block admission: %v", pe, err)
		}
	}
	// Available fresh evidence permits admission.
	if _, err := l.RecordProviderQuotaCheck(ctx, cfg.ID, quotaStatus(20), nil, clock.t); err != nil {
		t.Fatal(err)
	}
	if err := l.AdmitRunWithRoot(ctx, cfg.ID, 1, "run-1", root, "fix-1"); err != nil {
		t.Fatalf("fresh available quota refused: %v", err)
	}
	// Monetary reservation worst-case is checked separately from quota.
	// Admission for slot 2 while quota evidence is stale fails closed.
	clock.t = clock.t.Add(11 * time.Minute)
	root2 := privateRoot(t)
	if err := l.AdmitRunWithRoot(ctx, cfg.ID, 2, "run-2", root2, "fix-2"); !errors.Is(err, ErrQuotaBlocked) {
		t.Fatalf("stale quota evidence accepted: %v", err)
	}
	latest, err := l.LatestProviderQuotaDecision(ctx, cfg.ID)
	if err != nil || latest.Status != gateway.QuotaStale {
		t.Fatalf("stale decision = %+v err=%v", latest, err)
	}
	// Fresh evidence restores admission, but a reservation over global cap is
	// still refused by the separate monetary check.
	if _, err := l.RecordProviderQuotaCheck(ctx, cfg.ID, quotaStatus(20), nil, clock.t); err != nil {
		t.Fatal(err)
	}
	root3 := privateRoot(t)
	if err := l.AdmitRunWithRoot(ctx, cfg.ID, 2, "run-3", root3, "fix-3"); err != nil {
		t.Fatal(err)
	}
	if err := l.ReserveCall(ctx, cfg.ID, "run-1", "call-big", "model", 100.0); !errors.Is(err, ErrBudgetExhausted) {
		t.Fatalf("monetary cap not enforced separately: %v", err)
	}
}

func TestProviderQuotaBlocksReplicaAdmissionAndLegacyCampaignsStayUnaffected(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l, _ := openLedgerWithClock(t, clock)
	cfg := quotaConfig(clock)
	if err := l.Start(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := l.RecordProviderQuotaCheck(ctx, cfg.ID, quotaStatus(20), nil, clock.t); err != nil {
		t.Fatal(err)
	}
	root1 := privateRoot(t)
	admitOriginal(t, l, cfg.ID, 1, "exec-1", "run-1", root1, "fix-1")
	digest := strings.Repeat("a", 64)
	if err := l.InvalidateOriginalExecution(ctx, cfg.ID, "exec-1", digest); err != nil {
		t.Fatal(err)
	}
	// Expire quota evidence before replica admission.
	clock.t = clock.t.Add(11 * time.Minute)
	root2 := privateRoot(t)
	proof := ReplicaProof{NoProviderRequestSent: true, NoUncertainEffects: true, NoProductiveWork: true, NoUnknownCost: true, ReservationReleased: true, EvidenceDigest: digest}
	if err := l.RegisterReplicaExecution(ctx, cfg.ID, "exec-1", "rep-1", "run-r", root2, "fix-r", proof); !errors.Is(err, ErrQuotaBlocked) {
		t.Fatalf("stale quota did not block replica: %v", err)
	}
	if _, err := l.RecordProviderQuotaCheck(ctx, cfg.ID, quotaStatus(20), nil, clock.t); err != nil {
		t.Fatal(err)
	}
	if err := l.RegisterReplicaExecution(ctx, cfg.ID, "exec-1", "rep-1", "run-r", root2, "fix-r", proof); err != nil {
		t.Fatalf("fresh quota replica refused: %v", err)
	}
	// Campaign without policy is unaffected by quota evidence.
	l2, _ := openLedgerWithClock(t, clock)
	legacy := isolationConfig(clock, 1)
	if err := l2.Start(ctx, legacy); err != nil {
		t.Fatal(err)
	}
	if required, err := l2.ProviderQuotaRequired(ctx, legacy.ID); err != nil || required {
		t.Fatalf("legacy quota policy = %v err=%v", required, err)
	}
	if err := l2.AdmitRun(ctx, legacy.ID, 1, "legacy-run"); err != nil {
		t.Fatalf("legacy admission affected: %v", err)
	}
}
