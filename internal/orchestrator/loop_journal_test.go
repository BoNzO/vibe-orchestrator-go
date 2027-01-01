package orchestrator_test

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

type recordingJournal struct {
	*orchestrator.LocalLoopJournal
	starts, begins, finishes int
}

func (r *recordingJournal) StartRun(ctx context.Context, runID string, limits orchestrator.Limits, engineOwner, actor, corrID string) error {
	r.starts++
	return r.LocalLoopJournal.StartRun(ctx, runID, limits, engineOwner, actor, corrID)
}

func (r *recordingJournal) BeginTaskAttempt(ctx context.Context, req orchestrator.TaskAttemptRequest) (orchestrator.AttemptStart, error) {
	r.begins++
	return r.LocalLoopJournal.BeginTaskAttempt(ctx, req)
}

func (r *recordingJournal) FinishOfflineTask(ctx context.Context, req orchestrator.FinishOfflineTaskRequest) error {
	r.finishes++
	return r.LocalLoopJournal.FinishOfflineTask(ctx, req)
}

type offlineObservation struct {
	Result       orchestrator.LoopResult
	TaskStatus   string
	AttemptCount int
	PipeCalls    int
	TaskEvents   int
}

func prepareOfflineJournalRun(t *testing.T, runID string) (*storage.DB, orchestrator.LoopConfig, *schedulerPipeline) {
	t.Helper()
	ctx := context.Background()
	db := plannerDB(t)
	plan, err := contracts.DecodePlan([]byte(plannerPlan))
	if err != nil {
		t.Fatal(err)
	}
	req := plannerReq(t.TempDir())
	req.RunID = runID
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
	pipe := &schedulerPipeline{db: db, t: t}
	cfg := orchestrator.LoopConfig{
		RunID: req.RunID, RunDir: req.RunDir, MaxAttempts: 1, MaxReplans: 0,
		Offline: &orchestrator.OfflineExecution{Pipeline: pipe},
	}
	return db, cfg, pipe
}

