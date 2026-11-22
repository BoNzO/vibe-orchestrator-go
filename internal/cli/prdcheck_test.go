package cli_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/cli"
)

const prdValid = "# PRD\n\n| FR-01 | P0 | Build a greeter | greeting.txt exists |\n| NFR-01 | P1 | Fast startup | starts in 1s |\n"

const prdNoIDs = "# PRD\n\nBuild a greeter that starts fast.\n"

const prdStray = "# PRD\n\n| FR-01 | P0 | Build a greeter | greeting.txt exists |\n| fr-02 | P1 | Starts fast | starts in 1s |\n"

func writePRD(t *testing.T, dir, content string) string {
	t.Helper()
	path := filepath.Join(dir, "prd.md")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// snapshotFiles records every non-git file so the read-only guarantee
// (I14) is checkable: after a check the workspace must be identical.
func snapshotFiles(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, rerr := filepath.Rel(dir, path)
		if rerr != nil {
			return rerr
		}
		if rel == ".git" || strings.HasPrefix(rel, ".git"+string(os.PathSeparator)) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if info.IsDir() {
			return nil
		}
		raw, rerr := os.ReadFile(path)
		if rerr != nil {
			return rerr
		}
		sum := sha256.Sum256(raw)
		out[rel] = hex.EncodeToString(sum[:])
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func assertSameFiles(t *testing.T, before map[string]string, dir string) {
	t.Helper()
	after := snapshotFiles(t, dir)
	if len(before) != len(after) {
		t.Fatalf("workspace changed: %d files before, %d after", len(before), len(after))
	}
	for rel, sum := range before {
		if after[rel] != sum {
			t.Fatalf("workspace changed: %s differs", rel)
		}
	}
}

func TestPRDCheckValid(t *testing.T) {
	ws := t.TempDir()
	chdir(t, ws)
	prd := writePRD(t, ws, prdValid)
	code, out, errOut := runCLI(t, "prd", "check", "--prd", prd)
	if code != cli.ExitOK {
		t.Fatalf("exit %d\n%s", code, errOut)
	}
	if !strings.Contains(out, "ok prd: 2 requirement ID(s): FR-01, NFR-01") {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestPRDCheckRejects(t *testing.T) {
	ws := t.TempDir()
	chdir(t, ws)
	for _, tc := range []struct {
		name    string
		content string
		want    string
	}{
		{"no IDs", prdNoIDs, "no requirement IDs"},
		{"stray scheme", prdStray, "mixes ID schemes"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prd := writePRD(t, ws, tc.content)
			before := snapshotFiles(t, ws)
			code, _, errOut := runCLI(t, "prd", "check", "--prd", prd)
			if code != cli.ExitError {
				t.Fatalf("exit %d, want %d", code, cli.ExitError)
			}
			if !strings.Contains(errOut, tc.want) {
				t.Fatalf("stderr missing %q: %q", tc.want, errOut)
			}
			assertSameFiles(t, before, ws)
		})
	}
}

func TestPRDCheckFileErrors(t *testing.T) {
	ws := t.TempDir()
	chdir(t, ws)
	if code, _, _ := runCLI(t, "prd", "check"); code != cli.ExitError {
		t.Fatalf("missing --prd: exit %d", code)
	}
	if code, _, errOut := runCLI(t, "prd", "check", "--prd", filepath.Join(ws, "missing.md")); code != cli.ExitError || !strings.Contains(errOut, "read PRD") {
		t.Fatalf("missing file: exit %d: %q", code, errOut)
	}
	empty := writePRD(t, ws, "")
	if code, _, errOut := runCLI(t, "prd", "check", "--prd", empty); code != cli.ExitError || !strings.Contains(errOut, "empty") {
		t.Fatalf("empty file: exit %d: %q", code, errOut)
	}
	if code, _, errOut := runCLI(t, "prd", "check", "--prd", ws); code != cli.ExitError || !strings.Contains(errOut, "not a regular file") {
		t.Fatalf("directory: exit %d: %q", code, errOut)
	}
	if code, _, _ := runCLI(t, "prd", "frobnicate"); code != cli.ExitError {
		t.Fatalf("unknown subcommand: exit %d", code)
	}
}

func TestPRDCheckJSON(t *testing.T) {
	ws := t.TempDir()
	chdir(t, ws)
	prd := writePRD(t, ws, prdValid)
	code, out, _ := runCLI(t, "prd", "check", "--prd", prd, "--json")
	if code != cli.ExitOK {
		t.Fatalf("exit %d", code)
	}
	var res struct {
		PRD          string   `json:"prd"`
		Requirements []string `json:"requirements"`
		Stray        []string `json:"stray"`
		OK           bool     `json:"ok"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
	if !res.OK || len(res.Requirements) != 2 || res.Requirements[0] != "FR-01" {
		t.Fatalf("unexpected payload: %+v", res)
	}

	prdBad := writePRD(t, ws, prdNoIDs)
	code, out, _ = runCLI(t, "prd", "check", "--prd", prdBad, "--json")
	if code != cli.ExitError {
		t.Fatalf("invalid PRD: exit %d", code)
	}
	res = struct {
		PRD          string   `json:"prd"`
		Requirements []string `json:"requirements"`
		Stray        []string `json:"stray"`
		OK           bool     `json:"ok"`
	}{}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
	if res.OK || res.Requirements == nil || res.Stray == nil {
		t.Fatalf("unexpected payload: %+v", res)
	}
	// --json emits exactly one document, so --suggest is refused.
	if code, _, _ := runCLI(t, "prd", "check", "--prd", prd, "--json", "--suggest"); code != cli.ExitError {
		t.Fatalf("--json --suggest: exit %d", code)
	}
}

// A valid PRD never spends a model call: the executable is missing, so
// any invocation would fail loudly.
func TestPRDCheckSuggestSkippedWhenValid(t *testing.T) {
	dir := mkws(t)
	chdir(t, dir)
	if code, _, errOut := runCLI(t, "init"); code != cli.ExitOK {
		t.Fatalf("init: exit %d\n%s", code, errOut)
	}
	writeConfig(t, dir, "/nonexistent/opencode")
	writePRD(t, dir, prdValid)
	code, _, errOut := runCLI(t, "prd", "check", "--prd", "prd.md", "--suggest")
	if code != cli.ExitOK {
		t.Fatalf("exit %d\n%s", code, errOut)
	}
}

// The suggestion path spends one architect call in a temp dir: the model
// text reaches stdout, the exit stays 1 (advice is not a fix), and the
// workspace is byte-identical afterwards.
func TestPRDCheckSuggest(t *testing.T) {
	fake := buildFakeCLI(t)
	dir := initWs(t, fake)
	t.Setenv("FAKECLI_TEXT", "Suggested table:\n| FR-01 | P0 | Build a greeter | greeting.txt exists |")
	writePRD(t, dir, prdNoIDs)
	before := snapshotFiles(t, dir)
	code, out, _ := runCLI(t, "prd", "check", "--prd", "prd.md", "--suggest")
	if code != cli.ExitError {
		t.Fatalf("exit %d, want %d (suggestion is advice, not a fix)", code, cli.ExitError)
	}
	if !strings.Contains(out, "--- suggested requirements (m/x) ---") || !strings.Contains(out, "Suggested table:") {
		t.Fatalf("suggestion missing from stdout: %q", out)
	}
	assertSameFiles(t, before, dir)
}

func TestPRDCheckSuggestNeedsConfig(t *testing.T) {
	ws := t.TempDir()
	chdir(t, ws)
	writePRD(t, ws, prdNoIDs)
	before := snapshotFiles(t, ws)
	code, _, errOut := runCLI(t, "prd", "check", "--prd", "prd.md", "--suggest")
	if code != cli.ExitError || !strings.Contains(errOut, "vibe init") {
		t.Fatalf("exit %d: %q", code, errOut)
	}
	assertSameFiles(t, before, ws)
}

// A CLI that cannot report its version cannot back an audited call.
func TestPRDCheckSuggestProbeFailure(t *testing.T) {
	dir := initWs(t, "false")
	writePRD(t, dir, prdNoIDs)
	code, _, errOut := runCLI(t, "prd", "check", "--prd", "prd.md", "--suggest")
	if code != cli.ExitError || !strings.Contains(errOut, "opencode auth login") {
		t.Fatalf("exit %d: %q", code, errOut)
	}
}
