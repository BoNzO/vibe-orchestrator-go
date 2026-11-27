package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/cli"
)

func TestOfflineExecuteRequiresExplicitTrustedInputs(t *testing.T) {
	root := t.TempDir()
	var out, errOut bytes.Buffer
	if code := cli.RunOfflineFixture(root, []string{"offline", "execute"}, &out, &errOut); code != cli.ExitError {
		t.Fatalf("incomplete offline execution accepted: %d", code)
	}
	if !strings.Contains(errOut.String(), "offline: missing") {
		t.Fatalf("missing fail-closed diagnostic: %q", errOut.String())
	}
}

func TestOfflineExecuteRejectsStateInsideAgentStage(t *testing.T) {
	root := t.TempDir()
	stages := filepath.Join(root, "stages")
	if err := os.Mkdir(stages, 0700); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	args := []string{"offline", "execute", "--db", filepath.Join(stages, "state.db"), "--control", filepath.Join(root, "control"), "--stages", stages, "--records", filepath.Join(root, "records"), "--proofs", filepath.Join(root, "proofs"), "--connection", "podman-machine-default", "--podman", "/usr/bin/podman", "--image-id", "sha256:" + strings.Repeat("a", 64), "--run", "run", "--intent", "intent", "--attempt", "attempt", "--workspace", filepath.Join(root, "source"), "--baseline", strings.Repeat("b", 40), "--agent", "build", "--model", "offline/fixture", "--message", "synthetic", "--change", "app.txt"}
	if code := cli.RunOfflineFixture(root, args, &out, &errOut); code != cli.ExitError || !strings.Contains(errOut.String(), "overlap") {
		t.Fatalf("sensitive state inside agent stage not rejected before I/O: code=%d stderr=%q", code, errOut.String())
	}
}

func TestOfflineRecoverRefusesUnknownAttemptBeforeRuntime(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"control", "stages", "records", "proofs"} {
		if err := os.Mkdir(filepath.Join(root, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	args := []string{"offline", "recover-result", "--db", filepath.Join(root, "state.db"), "--control", filepath.Join(root, "control"), "--stages", filepath.Join(root, "stages"), "--records", filepath.Join(root, "records"), "--proofs", filepath.Join(root, "proofs"), "--connection", "podman-machine-default", "--podman", "/usr/bin/podman", "--image-id", "sha256:" + strings.Repeat("a", 64), "--intent", "missing", "--attempt", "missing"}
	if code := cli.RunOfflineFixture(root, args, &out, &errOut); code != cli.ExitError || !strings.Contains(errOut.String(), "attempt: sql: no rows") {
		t.Fatalf("unknown attempt reached runtime: code=%d stderr=%q", code, errOut.String())
	}
}

func TestOfflineRunPlanRejectsInvalidPlanBeforeExecution(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"control", "stages", "stages/.outputs", "records", "proofs", "source", "run"} {
		if err := os.Mkdir(filepath.Join(root, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	plan := filepath.Join(root, "plan.json")
	if err := os.WriteFile(plan, []byte(`{}`), 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"offline", "run-plan", "--db", filepath.Join(root, "state.db"), "--control", filepath.Join(root, "control"), "--stages", filepath.Join(root, "stages"), "--records", filepath.Join(root, "records"), "--proofs", filepath.Join(root, "proofs"), "--connection", "podman-machine-default", "--podman", "/usr/bin/podman", "--image-id", "sha256:" + strings.Repeat("a", 64), "--run", "run", "--run-dir", filepath.Join(root, "run"), "--plan", plan, "--prd", filepath.Join(root, "prd.md"), "--workspace", filepath.Join(root, "source"), "--baseline", strings.Repeat("b", 40), "--agent", "build", "--model", "offline/fixture", "--message", "synthetic"}
	var out, errOut bytes.Buffer
	if code := cli.RunOfflineFixture(root, args, &out, &errOut); code != cli.ExitError || !strings.Contains(errOut.String(), "requires explicit plan approval") {
		t.Fatalf("approval bypass: %d %s", code, errOut.String())
	}
	errOut.Reset()
	args = append(args, "--approve-plan")
	if code := cli.RunOfflineFixture(root, args, &out, &errOut); code != cli.ExitError || !strings.Contains(errOut.String(), "decode plan") {
		t.Fatalf("invalid plan accepted: %d %s", code, errOut.String())
	}
}

func TestOfflineResumeRejectsInvocationOverrides(t *testing.T) {
	root := t.TempDir()
	var out, errOut bytes.Buffer
	args := []string{"offline", "resume", "--db", "/test/state.db", "--control", "/test/control", "--stages", "/test/stages", "--records", "/test/records", "--proofs", "/test/proofs", "--connection", "dedicated", "--podman", "/test/podman", "--image-id", "sha256:" + strings.Repeat("a", 64), "--run", "run", "--workspace", "/changed"}
	if code := cli.RunOfflineFixture(root, args, &out, &errOut); code != cli.ExitError || !strings.Contains(errOut.String(), "resume derives") {
		t.Fatalf("resume override: %d %s", code, errOut.String())
	}
}
