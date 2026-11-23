package orchestrator

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/fsx"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func deleteTestDB(t *testing.T) *storage.DB {
	t.Helper()
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	return db
}

func seedDeleteRun(t *testing.T, db *storage.DB, runID string) {
	t.Helper()
	err := db.Transact(context.Background(), func(ctx context.Context, conn storage.Conn) error {
		return db.CreateRun(ctx, conn, runID, "blocked", "hash", ".vibe/runs/"+runID+"/prd.md")
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestDeleteRunRemovesRowAndArtifacts pins the hard-delete contract: the
// row is gone, only this run's artifact dir is gone, the worktree and
// sibling runs are untouched.
func TestDeleteRunRemovesRowAndArtifacts(t *testing.T) {
	t.Parallel()
	ws := t.TempDir()
	db := deleteTestDB(t)
	seedDeleteRun(t, db, "run-x")
	seedDeleteRun(t, db, "run-y")
	for _, id := range []string{"run-x", "run-y"} {
		dir, err := fsx.RunDir(ws, id)
		if err != nil {
			t.Fatal(err)
		}
		if err := fsx.WriteFileAtomic(filepath.Join(dir, "prd.md"), []byte("# "+id), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	worktree := filepath.Join(ws, "code.go")
	if err := os.WriteFile(worktree, []byte("package main"), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := DeleteRun(context.Background(), db, DeleteRunRequest{RunID: "run-x", Workspace: ws})
	if err != nil {
		t.Fatal(err)
	}
	if res.RunID != "run-x" || res.Status != "blocked" || !res.ArtifactsRemoved || res.ArtifactsWarning != "" {
		t.Fatalf("unexpected result: %+v", res)
	}
	err = db.Transact(context.Background(), func(ctx context.Context, conn storage.Conn) error {
		if _, err := db.GetRun(ctx, conn, "run-x"); !errors.Is(err, storage.ErrNotFound) {
			t.Fatalf("run-x must be gone: %v", err)
		}
		if _, err := db.GetRun(ctx, conn, "run-y"); err != nil {
			t.Fatalf("run-y must survive: %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(ws, ".vibe", "runs", "run-x")); !os.IsNotExist(err) {
		t.Fatalf("run-x dir must be gone: %v", err)
	}
	for _, p := range []string{filepath.Join(ws, ".vibe", "runs", "run-y", "prd.md"), worktree} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("must survive deletion: %s: %v", p, err)
		}
	}
}

func TestDeleteRunUnknown(t *testing.T) {
	t.Parallel()
	db := deleteTestDB(t)
	if _, err := DeleteRun(context.Background(), db, DeleteRunRequest{RunID: "nope", Workspace: t.TempDir()}); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("unknown run: %v", err)
	}
	if _, err := DeleteRun(context.Background(), db, DeleteRunRequest{RunID: "", Workspace: t.TempDir()}); err == nil {
		t.Fatal("empty run id must fail")
	}
}

// TestDeleteRunRefusesBusyEngine pins the guard: an engine holding the
// run lock in another process blocks deletion, and nothing is removed.
func TestDeleteRunRefusesBusyEngine(t *testing.T) {
	if os.Getenv("VIBE_DELETE_HELPER") == "1" {
		dir := os.Getenv("VIBE_DELETE_DIR")
		id := os.Getenv("VIBE_DELETE_RUN")
		if dir == "" || id == "" {
			os.Exit(2)
		}
		unlock, err := acquireRunLock(dir, id)
		if err != nil {
			os.Exit(2)
		}
		defer unlock()
		if err := os.WriteFile(filepath.Join(dir, "ready"), []byte("held"), 0o600); err != nil {
			os.Exit(2)
		}
		time.Sleep(60 * time.Second)
		os.Exit(0)
	}
	t.Parallel()
	ws := t.TempDir()
	db := deleteTestDB(t)
	seedDeleteRun(t, db, "run-busy")
	runDir, err := fsx.ResolveRunDir(ws, "run-busy")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(runDir, 0o700); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=TestDeleteRunRefusesBusyEngine")
	cmd.Env = append(os.Environ(),
		"VIBE_DELETE_HELPER=1",
		"VIBE_DELETE_DIR="+runDir,
		"VIBE_DELETE_RUN=run-busy")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()
	deadline := time.Now().Add(30 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(runDir, "ready")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("helper did not take the lock in time")
		}
		time.Sleep(50 * time.Millisecond)
	}
	if _, err := DeleteRun(context.Background(), db, DeleteRunRequest{RunID: "run-busy", Workspace: ws}); !errors.Is(err, ErrRunBusy) {
		t.Fatalf("busy run must be refused with ErrRunBusy: %v", err)
	}
	err = db.Transact(context.Background(), func(ctx context.Context, conn storage.Conn) error {
		if _, err := db.GetRun(ctx, conn, "run-busy"); err != nil {
			t.Fatalf("busy run must survive: %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
