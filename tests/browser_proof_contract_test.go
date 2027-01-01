package contract_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestBrowserProofContract pins I342 without requiring Chromium or Playwright:
// the browser proof stays outside make check and CI, pins Node 22 and
// Playwright 1.66.1, and its server/negative contract is exercised by the
// hermetic Node self-test.
func TestBrowserProofContract(t *testing.T) {
	root := repoRoot(t)
	makefile, err := os.ReadFile(filepath.Join(root, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(makefile), "\n")
	foundTarget := false
	for i, line := range lines {
		if line == "check-browser:" {
			foundTarget = true
			if i+1 >= len(lines) || !strings.Contains(lines[i+1], "node tests/browser/proof.cjs") {
				t.Fatalf("check-browser target does not invoke the browser harness: %q", line)
			}
		}
	}
	if !foundTarget {
		t.Fatal("Makefile lacks explicit check-browser target")
	}
	checkScript, err := os.ReadFile(filepath.Join(root, "scripts", "check"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(checkScript), "check-browser") {
		t.Fatal("scripts/check must not include the optional browser proof")
	}
	ci, err := os.ReadFile(filepath.Join(root, ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(ci), "check-browser") {
		t.Fatal("CI must not include the optional browser proof")
	}

	var pkg struct {
		Engines      map[string]string `json:"engines"`
		Dependencies map[string]string `json:"dependencies"`
	}
	raw, err := os.ReadFile(filepath.Join(root, "tests", "browser", "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &pkg); err != nil {
		t.Fatal(err)
	}
	if pkg.Engines["node"] != "22.x" || pkg.Dependencies["playwright"] != "1.66.1" {
		t.Fatalf("browser harness pins drifted: engines=%v dependencies=%v", pkg.Engines, pkg.Dependencies)
	}
	var lock struct {
		LockfileVersion int `json:"lockfileVersion"`
		Packages        map[string]struct {
			Version any `json:"version"`
		} `json:"packages"`
	}
	rawLock, err := os.ReadFile(filepath.Join(root, "tests", "browser", "package-lock.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(rawLock, &lock); err != nil {
		t.Fatal(err)
	}
	if lock.LockfileVersion < 3 || lock.Packages["node_modules/playwright"].Version != "1.66.1" ||
		lock.Packages["node_modules/playwright-core"].Version != "1.66.1" {
		t.Fatalf("Playwright lockfile is not pinned to 1.66.1: %+v", lock.Packages)
	}
	gitignore, err := os.ReadFile(filepath.Join(root, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gitignore), "tests/browser/node_modules/") {
		t.Fatal(".gitignore must exclude tests/browser/node_modules/")
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatalf("Node 22 is required for the browser proof contract self-test: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, "--test", "tests/browser/proof_selftest.cjs")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("browser proof self-test failed without Chromium: %v\n%s", err, out)
	}
}
