package orchestrator

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// errEngineLocked reports a run lock held by another engine process.
var errEngineLocked = errors.New("another engine holds the run lock")

// lockFileName is the per-run engine lock. It lives in the run dir
// (engine-owned, stable content) so concurrent `vibe run` invocations
// on the same run fail fast instead of executing tasks in parallel.
const lockFileName = ".engine.lock"

// lockRetries bounds how many times a busy lock is re-probed: a live
// engine holds it indefinitely, so retries only absorb a transient
// failure and never turn a held lock into a grant.
const lockRetries = 10
const lockRetryDelay = 10 * time.Millisecond

// runLockHolders tracks locks held by this process so the serial engine
// can re-enter (Loop -> replan -> RequestReplan) without deadlocking
// on its own lock. Cross-process exclusion still comes from the OS
// lock: the table never grants what flock denies.
var runLockMu sync.Mutex

type runLockHolder struct {
	file *os.File
	refs int
}

var runLockHolders = map[string]*runLockHolder{}

func lockKey(runDir string) string {
	if abs, err := filepath.Abs(runDir); err == nil {
		return abs
	}
	return filepath.Clean(runDir)
}

// acquireRunLock opens (creating) the run lock file and takes an
// exclusive non-blocking lock. The returned func releases one hold;
// callers defer it for the whole operation they guard. A lock held by
// another engine fails fast with errEngineLocked.
func acquireRunLock(runDir, runID string) (func(), error) {
	key := lockKey(runDir)
	runLockMu.Lock()
	if h, ok := runLockHolders[key]; ok {
		h.refs++
		runLockMu.Unlock()
		return func() { releaseRunLock(key) }, nil
	}
	runLockMu.Unlock()
	if err := os.MkdirAll(runDir, 0o700); err != nil {
		return nil, fmt.Errorf("orchestrator: run lock dir: %w", err)
	}
	f, err := os.OpenFile(filepath.Join(runDir, lockFileName), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, fmt.Errorf("orchestrator: run lock open: %w", err)
	}
	if err := tryLockFile(f); err != nil {
		_ = f.Close()
		if lockErrBusy(err) {
			return nil, fmt.Errorf("orchestrator: run %s is already running under another engine (stop it first): %w", runID, errEngineLocked)
		}
		return nil, fmt.Errorf("orchestrator: run lock: %w", err)
	}
	runLockMu.Lock()
	runLockHolders[key] = &runLockHolder{file: f, refs: 1}
	runLockMu.Unlock()
	return func() { releaseRunLock(key) }, nil
}

func releaseRunLock(key string) {
	runLockMu.Lock()
	defer runLockMu.Unlock()
	h, ok := runLockHolders[key]
	if !ok {
		return
	}
	h.refs--
	if h.refs > 0 {
		return
	}
	// Explicit unlock before close: close() alone may not release a
	// flock when a forked-but-not-yet-exec'd child still references
	// the open file description (os/exec, git and go toolchains fork
	// constantly around the engine). LOCK_UN drops our claim
	// deterministically; close only frees the descriptor.
	_ = unlockFile(h.file)
	_ = h.file.Close()
	delete(runLockHolders, key)
}

// tryLockFile takes the OS lock, retrying a busy lock briefly: a live
// engine holds it indefinitely and still fails, but a transient
// contention does not abort the caller.
func tryLockFile(f *os.File) error {
	var err error
	for i := 0; i < lockRetries; i++ {
		if err = lockFile(f); err == nil {
			return nil
		}
		if !lockErrBusy(err) {
			return err
		}
		time.Sleep(lockRetryDelay)
	}
	return err
}

// checkRunUnlocked refuses recovery while another engine holds the run
// lock: recovery assumes the previous engine is dead, and the fencing
// token cannot prove it (leases are never renewed mid-attempt, so a
// live engine still presents the matching token). A missing lock file
// means no engine ever ran here.
func checkRunUnlocked(runDir, runID string) error {
	key := lockKey(runDir)
	runLockMu.Lock()
	_, held := runLockHolders[key]
	runLockMu.Unlock()
	if held {
		return fmt.Errorf("orchestrator: run %s appears live (lock held); stop that engine before recovering: %w", runID, errEngineLocked)
	}
	f, err := os.OpenFile(filepath.Join(runDir, lockFileName), os.O_RDONLY, 0)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("orchestrator: run lock open: %w", err)
	}
	defer func() { _ = f.Close() }()
	if err := tryLockFile(f); err != nil {
		if lockErrBusy(err) {
			return fmt.Errorf("orchestrator: run %s appears live (lock held); stop that engine before recovering: %w", runID, errEngineLocked)
		}
		return fmt.Errorf("orchestrator: run lock: %w", err)
	}
	// Probe only: release immediately. A live engine that starts right
	// after still fails closed when it tries to acquire.
	_ = unlockFile(f)
	return nil
}
