package orchestrator_test

import (
	"context"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

type hardenedGateMode int

const (
	gateManifestMissing hardenedGateMode = iota
	gateManifestPassedWithNoTaskChecks
	gateManifestFailed
	gateManifestStale
	gateManifestOtherAttempt
	gateFailedRowWithPassedManifest
)

func setupHardenedGateRun(t *testing.T, mode hardenedGateMode) (*storage.DB, context.Context, verification.Manifest, string, string) {
	t.Helper()
	ctx := context.Background()
	db := plannerDB(t)
	plan := samplePlanForTransition()
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateHardenedRun(ctx, conn, "run-1", "running", "h", "p"); err != nil {
			return err
		}
		if err := db.CreatePlanVersion(ctx, conn, "pv-1", "run-1", 1, plan); err != nil {
			return err
		}
		if err := db.CreateTasks(ctx, conn, "run-1", "pv-1", "verifying", plan.Tasks[:1]); err != nil {
			return err
		}
		return db.CreateAttempt(ctx, conn, storage.Attempt{ID: "att-1", RunID: "run-1", TaskID: "t1", N: 1, Status: "succeeded", LeaseToken: 1})
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE attempts SET ended_at='2026-11-19T11:00:00Z' WHERE id='att-1'`); err != nil {
		t.Fatal(err)
	}
	ws := t.TempDir()
	seedOrchestratorCandidate(t, db, ws)
	criteria, err := verification.SaveCriteria(ctx, db, "run-1", "", verification.Criteria{Requirements: []verification.Criterion{{ID: "FR-01", Text: "must pass", Mandatory: true}}})
	if err != nil {
		t.Fatal(err)
	}
	check := verification.Check{ID: "run-check", Command: []string{"trusted-run"}, Mandatory: true, Covers: []string{"FR-01"}, Scope: verification.ScopeRun}
	switch mode {
	case gateManifestFailed:
		check = verification.Check{ID: "task-check", Command: []string{"trusted-task"}, Mandatory: true, Covers: []string{"FR-01"}, Scope: verification.ScopeTask}
	case gateManifestPassedWithNoTaskChecks:
		// keep the run-scope check and add an explicit task-scope proof
	}
	checks := []verification.Check{check}
	if mode == gateManifestPassedWithNoTaskChecks {
		checks = append(checks, verification.Check{ID: "task-functional", Command: []string{"trusted-task"}, Mandatory: true, Covers: []string{"FR-01"}, Scope: verification.ScopeTask})
	}
	var bindings []verification.FunctionalBinding
	var protectedPaths []string
	for _, c := range checks {
		if c.Scope == verification.ScopeTask && strings.Contains(strings.Join(c.Covers, ","), "FR-01") {
			protectedPaths = []string{"vibe_test.go"}
			bindings = []verification.FunctionalBinding{{RequirementID: "FR-01", CheckID: c.ID, TestFile: "vibe_test.go", TestName: "TestReadvibe"}}
		}
	}
	pol := verification.Policy{
		CriteriaVersion: criteria.Criteria.Version, Checks: checks, ProtectedPaths: protectedPaths,
		ProtectedTestsHash: verification.HashBytes([]byte("p")), RuntimeIdentity: "fake/v1", DependencyIdentity: "deps/v1",
	}
	if len(bindings) > 0 {
		pol.FunctionalBindingVersion = verification.FunctionalBindingVersion
		pol.FunctionalBindings = bindings
	}
	policy, err := verification.SavePolicy(ctx, db, "run-1", pol)
	if err != nil {
		t.Fatal(err)
	}
	if mode == gateFailedRowWithPassedManifest {
		if err := db.CreateGateResult(ctx, db, storage.GateResult{ID: "g-red", RunID: "run-1", TaskID: "t1", AttemptID: "att-1", CommandJSON: `["trusted-run"]`, ExitCode: 1, Passed: false}); err != nil {
			t.Fatal(err)
		}
	}
	var manifest verification.Manifest
	if mode != gateManifestMissing {
		taskAdm := orchAdmission(t, db, verification.ScopeTask, "t1", "att-1")
		results := []verification.CheckResult(nil)
		status := verification.StatusPassed
		switch mode {
		case gateManifestFailed:
			results = []verification.CheckResult{{ID: "task-check", CommandHash: verification.CommandHash(check.Command), ExitCode: 1, Passed: false,
				FunctionalEvidence: []verification.FunctionalEvidence{{RequirementID: "FR-01", TestFile: "vibe_test.go", TestName: "TestReadvibe", Observed: true, Passed: false}}}}
			status = verification.StatusFailed
		case gateManifestPassedWithNoTaskChecks:
			results = []verification.CheckResult{{ID: "task-functional", CommandHash: verification.CommandHash(checks[1].Command), ExitCode: 0, Passed: true,
				FunctionalEvidence: []verification.FunctionalEvidence{{RequirementID: "FR-01", TestFile: "vibe_test.go", TestName: "TestReadvibe", Observed: true, Passed: true}}}}
		}
		manifest, err = verification.SaveManifest(ctx, db, verification.Manifest{
			AdmissionID: taskAdm.ID, Scope: taskAdm.Scope, RunID: "run-1", TaskID: "t1", AttemptID: "att-1",
			Workspace:    ws,
			CandidateRef: "refs/vibe/checkpoints/run-1/candidate", CandidateCommit: taskAdm.CandidateCommit, BaselineCommit: taskAdm.BaselineCommit,
			CriteriaVersion: criteria.Criteria.Version, CriteriaHash: criteria.Hash,
			PolicyVersion: policy.Policy.Version, PolicyHash: policy.Hash,
			RuntimeIdentity: taskAdm.RuntimeIdentity, DependencyIdentity: taskAdm.DependencyIdentity,
			ProtectedTestsHash: taskAdm.ProtectedTestsHash, Results: results, Status: status,
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := verification.RecordAttestation(ctx, db, "run-1", taskAdm.ProtectedTestsHash, taskAdm.DependencyIdentity, taskAdm.RuntimeIdentity); err != nil {
			t.Fatal(err)
		}
	}
	switch mode {
	case gateManifestStale:
		if _, err := db.ExecContext(ctx, `UPDATE attempts SET ended_at='2030-01-01T00:00:00Z' WHERE id='att-1'`); err != nil {
			t.Fatal(err)
		}
	case gateManifestOtherAttempt:
		if err := db.CreateAttempt(ctx, db, storage.Attempt{ID: "att-2", RunID: "run-1", TaskID: "t1", N: 2, Status: "succeeded"}); err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExecContext(ctx, `UPDATE attempts SET ended_at='2026-11-19T11:00:00Z' WHERE id='att-2'`); err != nil {
			t.Fatal(err)
		}
	}
	return db, ctx, manifest, initTaskRepo(t), t.TempDir()
}

func hardenedReviewReq(runDir, workDir, attemptID string) orchestrator.ReviewRequest {
	req := reviewReq(runDir, workDir)
	req.AttemptID = attemptID
	req.ReviewerEnabled = false
	req.MaxAttempts = 1
	return req
}

func TestHardenedTaskWithNoTaskChecksUsesPassedManifestForReviewAndApproval(t *testing.T) {
	db, ctx, manifest, workDir, runDir := setupHardenedGateRun(t, gateManifestPassedWithNoTaskChecks)
	stub := &queueStub{outcomes: []opencode.Outcome{reviewOutcomeFor(t, contracts.VerdictApprove, "t1", claimEvidence("Setup", "vibe.yaml", "ref:vibe.yaml", "task-functional", "vibe_test.go"))}}
	res, err := orchestrator.RunTaskReviews(ctx, db, stub, hardenedReviewReq(runDir, workDir, "att-1"))
	if err != nil {
		t.Fatal(err)
	}
	if stub.calls != 1 {
		t.Fatalf("reviewer was not reached with zero gate_results: calls=%d res=%+v", stub.calls, res)
	}
	if res.Action != orchestrator.ReviewActionApprove {
		t.Fatalf("review action = %+v, want approve", res)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != string(orchestrator.TaskApproved) {
		t.Fatalf("task = %+v err=%v, want approved", task, err)
	}
	in, err := orchestrator.BuildApprovalInput(ctx, db, "t1", "att-1", "architect")
	if err != nil {
		t.Fatal(err)
	}
	if !in.GatePassed || !strings.Contains(in.GateEvidence, manifest.ID) {
		t.Fatalf("approval input did not use trusted manifest: %+v", in)
	}
}

func TestHardenedGateProofRejectsUnusableManifest(t *testing.T) {
	cases := []struct {
		name string
		mode hardenedGateMode
	}{
		{"missing", gateManifestMissing},
		{"failed", gateManifestFailed},
		{"stale", gateManifestStale},
		{"other attempt", gateManifestOtherAttempt},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db, ctx, _, workDir, runDir := setupHardenedGateRun(t, tc.mode)
			attemptID := "att-1"
			if tc.mode == gateManifestOtherAttempt {
				attemptID = "att-2"
			}
			if _, err := orchestrator.BuildApprovalInput(ctx, db, "t1", attemptID, "architect"); err == nil {
				t.Fatal("approval input accepted unusable manifest")
			}
			stub := &queueStub{}
			_, err := orchestrator.RunTaskReviews(ctx, db, stub, hardenedReviewReq(runDir, workDir, attemptID))
			if err != nil {
				t.Fatal(err)
			}
			if stub.calls != 0 {
				t.Fatalf("reviewer invoked despite unusable manifest: calls=%d", stub.calls)
			}
			task, err := db.GetTask(ctx, db, "t1")
			if err != nil || task.Status != string(orchestrator.TaskBlocked) {
				t.Fatalf("task = %+v err=%v, want blocked", task, err)
			}
		})
	}
}

func TestFailedGateRowRemainsBlockingWithPassedManifest(t *testing.T) {
	db, ctx, _, workDir, runDir := setupHardenedGateRun(t, gateFailedRowWithPassedManifest)
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateReview(ctx, conn, "rev-x", "run-1", "t1", "att-1", "architect", contracts.Review{
			SchemaVersion: contracts.SchemaVersion, TaskID: "t1", Verdict: contracts.VerdictApprove,
			RequirementEvidence: map[string]string{"FR-01": "gate green"}, Rationale: "reviewed",
		})
	}); err != nil {
		t.Fatal(err)
	}
	in, err := orchestrator.BuildApprovalInput(ctx, db, "t1", "att-1", "architect")
	if err != nil {
		t.Fatal(err)
	}
	if in.GatePassed {
		t.Fatalf("failed gate row was ignored: %+v", in)
	}
	stub := &queueStub{}
	_, err = orchestrator.RunTaskReviews(ctx, db, stub, hardenedReviewReq(runDir, workDir, "att-1"))
	if err != nil {
		t.Fatal(err)
	}
	if stub.calls != 0 {
		t.Fatalf("reviewer invoked despite failed gate row: calls=%d", stub.calls)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != string(orchestrator.TaskBlocked) {
		t.Fatalf("task = %+v err=%v, want blocked", task, err)
	}
}
