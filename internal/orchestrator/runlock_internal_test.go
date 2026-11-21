package orchestrator

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/clock"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// TestAcquireRunLockReentrantSameProcess verifies the lock is
// re-entrant for the serial engine (Loop -> replan -> RequestReplan):
// the same process may hold the same run lock multiple times, each
// unlock releasing one hold.
func TestAcquireRunLockReentrantSameProcess(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	unlock1, err := acquireRunLock(dir, "r1")
	if err != nil {
		t.Fatal(err)
	}
	unlock2, err := acquireRunLock(dir, "r1")
	if err != nil {
		t.Fatalf("same-process re-acquire must succeed: %v", err)
	}
	unlock1()
	if !runLockBusy(dir) {
		t.Fatal("one remaining hold must still lock the file")
	}
	unlock2()
	if runLockBusy(dir) {
		t.Fatal("released lock must be free")
	}
	if runLockBusy(t.TempDir()) {
		t.Fatal("missing lock file means no engine ran")
	}
}

// runLockBusy probes the OS lock the way recovery does: open, try to
// take it, release on success. A separate open is a separate file
// description, so it conflicts with a lock this process still holds.
func runLockBusy(dir string) bool {
	f, err := os.OpenFile(filepath.Join(dir, lockFileName), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()
	if err := tryLockFile(f); err != nil {
		return lockErrBusy(err)
	}
	_ = unlockFile(f)
	return false
}

// TestAcquireRunLockExclusiveAcrossProcesses spawns a helper holding the
// lock and requires the parent's acquire to fail closed. Symbolic links
// would fork the state; the helper uses the same run dir.
func TestAcquireRunLockExclusiveAcrossProcesses(t *testing.T) {
	if os.Getenv("VIBE_LOCK_HELPER") == "1" {
		dir := os.Getenv("VIBE_LOCK_DIR")
		if dir == "" {
			os.Exit(2)
		}
		unlock, err := acquireRunLock(dir, "r1")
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
	dir := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=TestAcquireRunLockExclusiveAcrossProcesses")
	cmd.Env = append(os.Environ(), "VIBE_LOCK_HELPER=1", "VIBE_LOCK_DIR="+dir)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()
	ready := filepath.Join(dir, "ready")
	deadline := time.Now().Add(30 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("helper did not take the lock in time")
		}
		time.Sleep(50 * time.Millisecond)
	}
	if _, err := acquireRunLock(dir, "r1"); !errors.Is(err, errEngineLocked) {
		t.Fatalf("second engine must be refused: %v", err)
	}
	if !runLockBusy(dir) {
		t.Fatal("recover must see the live engine's lock as held")
	}
}

// TestRecoverRunAcquiresAndReleasesLock pins I12: recovery runs under
// the run lock instead of merely probing it. The lock file left behind
// proves the lock was held; a free probe proves it was released.
func TestRecoverRunAcquiresAndReleasesLock(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"),
		clock.Fixed{T: time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateRun(ctx, conn, "run-1", "paused", "h", "p")
	}); err != nil {
		t.Fatal(err)
	}
	runDir := t.TempDir()
	if err := RecoverRun(ctx, db, "run-1", runDir, "eng-2", "owner", "corr"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(runDir, lockFileName)); err != nil {
		t.Fatalf("recovery must hold the run lock while it runs: %v", err)
	}
	if runLockBusy(runDir) {
		t.Fatal("recovery must release the run lock when done")
	}
}
