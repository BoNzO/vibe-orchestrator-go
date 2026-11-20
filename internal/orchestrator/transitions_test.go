package orchestrator_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/ids"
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

func setupApprovalRun(t *testing.T, db *storage.DB, status string) {
	t.Helper()
	ctx := context.Background()
	plan := samplePlanForTransition()
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateRun(ctx, conn, "run-1", "running", "h", "p"); err != nil {
			return err
		}
		if err := db.CreatePlanVersion(ctx, conn, "pv-1", "run-1", 1, plan); err != nil {
			return err
		}
		if err := db.CreateTasks(ctx, conn, "run-1", "pv-1", status, plan.Tasks[:1]); err != nil {
			return err
		}
		return db.CreateAttempt(ctx, conn, storage.Attempt{
			ID: "att-1", RunID: "run-1", TaskID: "t1", N: 1,
			Status: "succeeded", LeaseToken: 1,
		})
	}); err != nil {
		t.Fatal(err)
	}
}

func recordGateAndReview(t *testing.T, db *storage.DB, attempt, reviewer string, verdict contracts.Verdict, evidence map[string]string, findings []contracts.Finding) {
	t.Helper()
	ctx := context.Background()
	err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		gid, err := ids.New("gate")
		if err != nil {
			return err
		}
		if err := db.CreateGateResult(ctx, conn, storage.GateResult{
			ID: gid, RunID: "run-1", TaskID: "t1", AttemptID: attempt,
			CommandJSON: `["go","test","./..."]`, ExitCode: 0,
			OutputHash: "h", OutputExcerpt: "ok", Passed: true,
		}); err != nil {
			return err
		}
		rid, err := ids.New("rev")
		if err != nil {
			return err
		}
		return db.CreateReview(ctx, conn, rid, "run-1", "t1", attempt, reviewer, contracts.Review{
			SchemaVersion: contracts.SchemaVersion, TaskID: "t1", Verdict: verdict,
			Findings: findings, RequirementEvidence: evidence, Rationale: "r",
		})
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestApplyTaskApprovalEndToEnd(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	setupApprovalRun(t, db, "verifying")
	recordGateAndReview(t, db, "att-1", "reviewer", contracts.VerdictApprove,
		map[string]string{"FR-01": "gate green"}, nil)
	recordGateAndReview(t, db, "att-1", "architect", contracts.VerdictApprove,
		map[string]string{"FR-01": "gate green"}, nil)
	if err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-1", 1, "architect", "X", "corr"); err != nil {
		t.Fatalf("guarded approval failed: %v", err)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != "approved" {
		t.Fatalf("task: %+v %v", task, err)
	}
	// A second approval on a terminal task fails.
	if err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-1", 1, "architect", "X", "corr"); err == nil {
		t.Fatal("expected second approval to fail: task is terminal")
	}
}

func TestApplyTaskApprovalRequiresSupervisorEvidence(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	setupApprovalRun(t, db, "verifying")
	recordGateAndReview(t, db, "att-1", "reviewer", contracts.VerdictApprove,
		map[string]string{"FR-01": "R supplied evidence"}, nil)
	recordGateAndReview(t, db, "att-1", "architect", contracts.VerdictApprove, nil, nil)
	if err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-1", 1, "architect", "X", "corr"); err == nil {
		t.Fatal("R's evidence must not substitute for missing supervisor evidence")
	}
}

