//go:build unix

package orchestrator

import (
	"errors"
	"os"
	"syscall"
)

func lockFile(f *os.File) error {
	return syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
}

// unlockFile releases the lock explicitly before close: close() alone
// may not release a flock when a forked-but-not-yet-exec'd child still
// references the open file description (BSD locks are tied to the
// description, not the fd).
func unlockFile(f *os.File) error {
	return syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
}

func lockErrBusy(err error) bool {
	return errors.Is(err, syscall.EWOULDBLOCK)
}
