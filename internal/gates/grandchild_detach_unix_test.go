//go:build unix

package gates_test

import (
	"os/exec"
	"syscall"
)

// detachGrandchild puts the spawned grandchild in its own process group,
// mirroring what tool subprocesses do when they escape the runner's group.
func detachGrandchild(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}
