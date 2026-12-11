package verification

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRuntimeLedgerBindsAdmissionAndRejectsLostResponseReplay(t *testing.T) {
	db, _ := fixture(t)
	ctx := context.Background()
	image := "sha256:" + strings.Repeat("a", 64)
	adm, err := AdmitVerification(ctx, db, AdmitRequest{RunID: testRun, Scope: ScopeRun, CandidateCommit: strings.Repeat("b", 40), BaselineCommit: strings.Repeat("c", 40), RuntimeIdentity: "podman:" + image, DependencyIdentity: "deps", ProtectedTestsHash: strings.Repeat("d", 64)})
	if err != nil {
		t.Fatal(err)
	}
	ledger := RuntimeLedger{DB: db}
	resource := "verify:vibe-verify-fixture"
	if err := ledger.ExpectEffect(ctx, adm.ID, "runtime", resource, image); err != nil {
		t.Fatalf("admission could not authorize runtime: %v", err)
	}
	// A response lost after the durable insert must not create another runtime.
	if err := ledger.ExpectEffect(ctx, adm.ID, "runtime", resource, image); err == nil {
		t.Fatal("expected runtime replayed")
	}
	if err := AdmitDomain(ctx, db, testRun); err == nil {
		t.Fatal("pending verifier allowed admission")
	}
	if _, err := db.PrepareExecutionIntent(ctx, "blocked-developer", testRun, t.TempDir()); err == nil {
		t.Fatal("pending verifier allowed developer admission")
	}
	var count int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM verification_runtime_effects WHERE admission_id=?", adm.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("durable effects: %d %v", count, err)
	}
	if err := verifyRuntimeEffects(ctx, db, adm, 1); err == nil {
		t.Fatal("unobserved runtime completed")
	}
	if err := ledger.ObserveEffect(ctx, adm.ID, "runtime", resource, strings.Repeat("e", 64)); err != nil {
		t.Fatal(err)
	}
	if err := ledger.ObserveEffect(ctx, adm.ID, "runtime", resource, strings.Repeat("e", 64)); err == nil {
		t.Fatal("observation replayed")
	}
	if err := verifyRuntimeEffects(ctx, db, adm, 1); err != nil {
		t.Fatal(err)
	}
	if err := verifyRuntimeEffects(ctx, db, adm, 2); err == nil {
		t.Fatal("missing check runtime accepted")
	}
	if err := AdmitDomain(ctx, db, testRun); err != nil {
		t.Fatal(err)
	}
	if err := ledger.ExpectEffect(ctx, adm.ID, "runtime", resource, image); err == nil {
		t.Fatal("observed runtime replayed")
	}
	if err := ledger.ExpectEffect(ctx, adm.ID, "runtime", "verify:vibe-verify-foreign", "sha256:"+strings.Repeat("f", 64)); err == nil {
		t.Fatal("wrong image accepted")
	}
	if err := ledger.QuarantineEffect(ctx, adm.ID, "verification_input_changed"); err != nil {
		t.Fatal(err)
	}
	if err := AdmitDomain(ctx, db, testRun); err == nil {
		t.Fatal("uncertain verifier allowed admission")
	}
}

func TestRuntimeLedgerAllowsNoApplicableChecksOnlyWithoutRuntimeEffects(t *testing.T) {
	db, _ := fixture(t)
	ctx := context.Background()
	image := "sha256:" + strings.Repeat("a", 64)
	adm, err := AdmitVerification(ctx, db, AdmitRequest{RunID: testRun, Scope: ScopeTask, TaskID: "task-1", AttemptID: "attempt-1", CandidateCommit: strings.Repeat("b", 40), BaselineCommit: strings.Repeat("c", 40), RuntimeIdentity: "podman:" + image, DependencyIdentity: "deps", ProtectedTestsHash: strings.Repeat("d", 64)})
	if err != nil {
		t.Fatal(err)
	}
	if err := verifyRuntimeEffects(ctx, db, adm, 0); err != nil {
		t.Fatalf("no applicable checks require no runtime: %v", err)
	}
	ledger := RuntimeLedger{DB: db}
	resource := "verify:vibe-verify-unexpected"
	if err := ledger.ExpectEffect(ctx, adm.ID, "runtime", resource, image); err != nil {
		t.Fatal(err)
	}
	if err := verifyRuntimeEffects(ctx, db, adm, 0); err == nil {
		t.Fatal("unexpected runtime effect accepted")
	}
	if err := ledger.ObserveEffect(ctx, adm.ID, "runtime", resource, strings.Repeat("e", 64)); err != nil {
		t.Fatal(err)
	}
	if err := verifyRuntimeEffects(ctx, db, adm, 0); err == nil {
		t.Fatal("unexpected observed runtime accepted")
	}
}

func TestVerificationLostRuntimeResponseNeverReplays(t *testing.T) {
	db, _ := fixture(t)
	ctx := context.Background()
	image := "sha256:" + strings.Repeat("a", 64)
	adm, err := AdmitVerification(ctx, db, AdmitRequest{RunID: testRun, Scope: ScopeRun, CandidateCommit: strings.Repeat("b", 40), BaselineCommit: strings.Repeat("c", 40), RuntimeIdentity: "podman:" + image, DependencyIdentity: "deps", ProtectedTestsHash: strings.Repeat("d", 64)})
	if err != nil {
		t.Fatal(err)
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(root, 0700); err != nil {
		t.Fatal(err)
	}
	work := t.TempDir()
	if err := os.WriteFile(filepath.Join(work, "app.txt"), []byte("marker\n"), 0600); err != nil {
		t.Fatal(err)
	}
	calls := 0
	command := func(context.Context, []string, ...string) ([]byte, []byte, int, error) {
		calls++
		return nil, nil, -1, errors.New("response lost after container mutation")
	}
	rt, err := NewTransportPodmanRuntime("/usr/bin/podman", image, RuntimeLedger{DB: db}, command, root, func(path string) (string, error) { return "/fence/" + filepath.Base(path), nil })
	if err != nil {
		t.Fatal(err)
	}
	req := RuntimeRequest{Command: []string{"./scripts/check"}, WorkDir: work, Binding: adm.ID}
	if _, err := rt.Run(ctx, req); err == nil {
		t.Fatal("lost response reported success")
	}
	if _, err := rt.Run(ctx, req); err == nil || calls != 1 {
		t.Fatalf("uncertain runtime replayed: calls=%d err=%v", calls, err)
	}
	var count int
	var state string
	if err := db.QueryRowContext(ctx, "SELECT count(*),max(state) FROM verification_runtime_effects WHERE admission_id=?", adm.ID).Scan(&count, &state); err != nil || count != 1 || state != "uncertain" {
		t.Fatalf("durable uncertainty: %d %q %v", count, state, err)
	}
	if err := verifyRuntimeEffects(ctx, db, adm, 1); err == nil {
		t.Fatal("invented completion")
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) == 0 {
		t.Fatal("uncertain verification inputs were deleted")
	}
}
