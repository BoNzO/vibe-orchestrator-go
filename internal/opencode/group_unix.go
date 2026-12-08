//go:build unix

package opencode

import "syscall"

// groupAlive reports whether any process in the child's process group still
// exists. It is the cessation oracle for the verified-termination flag: the
// direct child being reaped is not enough when grandchildren may survive.
func groupAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(-pid, 0)
	return err == nil
}