func TestApplyTaskApprovalRejects(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	setup := func(t *testing.T) *storage.DB {
		db := plannerDB(t)
		setupApprovalRun(t, db, "verifying")
		return db
	}
	t.Run("no gates recorded", func(t *testing.T) {
		t.Parallel()
		db := setup(t)
		if err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-1", 1, "architect", "X", "corr"); err == nil {
			t.Fatal("expected rejection without recorded gates")
		}
	})
	t.Run("gate failed", func(t *testing.T) {
		t.Parallel()
		db := setup(t)
		err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			return db.CreateGateResult(ctx, conn, storage.GateResult{
				ID: "g-1", RunID: "run-1", TaskID: "t1", AttemptID: "att-1",
				CommandJSON: `["go","test"]`, ExitCode: 1, Passed: false,
			})
		})
		if err != nil {
			t.Fatal(err)
		}
		recordGateAndReview(t, db, "att-1", "architect", contracts.VerdictApprove,
			map[string]string{"FR-01": "x"}, nil)
		if err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-1", 1, "architect", "X", "corr"); err == nil {
			t.Fatal("expected rejection on red gate")
		}
	})
	t.Run("x verdict not approve", func(t *testing.T) {
		t.Parallel()
		db := setup(t)
		recordGateAndReview(t, db, "att-1", "architect", contracts.VerdictRework,
			map[string]string{"FR-01": "x"}, nil)
		if err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-1", 1, "architect", "X", "corr"); err == nil {
			t.Fatal("expected rejection on X REWORK")
		}
	})
	t.Run("reviewer approve does not stand in for X", func(t *testing.T) {
		t.Parallel()
		db := setup(t)
		recordGateAndReview(t, db, "att-1", "reviewer", contracts.VerdictApprove,
			map[string]string{"FR-01": "x"}, nil)
		recordGateAndReview(t, db, "att-1", "architect", contracts.VerdictRework,
			map[string]string{"FR-01": "x"}, nil)
		if err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-1", 1, "architect", "X", "corr"); err == nil {
			t.Fatal("expected rejection: R APPROVE cannot replace X APPROVE")
		}
	})
	t.Run("critical finding blocks", func(t *testing.T) {
		t.Parallel()
		db := setup(t)
		recordGateAndReview(t, db, "att-1", "architect", contracts.VerdictApprove,
			map[string]string{"FR-01": "x"},
			[]contracts.Finding{{Severity: contracts.SeverityCritical, File: "a.go", Scenario: "s", Remediation: "r"}})
		if err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-1", 1, "architect", "X", "corr"); err == nil {
			t.Fatal("expected rejection on critical finding")
		}
	})
	t.Run("missing evidence", func(t *testing.T) {
		t.Parallel()
		db := setup(t)
		recordGateAndReview(t, db, "att-1", "architect", contracts.VerdictApprove, map[string]string{}, nil)
		if err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-1", 1, "architect", "X", "corr"); err == nil {
			t.Fatal("expected rejection on missing evidence")
		}
	})
	t.Run("wrong attempt", func(t *testing.T) {
		t.Parallel()
		db := setup(t)
		if err := orchestrator.ApplyTaskApproval(ctx, db, "t1", "att-9", 1, "architect", "X", "corr"); err == nil {
			t.Fatal("expected rejection for unknown attempt")
		}
	})
}

