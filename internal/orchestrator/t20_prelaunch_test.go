package orchestrator_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
)

func TestT20R3PlanRejectsPromptBudgetOverflowBeforeApproval(t *testing.T) {
	ctx := context.Background()
	db := plannerDB(t)
	plan, err := contracts.DecodePlan([]byte(plannerPlan))
	if err != nil {
		t.Fatal(err)
	}
	req := plannerReq(t.TempDir())
	req.Project = "P1"
	req.DeterministicPlan = &plan
	source, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	req.OfflineScope = &orchestrator.OfflineScope{Workspace: source, Baseline: strings.Repeat("b", 40)}
	req.OfflineInvocation = &opencode.RunConfig{Agent: "developer", Model: "synthetic", Message: strings.Repeat("X", 20000), Timeout: time.Minute, MaxOutputBytes: 1 << 20}
	_, err = orchestrator.PlanRun(ctx, db, nil, req)
	if err == nil || !strings.Contains(err.Error(), "prompt budget rejected") || !strings.Contains(err.Error(), "responsible_section=") || !strings.Contains(err.Error(), "budget_bytes=") {
		t.Fatalf("oversized plan not rejected with structured budget error: %v", err)
	}
	var planVersions, tasks int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM plan_versions WHERE run_id=?`, req.RunID).Scan(&planVersions); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM tasks WHERE run_id=?`, req.RunID).Scan(&tasks); err != nil {
		t.Fatal(err)
	}
	if planVersions != 0 || tasks != 0 {
		t.Fatalf("rejected plan persisted: plan_versions=%d tasks=%d", planVersions, tasks)
	}
	run, err := db.GetRun(ctx, db, req.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if run.Status != "created" {
		t.Fatalf("run status = %s, want created reset (initial plan rejected)", run.Status)
	}
}

func TestT20R3ExecuteOfflinePromptBudgetFailureLeavesNoRunningState(t *testing.T) {
	ctx := context.Background()
	db := plannerDB(t)
	plan, err := contracts.DecodePlan([]byte(plannerPlan))
	if err != nil {
		t.Fatal(err)
	}
	req := plannerReq(t.TempDir())
	req.Project = "P1"
	req.DeterministicPlan = &plan
	source, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	req.OfflineScope = &orchestrator.OfflineScope{Workspace: source, Baseline: strings.Repeat("b", 40)}
	res, err := orchestrator.PlanRun(ctx, db, nil, req)
	if err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.ApprovePlan(ctx, db, testClock(), req.RunID, res.ApprovalID, "owner", true, "fixture", ""); err != nil {
		t.Fatal(err)
	}
	pipe := &schedulerPipeline{db: db, t: t}
	cfg := orchestrator.LoopConfig{RunID: req.RunID, RunDir: req.RunDir, MaxAttempts: 1, Project: "P1", Offline: &orchestrator.OfflineExecution{
		Pipeline:   pipe,
		Invocation: opencode.RunConfig{Agent: "developer", Model: "synthetic", Message: strings.Repeat("X", 20000)},
	}}
	_, err = orchestrator.Loop(ctx, db, nil, cfg)
	if err == nil || !strings.Contains(err.Error(), "mandatory prompt exceeds context budget") || !strings.Contains(err.Error(), "responsible_section=") {
		t.Fatalf("prelaunch prompt budget failure not structured: %v", err)
	}
	if pipe.calls != 0 {
		t.Fatalf("pipeline launched on deterministic prelaunch failure: calls=%d", pipe.calls)
	}
	tasks, err := db.ListTasks(ctx, db, req.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) == 0 {
		t.Fatal("plan tasks missing")
	}
	for _, task := range tasks {
		if task.Status == "running" || task.AttemptCount != 0 {
			t.Fatalf("residual task state after prelaunch failure: %+v", task)
		}
	}
	for _, table := range []string{"attempts", "execution_intents", "execution_attempt_claims", "execution_results"} {
		var n int
		if err := db.QueryRowContext(ctx, `SELECT count(*) FROM `+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("%s rows after deterministic prelaunch failure = %d, want 0", table, n)
		}
	}
}
