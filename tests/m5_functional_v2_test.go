//go:build !windows

package contract_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runFunctionalPreflight(t *testing.T, python, script, manifest, repoRoot string) (int, string) {
	t.Helper()
	cmd := exec.Command(python, script, "--manifest", manifest, "--repo-root", repoRoot)
	cmd.Env = append(cmd.Environ(), "PYTHONDONTWRITEBYTECODE=1")
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatal(err)
		}
	}
	return code, string(out)
}

// Regression (d): preflight accepts the versioned v2 manifest and rejects a
// configuration whose requirement binding is incomplete before any campaign.
func TestFunctionalV2PreflightRejectsIncompleteBinding(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not installed")
	}
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(root, "scripts/m5/functional_preflight.py")
	manifestPath := filepath.Join(root, "tests/benchmark/m5/functional-v2/manifest.json")
	if code, out := runFunctionalPreflight(t, python, script, manifestPath, root); code != 0 || !strings.Contains(out, `"functional_preflight": "PASS"`) {
		t.Fatalf("valid v2 manifest rejected: code=%d out=%s", code, out)
	}

	tmp := t.TempDir()
	copyTree := func(rel string) {
		t.Helper()
		src := filepath.Join(root, rel)
		dst := filepath.Join(tmp, rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	copyTree("tests/benchmark/m5/functional-v2/manifest.json")
	for _, project := range []string{"P1", "P2", "P3", "P4", "P5"} {
		copyTree("tests/benchmark/m5/functional-v2/" + project + ".json")
	}
	for _, rel := range []string{
		"tests/benchmark/m5/public-v2/p1/m5_functional_test.go.txt",
		"tests/benchmark/m5/public-v2/p2/m5_functional_test.go.txt",
		"tests/benchmark/m5/public-v2/p3/m5_functional_test.go.txt",
		"tests/benchmark/m5/public-v2/p4/m5_functional_test.go.txt",
		"tests/benchmark/m5/public-v2/p5/m5_functional_test.go.txt",
	} {
		copyTree(rel)
	}
	tempManifest := filepath.Join(tmp, "tests/benchmark/m5/functional-v2/manifest.json")
	var manifest map[string]any
	raw, err := os.ReadFile(tempManifest)
	if err != nil || json.Unmarshal(raw, &manifest) != nil {
		t.Fatalf("temp manifest: %v", err)
	}
	projects := manifest["projects"].(map[string]any)
	p1Entry := projects["P1"].(map[string]any)
	policyPath := filepath.Join(tmp, "tests/benchmark/m5/functional-v2/P1.json")
	var policy map[string]any
	raw, err = os.ReadFile(policyPath)
	if err != nil || json.Unmarshal(raw, &policy) != nil {
		t.Fatalf("temp policy: %v", err)
	}
	bindings := policy["functional_bindings"].([]any)
	if len(bindings) != 2 {
		t.Fatalf("unexpected bindings: %v", bindings)
	}
	policy["functional_bindings"] = bindings[:1]
	policyRaw, err := json.MarshalIndent(policy, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	policyRaw = append(policyRaw, '\n')
	if err := os.WriteFile(policyPath, policyRaw, 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(policyRaw)
	p1Entry["policy_sha256"] = hex.EncodeToString(sum[:])
	manifestRaw, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	manifestRaw = append(manifestRaw, '\n')
	if err := os.WriteFile(tempManifest, manifestRaw, 0o644); err != nil {
		t.Fatal(err)
	}
	code, out := runFunctionalPreflight(t, python, script, tempManifest, tmp)
	if code == 0 || !strings.Contains(out, "missing functional binding for required requirement FR-02") {
		t.Fatalf("incomplete binding config not rejected: code=%d out=%s", code, out)
	}
}
