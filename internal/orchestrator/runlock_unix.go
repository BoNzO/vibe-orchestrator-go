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

func lockErrBusy(err error) bool {
	return errors.Is(err, syscall.EWOULDBLOCK)
}
