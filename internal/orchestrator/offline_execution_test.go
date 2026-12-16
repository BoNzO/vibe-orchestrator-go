package orchestrator_test

import (
	"context"
	"errors"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/admission"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
	"path/filepath"
	"strings"
	"testing"
)

type schedulerPipeline struct {
	db      *storage.DB
	calls   int
	fail    bool
	message string
	t       *testing.T
}

func (p *schedulerPipeline) Quiesce(context.Context) error { return nil }

func (p *schedulerPipeline) Execute(ctx context.Context, r admission.Request, cfg opencode.RunConfig, changes []workspace.CandidateChange, id string) (opencode.Outcome, storage.ExecutionResult, error) {
	p.calls++
	p.message = cfg.Message
	if id == "" || id != r.AttemptID || len(changes) != 1 || changes[0].Path != "vibe.yaml" {
		p.t.Fatalf("bad scheduler request: %+v %+v", r, changes)
	}
	if p.fail {
		return opencode.Outcome{}, storage.ExecutionResult{}, errors.New("fixture refuses launch")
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
	res, err := orchestrator.PlanRun(ctx, db, nil, req)
	if err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.ApprovePlan(ctx, db, testClock(), req.RunID, res.ApprovalID, "owner", true, "fixture", ""); err != nil {
		t.Fatal(err)
	}
	pipe := &schedulerPipeline{db: db, t: t}
	cfg := orchestrator.LoopConfig{RunID: req.RunID, RunDir: req.RunDir, MaxAttempts: 1, Offline: &orchestrator.OfflineExecution{Pipeline: pipe}}
	if _, err := orchestrator.Loop(ctx, db, nil, cfg); err == nil {
		t.Fatal("unbounded candidate scope accepted")
	}
	n, err := db.CountRunAttempts(ctx, db, req.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 || pipe.calls != 0 {
		t.Fatal("unsafe scope created an attempt or invoked the pipeline")
	}
}
