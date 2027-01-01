package orchestrator_test

import (
	"context"
	"errors"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/admission"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
	"path/filepath"
	"strings"
	"testing"
)

type schedulerPipeline struct {
	db                *storage.DB
	calls             int
	fail              bool
	containedFailures int
	messages          []string
	message           string
	t                 *testing.T
}

func (p *schedulerPipeline) Quiesce(context.Context) error { return nil }

func (p *schedulerPipeline) Execute(ctx context.Context, r admission.Request, cfg opencode.RunConfig, changes []workspace.CandidateChange, id string) (opencode.Outcome, storage.ExecutionResult, error) {
	p.calls++
	p.message = cfg.Message
	p.messages = append(p.messages, cfg.Message)
	if id == "" || id != r.AttemptID || len(changes) != 1 || changes[0].Path != "vibe.yaml" {
		p.t.Fatalf("bad scheduler request: %+v %+v", r, changes)
	}
	if p.fail {
		return opencode.Outcome{}, storage.ExecutionResult{}, errors.New("fixture refuses launch")
	}
	if p.containedFailures > 0 {
		p.containedFailures--
		err := p.db.Transact(ctx, func(ctx context.Context, c storage.Conn) error {
			if _, err := c.ExecContext(ctx, `INSERT INTO execution_intents(id,run_id,workspace,phase,revision,outcome,evidence,created_at,updated_at) VALUES(?,?,?,'settled',4,'aborted','contained-fixture','now','now')`, r.IntentID, r.RunID, r.Workspace); err != nil {
				return err
			}
			_, err := c.ExecContext(ctx, `INSERT INTO execution_attempt_claims(attempt_id,intent_id,run_id,created_at) VALUES(?,?,?,'now')`, id, r.IntentID, r.RunID)
			return err
		})
		return opencode.Outcome{}, storage.ExecutionResult{}, errors.Join(err, podmanruntime.ContainedFailure(podmanruntime.ErrWorkerLength))
	}
	// Fixture represents a completed trusted pipeline; tests of the pipeline itself
	// establish external evidence integrity. This test checks scheduler bookkeeping.
	result := storage.ExecutionResult{IntentID: r.IntentID, AttemptID: id, CandidateRef: "ref", CandidateCommit: "commit", OutputHash: strings.Repeat("a", 64), Evidence: "evidence"}
	err := p.db.Transact(ctx, func(ctx context.Context, c storage.Conn) error {
		if _, err := c.ExecContext(ctx, `INSERT INTO execution_intents(id,run_id,workspace,phase,revision,outcome,evidence,created_at,updated_at) VALUES(?,?,?,'settled',4,'completed','evidence','now','now')`, r.IntentID, r.RunID, r.Workspace); err != nil {
			return err
		}
		if _, err := c.ExecContext(ctx, `INSERT INTO execution_attempt_claims(attempt_id,intent_id,run_id,created_at) VALUES(?,?,?,'now')`, id, r.IntentID, r.RunID); err != nil {
			return err
		}
		_, err := c.ExecContext(ctx, `INSERT INTO execution_results(intent_id,attempt_id,candidate_ref,candidate_commit,output_hash,evidence,created_at) VALUES(?,?,?,?,?,?,'now')`, r.IntentID, id, result.CandidateRef, result.CandidateCommit, result.OutputHash, result.Evidence)
		return err
	})
	return opencode.Outcome{}, result, err
}

func TestOfflineSchedulerCreatesAttemptWithoutApprovingTask(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "success", true: "failure"}[fail], func(t *testing.T) {
			ctx := context.Background()
			db := plannerDB(t)
			plan, err := contracts.DecodePlan([]byte(plannerPlan))
			if err != nil {
				t.Fatal(err)
			}
			req := plannerReq(t.TempDir())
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
			pipe := &schedulerPipeline{db: db, t: t, fail: fail}
			cfg := orchestrator.LoopConfig{RunID: req.RunID, RunDir: req.RunDir, MaxAttempts: 1, Offline: &orchestrator.OfflineExecution{Pipeline: pipe}}
			if _, err := orchestrator.Loop(ctx, db, nil, cfg); err == nil || pipe.calls != 0 {
				t.Fatal("unapproved plan executed")
			}
			if err := orchestrator.ApprovePlan(ctx, db, testClock(), req.RunID, res.ApprovalID, "owner", true, "fixture", ""); err != nil {
				t.Fatal(err)
			}
			out, err := orchestrator.Loop(ctx, db, nil, cfg)
			if (err != nil) != fail {
				t.Fatalf("out=%+v err=%v", out, err)
			}
			tasks, err := db.ListTasks(ctx, db, req.RunID)
			if err != nil {
				t.Fatal(err)
			}
			want := "verifying"
			if fail {
				want = "running"
			}
			if tasks[0].Status != want || tasks[0].AttemptCount != 1 || pipe.calls != 1 || out.Completed {
				t.Fatalf("tasks=%+v out=%+v calls=%d", tasks, out, pipe.calls)
			}
			for _, want := range []string{tasks[0].ID, "Setup", "Set up", "vibe.yaml", "doctor green", "go version", "UNTRUSTED DATA"} {
				if !strings.Contains(pipe.message, want) {
					t.Fatalf("offline task prompt missing %q:\n%s", want, pipe.message)
				}
			}
			_, _ = orchestrator.Loop(ctx, db, nil, cfg)
			if pipe.calls != 1 {
				t.Fatal("scheduler replayed attempt")
			}
			if _, err := db.ExecContext(ctx, `UPDATE offline_run_scopes SET baseline='changed'`); err == nil {
				t.Fatal("scope mutable")
			}
		})
	}
}

