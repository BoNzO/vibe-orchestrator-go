package orchestrator_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func buildFakeCLI(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "fakecli")
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "build", "-o", bin, "./internal/opencode/testdata/fakecli")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build fakecli: %v\n%s", err, out)
	}
	return bin
}

// requireSh skips tests that execute the #!/bin/sh quality-gate stub:
// Windows cannot run the extensionless script, even with git-bash on
// PATH. Same rule as requireShGate in the CLI tests.
func requireSh(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("sh quality-gate stub not available on Windows")
	}
}

func initTaskRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "HOME="+dir)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init")
	run("config", "user.email", "test@example.com")
	run("config", "user.name", "test")
	if err := os.WriteFile(filepath.Join(dir, "base.txt"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "scripts"), 0o755); err != nil {
		t.Fatal(err)
	}
	check := "#!/bin/sh\ncase \"${VIBE_TEST_GATE_MODE:-}\" in\n fail) exit 1;;\n touch) touch postgate.txt;;\n rewrite) printf 'rewritten\\n' > y.txt;;\nesac\nexit 0\n"
	if err := os.WriteFile(filepath.Join(dir, "scripts", "check"), []byte(check), 0o755); err != nil {
		t.Fatal(err)
	}
	run("add", "-A")
	run("commit", "-qm", "baseline")
	return dir
}

func devTask() contracts.PlanTask {
	return contracts.PlanTask{
		ID: "t1", Title: "Write Y", Description: "write the file",
		RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"file exists"},
		ExpectedFiles: []string{"y.txt"}, Verification: []string{"go version"},
	}
}

func setupDevRun(t *testing.T, db *storage.DB, task contracts.PlanTask, status string) {
	t.Helper()
	ctx := context.Background()
	err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateRun(ctx, conn, "run-1", "running", "h", "p"); err != nil {
			return err
		}
		plan := contracts.Plan{
			SchemaVersion: contracts.SchemaVersion,
			Requirements: []contracts.Requirement{
				{ID: "FR-01", Text: "Setup", AcceptanceCriteria: "init green"},
			},
			Tasks: []contracts.PlanTask{task},
		}
		if err := db.CreatePlanVersion(ctx, conn, "pv-1", "run-1", 1, plan); err != nil {
			return err
		}
		return db.CreateTasks(ctx, conn, "run-1", "pv-1", status, []contracts.PlanTask{task})
	})
	if err != nil {
		t.Fatal(err)
	}
}

func devReq(runDir, workDir, bin string) orchestrator.TaskAttemptRequest {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		panic(err)
	}
	return orchestrator.TaskAttemptRequest{
		RunID:          "run-1",
		TaskID:         "t1",
		RunDir:         runDir,
		WorkspaceRoot:  root,
		WorkDir:        workDir,
		Agent:          "developer",
		Model:          "test/model",
		Executable:     bin,
		CLIVersion:     "9.9.9",
		SchemaRef:      "internal/contracts/schema/developer.schema.json",
		Timeout:        time.Minute,
		GateTimeout:    time.Minute,
		MaxOutputBytes: 1 << 20,
		Env: []string{
			"PATH=/usr/bin:/bin",
			"FAKECLI_MODE=write",
			"FAKECLI_TASK=t1",
		},
		GateCommand:   []string{"./scripts/check"},
		MaxAttempts:   3,
		CorrelationID: "corr-1",
	}
}

