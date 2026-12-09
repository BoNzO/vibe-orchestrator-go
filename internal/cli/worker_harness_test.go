package cli_test

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/cli"
)

// I111: the harness flag is allowlisted and FreeHand cannot start without
// an admitted provider profile.
func TestWorkerHarnessFlagIsAllowlisted(t *testing.T) {
	ws := t.TempDir()
	chdir(t, ws)
	writeConfig(t, ws, "/bin/false")
	code, _, errOut := runCLI(t, "offline", "run-plan", "--worker-harness", "hostile")
	if code == cli.ExitOK || !strings.Contains(errOut, "unknown worker harness") {
		t.Fatalf("hostile harness: exit %d err %q", code, errOut)
	}
	code, _, errOut = runCLI(t, "offline", "run-plan", "--worker-harness", "freehand")
	if code == cli.ExitOK || !strings.Contains(errOut, "admitted provider profile") {
		t.Fatalf("freehand without provider: exit %d err %q", code, errOut)
	}
}
