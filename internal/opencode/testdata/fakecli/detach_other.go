//go:build !unix

package main

import (
	"os/exec"
)

// detach is a no-op where process groups do not exist; the grandchild
// stays in the runner's group and is reaped by the group kill.
func detach(_ *exec.Cmd) {}
