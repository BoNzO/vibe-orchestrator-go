package cli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/cli"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

const cliLiveImageID = "sha256:4e274d34fd8019cce58bf0812eec34500f0a1bfa1dd175a56275614eb250e415"

func TestLiveCLIOfflineTwoAttempts(t *testing.T) { testLiveCLIOffline(t, false) }

func TestLiveCLIOfflineScheduler(t *testing.T) { testLiveCLIOffline(t, true) }

func testLiveCLIOffline(t *testing.T, scheduled bool) {
	if os.Getenv("VIBE_PODMAN_LIVE_CONNECTION") == "" || os.Getenv("VIBE_PODMAN_OFFLINE_IMAGE_ID") == "" {
		t.Skip("explicit dedicated rootless Podman fixture required")
	}
	if os.Getenv("VIBE_PODMAN_LIVE_CONNECTION") != "podman-machine-default" || os.Getenv("VIBE_PODMAN_OFFLINE_IMAGE_ID") != cliLiveImageID {
		t.Fatal("live test configuration differs from owner authorization")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	connection := "podman-machine-default"
	command := func(args ...string) string {
		t.Helper()
		cmd := exec.CommandContext(ctx, "podman", append([]string{"--connection", connection}, args...)...)
		b, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("podman %s: %v: %s", args[0], err, b)
		}
		return strings.TrimSpace(string(b))
	}
	image := command("image", "inspect", "--format", "{{.Id}}", "localhost/vibe-m164b-fixture:1")
	if !strings.HasPrefix(image, "sha256:") {
		image = "sha256:" + image
	}
	if command("info", "--format", "{{.Host.Security.Rootless}}") != "true" || command("ps", "--all", "--quiet", "--no-trunc", "--sync") != "" || image != cliLiveImageID {
		t.Fatal("live Podman preconditions not satisfied")
	}
	bin, err := exec.LookPath("podman")
	if err != nil {
		t.Fatal(err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	temp, err := os.MkdirTemp(home, "vibe-m1-cli-")
	if err != nil {
		t.Fatal(err)
	}
	root, err := filepath.EvalSymlinks(temp)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("live fixture: %s", root)
	defer func() {
		if !t.Failed() {
			if err := os.RemoveAll(root); err != nil {
				t.Error(err)
			}
		}
	}()
	source, control, stages, records, proofs := filepath.Join(root, "source"), filepath.Join(root, "control"), filepath.Join(root, "stages"), filepath.Join(root, "records"), filepath.Join(root, "proofs")
	for _, path := range []string{source, control, stages, filepath.Join(stages, ".outputs"), records, proofs} {
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) string {
		t.Helper()
		b, err := exec.CommandContext(ctx, "git", append([]string{"-C", source}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, b)
		}
		return strings.TrimSpace(string(b))
	}
	git("init", "-q")
	if err := os.WriteFile(filepath.Join(source, "app.txt"), []byte("baseline\n"), 0600); err != nil {
		t.Fatal(err)
	}
	git("add", "app.txt")
	git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "baseline")
	base := git("rev-parse", "HEAD")
	dbPath := filepath.Join(root, "state.db")
	var db *storage.DB
	if !scheduled {
		db, err = storage.Open(dbPath, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := db.Migrate(ctx); err != nil {
			t.Fatal(err)
		}
	}
	defer func() {
		if db != nil {
			_ = db.Close()
		}
	}()
	if !scheduled {
		err = db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			if err := db.CreateRun(ctx, conn, "run", "running", "hash", "prd.md"); err != nil {
				return err
			}
			task := contracts.PlanTask{ID: "task", Title: "Fixture", Description: "offline fixture", RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"fixture succeeds"}, ExpectedFiles: []string{"app.txt"}}
			plan := contracts.Plan{SchemaVersion: contracts.SchemaVersion, Requirements: []contracts.Requirement{{ID: "FR-01", Text: "Fixture", AcceptanceCriteria: "fixture succeeds"}}, Tasks: []contracts.PlanTask{task}}
			if err := db.CreatePlanVersion(ctx, conn, "pv", "run", 1, plan); err != nil {
				return err
			}
			if err := db.CreateTasks(ctx, conn, "run", "pv", "running", []contracts.PlanTask{task}); err != nil {
				return err
			}
			for n, id := range []string{"attempt-first", "attempt-second"} {
				if err := db.CreateAttempt(ctx, conn, storage.Attempt{ID: id, RunID: "run", TaskID: "task", N: n + 1, Status: "running", LeaseToken: int64(n + 1)}); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	intentIDs := []string{}
	for n, id := range []string{"first", "second"} {
		var out, errOut bytes.Buffer
		args := []string{"offline", "execute", "--db", dbPath, "--control", control, "--stages", stages, "--records", records, "--proofs", proofs, "--connection", connection, "--podman", bin, "--image-id", cliLiveImageID, "--run", "run", "--intent", id, "--attempt", []string{"attempt-first", "attempt-second"}[n], "--workspace", source, "--baseline", base, "--agent", "build", "--model", "offline/fixture", "--message", "synthetic", "--change", "app.txt"}

		if scheduled {
			runDir := filepath.Join(root, "run-"+id)
			if err := os.Mkdir(runDir, 0700); err != nil {
				t.Fatal(err)
			}
			prdPath, planPath := filepath.Join(runDir, "input-prd.md"), filepath.Join(runDir, "input-plan.json")
			if err := os.WriteFile(prdPath, []byte("| FR-01 | Offline fixture | candidate preserved |\n"), 0600); err != nil {
				t.Fatal(err)
			}
			plan := contracts.Plan{SchemaVersion: contracts.SchemaVersion, Requirements: []contracts.Requirement{{ID: "FR-01", Text: "Offline fixture", AcceptanceCriteria: "candidate preserved"}}, Tasks: []contracts.PlanTask{{ID: "task", Title: "Fixture", Description: "Offline fixture", RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"candidate preserved"}, ExpectedFiles: []string{"app.txt"}, Verification: []string{"go version"}, DependsOn: []string{}}}, Risks: []string{}, OpenQuestions: []string{}}
			raw, err := json.Marshal(plan)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(planPath, raw, 0600); err != nil {
				t.Fatal(err)
			}
			args = []string{"offline", "run-plan", "--db", dbPath, "--control", control, "--stages", stages, "--records", records, "--proofs", proofs, "--connection", connection, "--podman", bin, "--image-id", cliLiveImageID, "--run", id, "--run-dir", runDir, "--plan", planPath, "--prd", prdPath, "--approve-plan", "--workspace", source, "--baseline", base, "--agent", "build", "--model", "offline/fixture", "--message", "synthetic"}
		}
		code := cli.RunOfflineFixture(root, args, &out, &errOut)
		if !scheduled {
			if code != cli.ExitError || !strings.Contains(errOut.String(), "direct attempt execution retired") {
				t.Fatalf("manual attempt bypass: %d %s", code, errOut.String())
			}
			if _, err := db.GetExecutionIntent(ctx, id); err != storage.ErrNotFound {
				t.Fatal("retired entry created an intent")
			}
			if command("ps", "--all", "--quiet", "--no-trunc", "--sync") != "" {
				t.Fatal("retired entry reached runtime")
			}
			continue
		}
		if code != cli.ExitOK {
			t.Fatalf("offline CLI %s: code=%d stderr=%s", id, code, errOut.String())
		}
		if db == nil {
			db, err = storage.Open(dbPath, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := db.Migrate(ctx); err != nil {
				t.Fatal(err)
			}
		}
		var result storage.ExecutionResult
		if scheduled {
			var intentID string
			if err := db.QueryRowContext(ctx, `SELECT id FROM execution_intents WHERE run_id=?`, id).Scan(&intentID); err != nil {
				t.Fatal(err)
			}
			var err error
			result, err = db.GetExecutionResult(ctx, intentID)
			if err != nil {
				t.Fatal(err)
			}
			id = intentID
		} else {
			if err := json.Unmarshal(out.Bytes(), &result); err != nil || result.CandidateCommit == "" || result.AttemptID != []string{"attempt-first", "attempt-second"}[n] {
				t.Fatalf("offline CLI %s result=%s err=%v", id, out.String(), err)
			}
		}
		intentIDs = append(intentIDs, id)
		intent, err := db.GetExecutionIntent(ctx, id)
		if err != nil || intent.Outcome != "completed" || git("rev-parse", "HEAD") != base || git("status", "--porcelain") != "" {
			t.Fatalf("offline CLI %s did not preserve canonical checkout: %+v %v", id, intent, err)
		}
		var taskStatus, runStatus string
		if err := db.QueryRowContext(ctx, `SELECT t.status FROM tasks t JOIN attempts a ON a.task_id=t.id WHERE a.id=?`, result.AttemptID).Scan(&taskStatus); err != nil {
			t.Fatal(err)
		}
		if err := db.QueryRowContext(ctx, `SELECT r.status FROM runs r JOIN attempts a ON a.run_id=r.id WHERE a.id=?`, result.AttemptID).Scan(&runStatus); err != nil {
			t.Fatal(err)
		}
		wantTask := "running"
		if scheduled {
			wantTask = "verifying"
		}
		if taskStatus != wantTask || runStatus != "running" {
			t.Fatalf("execution incorrectly accepted task or run: %s %s", taskStatus, runStatus)
		}
		if scheduled {
			before := command("ps", "--all", "--quiet", "--no-trunc", "--sync")
			for repeat := 0; repeat < 2; repeat++ {
				var resumed, resumeErr bytes.Buffer
				if code := cli.RunOfflineFixture(root, resumeCLIArgs(args), &resumed, &resumeErr); code != cli.ExitOK {
					t.Fatalf("live product resume: %d %s", code, resumeErr.String())
				}
			}
			if command("ps", "--all", "--quiet", "--no-trunc", "--sync") != before {
				t.Fatal("resume created runtime resources")
			}
		}
		if n == 0 && !scheduled {
			before := command("ps", "--all", "--quiet", "--no-trunc", "--sync")
			replay := append([]string(nil), args...)
			for pos := range replay {
				if replay[pos] == "--intent" {
					replay[pos+1] = "replay"
					break
				}
			}
			out.Reset()
			errOut.Reset()
			if code := cli.RunOfflineFixture(root, replay, &out, &errOut); code != cli.ExitError {
				t.Fatalf("same attempt replay accepted: %s", out.String())
			}
			if _, err := db.GetExecutionIntent(ctx, "replay"); err != storage.ErrNotFound || command("ps", "--all", "--quiet", "--no-trunc", "--sync") != before {
				t.Fatalf("rejected replay created an intent or runtime effect: %v", err)
			}
		}
		t.Logf("%s candidate=%s evidence=%s", id, result.CandidateCommit, result.Evidence)
	}
	for _, id := range intentIDs {
		effects, err := db.ListExecutionEffects(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		for _, effect := range effects {
			if effect.Kind != "container" {
				continue
			}
			if effect.State != "observed" || len(effect.Identity) != 64 || command("inspect", "--format", `{{index .Config.Labels "io.vibe.intent"}}`, effect.Identity) != id {
				t.Fatal("container ownership not verified before cleanup")
			}
			command("rm", effect.Identity)
		}
	}
	if command("ps", "--all", "--quiet", "--no-trunc", "--sync") != "" {
		t.Fatal("test-owned containers remain after cleanup")
	}
}

// Live crash cases stop after a synchronous RPC response, so the test knows
// which operation finished. The product journal intentionally does not: it
// must retain uncertainty after a kill before acknowledgement persistence.
func TestLiveCLIOfflineCrashRecovery(t *testing.T) {
	if os.Getenv("VIBE_PODMAN_LIVE_CONNECTION") == "" {
		t.Skip("explicit rootless fixture required")
	}
	if os.Getenv("VIBE_PODMAN_LIVE_CONNECTION") != "podman-machine-default" || os.Getenv("VIBE_PODMAN_OFFLINE_IMAGE_ID") != cliLiveImageID {
		t.Fatal("unauthorized live configuration")
	}
	bin, err := exec.LookPath("podman")
	if err != nil {
		t.Fatal(err)
	}
	command := func(args ...string) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		b, err := exec.CommandContext(ctx, bin, append([]string{"--connection", "podman-machine-default"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("Podman %s: %v %s", args[0], err, b)
		}
		return strings.TrimSpace(string(b))
	}
	for _, phase := range []string{"after.create", "after.start", "before.candidate", "before.evidence", "after.completion"} {
		t.Run(phase, func(t *testing.T) {
			if command("info", "--format", "{{.Host.Security.Rootless}}") != "true" || command("ps", "--all", "--quiet", "--no-trunc", "--sync") != "" || strings.TrimPrefix(command("image", "inspect", "--format", "{{.Id}}", "localhost/vibe-m164b-fixture:1"), "sha256:") != strings.TrimPrefix(cliLiveImageID, "sha256:") {
				t.Fatal("live preconditions failed")
			}
			home, err := os.UserHomeDir()
			if err != nil {
				t.Fatal(err)
			}
			dir, err := os.MkdirTemp(home, "vibe-m1-live-crash-")
			if err != nil {
				t.Fatal(err)
			}
			root, base := crashCLIFixtureAt(t, dir) // Retain all interrupted source/output/SQLite evidence.
			args := crashCLIArgs(root, base)
			for n := range args {
				switch args[n] {
				case "--podman":
					args[n+1] = bin
				case "--connection":
					args[n+1] = "podman-machine-default"
				case "--image-id":
					args[n+1] = cliLiveImageID
				}
			}
			raw, err := json.Marshal(args)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "cli-args.json"), raw, 0600); err != nil {
				t.Fatal(err)
			}
			child := exec.Command(os.Args[0], "-test.run=^TestOfflineCrashController$")
			child.Env = append(os.Environ(), "VIBE_CRASH_RPC_ROOT="+root, "VIBE_CRASH_PHASE="+phase, "VIBE_CRASH_BASE="+base)
			var logs bytes.Buffer
			child.Stdout = &logs
			child.Stderr = &logs
			if err := child.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if child.ProcessState == nil {
					_ = child.Process.Kill()
					_ = child.Wait()
				}
			}()
			deadline := time.Now().Add(time.Minute)
			for {
				if _, err := os.Stat(filepath.Join(root, "seam")); err == nil {
					break
				}
				if time.Now().After(deadline) {
					_ = child.Process.Kill()
					_ = child.Wait()
					t.Fatalf("live seam absent, retained %s: %s", root, logs.String())
				}
				time.Sleep(25 * time.Millisecond)
			}
			if err := child.Process.Kill(); err != nil {
				t.Fatal(err)
			}
			if err := child.Wait(); err == nil {
				t.Fatal("controller survived kill")
			}
			recoverable := phase == "before.evidence" || phase == "after.completion"
			aborted := phase == "before.candidate"
			for repeat := 0; repeat < 2; repeat++ {
				var out, errOut bytes.Buffer
				code := cli.RunOfflineFixture(root, resumeCLIArgs(args), &out, &errOut)
				if (code == cli.ExitOK) != (recoverable || aborted) {
					t.Fatalf("live resume %s: %d %s", phase, code, errOut.String())
				}
			}
			db, err := storage.Open(filepath.Join(root, "state.db"), nil)
			if err != nil {
				t.Fatal(err)
			}
			history, err := db.ExecutionIntentHistory(context.Background())
			if err != nil || len(history) != 1 {
				t.Fatalf("history %v %v", history, err)
			}
			if recoverable {
				result, err := db.GetExecutionResult(context.Background(), history[0].ID)
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("candidate=%s evidence=%s", result.CandidateCommit, result.Evidence)
			}
			var retainedPaths []string
			var retainedBytes [][]byte
			if aborted {
				var attemptStatus, taskStatus string
				if err := db.QueryRowContext(context.Background(), `SELECT a.status,t.status FROM attempts a JOIN execution_attempt_claims c ON c.attempt_id=a.id JOIN tasks t ON t.id=a.task_id WHERE c.intent_id=?`, history[0].ID).Scan(&attemptStatus, &taskStatus); err != nil || history[0].Outcome != "aborted" || attemptStatus != "unknown" || taskStatus != "blocked" {
					t.Fatalf("live abort bookkeeping: %+v %s %s %v", history[0], attemptStatus, taskStatus, err)
				}
				effects, err := db.ListExecutionEffects(context.Background(), history[0].ID)
				if err != nil {
					t.Fatal(err)
				}
				for _, effect := range effects {
					switch effect.Kind {
					case "staging":
						retainedPaths = append(retainedPaths, filepath.Join(effect.Resource, "app.txt"))
					case "output":
						retainedPaths = append(retainedPaths, effect.Resource)
					}
				}
				retainedPaths = append(retainedPaths, filepath.Join(root, "proofs", history[0].Evidence+".json"))
				for _, path := range retainedPaths {
					b, e := os.ReadFile(path)
					if e != nil {
						t.Fatal(e)
					}
					retainedBytes = append(retainedBytes, b)
				}
			}
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			if aborted {
				var nextOut, nextErr bytes.Buffer
				if code := cli.RunOfflineFixture(root, nextRunFromArgs(t, root, args), &nextOut, &nextErr); code != cli.ExitOK {
					t.Fatalf("live new run after abort: %d %s", code, nextErr.String())
				}
				for n, path := range retainedPaths {
					b, e := os.ReadFile(path)
					if e != nil || !bytes.Equal(b, retainedBytes[n]) {
						t.Fatalf("live historical artifact changed: %s %v", path, e)
					}
				}
				db, e := storage.Open(filepath.Join(root, "state.db"), nil)
				if e != nil {
					t.Fatal(e)
				}
				all, e := db.ExecutionIntentHistory(context.Background())
				if e != nil || len(all) != 2 || all[0].ID != history[0].ID || all[1].Outcome != "completed" {
					t.Fatalf("live second run history: %+v %v", all, e)
				}
				if e := db.Close(); e != nil {
					t.Fatal(e)
				}
				history = all
			}
			content, err := os.ReadFile(filepath.Join(root, "source", "app.txt"))
			if err != nil || string(content) != "baseline\n" {
				t.Fatal("canonical source changed")
			}
			ids := strings.Fields(command("ps", "--all", "--quiet", "--no-trunc", "--sync"))
			wanted := 1
			if aborted {
				wanted = 2
			}
			if len(ids) != wanted {
				t.Fatalf("unexpected inventory: %v; retained %s", ids, root)
			}
			for _, cid := range ids {
				intent := command("inspect", "--format", `{{index .Config.Labels "io.vibe.intent"}}`, cid)
				matched := false
				for _, row := range history {
					matched = matched || row.ID == intent
				}
				if command("inspect", "--format", `{{index .Config.Labels "io.vibe.workspace"}}`, cid) != filepath.Join(root, "source") || !matched || command("inspect", "--format", "{{.State.Running}}", cid) != "false" {
					t.Fatal("test container identity/quiescence not verified; no cleanup")
				}
				// The killed controller cannot submit another request after this seam.
				command("rm", cid)
			}
			if command("ps", "--all", "--quiet", "--no-trunc", "--sync") != "" {
				t.Fatal("test inventory not empty")
			}
			t.Logf("live SIGKILL %s: recovery=%t; preserved fixture %s", phase, recoverable, root)
		})
	}
}
