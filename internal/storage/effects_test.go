package storage_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func TestExecutionEffectLedgerCASAndAudit(t *testing.T) {
	ctx := context.Background()
	db, path := openMigrated(t)
	if err := db.CreateRun(ctx, db, "r", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	i, err := db.PrepareExecutionIntent(ctx, "i", "r", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	stage := filepath.Join(t.TempDir(), "stage")
	e, err := db.ExpectExecutionEffect(ctx, i.ID, "staging", stage, "baseline")
	if err != nil || e.Revision != 1 || e.State != "expected" || e.Identity != "" {
		t.Fatalf("expected effect: %+v %v", e, err)
	}
	again, err := db.ExpectExecutionEffect(ctx, i.ID, "staging", stage, "baseline")
	if err != nil || again != e {
		t.Fatalf("idempotent expected effect: %+v %v", again, err)
	}
	other, err := storage.Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = other.Close() })
	if err := other.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	var won atomic.Int32
	var wg sync.WaitGroup
	for _, handle := range []*storage.DB{db, other} {
		wg.Add(1)
		go func(h *storage.DB) {
			defer wg.Done()
			_, err := h.RecordExecutionEffect(ctx, "i", "staging", stage, e.Revision, "sha256:"+strings.Repeat("a", 64))
			if err == nil {
				won.Add(1)
			} else if !errors.Is(err, storage.ErrIntentConflict) {
				t.Errorf("effect CAS: %v", err)
			}
		}(handle)
	}
	wg.Wait()
	if won.Load() != 1 {
		t.Fatalf("CAS winners: %d", won.Load())
	}
	got, err := other.ListExecutionEffects(ctx, "i")
	if err != nil || len(got) != 1 || got[0].State != "observed" || got[0].Revision != 2 {
		t.Fatalf("persisted effects: %+v %v", got, err)
	}
	events, err := db.ListEvents(ctx, db, "r", 100)
	if err != nil || len(events) != 3 {
		t.Fatalf("transactional audit: %+v %v", events, err)
	}
}

