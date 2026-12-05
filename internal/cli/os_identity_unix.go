//go:build !windows && !linux

package cli

import (
	"errors"
	"os"
	"syscall"
)

func continuityLockFile(f *os.File) error   { return syscall.Flock(int(f.Fd()), syscall.LOCK_EX) }
func continuityUnlockFile(f *os.File) error { return syscall.Flock(int(f.Fd()), syscall.LOCK_UN) }

func continuityFileIdentity(_ string, info os.FileInfo) (uint64, uint64, error) {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, 0, errors.New("offline: journal identity unavailable")
	}
	return uint64(st.Dev), st.Ino, nil
}

func credentialOwnedByCurrentUser(info os.FileInfo) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == os.Getuid()
}
