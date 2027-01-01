package orchestrator_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

func seedOrchestratorCandidate(t *testing.T, db *storage.DB, ws string) {
	seedAttemptCandidate(t, db, ws, "att-1")
}
func seedAttemptCandidate(t *testing.T, db *storage.DB, ws, attempt string) {
	t.Helper()
	ctx := context.Background()
	chainGit(t, ws, "init", "-q")
	chainWrite(t, filepath.Join(ws, "state.go"), "package state\nfunc State()bool{return true}\n")
	chainWrite(t, filepath.Join(ws, "state_test.go"), "package state\nimport \"testing\"\nfunc TestState(t *testing.T){if !State(){t.Fatal()}}\n")
	for file, test := range map[string]string{"vibe.yaml": "vibe", "y.txt": "y"} {
		chainWrite(t, filepath.Join(ws, file), "value\n")
		chainWrite(t, filepath.Join(ws, test+"_test.go"), "package state\nimport (\"testing\";\"os\")\nfunc TestRead"+test+"(t *testing.T){if _,err:=os.Stat(\""+file+"\");err!=nil{t.Fatal(err)}}\n")
	}
	chainGit(t, ws, "add", ".")
	chainGit(t, ws, "commit", "-qm", "fixture")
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
	if err := db.BindExecutionResult(ctx, storage.ExecutionResult{
		IntentID: "intent-1", AttemptID: attempt,
		CandidateRef: "refs/vibe/checkpoints/run-1/candidate", CandidateCommit: chainGit(t, ws, "rev-parse", "HEAD"),
		OutputHash: strings.Repeat("c", 64), Evidence: strings.Repeat("e", 64),
	}); err != nil {
		t.Fatal(err)
	}
}