func TestApplyRunCompletion(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	finalGate := func(t *testing.T, args ...string) orchestrator.FinalGate {
		t.Helper()
		workDir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(workDir, "scripts"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(workDir, "scripts", "check"), []byte("#!/bin/sh\n[ \"$1\" = fail ] && exit 1\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		return orchestrator.FinalGate{
			Command: append([]string{"./scripts/check"}, args...), WorkDir: workDir, Env: []string{"PATH=" + os.Getenv("PATH")},
		}
	}
	t.Run("nonmandatory command rejected", func(t *testing.T) {
		t.Parallel()
		gate := finalGate(t)
		gate.Command = []string{"go", "version"}
		if err := orchestrator.ApplyRunCompletion(ctx, plannerDB(t), "run-1", gate, "owner", "corr"); err == nil || !strings.Contains(err.Error(), "mandatory gate") {
			t.Fatalf("expected mandatory gate rejection, got %v", err)
		}
	})
	t.Run("happy path", func(t *testing.T) {
		t.Parallel()
		db := plannerDB(t)
		if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			if err := db.CreateRun(ctx, conn, "run-1", "verifying", "h", "p"); err != nil {
				return err
			}
			plan := samplePlanForTransition()
			if err := db.CreatePlanVersion(ctx, conn, "pv-1", "run-1", 1, plan); err != nil {
				return err
			}
			if err := db.CreateTasks(ctx, conn, "run-1", "pv-1", "approved", plan.Tasks[:1]); err != nil {
				return err
			}
			return db.UpdateRun(ctx, conn, "run-1", "verifying", "pv-1", "")
		}); err != nil {
			t.Fatal(err)
		}
		if err := orchestrator.ApplyRunCompletion(ctx, db, "run-1", finalGate(t), "owner", "corr"); err != nil {
			t.Fatalf("completion failed: %v", err)
		}
		run, err := db.GetRun(ctx, db, "run-1")
		if err != nil || run.Status != "completed" {
			t.Fatalf("run: %+v %v", run, err)
		}
		events, err := db.ListEvents(ctx, db, "run-1", 10)
		if err != nil || len(events) == 0 || events[len(events)-1].Type != "run.completed" {
			t.Fatalf("missing completion event: %+v", events)
		}
	})
	t.Run("open task blocks", func(t *testing.T) {
		t.Parallel()
		db := plannerDB(t)
		if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			if err := db.CreateRun(ctx, conn, "run-1", "verifying", "h", "p"); err != nil {
				return err
			}
			plan := samplePlanForTransition()
			if err := db.CreatePlanVersion(ctx, conn, "pv-1", "run-1", 1, plan); err != nil {
				return err
			}
			if err := db.CreateTasks(ctx, conn, "run-1", "pv-1", "verifying", plan.Tasks[:1]); err != nil {
				return err
			}
			return db.UpdateRun(ctx, conn, "run-1", "verifying", "pv-1", "")
		}); err != nil {
			t.Fatal(err)
		}
		if err := orchestrator.ApplyRunCompletion(ctx, db, "run-1", finalGate(t), "owner", "corr"); err == nil {
			t.Fatal("expected refusal with open tasks")
		}
	})
	t.Run("red final gate blocks", func(t *testing.T) {
		t.Parallel()
		db := plannerDB(t)
		if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			if err := db.CreateRun(ctx, conn, "run-1", "verifying", "h", "p"); err != nil {
				return err
			}
			plan := samplePlanForTransition()
			if err := db.CreatePlanVersion(ctx, conn, "pv-1", "run-1", 1, plan); err != nil {
				return err
			}
			if err := db.CreateTasks(ctx, conn, "run-1", "pv-1", "approved", plan.Tasks[:1]); err != nil {
				return err
			}
			return db.UpdateRun(ctx, conn, "run-1", "verifying", "pv-1", "")
		}); err != nil {
			t.Fatal(err)
		}
		if err := orchestrator.ApplyRunCompletion(ctx, db, "run-1", finalGate(t, "fail"), "owner", "corr"); err == nil {
			t.Fatal("expected refusal on red final gate")
		}
	})
	t.Run("superseded blocked task does not block completion", func(t *testing.T) {
		t.Parallel()
		db := plannerDB(t)
		if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			if err := db.CreateRun(ctx, conn, "run-1", "verifying", "h", "p"); err != nil {
				return err
			}
			oldPlan := samplePlanForTransition()
			oldPlan.Tasks = oldPlan.Tasks[:1]
			if err := db.CreatePlanVersion(ctx, conn, "pv-1", "run-1", 1, oldPlan); err != nil {
				return err
			}
			if err := db.CreateTasks(ctx, conn, "run-1", "pv-1", "blocked", oldPlan.Tasks); err != nil {
				return err
			}
			newPlan := oldPlan
			newPlan.Tasks = append([]contracts.PlanTask(nil), oldPlan.Tasks...)
			newPlan.Tasks[0].ID = "v2-t1"
			if err := db.CreatePlanVersion(ctx, conn, "pv-2", "run-1", 2, newPlan); err != nil {
				return err
			}
			if err := db.CreateTasks(ctx, conn, "run-1", "pv-2", "approved", newPlan.Tasks); err != nil {
				return err
			}
			return db.UpdateRun(ctx, conn, "run-1", "verifying", "pv-2", "")
		}); err != nil {
			t.Fatal(err)
		}
		if err := orchestrator.ApplyRunCompletion(ctx, db, "run-1", finalGate(t), "owner", "corr"); err != nil {
			t.Fatalf("active plan should be completable: %v", err)
		}
	})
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

func TestReadyForRetry(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := plannerDB(t)
	plan := samplePlanForTransition()
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateRun(ctx, conn, "run-1", "running", "h", "p"); err != nil {
			return err
		}
		if err := db.CreatePlanVersion(ctx, conn, "pv-1", "run-1", 1, plan); err != nil {
			return err
		}
		if err := db.CreateTasks(ctx, conn, "run-1", "pv-1", "rework", plan.Tasks[:1]); err != nil {
			return err
		}
		return db.CreateAttempt(ctx, conn, storage.Attempt{
			ID: "att-1", RunID: "run-1", TaskID: "t1", N: 1,
			Status: "failed", LeaseToken: 1,
		})
	}); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.ReadyForRetry(ctx, db, "t1", 3, "engine", "corr"); err != nil {
		t.Fatalf("retry rejected: %v", err)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != "ready" {
		t.Fatalf("task: %+v %v", task, err)
	}
	if err := orchestrator.ReadyForRetry(ctx, db, "t1", 3, "engine", "corr"); err == nil {
		t.Fatal("expected rejection: task is no longer rework")
	}
}

