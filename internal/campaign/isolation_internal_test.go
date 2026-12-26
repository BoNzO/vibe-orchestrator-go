package campaign

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func isolationConfig(clock *mutableClock, slots int) Config {
	cfg := Config{
		ID: "iso", ProtocolSHA256: strings.Repeat("c", 64),
		GlobalCapUSD: 10.70, PerRunCapUSD: 3.21,
		Deadline: clock.t.Add(time.Hour),
	}
	for i := 1; i <= slots; i++ {
		cfg.Slots = append(cfg.Slots, Slot{Slot: i, Block: "P1-R1", Project: "P1", Repetition: 1, Position: i, Arm: "C"})
	}
	return cfg
}

func admitOriginal(t *testing.T, l *Ledger, campaignID string, slot int, executionID, runID, root, fixture string) {
	t.Helper()
	ctx := context.Background()
	if err := l.AdmitRunWithRoot(ctx, campaignID, slot, runID, root, fixture); err != nil {
		t.Fatal(err)
	}
	if err := l.RegisterOriginalExecution(ctx, campaignID, slot, executionID, runID, root, fixture, strings.Repeat("d", 64), strings.Repeat("e", 64)); err != nil {
		t.Fatal(err)
	}
}

func TestExecutionDomainOriginalIsImmutableAndAdmissionScoped(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l, db := openLedgerWithClock(t, clock)
	cfg := isolationConfig(clock, 2)
	if err := l.Start(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	root := privateRoot(t)
	// No execution may be registered before the slot is admitted as running C.
	if err := l.RegisterOriginalExecution(ctx, "iso", 1, "exec-1", "run-1", root, "fix-1", strings.Repeat("d", 64), strings.Repeat("e", 64)); !errors.Is(err, ErrReplicaNotAllowed) {
		t.Fatalf("unadmitted execution accepted: %v", err)
	}
	admitOriginal(t, l, "iso", 1, "exec-1", "run-1", root, "fix-1")
	// Identity collisions, wrong root/fixture and duplicate slot original are refused.
	root2 := privateRoot(t)
	cases := []struct {
		name, executionID, runID, root, fixture string
	}{
		{"duplicate-execution", "exec-1", "run-x", root2, "fix-x"},
		{"duplicate-root", "exec-x", "run-x", root, "fix-x"},
		{"duplicate-fixture", "exec-x", "run-x", root2, "fix-1"},
		{"wrong-root", "exec-x", "run-x", root2, "fix-x"},
	}
	for _, tc := range cases {
		if err := l.RegisterOriginalExecution(ctx, "iso", 1, tc.executionID, tc.runID, tc.root, tc.fixture, strings.Repeat("d", 64), strings.Repeat("e", 64)); !errors.Is(err, ErrReplicaNotAllowed) && !errors.Is(err, ErrExecutionExists) {
			t.Fatalf("%s accepted: %v", tc.name, err)
		}
	}
	// Immutability triggers reject updates of identity fields and deletes.
	if _, err := db.ExecContext(ctx, `UPDATE campaign_executions SET root=? WHERE campaign_id='iso' AND execution_id='exec-1'`, root2); err == nil {
		t.Fatal("execution identity update accepted")
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM campaign_executions WHERE campaign_id='iso' AND execution_id='exec-1'`); err == nil {
		t.Fatal("execution delete accepted")
	}
	list, err := l.Executions(ctx, "iso")
	if err != nil || len(list) != 1 || list[0].Kind != ExecutionOriginal || list[0].LogicalSlot != 1 || list[0].Project != "P1" || list[0].Repetition != 1 {
		t.Fatalf("executions = %+v err=%v", list, err)
	}
}

func TestReplicaRequiresInfrastructureInvalidProofAndBoundedLimits(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l, _ := openLedgerWithClock(t, clock)
	cfg := isolationConfig(clock, 4)
	if err := l.Start(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	root1, root2, root3, root4, root5, root6 := privateRoot(t), privateRoot(t), privateRoot(t), privateRoot(t), privateRoot(t), privateRoot(t)
	admitOriginal(t, l, "iso", 1, "exec-1", "run-1", root1, "fix-1")
	digest := strings.Repeat("a", 64)
	proof := ReplicaProof{NoProviderRequestSent: true, NoUncertainEffects: true, NoProductiveWork: true, NoUnknownCost: true, ReservationReleased: true, EvidenceDigest: digest}
	// Active original cannot be replaced; bad evidence digest rejected.
	if err := l.RegisterReplicaExecution(ctx, "iso", "exec-1", "rep-1a", "run-1r", root2, "fix-r1", proof); !errors.Is(err, ErrReplicaNotAllowed) {
		t.Fatalf("active original replaced: %v", err)
	}
	if err := l.InvalidateOriginalExecution(ctx, "iso", "exec-1", "not-a-digest"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("bad evidence digest accepted: %v", err)
	}
	// A reservation or unknown/observed call is never proof of no send.
	if err := l.InvalidateOriginalExecution(ctx, "iso", "exec-1", digest); err != nil {
		t.Fatal(err)
	}
	// Already invalid cannot be invalidated again or used as original for >1 replica.
	if err := l.InvalidateOriginalExecution(ctx, "iso", "exec-1", digest); !errors.Is(err, ErrReplicaNotAllowed) {
		t.Fatalf("second invalidation accepted: %v", err)
	}
	// Proof conditions are individually mandatory.
	for _, mut := range []func(*ReplicaProof){
		func(p *ReplicaProof) { p.NoProviderRequestSent = false },
		func(p *ReplicaProof) { p.NoUncertainEffects = false },
		func(p *ReplicaProof) { p.NoProductiveWork = false },
		func(p *ReplicaProof) { p.NoUnknownCost = false },
		func(p *ReplicaProof) { p.ReservationReleased = false },
		func(p *ReplicaProof) { p.EvidenceDigest = strings.Repeat("b", 64) },
	} {
		p := proof
		mut(&p)
		if err := l.RegisterReplicaExecution(ctx, "iso", "exec-1", "rep-bad", "run-bad", root2, "fix-bad", p); !errors.Is(err, ErrReplicaNotAllowed) {
			t.Fatalf("incomplete proof %+v accepted: %v", p, err)
		}
	}
	// Replica must reuse new execution/run/root/fixture, not collide.
	if err := l.RegisterReplicaExecution(ctx, "iso", "exec-1", "rep-1a", "run-1r", root1, "fix-r1", proof); !errors.Is(err, ErrReplicaNotAllowed) {
		t.Fatalf("colliding root replica accepted: %v", err)
	}
	if err := l.RegisterReplicaExecution(ctx, "iso", "exec-1", "rep-1a", "run-1r", root2, "fix-r1", proof); err != nil {
		t.Fatalf("valid replica refused: %v", err)
	}
	// At most one replica per logical slot even with another fresh root.
	if err := l.RegisterReplicaExecution(ctx, "iso", "exec-1", "rep-1b", "run-1r2", root3, "fix-r1b", proof); !errors.Is(err, ErrReplicaLimit) {
		t.Fatalf("second replica in slot accepted: %v", err)
	}
	// At most two replicas per qualification (slot 2 second replica).
	admitOriginal(t, l, "iso", 2, "exec-2", "run-2", root3, "fix-2")
	if err := l.InvalidateOriginalExecution(ctx, "iso", "exec-2", digest); err != nil {
		t.Fatal(err)
	}
	if err := l.RegisterReplicaExecution(ctx, "iso", "exec-2", "rep-2a", "run-2r", root4, "fix-r2", proof); err != nil {
		t.Fatal(err)
	}
	admitOriginal(t, l, "iso", 3, "exec-3", "run-3", root5, "fix-3")
	if err := l.InvalidateOriginalExecution(ctx, "iso", "exec-3", digest); err != nil {
		t.Fatal(err)
	}
	if err := l.RegisterReplicaExecution(ctx, "iso", "exec-3", "rep-3a", "run-3r", root6, "fix-r3", proof); !errors.Is(err, ErrReplicaLimit) {
		t.Fatalf("third campaign replica accepted: %v", err)
	}
	list, err := l.Executions(ctx, "iso")
	if err != nil || len(list) != 5 {
		t.Fatalf("executions = %+v err=%v", list, err)
	}
	var replica Execution
	for _, e := range list {
		if e.ExecutionID == "rep-1a" {
			replica = e
		}
	}
	if replica.Kind != ExecutionReplica || replica.OriginalExecutionID != "exec-1" || replica.CandidateDigest != strings.Repeat("d", 64) || replica.ConfigDigest != strings.Repeat("e", 64) {
		t.Fatalf("replica link = %+v", replica)
	}
	// Replica creation does not reset or extend the campaign deadline.
	clock.t = clock.t.Add(2 * time.Hour)
	if err := l.AdmitRun(ctx, "iso", 4, "run-4"); !errors.Is(err, ErrCampaignDeadline) {
		t.Fatalf("deadline reset through replica path: %v", err)
	}
}

func TestInvalidationRefusesCallsAndQuarantineBlocksAdmission(t *testing.T) {
	ctx := context.Background()
	clock := &mutableClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	l, db := openLedgerWithClock(t, clock)
	cfg := isolationConfig(clock, 3)
	if err := l.Start(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	root1, root2, root3 := privateRoot(t), privateRoot(t), privateRoot(t)
	admitOriginal(t, l, "iso", 1, "exec-1", "run-1", root1, "fix-1")
	// A reserved call contradicts the no-request/no-unknown proof.
	mustReserve(t, l, "iso", "run-1", "call-1", "model", 0.5)
	if err := l.InvalidateOriginalExecution(ctx, "iso", "exec-1", strings.Repeat("a", 64)); !errors.Is(err, ErrReplicaNotAllowed) {
		t.Fatalf("invalidation with recorded call accepted: %v", err)
	}
	// Quarantine preserves the incident and blocks admission/reservation globally,
	// not merely through a per-run filter.
	if err := l.QuarantineExecutionDomain(ctx, "iso", "exec-1", "reset_after_unknown"); err != nil {
		t.Fatal(err)
	}
	if err := l.QuarantineExecutionDomain(ctx, "iso", "exec-1", "reset_after_unknown"); err != nil {
		t.Fatal(err)
	}
	rows, err := l.OpenDomainQuarantines(ctx, "iso")
	if err != nil || rows["exec-1"] != 1 {
		t.Fatalf("idempotent quarantine revision = %+v err=%v", rows, err)
	}
	if err := l.QuarantineExecutionDomain(ctx, "iso", "exec-1", "second_incident"); err != nil {
		t.Fatal(err)
	}
	rows, _ = l.OpenDomainQuarantines(ctx, "iso")
	if rows["exec-1"] != 2 {
		t.Fatalf("recurrence revision = %+v", rows)
	}
	if err := l.AdmitRunWithRoot(ctx, "iso", 2, "run-2", root2, "fix-2"); !errors.Is(err, ErrDomainQuarantined) {
		t.Fatalf("admission crossed open domain quarantine: %v", err)
	}
	if err := l.ReserveCall(ctx, "iso", "run-1", "call-2", "model", 0.5); !errors.Is(err, ErrDomainQuarantined) {
		t.Fatalf("reservation crossed open domain quarantine: %v", err)
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM campaign_domain_quarantine WHERE campaign_id='iso'`); err == nil {
		t.Fatal("quarantine delete accepted")
	}
	// A separate campaign is blocked by the same unowned incident until an
	// independent reconciliation (not implemented/live) clears it.
	acfg := isolationConfig(clock, 2)
	acfg.ID = "iso2"
	if err := l.Start(ctx, acfg); err != nil {
		t.Fatal(err)
	}
	if err := l.AdmitRunWithRoot(ctx, "iso2", 1, "run-a", root3, "fix-a"); !errors.Is(err, ErrReplicaNotAllowed) && !errors.Is(err, ErrDomainQuarantined) {
		t.Fatalf("second campaign admission not blocked by global quarantine: %v", err)
	}
	// Global domain incident from storage effects blocks admission too.
	l2, db2 := openLedgerWithClock(t, clock)
	if err := l2.Start(ctx, isolationConfig(clock, 1)); err != nil {
		t.Fatal(err)
	}
	if _, err := db2.QuarantineDomain(ctx, "unowned-key", "runtime_effect"); err != nil {
		t.Fatal(err)
	}
	if err := l2.AdmitRun(ctx, "iso", 1, "run-x"); !errors.Is(err, ErrDomainQuarantined) {
		t.Fatalf("admission crossed global domain incident: %v", err)
	}
	var _ = storage.ErrExecutionQuarantined
}