// TestOfflineTaskPromptRetainsVisiblePublicCheckMessage pins the R63 slot-1
// regression: the trusted project message (which carries the visible public
// PRD check source) must survive task-scoped prompt construction so the
// developer can see literal fixtures such as room-1 instead of guessing.
func TestOfflineTaskPromptRetainsVisiblePublicCheckMessage(t *testing.T) {
	ctx := context.Background()
	db := plannerDB(t)
	plan, err := contracts.DecodePlan([]byte(plannerPlan))
	if err != nil {
		t.Fatal(err)
	}
	req := plannerReq(t.TempDir())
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
	base := "Implement the P2 requirement.\n\nVisible public PRD check (enforced by trusted verification):\n```go\nroom_id: \"room-1\"\n```\n"
	pipe := &schedulerPipeline{db: db, t: t}
	cfg := orchestrator.LoopConfig{RunID: req.RunID, RunDir: req.RunDir, MaxAttempts: 1, Offline: &orchestrator.OfflineExecution{
		Pipeline:   pipe,
		Invocation: opencode.RunConfig{Message: base},
	}}
	if _, err := orchestrator.Loop(ctx, db, nil, cfg); err != nil {
		t.Fatalf("loop: %v", err)
	}
	if pipe.calls != 1 {
		t.Fatalf("calls = %d, want 1", pipe.calls)
	}
	for _, want := range []string{"You are Developer Y", base, "Visible public PRD check", "room-1"} {
		if !strings.Contains(pipe.message, want) {
			t.Fatalf("offline task prompt missing %q:\n%s", want, pipe.message)
		}
	}
}

func (p *schedulerPipeline) RecoverResult(ctx context.Context, intentID, attemptID string) (storage.ExecutionResult, error) {
	return p.db.GetExecutionResult(ctx, intentID)
}

