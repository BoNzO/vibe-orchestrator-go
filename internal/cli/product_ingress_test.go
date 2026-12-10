package cli_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/cli"
)

// I115: the supported product ingress never approves a plan implicitly, and it
// exposes no fixture knob: fixture pre-authorization exists only in the
// test-only phase-B composition.
func TestProductIngressRequiresExplicitPlanApproval(t *testing.T) {
	ws := t.TempDir()
	chdir(t, ws)
	writeConfig(t, ws, "/bin/false")
	root := t.TempDir()
	args := []string{"offline", "run-plan",
		"--db", filepath.Join(root, "state.db"),
		"--control", filepath.Join(root, "control"),
		"--stages", filepath.Join(root, "stages"),
		"--records", filepath.Join(root, "records"),
		"--proofs", filepath.Join(root, "proofs"),
		"--connection", "dedicated", "--podman", "/bin/true",
		"--image-id", "sha256:" + strings.Repeat("a", 64),
		"--run", "r1", "--run-dir", filepath.Join(root, "run"),
		"--plan", filepath.Join(root, "plan.json"), "--prd", filepath.Join(root, "prd.md"),
		"--workspace", root, "--baseline", strings.Repeat("b", 40),
		"--agent", "build", "--model", "m", "--message", "x",
	}
	code, _, errOut := runCLI(t, args...)
	if code == cli.ExitOK || !strings.Contains(errOut, "explicit plan approval") {
		t.Fatalf("implicit approval accepted: exit=%d err=%q", code, errOut)
	}
	code, _, errOut = runCLI(t, append(args, "--fixture-pre-authorized")...)
	if code == cli.ExitOK {
		t.Fatalf("product ingress accepted a fixture-only flag: %q", errOut)
	}
}
