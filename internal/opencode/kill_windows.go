//go:build windows

package opencode

import (
	"os/exec"
)

// setGroupAttr is a no-op on Windows: termination kills the child, and
// tool grandchildren are reaped by the OS job semantics of the parent.
func setGroupAttr(cmd *exec.Cmd) {}

// killTree kills the child process.
func killTree(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	return cmd.Process.Kill()
}
