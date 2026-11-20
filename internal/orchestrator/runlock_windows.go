//go:build windows

package orchestrator

import (
	"os"

	"golang.org/x/sys/windows"
)

func lockFile(f *os.File) error {
	var o windows.Overlapped
	err := windows.LockFileEx(windows.Handle(f.Fd()),
		windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY,
		0, 1, 0, &o)
	if err != nil {
		return err
	}
	return nil
}

func lockErrBusy(err error) bool {
	return err == windows.ERROR_LOCK_VIOLATION
}

// unlockFile releases the lock explicitly before close, mirroring the
// unix path: close() alone may not release it while a child process
// still references the open file description.
func unlockFile(f *os.File) error {
	var o windows.Overlapped
	return windows.UnlockFileEx(windows.Handle(f.Fd()), 0, 1, 0, &o)
}
