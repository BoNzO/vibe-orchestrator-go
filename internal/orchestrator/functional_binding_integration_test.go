package orchestrator_test

import (
	"context"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

// Regression (b)/(c): a legacy or C1-only policy is readable but never maps
// owner criteria C1 to PRD requirement FR-01 automatically.
func TestLegacyPolicyWithoutFunctionalBindingNeverCovers(t *testing.T) {
	db := plannerDB(t)
	ctx := context.Background()
	setupApprovalRun(t, db, "verifying")
	recordGateAndReview(t, db, "att-1", "architect", contracts.VerdictApprove, map[string]string{"FR-01": "gate green"}, nil)
	ws := t.TempDir()
	seedAttemptCandidate(t, db, ws, "att-1")
	if _, err := db.ExecContext(ctx, `UPDATE attempts SET ended_at='2000-01-01T00:00:00Z' WHERE id='att-1'`); err != nil {
		t.Fatal(err)
	}
	criteria, err := verification.SaveCriteria(ctx, db, "run-1", "", verification.Criteria{Requirements: []verification.Criterion{{ID: "C1", Text: "owner criterion", Mandatory: true}}})
	if err != nil {
		t.Fatal(err)
	}
	policy, err := verification.SavePolicy(ctx, db, "run-1", verification.Policy{
		CriteriaVersion:    criteria.Criteria.Version,
		Checks:             []verification.Check{{ID: "trusted", Command: []string{"trusted-check"}, Mandatory: true, Covers: []string{"C1"}, Scope: verification.ScopeTask}},
		ProtectedTestsHash: verification.HashBytes([]byte("p")), RuntimeIdentity: "fake/v1", DependencyIdentity: "deps/v1",
	})
	if err != nil {
		t.Fatal(err)
	}
	candidate := fixtureCandidate(t, db)
	adm, err := verification.AdmitVerification(ctx, db, verification.AdmitRequest{
		RunID: "run-1", Scope: verification.ScopeTask, TaskID: "t1", AttemptID: "att-1",
		CandidateCommit: candidate.Commit, BaselineCommit: strings.Repeat("a", 40),
		RuntimeIdentity: "fake/v1", DependencyIdentity: "deps/v1", ProtectedTestsHash: verification.HashBytes([]byte("p")),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := verification.SaveManifest(ctx, db, verification.Manifest{
		AdmissionID: adm.ID, Scope: adm.Scope, RunID: "run-1", TaskID: adm.TaskID, AttemptID: adm.AttemptID,
		Workspace: candidate.Workspace, CandidateRef: candidate.Ref, CandidateCommit: adm.CandidateCommit, BaselineCommit: adm.BaselineCommit,
		CriteriaVersion: criteria.Criteria.Version, CriteriaHash: criteria.Hash,
		PolicyVersion: policy.Policy.Version, PolicyHash: policy.Hash,
		RuntimeIdentity: adm.RuntimeIdentity, DependencyIdentity: adm.DependencyIdentity, ProtectedTestsHash: adm.ProtectedTestsHash,
		Results: []verification.CheckResult{{ID: "trusted", CommandHash: verification.CommandHash([]string{"trusted-check"}), ExitCode: 0, Passed: true}},
		Status:  verification.StatusPassed,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := verification.RecordAttestation(ctx, db, "run-1", adm.ProtectedTestsHash, adm.DependencyIdentity, adm.RuntimeIdentity); err != nil {
		t.Fatal(err)
	}
	in, err := orchestrator.BuildApprovalInput(ctx, db, "t1", "att-1", "architect")
	if err != nil || in.Functional == nil || len(in.Functional.Rows) != 1 {
		t.Fatalf("functional matrix unavailable: %+v %v", in.Functional, err)
	}
	if row := in.Functional.Rows[0]; row.Status != "UNVERIFIED" || row.Satisfied {
		t.Fatalf("legacy/C1 policy attributed coverage: %+v", row)
	}
	if err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-1", 1, "architect", "owner", "c"); err == nil || !strings.Contains(err.Error(), "functional coverage") {
		t.Fatalf("missing explicit binding approved: %v", err)
	}
}
