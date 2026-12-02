package verification

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

const crashEnv = "VIBE_VERIFY_CRASH"

func runKilled(t *testing.T, cmd *exec.Cmd) {
	t.Helper()
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("child was not killed: %s", out)
	}
	var ee *exec.ExitError
	if !errors.As(err, &ee) {
		t.Fatalf("child failed without signal: %v %s", err, out)
	}
	if ee.ExitCode() != 99 {
		t.Fatalf("child did not use the crash exit marker: %v %s", err, out)
	}
}

func TestVerificationCrashChild(t *testing.T) {
	stage := os.Getenv(crashEnv)
	if stage == "" {
		t.Skip("child-only test")
	}
	dbPath := os.Getenv("VIBE_VERIFY_DB")
	db, err := storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	ctx := context.Background()
	criteria, err := LatestCriteria(ctx, db, testRun)
	if err != nil {
		t.Fatal(err)
	}
	policy, err := LatestPolicy(ctx, db, testRun)
	if err != nil {
		t.Fatal(err)
	}
	adm, err := AdmitVerification(ctx, db, AdmitRequest{
		RunID: testRun, Scope: ScopeRun,
		CandidateCommit: strings.Repeat("b", 40), BaselineCommit: strings.Repeat("a", 40),
		RuntimeIdentity: "fake/v1", DependencyIdentity: "deps/v1",
		ProtectedTestsHash: HashBytes([]byte("protected")),
	})
	if err != nil {
		t.Fatal(err)
	}
	crashHook = func(s string) {
		if s == stage {
			os.Exit(99)
		}
	}
	_, err = SaveManifest(ctx, db, Manifest{
		AdmissionID: adm.ID, Scope: ScopeRun, RunID: testRun,
		CandidateRef:    "refs/vibe/checkpoints/run-1/x/candidate",
		CandidateCommit: adm.CandidateCommit, BaselineCommit: adm.BaselineCommit,
		CriteriaVersion: criteria.Criteria.Version, CriteriaHash: criteria.Hash,
		PolicyVersion: policy.Policy.Version, PolicyHash: policy.Hash,
		RuntimeIdentity: adm.RuntimeIdentity, DependencyIdentity: adm.DependencyIdentity,
		ProtectedTestsHash: adm.ProtectedTestsHash,
		Results:            []CheckResult{{ID: "trusted", CommandHash: commandHash(policy.Policy.Checks[0].Command), Passed: true}},
		Status:             StatusPassed,
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestManifestPublicationCrashConsistency(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "state.db")
	db, err := storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, testRun, "running", "h", "p"); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveCriteria(ctx, db, testRun, "", Criteria{Requirements: []Criterion{{ID: "C1", Text: "t", Mandatory: true}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := SavePolicy(ctx, db, testRun, Policy{CriteriaVersion: 1, Checks: []Check{{ID: "trusted", Command: []string{"trusted-check"}, Mandatory: true, Covers: []string{"C1"}}}, ProtectedTestsHash: HashBytes([]byte("protected")), RuntimeIdentity: "fake/v1", DependencyIdentity: "deps/v1"}); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()

	for _, stage := range []string{"manifest_before_commit", "manifest_after_commit"} {
		t.Run(stage, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestVerificationCrashChild$")
			cmd.Env = append(os.Environ(), crashEnv+"="+stage, "VIBE_VERIFY_DB="+dbPath)
			runKilled(t, cmd)
			reopened, err := storage.Open(dbPath, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = reopened.Close() }()
			manifests, err := ManifestsForRun(ctx, reopened, testRun)
			if err != nil {
				t.Fatal(err)
			}
			admissions, err := reopened.QueryContext(ctx, `SELECT state FROM verification_admissions`)
			if err != nil {
				t.Fatal(err)
			}
			states := []string{}
			for admissions.Next() {
				var st string
				if err := admissions.Scan(&st); err != nil {
					t.Fatal(err)
				}
				states = append(states, st)
			}
			_ = admissions.Close()
			if stage == "manifest_before_commit" {
				if len(manifests) != 0 {
					t.Fatalf("no manifest may survive a pre-commit crash: %+v", manifests)
				}
				if len(states) != 1 || states[0] != "admitted" {
					t.Fatalf("admission must remain admitted: %v", states)
				}
				return
			}
			if len(manifests) != 1 || manifests[0].Status != StatusPassed {
				t.Fatalf("committed manifest must survive: %+v", manifests)
			}
			completed := false
			for _, st := range states {
				if st == "completed" {
					completed = true
				}
			}
			if !completed {
				t.Fatalf("the committed admission must be completed: %v", states)
			}
		})
	}
}

func TestAdmissionCrashChild(t *testing.T) {
	stage := os.Getenv(crashEnv)
	if stage == "" {
		t.Skip("child-only test")
	}
	db, err := storage.Open(os.Getenv("VIBE_VERIFY_DB"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	admissionCrashHook = func(s string) {
		if s == stage {
			os.Exit(99)
		}
	}
	_, _ = AdmitVerification(context.Background(), db, AdmitRequest{
		RunID: testRun, Scope: ScopeRun, CandidateCommit: strings.Repeat("b", 40), BaselineCommit: strings.Repeat("a", 40),
		RuntimeIdentity: "fake/v1", DependencyIdentity: "deps/v1", ProtectedTestsHash: HashBytes([]byte("protected")),
	})
}

func TestAdmissionCrashConsistency(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "state.db")
	db, err := storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(context.Background(), db, testRun, "running", "h", "p"); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveCriteria(context.Background(), db, testRun, "", Criteria{Requirements: []Criterion{{ID: "C1", Text: "t", Mandatory: true}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := SavePolicy(context.Background(), db, testRun, Policy{CriteriaVersion: 1, Checks: []Check{{ID: "trusted", Command: []string{"trusted-check"}, Mandatory: true, Covers: []string{"C1"}}}, ProtectedTestsHash: HashBytes([]byte("protected")), RuntimeIdentity: "fake/v1", DependencyIdentity: "deps/v1"}); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	for _, stage := range []string{"admission_before_commit", "admission_after_commit"} {
		t.Run(stage, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestAdmissionCrashChild$")
			cmd.Env = append(os.Environ(), crashEnv+"="+stage, "VIBE_VERIFY_DB="+dbPath)
			runKilled(t, cmd)
			reopened, err := storage.Open(dbPath, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = reopened.Close() }()
			manifests, err := ManifestsForRun(context.Background(), reopened, testRun)
			if err != nil {
				t.Fatal(err)
			}
			if len(manifests) != 0 {
				t.Fatalf("no manifest may exist: %+v", manifests)
			}
			var count int
			var state string
			if err := reopened.QueryRowContext(context.Background(), `SELECT COUNT(*), COALESCE(MAX(state),'') FROM verification_admissions`).Scan(&count, &state); err != nil {
				t.Fatal(err)
			}
			if stage == "admission_before_commit" && count != 0 {
				t.Fatalf("pre-commit admission must not survive: %d %s", count, state)
			}
			if stage == "admission_after_commit" && (count != 1 || state != "admitted") {
				t.Fatalf("post-commit admission must remain admitted: %d %s", count, state)
			}
		})
	}
}

func TestRuntimeCrashChild(t *testing.T) {
	stage := os.Getenv(crashEnv)
	if stage == "" {
		t.Skip("child-only test")
	}
	db, err := storage.Open(os.Getenv("VIBE_VERIFY_DB"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	ctx := context.Background()
	criteria, err := LatestCriteria(ctx, db, testRun)
	if err != nil {
		t.Fatal(err)
	}
	policy, err := LatestPolicy(ctx, db, testRun)
	if err != nil {
		t.Fatal(err)
	}
	adm, err := AdmitVerification(ctx, db, AdmitRequest{
		RunID: testRun, Scope: ScopeRun, CandidateCommit: os.Getenv("VIBE_CAND"), BaselineCommit: os.Getenv("VIBE_BASE"),
		RuntimeIdentity: "fake-runtime/v1", DependencyIdentity: "deps/v1", ProtectedTestsHash: HashBytes(nil),
	})
	if err != nil {
		t.Fatal(err)
	}
	runCrashHook = func(s string) {
		if s == stage {
			os.Exit(99)
		}
	}
	if _, err := (Runner{Runtime: FakeRuntime{Name: "fake-runtime/v1"}, Admit: func(ctx context.Context) error { return nil }}).Run(ctx, VerifyRequest{
		RunID: testRun, Workspace: os.Getenv("VIBE_WS"), ProtectedRoot: os.Getenv("VIBE_PROT"),
		CandidateRef: "refs/vibe/checkpoints/run-1/x/candidate", CandidateCommit: os.Getenv("VIBE_CAND"), BaselineCommit: os.Getenv("VIBE_BASE"),
		Criteria: criteria, Policy: policy, Admission: adm,
	}); err != nil {
		t.Fatal(err)
	}
}

func TestRuntimeCrashConsistency(t *testing.T) {
	ws, base, cand := candidateRepo(t)
	prot := protectedRoot(t)
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "state.db")
	db, err := storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, testRun, "running", "h", "p"); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveCriteria(ctx, db, testRun, "", Criteria{Requirements: []Criterion{{ID: "C1", Text: "t", Mandatory: true}}}); err != nil {
		t.Fatal(err)
	}
	protHash, err := ProtectedIdentity(prot, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SavePolicy(ctx, db, testRun, Policy{CriteriaVersion: 1, Checks: []Check{{ID: "trusted", Command: []string{"trusted-check"}, Mandatory: true, Covers: []string{"C1"}}}, ProtectedTestsHash: protHash, RuntimeIdentity: "fake-runtime/v1", DependencyIdentity: "deps/v1"}); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	cmd := exec.Command(os.Args[0], "-test.run=^TestRuntimeCrashChild$")
	cmd.Env = append(os.Environ(), crashEnv+"=runtime_inflight", "VIBE_VERIFY_DB="+dbPath,
		"VIBE_WS="+ws, "VIBE_PROT="+prot, "VIBE_BASE="+base, "VIBE_CAND="+cand)
	runKilled(t, cmd)
	reopened, err := storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = reopened.Close() }()
	if manifests, err := ManifestsForRun(ctx, reopened, testRun); err != nil || len(manifests) != 0 {
		t.Fatalf("no manifest may survive an in-flight crash: %+v %v", manifests, err)
	}
	var state string
	if err := reopened.QueryRowContext(ctx, `SELECT state FROM verification_admissions`).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != "admitted" {
		t.Fatalf("admission must remain admitted: %s", state)
	}
}