func TestExecuteTaskAttemptHappy(t *testing.T) {
	t.Parallel()
	requireSh(t)
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	setupDevRun(t, db, devTask(), "ready")
	runner := opencode.FuncRunner(opencode.Run)

	res, err := orchestrator.ExecuteTaskAttempt(ctx, db, runner, devReq(t.TempDir(), workDir, buildFakeCLI(t)))
	if err != nil {
		t.Fatal(err)
	}
	if res.TaskStatus != "verifying" || !res.GatePassed {
		t.Fatalf("result: %+v", res)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != "verifying" || task.AttemptCount != 1 {
		t.Fatalf("task: %+v %v", task, err)
	}
	// The fake wrote exactly the claimed file.
	if _, err := os.Stat(filepath.Join(workDir, "y.txt")); err != nil {
		t.Fatalf("y.txt missing: %v", err)
	}
	// Lease released: the next attempt could claim it.
	if err := db.AcquireLease(ctx, db, "t1", "att-next", "engine", 2, time.Hour); err != nil {
		t.Fatalf("lease not released: %v", err)
	}
	// Attempt audit persisted.
	att, err := db.GetAttempt(ctx, db, "t1", 1)
	if err != nil {
		t.Fatal(err)
	}
	if att.PromptHash == "" || att.SessionID == "" || att.CLIVersion != "9.9.9" {
		t.Fatalf("audit missing: %+v", att)
	}
	if att.PID <= 0 || att.InputTokens != 10 || att.OutputTokens != 5 || att.Cost != 0.002 {
		t.Fatalf("usage missing: %+v", att)
	}
}

func TestExecuteTaskAttemptAuditsIgnoredFiles(t *testing.T) {
	t.Parallel()
	requireSh(t)
	for _, tc := range []struct {
		name       string
		path       string
		claim      string
		wantStatus orchestrator.TaskStatus
	}{
		{name: "service prompt is baseline", path: "y.txt", claim: `"y.txt"`, wantStatus: orchestrator.TaskVerifying},
		{name: "ignored user file", path: ".env", wantStatus: orchestrator.TaskRework},
		{name: "ignored service state", path: ".vibe/state.db", wantStatus: orchestrator.TaskRework},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := plannerDB(t)
			workDir := initTaskRepo(t)
			if err := os.WriteFile(filepath.Join(workDir, ".gitignore"), []byte(".env\n.vibe/\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			runDir := filepath.Join(workDir, ".vibe", "runs", "run-1")
			if err := os.MkdirAll(runDir, 0o700); err != nil {
				t.Fatal(err)
			}
			setupDevRun(t, db, devTask(), "ready")
			runner := opencode.FuncRunner(func(context.Context, opencode.RunConfig) (opencode.Outcome, error) {
				path := filepath.Join(workDir, filepath.FromSlash(tc.path))
				if err := os.WriteFile(path, []byte("agent write\n"), 0o600); err != nil {
					return opencode.Outcome{}, err
				}
				return okOutcome(`{"schema_version":1,"task_id":"t1","summary":"done","changed_files":[` + tc.claim + `],"tests_claimed":[],"open_issues":[],"session_id":"s"}`), nil
			})
			req := devReq(runDir, workDir, "fake")
			res, err := orchestrator.ExecuteTaskAttempt(context.Background(), db, runner, req)
			if err != nil {
				t.Fatal(err)
			}
			if res.TaskStatus != tc.wantStatus {
				events, _ := db.ListEvents(context.Background(), db, "run-1", 100)
				t.Fatalf("unexpected status after agent wrote %s: %+v; events: %+v", tc.path, res, events)
			}
		})
	}
}

func TestExecuteTaskAttemptRequiresReady(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	setupDevRun(t, db, devTask(), "pending")
	_, err := orchestrator.ExecuteTaskAttempt(ctx, db, &stubRunner{outcome: okOutcome(`{}`)},
		devReq(t.TempDir(), workDir, "fake"))
	if err == nil {
		t.Fatal("expected rejection of non-ready task")
	}
}

func TestExecuteTaskAttemptRejectsBypassedMandatoryGate(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	workDir := initTaskRepo(t)
	setupDevRun(t, db, devTask(), "ready")
	req := devReq(t.TempDir(), workDir, "fake")
	req.GateCommand = []string{"go", "version"}
	if _, err := orchestrator.ExecuteTaskAttempt(context.Background(), db, &stubRunner{outcome: okOutcome(`{}`)}, req); err == nil {
		t.Fatal("expected mandatory gate rejection")
	}
	if n, err := db.CountRunAttempts(context.Background(), db, "run-1"); err != nil || n != 0 {
		t.Fatalf("rejected gate started an attempt: %d %v", n, err)
	}
}

func TestExecuteTaskAttemptHonorsPersistedRunBudget(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	setupDevRun(t, db, devTask(), "rework")
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateBudget(ctx, conn, storage.Budget{RunID: "run-1", MaxAttempts: 1}); err != nil {
			return err
		}
		if err := db.CreateAttempt(ctx, conn, storage.Attempt{ID: "att-1", RunID: "run-1", TaskID: "t1", N: 1, Status: "failed"}); err != nil {
			return err
		}
		return db.UpdateTaskStatus(ctx, conn, "t1", "rework", 1)
	}); err != nil {
		t.Fatal(err)
	}
	req := devReq(t.TempDir(), workDir, "fake")
	req.MaxAttempts = 3
	if _, err := orchestrator.ExecuteTaskAttempt(ctx, db, &stubRunner{outcome: okOutcome(`{}`)}, req); err == nil || !strings.Contains(err.Error(), "attempt budget exhausted") {
		t.Fatalf("expected persisted run cap, got %v", err)
	}
	if n, err := db.CountRunAttempts(ctx, db, "run-1"); err != nil || n != 1 {
		t.Fatalf("budget rejection started another attempt: %d %v", n, err)
	}
}

