package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
)

// resolveDBPath selects the state database. The legacy in-worktree file
// must be reused (with a warning on the injected writer) instead of
// silently forking state into the new default location.
func TestResolveDBPath(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	ws := t.TempDir()

	// Explicit relative path: resolved against the workspace.
	got, err := resolveDBPath(ws, ".vibe/state.db", nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(ws, ".vibe", "state.db"); got != want {
		t.Fatalf("relative path: got %s want %s", got, want)
	}

	// Empty config with no legacy database: the outside default.
	defaultPath, err := contracts.DefaultStatePath(ws)
	if err != nil {
		t.Fatal(err)
	}
	got, err = resolveDBPath(ws, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != defaultPath {
		t.Fatalf("default path: got %s want %s", got, defaultPath)
	}

	// Legacy database present: reused, and the warning goes to the writer.
	legacy := filepath.Join(ws, ".vibe", "state.db")
	if err := os.MkdirAll(filepath.Dir(legacy), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	var warn bytes.Buffer
	got, err = resolveDBPath(ws, "", &warn)
	if err != nil {
		t.Fatal(err)
	}
	// fsx.Contain resolves symlinks (macOS /var -> /private/var), so the
	// comparison must be on resolved paths.
	wantLegacy, err := filepath.EvalSymlinks(legacy)
	if err != nil {
		t.Fatal(err)
	}
	if got != wantLegacy {
		t.Fatalf("legacy database must be reused: got %s want %s", got, wantLegacy)
	}
	if !strings.Contains(warn.String(), "legacy in-worktree state database") {
		t.Fatalf("warning must be written to the injected writer: %q", warn.String())
	}

	// Once the default exists it wins: no fork back to the legacy file.
	if err := os.MkdirAll(filepath.Dir(defaultPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(defaultPath, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err = resolveDBPath(ws, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != defaultPath {
		t.Fatalf("existing default must win: got %s want %s", got, defaultPath)
	}
}
