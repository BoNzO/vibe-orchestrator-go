package orchestrator_test

import (
	"context"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"testing"
)

func TestDeterministicPlanUsesLifecycle(t *testing.T) {
	db := plannerDB(t)
	plan, err := contracts.DecodePlan([]byte(plannerPlan))
	if err != nil {
		t.Fatal(err)
	}
	req := plannerReq(t.TempDir())
	req.DeterministicPlan = &plan
	req.Executable = ""
	req.Agent = ""
	req.SchemaRef = ""
	req.RequireApproval = false // Deterministic input must not bypass owner approval.
	runner := &stubRunner{}
	result, err := orchestrator.PlanRun(context.Background(), db, runner, req)
	if err != nil {
		t.Fatal(err)
	}
	run, err := db.GetRun(context.Background(), db, req.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if run.Status != "awaiting_plan_approval" || result.ApprovalID == "" || runner.calls != 0 {
		t.Fatalf("run=%+v result=%+v calls=%d", run, result, runner.calls)
	}
	tasks, err := db.ListTasks(context.Background(), db, req.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 2 || tasks[0].Status != "pending" {
		t.Fatalf("tasks=%+v", tasks)
	}
	if _, err := orchestrator.PlanRun(context.Background(), db, runner, req); err == nil {
		t.Fatal("replayed plan accepted")
	}
}

func TestDeterministicPlanRejectsInvalidScope(t *testing.T) {
	db := plannerDB(t)
	plan, err := contracts.DecodePlan([]byte(plannerPlan))
	if err != nil {
		t.Fatal(err)
	}
	plan.Tasks[0].Verification = []string{"sh -c evil"}
	req := plannerReq(t.TempDir())
	req.DeterministicPlan = &plan
	if _, err := orchestrator.PlanRun(context.Background(), db, &stubRunner{}, req); err == nil {
		t.Fatal("invalid verification accepted")
	}
	tasks, err := db.ListTasks(context.Background(), db, req.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 0 {
		t.Fatal("partial plan persisted")
	}
}

func TestDeterministicPlanScopeFailureRollsBackRun(t *testing.T) {
	for _, baseline := range []string{"", "not-a-commit"} {
		t.Run(baseline, func(t *testing.T) {
			db := plannerDB(t)
			ctx := context.Background()
			plan, err := contracts.DecodePlan([]byte(plannerPlan))
			if err != nil {
				t.Fatal(err)
			}
			req := plannerReq(t.TempDir())
			req.DeterministicPlan = &plan
			req.OfflineScope = &orchestrator.OfflineScope{Workspace: t.TempDir(), Baseline: baseline}
			if _, err := orchestrator.PlanRun(ctx, db, nil, req); err == nil {
				t.Fatal("invalid scope accepted")
			}
			if _, err := db.GetRun(ctx, db, req.RunID); err != storage.ErrNotFound {
				t.Fatalf("partial run: %v", err)
			}
		})
	}
}