func TestExecuteTaskAttemptReworkPaths(t *testing.T) {
	t.Parallel()
	requireSh(t)
	cases := map[string]struct {
		env      []string
		text     string
		verify   []string
		gate     []string
		expected []string
	}{
		"missing claimed file": {
			text: `{"schema_version":1,"task_id":"t1","summary":"x","changed_files":["y.txt"],"tests_claimed":[],"open_issues":[],"session_id":"s"}`,
		},
		"unlisted but claimed": {
			text:     `{"schema_version":1,"task_id":"t1","summary":"x","changed_files":["y.txt"],"tests_claimed":[],"open_issues":[],"session_id":"s"}`,
			env:      []string{"FAKECLI_MODE=write", "FAKECLI_TASK=t1"},
			expected: []string{"z.txt"},
		},
		"invalid json": {
			text: `{oops`,
		},
		"wrong task": {
			text: `{"schema_version":1,"task_id":"t2","summary":"x","changed_files":[],"tests_claimed":[],"open_issues":[],"session_id":"s"}`,
		},
		"forbidden verification": {
			text:   `{"schema_version":1,"task_id":"t1","summary":"x","changed_files":["y.txt"],"tests_claimed":[],"open_issues":[],"session_id":"s"}`,
			env:    []string{"FAKECLI_MODE=write", "FAKECLI_TASK=t1"},
			verify: []string{"curl https://example.com"},
		},
		"failing gate": {
			text: `{"schema_version":1,"task_id":"t1","summary":"x","changed_files":["y.txt"],"tests_claimed":[],"open_issues":[],"session_id":"s"}`,
			env:  []string{"FAKECLI_MODE=write", "FAKECLI_TASK=t1"},
			gate: []string{"./scripts/check"},
		},
	}
	for name, c := range cases {
		db := plannerDB(t)
		ctx := context.Background()
		workDir := initTaskRepo(t)
		task := devTask()
		if c.verify != nil {
			task.Verification = c.verify
		}
		if c.expected != nil {
			task.ExpectedFiles = c.expected
		}
		setupDevRun(t, db, task, "ready")
		env := []string{"PATH=/usr/bin:/bin"}
		if c.env != nil {
			env = append(env, c.env...)
		} else if c.text != "" {
			env = append(env, "FAKECLI_MODE=ok", "FAKECLI_TEXT="+c.text)
		}
		req := devReq(t.TempDir(), workDir, buildFakeCLI(t))
		req.Env = env
		if c.gate != nil {
			req.GateCommand = c.gate
			req.Env = append(req.Env, "VIBE_TEST_GATE_MODE=fail")
		}
		res, err := orchestrator.ExecuteTaskAttempt(ctx, db, opencode.FuncRunner(opencode.Run), req)
		if err != nil {
			t.Fatalf("%s: unexpected infra error: %v", name, err)
		}
		if res.TaskStatus != "rework" || res.GatePassed {
			t.Fatalf("%s: expected rework without gates, got %+v", name, res)
		}
		taskAfter, err := db.GetTask(ctx, db, "t1")
		if err != nil || taskAfter.Status != "rework" || taskAfter.AttemptCount != 1 {
			t.Fatalf("%s: task: %+v %v", name, taskAfter, err)
		}
		// The failed attempt freed the lease for the retry.
		if err := db.AcquireLease(ctx, db, "t1", "att-retry", "engine", 2, time.Hour); err != nil {
			t.Fatalf("%s: lease not released: %v", name, err)
		}
	}
}

func TestExecuteTaskAttemptBudgetExhausted(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	setupDevRun(t, db, devTask(), "ready")
	req := devReq(t.TempDir(), workDir, buildFakeCLI(t))
	req.MaxAttempts = 1
	req.Env = []string{"PATH=/usr/bin:/bin", "FAKECLI_MODE=ok",
		`FAKECLI_TEXT={"schema_version":1,"task_id":"t1","summary":"x","changed_files":["y.txt"],"tests_claimed":[],"open_issues":[],"session_id":"s"}`}
	res, err := orchestrator.ExecuteTaskAttempt(ctx, db, opencode.FuncRunner(opencode.Run), req)
	if err != nil {
		t.Fatal(err)
	}
	if res.TaskStatus != "blocked" {
		t.Fatalf("expected blocked, got %+v", res)
	}
}

