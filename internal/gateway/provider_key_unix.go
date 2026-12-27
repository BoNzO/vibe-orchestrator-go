//go:build !windows && !linux

package gateway

import (
	"os"
	"syscall"
)

func providerKeyOwnedByCurrentUser(info os.FileInfo) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == os.Getuid()
}
