package orchestrator

import (
	"errors"
	"testing"
)

// TestAcquireRunLockExclusive verifies the per-run engine lock: a second
// holder (even in the same process) is refused, and releasing re-arms it.
// Same-process contention works because both handles are separate opens.
func TestAcquireRunLockExclusive(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	unlock, err := acquireRunLock(dir, "r1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := acquireRunLock(dir, "r1"); !errors.Is(err, errEngineLocked) {
		t.Fatalf("second engine must be refused: %v", err)
	}
	if err := checkRunUnlocked(dir, "r1"); !errors.Is(err, errEngineLocked) {
		t.Fatalf("recover must refuse a live engine: %v", err)
	}
	unlock()
	if err := checkRunUnlocked(dir, "r1"); err != nil {
		t.Fatalf("released lock must pass: %v", err)
	}
	if err := checkRunUnlocked(t.TempDir(), "r1"); err != nil {
		t.Fatalf("missing lock file means no engine ran: %v", err)
	}
	if _, err := acquireRunLock(dir, "r1"); err != nil {
		t.Fatalf("re-acquire after release: %v", err)
	}
}