func TestExecuteTaskAttemptRunnerError(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	setupDevRun(t, db, devTask(), "ready")
	stub := &cancelStub{cancel: func() {}, err: context.DeadlineExceeded}
	_, err := orchestrator.ExecuteTaskAttempt(ctx, db, stub, devReq(t.TempDir(), workDir, "fake"))
	if err != nil {
		t.Fatal(err)
	}
	task, rerr := db.GetTask(ctx, db, "t1")
	if rerr != nil || task.Status != "rework" {
		t.Fatalf("task: %+v %v", task, rerr)
	}
}

func TestBuildTaskPrompt(t *testing.T) {
	t.Parallel()
	p := orchestrator.BuildTaskPrompt(devTask(), "/abs/schema.json")
	for _, want := range []string{"t1", "Write Y", "UNTRUSTED DATA", "y.txt", "go version", "/abs/schema.json"} {
		if !strings.Contains(p, want) {
			t.Fatalf("prompt missing %q:\n%s", want, p)
		}
	}
}

func TestExecuteTaskAttemptHonorsRetryBudget(t *testing.T) {
	t.Parallel()
	requireSh(t)
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	setupDevRun(t, db, devTask(), "ready")
	attempt := 0
	runner := opencode.FuncRunner(func(context.Context, opencode.RunConfig) (opencode.Outcome, error) {
		attempt++
		if err := os.WriteFile(filepath.Join(workDir, "y.txt"), []byte(strings.Repeat("x", attempt)), 0o644); err != nil {
			return opencode.Outcome{}, err
		}
		return okOutcome(`{"schema_version":1,"task_id":"t1","summary":"changed","changed_files":["y.txt"],"tests_claimed":[],"open_issues":[],"session_id":"s"}`), nil
	})
	failReq := func() orchestrator.TaskAttemptRequest {
		r := devReq(t.TempDir(), workDir, "stub")
		r.Env = append(r.Env, "VIBE_TEST_GATE_MODE=fail")
		return r
	}
	res, err := orchestrator.ExecuteTaskAttempt(ctx, db, runner, failReq())
	if err != nil {
		t.Fatal(err)
	}
	if res.TaskStatus != "rework" {
		t.Fatalf("first failure should rework, got %+v", res)
	}
	res2, err := orchestrator.ExecuteTaskAttempt(ctx, db, runner, failReq())
	if err != nil {
		t.Fatal(err)
	}
	if res2.TaskStatus != "rework" {
		t.Fatalf("a changed implementation must retain its remaining retry, got %+v", res2)
	}
	res3, err := orchestrator.ExecuteTaskAttempt(ctx, db, runner, failReq())
	if err != nil {
		t.Fatal(err)
	}
	if res3.TaskStatus != "blocked" {
		t.Fatalf("third failure must exhaust the budget, got %+v", res3)
	}
}

