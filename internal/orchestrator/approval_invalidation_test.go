package orchestrator_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

// approvalReady builds one green task manifest for att-1, ready to approve.
func approvalReady(t *testing.T) (*storage.DB, context.Context) {
	t.Helper()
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
	adm := orchAdmission(t, db, verification.ScopeTask, "t1", "att-1")
	orchManifest(t, db, adm, criteria, policy, true)
	return db, ctx
}

func seedOrchestratorCandidateCommit(t *testing.T, db *storage.DB, intentID, commit string) {
	t.Helper()
	ctx := context.Background()
	intent, err := db.PrepareExecutionIntent(ctx, intentID, "run-1", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	intent, err = db.RecordIntentCheckpoint(ctx, intentID, intent.Revision, "refs/vibe/checkpoints/run-1/"+intentID, strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	intent, err = db.AuthorizeExecutionIntent(ctx, intentID, intent.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.SettleExecutionIntent(ctx, intentID, intent.Revision, "authorized", "reconciled", strings.Repeat("e", 64)); err != nil {
		t.Fatal(err)
	}
	if err := db.BindExecutionResult(ctx, storage.ExecutionResult{
		IntentID: intentID, AttemptID: "att-1",
		CandidateRef: "refs/vibe/checkpoints/run-1/candidate-" + intentID, CandidateCommit: commit,
		OutputHash: strings.Repeat("c", 64), Evidence: strings.Repeat("e", 64),
	}); err != nil {
		t.Fatal(err)
	}
}

func orchPolicyCurrent(t *testing.T, db *storage.DB) (verification.CriteriaVersion, error) {
	t.Helper()
	return verification.LatestCriteria(context.Background(), db, "run-1")
}

// FM-13: a newer verification admission supersedes the manifest the approval
// would rely on; approval must fail closed and never pass with stale evidence.
func TestApprovalRaceRejectsSupersededManifest(t *testing.T) {
	db, ctx := approvalReady(t)
	// A newer admission for the same task attempt arrives before approval.
	orchAdmission(t, db, verification.ScopeTask, "t1", "att-1")
	err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-1", 1, "architect", "X", "corr")
	if !errors.Is(err, verification.ErrNotApplicable) || !strings.Contains(err.Error(), "supersedes") {
		t.Fatalf("superseded manifest must not approve: %v", err)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil {
		t.Fatal(err)
	}
	if task.Status == string(orchestrator.TaskApproved) {
		t.Fatal("task moved to approved with a superseded manifest")
	}
	// Positive control: fresh evidence for the same candidate must approve, so
	// the gate is not a coded refusal.
	criteria, err := orchPolicyCurrent(t, db)
	if err != nil {
		t.Fatal(err)
	}
	policy, err := verification.LatestPolicy(ctx, db, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	fresh := orchAdmission(t, db, verification.ScopeTask, "t1", "att-1")
	orchManifest(t, db, fresh, criteria, policy, true)
	if err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-1", 1, "architect", "X", "corr"); err != nil {
		t.Fatalf("fresh evidence after supersede must approve: %v", err)
	}
}

// FM-13: if the candidate commit advances between the gate and the approval,
// the approved snapshot must not silently diverge from the verified evidence.
func TestApprovalRaceRejectsCandidateChangedAfterGate(t *testing.T) {
	db, ctx := approvalReady(t)
	// Close the first intent as completed so the domain admits the next one,
	// then advance the candidate commit that discovery would feed approval.
	if err := db.CompleteVerifiedExecutionResult(ctx, storage.ExecutionResult{
		IntentID: "intent-1", AttemptID: "att-1",
		CandidateRef: "refs/vibe/checkpoints/run-1/candidate", CandidateCommit: fixtureCandidate(t, db).Commit,
		OutputHash: strings.Repeat("c", 64), Evidence: strings.Repeat("e", 64),
	}, 4); err != nil {
		t.Fatal(err)
	}
	seedOrchestratorCandidateCommit(t, db, "intent-2", strings.Repeat("d", 40))
	err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-1", 1, "architect", "X", "corr")
	if !errors.Is(err, verification.ErrNotApplicable) || !strings.Contains(err.Error(), "candidate_changed") {
		t.Fatalf("candidate change after the gate must block approval: %v", err)
	}
}

// FM-11: changing the trusted criteria or policy after the gate invalidates
// the evidence; completion must be denied, not silently accepted.
func TestApprovalRejectsEvidenceInvalidatedByPolicyChange(t *testing.T) {
	db, ctx := approvalReady(t)
	criteria, _ := orchPolicyCurrent(t, db)
	if _, err := verification.SavePolicy(ctx, db, "run-1", verification.Policy{
		CriteriaVersion:    criteria.Criteria.Version,
		Checks:             []verification.Check{{ID: "trusted", Command: []string{"trusted-check", "--changed"}, Mandatory: true, Covers: []string{"FR-01"}}},
		ProtectedTestsHash: verification.HashBytes([]byte("p")), RuntimeIdentity: "fake/v1", DependencyIdentity: "deps/v1",
	}); err != nil {
		t.Fatal(err)
	}
	err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-1", 1, "architect", "X", "corr")
	if !errors.Is(err, verification.ErrNotApplicable) {
		t.Fatalf("policy change after the gate must deny approval: %v", err)
	}
}

func TestApprovalRejectsEvidenceInvalidatedByCriteriaChange(t *testing.T) {
	db, ctx := approvalReady(t)
	if _, err := verification.SaveCriteria(ctx, db, "run-1", "owner-approval-m4", verification.Criteria{Requirements: []verification.Criterion{{ID: "FR-01", Text: "must pass differently", Mandatory: true}}}); err != nil {
		t.Fatal(err)
	}
	err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-1", 1, "architect", "X", "corr")
	if !errors.Is(err, verification.ErrNotApplicable) {
		t.Fatalf("criteria change after the gate must deny approval: %v", err)
	}
}
