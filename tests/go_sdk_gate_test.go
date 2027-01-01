package contract_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func writeFakeGo(t *testing.T, dir, version string) (binDir, calls string) {
	t.Helper()
	binDir = filepath.Join(dir, "bin")
	if err := os.MkdirAll(binDir, 0o700); err != nil {
		t.Fatal(err)
	}
	calls = filepath.Join(dir, "go-calls.log")
	script := `#!/bin/sh
printf '%s\n' "$*" >> "` + calls + `"
if [ "${1:-}" = "env" ] && [ "${2:-}" = "GOVERSION" ]; then
  if [ "${GOTOOLCHAIN:-}" != "local" ]; then
    echo "GOVERSION probe requires GOTOOLCHAIN=local, got ${GOTOOLCHAIN:-unset}" >&2
    exit 7
  fi
  printf 'go` + version + `\n'
  exit 0
fi
echo "unexpected go invocation: $*" >&2
exit 9
`
	if err := os.WriteFile(filepath.Join(binDir, "go"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return binDir, calls
}

func TestGoSDKGateRejectsNonReferenceBeforeSteps(t *testing.T) {
	root := repoRoot(t)
	dir := t.TempDir()
	binDir, calls := writeFakeGo(t, dir, "1.27.4")
	cmd := exec.Command(filepath.Join(root, "scripts", "go-sdk"))
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "PATH="+binDir+":/usr/bin:/bin", "GOTOOLCHAIN=auto")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("Go 1.27.4 accepted")
	}
	text := string(out)
	for _, want := range []string{"Go 1.27.5 required", "detected: go1.27.4", `export PATH="$HOME/sdk/go1.27.5/bin:$PATH"`} {
		if !strings.Contains(text, want) {
			t.Fatalf("diagnostic missing %q: %s", want, text)
		}
	}
	callsRaw, err := os.ReadFile(calls)
	if err != nil || strings.TrimSpace(string(callsRaw)) != "env GOVERSION" {
		t.Fatalf("gate ran more than the version probe before rejecting: %q %v", callsRaw, err)
	}
}

func TestGoSDKGateAcceptsReference(t *testing.T) {
	root := repoRoot(t)
	dir := t.TempDir()
	binDir, calls := writeFakeGo(t, dir, "1.27.5")
	cmd := exec.Command(filepath.Join(root, "scripts", "go-sdk"))
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "PATH="+binDir+":/usr/bin:/bin", "GOTOOLCHAIN=auto")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("reference Go 1.27.5 rejected: %v\n%s", err, out)
	}
	callsRaw, err := os.ReadFile(calls)
	if err != nil || strings.TrimSpace(string(callsRaw)) != "env GOVERSION" {
		t.Fatalf("unexpected go invocations: %q %v", callsRaw, err)
	}
}

// TestScriptsCheckRejectsNonReferenceSDK pins I343 at the effective shared
// gate entry: scripts/check rejects a wrong Go SDK after only the local
// version probe, before mktemp, build, cache or scanner steps.
func TestScriptsCheckRejectsNonReferenceSDK(t *testing.T) {
	root := repoRoot(t)
	dir := t.TempDir()
	binDir, calls := writeFakeGo(t, dir, "1.27.4")
	cmd := exec.Command(filepath.Join(root, "scripts", "check"))
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "PATH="+binDir+":/usr/bin:/bin", "GOTOOLCHAIN=auto")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("scripts/check accepted Go 1.27.4")
	}
	text := string(out)
	for _, want := range []string{"Go 1.27.5 required", "detected: go1.27.4", `export PATH="$HOME/sdk/go1.27.5/bin:$PATH"`} {
		if !strings.Contains(text, want) {
			t.Fatalf("diagnostic missing %q: %s", want, text)
		}
	}
	for _, forbidden := range []string{"Gate logs:", "==> go build", "==> golangci-lint", "==> govulncheck"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("gate ran %q before rejecting the SDK: %s", forbidden, text)
		}
	}
	callsRaw, err := os.ReadFile(calls)
	if err != nil || strings.TrimSpace(string(callsRaw)) != "env GOVERSION" {
		t.Fatalf("scripts/check ran more than the version probe before rejecting: %q %v", callsRaw, err)
	}
}

func TestGateEntriesUseCommonGoSDKCheck(t *testing.T) {
	root := repoRoot(t)
	read := func(rel string) string {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	check := read("scripts/check")
	hook := read(".githooks/pre-commit")
	sdk := read("scripts/go-sdk")
	if !strings.Contains(check, "./scripts/go-sdk || exit 1") {
		t.Fatal("scripts/check does not call the common Go SDK gate")
	}
	if strings.Index(check, "./scripts/go-sdk") > strings.Index(check, "go env GOBIN") ||
		strings.Index(check, "./scripts/go-sdk") > strings.Index(check, "go build ./...") {
		t.Fatal("Go SDK gate must run before go env/tool setup and build")
	}
	if strings.Contains(hook, "go-sdk") {
		t.Fatal("pre-commit must not run a second direct SDK probe; scripts/check is the single gate entry")
	}
	if !strings.Contains(hook, "./scripts/check") {
		t.Fatal("pre-commit must call scripts/check for commits with staged changes")
	}
	if strings.Index(hook, "git diff-index --cached --quiet HEAD") > strings.Index(hook, "./scripts/check") {
		t.Fatal("pre-commit message-only amend fast path must stay before scripts/check")
	}
	if !strings.Contains(sdk, "GOTOOLCHAIN=local") || strings.Contains(sdk, "go install") || strings.Contains(sdk, "curl") || strings.Contains(sdk, "download") {
		t.Fatal("Go SDK gate must not download a toolchain or install anything")
	}
	if !strings.Contains(read(".github/workflows/ci.yml"), `go-version: "1.27.5"`) {
		t.Fatal("CI reference Go version drifted")
	}
	if !strings.Contains(read("go.mod"), "go 1.25.0") {
		t.Fatal("product minimum Go 1.25 must stay unchanged")
	}
}
