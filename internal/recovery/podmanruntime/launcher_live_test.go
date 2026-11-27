package podmanruntime_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/discovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// TestLiveOfflineLauncher uses a deliberately synthetic entrypoint, no provider
// and an explicitly selected empty rootless Podman connection. On failure,
// retain the fixture output and container for diagnosis.
func TestLiveOfflineLauncher(t *testing.T) {
	connection := os.Getenv("VIBE_PODMAN_LIVE_CONNECTION")
	image := os.Getenv("VIBE_PODMAN_OFFLINE_IMAGE_ID")
	if connection == "" || image == "" {
		t.Skip("explicit rootless connection and offline fixture image ID required")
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
	command := func(args ...string) (string, error) {
		c := exec.CommandContext(ctx, binary, append([]string{"--connection", connection}, args...)...)
		b, e := c.CombinedOutput()
		return strings.TrimSpace(string(b)), e
	}
	ids, err := command("ps", "--all", "--quiet", "--no-trunc")
	if err != nil || ids != "" {
		t.Fatal("connection not confirmed empty", err)
	}
	workers(t, r, 0)
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp(home, "vibe-m164b-")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("fixture directory: %s", dir)
	t.Cleanup(func() {
		if !t.Failed() {
			if err := os.RemoveAll(dir); err != nil {
				t.Error(err)
			}
		}
	})
	l, i, lease := launchFixtureAt(t, r, image, dir)
	cfg := launchConfig()
	cfg.Timeout = 30 * time.Second
	out, err := l.Launch(ctx, i, lease, cfg)
	if err != nil || out.Result.Text() != "M164B_OFFLINE_OK" {
		t.Fatalf("launch failed: %v", err)
	}
	db, err := storage.Open(filepath.Join(dir, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	effects, err := db.ListExecutionEffects(ctx, i.ID)
	if err != nil || len(effects) != 6 || effects[1].Kind != "container" || len(effects[1].Identity) != 64 || effects[2].Kind != "output" || effects[2].Identity != out.OutputHash || effects[3].Kind != "runtime" || effects[3].State != "observed" || effects[4].Kind != "runtime" || effects[4].State != "observed" || effects[5].Kind != "staging" || effects[5].Identity != i.CheckpointCommit {
		t.Fatalf("durable live effects: %+v %v", effects, err)
	}
	if raw, err := os.ReadFile(l.OutputPath(i.ID)); err != nil || !strings.Contains(string(raw), "M164B_OFFLINE_OK") {
		t.Fatalf("trusted captured output missing: %v", err)
	}
	records := filepath.Join(dir, "effect-records")
	if err := os.Mkdir(records, 0700); err != nil {
		t.Fatal(err)
	}
	discover, err := discovery.New(sqlitejournal.Journal{DB: db}, l, records)
	if err != nil {
		t.Fatal(err)
	}
	inventory, err := discover.Discover(ctx, i)
	if err != nil || len(inventory.Roots) != 1 || inventory.Roots[0] != l.StagePath(i.ID) {
		t.Fatalf("live SQLite/Git/filesystem/Podman discovery: %+v %v", inventory, err)
	}
	again, err := discover.Discover(ctx, i)
	if err != nil || again.Effects != inventory.Effects {
		t.Fatalf("live discovery not idempotent: %+v %v", again, err)
	}
	t.Logf("effect inventory sha256: %s", inventory.Effects)
	b, err := os.ReadFile(filepath.Join(l.StagePath(i.ID), "app.txt"))
	if err != nil || string(b) != "offline modification\n" {
		t.Fatal("isolated modification missing", err)
	}
	b, err = os.ReadFile(filepath.Join(i.Workspace, "app.txt"))
	if err != nil || string(b) != "baseline\n" {
		t.Fatal("canonical checkout changed", err)
	}
	workers(t, r, 0)
	ids, err = command("ps", "--all", "--quiet", "--no-trunc")
	if err != nil || len(ids) != 64 || strings.Trim(ids, "0123456789abcdef") != "" {
		t.Fatal("retained container identity uncertain", err)
	}
	stage, err := command("inspect", "--format", `{{index .Config.Labels "io.vibe.stage"}}`, ids)
	if err != nil || stage != l.StagePath(i.ID) {
		t.Fatal("retained container not owned by fixture", err)
	}
	if _, err := command("rm", ids); err != nil {
		t.Fatal("fixture removal failed", err)
	}
	t.Log("PASS: offline worker stopped, isolated modification preserved, canonical checkout unchanged")
}