func TestRequestReplanTransitionGuarded(t *testing.T) {
	t.Parallel()
	if err := orchestrator.RequestReplanTransition(orchestrator.RunBlocked); err != nil {
		t.Fatalf("blocked -> planning must be legal for replan: %v", err)
	}
	for _, from := range []orchestrator.RunStatus{"created", "planning", "ready", "running", "verifying", "completed"} {
		if err := orchestrator.RequestReplanTransition(from); err == nil {
			t.Fatalf("%s -> planning must be rejected outside blocked", from)
		}
	}
	// The generic machine must not offer the edge: only the guarded
	// replan path may use it.
	if err := orchestrator.TransitionRun(orchestrator.RunBlocked, orchestrator.RunPlanning); err == nil {
		t.Fatal("generic blocked -> planning must stay illegal")
	}
}

func TestApplySkipTask(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	setup := func(t *testing.T, status string) *storage.DB {
		db := plannerDB(t)
		plan := samplePlanForTransition()
		if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			if err := db.CreateRun(ctx, conn, "run-1", "running", "h", "p"); err != nil {
				return err
			}
			if err := db.CreatePlanVersion(ctx, conn, "pv-1", "run-1", 1, plan); err != nil {
				return err
			}
			return db.CreateTasks(ctx, conn, "run-1", "pv-1", status, plan.Tasks[:1])
		}); err != nil {
			t.Fatal(err)
		}
		return db
	}
	approve := func(t *testing.T, db *storage.DB, id string) {
		t.Helper()
		err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			if err := db.CreateApproval(ctx, conn, storage.Approval{
				ID: id, RunID: "run-1", Kind: orchestrator.ApprovalKindSkip,
				Payload: `{"task_id":"t1"}`, Risk: "scope",
			}); err != nil {
				return err
			}
			return db.DecideApproval(ctx, conn, id, storage.ApprovalApproved, "owner", "out of scope")
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	t.Run("happy path", func(t *testing.T) {
		t.Parallel()
		db := setup(t, "ready")
		approve(t, db, "ap-1")
		if err := orchestrator.ApplySkipTask(ctx, db, "t1", "ap-1", "owner", "dropped", "corr"); err != nil {
			t.Fatalf("skip failed: %v", err)
		}
		task, err := db.GetTask(ctx, db, "t1")
		if err != nil || task.Status != "skipped" {
			t.Fatalf("task: %+v %v", task, err)
		}
	})
	t.Run("unapproved decision rejected", func(t *testing.T) {
		t.Parallel()
		db := setup(t, "ready")
		err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			return db.CreateApproval(ctx, conn, storage.Approval{
				ID: "ap-1", RunID: "run-1", Kind: orchestrator.ApprovalKindSkip,
				Payload: `{"task_id":"t1"}`, Risk: "scope",
			})
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := orchestrator.ApplySkipTask(ctx, db, "t1", "ap-1", "owner", "dropped", "corr"); err == nil {
			t.Fatal("expected rejection of pending skip approval")
		}
	})
	t.Run("decision rolls back if task cannot be skipped", func(t *testing.T) {
		t.Parallel()
		db := setup(t, "failed")
		if err := db.CreateApproval(ctx, db, storage.Approval{
			ID: "ap-1", RunID: "run-1", TaskID: "t1", Kind: orchestrator.ApprovalKindSkip,
			Payload: `{"task_id":"t1"}`, Risk: "scope",
		}); err != nil {
			t.Fatal(err)
		}
		if err := orchestrator.DecideSkipApproval(ctx, db, "ap-1", "owner", true, "drop", "corr"); err == nil {
			t.Fatal("terminal task must reject the skip decision")
		}
		appr, err := db.GetApproval(ctx, db, "ap-1")
		if err != nil || appr.Status != storage.ApprovalPending {
			t.Fatalf("failed skip decision was committed: %+v %v", appr, err)
		}
	})
	t.Run("wrong task binding rejected", func(t *testing.T) {
		t.Parallel()
		db := setup(t, "ready")
		approve(t, db, "ap-1")
		// Tamper the approval payload: approve another task instead.
		if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			_, err := conn.ExecContext(ctx, `UPDATE approvals SET payload_json = '{"task_id":"other"}' WHERE id = 'ap-1'`)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if err := orchestrator.ApplySkipTask(ctx, db, "t1", "ap-1", "owner", "dropped", "corr"); err == nil {
			t.Fatal("expected rejection of mismatched skip approval")
		}
	})
	t.Run("terminal task rejected", func(t *testing.T) {
		t.Parallel()
		db := setup(t, "failed")
		approve(t, db, "ap-1")
		if err := orchestrator.ApplySkipTask(ctx, db, "t1", "ap-1", "owner", "dropped", "corr"); err == nil {
			t.Fatal("expected rejection on terminal task")
		}
	})
}
