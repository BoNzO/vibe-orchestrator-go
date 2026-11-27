package offline_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/admission"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/offline"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

const liveImageID = "sha256:4e274d34fd8019cce58bf0812eec34500f0a1bfa1dd175a56275614eb250e415"

// The fixture image emits a deterministic OpenCode event stream and modifies
// app.txt in the isolated mount. No model service or network is involved.
func TestLivePipelineTwoSequentialRuns(t *testing.T) {
	if os.Getenv("VIBE_PODMAN_LIVE_CONNECTION") == "" || os.Getenv("VIBE_PODMAN_OFFLINE_IMAGE_ID") == "" {
		t.Skip("explicit dedicated rootless domain and pinned image required")
	}
	if os.Getenv("VIBE_PODMAN_LIVE_CONNECTION") != "podman-machine-default" || os.Getenv("VIBE_PODMAN_OFFLINE_IMAGE_ID") != liveImageID {
		t.Fatal("live test configuration differs from owner authorization")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	connection := os.Getenv("VIBE_PODMAN_LIVE_CONNECTION")
	command := func(args ...string) string {
		t.Helper()
		c := exec.CommandContext(ctx, "podman", append([]string{"--connection", connection}, args...)...)
		b, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("podman %s: %v: %s", args[0], err, b)
		}
		return strings.TrimSpace(string(b))
	}
	imageID := command("image", "inspect", "--format", "{{.Id}}", "localhost/vibe-m164b-fixture:1")
	if !strings.HasPrefix(imageID, "sha256:") {
		imageID = "sha256:" + imageID
	}
	if command("info", "--format", "{{.Host.Security.Rootless}}") != "true" || command("ps", "--all", "--quiet", "--no-trunc", "--sync") != "" || imageID != liveImageID {
		t.Fatal("live Podman rootless, empty inventory or image identity precondition failed")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	temp, err := os.MkdirTemp(home, "vibe-m1-pipeline-")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("live fixture: %s", temp)
	root, err := filepath.EvalSymlinks(temp)
	if err != nil {
		t.Fatal(err)
	}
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
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run", "created", "hash", "prd.md"); err != nil {
		t.Fatal(err)
	}
	binary, err := exec.LookPath("podman")
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := podmanruntime.New(binary, connection, 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	launcher, err := podmanruntime.NewOfflineLauncher(runtime, sqlitejournal.Journal{DB: db}, stages, liveImageID, workspace.BaselineLimits{MaxFiles: 10, MaxFileBytes: 1024, MaxTotalBytes: 10240})
	if err != nil {
		t.Fatal(err)
	}
	p, err := offline.New(control, records, proofs, db, runtime, launcher, workspace.CandidateLimits{MaxChanges: 1, MaxFileBytes: 1024, MaxTotalBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"first", "second"} {
		cfg := opencode.RunConfig{Agent: "build", Model: "offline/fixture", Message: "synthetic", Timeout: 30 * time.Second, MaxOutputBytes: 4096}
		out, result, err := p.Execute(ctx, admission.Request{IntentID: id, RunID: "run", Workspace: source, Baseline: base}, cfg, []workspace.CandidateChange{{Path: "app.txt"}}, "")
		if err != nil {
			t.Fatalf("live pipeline %s: %v", id, err)
		}
		if out.Result.Text() != "M164B_OFFLINE_OK" || result.CandidateCommit == "" || result.OutputHash != out.OutputHash || git("status", "--porcelain") != "" || git("rev-parse", "HEAD") != base {
			t.Fatalf("live pipeline %s result or canonical checkout inconsistent", id)
		}
		intent, err := db.GetExecutionIntent(ctx, id)
		if err != nil || intent.Outcome != "completed" {
			t.Fatalf("live pipeline %s not completed: %+v %v", id, intent, err)
		}
		t.Logf("%s candidate=%s evidence=%s output=%s", id, result.CandidateCommit, result.Evidence, result.OutputHash)
	}
	// Remove only the two containers independently identified by this fixture's
	// observed ledger rows, after both executions and evidence verification.
	for _, id := range []string{"first", "second"} {
		effects, err := db.ListExecutionEffects(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		for _, effect := range effects {
			if effect.Kind != "container" {
				continue
			}
			if effect.State != "observed" || len(effect.Identity) != 64 || command("inspect", "--format", `{{index .Config.Labels "io.vibe.intent"}}`, effect.Identity) != id {
				t.Fatal("owned container identity could not be verified")
			}
			command("rm", effect.Identity)
		}
	}
	if command("ps", "--all", "--quiet", "--no-trunc", "--sync") != "" {
		t.Fatal("fixture containers remained")
	}
}
