package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

const crashEnv = "VIBE_APPROVAL_CRASH"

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

func crashSeed(t *testing.T, dbPath string) {
	t.Helper()
	ctx := context.Background()
	db, err := storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	ws := filepath.Join(filepath.Dir(dbPath), "ws")
	if err := db.CreateRun(ctx, db, "run-1", "running", "h", "p"); err != nil {
		t.Fatal(err)
	}
	plan := contracts.Plan{SchemaVersion: contracts.SchemaVersion,
		Requirements: []contracts.Requirement{{ID: "FR-1", Text: "t", AcceptanceCriteria: "a"}},
		Tasks:        []contracts.PlanTask{{ID: "t1", Title: "one", DependsOn: []string{}, RequirementIDs: []string{"FR-1"}, AcceptanceCriteria: []string{"a"}, ExpectedFiles: []string{"app.txt"}}},
		Risks:        []string{}, OpenQuestions: []string{}}
	if err := db.CreatePlanVersion(ctx, db, "pv-1", "run-1", 1, plan); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateTasks(ctx, db, "run-1", "pv-1", "verifying", plan.Tasks); err != nil {
		t.Fatal(err)
	}
	if err := db.UpdateRun(ctx, db, "run-1", "running", "pv-1", ""); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateAttempt(ctx, db, storage.Attempt{ID: "att-1", RunID: "run-1", TaskID: "t1", N: 1, Status: "succeeded"}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE attempts SET ended_at='2000-01-01T00:00:00Z' WHERE id='att-1'`); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateGateResult(ctx, db, storage.GateResult{ID: "g1", RunID: "run-1", TaskID: "t1", AttemptID: "att-1", CommandJSON: `["go","test","./..."]`, Passed: true}); err != nil {
		t.Fatal(err)
	}
	claimRaw, _ := json.Marshal(map[string]any{"version": 1, "interface": "one", "implementation": "app.txt", "implementation_ref": "ref:app.txt", "proof": "trusted", "test_file": "app_test.go"})
	for _, reviewer := range []string{"reviewer", "architect"} {
		if err := db.CreateReview(ctx, db, "rev-"+reviewer, "run-1", "t1", "att-1", reviewer, contracts.Review{SchemaVersion: contracts.SchemaVersion, TaskID: "t1", Verdict: contracts.VerdictApprove, RequirementEvidence: map[string]string{"FR-1": string(claimRaw)}, Rationale: "ok"}); err != nil {
			t.Fatal(err)
		}
	}
	candidate := testGitFiles(t, ws, map[string]string{"app.txt": "marker", "app_test.go": "package app\nimport (\"os\";\"testing\")\nfunc TestAPP(t *testing.T){if b,e:=os.ReadFile(\"app.txt\");e!=nil||len(b)==0{t.Fatal(e)}}\n"})
	intent, err := db.PrepareExecutionIntent(ctx, "intent-1", "run-1", ws)
	if err != nil {
		t.Fatal(err)
	}
	intent, err = db.RecordIntentCheckpoint(ctx, "intent-1", intent.Revision, "refs/vibe/checkpoints/run-1/cp", strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	intent, err = db.AuthorizeExecutionIntent(ctx, "intent-1", intent.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.SettleExecutionIntent(ctx, "intent-1", intent.Revision, "authorized", "reconciled", strings.Repeat("e", 64)); err != nil {
		t.Fatal(err)
	}
	if err := db.BindExecutionResult(ctx, storage.ExecutionResult{IntentID: "intent-1", AttemptID: "att-1", CandidateRef: "refs/vibe/checkpoints/run-1/candidate", CandidateCommit: candidate, OutputHash: strings.Repeat("c", 64), Evidence: strings.Repeat("e", 64)}); err != nil {
		t.Fatal(err)
	}
	criteria, err := verification.SaveCriteria(ctx, db, "run-1", "", verification.Criteria{Requirements: []verification.Criterion{{ID: "FR-1", Text: "t", Mandatory: true}}})
	if err != nil {
		t.Fatal(err)
	}
	policy, err := verification.SavePolicy(ctx, db, "run-1", verification.Policy{
		CriteriaVersion:    criteria.Criteria.Version,
		Checks:             []verification.Check{{ID: "trusted", Command: []string{"trusted-check"}, Mandatory: true, Covers: []string{"FR-1"}, Scope: verification.ScopeTask}},
		ProtectedPaths:     []string{"app_test.go"},
		ProtectedTestsHash: verification.HashBytes([]byte("p")), RuntimeIdentity: "fake/v1", DependencyIdentity: "deps/v1",
		FunctionalBindingVersion: verification.FunctionalBindingVersion,
		FunctionalBindings:       []verification.FunctionalBinding{{RequirementID: "FR-1", CheckID: "trusted", TestFile: "app_test.go", TestName: "TestAPP"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	save := func(scope, task, attempt string) {
		adm, err := verification.AdmitVerification(ctx, db, verification.AdmitRequest{RunID: "run-1", Scope: scope, TaskID: task, AttemptID: attempt, CandidateCommit: candidate, BaselineCommit: strings.Repeat("a", 40), RuntimeIdentity: "fake/v1", DependencyIdentity: "deps/v1", ProtectedTestsHash: verification.HashBytes([]byte("p"))})
		if err != nil {
			t.Fatal(err)
		}
		var results []verification.CheckResult
		if scope == verification.ScopeTask {
			results = []verification.CheckResult{{
				ID: "trusted", CommandHash: verification.CommandHash(policy.Policy.Checks[0].Command), Passed: true,
				FunctionalEvidence: []verification.FunctionalEvidence{{RequirementID: "FR-1", TestFile: "app_test.go", TestName: "TestAPP", Observed: true, Passed: true}},
			}}
		}
		if _, err := verification.SaveManifest(ctx, db, verification.Manifest{Workspace: ws, AdmissionID: adm.ID, Scope: scope, RunID: "run-1", TaskID: task, AttemptID: attempt, CandidateRef: "refs/vibe/checkpoints/run-1/candidate", CandidateCommit: candidate, BaselineCommit: strings.Repeat("a", 40), CriteriaVersion: criteria.Criteria.Version, CriteriaHash: criteria.Hash, PolicyVersion: policy.Policy.Version, PolicyHash: policy.Hash, RuntimeIdentity: adm.RuntimeIdentity, DependencyIdentity: adm.DependencyIdentity, ProtectedTestsHash: adm.ProtectedTestsHash, Results: results, Status: verification.StatusPassed}); err != nil {
			t.Fatal(err)
		}
		if _, err := verification.RecordAttestation(ctx, db, "run-1", adm.ProtectedTestsHash, adm.DependencyIdentity, adm.RuntimeIdentity); err != nil {
			t.Fatal(err)
		}
	}
	save(verification.ScopeTask, "t1", "att-1")
	save(verification.ScopeRun, "", "")
}

func TestApprovalCrashChild(t *testing.T) {
	stage := os.Getenv(crashEnv)
	if stage == "" {
		t.Skip("child-only test")
	}
	db, err := storage.Open(os.Getenv("VIBE_APPROVAL_DB"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	transitionCrashHook = func(s string) {
		if s == stage {
			os.Exit(99)
		}
	}
	if err := ApplyTaskApproval(context.Background(), db, "t1", "att-1", 1, "architect", "X", "c"); err != nil {
		t.Fatal(err)
	}
}

func TestApprovalCommitCrashConsistency(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "state.db")
	crashSeed(t, dbPath)
	for _, stage := range []string{"approval_before_commit", "approval_after_commit"} {
		t.Run(stage, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestApprovalCrashChild$")
			cmd.Env = append(os.Environ(), crashEnv+"="+stage, "VIBE_APPROVAL_DB="+dbPath)
			runKilled(t, cmd)
			db, err := storage.Open(dbPath, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = db.Close() }()
			task, err := db.GetTask(context.Background(), db, "t1")
			if err != nil {
				t.Fatal(err)
			}
			events, err := db.ListEventsAfter(context.Background(), db, "run-1", 0, 100)
			if err != nil {
				t.Fatal(err)
			}
			approved := false
			for _, e := range events {
				if e.Type == "task.approved" {
					approved = true
				}
			}
			if stage == "approval_before_commit" {
				if task.Status == "approved" || approved {
					t.Fatalf("pre-commit crash must not approve: %s %v", task.Status, approved)
				}
				return
			}
			if task.Status != "approved" || !approved {
				t.Fatalf("post-commit approval must survive: %s %v", task.Status, approved)
			}
		})
	}
}

func TestCompletionCrashChild(t *testing.T) {
	stage := os.Getenv(crashEnv)
	if stage == "" {
		t.Skip("child-only test")
	}
	db, err := storage.Open(os.Getenv("VIBE_APPROVAL_DB"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	transitionCrashHook = func(s string) {
		if s == stage {
			os.Exit(99)
		}
	}
	_ = ApplyRunCompletion(context.Background(), db, "run-1", FinalGate{Command: []string{"./scripts/check"}, WorkDir: os.Getenv("VIBE_GATE_DIR"), Timeout: 10 * time.Second, Env: []string{"PATH=/usr/local/bin:/usr/bin:/bin"}}, "X", "c")
}

func crashSeedCompletion(t *testing.T, dbPath string) string {
	t.Helper()
	crashSeed(t, dbPath)
	db, err := storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `UPDATE tasks SET status='approved', updated_at='2000-01-01T00:00:00Z' WHERE id='t1'`); err != nil {
		t.Fatal(err)
	}
	if err := db.UpdateRun(ctx, db, "run-1", "verifying", "pv-1", ""); err != nil {
		t.Fatal(err)
	}
	gateDir := filepath.Join(filepath.Dir(dbPath), "gate")
	if err := os.MkdirAll(filepath.Join(gateDir, "scripts"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gateDir, "scripts", "check"), []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return gateDir
}

func TestCompletionCommitCrashConsistency(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "state.db")
	gateDir := crashSeedCompletion(t, dbPath)
	for _, stage := range []string{"completion_before_commit", "completion_after_commit"} {
		t.Run(stage, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestCompletionCrashChild$")
			cmd.Env = append(os.Environ(), crashEnv+"="+stage, "VIBE_APPROVAL_DB="+dbPath, "VIBE_GATE_DIR="+gateDir)
			runKilled(t, cmd)
			db, err := storage.Open(dbPath, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = db.Close() }()
			run, err := db.GetRun(context.Background(), db, "run-1")
			if err != nil {
				t.Fatal(err)
			}
			events, err := db.ListEventsAfter(context.Background(), db, "run-1", 0, 100)
			if err != nil {
				t.Fatal(err)
			}
			completed := false
			for _, e := range events {
				if e.Type == "run.completed" {
					completed = true
				}
			}
			if stage == "completion_before_commit" {
				if run.Status == "completed" || completed {
					t.Fatalf("pre-commit crash must not complete: %s %v", run.Status, completed)
				}
				return
			}
			if run.Status != "completed" || !completed {
				t.Fatalf("post-commit completion must survive: %s %v", run.Status, completed)
			}
		})
	}
}

func testGitFiles(t *testing.T, dir string, files map[string]string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for f, b := range files {
		if err := os.WriteFile(filepath.Join(dir, f), []byte(b), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var out []byte
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "-qm", "fixture"}, {"rev-parse", "HEAD"}} {
		var err error
		out, err = exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatal(err, string(out))
		}
	}
	return strings.TrimSpace(string(out))
}
