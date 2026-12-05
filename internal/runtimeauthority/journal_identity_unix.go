//go:build !windows && !linux

package runtimeauthority

import (
	"fmt"
	"os"
	"syscall"
)

func journalFileIdentity(_ string, info os.FileInfo) (uint64, uint64, error) {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, 0, fmt.Errorf("runtimeauthority: journal identity unavailable")
	}
	return uint64(st.Dev), st.Ino, nil
}
