package orchestrator_test

import (
	"context"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func functionalApprovalSetup(t *testing.T, title string, expected []string) (*storage.DB, context.Context) {
	t.Helper()
	db := plannerDB(t)
	ctx := context.Background()
	plan := contracts.Plan{
		SchemaVersion: contracts.SchemaVersion,
		Requirements:  []contracts.Requirement{{ID: "FR-01", Text: "Capability", AcceptanceCriteria: "observable"}},
		Tasks: []contracts.PlanTask{{
			ID: "t1", Title: title, Description: "implement", RequirementIDs: []string{"FR-01"},
			AcceptanceCriteria: []string{"observable"}, ExpectedFiles: expected, Verification: []string{"go test ./..."},
		}},
		Risks: []string{}, OpenQuestions: []string{},
	}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateRun(ctx, conn, "run-1", "running", "h", "p"); err != nil {
			return err
		}
		if err := db.CreatePlanVersion(ctx, conn, "pv-1", "run-1", 1, plan); err != nil {
			return err
		}
		if err := db.CreateTasks(ctx, conn, "run-1", "pv-1", "verifying", plan.Tasks); err != nil {
			return err
		}
		return db.CreateAttempt(ctx, conn, storage.Attempt{ID: "att-1", RunID: "run-1", TaskID: "t1", N: 1, Status: "succeeded", LeaseToken: 1})
	}); err != nil {
		t.Fatal(err)
	}
	recordGateAndReview(t, db, "att-1", "architect", contracts.VerdictApprove, map[string]string{"FR-01": "gate green"}, nil)
	if len(expected) > 1 {
		seedReviewProof(t, db, "att-1")
	}
	return db, ctx
}

func TestFunctionalApprovalIntegrationPositiveAndNegativePaths(t *testing.T) {
	t.Run("complete task-scope evidence approves", func(t *testing.T) {
		db, ctx := functionalApprovalSetup(t, "State transition", []string{"state.go", "state_test.go"})
		in, err := orchestrator.BuildApprovalInput(ctx, db, "t1", "att-1", "architect")
		if err != nil || in.Functional == nil || !in.Functional.Complete {
			t.Fatalf("functional matrix not computed/complete: in=%+v err=%v", in.Functional, err)
		}
		if err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-1", 1, "architect", "X", "corr"); err != nil {
			t.Fatalf("complete evidence rejected: %v", err)
		}
	})
	t.Run("task without implementation file is rejected", func(t *testing.T) {
		db, ctx := functionalApprovalSetup(t, "State transition", nil)
		err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-1", 1, "architect", "X", "corr")
		if err == nil || !strings.Contains(err.Error(), "functional coverage") {
			t.Fatalf("missing implementation accepted: %v", err)
		}
	})
	t.Run("task without public interface is rejected", func(t *testing.T) {
		db, ctx := functionalApprovalSetup(t, "", []string{"state.go"})
		err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-1", 1, "architect", "X", "corr")
		if err == nil || !strings.Contains(err.Error(), "functional coverage") {
			t.Fatalf("missing interface accepted: %v", err)
		}
	})
	t.Run("gate evidence from another attempt is not proof", func(t *testing.T) {
		db, ctx := functionalApprovalSetup(t, "State transition", []string{"state.go"})
		if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			return db.CreateAttempt(ctx, conn, storage.Attempt{ID: "att-2", RunID: "run-1", TaskID: "t1", N: 2, Status: "succeeded", LeaseToken: 1})
		}); err != nil {
			t.Fatal(err)
		}
		// Remove att-1 gate rows so only att-2 has a green gate.
		if _, err := db.ExecContext(ctx, `DELETE FROM gate_results WHERE attempt_id='att-1'`); err != nil {
			t.Fatal(err)
		}
		if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			return db.CreateGateResult(ctx, conn, storage.GateResult{ID: "g-other", RunID: "run-1", TaskID: "t1", AttemptID: "att-2", CommandJSON: `["go","test","./..."]`, Passed: true, OutputHash: "ho"})
		}); err != nil {
			t.Fatal(err)
		}
		in, err := orchestrator.BuildApprovalInput(ctx, db, "t1", "att-1", "architect")
		if err == nil && in.Functional != nil && in.Functional.Complete {
			t.Fatal("gate evidence from another attempt became functional proof")
		}
		err = orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-1", 1, "architect", "X", "corr")
		if err == nil {
			t.Fatal("approval succeeded without attempt-bound proof")
		}
	})
}