func TestOfflineSchedulerRecoversBookkeepingWithoutReplay(t *testing.T) {
	ctx := context.Background()
	db := plannerDB(t)
	plan, err := contracts.DecodePlan([]byte(plannerPlan))
	if err != nil {
		t.Fatal(err)
	}
	req := plannerReq(t.TempDir())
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
	if _, err := db.ExecContext(ctx, `CREATE TRIGGER fail_completion BEFORE UPDATE ON tasks WHEN NEW.status='verifying' BEGIN SELECT RAISE(ABORT,'injected bookkeeping crash'); END`); err != nil {
		t.Fatal(err)
	}
	pipe := &schedulerPipeline{db: db, t: t}
	cfg := orchestrator.LoopConfig{RunID: req.RunID, RunDir: req.RunDir, MaxAttempts: 1, Offline: &orchestrator.OfflineExecution{Pipeline: pipe}}
	if _, err := orchestrator.Loop(ctx, db, nil, cfg); err == nil {
		t.Fatal("injected failure ignored")
	}
	if _, err := db.ExecContext(ctx, `DROP TRIGGER fail_completion`); err != nil {
		t.Fatal(err)
	}
	if _, err := orchestrator.Loop(ctx, db, nil, cfg); err != nil {
		t.Fatal(err)
	}
	tasks, err := db.ListTasks(ctx, db, req.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if tasks[0].Status != "verifying" || pipe.calls != 1 {
		t.Fatalf("not recovered: %+v calls=%d", tasks, pipe.calls)
	}
	if _, err := orchestrator.Loop(ctx, db, nil, cfg); err != nil {
		t.Fatal(err)
	}
	if pipe.calls != 1 {
		t.Fatal("replayed launch")
	}
}

func TestOfflineSchedulerRejectsUnboundedCandidatePaths(t *testing.T) {
	ctx := context.Background()
	db := plannerDB(t)
	plan, err := contracts.DecodePlan([]byte(plannerPlan))
	if err != nil {
		t.Fatal(err)
	}
	plan.Tasks[0].ExpectedFiles = []string{"**/*.go"}
	req := plannerReq(t.TempDir())
	req.DeterministicPlan = &plan
	source, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	req.OfflineScope = &orchestrator.OfflineScope{Workspace: source, Baseline: strings.Repeat("b", 40)}
	if _, err := orchestrator.PlanRun(ctx, db, nil, req); err == nil {
		t.Fatal("unbounded candidate scope accepted as a plan")
	}
	run, err := db.GetRun(ctx, db, req.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if run.Status != "created" {
		t.Fatalf("unsafe plan left run %s, want created reset", run.Status)
	}
	n, err := db.CountRunAttempts(ctx, db, req.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("unsafe scope created an attempt")
	}
}

func TestOfflineContainedFailureReworksWithinBoundedAttempts(t *testing.T) {
	ctx := context.Background()
	db := plannerDB(t)
	plan, err := contracts.DecodePlan([]byte(plannerPlan))
	if err != nil {
		t.Fatal(err)
	}
	req := plannerReq(t.TempDir())
	req.RunID = "run-contained-rework"
	req.DeterministicPlan = &plan
	source, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	req.OfflineScope = &orchestrator.OfflineScope{Workspace: source, Baseline: strings.Repeat("b", 40)}
	journal := orchestrator.NewLocalLoopJournal(db)
	res, err := journal.Plan(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	if err := journal.ApprovePlan(ctx, testClock(), req.RunID, res.ApprovalID, "owner", true, "fixture", ""); err != nil {
		t.Fatal(err)
	}
	pipe := &schedulerPipeline{db: db, t: t, containedFailures: 1}
	cfg := orchestrator.LoopConfig{RunID: req.RunID, RunDir: req.RunDir, MaxAttempts: 2, Offline: &orchestrator.OfflineExecution{Pipeline: pipe}}
	out, err := orchestrator.Loop(ctx, db, nil, cfg)
	if err != nil {
		t.Fatalf("contained failure escaped as infrastructure error: %v (out=%+v)", err, out)
	}
	tasks, err := db.ListTasks(ctx, db, req.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if tasks[0].Status != "verifying" || tasks[0].AttemptCount != 2 || pipe.calls != 2 {
		t.Fatalf("task=%+v calls=%d out=%+v", tasks[0], pipe.calls, out)
	}
	if n := countEvents(t, db, req.RunID, orchestrator.EventTaskRework); n != 1 {
		t.Fatalf("task.rework events = %d, want 1", n)
	}
	payloads, err := db.QueryContext(ctx, `SELECT payload_json FROM events WHERE run_id=? AND type=?`, req.RunID, orchestrator.EventTaskRework)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = payloads.Close() }()
	found := false
	for payloads.Next() {
		var raw string
		if err := payloads.Scan(&raw); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(raw, "offline execution aborted with preservation evidence") {
			found = true
		}
	}
	if !found {
		t.Fatal("contained rework event lost its reason")
	}
	if !strings.Contains(pipe.message, "keep reasoning and each tool call concise") || !strings.Contains(pipe.message, "make your first edit before spending a long reasoning-only turn") || !strings.Contains(pipe.message, "Implement only this task's description and acceptance criteria within the expected files") {
		t.Fatalf("retry prompt missing concise-work/scoped-task guidance: %s", pipe.message)
	}
}

func TestOfflineContainedFailureBlocksCleanlyAfterBudget(t *testing.T) {
	ctx := context.Background()
	db := plannerDB(t)
	plan, err := contracts.DecodePlan([]byte(plannerPlan))
	if err != nil {
		t.Fatal(err)
	}
	req := plannerReq(t.TempDir())
	req.RunID = "run-contained-block"
	req.DeterministicPlan = &plan
	source, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	req.OfflineScope = &orchestrator.OfflineScope{Workspace: source, Baseline: strings.Repeat("b", 40)}
	journal := orchestrator.NewLocalLoopJournal(db)
	res, err := journal.Plan(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	if err := journal.ApprovePlan(ctx, testClock(), req.RunID, res.ApprovalID, "owner", true, "fixture", ""); err != nil {
		t.Fatal(err)
	}
	pipe := &schedulerPipeline{db: db, t: t, containedFailures: 3}
	cfg := orchestrator.LoopConfig{RunID: req.RunID, RunDir: req.RunDir, MaxAttempts: 2, Offline: &orchestrator.OfflineExecution{Pipeline: pipe}}
	out, err := orchestrator.Loop(ctx, db, nil, cfg)
	if err != nil {
		t.Fatalf("bounded contained failures must block cleanly, not error: %v", err)
	}
	tasks, err := db.ListTasks(ctx, db, req.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if tasks[0].Status != "blocked" || tasks[0].AttemptCount != 3 || pipe.calls != 3 || out.RunStatus != "blocked" {
		t.Fatalf("task=%+v calls=%d out=%+v", tasks[0], pipe.calls, out)
	}
	for i, want := range []string{"3 targeted reads", "2 targeted reads", "1 targeted read"} {
		if !strings.Contains(pipe.messages[i], want) || len(pipe.messages[i]) > len(pipe.messages[0]) {
			t.Errorf("attempt %d: missing bounded strategy %q or prompt grew", i+1, want)
		}
	}
	if n := countEvents(t, db, req.RunID, orchestrator.EventTaskRework); n != 2 {
		t.Fatalf("task.rework events = %d, want 2", n)
	}
	if n := countEvents(t, db, req.RunID, orchestrator.EventTaskBlocked); n < 1 {
		t.Fatalf("task.blocked events = %d, want >=1", n)
	}
}
