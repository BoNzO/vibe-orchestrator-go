package podmanruntime_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/enginebridge"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

type testLedger struct{ expected map[string]string }

func (l *testLedger) ExpectEffect(_ context.Context, _, kind, resource, expected string) error {
	if l.expected == nil {
		l.expected = make(map[string]string)
	}
	key := kind + ":" + resource
	if old, ok := l.expected[key]; ok && old != expected {
		return errors.New("expected identity changed")
	}
	l.expected[key] = expected
	return nil
}
func (l *testLedger) ObserveEffect(_ context.Context, _, kind, resource, identity string) error {
	if l.expected[kind+":"+resource] == "" || identity == "" {
		return errors.New("effect observed before expectation")
	}
	return nil
}
func (l *testLedger) QuarantineEffect(context.Context, string, string) error { return nil }

func launchFixtureAt(t *testing.T, r *podmanruntime.Runtime, image, dir string) (*podmanruntime.OfflineLauncher, recovery.Intent, *workspace.Lease) {
	t.Helper()
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(root, "source")
	stage := filepath.Join(root, "stage")
	for _, p := range []string{src, stage, filepath.Join(stage, ".outputs")} {
		if err := os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) string {
		t.Helper()
		c := exec.Command("git", append([]string{"-C", src}, args...)...)
		b, e := c.CombinedOutput()
		if e != nil {
			t.Fatalf("git: %v %s", e, b)
		}
		return strings.TrimSpace(string(b))
	}
	git("init", "-q")
	git("config", "user.name", "Fixture")
	git("config", "user.email", "fixture@example.invalid")
	write(t, filepath.Join(src, "app.txt"), "baseline\n")
	git("add", "app.txt")
	git("commit", "-qm", "baseline")
	lease, err := workspace.Acquire(src)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := lease.Release(); err != nil {
			t.Error(err)
		}
	})
	ctx := context.Background()
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run", "created", "hash", "prd.md"); err != nil {
		t.Fatal(err)
	}
	i, err := db.PrepareExecutionIntent(ctx, "intent", "run", src)
	if err != nil {
		t.Fatal(err)
	}
	baseline := git("rev-parse", "HEAD")
	ref, err := workspace.ExpectedCheckpointRef("run", "intent")
	if err != nil {
		t.Fatal(err)
	}
	j := sqlitejournal.Journal{DB: db}
	if err := j.ExpectEffect(ctx, i.ID, "checkpoint", ref, baseline); err != nil {
		t.Fatal(err)
	}
	cp, err := workspace.CreateCheckpoint(ctx, lease, "run", "intent", baseline)
	if err != nil {
		t.Fatal(err)
	}
	if err := j.ObserveEffect(ctx, i.ID, "checkpoint", ref, cp.Commit); err != nil {
		t.Fatal(err)
	}
	i, err = db.RecordIntentCheckpoint(ctx, i.ID, i.Revision, cp.Ref, cp.Commit)
	if err != nil {
		t.Fatal(err)
	}
	i, err = db.AuthorizeExecutionIntent(ctx, i.ID, i.Revision)
	if err != nil {
		t.Fatal(err)
	}
	l, err := podmanruntime.NewOfflineLauncher(r, j, stage, image, workspace.BaselineLimits{MaxFiles: 10, MaxFileBytes: 1024, MaxTotalBytes: 10240})
	if err != nil {
		t.Fatal(err)
	}
	return l, recovery.Intent{ID: i.ID, RunID: i.RunID, Workspace: i.Workspace, Phase: i.Phase, Revision: i.Revision, CheckpointRef: i.CheckpointRef, CheckpointCommit: i.CheckpointCommit}, lease
}

func launchConfig() opencode.RunConfig {
	return opencode.RunConfig{Agent: "build", Model: "offline/fixture", Message: "synthetic", Timeout: 10 * time.Second, MaxOutputBytes: 4096}
}

func fakeLauncher(t *testing.T) (*podmanruntime.OfflineLauncher, recovery.Intent, *workspace.Lease, string) {
	return fakeLauncherForImage(t, "sha256:"+id)
}

func fakeLauncherForImage(t *testing.T, image string) (*podmanruntime.OfflineLauncher, recovery.Intent, *workspace.Lease, string) {
	t.Helper()
	l, i, lease, d, _ := fakeLauncherWithRoot(t, image)
	return l, i, lease, d
}

