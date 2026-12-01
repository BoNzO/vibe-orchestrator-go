package cli_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/cli"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

const crashContainer = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

// This RPC fixture models Podman's boundary, not a host agent. Git, SQLite,
// the launcher, scheduler and process termination are real. Live tests remain
// separate and must not be confused with this hermetic runtime fixture.
func TestOfflineRuntimeRPC(t *testing.T) {
	root := os.Getenv("VIBE_CRASH_RPC_ROOT")
	if root == "" {
		t.Skip("subprocess helper")
	}
	args := os.Args
	for len(args) > 0 && args[0] != "--" {
		args = args[1:]
	}
	if len(args) < 4 {
		os.Exit(80)
	}
	args = args[3:] // --, connection flag, connection name
	file := filepath.Join(root, "container.json")
	var objects []map[string]any
	if raw, err := os.ReadFile(file); err == nil {
		if json.Unmarshal(raw, &objects) != nil {
			os.Exit(81)
		}
	}
	writeState := func() {
		raw, err := json.Marshal(objects)
		if err != nil || os.WriteFile(file, raw, 0600) != nil {
			os.Exit(82)
		}
	}
	calls, err := os.OpenFile(filepath.Join(root, "rpc-calls"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		os.Exit(87)
	}
	if _, err := fmt.Fprintln(calls, args[0]); err != nil {
		os.Exit(88)
	}
	if err := calls.Close(); err != nil {
		os.Exit(89)
	}
	if os.Getenv("VIBE_DELAY_RPC") == args[0] {
		if os.WriteFile(filepath.Join(root, "inflight"), []byte(args[0]), 0600) != nil {
			os.Exit(90)
		}
		deadline := time.Now().Add(20 * time.Second)
		for {
			if _, err := os.Stat(filepath.Join(root, "release-rpc")); err == nil {
				break
			}
			if time.Now().After(deadline) {
				os.Exit(91)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	switch args[0] {
	case "info":
		fmt.Println("true")
	case "ps":
		for _, object := range objects {
			fmt.Println(object["Id"])
		}
	case "create":
		labels := map[string]string{}
		for _, arg := range args {
			if strings.HasPrefix(arg, "--label=") {
				p := strings.SplitN(strings.TrimPrefix(arg, "--label="), "=", 2)
				labels[p[0]] = p[1]
			}
		}
		idBytes := sha256.Sum256([]byte(labels["io.vibe.stage"]))
		id := hex.EncodeToString(idBytes[:])
		// The fixture reports what Podman returns for a container the launcher
		// actually created, so verifySandbox can attest the full policy. The
		// capability list is the live-observed expansion of --cap-drop=ALL.
		objects = append(objects, map[string]any{
			"Id":    id,
			"Image": crashContainer,
			"Pod":   "",
			"State": map[string]any{"Status": "created", "Running": false, "Paused": false, "Restarting": false, "Pid": 0},
			"Config": map[string]any{
				"Labels":     labels,
				"Entrypoint": []string{"/usr/bin/opencode"},
				"Cmd":        []string{"--pure", "run"},
			},
			"Mounts": []any{map[string]any{"Type": "bind", "Source": labels["io.vibe.stage"], "Destination": "/workspace", "RW": true}},
			"HostConfig": map[string]any{
				"NetworkMode": "none",
				"CapAdd":      []string{},
				"CapDrop": []string{
					"CAP_CHOWN", "CAP_DAC_OVERRIDE", "CAP_FOWNER",
					"CAP_FSETID", "CAP_KILL", "CAP_NET_BIND_SERVICE",
					"CAP_SETFCAP", "CAP_SETGID", "CAP_SETPCAP",
					"CAP_SETUID", "CAP_SYS_CHROOT",
				},
				"SecurityOpt":     []string{"no-new-privileges"},
				"RestartPolicy":   map[string]string{"Name": "no"},
				"PidMode":         "private",
				"IpcMode":         "shareable",
				"UtsMode":         "private",
				"PublishAllPorts": false,
				"PortBindings":    map[string]any{},
				"ReadonlyRootfs":  true,
				"Privileged":      false,
			},
			"NetworkSettings": map[string]any{"Networks": map[string]any{"none": map[string]any{}}},
		})
		writeState()
		if os.Getenv("VIBE_DELAY_RPC") == "create" {
			if os.WriteFile(filepath.Join(root, "rpc-finished"), []byte("create"), 0600) != nil {
				os.Exit(92)
			}
		}
		fmt.Println(id)
	case "container":
		for _, object := range objects {
			if object["Id"] == args[len(args)-1] {
				raw, err := json.Marshal([]map[string]any{object})
				if err != nil {
					os.Exit(83)
				}
				fmt.Print(string(raw))
				os.Exit(0)
			}
		}
		os.Exit(83)
	case "start":
		index := -1
		for n, object := range objects {
			if object["Id"] == args[len(args)-1] {
				index = n
				break
			}
		}
		if index < 0 {
			os.Exit(84)
		}
		labels := objects[index]["Config"].(map[string]any)["Labels"].(map[string]any)
		if os.WriteFile(filepath.Join(labels["io.vibe.stage"].(string), "app.txt"), []byte("interrupted candidate\n"), 0600) != nil {
			os.Exit(85)
		}
		objects[index]["State"].(map[string]any)["Status"] = "exited"
		writeState()
		if os.Getenv("VIBE_DELAY_RPC") == "start" {
			if os.WriteFile(filepath.Join(root, "rpc-finished"), []byte("start"), 0600) != nil {
				os.Exit(92)
			}
		}
		fmt.Println(`{"type":"step_finish","sessionID":"fixture","part":{"reason":"stop"}}`)
	case "inspect":
		fmt.Println("0")
	default:
		os.Exit(86)
	}
	if os.Getenv("VIBE_DELAY_RPC") == args[0] {
		if os.WriteFile(filepath.Join(root, "rpc-finished"), []byte(args[0]), 0600) != nil {
			os.Exit(92)
		}
	}
	os.Exit(0)
}

func crashCLIArgs(root, base string) []string {
	return []string{"offline", "run-plan", "--db", filepath.Join(root, "state.db"), "--control", filepath.Join(root, "control"), "--stages", filepath.Join(root, "stages"), "--records", filepath.Join(root, "records"), "--proofs", filepath.Join(root, "proofs"), "--connection", "fixture", "--podman", filepath.Join(root, "podman"), "--image-id", "sha256:" + crashContainer, "--run", "crashrun", "--run-dir", filepath.Join(root, "run"), "--plan", filepath.Join(root, "plan.json"), "--prd", filepath.Join(root, "prd.md"), "--approve-plan", "--workspace", filepath.Join(root, "source"), "--baseline", base, "--agent", "build", "--model", "offline/fixture", "--message", "synthetic"}
}

func resumeCLIArgs(args []string) []string {
	result := []string{"offline", "resume"}
	for i := 2; i < len(args); i++ {
		flag := args[i]
		if flag == "--approve-plan" {
			continue
		}
		value := args[i+1]
		i++
		switch flag {
		case "--db", "--control", "--stages", "--records", "--proofs", "--connection", "--podman", "--image-id", "--run":
			result = append(result, flag, value)
		}
	}
	return result
}

func nextRunCLIArgs(t *testing.T, root, base string) []string {
	return nextRunFromArgs(t, root, crashCLIArgs(root, base))
}

func nextRunFromArgs(t *testing.T, root string, original []string) []string {
	t.Helper()
	dir := filepath.Join(root, "next-run")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	args := append([]string(nil), original...)
	for n, flag := range args {
		switch flag {
		case "--run":
			args[n+1] = "next-run"
		case "--run-dir":
			args[n+1] = dir
		}
	}
	return args
}

func crashCLIFixture(t *testing.T) (string, string) {
	t.Helper()
	return crashCLIFixtureAt(t, t.TempDir())
}

func crashCLIFixtureAt(t *testing.T, directory string) (string, string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(directory)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"source", "control", "stages", "stages/.outputs", "records", "proofs", "run"} {
		if err := os.Mkdir(filepath.Join(root, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) string {
		t.Helper()
		b, err := exec.Command("git", append([]string{"-C", filepath.Join(root, "source")}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git: %v %s", err, b)
		}
		return strings.TrimSpace(string(b))
	}
	git("init", "-q")
	if err := os.WriteFile(filepath.Join(root, "source", "app.txt"), []byte("baseline\n"), 0600); err != nil {
		t.Fatal(err)
	}
	git("add", "app.txt")
	git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "baseline")
	files := map[string]string{
		"podman":    "#!/bin/sh\n# RPC fixture is synchronous; keep race detection, omit only its exit delay.\nGORACE=\"${GORACE:+$GORACE }atexit_sleep_ms=0\"\nexport GORACE\nexec '" + strings.ReplaceAll(os.Args[0], "'", "'\\''") + "' -test.run='^TestOfflineRuntimeRPC$' -- \"$@\"\n",
		"prd.md":    "| FR-01 | Offline fixture | candidate preserved |\n",
		"plan.json": `{"schema_version":1,"requirements":[{"id":"FR-01","text":"Offline fixture","acceptance_criteria":"candidate preserved"}],"tasks":[{"id":"task","title":"Fixture","description":"Offline fixture","depends_on":[],"requirement_ids":["FR-01"],"acceptance_criteria":["candidate preserved"],"expected_files":["app.txt"],"verification":["go version"]}],"risks":[],"open_questions":[]}`,
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(data), 0700); err != nil {
			t.Fatal(err)
		}
	}
	return root, git("rev-parse", "HEAD")
}

func TestOfflineCrashController(t *testing.T) {
	root := os.Getenv("VIBE_CRASH_RPC_ROOT")
	if root == "" {
		t.Skip("subprocess helper")
	}
	phase := os.Getenv("VIBE_CRASH_PHASE")
	ctx := recovery.ObserveTransitions(context.Background(), func(name string) {
		if name == phase {
			if err := os.WriteFile(filepath.Join(root, "seam"), []byte(name), 0600); err != nil {
				panic(err)
			}
			time.Sleep(time.Hour)
		}
	})
	var out, errOut bytes.Buffer
	args := crashCLIArgs(root, os.Getenv("VIBE_CRASH_BASE"))
	if raw, err := os.ReadFile(filepath.Join(root, "cli-args.json")); err == nil {
		if err := json.Unmarshal(raw, &args); err != nil {
			t.Fatal(err)
		}
	}
	if code := cli.RunOfflineFixtureContext(ctx, root, args, &out, &errOut); code != cli.ExitOK {
		t.Fatalf("child CLI: %s", errOut.String())
	}
}

func TestOfflineProductCrashMatrix(t *testing.T) {
	for _, transition := range []string{"intent", "checkpoint", "authorization", "export", "create", "start", "termination", "output", "candidate", "evidence", "settlement", "binding", "completion", "bookkeeping"} {
		for _, side := range []string{"before", "after"} {
			t.Run(side+"."+transition, func(t *testing.T) {
				phase := side + "." + transition
				root, base := crashCLIFixture(t)
				t.Setenv("VIBE_CRASH_RPC_ROOT", root)
				child := exec.Command(os.Args[0], "-test.run=^TestOfflineCrashController$")
				child.Env = append(os.Environ(), "VIBE_CRASH_PHASE="+phase, "VIBE_CRASH_BASE="+base)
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
				deadline := time.Now().Add(25 * time.Second)
				for {
					if _, err := os.Stat(filepath.Join(root, "seam")); err == nil {
						break
					}
					if time.Now().After(deadline) {
						_ = child.Process.Kill()
						_ = child.Wait()
						t.Fatalf("seam not reached: %s", logs.String())
					}
					time.Sleep(10 * time.Millisecond)
				}
				if phase == "after.intent" {
					var out, errOut bytes.Buffer
					if code := cli.RunOfflineFixture(root, resumeCLIArgs(crashCLIArgs(root, base)), &out, &errOut); code != cli.ExitError || !strings.Contains(errOut.String(), "domain") {
						t.Fatalf("concurrent product controller: %d %s", code, errOut.String())
					}
				}
				if err := child.Process.Kill(); err != nil {
					t.Fatal(err)
				}
				if err := child.Wait(); err == nil {
					t.Fatal("controller not killed")
				}
				db, err := storage.Open(filepath.Join(root, "state.db"), nil)
				if err != nil {
					t.Fatal(err)
				}
				defer func() { _ = db.Close() }()
				if err := db.Migrate(context.Background()); err != nil {
					t.Fatal(err)
				}
				if raw, err := os.ReadFile(filepath.Join(root, "source", "app.txt")); err != nil || string(raw) != "baseline\n" {
					t.Fatal("canonical source modified")
				}
				history, err := db.ExecutionIntentHistory(context.Background())
				if err != nil {
					t.Fatal(err)
				}
				recoverable := phase == "after.candidate" || transition == "evidence" || transition == "settlement" || transition == "binding" || transition == "completion" || transition == "bookkeeping" || phase == "after.settlement"
				aborted := phase == "before.intent" || phase == "after.intent" || phase == "before.checkpoint" || phase == "after.checkpoint" || phase == "before.authorization" || phase == "after.authorization" || phase == "after.export" || phase == "before.termination" || phase == "after.termination" || phase == "after.output" || phase == "before.candidate"
				beforeCalls, _ := os.ReadFile(filepath.Join(root, "rpc-calls"))
				var stageBefore []byte
				var stagePath string
				if len(history) > 0 {
					effects, err := db.ListExecutionEffects(context.Background(), history[0].ID)
					if err != nil {
						t.Fatal(err)
					}
					for _, e := range effects {
						if e.Kind == "staging" {
							stagePath = filepath.Join(e.Resource, "app.txt")
							stageBefore, _ = os.ReadFile(stagePath)
						}
					}
				}
				for retry := 0; retry < 2; retry++ {
					var out, errOut bytes.Buffer
					code := cli.RunOfflineFixture(root, resumeCLIArgs(crashCLIArgs(root, base)), &out, &errOut)
					if (recoverable || aborted) && code != cli.ExitOK {
						t.Fatalf("resume: %d %s", code, errOut.String())
					}
					if !recoverable && !aborted && code != cli.ExitError {
						t.Fatalf("incomplete/uncertain execution reported recovered: %s", out.String())
					}
				}
				if aborted {
					if len(history) == 0 {
						var err error
						history, err = db.ExecutionIntentHistory(context.Background())
						if err != nil || len(history) != 1 {
							t.Fatal("abort did not durably claim attempt", err)
						}
					}
					var outcome, evidence, attemptStatus, taskStatus string
					if err := db.QueryRowContext(context.Background(), `SELECT i.outcome,i.evidence,a.status,t.status FROM execution_intents i JOIN execution_attempt_claims c ON c.intent_id=i.id JOIN attempts a ON a.id=c.attempt_id JOIN tasks t ON t.id=a.task_id WHERE i.id=?`, history[0].ID).Scan(&outcome, &evidence, &attemptStatus, &taskStatus); err != nil {
						t.Fatal(err)
					}
					if outcome != "aborted" || evidence == "" || attemptStatus != "unknown" || taskStatus != "blocked" {
						t.Fatalf("incomplete abort bookkeeping: %s %s %s", outcome, attemptStatus, taskStatus)
					}
				}
				afterCalls, _ := os.ReadFile(filepath.Join(root, "rpc-calls"))
				for _, verb := range []string{"create\n", "start\n"} {
					if strings.Count(string(beforeCalls), verb) != strings.Count(string(afterCalls), verb) {
						t.Fatal("resume replayed runtime mutation")
					}
				}
				if stageBefore != nil {
					stageAfter, err := os.ReadFile(stagePath)
					if err != nil || !bytes.Equal(stageBefore, stageAfter) {
						t.Fatal("interrupted stage not preserved")
					}
				}
				if len(history) > 0 && !recoverable && !aborted {
					if _, err := db.PrepareExecutionIntent(context.Background(), "replay", "crashrun", filepath.Join(root, "source")); err == nil {
						t.Fatal("unresolved crash admitted writer")
					}
				}
				if transition == "create" || transition == "start" {
					// Even failed persistence of the explicit quarantine cannot erase the
					// pre-submission operation barrier. Empty runtime inventory is irrelevant.
					if _, err := db.ExecContext(context.Background(), `CREATE TRIGGER fail_quarantine BEFORE INSERT ON execution_domain_incidents BEGIN SELECT RAISE(ABORT,'injected persistence failure'); END`); err != nil {
						t.Fatal(err)
					}
					if _, err := (sqlitejournal.Journal{DB: db}).Pending(context.Background()); err == nil {
						t.Fatal("uncertain runtime admitted after failed quarantine persistence")
					}
					if _, err := db.PrepareExecutionIntent(context.Background(), "new-writer", "crashrun", filepath.Join(root, "source")); err == nil {
						t.Fatal("durable uncertainty barrier lost")
					}
				}
				if aborted || (!recoverable && !aborted) {
					beforeFresh, _ := os.ReadFile(filepath.Join(root, "rpc-calls"))
					var out, errOut bytes.Buffer
					code := cli.RunOfflineFixture(root, nextRunCLIArgs(t, root, base), &out, &errOut)
					if aborted && code != cli.ExitOK {
						t.Fatalf("fresh admitted run after abort: %d %s", code, errOut.String())
					}
					if !aborted && code != cli.ExitError {
						t.Fatalf("fresh run bypassed ambiguous effect: %s", out.String())
					}
					afterFresh, _ := os.ReadFile(filepath.Join(root, "rpc-calls"))
					want := 0
					if aborted {
						want = 1
					}
					for _, verb := range []string{"create\n", "start\n"} {
						if strings.Count(string(afterFresh), verb)-strings.Count(string(beforeFresh), verb) != want {
							t.Fatalf("unexpected new writer after %s", phase)
						}
					}
				}
				t.Logf("OS-kill %s: recovery=%t; no replay; canonical source preserved", phase, recoverable)
			})
		}
	}
}

func TestOfflineKilledDuringRemoteOperation(t *testing.T) {
	for _, operation := range []string{"create", "start"} {
		t.Run(operation, func(t *testing.T) {
			root, base := crashCLIFixture(t)
			t.Setenv("VIBE_CRASH_RPC_ROOT", root)
			child := exec.Command(os.Args[0], "-test.run=^TestOfflineCrashController$")
			child.Env = append(os.Environ(), "VIBE_DELAY_RPC="+operation, "VIBE_CRASH_BASE="+base)
			if err := child.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if child.ProcessState == nil {
					_ = child.Process.Kill()
					_ = child.Wait()
				}
			}()
			wait := func(name string) {
				t.Helper()
				deadline := time.Now().Add(20 * time.Second)
				for {
					if _, err := os.Stat(filepath.Join(root, name)); err == nil {
						return
					}
					if time.Now().After(deadline) {
						t.Fatalf("missing RPC marker %s", name)
					}
					time.Sleep(10 * time.Millisecond)
				}
			}
			wait("inflight")
			if err := child.Process.Kill(); err != nil {
				t.Fatal(err)
			}
			if err := child.Wait(); err == nil {
				t.Fatal("controller survived kill")
			}
			db, err := storage.Open(filepath.Join(root, "state.db"), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = db.Close() }()
			if err := db.Migrate(context.Background()); err != nil {
				t.Fatal(err)
			}
			for _, when := range []string{"before-late-effect", "after-late-effect"} {
				if when == "after-late-effect" {
					if err := os.WriteFile(filepath.Join(root, "release-rpc"), nil, 0600); err != nil {
						t.Fatal(err)
					}
					wait("rpc-finished")
				}
				if _, err := (sqlitejournal.Journal{DB: db}).Pending(context.Background()); err == nil {
					t.Fatal("uncertain request not quarantined")
				}
				for i := 0; i < 2; i++ {
					var out, errOut bytes.Buffer
					if code := cli.RunOfflineFixture(root, resumeCLIArgs(crashCLIArgs(root, base)), &out, &errOut); code != cli.ExitError {
						t.Fatalf("uncertain request recovered %s: %s", when, out.String())
					}
				}
				if _, err := db.PrepareExecutionIntent(context.Background(), "late-replay", "crashrun", filepath.Join(root, "source")); err == nil {
					t.Fatal("late operation admitted another writer")
				}
			}
			t.Logf("SIGKILL during %s: late remote effect retained, quarantine blocks before and after response", operation)
		})
	}
}

func TestOfflinePreRegisteredAttemptCannotAuthorizeWriter(t *testing.T) {
	root, base := crashCLIFixture(t)
	t.Setenv("VIBE_CRASH_RPC_ROOT", root)
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	ctx := context.Background()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "crashrun", "running", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(root, "plan.json"))
	if err != nil {
		t.Fatal(err)
	}
	plan, err := contracts.DecodePlan(raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.CreatePlanVersion(ctx, db, "plan", "crashrun", 1, plan); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateTasks(ctx, db, "crashrun", "plan", "running", plan.Tasks); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateAttempt(ctx, db, storage.Attempt{ID: "manual", RunID: "crashrun", TaskID: "task", N: 1, Status: "running", LeaseToken: 1}); err != nil {
		t.Fatal(err)
	}
	args := resumeCLIArgs(crashCLIArgs(root, base))
	args[1] = "execute"
	args = append(args, "--intent", "bypass", "--attempt", "manual", "--workspace", filepath.Join(root, "source"), "--baseline", base, "--agent", "build", "--model", "offline/fixture", "--message", "synthetic", "--change", "app.txt")
	var out, errOut bytes.Buffer
	if code := cli.RunOfflineFixture(root, args, &out, &errOut); code != cli.ExitError {
		t.Fatalf("manually registered attempt authorized writer: %s", out.String())
	}
	if _, err := os.Stat(filepath.Join(root, "container.json")); !os.IsNotExist(err) {
		t.Fatal("runtime reached without scheduler authorization")
	}
}

// A verified abort must remain a valid historical effect when the same
// workspace receives a fresh, independently admitted run after restart.
func TestOfflineVerifiedAbortAllowsNextRun(t *testing.T) {
	root, base := crashCLIFixture(t)
	t.Setenv("VIBE_CRASH_RPC_ROOT", root)
	child := exec.Command(os.Args[0], "-test.run=^TestOfflineCrashController$")
	child.Env = append(os.Environ(), "VIBE_CRASH_PHASE=before.candidate", "VIBE_CRASH_BASE="+base)
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if child.ProcessState == nil {
			_ = child.Process.Kill()
			_ = child.Wait()
		}
	}()
	deadline := time.Now().Add(25 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(root, "seam")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("crash seam absent")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := child.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := child.Wait(); err == nil {
		t.Fatal("controller survived SIGKILL")
	}
	args := crashCLIArgs(root, base)
	var out, errOut bytes.Buffer
	if code := cli.RunOfflineFixture(root, resumeCLIArgs(args), &out, &errOut); code != cli.ExitOK {
		t.Fatalf("abort: %d %s", code, errOut.String())
	}
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	history, err := db.ExecutionIntentHistory(ctx)
	if err != nil || len(history) != 1 {
		t.Fatalf("history: %v %v", history, err)
	}
	first := history[0]
	var attStatus, taskStatus string
	if err := db.QueryRowContext(ctx, `SELECT a.status,t.status FROM attempts a JOIN execution_attempt_claims c ON c.attempt_id=a.id JOIN tasks t ON t.id=a.task_id WHERE c.intent_id=?`, first.ID).Scan(&attStatus, &taskStatus); err != nil {
		t.Fatal(err)
	}
	if first.Outcome != "aborted" || first.Evidence == "" || attStatus != "unknown" || taskStatus != "blocked" {
		t.Fatalf("abort incomplete: %+v %s %s", first, attStatus, taskStatus)
	}
	effects, err := db.ListExecutionEffects(ctx, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	var stage, output string
	for _, e := range effects {
		if e.Kind == "staging" {
			stage = e.Resource
		}
		if e.Kind == "output" {
			output = e.Resource
		}
	}
	if stage == "" || output == "" {
		t.Fatal("partial effects absent")
	}
	paths := []string{filepath.Join(stage, "app.txt"), output, filepath.Join(root, "proofs", first.Evidence+".json")}
	before := make([][]byte, len(paths))
	for n, p := range paths {
		before[n], err = os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
	}
	gitRef := exec.Command("git", "-C", filepath.Join(root, "source"), "rev-parse", first.CheckpointRef)
	refBefore, err := gitRef.Output()
	if err != nil || strings.TrimSpace(string(refBefore)) != first.CheckpointCommit {
		t.Fatal("checkpoint missing")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "second"), 0700); err != nil {
		t.Fatal(err)
	}
	fresh := append([]string(nil), args...)
	for n, v := range fresh {
		if v == "--run" {
			fresh[n+1] = "secondrun"
		}
		if v == "--run-dir" {
			fresh[n+1] = filepath.Join(root, "second")
		}
	}
	out.Reset()
	errOut.Reset()
	if code := cli.RunOfflineFixture(root, fresh, &out, &errOut); code != cli.ExitOK {
		t.Fatalf("fresh run after abort: %d %s", code, errOut.String())
	}
	for n, p := range paths {
		after, err := os.ReadFile(p)
		if err != nil || !bytes.Equal(before[n], after) {
			t.Fatalf("historical effect changed: %s %v", p, err)
		}
	}
	refAfter, err := exec.Command("git", "-C", filepath.Join(root, "source"), "rev-parse", first.CheckpointRef).Output()
	if err != nil || !bytes.Equal(refBefore, refAfter) {
		t.Fatal("historical checkpoint changed")
	}
	db, err = storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	history, err = db.ExecutionIntentHistory(ctx)
	if err != nil || len(history) != 2 || history[0].ID != first.ID || history[1].RunID != "secondrun" || history[1].Outcome != "completed" {
		t.Fatalf("new run did not complete: %+v %v", history, err)
	}
	if content, err := os.ReadFile(filepath.Join(root, "source", "app.txt")); err != nil || string(content) != "baseline\n" {
		t.Fatal("canonical source changed")
	}
	// A later history scan must still verify the original preservation proof.
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(paths[len(paths)-1], []byte("corrupt test proof"), 0600); err != nil {
		t.Fatal(err)
	}
	thirdDir := filepath.Join(root, "third")
	if err := os.Mkdir(thirdDir, 0700); err != nil {
		t.Fatal(err)
	}
	third := append([]string(nil), args...)
	for n, flag := range third {
		switch flag {
		case "--run":
			third[n+1] = "thirdrun"
		case "--run-dir":
			third[n+1] = thirdDir
		}
	}
	beforeCalls, _ := os.ReadFile(filepath.Join(root, "rpc-calls"))
	out.Reset()
	errOut.Reset()
	if code := cli.RunOfflineFixture(root, third, &out, &errOut); code != cli.ExitError {
		t.Fatalf("historical proof tampering admitted a writer: %s", out.String())
	}
	afterCalls, _ := os.ReadFile(filepath.Join(root, "rpc-calls"))
	if strings.Count(string(beforeCalls), "create\n") != strings.Count(string(afterCalls), "create\n") || strings.Count(string(beforeCalls), "start\n") != strings.Count(string(afterCalls), "start\n") {
		t.Fatal("tampered historical proof reached runtime")
	}
}
