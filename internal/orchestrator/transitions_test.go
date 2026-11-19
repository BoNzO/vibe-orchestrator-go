package orchestrator_test

import (
	"context"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func goodApprovalInput() orchestrator.ApprovalInput {
	return orchestrator.ApprovalInput{
		GatePassed:     true,
		GateEvidence:   "exit 0",
		XVerdict:       contracts.VerdictApprove,
		RequirementIDs: []string{"FR-01"},
		Evidence:       map[string]string{"FR-01": "gate green"},
	}
}

func TestApproveTaskTransitionGuarded(t *testing.T) {
	t.Parallel()
	if err := orchestrator.ApproveTaskTransition("verifying", goodApprovalInput()); err != nil {
		t.Fatalf("guarded approval rejected: %v", err)
	}
	if err := orchestrator.ApproveTaskTransition("running", goodApprovalInput()); err == nil {
		t.Fatal("approval outside verifying must fail")
	}
	bad := goodApprovalInput()
	bad.GatePassed = false
	if err := orchestrator.ApproveTaskTransition("verifying", bad); err == nil {
		t.Fatal("red gate must block the guarded approval")
	}
}

func TestCompleteRunTransitionGuarded(t *testing.T) {
	t.Parallel()
	if err := orchestrator.CompleteRunTransition("verifying", true, true); err != nil {
		t.Fatalf("guarded completion rejected: %v", err)
	}
	for _, c := range []struct {
		name string
		from orchestrator.RunStatus
		all  bool
		gate bool
	}{
		{"wrong state", "running", true, true},
		{"tasks open", "verifying", false, true},
		{"gate red", "verifying", true, false},
	} {
		if err := orchestrator.CompleteRunTransition(c.from, c.all, c.gate); err == nil {
			t.Fatalf("%s: expected rejection", c.name)
		}
	}
}

func TestNodesFromPlanRejectsUnknownStatus(t *testing.T) {
	t.Parallel()
	tasks := []contracts.PlanTask{{ID: "t1", Title: "t"}}
	if _, err := orchestrator.NodesFromPlan(tasks, map[string]orchestrator.TaskStatus{"t1": "exploding"}); err == nil {
		t.Fatal("expected unknown status rejection")
	}
	if _, err := orchestrator.NodesFromPlan(tasks, map[string]orchestrator.TaskStatus{"t1": "approved"}); err != nil {
		t.Fatalf("known status rejected: %v", err)
	}
}

func setupTransitionRun(t *testing.T) (*storage.DB, context.Context) {
	t.Helper()
	db := plannerDB(t)
	ctx := context.Background()
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateRun(ctx, conn, "run-1", "created", "h", "p")
	}); err != nil {
		t.Fatal(err)
	}
	return db, ctx
}

func TestApplyRunTransitionEmitsEvent(t *testing.T) {
	t.Parallel()
	db, ctx := setupTransitionRun(t)
	if err := orchestrator.ApplyRunTransition(ctx, db, "run-1", "planning", "", "",
		"engine", "run.planning", `{}`, "corr"); err != nil {
		t.Fatal(err)
	}
	run, err := db.GetRun(ctx, db, "run-1")
	if err != nil || run.Status != "planning" {
		t.Fatalf("run: %+v %v", run, err)
	}
	events, err := db.ListEvents(ctx, db, "run-1", 10)
	if err != nil || len(events) != 1 || events[0].Type != "run.planning" {
		t.Fatalf("events: %+v %v", events, err)
	}
	if err := orchestrator.ApplyRunTransition(ctx, db, "run-1", "completed", "", "",
		"engine", "x", `{}`, "corr"); err == nil {
		t.Fatal("expected planning->completed to fail: completion needs its guard")
	}
}

func TestApplyTaskApprovalEndToEnd(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	plan := samplePlanForTransition()
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateRun(ctx, conn, "run-1", "running", "h", "p"); err != nil {
			return err
		}
		if err := db.CreatePlanVersion(ctx, conn, "pv-1", "run-1", 1, plan); err != nil {
			return err
		}
		return db.CreateTasks(ctx, conn, "run-1", "pv-1", "verifying", plan.Tasks[:1])
	}); err != nil {
		t.Fatal(err)
	}
	in := goodApprovalInput()
	if err := orchestrator.ApplyTaskApproval(ctx, db, "t1", 1, in, "X", "corr"); err != nil {
		t.Fatalf("guarded approval failed: %v", err)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != "approved" {
		t.Fatalf("task: %+v %v", task, err)
	}
	bad := goodApprovalInput()
	bad.XVerdict = contracts.VerdictRework
	if err := orchestrator.ApplyTaskApproval(ctx, db, "t1", 2, bad, "X", "corr"); err == nil {
		t.Fatal("expected second approval to fail: task is terminal")
	}
}

func samplePlanForTransition() contracts.Plan {
	return contracts.Plan{
		SchemaVersion: contracts.SchemaVersion,
		Requirements: []contracts.Requirement{
			{ID: "FR-01", Text: "Setup", AcceptanceCriteria: "doctor green"},
		},
		Tasks: []contracts.PlanTask{
			{ID: "t1", Title: "Setup", Description: "d",
				RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"a"},
				ExpectedFiles: []string{"vibe.yaml"}, Verification: []string{"vibe doctor"}},
		},
	}
}