func TestExecuteTaskAttemptIgnoresEarlierTaskChanges(t *testing.T) {
	t.Parallel()
	requireSh(t)
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	// An approved task's uncommitted file is already in the worktree.
	if err := os.WriteFile(filepath.Join(workDir, "y.txt"), []byte("approved\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	task := devTask()
	task.ID = "t2"
	task.ExpectedFiles = []string{"z.txt"}
	setupDevRun(t, db, task, "ready")
	runner := opencode.FuncRunner(func(context.Context, opencode.RunConfig) (opencode.Outcome, error) {
		if err := os.WriteFile(filepath.Join(workDir, "z.txt"), []byte("new\n"), 0o644); err != nil {
			return opencode.Outcome{}, err
		}
		return okOutcome(`{"schema_version":1,"task_id":"t2","summary":"changed","changed_files":["z.txt"],"tests_claimed":[],"open_issues":[],"session_id":"s"}`), nil
	})
	req := devReq(t.TempDir(), workDir, "stub")
	req.TaskID = "t2"
	res, err := orchestrator.ExecuteTaskAttempt(ctx, db, runner, req)
	if err != nil || res.TaskStatus != orchestrator.TaskVerifying {
		t.Fatalf("second task rejected because of prior work: %+v %v", res, err)
	}
}

func TestExecuteTaskAttemptRunGuards(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	t.Run("run must be running", func(t *testing.T) {
		t.Parallel()
		db := plannerDB(t)
		workDir := initTaskRepo(t)
		setupDevRun(t, db, devTask(), "ready")
		if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			return db.UpdateRun(ctx, conn, "run-1", "created", "", "")
		}); err != nil {
			t.Fatal(err)
		}
		_, err := orchestrator.ExecuteTaskAttempt(ctx, db, &stubRunner{outcome: okOutcome(`{}`)},
			devReq(t.TempDir(), workDir, "fake"))
		if err == nil || !strings.Contains(err.Error(), "running") {
			t.Fatalf("expected running-run requirement, got %v", err)
		}
	})
	t.Run("task must belong to run", func(t *testing.T) {
		t.Parallel()
		db := plannerDB(t)
		workDir := initTaskRepo(t)
		setupDevRun(t, db, devTask(), "ready")
		if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			return db.CreateRun(ctx, conn, "run-2", "running", "h", "p")
		}); err != nil {
			t.Fatal(err)
		}
		req := devReq(t.TempDir(), workDir, "fake")
		req.RunID = "run-2"
		_, err := orchestrator.ExecuteTaskAttempt(ctx, db, &stubRunner{outcome: okOutcome(`{}`)}, req)
		if err == nil || !strings.Contains(err.Error(), "does not belong") {
			t.Fatalf("expected cross-run rejection, got %v", err)
		}
	})
}

func TestExecuteTaskAttemptPostGateRevalidation(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("touch"); err != nil {
		t.Skip("touch not available")
	}
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	setupDevRun(t, db, devTask(), "ready")
	runner := opencode.FuncRunner(opencode.Run)
	req := devReq(t.TempDir(), workDir, buildFakeCLI(t))
	req.Env = append(req.Env, "VIBE_TEST_GATE_MODE=touch")
	res, err := orchestrator.ExecuteTaskAttempt(ctx, db, runner, req)
	if err != nil {
		t.Fatal(err)
	}
	if res.TaskStatus != "rework" {
		t.Fatalf("gate-modified worktree must rework, got %+v", res)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != "rework" {
		t.Fatalf("task: %+v %v", task, err)
	}
}

func TestExecuteTaskAttemptRejectsGateRewriteOfExpectedFile(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh not available")
	}
	db := plannerDB(t)
	workDir := initTaskRepo(t)
	setupDevRun(t, db, devTask(), "ready")
	req := devReq(t.TempDir(), workDir, buildFakeCLI(t))
	req.Env = append(req.Env, "VIBE_TEST_GATE_MODE=rewrite")
	res, err := orchestrator.ExecuteTaskAttempt(context.Background(), db, opencode.FuncRunner(opencode.Run), req)
	if err != nil || res.TaskStatus != orchestrator.TaskRework {
		t.Fatalf("gate rewrite of claimed path must fail: %+v %v", res, err)
	}
}

func TestExecuteTaskAttemptToleratesConcurrentStateAccess(t *testing.T) {
	t.Parallel()
	requireSh(t)
	workDir := initTaskRepo(t)
	if err := os.WriteFile(filepath.Join(workDir, ".gitignore"), []byte(".vibe/\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// The database lives inside the worktree, as in production. A second
	// handle mimics dashboard polling and operator writes racing the
	// attempt: WAL/SHM churn must not read as agent tampering.
	dbPath := filepath.Join(workDir, ".vibe", "state.db")
	db, err := storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	setupDevRun(t, db, devTask(), "ready")
	runDir := filepath.Join(workDir, ".vibe", "runs", "run-1")
	if err := os.MkdirAll(runDir, 0o700); err != nil {
		t.Fatal(err)
	}
	runner := opencode.FuncRunner(func(ctx context.Context, cfg opencode.RunConfig) (opencode.Outcome, error) {
		other, err := storage.Open(dbPath, nil)
		if err != nil {
			return opencode.Outcome{}, err
		}
		defer func() { _ = other.Close() }()
		for i := 0; i < 5; i++ {
			if _, err := other.ListEvents(ctx, other, "run-1", 100); err != nil {
				return opencode.Outcome{}, err
			}
			if err := other.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
				return other.AppendEvent(ctx, conn, "run-1", "", "dashboard.poll", "test", `{}`, "corr")
			}); err != nil {
				return opencode.Outcome{}, err
			}
		}
		if err := os.WriteFile(filepath.Join(workDir, "y.txt"), []byte("hello\n"), 0o644); err != nil {
			return opencode.Outcome{}, err
		}
		return okOutcome(`{"schema_version":1,"task_id":"t1","summary":"wrote y","changed_files":["y.txt"],"tests_claimed":[],"open_issues":[],"session_id":"s"}`), nil
	})
	req := devReq(runDir, workDir, "fake")
	res, err := orchestrator.ExecuteTaskAttempt(context.Background(), db, runner, req)
	if err != nil {
		t.Fatal(err)
	}
	if res.TaskStatus != orchestrator.TaskVerifying || !res.GatePassed {
		events, _ := db.ListEvents(context.Background(), db, "run-1", 100)
		t.Fatalf("concurrent state access must not fail the attempt: %+v; events: %+v", res, events)
	}
}

