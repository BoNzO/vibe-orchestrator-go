//go:build !windows

package contract_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runBaselinePreflight(t *testing.T, fn string, payload map[string]any) []string {
	t.Helper()
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not installed")
	}
	script, err := filepath.Abs(filepath.Join("..", "scripts", "m5", "baseline_preflight.py"))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	code := `import importlib.util, json, sys
spec = importlib.util.spec_from_file_location("bp", sys.argv[1])
m = importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)
p = json.load(sys.stdin)
out = getattr(m, sys.argv[2])(**p)
print(json.dumps({"errors": out if isinstance(out, list) else []}))`
	cmd := exec.Command(python, "-c", code, script, fn)
	cmd.Stdin = strings.NewReader(string(raw))
	cmd.Env = append(cmd.Environ(), "PYTHONDONTWRITEBYTECODE=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("baseline preflight helper failed: %v\n%s", err, out)
	}
	var got struct {
		Errors []string `json:"errors"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("invalid helper output: %v\n%s", err, out)
	}
	return got.Errors
}

func makeSyntheticBaseline(t *testing.T) (string, map[string]any) {
	t.Helper()
	// The production preflight rejects ephemeral roots even for synthetic data.
	parent, err := filepath.Abs(os.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	parent, err = filepath.EvalSymlinks(parent)
	if err != nil {
		t.Fatal(err)
	}
	for _, ephemeral := range []string{"/tmp", "/private/tmp"} {
		if parent == ephemeral || strings.HasPrefix(parent, ephemeral+"/") {
			parent = "/var/tmp"
		}
	}
	tmp, err := os.MkdirTemp(parent, ".baseline-fixture-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(tmp); err != nil {
			t.Error(err)
		}
	})
	root, err := filepath.EvalSymlinks(tmp)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "p1")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=Fixture", "GIT_AUTHOR_EMAIL=fixture@example.invalid", "GIT_COMMITTER_NAME=Fixture", "GIT_COMMITTER_EMAIL=fixture@example.invalid")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	run("init", "-q")
	files := map[string]string{"go.mod": "module fixture\n", "go.sum": "fixture\n", "LICENSE": "MIT\n"}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	run("add", ".")
	run("commit", "-qm", "baseline")
	commit := run("rev-parse", "HEAD")
	tree := run("rev-parse", "HEAD^{tree}")
	hashes := map[string]any{}
	for name := range files {
		out, err := exec.Command("shasum", "-a", "256", filepath.Join(dir, name)).Output()
		if err != nil {
			t.Fatal(err)
		}
		hashes[name] = strings.Fields(string(out))[0]
	}
	specs := map[string]any{
		"P1": map[string]any{"dir": "p1", "commit": commit, "tree": tree, "files": hashes},
	}
	return root, specs
}

func TestBaselinePreflightRejectsMissingIncompleteAndAcceptsValid(t *testing.T) {
	root, specs := makeSyntheticBaseline(t)
	basePayload := func() map[string]any {
		return map[string]any{"root": root, "expected_root": root, "specs": specs}
	}
	if errs := runBaselinePreflight(t, "validate_baselines", basePayload()); len(errs) != 0 {
		t.Fatalf("valid synthetic baseline rejected: %v", errs)
	}

	wrongPath := basePayload()
	wrongPath["expected_root"] = root + "-other-persistent"
	if errs := runBaselinePreflight(t, "validate_baselines", wrongPath); len(errs) == 0 || !strings.Contains(strings.Join(errs, " "), "not the frozen persistent path") {
		t.Fatalf("ephemeral/wrong path accepted: %v", errs)
	}
	ephemeral := basePayload()
	ephemeral["root"] = "/private/tmp/m5-baseline-test"
	ephemeral["expected_root"] = "/private/tmp/m5-baseline-test"
	if errs := runBaselinePreflight(t, "validate_baselines", ephemeral); len(errs) == 0 || !strings.Contains(strings.Join(errs, " "), "ephemeral /tmp") {
		t.Fatalf("ephemeral path accepted: %v", errs)
	}

	if err := os.Remove(filepath.Join(root, "p1", "LICENSE")); err != nil {
		t.Fatal(err)
	}
	if errs := runBaselinePreflight(t, "validate_baselines", basePayload()); len(errs) == 0 || !strings.Contains(strings.Join(errs, " "), "LICENSE") {
		t.Fatalf("incomplete baseline accepted: %v", errs)
	}
	if errs := runBaselinePreflight(t, "validate_baselines", map[string]any{
		"root": "/no/such/persistent-baseline", "expected_root": "/no/such/persistent-baseline", "specs": specs,
	}); len(errs) == 0 || !strings.Contains(strings.Join(errs, " "), "missing") {
		t.Fatalf("missing baseline root accepted: %v", errs)
	}

	// Restore the valid file and dirty the worktree to pin clean-status refusal.
	if err := os.WriteFile(filepath.Join(root, "p1", "LICENSE"), []byte("MIT\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "p1", "untracked.txt"), []byte("dirty\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if errs := runBaselinePreflight(t, "validate_baselines", basePayload()); len(errs) == 0 || !strings.Contains(strings.Join(errs, " "), "not clean") {
		t.Fatalf("dirty baseline accepted: %v", errs)
	}

	manifestDir := t.TempDir()
	manifest := map[string]any{
		"baseline_root": root,
		"projects": map[string]any{
			"P1": map[string]any{"baseline_commit": specs["P1"].(map[string]any)["commit"], "baseline_tree": specs["P1"].(map[string]any)["tree"]},
		},
	}
	manifestPath := filepath.Join(manifestDir, "manifest.json")
	raw, _ := json.Marshal(manifest)
	if err := os.WriteFile(manifestPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if errs := runBaselinePreflight(t, "validate_config_manifest", map[string]any{
		"manifest_path": manifestPath, "expected_root": root, "specs": specs,
	}); len(errs) != 0 {
		t.Fatalf("valid baseline manifest rejected: %v", errs)
	}
	manifest["baseline_root"] = "/private/tmp/vibe-m5-baselines-20261215"
	raw, _ = json.Marshal(manifest)
	if err := os.WriteFile(manifestPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if errs := runBaselinePreflight(t, "validate_config_manifest", map[string]any{
		"manifest_path": manifestPath, "expected_root": root, "specs": specs,
	}); len(errs) == 0 || !strings.Contains(strings.Join(errs, " "), "baseline_root") {
		t.Fatalf("ephemeral manifest baseline_root accepted: %v", errs)
	}
}

func TestRendererRejectsMissingPersistentBaselineBeforeOutput(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not installed")
	}
	script, err := filepath.Abs(filepath.Join("..", "scripts", "m5", "render_arm_c_configs.py"))
	if err != nil {
		t.Fatal(err)
	}
	base := t.TempDir()
	out := filepath.Join(t.TempDir(), "rendered")
	relay := filepath.Join(t.TempDir(), "relay")
	if err := os.WriteFile(relay, []byte("not-needed-before-baseline-check"), 0o600); err != nil {
		t.Fatal(err)
	}
	code := `import importlib.util, sys
spec = importlib.util.spec_from_file_location("r", sys.argv[1])
m = importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)
try:
    m.render(sys.argv[2], sys.argv[3], "m5-test", sys.argv[4], "test", baseline_root="/private/tmp/missing-baseline")
except Exception as e:
    print(str(e)); raise SystemExit(0)
raise SystemExit(1)`
	cmd := exec.Command(python, "-c", code, script, base, out, relay)
	cmd.Env = append(cmd.Environ(), "PYTHONDONTWRITEBYTECODE=1")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("renderer accepted ephemeral/missing baseline: %v\n%s", err, output)
	}
	if !strings.Contains(string(output), "persistent") && !strings.Contains(string(output), "ephemeral") {
		t.Fatalf("renderer failure did not name baseline policy: %s", output)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatalf("renderer created output before baseline refusal: %v", err)
	}
}

func TestBaselineFixtureWithLinuxTempDirs(t *testing.T) {
	for _, goTmp := range []string{"", "/tmp"} {
		t.Run("GOTMPDIR="+goTmp, func(t *testing.T) {
			t.Setenv("TMPDIR", "/tmp")
			t.Setenv("GOTMPDIR", goTmp)
			root, specs := makeSyntheticBaseline(t)
			if errs := runBaselinePreflight(t, "validate_baselines", map[string]any{"root": root, "expected_root": root, "specs": specs}); len(errs) != 0 {
				t.Fatalf("valid synthetic baseline rejected: %v", errs)
			}
		})
	}
}