func TestNetworkRecoveryRequiresExactExpectedEffectsAndIncident(t *testing.T) {
	ctx := context.Background()
	db, _ := openMigrated(t)
	if err := db.CreateRun(ctx, db, "recovery-run", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	i, err := db.PrepareExecutionIntent(ctx, "recovery-intent", "recovery-run", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	i, err = db.RecordIntentCheckpoint(ctx, i.ID, i.Revision, "refs/vibe/checkpoints/recovery-run/c1", strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	i, err = db.AuthorizeExecutionIntent(ctx, i.ID, i.Revision)
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256([]byte(i.ID))
	name := "vibe-m2-" + hex.EncodeToString(h[:12])
	for resource, expected := range map[string]string{"network:" + name: "internal-bridge", "network-create:" + name: name} {
		if _, err := db.ExpectExecutionEffect(ctx, i.ID, "runtime", resource, expected); err != nil {
			t.Fatal(err)
		}
	}
	incident, err := db.QuarantineExecution(ctx, i.ID, "runtime_uncertain")
	if err != nil {
		t.Fatal(err)
	}
	proof := storage.NetworkRecoveryProof{IntentID: i.ID, NetworkName: name, NetworkID: strings.Repeat("a", 64), IncidentRevision: incident.Revision, EvidenceSHA256: strings.Repeat("b", 64)}
	if err := db.ReconcileCreatedNetwork(ctx, proof); err != nil {
		t.Fatal(err)
	}
	if err := db.ReconcileCreatedNetwork(ctx, proof); !errors.Is(err, storage.ErrIntentConflict) {
		t.Fatalf("replay: %v", err)
	}
	effects, err := db.ListExecutionEffects(ctx, i.ID)
	if err != nil || len(effects) != 2 {
		t.Fatalf("effects: %+v %v", effects, err)
	}
	for _, e := range effects {
		if e.State != "observed" || e.Identity != proof.NetworkID || e.Revision != 2 {
			t.Fatalf("effect: %+v", e)
		}
	}
	incidents, err := db.UnresolvedExecutionIncidents(ctx)
	if err != nil || len(incidents) != 0 {
		t.Fatalf("incidents: %+v %v", incidents, err)
	}
}

func TestAbsentRelayRecoveryRequiresObservedNetworkAndExactPendingEffects(t *testing.T) {
	ctx := context.Background()
	db, _ := openMigrated(t)
	if err := db.CreateRun(ctx, db, "relay-run", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	i, err := db.PrepareExecutionIntent(ctx, "relay-intent", "relay-run", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	i, err = db.RecordIntentCheckpoint(ctx, i.ID, i.Revision, "refs/vibe/checkpoints/relay-run/c1", strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	i, err = db.AuthorizeExecutionIntent(ctx, i.ID, i.Revision)
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256([]byte(i.ID))
	suffix := hex.EncodeToString(h[:12])
	network, relay := "vibe-m2-"+suffix, "vibe-m2-relay-"+suffix
	networkID := strings.Repeat("b", 64)
	for resource, expected := range map[string]string{"network:" + network: "internal-bridge", "network-create:" + network: network} {
		e, err := db.ExpectExecutionEffect(ctx, i.ID, "runtime", resource, expected)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.RecordExecutionEffect(ctx, i.ID, "runtime", resource, e.Revision, networkID); err != nil {
			t.Fatal(err)
		}
	}
	for resource, expected := range map[string]string{"relay:" + relay: "sha256:" + strings.Repeat("c", 64), "relay-create:" + relay: relay} {
		if _, err := db.ExpectExecutionEffect(ctx, i.ID, "runtime", resource, expected); err != nil {
			t.Fatal(err)
		}
	}
	incident, err := db.QuarantineExecution(ctx, i.ID, "runtime_uncertain")
	if err != nil {
		t.Fatal(err)
	}
	proof := storage.RelayRecoveryProof{IntentID: i.ID, NetworkID: networkID, RelayName: relay, ImageID: "sha256:" + strings.Repeat("c", 64), IncidentRevision: incident.Revision, EvidenceSHA256: strings.Repeat("d", 64)}
	bad := proof
	bad.NetworkID = strings.Repeat("e", 64)
	if err := db.ReconcileAbsentRelay(ctx, bad); err == nil {
		t.Fatal("mismatched network accepted")
	}
	if err := db.ReconcileAbsentRelay(ctx, proof); err != nil {
		t.Fatal(err)
	}
	if err := db.ReconcileAbsentRelay(ctx, proof); err == nil {
		t.Fatal("relay recovery replay accepted")
	}
	effects, err := db.ListExecutionEffects(ctx, i.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range effects {
		if strings.HasPrefix(e.Resource, "relay:") || strings.HasPrefix(e.Resource, "relay-create:") {
			if e.State != "absent" || e.Identity != "sha256:"+proof.EvidenceSHA256 {
				t.Fatalf("relay effect invented: %+v", e)
			}
		}
	}
}

func TestAbsentNetworkRecoveryDoesNotInventObservedNetwork(t *testing.T) {
	ctx := context.Background()
	db, _ := openMigrated(t)
	if err := db.CreateRun(ctx, db, "absent-run", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	i, err := db.PrepareExecutionIntent(ctx, "absent-intent", "absent-run", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	i, err = db.RecordIntentCheckpoint(ctx, i.ID, i.Revision, "refs/vibe/checkpoints/absent-run/c1", strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	i, err = db.AuthorizeExecutionIntent(ctx, i.ID, i.Revision)
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256([]byte(i.ID))
	name := "vibe-m2-" + hex.EncodeToString(h[:12])
	for resource, expected := range map[string]string{"network:" + name: "internal-bridge", "network-create:" + name: name} {
		if _, err := db.ExpectExecutionEffect(ctx, i.ID, "runtime", resource, expected); err != nil {
			t.Fatal(err)
		}
	}
	incident, err := db.QuarantineExecution(ctx, i.ID, "runtime_uncertain")
	if err != nil {
		t.Fatal(err)
	}
	proof := storage.NetworkRecoveryProof{IntentID: i.ID, NetworkName: name, IncidentRevision: incident.Revision, EvidenceSHA256: strings.Repeat("b", 64)}
	if err := db.ReconcileAbsentNetwork(ctx, proof); err != nil {
		t.Fatal(err)
	}
	effects, err := db.ListExecutionEffects(ctx, i.ID)
	if err != nil || len(effects) != 2 {
		t.Fatalf("effects: %+v %v", effects, err)
	}
	for _, e := range effects {
		if e.State != "absent" || e.Identity != "sha256:"+proof.EvidenceSHA256 {
			t.Fatalf("invented effect: %+v", e)
		}
	}
	if err := db.ReconcileAbsentNetwork(ctx, proof); !errors.Is(err, storage.ErrIntentConflict) {
		t.Fatalf("replay: %v", err)
	}
}

func TestExecutionIncidentBlocksAdmissionAcrossRestart(t *testing.T) {
	ctx := context.Background()
	db, path := openMigrated(t)
	if err := db.CreateRun(ctx, db, "r", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "r2", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "i", "r", t.TempDir()); err != nil {
		t.Fatal(err)
	}
	incident, err := db.QuarantineExecution(ctx, "i", "unowned_container")
	if err != nil || incident.Revision != 1 || incident.Status != "open" {
		t.Fatalf("quarantine: %+v %v", incident, err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := storage.Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	if err := reopened.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	open, err := reopened.UnresolvedExecutionIncidents(ctx)
	if err != nil || len(open) != 1 || open[0] != incident {
		t.Fatalf("persistent quarantine: %+v %v", open, err)
	}
	if _, err := reopened.PrepareExecutionIntent(ctx, "i2", "r2", t.TempDir()); !errors.Is(err, storage.ErrExecutionQuarantined) {
		t.Fatalf("admission under quarantine: %v", err)
	}
	if err := reopened.ResolveExecutionIncident(ctx, "i", incident.Revision, "verified-evidence"); !errors.Is(err, storage.ErrExecutionQuarantined) {
		t.Fatalf("arbitrary evidence cleared incident: %v", err)
	}
	if _, err := reopened.PrepareExecutionIntent(ctx, "i2", "r2", t.TempDir()); !errors.Is(err, storage.ErrExecutionQuarantined) {
		t.Fatalf("writer admitted after insufficient resolution evidence: %v", err)
	}
}

func TestExecutionIncidentRecurrenceReopensAdmissionBlock(t *testing.T) {
	ctx := context.Background()
	db, _ := openMigrated(t)
	for _, run := range []string{"r", "r2"} {
		if err := db.CreateRun(ctx, db, run, "created", "h", "prd.md"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.PrepareExecutionIntent(ctx, "i", "r", t.TempDir()); err != nil {
		t.Fatal(err)
	}
	first, err := db.QuarantineExecution(ctx, "i", "uncertain_launch")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.ResolveExecutionIncident(ctx, "i", first.Revision, "verified-evidence"); !errors.Is(err, storage.ErrExecutionQuarantined) {
		t.Fatalf("arbitrary evidence cleared recurring incident: %v", err)
	}
	again, err := db.QuarantineExecution(ctx, "i", "inconsistent_receipt")
	if !errors.Is(err, storage.ErrIntentConflict) || again.Status != "open" || again.Code != "uncertain_launch" || again.Revision != 1 {
		t.Fatalf("unresolved incident was overwritten: %+v %v", again, err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "i2", "r2", t.TempDir()); !errors.Is(err, storage.ErrExecutionQuarantined) {
		t.Fatalf("admission after recurrence: %v", err)
	}
	events, err := db.ListEvents(ctx, db, "r", 100)
	if err != nil || len(events) != 2 {
		t.Fatalf("recurrence audit: %+v %v", events, err)
	}
}

func TestExecutionEffectsUpgradeAndAuditRollback(t *testing.T) {
	ctx := context.Background()
	db, path := openMigrated(t)
	if err := db.CreateRun(ctx, db, "r", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "i", "r", t.TempDir()); err != nil {
		t.Fatal(err)
	}
	// Reconstruct an on-disk version-5 database from the migrated fixture.
	for _, stmt := range []string{
		`DROP TABLE gateway_requests`, `DROP TABLE gateway_authorizations`,
		`DROP TABLE offline_run_invocations`, `DROP TABLE offline_run_scopes`, `DROP TABLE execution_attempt_claims`,
		`DROP TABLE execution_domain_incidents`,
		`DROP TABLE execution_results`,
		`DROP TABLE execution_incidents`, `DROP TABLE execution_effects`,
		`DROP TRIGGER IF EXISTS runs_hardened_immutable`,
		`DROP TABLE IF EXISTS run_integrated_heads`, `DROP TABLE IF EXISTS verification_admissions`,
		`DROP TABLE IF EXISTS verification_decisions`,
		`DROP TABLE IF EXISTS verification_manifests`,
		`DROP TABLE IF EXISTS verification_policies`,
		`DROP TABLE IF EXISTS verification_criteria`,
		`ALTER TABLE runs DROP COLUMN hardened`, `ALTER TABLE budgets DROP COLUMN wall_semantics`, `ALTER TABLE budgets DROP COLUMN wall_consumed_seconds`, `ALTER TABLE budgets DROP COLUMN wall_accounted_at`, `ALTER TABLE budgets DROP COLUMN wall_paused`,
		`DELETE FROM schema_migrations WHERE version >= 6`,
	} {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := storage.Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := db.GetExecutionIntent(ctx, "i"); err != nil {
		t.Fatalf("version-5 intent lost: %v", err)
	}
	if _, err := db.ExecContext(ctx, `CREATE TRIGGER reject_effect_audit BEFORE INSERT ON events BEGIN SELECT RAISE(ABORT,'injected failure'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExpectExecutionEffect(ctx, "i", "staging", filepath.Join(t.TempDir(), "stage"), "baseline"); err == nil {
		t.Fatal("effect committed without audit")
	}
	effects, err := db.ListExecutionEffects(ctx, "i")
	if err != nil || len(effects) != 0 {
		t.Fatalf("effect audit rollback: %+v %v", effects, err)
	}
	if _, err := db.QuarantineExecution(ctx, "i", "uncertain_effect"); err == nil {
		t.Fatal("incident committed without audit")
	}
	open, err := db.UnresolvedExecutionIncidents(ctx)
	if err != nil || len(open) != 0 {
		t.Fatalf("incident audit rollback: %+v %v", open, err)
	}
}

func TestExecutionOutputMigrationPreservesVersionSixLedger(t *testing.T) {
	ctx := context.Background()
	db, path := openMigrated(t)
	if err := db.CreateRun(ctx, db, "r", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "i", "r", t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExpectExecutionEffect(ctx, "i", "checkpoint", "refs/vibe/checkpoints/r/i", strings.Repeat("a", 40)); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("migrations/0006_execution_effects.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		`DROP TABLE gateway_requests`, `DROP TABLE gateway_authorizations`,
		`DROP TABLE offline_run_invocations`, `DROP TABLE offline_run_scopes`, `DROP TABLE execution_attempt_claims`,
		`ALTER TABLE execution_effects RENAME TO effects_v7`,
		strings.Split(string(raw), "-- migrate: split")[0],
		`INSERT INTO execution_effects SELECT intent_id,kind,resource,expected_identity,state,revision,identity,created_at,updated_at FROM effects_v7`,
		`DROP TABLE effects_v7`,
		`DROP TRIGGER IF EXISTS runs_hardened_immutable`,
		`DROP TABLE IF EXISTS run_integrated_heads`, `DROP TABLE IF EXISTS verification_admissions`,
		`DROP TABLE IF EXISTS verification_decisions`,
		`DROP TABLE IF EXISTS verification_manifests`,
		`DROP TABLE IF EXISTS verification_policies`,
		`DROP TABLE IF EXISTS verification_criteria`,
		`ALTER TABLE runs DROP COLUMN hardened`, `ALTER TABLE budgets DROP COLUMN wall_semantics`, `ALTER TABLE budgets DROP COLUMN wall_consumed_seconds`, `ALTER TABLE budgets DROP COLUMN wall_accounted_at`, `ALTER TABLE budgets DROP COLUMN wall_paused`,
		`DELETE FROM schema_migrations WHERE version >= 7`,
	} {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := storage.Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	if err := reopened.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	effects, err := reopened.ListExecutionEffects(ctx, "i")
	if err != nil || len(effects) != 1 || effects[0].Kind != "checkpoint" || effects[0].ExpectedIdentity != strings.Repeat("a", 40) {
		t.Fatalf("version-6 effect lost: %+v %v", effects, err)
	}
	if _, err := reopened.ExpectExecutionEffect(ctx, "i", "output", filepath.Join(t.TempDir(), "output.jsonl"), strings.Repeat("b", 64)); err != nil {
		t.Fatalf("output effect unavailable after migration: %v", err)
	}
}

func TestExecutionResultBindingPreservesHistory(t *testing.T) {
	ctx := context.Background()
	db, path := openMigrated(t)
	if err := db.CreateRun(ctx, db, "r", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	workspace := t.TempDir()
	for _, id := range []string{"first", "second"} {
		i, err := db.PrepareExecutionIntent(ctx, id, "r", workspace)
		if err != nil {
			t.Fatal(err)
		}
		i, err = db.RecordIntentCheckpoint(ctx, id, i.Revision, "refs/vibe/checkpoints/r/"+id, strings.Repeat("a", 40))
		if err != nil {
			t.Fatal(err)
		}
		i, err = db.AuthorizeExecutionIntent(ctx, id, i.Revision)
		if err != nil {
			t.Fatal(err)
		}
		outcome := "reconciled"
		if id == "first" {
			outcome = "aborted"
		}
		if _, err = db.SettleExecutionIntent(ctx, id, i.Revision, i.Phase, outcome, strings.Repeat("b", 64)); err != nil {
			t.Fatal(err)
		}
		if id == "first" {
			continue
		}
		result := storage.ExecutionResult{IntentID: id, CandidateRef: "refs/vibe/checkpoints/r/candidate-" + id, CandidateCommit: strings.Repeat("c", 40), OutputHash: strings.Repeat("d", 64), Evidence: strings.Repeat("b", 64)}
		if err := db.BindExecutionResult(ctx, result); err != nil {
			t.Fatal(err)
		}
		if err := db.BindExecutionResult(ctx, result); err != nil {
			t.Fatalf("idempotent result binding: %v", err)
		}
		result.CandidateCommit = strings.Repeat("e", 40)
		if err := db.BindExecutionResult(ctx, result); !errors.Is(err, storage.ErrIntentConflict) {
			t.Fatalf("result replacement: %v", err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := storage.Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	if err := reopened.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	all, err := reopened.ExecutionIntentHistory(ctx)
	if err != nil || len(all) != 2 || all[0].ID != "first" || all[1].ID != "second" {
		t.Fatalf("history: %+v %v", all, err)
	}
	if _, err := reopened.GetExecutionResult(ctx, "first"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("aborted intent gained a result: %v", err)
	}
	result, err := reopened.GetExecutionResult(ctx, "second")
	if err != nil || result.IntentID != "second" || result.Evidence != strings.Repeat("b", 64) {
		t.Fatalf("result second: %+v %v", result, err)
	}
}

func TestExecutionResultClaimDoesNotComplete(t *testing.T) {
	ctx := context.Background()
	db, _ := openMigrated(t)
	if err := db.CreateRun(ctx, db, "r", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	i, err := db.PrepareExecutionIntent(ctx, "i", "r", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	i, err = db.RecordIntentCheckpoint(ctx, i.ID, i.Revision, "refs/vibe/checkpoints/r/i", strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	i, err = db.AuthorizeExecutionIntent(ctx, i.ID, i.Revision)
	if err != nil {
		t.Fatal(err)
	}
	i, err = db.SettleExecutionIntent(ctx, i.ID, i.Revision, i.Phase, "reconciled", strings.Repeat("b", 64))
	if err != nil {
		t.Fatal(err)
	}
	result := storage.ExecutionResult{IntentID: i.ID, CandidateRef: "refs/vibe/checkpoints/r/candidate-i", CandidateCommit: strings.Repeat("c", 40), OutputHash: strings.Repeat("d", 64), Evidence: i.Evidence}
	result.AttemptID = "missing-attempt"
	if err := db.BindExecutionResult(ctx, result); !errors.Is(err, storage.ErrIntentConflict) {
		t.Fatalf("unverified attempt accepted: %v", err)
	}
	result.AttemptID = ""
	if _, err := db.PrepareExecutionIntent(ctx, "next", "r", i.Workspace); !errors.Is(err, storage.ErrExecutionQuarantined) {
		t.Fatalf("unbound settlement admitted a new writer: %v", err)
	}
	if _, err := db.ExecContext(ctx, `CREATE TRIGGER reject_result_audit BEFORE INSERT ON events WHEN NEW.type='execution.result.bound' BEGIN SELECT RAISE(ABORT,'injected failure'); END`); err != nil {
		t.Fatal(err)
	}
	if err := db.BindExecutionResult(ctx, result); err == nil {
		t.Fatal("result binding ignored audit failure")
	}
	row, err := db.GetExecutionIntent(ctx, i.ID)
	if err != nil || row.Outcome != "reconciled" || row.Revision != i.Revision {
		t.Fatalf("completion changed despite failed binding: %+v %v", row, err)
	}
	if _, err := db.GetExecutionResult(ctx, i.ID); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("result committed without audit: %v", err)
	}
	if _, err := db.ExecContext(ctx, `DROP TRIGGER reject_result_audit`); err != nil {
		t.Fatal(err)
	}
	if err := db.BindExecutionResult(ctx, result); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "next", "r", i.Workspace); !errors.Is(err, storage.ErrExecutionQuarantined) {
		t.Fatalf("unverified claim released admission: %v", err)
	}
	if _, err := db.ExecContext(ctx, `CREATE TRIGGER reject_completion_audit BEFORE INSERT ON events WHEN NEW.type='execution.result.verified' BEGIN SELECT RAISE(ABORT,'injected failure'); END`); err != nil {
		t.Fatal(err)
	}
	if err := db.CompleteVerifiedExecutionResult(ctx, result, i.Revision); err == nil {
		t.Fatal("completion ignored audit failure")
	}
	row, err = db.GetExecutionIntent(ctx, i.ID)
	if err != nil || row.Outcome != "reconciled" || row.Revision != i.Revision {
		t.Fatalf("unverified claim completed execution: %+v %v", row, err)
	}
	if _, err := db.ExecContext(ctx, `DROP TRIGGER reject_completion_audit`); err != nil {
		t.Fatal(err)
	}
	if err := db.CompleteVerifiedExecutionResult(ctx, result, i.Revision); err != nil {
		t.Fatal(err)
	}
	row, err = db.GetExecutionIntent(ctx, i.ID)
	if err != nil || row.Outcome != "completed" || row.Revision != i.Revision+1 {
		t.Fatalf("verified completion not durable: %+v %v", row, err)
	}
	if err := db.CompleteVerifiedExecutionResult(ctx, result, i.Revision); err != nil {
		t.Fatalf("completion retry after lost response: %v", err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "next", "r", i.Workspace); err != nil {
		t.Fatalf("verified completion did not release admission: %v", err)
	}
	if err := db.BindExecutionResult(ctx, result); err != nil {
		t.Fatal(err)
	}
	again, err := db.GetExecutionIntent(ctx, i.ID)
	if err != nil || again != row {
		t.Fatalf("idempotent binding changed completion: %+v %v", again, err)
	}
	if _, err := db.QuarantineDomain(ctx, "later-incident", "runtime_uncertain"); err != nil {
		t.Fatal(err)
	}
	if err := db.CompleteVerifiedExecutionResult(ctx, result, i.Revision); !errors.Is(err, storage.ErrExecutionQuarantined) {
		t.Fatalf("completed replay bypassed incident: %v", err)
	}
}

func TestDomainIncidentBlocksUnownedEffectsAcrossRestart(t *testing.T) {
	ctx := context.Background()
	db, path := openMigrated(t)
	if err := db.CreateRun(ctx, db, "r", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	incident, err := db.QuarantineDomain(ctx, "podman-unowned-1", "unowned_container")
	if err != nil || incident.Status != "open" {
		t.Fatalf("domain quarantine: %+v %v", incident, err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = storage.Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "i", "r", t.TempDir()); !errors.Is(err, storage.ErrExecutionQuarantined) {
		t.Fatalf("unowned effect admitted: %v", err)
	}
	if err := db.ResolveDomainIncident(ctx, incident.Key, incident.Revision, "verified-inventory"); !errors.Is(err, storage.ErrExecutionQuarantined) {
		t.Fatalf("inventory string cleared domain incident: %v", err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "i", "r", t.TempDir()); !errors.Is(err, storage.ErrExecutionQuarantined) {
		t.Fatalf("admitted after insufficient evidence: %v", err)
	}
	again, err := db.QuarantineDomain(ctx, incident.Key, "unowned_stopped_container")
	if !errors.Is(err, storage.ErrIntentConflict) || again.Status != "open" || again.Revision != 1 || again.Code != "unowned_container" {
		t.Fatalf("unresolved domain incident was overwritten: %+v %v", again, err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "j", "r", t.TempDir()); !errors.Is(err, storage.ErrExecutionQuarantined) {
		t.Fatalf("domain recurrence admitted: %v", err)
	}
}

func TestIncidentBlocksCheckpointAndAuthorization(t *testing.T) {
	ctx := context.Background()
	db, _ := openMigrated(t)
	if err := db.CreateRun(ctx, db, "r", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	i, err := db.PrepareExecutionIntent(ctx, "i", "r", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	incident, err := db.QuarantineDomain(ctx, "unknown-worker", "unowned_container")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.RecordIntentCheckpoint(ctx, "i", i.Revision, "refs/vibe/checkpoints/r/i", strings.Repeat("a", 40)); !errors.Is(err, storage.ErrExecutionQuarantined) {
		t.Fatalf("checkpoint transition under incident: %v", err)
	}
	if err := db.ResolveDomainIncident(ctx, incident.Key, incident.Revision, "verified"); !errors.Is(err, storage.ErrExecutionQuarantined) {
		t.Fatalf("simple confirmation cleared incident: %v", err)
	}
	if _, err = db.RecordIntentCheckpoint(ctx, "i", i.Revision, "refs/vibe/checkpoints/r/i", strings.Repeat("a", 40)); !errors.Is(err, storage.ErrExecutionQuarantined) {
		t.Fatalf("checkpoint admitted after blocked resolution: %v", err)
	}
}

func TestRuntimeOperationCannotBeReplayed(t *testing.T) {
	ctx := context.Background()
	db, _ := openMigrated(t)
	if err := db.CreateRun(ctx, db, "r", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "i", "r", t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExpectExecutionEffect(ctx, "i", "runtime", "start:container", "container"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExpectExecutionEffect(ctx, "i", "runtime", "start:container", "container"); !errors.Is(err, storage.ErrIntentConflict) {
		t.Fatalf("uncertain operation replay: %v", err)
	}
	if _, err := db.RecordExecutionEffect(ctx, "i", "runtime", "start:container", 1, "container"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExpectExecutionEffect(ctx, "i", "runtime", "start:container", "container"); !errors.Is(err, storage.ErrIntentConflict) {
		t.Fatalf("acknowledged operation replay: %v", err)
	}
}

// ADR 0044: the logical identity deduplicates the same effect across attempts
// and blocks a conflicting replay; legacy rows keep working with no id.
func TestLogicalEffectIdentityDedupAndConflict(t *testing.T) {
	ctx := context.Background()
	db, path := openMigrated(t)
	if err := db.CreateRun(ctx, db, "r", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	intent, err := db.PrepareExecutionIntent(ctx, "i-logical", "r", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	resource := filepath.Join(t.TempDir(), "stage")
	first, err := db.ExpectExecutionEffectWithLogical(ctx, intent.ID, "staging", resource, "baseline", "domain/intent/stage")
	if err != nil || first.Revision != 1 {
		t.Fatalf("logical expect: %+v %v", first, err)
	}
	again, err := db.ExpectExecutionEffectWithLogical(ctx, intent.ID, "staging", resource, "baseline", "domain/intent/stage")
	if err != nil || again != first {
		t.Fatalf("idempotent logical expect: %+v %v", again, err)
	}
	other := filepath.Join(t.TempDir(), "stage2")
	if _, err := db.ExpectExecutionEffectWithLogical(ctx, intent.ID, "staging", other, "baseline", "domain/intent/stage"); !errors.Is(err, storage.ErrLogicalConflict) {
		t.Fatalf("conflicting logical replay accepted: %v", err)
	}
	if _, err := db.ExpectExecutionEffectWithLogical(ctx, intent.ID, "staging", other, "baseline", ""); err != nil {
		t.Fatalf("empty logical id must use the legacy path: %v", err)
	}
	// The partial unique index holds even for direct writes.
	if _, err := db.ExecContext(ctx, `INSERT INTO execution_effects(intent_id,kind,resource,expected_identity,state,revision,logical_id,created_at,updated_at) VALUES('i-logical','staging','/x','b','expected',1,'domain/intent/stage','t','t')`); err == nil {
		t.Fatal("duplicate logical id bypassed the unique index")
	}
	_ = path
}

// The schema carries the logical identity with a partial unique index, and the
// legacy primary key is unchanged.
func TestLogicalIdentitySchema(t *testing.T) {
	db, _ := openMigrated(t)
	ctx := context.Background()
	rows, err := db.QueryContext(ctx, `PRAGMA table_info(execution_effects)`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	found := false
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt any
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			t.Fatal(err)
		}
		if name == "logical_id" {
			found = true
		}
	}
	if !found {
		t.Fatal("logical_id column missing")
	}
	var index string
	if err := db.QueryRowContext(ctx, `SELECT name FROM sqlite_master WHERE type='index' AND name='execution_effects_logical'`).Scan(&index); err != nil || index != "execution_effects_logical" {
		t.Fatalf("partial unique index missing: %q %v", index, err)
	}
}
