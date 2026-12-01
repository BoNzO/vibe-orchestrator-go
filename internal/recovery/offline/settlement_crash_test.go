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
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

func TestKilledAfterSettlementBeforeBinding(t *testing.T) {
	ctx := context.Background()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"source", "control", "stages", "stages/.outputs", "records", "proofs"} {
		if err := os.Mkdir(filepath.Join(root, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	source := filepath.Join(root, "source")
	git := func(args ...string) string {
		t.Helper()
		b, err := exec.Command("git", append([]string{"-C", source}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %s: %v", args, b, err)
		}
		return strings.TrimSpace(string(b))
	}
	git("init", "-q")
	if err := os.WriteFile(filepath.Join(source, "app.txt"), []byte("baseline\n"), 0600); err != nil {
		t.Fatal(err)
	}
	git("add", "app.txt")
	git("-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "base")
	base := git("rev-parse", "HEAD")
	dbPath := filepath.Join(root, "state.db")
	db, err := storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestAfterSettlementChild$")
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "VIBE_SETTLEMENT_CRASH_ROOT=" + root, "VIBE_SETTLEMENT_CRASH_BASE=" + base}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	marker := filepath.Join(root, "settled")
	deadline := time.Now().Add(60 * time.Second)
	for {
		if _, err := os.Stat(marker); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("child did not reach post-settlement seam")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err == nil {
		t.Fatal("child was not killed")
	}
	db, err = storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	i, err := db.GetExecutionIntent(ctx, "crash-window")
	if err != nil || i.Phase != "settled" || i.Outcome != "reconciled" {
		t.Fatalf("settlement not durable: %+v %v", i, err)
	}
	if _, err := db.GetExecutionResult(ctx, "crash-window"); err == nil {
		t.Fatal("result bound before crash seam")
	}
	p := settlementCrashPipeline(t, root, db)
	r, err := p.RecoverResult(ctx, "crash-window", "")
	if err != nil || r.CandidateCommit == "" || r.OutputHash == "" {
		t.Fatalf("post-crash recovery: %+v %v", r, err)
	}
	if _, err := p.RecoverResult(ctx, "crash-window", ""); err != nil {
		t.Fatalf("idempotent recovery: %v", err)
	}
	if git("rev-parse", "HEAD") != base || git("status", "--porcelain") != "" {
		t.Fatal("canonical checkout changed")
	}
}

func TestAfterSettlementChild(t *testing.T) {
	root := os.Getenv("VIBE_SETTLEMENT_CRASH_ROOT")
	if root == "" {
		t.Skip("subprocess helper")
	}
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	p := settlementCrashPipeline(t, root, db)
	_, err = p.ExecuteSettled(context.Background(), admission.Request{IntentID: "crash-window", RunID: "run", Workspace: filepath.Join(root, "source"), Baseline: os.Getenv("VIBE_SETTLEMENT_CRASH_BASE")}, opencode.RunConfig{}, []workspace.CandidateChange{{Path: "app.txt"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "settled"), []byte("ready"), 0600); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Hour)
}

func settlementCrashPipeline(t *testing.T, root string, db *storage.DB) *offline.Pipeline {
	t.Helper()
	p, err := offline.New(filepath.Join(root, "control"), filepath.Join(root, "records"), filepath.Join(root, "proofs"), db, idleRuntime{}, fixtureLauncher{root: filepath.Join(root, "stages"), j: sqlitejournal.Journal{DB: db}}, workspace.CandidateLimits{MaxChanges: 1, MaxFileBytes: 1024, MaxTotalBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	return p
}
