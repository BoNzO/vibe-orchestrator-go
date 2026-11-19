//go:build !unix

package gates_test

import (
	"os/exec"
)

// detachGrandchild is a no-op where process groups do not exist; the
// grandchild stays in the runner's group and is reaped by the group kill.
func detachGrandchild(_ *exec.Cmd) {}
