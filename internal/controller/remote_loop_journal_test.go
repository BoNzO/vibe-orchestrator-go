package controller_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/clock"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/controller"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

type loopFixture struct {
	db      *storage.DB
	store   *runtimeauthority.Store
	record  runtimeauthority.Record
	guest   runtimeauthority.Guest
	journal *runtimeauthority.StorageJournal
	runID   string
	taskID  string
}

func newLoopFixture(t *testing.T) *loopFixture {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()
	journalPath := filepath.Join(dir, "state.db")
	db, err := storage.Open(journalPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	domain := filepath.Join(dir, "domain")
	if err := os.Mkdir(domain, 0o700); err != nil {
		t.Fatal(err)
	}
	continuity := filepath.Join(dir, "continuity.json")
	if err := os.WriteFile(continuity, []byte(`{"version":1,"domains":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	store := runtimeauthority.NewStore(filepath.Join(dir, "authority.json"))
	store.ContinuityPath = continuity
	req := runtimeauthority.CreateRequest{
		DomainRoot: domain, Journal: journalPath,
		VMName: "vm-1", MachineID: "machine-1", InstanceID: "instance-1",
	}
	record, token, err := store.Create(req)
	if err != nil {
		t.Fatal(err)
	}
	plan := contracts.Plan{
		SchemaVersion: 1,
		Requirements:  []contracts.Requirement{{ID: "R1", Text: "requirement", AcceptanceCriteria: "ok"}},
		Tasks: []contracts.PlanTask{{
			ID: "task-1", Title: "task", Description: "do it",
			RequirementIDs: []string{"R1"}, ExpectedFiles: []string{"main.go"},
			Verification: []string{"go test ./..."}, AcceptanceCriteria: []string{"works"},
		}},
	}
	if err := db.CreateRun(ctx, db, "run-1", "ready", "prd-hash", "prd.md"); err != nil {
		t.Fatal(err)
	}
	if err := db.CreatePlanVersion(ctx, db, "pv-1", "run-1", 1, plan); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateTasks(ctx, db, "run-1", "pv-1", "pending", plan.Tasks); err != nil {
		t.Fatal(err)
	}
	journal, err := runtimeauthority.NewStorageJournal(db, journalPath)
	if err != nil {
		t.Fatal(err)
	}
	handler := controller.NewHostLoopCommandHandler(db).WithServices(controller.HostLoopServices{})
	journal.WithLoopCommandHandler(handler)
	return &loopFixture{
		db: db, store: store, record: record, journal: journal,
		guest: runtimeauthority.Guest{
			DomainRoot: req.DomainRoot, Journal: req.Journal,
			VMName: req.VMName, MachineID: req.MachineID, InstanceID: req.InstanceID,
			Epoch: record.Epoch, Token: token,
		},
		runID: "run-1", taskID: "task-1",
	}
}

func (f *loopFixture) startReadyRun(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	local := orchestrator.NewLocalLoopJournal(f.db)
	if err := local.StartRun(ctx, f.runID, orchestrator.Limits{MaxAttempts: 1}, "engine", "orchestrator", "setup"); err != nil {
		t.Fatal(err)
	}
	if err := local.MarkTaskReady(ctx, f.taskID, "orchestrator", "setup"); err != nil {
		t.Fatal(err)
	}
}

func (f *loopFixture) useServices(services controller.HostLoopServices) {
	f.journal.WithLoopCommandHandler(controller.NewHostLoopCommandHandler(f.db, services))
}

type loopHarness struct {
	client net.Conn
	done   chan error
}

func startLoopHarness(ctx context.Context, client, server net.Conn, store *runtimeauthority.Store, journal *runtimeauthority.StorageJournal) *loopHarness {
	h := &loopHarness{client: client, done: make(chan error, 1)}
	go func() {
		h.done <- runtimeauthority.ServeHostAuthorityWithJournal(ctx, server, store, journal)
	}()
	return h
}

func (h *loopHarness) wait(t *testing.T, timeout time.Duration) {
	t.Helper()
	select {
	case err := <-h.done:
		if err != nil && !errors.Is(err, context.Canceled) {
			t.Logf("harness ended: %v", err)
		}
	case <-time.After(timeout):
		t.Fatal("host dispatcher did not stop")
	}
}

func startLoopForTest(t *testing.T, f *loopFixture) (*runtimeauthority.GuestClient, *loopHarness) {
	t.Helper()
	clientConn, serverConn := net.Pipe()
	h := startLoopHarness(context.Background(), clientConn, serverConn, f.store, f.journal)
	client, err := runtimeauthority.NewGuestClient(clientConn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = client.Close()
		h.wait(t, 2*time.Second)
	})
	return client, h
}

func TestRemoteLoopJournalLoadBeginAbort(t *testing.T) {
	ctx := context.Background()
	f := newLoopFixture(t)
	client, _ := startLoopForTest(t, f)
	remote, err := controller.NewRemoteLoopJournal(client, f.guest)
	if err != nil {
		t.Fatal(err)
	}

	snap, err := remote.LoadSnapshot(ctx, f.runID)
	if err != nil {
		t.Fatalf("load snapshot: %v", err)
	}
	if snap.Run.ID != f.runID || len(snap.Tasks) != 1 || snap.Tasks[0].ID != f.taskID {
		t.Fatalf("unexpected snapshot: %+v", snap)
	}
	if !snap.HasPlan || snap.PlanVersion == 0 {
		t.Fatalf("snapshot lost its plan: %+v", snap)
	}

	if err := remote.StartRun(ctx, f.runID, orchestrator.Limits{MaxAttempts: 1}, "engine", "orchestrator", "corr"); err != nil {
		t.Fatalf("start run: %v", err)
	}
	if err := remote.MarkTaskReady(ctx, f.taskID, "orchestrator", "corr"); err != nil {
		t.Fatalf("mark ready: %v", err)
	}
	snap, err = remote.LoadSnapshot(ctx, f.runID)
	if err != nil {
		t.Fatalf("load running snapshot: %v", err)
	}
	if snap.Tasks[0].Status != "ready" {
		t.Fatalf("task is %s, want ready", snap.Tasks[0].Status)
	}

	start, err := remote.BeginTaskAttempt(ctx, orchestrator.TaskAttemptRequest{
		RunID: f.runID, TaskID: f.taskID, MaxAttempts: 1, CorrelationID: "corr",
	})
	if err != nil {
		t.Fatalf("begin attempt: %v", err)
	}
	if start.AttemptID == "" || start.N != 1 || start.Task.ID != f.taskID {
		t.Fatalf("unexpected attempt start: %+v", start)
	}
	if n, err := remote.CountAttempts(ctx, f.taskID); err != nil || n != 1 {
		t.Fatalf("remote attempt count = %d, %v", n, err)
	}
	if att, err := remote.Attempt(ctx, f.taskID, 1); err != nil || att.ID != start.AttemptID {
		t.Fatalf("remote attempt = %+v, %v", att, err)
	}

	intentID := "intent-abort"
	seedAbortedExecution(t, f.db, f.runID, intentID, start.AttemptID)
	task, err := f.db.GetTask(ctx, f.db, f.taskID)
	if err != nil {
		t.Fatal(err)
	}
	attempt, err := f.db.GetAttempt(ctx, f.db, f.taskID, task.AttemptCount)
	if err != nil {
		t.Fatal(err)
	}
	if attempt.ID != start.AttemptID || attempt.LeaseToken == 0 {
		t.Fatalf("attempt not durable: %+v", attempt)
	}

	if err := remote.FinishOfflineAbort(ctx, orchestrator.FinishOfflineAbortRequest{
		WorkerLength: true, RunID: f.runID, Task: task, Attempt: attempt, IntentID: intentID, MaxAttempts: 1, CorrelationID: "corr",
	}); err != nil {
		t.Fatalf("finish abort: %v", err)
	}
	snap, err = remote.LoadSnapshot(ctx, f.runID)
	if err != nil || snap.WorkerLengthStreak[f.taskID] != 1 {
		t.Fatalf("remote length evidence lost: %v %v", snap.WorkerLengthStreak, err)
	}
	task, err = f.db.GetTask(ctx, f.db, f.taskID)
	if err != nil {
		t.Fatal(err)
	}
	if task.Status != "blocked" || task.AttemptCount != 1 {
		t.Fatalf("task after abort: %+v", task)
	}
	attempt, err = f.db.GetAttempt(ctx, f.db, f.taskID, task.AttemptCount)
	if err != nil {
		t.Fatal(err)
	}
	if attempt.Status != "unknown" {
		t.Fatalf("attempt after abort: %+v", attempt)
	}
	lease, err := f.db.GetLease(ctx, f.db, f.taskID)
	if err != nil {
		t.Fatal(err)
	}
	if lease.ReleasedAt == "" {
		t.Fatalf("lease was not released: %+v", lease)
	}
	if n := countEvents(t, f.db, f.runID, orchestrator.EventTaskBlocked); n != 1 {
		t.Fatalf("task.blocked events = %d, want 1", n)
	}
}

func TestRemoteLoopJournalLostBeginResponseDoesNotReplay(t *testing.T) {
	ctx := context.Background()
	f := newLoopFixture(t)
	f.startReadyRun(t)
	request := orchestrator.TaskAttemptRequest{
		RunID: f.runID, TaskID: f.taskID, MaxAttempts: 1, CorrelationID: "corr",
	}

	// The first dispatcher drops the response frame after the host has already
	// committed the attempt. This simulates a lost response, not a lost command.
	clientConn, serverConn := net.Pipe()
	dropper := newDropFirstResponseConn(serverConn)
	h := startLoopHarness(ctx, clientConn, dropper, f.store, f.journal)
	client, err := runtimeauthority.NewGuestClient(clientConn)
	if err != nil {
		t.Fatal(err)
	}
	remote, err := controller.NewRemoteLoopJournal(client, f.guest)
	if err != nil {
		t.Fatal(err)
	}
	callCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	result := make(chan error, 1)
	go func() {
		_, err := remote.BeginTaskAttempt(callCtx, request)
		result <- err
	}()
	select {
	case <-dropper.dropped:
	case <-time.After(2 * time.Second):
		t.Fatal("host did not attempt to write the begin response")
	}
	// The host already committed; close the client so the guest observes a
	// lost response immediately instead of waiting for the timeout.
	_ = client.Close()
	if err := <-result; err == nil {
		t.Fatal("a lost response must not report a successful begin")
	}
	h.wait(t, 2*time.Second)

	assertAttemptState(t, f, 1)

	// A retry against the same durable journal must be refused: the attempt was
	// applied once, so replaying the command must not create a second attempt,
	// lease or task.running event.
	retryClientConn, retryServerConn := net.Pipe()
	retryHarness := startLoopHarness(ctx, retryClientConn, retryServerConn, f.store, f.journal)
	retryClient, err := runtimeauthority.NewGuestClient(retryClientConn)
	if err != nil {
		t.Fatal(err)
	}
	retryRemote, err := controller.NewRemoteLoopJournal(retryClient, f.guest)
	if err != nil {
		t.Fatal(err)
	}
	retryCtx, retryCancel := context.WithTimeout(ctx, 2*time.Second)
	defer retryCancel()
	if _, err := retryRemote.BeginTaskAttempt(retryCtx, request); err == nil {
		t.Fatal("replayed begin was accepted")
	}
	_ = retryClient.Close()
	retryHarness.wait(t, 2*time.Second)

	assertAttemptState(t, f, 1)
}

func TestRemoteLoopJournalLostCompleteResponseDoesNotDuplicate(t *testing.T) {
	ctx := context.Background()
	f := newLoopFixture(t)
	f.startReadyRun(t)
	if err := f.db.UpdateRun(ctx, f.db, f.runID, "running", "pv-1", "engine"); err != nil {
		t.Fatal(err)
	}
	if err := f.db.UpdateTaskStatus(ctx, f.db, f.taskID, string(orchestrator.TaskApproved), 0); err != nil {
		t.Fatal(err)
	}
	local := orchestrator.NewLocalLoopJournal(f.db)
	if err := local.ApplyRunVerifying(ctx, f.runID, orchestrator.ActorOrchestrator, "setup"); err != nil {
		t.Fatal(err)
	}
	gateDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(gateDir, "scripts"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gateDir, "scripts", "check"), []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	f.useServices(controller.HostLoopServices{
		LoopConfig: func(runID string) (orchestrator.LoopConfig, bool) {
			return orchestrator.LoopConfig{
				RunID: runID, WorkDir: gateDir, GateCommand: []string{"./scripts/check"},
				Env: []string{"PATH=/usr/bin:/bin"},
			}, true
		},
	})

	clientConn, serverConn := net.Pipe()
	dropper := newDropFirstResponseConn(serverConn)
	h := startLoopHarness(ctx, clientConn, dropper, f.store, f.journal)
	client, err := runtimeauthority.NewGuestClient(clientConn)
	if err != nil {
		t.Fatal(err)
	}
	remote, err := controller.NewRemoteLoopJournal(client, f.guest)
	if err != nil {
		t.Fatal(err)
	}
	callCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	result := make(chan error, 1)
	go func() {
		result <- remote.CompleteRun(callCtx, orchestrator.LoopConfig{RunID: f.runID}, "orchestrator", "corr")
	}()
	select {
	case <-dropper.dropped:
	case <-time.After(10 * time.Second):
		t.Fatal("host did not attempt to write the completion response")
	}
	_ = client.Close()
	if err := <-result; err == nil {
		t.Fatal("a lost response must not report a successful completion")
	}
	h.wait(t, 2*time.Second)

	run, err := f.db.GetRun(ctx, f.db, f.runID)
	if err != nil {
		t.Fatal(err)
	}
	if run.Status != string(orchestrator.RunCompleted) {
		t.Fatalf("run status after lost response = %s", run.Status)
	}
	if n := countEvents(t, f.db, f.runID, "run.completed"); n != 1 {
		t.Fatalf("run.completed events = %d, want 1", n)
	}

	// A replay against the durable journal must not complete twice.
	retryClientConn, retryServerConn := net.Pipe()
	retryHarness := startLoopHarness(ctx, retryClientConn, retryServerConn, f.store, f.journal)
	retryClient, err := runtimeauthority.NewGuestClient(retryClientConn)
	if err != nil {
		t.Fatal(err)
	}
	retryRemote, err := controller.NewRemoteLoopJournal(retryClient, f.guest)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := retryRemote.LoadSnapshot(ctx, f.runID)
	if err != nil || snap.Run.Status != string(orchestrator.RunCompleted) {
		t.Fatalf("host state after lost final response: %+v %v", snap.Run, err)
	}
	_ = retryRemote.CompleteRun(ctx, orchestrator.LoopConfig{RunID: f.runID}, "orchestrator", "corr")
	_ = retryClient.Close()
	retryHarness.wait(t, 2*time.Second)
	if n := countEvents(t, f.db, f.runID, "run.completed"); n != 1 {
		t.Fatalf("replayed completion created %d events", n)
	}
}

func assertAttemptState(t *testing.T, f *loopFixture, want int) {
	t.Helper()
	ctx := context.Background()
	n, err := f.db.CountAttempts(ctx, f.db, f.taskID)
	if err != nil {
		t.Fatal(err)
	}
	if n != want {
		t.Fatalf("attempts = %d, want %d", n, want)
	}
	var leases int
	if err := f.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM leases WHERE task_id=?`, f.taskID).Scan(&leases); err != nil {
		t.Fatal(err)
	}
	if leases != want {
		t.Fatalf("leases = %d, want %d", leases, want)
	}
	if n := countEvents(t, f.db, f.runID, orchestrator.EventTaskRunning); n != want {
		t.Fatalf("task.running events = %d, want %d", n, want)
	}
}

// newDropFirstResponseConn drops the first server-to-guest frame while
// forwarding all later frames. The dropped channel closes only after the first
// frame is swallowed, so a test can close the client deterministically instead
// of waiting for a wall-clock timeout.
type dropFirstResponseConn struct {
	net.Conn
	mu      sync.Mutex
	drop    bool
	dropped chan struct{}
	once    sync.Once
}

func newDropFirstResponseConn(conn net.Conn) *dropFirstResponseConn {
	return &dropFirstResponseConn{Conn: conn, drop: true, dropped: make(chan struct{})}
}

func (c *dropFirstResponseConn) Write(p []byte) (int, error) {
	c.mu.Lock()
	drop := c.drop
	if drop {
		c.drop = false
	}
	c.mu.Unlock()
	if drop {
		c.once.Do(func() { close(c.dropped) })
		return len(p), nil
	}
	return c.Conn.Write(p)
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

func countEvents(t *testing.T, db *storage.DB, runID, eventType string) int {
	t.Helper()
	var n int
	if err := db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM events WHERE run_id=? AND type=?`, runID, eventType).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestRemoteLoopJournalCommandSurfaceFailsClosed(t *testing.T) {
	ctx := context.Background()
	f := newLoopFixture(t)
	client, _ := startLoopForTest(t, f)
	remote, err := controller.NewRemoteLoopJournal(client, f.guest)
	if err != nil {
		t.Fatal(err)
	}
	_ = remote.CheckRunBudget(ctx, f.runID)
	if err := remote.ExpireApproval(ctx, "missing", "actor", "reason"); err == nil {
		t.Fatal("missing approval expired")
	}
	if _, err := remote.OfflineScope(ctx, f.runID); err == nil {
		t.Fatal("missing offline scope accepted")
	}
	if _, found, err := remote.AttemptClaim(ctx, f.runID, "missing"); err != nil || found {
		t.Fatalf("missing claim: found=%v err=%v", found, err)
	}
	if _, err := remote.IntegratedHead(ctx, f.runID); err == nil {
		t.Fatal("missing integrated head accepted")
	}
	if _, err := remote.ExecutionIntentsForRun(ctx, f.runID); err != nil {
		t.Fatalf("execution intents: %v", err)
	}
	if err := remote.FinishOfflineTask(ctx, orchestrator.FinishOfflineTaskRequest{RunID: f.runID, TaskID: f.taskID, AttemptID: "missing"}); err == nil {
		t.Fatal("missing result accepted")
	}
	_ = remote.BlockRun(ctx, f.runID, "test", "corr")
	_ = remote.ApplyRunVerifying(ctx, f.runID, "actor", "corr")
}

func TestHostLoopCommandHandlerRejectsUnknownMethod(t *testing.T) {
	f := newLoopFixture(t)
	handler := controller.NewHostLoopCommandHandler(f.db)
	_, err := handler.HandleLoopCommand(context.Background(), "loop_not_a_command", nil)
	if !errors.Is(err, controller.ErrUnsupportedLoopCommand) {
		t.Fatalf("unknown method error = %v", err)
	}
	_ = err.Error()
}

func TestRemoteLoopJournalVerifyRunPreservesChecksFailedSentinel(t *testing.T) {
	ctx := context.Background()
	f := newLoopFixture(t)
	f.useServices(controller.HostLoopServices{
		VerifyRun: func(_ context.Context, cfg orchestrator.LoopConfig) error {
			if cfg.RunID != f.runID {
				return fmt.Errorf("unexpected run id %q", cfg.RunID)
			}
			return fmt.Errorf("%w: public check failed", verification.ErrChecksFailed)
		},
	})
	client, _ := startLoopForTest(t, f)
	remote, err := controller.NewRemoteLoopJournal(client, f.guest)
	if err != nil {
		t.Fatal(err)
	}
	err = remote.VerifyRun(ctx, orchestrator.LoopConfig{RunID: f.runID})
	if !errors.Is(err, verification.ErrChecksFailed) {
		t.Fatalf("remote verify run error = %v, want verification.ErrChecksFailed preserved across the guest protocol", err)
	}
}

func TestRemoteLoopJournalSupportsControlCommands(t *testing.T) {
	ctx := context.Background()
	f := newLoopFixture(t)
	var (
		planReq      orchestrator.PlanRequest
		approveRun   string
		approveID    string
		approver     string
		approved     bool
		reviewReq    orchestrator.ReviewRequest
		verifyTask   orchestrator.LoopConfig
		verifyTaskID string
		verifyRun    orchestrator.LoopConfig
		repairRun    orchestrator.LoopConfig
		completeRun  orchestrator.LoopConfig
		completeWho  string
	)
	f.useServices(controller.HostLoopServices{
		Clock: nil,
		Plan: func(_ context.Context, req orchestrator.PlanRequest) (orchestrator.PlanResult, error) {
			planReq = req
			return orchestrator.PlanResult{PlanVersionID: "pv-guest", Version: 9}, nil
		},
		ApprovePlan: func(_ context.Context, _ clock.Clock, runID, approvalID, who string, approve bool, _, _ string) error {
			approveRun, approveID, approver, approved = runID, approvalID, who, approve
			return nil
		},
		Review: func(_ context.Context, req orchestrator.ReviewRequest) (orchestrator.ReviewOutcome, error) {
			reviewReq = req
			return orchestrator.ReviewOutcome{Action: orchestrator.ReviewActionApprove}, nil
		},
		VerifyTask: func(_ context.Context, cfg orchestrator.LoopConfig, taskID, _ string) error {
			verifyTask, verifyTaskID = cfg, taskID
			return nil
		},
		VerifyRun: func(_ context.Context, cfg orchestrator.LoopConfig) error {
			verifyRun = cfg
			return nil
		},
		RepairRun: func(_ context.Context, cfg orchestrator.LoopConfig) (bool, error) {
			repairRun = cfg
			return true, nil
		},
		CompleteRun: func(_ context.Context, cfg orchestrator.LoopConfig, actor, _ string) error {
			completeRun, completeWho = cfg, actor
			return nil
		},
	})
	client, _ := startLoopForTest(t, f)
	remote, err := controller.NewRemoteLoopJournal(client, f.guest)
	if err != nil {
		t.Fatal(err)
	}

	plan := validPlan()
	if got, err := remote.Plan(ctx, orchestrator.PlanRequest{
		RunID: f.runID, PRDMarkdown: "# PRD", DeterministicPlan: &plan, CorrelationID: "corr",
	}); err != nil || got.Version != 9 {
		t.Fatalf("plan: %+v %v", got, err)
	}
	if planReq.RunID != f.runID || planReq.DeterministicPlan == nil || planReq.CorrelationID != "corr" {
		t.Fatalf("host plan request lost guest data: %+v", planReq)
	}
	if planReq.RunDir != "" || planReq.WorkspaceRoot != "" || planReq.Executable != "" || len(planReq.Env) != 0 {
		t.Fatalf("guest supplied host planning fields: %+v", planReq)
	}

	if err := remote.ApprovePlan(ctx, nil, f.runID, "approval-1", "owner", true, "ok", "corr"); err != nil {
		t.Fatal(err)
	}
	if approveRun != f.runID || approveID != "approval-1" || approver != "owner" || !approved {
		t.Fatalf("approval not mapped: %s %s %s %v", approveRun, approveID, approver, approved)
	}

	if got, err := remote.Review(ctx, nil, orchestrator.ReviewRequest{RunID: f.runID, TaskID: f.taskID, AttemptID: "attempt-1", CorrelationID: "corr"}); err != nil || got.Action != orchestrator.ReviewActionApprove {
		t.Fatalf("review: %+v %v", got, err)
	}
	if reviewReq.RunID != f.runID || reviewReq.TaskID != f.taskID || reviewReq.AttemptID != "attempt-1" {
		t.Fatalf("review request not mapped: %+v", reviewReq)
	}
	if reviewReq.Executable != "" || reviewReq.WorkDir != "" || len(reviewReq.Env) != 0 {
		t.Fatalf("guest supplied host review fields: %+v", reviewReq)
	}

	if err := remote.VerifyTask(ctx, orchestrator.LoopConfig{RunID: f.runID, WorkDir: "/host/should/not/cross"}, f.taskID, "attempt-1"); err != nil {
		t.Fatal(err)
	}
	if verifyTask.RunID != f.runID || verifyTaskID != f.taskID || verifyTask.WorkDir != "" {
		t.Fatalf("verify task not mapped: %+v %s", verifyTask, verifyTaskID)
	}
	if err := remote.VerifyRun(ctx, orchestrator.LoopConfig{RunID: f.runID, GateCommand: []string{"guest"}}); err != nil {
		t.Fatal(err)
	}
	if verifyRun.RunID != f.runID || len(verifyRun.GateCommand) != 0 {
		t.Fatalf("verify run not mapped: %+v", verifyRun)
	}
	if repaired, err := remote.RepairRun(ctx, orchestrator.LoopConfig{RunID: f.runID, WorkDir: "/host/should/not/cross"}); err != nil || !repaired {
		t.Fatalf("repair run: %v %v", repaired, err)
	}
	if repairRun.RunID != f.runID || repairRun.WorkDir != "" {
		t.Fatalf("repair run not mapped: %+v", repairRun)
	}
	if err := remote.CompleteRun(ctx, orchestrator.LoopConfig{RunID: f.runID, GateCommand: []string{"guest"}}, "actor", "corr"); err != nil {
		t.Fatal(err)
	}
	if completeRun.RunID != f.runID || completeWho != "actor" || len(completeRun.GateCommand) != 0 {
		t.Fatalf("complete run not mapped: %+v %s", completeRun, completeWho)
	}
}

func validPlan() contracts.Plan {
	return contracts.Plan{
		SchemaVersion: 1,
		Requirements:  []contracts.Requirement{{ID: "R1", Text: "requirement", AcceptanceCriteria: "ok"}},
		Tasks: []contracts.PlanTask{{
			ID: "task-1", Title: "task", Description: "do it",
			RequirementIDs: []string{"R1"}, ExpectedFiles: []string{"main.go"},
			Verification: []string{"go test ./..."}, AcceptanceCriteria: []string{"works"},
		}},
	}
}
