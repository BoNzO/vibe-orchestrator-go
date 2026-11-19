//go:build unix

package opencode

import (
	"os/exec"
	"syscall"
)

// setGroupAttr puts the child in its own process group so killTree can
// reap grandchildren (tool subprocesses) as well.
func setGroupAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// killTree SIGKILLs the whole process group; already-reaped groups are
// not an error.
func killTree(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	if err == syscall.ESRCH {
		return nil
	}
	return err
}
