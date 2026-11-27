package offline_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/admission"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

type crashFixtureJournal struct{ sqlitejournal.Journal }

func (crashFixtureJournal) AuditIdle(context.Context, string) error { return nil }

// The child is an actual admitted controller process. The parent kills it
// after the launcher has written an interrupted artifact, then reopens SQLite.
func TestKilledAdmittedControllerPreservesInterruptedWork(t *testing.T) {
	ctx := context.Background()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	source, control := filepath.Join(root, "source"), filepath.Join(root, "control")
	for _, path := range []string{source, control} {
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) string {
		t.Helper()
		b, err := exec.Command("git", append([]string{"-C", source}, args...)...).CombinedOutput()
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
	if err := admission.Execute(ctx, control, sqlitejournal.Journal{DB: db}, idleRuntime{}, admission.Request{IntentID: "bare-bypass", RunID: "run", Workspace: source, Baseline: base}, func(context.Context, recovery.Intent, *workspace.Lease) error { return nil }); err == nil {
		t.Fatal("bare SQLite journal bypassed direct effect discovery")
	}
	if _, err := db.GetExecutionIntent(ctx, "bare-bypass"); err == nil {
		t.Fatal("bare journal prepared an intent before discovery")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestKilledControllerChild$")
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "VIBE_CRASH_FIXTURE=" + root, "VIBE_CRASH_BASE=" + base}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	marker := filepath.Join(root, "ready")
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := os.Stat(marker); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("child never entered admitted launcher")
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
	i, err := db.GetExecutionIntent(ctx, "interrupted")
	if err != nil || i.Phase != "authorized" || i.Outcome != "" {
		t.Fatalf("crashed intent not retained: %+v %v", i, err)
	}
	if raw, err := os.ReadFile(filepath.Join(root, "interrupted.txt")); err != nil || string(raw) != "preserve me\n" {
		t.Fatalf("interrupted work lost: %v", err)
	}
	if err := admission.Execute(ctx, control, sqlitejournal.Journal{DB: db}, idleRuntime{}, admission.Request{IntentID: "next", RunID: "run", Workspace: source, Baseline: base}, func(context.Context, recovery.Intent, *workspace.Lease) error { return nil }); err == nil {
		t.Fatal("new writer admitted after controller crash")
	}
	if git("rev-parse", "HEAD") != base || git("status", "--porcelain") != "" {
		t.Fatal("canonical checkout changed")
	}
}

func TestKilledControllerChild(t *testing.T) {
	root := os.Getenv("VIBE_CRASH_FIXTURE")
	if root == "" {
		t.Skip("subprocess helper")
	}
	ctx := context.Background()
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	j := sqlitejournal.Journal{DB: db}
	err = admission.Execute(ctx, filepath.Join(root, "control"), crashFixtureJournal{j}, idleRuntime{}, admission.Request{IntentID: "interrupted", RunID: "run", Workspace: filepath.Join(root, "source"), Baseline: os.Getenv("VIBE_CRASH_BASE")}, func(context.Context, recovery.Intent, *workspace.Lease) error {
		if err := os.WriteFile(filepath.Join(root, "interrupted.txt"), []byte("preserve me\n"), 0600); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(root, "ready"), []byte("ready"), 0600); err != nil {
			return err
		}
		time.Sleep(time.Hour)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
