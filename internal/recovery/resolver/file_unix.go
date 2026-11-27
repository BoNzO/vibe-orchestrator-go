//go:build linux || darwin

package resolver

import (
	"os"
	"syscall"
)

func sameDevice(a, b os.FileInfo) bool {
	x, ok := a.Sys().(*syscall.Stat_t)
	y, ok2 := b.Sys().(*syscall.Stat_t)
	return ok && ok2 && x.Dev == y.Dev
}
func regular(a os.FileInfo) bool {
	x, ok := a.Sys().(*syscall.Stat_t)
	return ok && x.Nlink == 1 && a.Mode().IsRegular()
}
func openFile(path string) (*os.File, error) {
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(fd), path), nil
}
