package orchestrator

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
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
	if err := checkRunUnlocked(dir, "r1"); !errors.Is(err, errEngineLocked) {
		t.Fatalf("one remaining hold must still block: %v", err)
	}
	unlock2()
	if err := checkRunUnlocked(dir, "r1"); err != nil {
		t.Fatalf("released lock must pass: %v", err)
	}
	if err := checkRunUnlocked(t.TempDir(), "r1"); err != nil {
		t.Fatalf("missing lock file means no engine ran: %v", err)
	}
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
	if err := checkRunUnlocked(dir, "r1"); !errors.Is(err, errEngineLocked) {
		t.Fatalf("recover must refuse a live engine: %v", err)
	}
}
