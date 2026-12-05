//go:build windows

package cli

import (
	"errors"
	"os"

	"golang.org/x/sys/windows"
)

func continuityLockFile(f *os.File) error {
	return windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK, 0, 1, 0, new(windows.Overlapped))
}
func continuityUnlockFile(f *os.File) error {
	return windows.UnlockFileEx(windows.Handle(f.Fd()), 0, 1, 0, new(windows.Overlapped))
}

func continuityFileIdentity(path string, original os.FileInfo) (uint64, uint64, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil {
		return 0, 0, err
	}
	if !os.SameFile(original, opened) {
		return 0, 0, errors.New("offline: journal changed during identity check")
	}
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(windows.Handle(f.Fd()), &info); err != nil {
		return 0, 0, err
	}
	return uint64(info.VolumeSerialNumber), uint64(info.FileIndexHigh)<<32 | uint64(info.FileIndexLow), nil
}

// POSIX owner-only mode does not describe Windows ACL ownership. Refuse
// credential files until an ACL-aware credential boundary is available.
func credentialOwnedByCurrentUser(os.FileInfo) bool { return false }
