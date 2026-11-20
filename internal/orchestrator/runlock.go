package orchestrator

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// errEngineLocked reports a run lock held by another engine process.
var errEngineLocked = errors.New("another engine holds the run lock")

// lockFileName is the per-run engine lock. It lives in the run dir
// (engine-owned, stable content) so concurrent `vibe run` invocations
// on the same run fail fast instead of executing tasks in parallel.
const lockFileName = ".engine.lock"

// acquireRunLock opens (creating) the run lock file and takes an
// exclusive non-blocking lock. The returned func releases it; callers
// defer it for the whole engine loop. A held lock means a live engine
// owns the run.
func acquireRunLock(runDir, runID string) (func(), error) {
	if err := os.MkdirAll(runDir, 0o700); err != nil {
		return nil, fmt.Errorf("orchestrator: run lock dir: %w", err)
	}
	f, err := os.OpenFile(filepath.Join(runDir, lockFileName), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, fmt.Errorf("orchestrator: run lock open: %w", err)
	}
	if err := lockFile(f); err != nil {
		_ = f.Close()
		if lockErrBusy(err) {
			return nil, fmt.Errorf("orchestrator: run %s is already running under another engine (stop it first): %w", runID, errEngineLocked)
		}
		return nil, fmt.Errorf("orchestrator: run lock: %w", err)
	}
	return func() { _ = f.Close() }, nil
}

// checkRunUnlocked refuses recovery while another engine holds the run
// lock: recovery assumes the previous engine is dead, and the fencing
// token cannot prove it (leases are never renewed mid-attempt, so a
// live engine still presents the matching token). A missing lock file
// means no engine ever ran here.
func checkRunUnlocked(runDir, runID string) error {
	f, err := os.OpenFile(filepath.Join(runDir, lockFileName), os.O_RDONLY, 0)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("orchestrator: run lock open: %w", err)
	}
	defer func() { _ = f.Close() }()
	if err := lockFile(f); err != nil {
		if lockErrBusy(err) {
			return fmt.Errorf("orchestrator: run %s appears live (lock held); stop that engine before recovering: %w", runID, errEngineLocked)
		}
		return fmt.Errorf("orchestrator: run lock: %w", err)
	}
	return nil
}
