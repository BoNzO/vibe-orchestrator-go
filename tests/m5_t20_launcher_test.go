//go:build !windows

package contract_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestM5T20LauncherHermeticPath(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not installed")
	}
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(root, "tests/m5_t20_launcher_hermetic.py")
	cmd := exec.Command(python, script)
	cmd.Env = append(cmd.Environ(), "PYTHONDONTWRITEBYTECODE=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("T20 launcher hermetic test failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "T20_LAUNCHER_HERMETIC_TESTS_OK") {
		t.Fatalf("unexpected launcher test output: %s", out)
	}
}