// fakeLauncherWithRoot also returns the fixture root, so tests can inspect
// the durable journal the real launcher wrote.
func fakeLauncherWithRoot(t *testing.T, image string) (*podmanruntime.OfflineLauncher, recovery.Intent, *workspace.Lease, string, string) {
	t.Helper()
	d := t.TempDir()
	bin := filepath.Join(d, "podman")
	script := `#!/bin/sh
set -eu
cd "$(dirname "$0")"
shift 2
printf '%s\n' "$*" >> calls
case "$1" in
info) echo true ;;
ps) if [ -e created ]; then echo ` + id + `; fi ;;
create) touch create-entered; if [ -e delay-create ]; then sleep 5; fi; touch created; echo ` + id + ` ;;
container) if [ -e exited ]; then if [ -e failactive ]; then cat running-state; else cat stopped; fi; else cat created-state; fi ;;
start) touch exited; if [ -e fail ]; then echo '{"type":"error","message":"gateway denied"}'; exit 42; fi; if [ -e failactive ]; then echo 'start failed while active' >&2; exit 42; fi; if [ -e malformed ]; then echo bad; fi; if [ -e mixed ]; then printf '%s\n' '{"type":"text","sessionID":"other","part":{"text":"x"}}'; fi; if [ -e overflow ]; then head -c 8192 /dev/zero; fi; if [ -e r17stream ]; then printf '%s\n' 'permission requested: external_directory (/); auto-rejecting' >&2; cat r17stream; exit 0; fi; printf '%s\n' '{"type":"step_finish","sessionID":"fixture","part":{"reason":"stop"}}' ;;
stop) rm -f failactive; exit 0 ;;
inspect) if [ -e badexit ]; then echo 1; else echo 0; fi ;;
*) exit 9 ;;
esac
`
	write(t, bin, script)
	if err := os.Chmod(bin, 0700); err != nil {
		t.Fatal(err)
	}
	r, err := podmanruntime.New(bin, "dedicated", 15*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	l, i, lease := launchFixtureAt(t, r, image, root)
	for _, s := range []string{"created", "exited", "running"} {
		running := s == "running"
		pid := 0
		if running {
			pid = 4242
		}
		obj := []any{map[string]any{"Id": id, "Image": id, "Mounts": []any{map[string]any{"Type": "bind", "Source": l.StagePath(i.ID), "Destination": "/workspace", "RW": true}, map[string]any{"Type": "tmpfs", "Source": "tmpfs", "Destination": "/tmp", "RW": true}}, "Pod": "", "State": map[string]any{"Status": s, "Running": running, "Paused": false, "Restarting": false, "Pid": pid}, "Config": map[string]any{"Entrypoint": []string{}, "Cmd": []string{"--pure", "run", "--format", "json", "--agent", "build", "--model", "offline/fixture", "--dir", "/workspace", "--", "synthetic"}, "Labels": map[string]string{"io.vibe.managed": "1", "io.vibe.intent": i.ID, "io.vibe.run": i.RunID, "io.vibe.workspace": i.Workspace, "io.vibe.stage": l.StagePath(i.ID)}}, "HostConfig": map[string]any{"NetworkMode": "none", "ReadonlyRootfs": true, "Privileged": false, "RestartPolicy": map[string]string{"Name": "no"}, "CapAdd": []string{}, "CapDrop": []string{"CAP_CHOWN", "CAP_DAC_OVERRIDE", "CAP_FOWNER", "CAP_FSETID", "CAP_KILL", "CAP_NET_BIND_SERVICE", "CAP_SETFCAP", "CAP_SETGID", "CAP_SETPCAP", "CAP_SETUID", "CAP_SYS_CHROOT"}, "SecurityOpt": []string{"no-new-privileges"}, "PidMode": "private", "IpcMode": "shareable", "UtsMode": "private", "PublishAllPorts": false, "PortBindings": map[string]any{}}, "NetworkSettings": map[string]any{"Networks": map[string]any{"none": map[string]any{}}}}}
		b, e := json.Marshal(obj)
		if e != nil {
			t.Fatal(e)
		}
		name := "created-state"
		switch s {
		case "exited":
			name = "stopped"
		case "running":
			name = "running-state"
		}
		write(t, filepath.Join(d, name), string(b))
	}
	return l, i, lease, d, root
}

func TestPinnedOpenCodeStageRejectedBeforeContainerCreate(t *testing.T) {
	l, i, lease, root := fakeLauncherForImage(t, podmanruntime.OpenCodeM2ImageID)
	ctx := recovery.ObserveTransitions(context.Background(), func(name string) {
		if name == "after.export" {
			if err := os.Mkdir(filepath.Join(l.StagePath(i.ID), ".opencode"), 0700); err != nil {
				t.Fatal(err)
			}
		}
	})
	if _, err := l.Launch(ctx, i, lease, launchConfig()); err == nil {
		t.Fatal("hostile project plugin stage launched")
	}
	if _, err := os.Stat(filepath.Join(root, "create-entered")); !os.IsNotExist(err) {
		t.Fatalf("Podman create was submitted: %v", err)
	}
	if _, err := os.Stat(filepath.Join(l.StagePath(i.ID), ".opencode")); err != nil {
		t.Fatalf("rejected project files were not preserved: %v", err)
	}
}

func TestOfflineLauncher(t *testing.T) {
	l, i, lease, d := fakeLauncher(t)
	var launch enginebridge.Launcher = l.Launch
	out, err := launch(context.Background(), i, lease, launchConfig())
	if err != nil || out.SessionID != "fixture" || len(out.OutputHash) != 64 {
		t.Fatalf("out=%+v err=%v", out, err)
	}
	outputPath := l.OutputPath(i.ID)
	if strings.HasPrefix(outputPath, l.StagePath(i.ID)+string(filepath.Separator)) {
		t.Fatal("trusted output stored inside agent mount")
	}
	output, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(output)
	if hex.EncodeToString(digest[:]) != out.OutputHash {
		t.Fatal("durable output differs from launch hash")
	}
	db, err := storage.Open(filepath.Join(filepath.Dir(i.Workspace), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	effects, err := db.ListExecutionEffects(context.Background(), i.ID)
	if err != nil || len(effects) != 6 || effects[0].Kind != "checkpoint" || effects[1].Kind != "container" || effects[1].Identity != id || effects[2].Kind != "output" || effects[2].Identity != out.OutputHash || effects[3].Kind != "runtime" || effects[3].State != "observed" || effects[3].Identity != id || effects[4].Kind != "runtime" || effects[4].State != "observed" || effects[4].Resource != "start:"+id || effects[4].Identity != id || effects[5].Kind != "staging" || effects[5].Identity != i.CheckpointCommit {
		t.Fatalf("durable effect identities: %+v %v", effects, err)
	}
	b, err := os.ReadFile(filepath.Join(l.StagePath(i.ID), "app.txt"))
	if err != nil || string(b) != "baseline\n" {
		t.Fatal(err, string(b))
	}
	if _, err := os.Stat(filepath.Join(l.StagePath(i.ID), ".git")); !os.IsNotExist(err) {
		t.Fatal("Git metadata present")
	}
	calls, err := os.ReadFile(filepath.Join(d, "calls"))
	if err != nil {
		t.Fatal(err)
	}
	for _, flag := range []string{"--network=none", "--pull=never", "--restart=no", "--read-only", "--http-proxy=false", "--image-volume=ignore", "--cap-drop=ALL", "--timeout=10", "start --attach " + id} {
		if !strings.Contains(string(calls), flag) {
			t.Fatal(flag)
		}
	}
	if _, err := launch(context.Background(), i, lease, launchConfig()); err == nil {
		t.Fatal("replay allowed")
	}
}

func TestOfflineLauncherRejectsQuarantineBeforeStage(t *testing.T) {
	l, i, lease, d := fakeLauncher(t)
	db, err := storage.Open(filepath.Join(filepath.Dir(i.Workspace), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := db.QuarantineExecution(context.Background(), i.ID, "uncertain_remote_create"); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Launch(context.Background(), i, lease, launchConfig()); err == nil {
		t.Fatal("launch admitted under persistent quarantine")
	}
	if _, err := os.Lstat(l.StagePath(i.ID)); !os.IsNotExist(err) {
		t.Fatalf("stage created under quarantine: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(d, "created")); !os.IsNotExist(err) {
		t.Fatalf("container created under quarantine: %v", err)
	}
}

func TestOfflineLauncherRemoteCreateCancellationQuarantines(t *testing.T) {
	l, i, lease, d := fakeLauncher(t)
	write(t, filepath.Join(d, "delay-create"), "1")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := l.Launch(ctx, i, lease, launchConfig())
		done <- err
	}()
	deadline := time.After(30 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(d, "create-entered")); err == nil {
			break
		}
		select {
		case err := <-done:
			t.Fatalf("launcher returned before remote create: %v", err)
		case <-deadline:
			t.Fatal("remote create not reached")
		case <-time.After(10 * time.Millisecond):
		}
	}
	cancel()
	if err := <-done; err == nil {
		t.Fatal("delayed remote create accepted")
	}
	db, err := storage.Open(filepath.Join(filepath.Dir(i.Workspace), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	incidents, err := db.UnresolvedExecutionIncidents(context.Background())
	if err != nil || len(incidents) != 1 || incidents[0].IntentID != i.ID {
		t.Fatalf("uncertain remote effect not quarantined: %+v %v", incidents, err)
	}
	if _, err := db.PrepareExecutionIntent(context.Background(), "next", "run", i.Workspace); !errors.Is(err, storage.ErrExecutionQuarantined) {
		t.Fatalf("new admission after uncertain create: %v", err)
	}
}

func TestOfflineLauncherFailures(t *testing.T) {
	for _, scenario := range []string{"fail", "malformed", "mixed", "overflow", "badexit", "unauthorized", "environment", "checkpoint", "output-limit"} {
		t.Run(scenario, func(t *testing.T) {
			l, i, lease, d := fakeLauncher(t)
			cfg := launchConfig()
			switch scenario {
			case "unauthorized":
				i.Phase = "prepared"
			case "environment":
				cfg.Env = []string{"SECRET=synthetic"}
			case "checkpoint":
				i.CheckpointRef = "wrong"
			case "output-limit":
				cfg.MaxOutputBytes = -1
			default:
				write(t, filepath.Join(d, scenario), "")
			}
			out, err := l.Launch(context.Background(), i, lease, cfg)
			if err == nil || out.SessionID != "" {
				t.Fatalf("out=%+v err=%v", out, err)
			}
		})
	}
}

func TestOfflineLauncherNonZeroExitContainedWithDiagnostic(t *testing.T) {
	l, i, lease, d := fakeLauncher(t)
	write(t, filepath.Join(d, "fail"), "")
	out, err := l.Launch(context.Background(), i, lease, launchConfig())
	if err == nil || out.SessionID != "" {
		t.Fatalf("non-zero worker exit accepted: out=%+v err=%v", out, err)
	}
	if !podmanruntime.IsContainedFailure(err) || !strings.Contains(err.Error(), "attach failed") {
		t.Fatalf("non-zero terminated worker not contained: %v", err)
	}
	raw, readErr := os.ReadFile(l.OutputPath(i.ID))
	if readErr != nil || !strings.Contains(string(raw), "gateway denied") {
		t.Fatalf("diagnostic stdout not preserved: %q %v", raw, readErr)
	}
	digest := sha256.Sum256(raw)
	hash := hex.EncodeToString(digest[:])
	db, dbErr := storage.Open(filepath.Join(filepath.Dir(i.Workspace), "state.db"), nil)
	if dbErr != nil {
		t.Fatal(dbErr)
	}
	defer func() { _ = db.Close() }()
	effects, effectsErr := db.ListExecutionEffects(context.Background(), i.ID)
	if effectsErr != nil {
		t.Fatal(effectsErr)
	}
	foundOutput, foundStart := false, false
	for _, e := range effects {
		if e.Kind == "output" && e.State == "observed" && e.Resource == l.OutputPath(i.ID) && e.Identity == hash {
			foundOutput = true
		}
		if e.Kind == "runtime" && e.Resource == "start:"+id && e.State == "observed" && e.Identity == id {
			foundStart = true
		}
	}
	if !foundOutput || !foundStart {
		t.Fatalf("contained output/start effect missing: output=%v start=%v %+v", foundOutput, foundStart, effects)
	}
	incidents, incErr := db.UnresolvedExecutionIncidents(context.Background())
	if incErr != nil || len(incidents) != 0 {
		t.Fatalf("contained exit opened quarantine: %+v %v", incidents, incErr)
	}
}

func TestOfflineLauncherConfiguration(t *testing.T) {
	r, err := podmanruntime.New("/bin/false", "dedicated", 15*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := podmanruntime.NewOfflineLauncher(r, &testLedger{}, t.TempDir(), "alpine:latest", workspace.BaselineLimits{}); err == nil {
		t.Fatal("mutable image accepted")
	}
}

func TestOfflineLauncherRejectsUnexpectedMount(t *testing.T) {
	l, i, lease, d := fakeLauncher(t)
	p := filepath.Join(d, "created-state")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	write(t, p, strings.Replace(string(b), `"Destination":"/workspace"`, `"Destination":"/unsafe"`, 1))
	if _, err := l.Launch(context.Background(), i, lease, launchConfig()); err == nil {
		t.Fatal("unexpected mount accepted")
	}
	b, err = os.ReadFile(filepath.Join(d, "calls"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "start --attach") {
		t.Fatal("started unsafe container")
	}
}

// I117: through the real launcher path, the observed runtime identity for a
// started container is the container id the create step returned - the same
// id embedded in the effect resource - so a foreign identity cannot be
// recorded by this caller.
func TestLauncherObservesRuntimeIdentityFromCreatedContainer(t *testing.T) {
	l, i, lease, _, root := fakeLauncherWithRoot(t, "sha256:"+id)
	out, err := l.Launch(context.Background(), i, lease, launchConfig())
	if err != nil || out.SessionID != "fixture" {
		t.Fatalf("launch: %+v %v", out, err)
	}
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	rows, err := db.QueryContext(context.Background(), `SELECT resource, identity FROM execution_effects WHERE intent_id=? AND kind='runtime' AND resource LIKE 'start:%'`, i.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	seen := 0
	for rows.Next() {
		var resource, identity string
		if err := rows.Scan(&resource, &identity); err != nil {
			t.Fatal(err)
		}
		seen++
		if got := strings.TrimPrefix(resource, "start:"); got != identity || len(identity) != 64 {
			t.Fatalf("runtime observation %q binds identity %q", resource, identity)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if seen == 0 {
		t.Fatal("no started-container observation recorded")
	}
}

func TestOfflineLauncherInvalidStreamPreservesDiagnosticWithoutQuarantine(t *testing.T) {
	for _, scenario := range []string{"malformed", "mixed"} {
		t.Run(scenario, func(t *testing.T) {
			l, i, lease, d := fakeLauncher(t)
			write(t, filepath.Join(d, scenario), "")
			out, err := l.Launch(context.Background(), i, lease, launchConfig())
			if err == nil || out.SessionID != "" {
				t.Fatalf("invalid stream accepted: out=%+v err=%v", out, err)
			}
			if !podmanruntime.IsContainedFailure(err) || !strings.Contains(err.Error(), "invalid event stream") {
				t.Fatalf("invalid stream not contained: %v", err)
			}
			if errors.Unwrap(err) == nil {
				t.Fatal("contained failure lost its underlying cause")
			}
			raw, readErr := os.ReadFile(l.OutputPath(i.ID))
			if readErr != nil || len(raw) == 0 {
				t.Fatalf("diagnostic stdout not preserved: %q %v", raw, readErr)
			}
			digest := sha256.Sum256(raw)
			hash := hex.EncodeToString(digest[:])
			db, dbErr := storage.Open(filepath.Join(filepath.Dir(i.Workspace), "state.db"), nil)
			if dbErr != nil {
				t.Fatal(dbErr)
			}
			defer func() { _ = db.Close() }()
			effects, effectsErr := db.ListExecutionEffects(context.Background(), i.ID)
			if effectsErr != nil {
				t.Fatal(effectsErr)
			}
			foundOutput := false
			for _, effect := range effects {
				if effect.Kind == "output" && effect.State == "observed" && effect.Resource == l.OutputPath(i.ID) && effect.Identity == hash {
					foundOutput = true
				}
			}
			if !foundOutput {
				t.Fatalf("diagnostic output effect missing: %+v", effects)
			}
			incidents, incErr := db.UnresolvedExecutionIncidents(context.Background())
			if incErr != nil || len(incidents) != 0 {
				t.Fatalf("contained stream failure opened quarantine: %+v %v", incidents, incErr)
			}
		})
	}
}

// I156/R17: the real R17 worker stream exited 0 with a last step_finish
// reason "tool-calls" after an auto-rejected external-directory permission.
// Containment must remain fail-closed and preserve the raw diagnostic output,
// while naming the precise cause instead of only "invalid event stream".
func TestOfflineLauncherR17ExitZeroLastStepToolCallsContainedWithDiagnostic(t *testing.T) {
	stream, err := os.ReadFile(filepath.Join("testdata", "r17-s01-worker-stream.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(stream)
	const wantHash = "06dc54c8b5cd4ab92a868b860ee5bb6db87a414f9569a06163308057e4482cc7"
	if hex.EncodeToString(sum[:]) != wantHash {
		t.Fatalf("R17 stream digest = %x, want %s", sum, wantHash)
	}
	l, i, lease, d := fakeLauncher(t)
	if err := os.WriteFile(filepath.Join(d, "r17stream"), stream, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := launchConfig()
	cfg.MaxOutputBytes = 1 << 20
	out, err := l.Launch(context.Background(), i, lease, cfg)
	if err == nil || out.SessionID != "" {
		t.Fatalf("exit 0 last step tool-calls accepted: out=%+v err=%v", out, err)
	}
	if !podmanruntime.IsContainedFailure(err) {
		t.Fatalf("R17 stream failure was not contained: %v", err)
	}
	message := err.Error()
	for _, want := range []string{
		"offline launcher: invalid event stream",
		"exit 0 with last step tool-calls",
		`opencode: incomplete run (terminal="tool-calls", malformed=0)`,
		"permission requested: external_directory",
	} {
		if !strings.Contains(message, want) {
			t.Fatalf("failure diagnostic %q missing %q", message, want)
		}
	}
	raw, readErr := os.ReadFile(l.OutputPath(i.ID))
	if readErr != nil || string(raw) != string(stream) {
		t.Fatalf("R17 diagnostic stdout not preserved exactly: bytes=%d err=%v", len(raw), readErr)
	}
	db, dbErr := storage.Open(filepath.Join(filepath.Dir(i.Workspace), "state.db"), nil)
	if dbErr != nil {
		t.Fatal(dbErr)
	}
	defer func() { _ = db.Close() }()
	effects, effectsErr := db.ListExecutionEffects(context.Background(), i.ID)
	if effectsErr != nil {
		t.Fatal(effectsErr)
	}
	foundOutput := false
	for _, effect := range effects {
		if effect.Kind == "output" && effect.State == "observed" && effect.Resource == l.OutputPath(i.ID) && effect.Identity == wantHash {
			foundOutput = true
		}
	}
	if !foundOutput {
		t.Fatalf("R17 diagnostic output effect missing: %+v", effects)
	}
	incidents, incErr := db.UnresolvedExecutionIncidents(context.Background())
	if incErr != nil || len(incidents) != 0 {
		t.Fatalf("contained R17 stream failure opened quarantine: %+v %v", incidents, incErr)
	}
}

func TestOfflineLauncherAttachFailureWithActiveWorkerQuarantines(t *testing.T) {
	l, i, lease, d := fakeLauncher(t)
	write(t, filepath.Join(d, "failactive"), "")
	_, err := l.Launch(context.Background(), i, lease, launchConfig())
	if err == nil || !strings.Contains(err.Error(), "attach failed") {
		t.Fatalf("attach failure missing: %v", err)
	}
	if podmanruntime.IsContainedFailure(err) {
		t.Fatalf("active worker attach failure was contained: %v", err)
	}
	db, err := storage.Open(filepath.Join(filepath.Dir(i.Workspace), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	incidents, err := db.UnresolvedExecutionIncidents(context.Background())
	if err != nil || len(incidents) != 1 || incidents[0].IntentID != i.ID || incidents[0].Code != "launch_uncertain" {
		t.Fatalf("active attach failure did not open launch_uncertain: %+v %v", incidents, err)
	}
	if _, err := db.PrepareExecutionIntent(context.Background(), "next", "run", i.Workspace); !errors.Is(err, storage.ErrExecutionQuarantined) {
		t.Fatalf("admission after active attach failure: %v", err)
	}
}

func TestR19WorkerLengthEvidence(t *testing.T) {
	const end = `{"type":"step_finish","sessionID":"fixture","part":{"reason":"length","tokens":{"reasoning":8192,"output":0}}}` + "\n"
	for _, tc := range []struct {
		name, stream string
		length       bool
	}{
		{"length", end, true},
		{"intermediate-stop", strings.Replace(end, "length", "stop", 1) + end, true},
		{"mixed", strings.Replace(end, "fixture", "other", 1) + end, false},
		{"malformed", "{broken\n" + end, false},
		{"untrusted-text", `{"type":"text","sessionID":"fixture","part":{"text":"last step length"}}` + "\n" + strings.Replace(end, "length", "tool-calls", 1), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l, i, lease, d := fakeLauncher(t)
			write(t, filepath.Join(d, "r17stream"), tc.stream)
			_, err := l.Launch(context.Background(), i, lease, launchConfig())
			if !podmanruntime.IsContainedFailure(err) || errors.Is(err, podmanruntime.ErrWorkerLength) != tc.length {
				t.Fatalf("classification %v", err)
			}
			saved, err := os.ReadFile(l.OutputPath(i.ID))
			if err != nil || string(saved) != tc.stream {
				t.Fatal("missing preserved output", err)
			}
		})
	}
}
