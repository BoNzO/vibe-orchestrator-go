package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/cli"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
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

func m2RealBaseArgs(root string) []string {
	relay := filepath.Join(root, "relay")
	key := filepath.Join(root, "provider.key")
	return []string{"offline", "run-plan", "--db", filepath.Join(root, "state.db"), "--control", filepath.Join(root, "control"), "--stages", filepath.Join(root, "stages"), "--records", filepath.Join(root, "records"), "--proofs", filepath.Join(root, "proofs"), "--connection", "podman-machine-default", "--podman", "/usr/bin/podman", "--image-id", podmanruntime.OpenCodeM2ImageID,
		"--m2-real-provider", "--m2-provider-key-file", key, "--m2-real-ack", cli.M2RealAck, "--m2-relay-binary", relay, "--m2-relay-sha256", strings.Repeat("b", 64),
		"--run", "run", "--run-dir", filepath.Join(root, "run"), "--plan", filepath.Join(root, "plan.json"), "--prd", filepath.Join(root, "prd.md"), "--approve-plan", "--workspace", filepath.Join(root, "source"), "--baseline", strings.Repeat("c", 40), "--agent", "build", "--model", "vibe-gateway/deepseek-v4.1-flash", "--message", "synthetic"}
}

func TestOfflineRealProviderFlagsFailClosedBeforeIO(t *testing.T) {
	cases := []struct {
		name   string
		mutate func([]string) []string
		want   string
	}{
		{"mock and real", func(a []string) []string { return append(a, "--m2-mock-provider", "http://127.0.0.1:9") }, "mutually exclusive"},
		{"missing ack", func(a []string) []string { return replaceFlag(a, "--m2-real-ack", "") }, "owner acknowledgement"},
		{"wrong model prefix", func(a []string) []string { return replaceFlag(a, "--model", "offline/fixture") }, "vibe-gateway/"},
		{"unlisted model", func(a []string) []string { return replaceFlag(a, "--model", "vibe-gateway/not-allowlisted") }, "not allowlisted"},
		{"request cap", func(a []string) []string { return append(a, "--m2-max-requests", "9") }, "budget outside"},
		{"cost cap", func(a []string) []string { return append(a, "--m2-max-cost-usd", "2") }, "budget outside"},
		{"cost NaN", func(a []string) []string { return append(a, "--m2-max-cost-usd", "NaN") }, "budget outside"},
		{"cost Inf", func(a []string) []string { return append(a, "--m2-max-cost-usd", "+Inf") }, "budget outside"},
		{"real options without profile", func(a []string) []string {
			return removeFlag(a, "--m2-real-provider")
		}, "provider profile"},
		{"key inside resources", func(a []string) []string {
			return replaceFlag(a, "--m2-provider-key-file", filepath.Join(a[7], "key"))
		}, "overlaps execution resources"},
		{"non-loopback diagnostic", func(a []string) []string { return append(a, "--m2-provider-upstream", "http://203.0.113.10:80") }, "must be loopback"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			var out, errOut bytes.Buffer
			if code := cli.RunOfflineFixture(root, tc.mutate(m2RealBaseArgs(root)), &out, &errOut); code != cli.ExitError || !strings.Contains(errOut.String(), tc.want) {
				t.Fatalf("code=%d want %q stderr=%q", code, tc.want, errOut.String())
			}
		})
	}
}

func replaceFlag(args []string, flag, value string) []string {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == flag {
			if value == "" {
				return append(args[:i], args[i+2:]...)
			}
			args[i+1] = value
			return args
		}
	}
	return args
}

func removeFlag(args []string, flag string) []string {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == flag {
			return append(args[:i], args[i+1:]...)
		}
	}
	return args
}
