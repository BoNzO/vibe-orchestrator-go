//go:build windows

package opencode

// groupAlive cannot be verified on Windows through the job of the parent; the
// caller treats the termination as unverified (fail-closed claim).
func groupAlive(pid int) bool { return true }