func observeOfflineLoop(t *testing.T, useJournal bool) offlineObservation {
	t.Helper()
	db, cfg, pipe := prepareOfflineJournalRun(t, "run-1")
	ctx := context.Background()
	var (
		out orchestrator.LoopResult
		err error
	)
	if useJournal {
		rec := &recordingJournal{LocalLoopJournal: orchestrator.NewLocalLoopJournal(db)}
		out, err = orchestrator.LoopWithJournal(ctx, db, rec, nil, cfg)
		if rec.starts != 1 || rec.begins != 1 || rec.finishes != 1 {
			t.Fatalf("offline path did not use the journal: %+v", rec)
		}
	} else {
		out, err = orchestrator.Loop(ctx, db, nil, cfg)
	}
	if err != nil {
		t.Fatalf("loop: %v", err)
	}
	tasks, err := db.ListTasks(ctx, db, cfg.RunID)
	if err != nil {
		t.Fatal(err)
	}
	var events int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM events WHERE run_id=? AND task_id IS NOT NULL`, cfg.RunID).Scan(&events); err != nil {
		t.Fatal(err)
	}
	return offlineObservation{
		Result: out, TaskStatus: tasks[0].Status,
		AttemptCount: tasks[0].AttemptCount, PipeCalls: pipe.calls, TaskEvents: events,
	}
}

func TestLoopWithJournalMatchesLoopOfflinePipeline(t *testing.T) {
	legacy := observeOfflineLoop(t, false)
	journal := observeOfflineLoop(t, true)
	if legacy != journal {
		t.Fatalf("Loop and LoopWithJournal diverged:\nlegacy=%+v\njournal=%+v", legacy, journal)
	}
	if legacy.TaskStatus != "verifying" || legacy.PipeCalls != 1 || legacy.Result.Completed {
		t.Fatalf("unexpected offline observation: %+v", legacy)
	}
}

func prepareRunningJournalTask(t *testing.T) (*storage.DB, *orchestrator.LocalLoopJournal, string, string) {
	t.Helper()
	db, cfg, _ := prepareOfflineJournalRun(t, "run-1")
	ctx := context.Background()
	journal := orchestrator.NewLocalLoopJournal(db)
	if err := journal.StartRun(ctx, cfg.RunID, orchestrator.Limits{MaxAttempts: 1}, "engine", "orchestrator", "corr"); err != nil {
		t.Fatal(err)
	}
	tasks, err := db.ListTasks(ctx, db, cfg.RunID)
	if err != nil {
		t.Fatal(err)
	}
	taskID := tasks[0].ID
	if err := journal.MarkTaskReady(ctx, taskID, "orchestrator", "corr"); err != nil {
		t.Fatal(err)
	}
	return db, journal, cfg.RunID, taskID
}

func countEvents(t *testing.T, db *storage.DB, runID, eventType string) int {
	t.Helper()
	var n int
	if err := db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM events WHERE run_id=? AND type=?`, runID, eventType).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func seedCompletedExecution(t *testing.T, db *storage.DB, runID string, result storage.ExecutionResult) {
	t.Helper()
	err := db.Transact(context.Background(), func(ctx context.Context, c storage.Conn) error {
		if _, err := c.ExecContext(ctx, `INSERT INTO execution_intents(id,run_id,workspace,phase,revision,outcome,evidence,created_at,updated_at) VALUES(?,?,?,'settled',4,'completed',?,'now','now')`, result.IntentID, runID, "workspace", result.Evidence); err != nil {
			return err
		}
		if _, err := c.ExecContext(ctx, `INSERT INTO execution_attempt_claims(attempt_id,intent_id,run_id,created_at) VALUES(?,?,?,'now')`, result.AttemptID, result.IntentID, runID); err != nil {
			return err
		}
		_, err := c.ExecContext(ctx, `INSERT INTO execution_results(intent_id,attempt_id,candidate_ref,candidate_commit,output_hash,evidence,created_at) VALUES(?,?,?,?,?,?,'now')`, result.IntentID, result.AttemptID, result.CandidateRef, result.CandidateCommit, result.OutputHash, result.Evidence)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func seedAbortedExecution(t *testing.T, db *storage.DB, runID, intentID, attemptID string) {
	t.Helper()
	err := db.Transact(context.Background(), func(ctx context.Context, c storage.Conn) error {
		if _, err := c.ExecContext(ctx, `INSERT INTO execution_intents(id,run_id,workspace,phase,revision,outcome,evidence,created_at,updated_at) VALUES(?,?,?,'settled',4,'aborted','evidence','now','now')`, intentID, runID, "workspace"); err != nil {
			return err
		}
		_, err := c.ExecContext(ctx, `INSERT INTO execution_attempt_claims(attempt_id,intent_id,run_id,created_at) VALUES(?,?,?,'now')`, attemptID, intentID, runID)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestLoopJournalBeginFinishAtomic(t *testing.T) {
	ctx := context.Background()
	db, journal, runID, taskID := prepareRunningJournalTask(t)
	request := orchestrator.TaskAttemptRequest{RunID: runID, TaskID: taskID, MaxAttempts: 1, CorrelationID: "corr"}
	start, err := journal.BeginTaskAttempt(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	if start.AttemptID == "" || start.N != 1 {
		t.Fatalf("attempt: %+v", start)
	}
	if _, err := journal.BeginTaskAttempt(ctx, request); err == nil {
		t.Fatal("second begin must be refused")
	}
	if n, err := db.CountAttempts(ctx, db, taskID); err != nil || n != 1 {
		t.Fatalf("attempts after duplicate begin: %d %v", n, err)
	}
	if n := countEvents(t, db, runID, orchestrator.EventTaskRunning); n != 1 {
		t.Fatalf("task.running events = %d, want 1", n)
	}

	result := storage.ExecutionResult{
		IntentID: "intent-finish", AttemptID: start.AttemptID,
		CandidateRef: "ref", CandidateCommit: "commit",
		OutputHash: strings.Repeat("a", 64), Evidence: "evidence",
	}
	seedCompletedExecution(t, db, runID, result)
	finish := orchestrator.FinishOfflineTaskRequest{
		RunID: runID, TaskID: taskID, AttemptID: start.AttemptID,
		N: start.N, Result: result, CorrelationID: "corr",
	}
	if err := journal.FinishOfflineTask(ctx, finish); err != nil {
		t.Fatal(err)
	}
	if err := journal.FinishOfflineTask(ctx, finish); !errors.Is(err, storage.ErrIntentConflict) {
		t.Fatalf("second finish = %v, want intent conflict", err)
	}
	if n, err := db.CountAttempts(ctx, db, taskID); err != nil || n != 1 {
		t.Fatalf("attempts after duplicate finish: %d %v", n, err)
	}
	task, err := db.GetTask(ctx, db, taskID)
	if err != nil || task.Status != "verifying" || task.AttemptCount != 1 {
		t.Fatalf("task after finish: %+v %v", task, err)
	}
	if n := countEvents(t, db, runID, orchestrator.EventTaskVerifying); n != 1 {
		t.Fatalf("task.verifying events = %d, want 1", n)
	}
}

func TestLoopJournalFinishAbortAtomic(t *testing.T) {
	ctx := context.Background()
	db, journal, runID, taskID := prepareRunningJournalTask(t)
	start, err := journal.BeginTaskAttempt(ctx, orchestrator.TaskAttemptRequest{RunID: runID, TaskID: taskID, MaxAttempts: 1, CorrelationID: "corr"})
	if err != nil {
		t.Fatal(err)
	}
	seedAbortedExecution(t, db, runID, "intent-abort", start.AttemptID)
	task, err := db.GetTask(ctx, db, taskID)
	if err != nil {
		t.Fatal(err)
	}
	attempt, err := db.GetAttempt(ctx, db, taskID, task.AttemptCount)
	if err != nil {
		t.Fatal(err)
	}
	request := orchestrator.FinishOfflineAbortRequest{
		RunID: runID, Task: task, Attempt: attempt,
		IntentID: "intent-abort", MaxAttempts: 1, CorrelationID: "corr",
	}
	if err := journal.FinishOfflineAbort(ctx, request); err != nil {
		t.Fatal(err)
	}
	// The same abort committed twice is a no-op, never a duplicate event.
	current, err := db.GetTask(ctx, db, taskID)
	if err != nil {
		t.Fatal(err)
	}
	request.Task = current
	if err := journal.FinishOfflineAbort(ctx, request); err != nil {
		t.Fatalf("idempotent abort: %v", err)
	}
	if n, err := db.CountAttempts(ctx, db, taskID); err != nil || n != 1 {
		t.Fatalf("attempts after abort: %d %v", n, err)
	}
	if current.Status != "blocked" || current.AttemptCount != 1 {
		t.Fatalf("task after abort: %+v", current)
	}
	attempt, err = db.GetAttempt(ctx, db, taskID, current.AttemptCount)
	if err != nil || attempt.Status != "unknown" {
		t.Fatalf("attempt after abort: %+v %v", attempt, err)
	}
	if n := countEvents(t, db, runID, orchestrator.EventTaskBlocked); n != 1 {
		t.Fatalf("task.blocked events = %d, want 1", n)
	}
}

func TestBeginTaskAttemptCountsOnlyProductiveAttempts(t *testing.T) {
	ctx := context.Background()
	db, cfg, _ := prepareOfflineJournalRun(t, "run-productive")
	journal := orchestrator.NewLocalLoopJournal(db)
	runID := cfg.RunID
	if err := journal.StartRun(ctx, runID, orchestrator.Limits{MaxAttempts: 2}, "engine", "orchestrator", "corr"); err != nil {
		t.Fatal(err)
	}
	tasks, err := db.ListTasks(ctx, db, runID)
	if err != nil {
		t.Fatal(err)
	}
	taskID := tasks[0].ID
	if err := journal.MarkTaskReady(ctx, taskID, "orchestrator", "corr"); err != nil {
		t.Fatal(err)
	}
	first, err := journal.BeginTaskAttempt(ctx, orchestrator.TaskAttemptRequest{RunID: runID, TaskID: taskID, MaxAttempts: 2, CorrelationID: "corr"})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Transact(ctx, func(ctx context.Context, c storage.Conn) error {
		if err := db.FinishAttempt(ctx, c, first.AttemptID, "unknown", nil, "", storage.AttemptAudit{}); err != nil {
			return err
		}
		if err := db.ReleaseLease(ctx, c, taskID, int64(first.N)); err != nil {
			return err
		}
		if err := db.CreateAttempt(ctx, c, storage.Attempt{ID: "att-productive", RunID: runID, TaskID: taskID, N: 2, Status: "succeeded", LeaseToken: 2}); err != nil {
			return err
		}
		if err := db.FinishAttempt(ctx, c, "att-productive", "succeeded", nil, "outhash", storage.AttemptAudit{}); err != nil {
			return err
		}
		_, err := c.ExecContext(ctx, `UPDATE tasks SET status='rework', attempt_count=2 WHERE id=?`, taskID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	third, err := journal.BeginTaskAttempt(ctx, orchestrator.TaskAttemptRequest{RunID: runID, TaskID: taskID, MaxAttempts: 2, CorrelationID: "corr"})
	if err != nil {
		t.Fatalf("contained abort must not consume productive attempt budget: %v", err)
	}
	if third.AttemptID == "" || third.N != 3 {
		t.Fatalf("third attempt = %+v", third)
	}
}

func TestFinishOfflineAbortRequeuesAfterProductiveRework(t *testing.T) {
	ctx := context.Background()
	db, cfg, _ := prepareOfflineJournalRun(t, "run-contained-after-rework")
	journal := orchestrator.NewLocalLoopJournal(db)
	runID := cfg.RunID
	if err := journal.StartRun(ctx, runID, orchestrator.Limits{MaxAttempts: 6}, "engine", "orchestrator", "corr"); err != nil {
		t.Fatal(err)
	}
	tasks, err := db.ListTasks(ctx, db, runID)
	if err != nil {
		t.Fatal(err)
	}
	taskID := tasks[0].ID
	if err := journal.MarkTaskReady(ctx, taskID, "orchestrator", "corr"); err != nil {
		t.Fatal(err)
	}
	first, err := journal.BeginTaskAttempt(ctx, orchestrator.TaskAttemptRequest{RunID: runID, TaskID: taskID, MaxAttempts: 2, CorrelationID: "corr"})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Transact(ctx, func(ctx context.Context, c storage.Conn) error {
		if err := db.FinishAttempt(ctx, c, first.AttemptID, "succeeded", nil, "outhash", storage.AttemptAudit{}); err != nil {
			return err
		}
		if err := db.ReleaseLease(ctx, c, taskID, int64(first.N)); err != nil {
			return err
		}
		_, err := c.ExecContext(ctx, `UPDATE tasks SET status='rework', attempt_count=1 WHERE id=?`, taskID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	second, err := journal.BeginTaskAttempt(ctx, orchestrator.TaskAttemptRequest{RunID: runID, TaskID: taskID, MaxAttempts: 2, CorrelationID: "corr"})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Transact(ctx, func(ctx context.Context, c storage.Conn) error {
		if _, err := c.ExecContext(ctx, `INSERT INTO execution_intents(id,run_id,workspace,phase,revision,outcome,evidence,created_at,updated_at) VALUES(?,?,?,'settled',4,'aborted','contained-fixture','now','now')`, "intent-contained-after", runID, "workspace"); err != nil {
			return err
		}
		_, err := c.ExecContext(ctx, `INSERT INTO execution_attempt_claims(attempt_id,intent_id,run_id,created_at) VALUES(?,?,?,'now')`, second.AttemptID, "intent-contained-after", runID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := journal.FinishOfflineAbort(ctx, orchestrator.FinishOfflineAbortRequest{
		RunID: runID, Task: storage.Task{ID: taskID, RunID: runID},
		Attempt:  storage.Attempt{ID: second.AttemptID, N: second.N},
		IntentID: "intent-contained-after", MaxAttempts: 2, CorrelationID: "corr",
	}); err != nil {
		t.Fatal(err)
	}
	task, err := db.GetTask(ctx, db, taskID)
	if err != nil {
		t.Fatal(err)
	}
	if task.Status != "rework" {
		t.Fatalf("contained abort after one productive attempt must requeue rework, got %+v", task)
	}
	third, err := journal.BeginTaskAttempt(ctx, orchestrator.TaskAttemptRequest{RunID: runID, TaskID: taskID, MaxAttempts: 2, CorrelationID: "corr"})
	if err != nil || third.N != 3 {
		t.Fatalf("replacement attempt = %+v err=%v", third, err)
	}
}

// TestFinishOfflineAbortRequeuesContainedBetweenProductiveAttempts pins I197
// (R60 P5): an unknown attempt does not consume productive budget, and a
// contained abort after a productive failure must still allow the remaining
// productive attempt instead of blocking because the raw row ordinal reached
// MaxAttempts+1. Contained aborts remain bounded to MaxAttempts per task.
func TestFinishOfflineAbortRequeuesContainedBetweenProductiveAttempts(t *testing.T) {
	ctx := context.Background()
	db, cfg, _ := prepareOfflineJournalRun(t, "run-contained-between-productive")
	journal := orchestrator.NewLocalLoopJournal(db)
	runID := cfg.RunID
	if err := journal.StartRun(ctx, runID, orchestrator.Limits{MaxAttempts: 6}, "engine", "orchestrator", "corr"); err != nil {
		t.Fatal(err)
	}
	tasks, err := db.ListTasks(ctx, db, runID)
	if err != nil {
		t.Fatal(err)
	}
	taskID := tasks[0].ID
	if err := journal.MarkTaskReady(ctx, taskID, "orchestrator", "corr"); err != nil {
		t.Fatal(err)
	}
	if err := db.Transact(ctx, func(ctx context.Context, c storage.Conn) error {
		if err := db.CreateAttempt(ctx, c, storage.Attempt{ID: "att-u1", RunID: runID, TaskID: taskID, N: 1, Status: "unknown", LeaseToken: 1}); err != nil {
			return err
		}
		if err := db.FinishAttempt(ctx, c, "att-u1", "unknown", nil, "", storage.AttemptAudit{}); err != nil {
			return err
		}
		if err := db.CreateAttempt(ctx, c, storage.Attempt{ID: "att-p2", RunID: runID, TaskID: taskID, N: 2, Status: "running", LeaseToken: 2}); err != nil {
			return err
		}
		if err := db.FinishAttempt(ctx, c, "att-p2", "succeeded", nil, "outhash", storage.AttemptAudit{}); err != nil {
			return err
		}
		_, err := c.ExecContext(ctx, `UPDATE tasks SET status='rework', attempt_count=2 WHERE id=?`, taskID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	third, err := journal.BeginTaskAttempt(ctx, orchestrator.TaskAttemptRequest{RunID: runID, TaskID: taskID, MaxAttempts: 2, CorrelationID: "corr"})
	if err != nil || third.N != 3 {
		t.Fatalf("third attempt = %+v err=%v", third, err)
	}
	if err := db.Transact(ctx, func(ctx context.Context, c storage.Conn) error {
		if _, err := c.ExecContext(ctx, `INSERT INTO execution_intents(id,run_id,workspace,phase,revision,outcome,evidence,created_at,updated_at) VALUES(?,?,?,'settled',4,'aborted','contained-fixture','now','now')`, "intent-contained-between", runID, "workspace"); err != nil {
			return err
		}
		_, err := c.ExecContext(ctx, `INSERT INTO execution_attempt_claims(attempt_id,intent_id,run_id,created_at) VALUES(?,?,?,'now')`, third.AttemptID, "intent-contained-between", runID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := journal.FinishOfflineAbort(ctx, orchestrator.FinishOfflineAbortRequest{
		RunID: runID, Task: storage.Task{ID: taskID, RunID: runID},
		Attempt:  storage.Attempt{ID: third.AttemptID, N: third.N},
		IntentID: "intent-contained-between", MaxAttempts: 2, CorrelationID: "corr",
	}); err != nil {
		t.Fatal(err)
	}
	task, err := db.GetTask(ctx, db, taskID)
	if err != nil {
		t.Fatal(err)
	}
	if task.Status != "rework" {
		t.Fatalf("contained abort with one productive attempt left must requeue, got %+v", task)
	}
	fourth, err := journal.BeginTaskAttempt(ctx, orchestrator.TaskAttemptRequest{RunID: runID, TaskID: taskID, MaxAttempts: 2, CorrelationID: "corr"})
	if err != nil || fourth.N != 4 {
		t.Fatalf("remaining productive attempt = %+v err=%v", fourth, err)
	}
}

func TestR19LengthStreakReset(t *testing.T) {
	ctx := context.Background()
	db, j, run, task := prepareRunningJournalTask(t)
	for n, length := range []bool{true, false, true} {
		start, err := j.BeginTaskAttempt(ctx, orchestrator.TaskAttemptRequest{RunID: run, TaskID: task, MaxAttempts: 2, CorrelationID: "corr"})
		if err != nil {
			t.Fatal(err)
		}
		intent := "intent-" + start.AttemptID
		seedAbortedExecution(t, db, run, intent, start.AttemptID)
		att, err := j.Attempt(ctx, task, start.N)
		if err != nil {
			t.Fatal(err)
		}
		req := orchestrator.FinishOfflineAbortRequest{RunID: run, Task: storage.Task{ID: task, RunID: run}, Attempt: att, IntentID: intent, MaxAttempts: 2, CorrelationID: "corr", WorkerLength: length}
		for range 2 {
			if err := j.FinishOfflineAbort(ctx, req); err != nil {
				t.Fatal(err)
			}
		}
		snapshot, err := orchestrator.NewLocalLoopJournal(db).LoadSnapshot(ctx, run)
		if err != nil {
			t.Fatal(err)
		}
		if got := snapshot.WorkerLengthStreak[task]; got != []int{1, 0, 1}[n] {
			t.Fatalf("step %d: unexpected streak %d", n, got)
		}
	}
	if n := countEvents(t, db, run, "execution.worker_length"); n != 2 {
		t.Fatalf("length events %d", n)
	}
}
