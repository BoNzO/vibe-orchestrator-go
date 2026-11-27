//go:build !linux && !darwin

package resolver

import (
	"errors"
	"os"
)

func sameDevice(a, b os.FileInfo) bool { return false }
func regular(a os.FileInfo) bool       { return false }
func openFile(path string) (*os.File, error) {
	return nil, errors.New("resolver: unsupported platform")
}