func orchPolicy(t *testing.T, db *storage.DB) (verification.CriteriaVersion, verification.PolicyVersion) {
	t.Helper()
	ctx := context.Background()
	criteria, err := verification.SaveCriteria(ctx, db, "run-1", "", verification.Criteria{Requirements: []verification.Criterion{{ID: "FR-01", Text: "must pass", Mandatory: true}}})
	if err != nil {
		t.Fatal(err)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil {
		t.Fatal(err)
	}
	testFile, testName := "vibe_test.go", "TestReadvibe"
	for _, f := range task.ExpectedFiles {
		if f == "state_test.go" {
			testFile, testName = "state_test.go", "TestState"
		}
	}
	policy, err := verification.SavePolicy(ctx, db, "run-1", verification.Policy{
		CriteriaVersion:    criteria.Criteria.Version,
		Checks:             []verification.Check{{ID: "trusted", Command: []string{"trusted-check"}, Mandatory: true, Covers: []string{"FR-01"}, Scope: verification.ScopeTask}},
		ProtectedPaths:     []string{testFile},
		ProtectedTestsHash: verification.HashBytes([]byte("p")), RuntimeIdentity: "fake/v1", DependencyIdentity: "deps/v1",
		FunctionalBindingVersion: verification.FunctionalBindingVersion,
		FunctionalBindings: []verification.FunctionalBinding{{
			RequirementID: "FR-01", CheckID: "trusted", TestFile: testFile, TestName: testName,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return criteria, policy
}

func orchAdmission(t *testing.T, db *storage.DB, scope, task, attempt string) verification.Admission {
	t.Helper()
	adm, err := verification.AdmitVerification(context.Background(), db, verification.AdmitRequest{
		RunID: "run-1", Scope: scope, TaskID: task, AttemptID: attempt,
		CandidateCommit: fixtureCandidate(t, db).Commit, BaselineCommit: strings.Repeat("a", 40),
		RuntimeIdentity: "fake/v1", DependencyIdentity: "deps/v1", ProtectedTestsHash: verification.HashBytes([]byte("p")),
	})
	if err != nil {
		t.Fatal(err)
	}
	return adm
}

func orchManifest(t *testing.T, db *storage.DB, adm verification.Admission, criteria verification.CriteriaVersion, policy verification.PolicyVersion, pass bool) verification.Manifest {
	t.Helper()
	var results []verification.CheckResult
	for _, check := range verification.ChecksForScope(policy.Policy, adm.Scope) {
		result := verification.CheckResult{ID: check.ID, CommandHash: verification.CommandHash(check.Command), ExitCode: exitFor(pass), Passed: pass}
		if adm.Scope == verification.ScopeTask {
			for _, binding := range verification.FunctionalBindingsForCheck(policy.Policy, check.ID) {
				result.FunctionalEvidence = append(result.FunctionalEvidence, verification.FunctionalEvidence{
					RequirementID: binding.RequirementID, TestFile: binding.TestFile, TestName: binding.TestName,
					Observed: true, Passed: pass,
				})
			}
		}
		results = append(results, result)
	}
	m, err := verification.SaveManifest(context.Background(), db, verification.Manifest{
		Workspace: fixtureCandidate(t, db).Workspace, AdmissionID: adm.ID, Scope: adm.Scope, RunID: "run-1", TaskID: adm.TaskID, AttemptID: adm.AttemptID,
		CandidateRef: "refs/vibe/checkpoints/run-1/candidate", CandidateCommit: adm.CandidateCommit, BaselineCommit: adm.BaselineCommit,
		CriteriaVersion: criteria.Criteria.Version, CriteriaHash: criteria.Hash,
		PolicyVersion: policy.Policy.Version, PolicyHash: policy.Hash,
		RuntimeIdentity: adm.RuntimeIdentity, DependencyIdentity: adm.DependencyIdentity,
		ProtectedTestsHash: adm.ProtectedTestsHash,
		Results:            results,
		Status:             statusFor(pass),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := verification.RecordAttestation(context.Background(), db, "run-1", adm.ProtectedTestsHash, adm.DependencyIdentity, adm.RuntimeIdentity); err != nil {
		t.Fatal(err)
	}
	return m
}

func statusFor(pass bool) string {
	if pass {
		return verification.StatusPassed
	}
	return verification.StatusFailed
}

func exitFor(pass bool) int {
	if pass {
		return 0
	}
	return 1
}

func seedOrchestratorVerification(t *testing.T, db *storage.DB) (verification.CriteriaVersion, verification.PolicyVersion, verification.Manifest) {
	t.Helper()
	criteria, policy := orchPolicy(t, db)
	taskAdm := orchAdmission(t, db, verification.ScopeTask, "t1", "att-1")
	taskManifest := orchManifest(t, db, taskAdm, criteria, policy, true)
	runAdm := orchAdmission(t, db, verification.ScopeRun, "", "")
	orchManifest(t, db, runAdm, criteria, policy, true)
	return criteria, policy, taskManifest
}

func TestTaskApprovalRequiresVerificationManifest(t *testing.T) {
	db := plannerDB(t)
	ctx := context.Background()
	setupApprovalRun(t, db, "verifying")
	if _, err := db.ExecContext(ctx, `UPDATE attempts SET ended_at='2026-11-19T11:00:00Z' WHERE id='att-1'`); err != nil {
		t.Fatal(err)
	}
	recordGateAndReview(t, db, "att-1", "reviewer", contracts.VerdictApprove, map[string]string{"FR-01": "gate green"}, nil)
	recordGateAndReview(t, db, "att-1", "architect", contracts.VerdictApprove, map[string]string{"FR-01": "gate green"}, nil)
	seedOrchestratorCandidate(t, db, t.TempDir())
	criteria, policy := orchPolicy(t, db)
	if err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-1", 1, "architect", "X", "corr"); !errors.Is(err, verification.ErrNoManifest) {
		t.Fatalf("approval without manifest must fail closed: %v", err)
	}
	failedAdm := orchAdmission(t, db, verification.ScopeTask, "t1", "att-1")
	orchManifest(t, db, failedAdm, criteria, policy, false)
	if err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-1", 1, "architect", "X", "corr"); err == nil {
		t.Fatal("a red trusted manifest must block approval even with an approve verdict")
	}
	passAdm := orchAdmission(t, db, verification.ScopeTask, "t1", "att-1")
	orchManifest(t, db, passAdm, criteria, policy, true)
	if err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-1", 1, "architect", "X", "corr"); err != nil {
		t.Fatalf("passing manifest approval: %v", err)
	}
	events, err := db.ListEventsAfter(ctx, db, "run-1", 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range events {
		if e.Type == "task.verification_passed" {
			found = true
		}
	}
	if !found {
		t.Fatal("approval must record the verification binding")
	}
}

func TestRunCompletionRequiresApplicableVerification(t *testing.T) {
	newFixture := func(t *testing.T) (*storage.DB, orchestrator.FinalGate) {
		db := plannerDB(t)
		ctx := context.Background()
		setupApprovalRun(t, db, "approved")
		if _, err := db.ExecContext(ctx, `UPDATE attempts SET ended_at='2026-11-19T11:00:00Z' WHERE id='att-1'`); err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExecContext(ctx, `UPDATE tasks SET updated_at='2026-11-19T11:00:00Z' WHERE id='t1'`); err != nil {
			t.Fatal(err)
		}
		if err := db.UpdateRun(ctx, db, "run-1", "verifying", "pv-1", ""); err != nil {
			t.Fatal(err)
		}
		seedOrchestratorCandidate(t, db, t.TempDir())
		gateDir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(gateDir, "scripts"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(gateDir, "scripts", "check"), []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		return db, orchestrator.FinalGate{Command: []string{"./scripts/check"}, WorkDir: gateDir, Timeout: 10 * time.Second, Env: []string{"PATH=/usr/local/bin:/usr/bin:/bin"}}
	}

	t.Run("passes with applicable evidence", func(t *testing.T) {
		db, fg := newFixture(t)
		seedOrchestratorVerification(t, db)
		if err := orchestrator.ApplyRunCompletion(context.Background(), db, "run-1", fg, "X", "corr"); err != nil {
			t.Fatalf("completion: %v", err)
		}
	})

	t.Run("rejects material criteria change", func(t *testing.T) {
		db, fg := newFixture(t)
		criteria, _, _ := seedOrchestratorVerification(t, db)
		changed := criteria.Criteria
		changed.Requirements = append(changed.Requirements, verification.Criterion{ID: "C2", Text: "more", Mandatory: false})
		if _, err := verification.SaveCriteria(context.Background(), db, "run-1", "owner change", changed); err != nil {
			t.Fatal(err)
		}
		err := orchestrator.ApplyRunCompletion(context.Background(), db, "run-1", fg, "X", "corr")
		if !errors.Is(err, verification.ErrNotApplicable) {
			t.Fatalf("stale evidence must block completion: %v", err)
		}
	})

	t.Run("rejects missing evidence", func(t *testing.T) {
		db, fg := newFixture(t)
		orchPolicy(t, db)
		err := orchestrator.ApplyRunCompletion(context.Background(), db, "run-1", fg, "X", "corr")
		if !errors.Is(err, verification.ErrNoManifest) {
			t.Fatalf("missing run-scope manifest must block completion: %v", err)
		}
	})
}

func TestHardenedCompletionNeverRunsLegacyHostGate(t *testing.T) {
	db := plannerDB(t)
	ctx := context.Background()
	ws := t.TempDir()
	if err := db.CreateHardenedRun(ctx, db, "run-h", "verifying", "h", "p"); err != nil {
		t.Fatal(err)
	}
	plan := contracts.Plan{SchemaVersion: contracts.SchemaVersion,
		Requirements: []contracts.Requirement{{ID: "FR-1", Text: "t", AcceptanceCriteria: "a"}},
		Tasks:        []contracts.PlanTask{{ID: "th", Title: "h", DependsOn: []string{}, RequirementIDs: []string{"FR-1"}, AcceptanceCriteria: []string{"a"}, ExpectedFiles: []string{"app.txt"}}},
		Risks:        []string{}, OpenQuestions: []string{}}
	if err := db.CreatePlanVersion(ctx, db, "pv-h", "run-h", 1, plan); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateTasks(ctx, db, "run-h", "pv-h", "approved", plan.Tasks); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE tasks SET updated_at='2000-01-01T00:00:00Z' WHERE id='th'`); err != nil {
		t.Fatal(err)
	}
	if err := db.UpdateRun(ctx, db, "run-h", "verifying", "pv-h", ""); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateAttempt(ctx, db, storage.Attempt{ID: "ath", RunID: "run-h", TaskID: "th", N: 1, Status: "succeeded"}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE attempts SET ended_at='2000-01-01T00:00:00Z' WHERE id='ath'`); err != nil {
		t.Fatal(err)
	}
	intent, err := db.PrepareExecutionIntent(ctx, "ih", "run-h", ws)
	if err != nil {
		t.Fatal(err)
	}
	intent, err = db.RecordIntentCheckpoint(ctx, "ih", intent.Revision, "refs/vibe/checkpoints/run-h/cp", strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	intent, err = db.AuthorizeExecutionIntent(ctx, "ih", intent.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.SettleExecutionIntent(ctx, "ih", intent.Revision, "authorized", "reconciled", strings.Repeat("e", 64)); err != nil {
		t.Fatal(err)
	}
	if err := db.BindExecutionResult(ctx, storage.ExecutionResult{IntentID: "ih", AttemptID: "ath", CandidateRef: "refs/vibe/checkpoints/run-h/candidate", CandidateCommit: strings.Repeat("b", 40), OutputHash: strings.Repeat("c", 64), Evidence: strings.Repeat("e", 64)}); err != nil {
		t.Fatal(err)
	}
	criteria, err := verification.SaveCriteria(ctx, db, "run-h", "", verification.Criteria{Requirements: []verification.Criterion{{ID: "C1", Text: "t", Mandatory: true}}})
	if err != nil {
		t.Fatal(err)
	}
	policy, err := verification.SavePolicy(ctx, db, "run-h", verification.Policy{CriteriaVersion: criteria.Criteria.Version, Checks: []verification.Check{{ID: "trusted", Command: []string{"trusted-check"}, Mandatory: true, Covers: []string{"C1"}}}, ProtectedTestsHash: verification.HashBytes([]byte("p")), RuntimeIdentity: "fake/v1", DependencyIdentity: "deps/v1"})
	if err != nil {
		t.Fatal(err)
	}
	save := func(scope, task, attempt string) {
		adm, err := verification.AdmitVerification(ctx, db, verification.AdmitRequest{RunID: "run-h", Scope: scope, TaskID: task, AttemptID: attempt, CandidateCommit: strings.Repeat("b", 40), BaselineCommit: strings.Repeat("a", 40), RuntimeIdentity: "fake/v1", DependencyIdentity: "deps/v1", ProtectedTestsHash: verification.HashBytes([]byte("p"))})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := verification.SaveManifest(ctx, db, verification.Manifest{AdmissionID: adm.ID, Scope: scope, RunID: "run-h", TaskID: task, AttemptID: attempt, CandidateRef: "refs/vibe/checkpoints/run-h/candidate", CandidateCommit: strings.Repeat("b", 40), BaselineCommit: strings.Repeat("a", 40), CriteriaVersion: criteria.Criteria.Version, CriteriaHash: criteria.Hash, PolicyVersion: policy.Policy.Version, PolicyHash: policy.Hash, RuntimeIdentity: adm.RuntimeIdentity, DependencyIdentity: adm.DependencyIdentity, ProtectedTestsHash: adm.ProtectedTestsHash, Results: []verification.CheckResult{{ID: "trusted", CommandHash: verification.CommandHash(policy.Policy.Checks[0].Command), Passed: true}}, Status: verification.StatusPassed}); err != nil {
			t.Fatal(err)
		}
		if _, err := verification.RecordAttestation(ctx, db, "run-h", adm.ProtectedTestsHash, adm.DependencyIdentity, adm.RuntimeIdentity); err != nil {
			t.Fatal(err)
		}
	}
	save(verification.ScopeTask, "th", "ath")
	save(verification.ScopeRun, "", "")
	marker := filepath.Join(t.TempDir(), "host-gate-ran")
	fg := orchestrator.FinalGate{Command: []string{"/bin/sh", "-c", "touch " + marker}, WorkDir: t.TempDir(), Timeout: 5 * time.Second, Env: []string{"PATH=/usr/bin:/bin"}}
	if err := orchestrator.ApplyRunCompletion(ctx, db, "run-h", fg, "X", "c"); err != nil {
		t.Fatalf("hardened completion: %v", err)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("hardened completion must not execute the legacy host gate")
	}
	run, err := db.GetRun(ctx, db, "run-h")
	if err != nil || run.Status != "completed" {
		t.Fatalf("run: %+v %v", run, err)
	}
}

func fixtureCandidate(t *testing.T, db *storage.DB) verification.Candidate {
	t.Helper()
	c, err := verification.LatestCandidate(context.Background(), db, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	return c
}
func seedReviewProof(t *testing.T, db *storage.DB, attempt string) {
	t.Helper()
	if _, err := db.ExecContext(context.Background(), "UPDATE attempts SET ended_at='2000-01-01T00:00:00Z' WHERE id=?", attempt); err != nil {
		t.Fatal(err)
	}
	seedAttemptCandidate(t, db, t.TempDir(), attempt)
	criteria, policy := orchPolicy(t, db)
	orchManifest(t, db, orchAdmission(t, db, verification.ScopeTask, "t1", attempt), criteria, policy, true)
}
