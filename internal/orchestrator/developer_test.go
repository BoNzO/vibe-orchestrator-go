package orchestrator_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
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
		GateCommand:   []string{"go", "version"},
		MaxAttempts:   3,
		CorrelationID: "corr-1",
	}
}

func TestExecuteTaskAttemptHappy(t *testing.T) {
	t.Parallel()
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

func TestExecuteTaskAttemptReworkPaths(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		env     []string
		text    string
		preFile string
		verify  []string
		gate    []string
	}{
		"missing claimed file": {
			text: `{"schema_version":1,"task_id":"t1","summary":"x","changed_files":["y.txt"],"tests_claimed":[],"open_issues":[],"session_id":"s"}`,
		},
		"undeclared change": {
			text:    `{"schema_version":1,"task_id":"t1","summary":"x","changed_files":[],"tests_claimed":[],"open_issues":[],"session_id":"s"}`,
			preFile: "evil.txt",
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
			gate: []string{"go", "list", "./does-not-exist-xyz"},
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
		setupDevRun(t, db, task, "ready")
		if c.preFile != "" {
			if err := os.WriteFile(filepath.Join(workDir, c.preFile), []byte("x\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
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
