package podmanruntime_test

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

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// TestLivePodman requires an explicitly selected empty rootless connection.
// It never removes anything except the single container it creates.
func TestLivePodman(t *testing.T) { testLivePodmanStop(t, "") }

func TestLiveRuntimeStopCrash(t *testing.T) {
	for _, phase := range []string{"before.runtime.stop", "after.runtime.stop"} {
		t.Run(phase, func(t *testing.T) { testLivePodmanStop(t, phase) })
	}
}

func testLivePodmanStop(t *testing.T, crashPhase string) {
	connection := os.Getenv("VIBE_PODMAN_LIVE_CONNECTION")
	if connection == "" {
		t.Skip("explicit empty rootless Podman connection required")
	}
	binary, err := exec.LookPath("podman")
	if err != nil {
		t.Fatal(err)
	}
	r, err := podmanruntime.New(binary, connection, 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	command := func(ctx context.Context, args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, binary, append([]string{"--connection", connection}, args...)...)
		b, err := cmd.CombinedOutput()
		return strings.TrimSpace(string(b)), err
	}
	// Refuse to create anything in a domain containing other containers.
	output, err := command(ctx, "ps", "--all", "--quiet", "--no-trunc", "--sync")
	if err != nil || output != "" {
		t.Fatalf("connection not confirmed empty: %s %v", output, err)
	}
	workers(t, r, 0)
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	root, err := os.MkdirTemp(home, "vibe-m16b-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if crashPhase != "" || t.Failed() {
			return
		}
		if err := os.RemoveAll(root); err != nil {
			t.Error(err)
		}
	})
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "workspace")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	image := os.Getenv("VIBE_PODMAN_OFFLINE_IMAGE_ID")
	if connection != "podman-machine-default" || image != "sha256:4e274d34fd8019cce58bf0812eec34500f0a1bfa1dd175a56275614eb250e415" {
		t.Fatal("configuration differs from owner authorization")
	}
	got, err := command(ctx, "image", "inspect", "--format", "{{.Id}}", "localhost/vibe-m164b-fixture:1")
	if err != nil || strings.TrimPrefix(got, "sha256:") != strings.TrimPrefix(image, "sha256:") {
		t.Fatal("image mismatch")
	}
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "live-run", "created", "hash", "prd.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, "live-intent", "live-run", dir); err != nil {
		t.Fatal(err)
	}
	r = r.WithLedger(sqlitejournal.Journal{DB: db})
	cid, err := command(ctx, "run", "-d", "--pull=never", "--restart=always", "--network=none", "--cap-drop=ALL", "--security-opt=no-new-privileges", "--read-only", "--memory=128m", "--pids-limit=32", "--label=io.vibe.managed=1", "--label=io.vibe.intent=live-intent", "--label=io.vibe.run=live-run", "--label=io.vibe.workspace="+dir, "-v", dir+":/data:rw", "--entrypoint=sh", image, "-c", `trap '' TERM; (trap '' TERM; while :; do echo tick >> /data/heartbeat; sleep 1; done) & wait`)
	if err != nil {
		t.Fatalf("create fixture: %s %v", cid, err)
	}
	// Never pass a malformed ID to cleanup.
	if len(cid) != 64 || strings.Trim(cid, "0123456789abcdef") != "" {
		t.Fatal("invalid created container ID")
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if out, err := command(cleanup, "rm", "-f", cid); err != nil {
			t.Errorf("cleanup %s: %s %v", cid, out, err)
		}
	})
	beat := filepath.Join(dir, "heartbeat")
	deadline := time.Now().Add(15 * time.Second)
	for {
		b, err := os.ReadFile(beat)
		if err == nil && strings.Count(string(b), "tick") >= 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("writer heartbeat not observed")
		}
		time.Sleep(250 * time.Millisecond)
	}
	w := workers(t, r, 1)[0]
	if w.ID != cid || w.Workspace != dir || w.RunID != "live-run" || w.IntentID != "live-intent" {
		t.Fatal(w)
	}
	if crashPhase != "" {
		assertLiveStopCrash(t, root, binary, connection, crashPhase, w, db)
		return
	}
	if err := r.Stop(ctx, w); err != nil {
		t.Fatal(err)
	}
	workers(t, r, 0)
	before, err := os.ReadFile(beat)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(3 * time.Second)
	after, err := os.ReadFile(beat)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("heartbeat continued after stop")
	}
	workers(t, r, 0)
	t.Logf("PASS: worker %s stopped, restart disabled, heartbeat stable (%d bytes)", cid, len(after))
}

type stopCrashConfig struct {
	Binary, Connection, Phase string
	Worker                    recovery.Worker
}

func assertLiveStopCrash(t *testing.T, root, binary, connection, phase string, w recovery.Worker, db *storage.DB) {
	t.Helper()
	raw, err := json.Marshal(stopCrashConfig{binary, connection, phase, w})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "controller.json"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	child := exec.Command(os.Args[0], "-test.run=^TestLiveStopController$")
	child.Env = append(os.Environ(), "VIBE_STOP_CRASH_ROOT="+root)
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
	deadline := time.Now().Add(30 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(root, "seam")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			_ = child.Process.Kill()
			_ = child.Wait()
			t.Fatalf("stop seam absent: %s", logs.String())
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err := child.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := child.Wait(); err == nil {
		t.Fatal("controller survived SIGKILL")
	}
	if _, err := (sqlitejournal.Journal{DB: db}).Pending(context.Background()); err == nil {
		t.Fatal("stop without acknowledgement was cleared")
	}
	if _, err := db.PrepareExecutionIntent(context.Background(), "second-writer", "live-run", w.Workspace); err == nil {
		t.Fatal("uncertain stop admitted writer")
	}
	effects, err := db.ListExecutionEffects(context.Background(), "live-intent")
	if err != nil {
		t.Fatal(err)
	}
	pending := false
	for _, e := range effects {
		pending = pending || (e.Kind == "runtime" && e.Resource == "stop:"+w.ID && e.State == "expected")
	}
	if !pending {
		t.Fatal("missing durable stop barrier")
	}
	t.Logf("live SIGKILL %s: persistent containment, no stop replay; preserved %s", phase, root)
}

func TestLiveStopController(t *testing.T) {
	root := os.Getenv("VIBE_STOP_CRASH_ROOT")
	if root == "" {
		t.Skip("subprocess helper")
	}
	raw, err := os.ReadFile(filepath.Join(root, "controller.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cfg stopCrashConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatal(err)
	}
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	runtime, err := podmanruntime.New(cfg.Binary, cfg.Connection, 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	ctx := recovery.ObserveTransitions(context.Background(), func(name string) {
		if name == cfg.Phase {
			if err := os.WriteFile(filepath.Join(root, "seam"), []byte(name), 0600); err != nil {
				panic(err)
			}
			time.Sleep(time.Hour)
		}
	})
	if err := runtime.WithLedger(sqlitejournal.Journal{DB: db}).Stop(ctx, cfg.Worker); err != nil {
		t.Fatal(err)
	}
}
