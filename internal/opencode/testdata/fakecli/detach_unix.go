//go:build unix

package main

import (
	"os/exec"
	"syscall"
)

// detach puts the grandchild in its own process group so the runner's
// group kill cannot reap it: this exercises the drain grace period, which
// is the only thing standing between the run and a hang.
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}