func TestForcedAttemptStartsPastBudgetAndConsumesGrant(t *testing.T) {
	t.Parallel()
	requireSh(t)
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	setupDevRun(t, db, devTask(), "ready")
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		for i := 1; i <= 3; i++ {
			if err := db.CreateAttempt(ctx, conn, storage.Attempt{
				ID: "att-f" + fmt.Sprint(i), RunID: "run-1", TaskID: "t1", N: i,
				Status: "failed", LeaseToken: int64(i),
			}); err != nil {
				return err
			}
		}
		return db.SetTaskForced(ctx, conn, "t1", true)
	}); err != nil {
		t.Fatal(err)
	}
	req := devReq(t.TempDir(), workDir, buildFakeCLI(t))
	res, err := orchestrator.ExecuteTaskAttempt(ctx, db, opencode.FuncRunner(opencode.Run), req)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := db.CountAttempts(ctx, db, "t1"); err != nil || n != 4 {
		t.Fatalf("forced attempt must start past the budget: %d %v", n, err)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.ForceNextAttempt {
		t.Fatalf("forced grant must be consumed by the attempt: %+v %v", task, err)
	}
	if res.TaskStatus == orchestrator.TaskBlocked {
		t.Fatalf("forced attempt must execute instead of blocking: %+v", res)
	}
}

func TestAttemptWithoutGrantBlocksPastBudget(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	setupDevRun(t, db, devTask(), "ready")
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		for i := 1; i <= 3; i++ {
			if err := db.CreateAttempt(ctx, conn, storage.Attempt{
				ID: "att-f" + fmt.Sprint(i), RunID: "run-1", TaskID: "t1", N: i,
				Status: "failed", LeaseToken: int64(i),
			}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	req := devReq(t.TempDir(), workDir, "fake")
	res, err := orchestrator.ExecuteTaskAttempt(ctx, db, &stubRunner{outcome: okOutcome(`{}`)}, req)
	if err != nil {
		t.Fatal(err)
	}
	if res.TaskStatus != orchestrator.TaskBlocked {
		t.Fatalf("attempt past budget without a grant must block: %+v", res)
	}
	if n, err := db.CountAttempts(ctx, db, "t1"); err != nil || n != 3 {
		t.Fatalf("blocked start must not create an attempt: %d %v", n, err)
	}
}

// A skip requested after the scheduler's pending-skip check but before
// the attempt starts must still stop the attempt: the engine schedules
// in one process while the human decides in another, so the loop's
// check-then-act is a race. The human decision wins; no work runs.
func TestExecuteTaskAttemptRefusesPendingSkip(t *testing.T) {
	t.Parallel()
	requireSh(t)
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	setupDevRun(t, db, devTask(), "ready")
	if _, err := orchestrator.RequestSkipApproval(ctx, db, "run-1", "t1", "low", "dropped", 0, "owner", "corr"); err != nil {
		t.Fatal(err)
	}
	_, err := orchestrator.ExecuteTaskAttempt(ctx, db, opencode.FuncRunner(opencode.Run), devReq(t.TempDir(), workDir, buildFakeCLI(t)))
	if !errors.Is(err, orchestrator.ErrSkipPending) {
		t.Fatalf("expected ErrSkipPending, got %v", err)
	}
	if n, err := db.CountAttempts(ctx, db, "t1"); err != nil || n != 0 {
		t.Fatalf("no attempt must start under a pending skip: %d %v", n, err)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != "ready" {
		t.Fatalf("task must stay ready: %+v %v", task, err)
	}
}
