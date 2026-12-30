package orchestrator

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func deliveryFixture(t *testing.T) (*storage.DB, LoopJournal) {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()
	db, err := storage.Open(filepath.Join(dir, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run-m", "completed", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	return db, NewLocalLoopJournal(db)
}

// FM-26: a run without an integrated candidate is a partial delivery and says
// so; completion and acceptance are never inferred.
func TestBuildDeliveryManifestDeclaresIncomplete(t *testing.T) {
	db, journal := deliveryFixture(t)
	m, err := BuildDeliveryManifest(context.Background(), db, journal, "run-m")
	if err != nil {
		t.Fatal(err)
	}
	if m.Completion != "completed" || m.Integration != "not_integrated" || m.Accepted != "not_recorded" {
		t.Fatalf("statuses: %+v", m)
	}
	found := false
	for _, reason := range m.Incomplete {
		if reason == "no_integrated_candidate" {
			found = true
		}
	}
	if !found {
		t.Fatalf("incompleteness not declared: %v", m.Incomplete)
	}
}

// FM-21: evidence applies to one snapshot only.
func TestVerifyDeliveryApplicability(t *testing.T) {
	m := DeliveryManifest{Candidate: "aaaa"}
	if !VerifyDeliveryApplicability(m, "aaaa") {
		t.Fatal("matching head rejected")
	}
	if VerifyDeliveryApplicability(m, "bbbb") || VerifyDeliveryApplicability(m, "") || VerifyDeliveryApplicability(DeliveryManifest{}, "aaaa") {
		t.Fatal("mismatched or empty head accepted")
	}
}

func seedDeliveryCoverage(t *testing.T, db *storage.DB) {
	t.Helper()
	ctx := context.Background()
	plan := contracts.Plan{SchemaVersion: contracts.SchemaVersion,
		Requirements: []contracts.Requirement{{ID: "FR-01", Text: "one"}},
		Tasks:        []contracts.PlanTask{{ID: "t1", Title: "One", RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"works"}, ExpectedFiles: []string{"x.go", "x_test.go"}, Verification: []string{"go test ./..."}}},
	}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreatePlanVersion(ctx, conn, "pv-m", "run-m", 1, plan); err != nil {
			return err
		}
		if err := db.CreateTasks(ctx, conn, "run-m", "pv-m", "approved", plan.Tasks); err != nil {
			return err
		}
		if _, err := conn.ExecContext(ctx, `UPDATE tasks SET attempt_count=1 WHERE id='t1'`); err != nil {
			return err
		}
		if err := db.CreateAttempt(ctx, conn, storage.Attempt{ID: "att-m", RunID: "run-m", TaskID: "t1", N: 1, Status: "succeeded", LeaseToken: 1}); err != nil {
			return err
		}
		if err := db.CreateGateResult(ctx, conn, storage.GateResult{ID: "g-m", RunID: "run-m", TaskID: "t1", AttemptID: "att-m", CommandJSON: `["go","test","./..."]`, Passed: true, OutputHash: "hash"}); err != nil {
			return err
		}
		claim := `{"version":1,"interface":"One","implementation":"x.go","implementation_ref":"ref:x.go","proof":"gate:g-m","test_file":"x_test.go"}`
		return db.CreateReview(ctx, conn, "rev-m", "run-m", "t1", "att-m", "architect", contracts.Review{SchemaVersion: contracts.SchemaVersion, TaskID: "t1", Verdict: contracts.VerdictApprove, RequirementEvidence: map[string]string{"FR-01": claim}, Rationale: "ok"})
	}); err != nil {
		t.Fatal(err)
	}
}

// OB-14: the manifest is written privately and its digest is durable.
func TestWriteDeliveryManifestWritesFileAndEvent(t *testing.T) {
	db, journal := deliveryFixture(t)
	seedDeliveryCoverage(t, db)
	dir := t.TempDir()
	cfg := LoopConfig{RunID: "run-m", RunDir: dir, CorrelationID: "c"}
	digest, err := WriteDeliveryManifest(context.Background(), db, journal, cfg)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "delivery-manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"run_id": "run-m"`) || len(digest) != 64 {
		t.Fatalf("manifest body or digest wrong: %s", digest)
	}
	events, err := db.ListEventsAfter(context.Background(), db, "run-m", 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	ok := false
	for _, e := range events {
		if e.Type == "delivery.manifest" && strings.Contains(e.Payload, digest) {
			ok = true
		}
	}
	if !ok {
		t.Fatal("manifest digest event missing")
	}
	if _, err := WriteDeliveryManifest(context.Background(), db, journal, LoopConfig{RunID: "run-m", CorrelationID: "c"}); err == nil {
		t.Fatal("missing run dir accepted")
	}
}
