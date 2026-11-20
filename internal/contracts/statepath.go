package contracts

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// DefaultStatePath returns the state database location for a workspace
// whose config sets no explicit storage.path: outside the worktree, in
// the OS state dir, keyed by the workspace path. Engine state must never
// live under the worktree: the gate snapshots hash worktree files, so a
// database that checkpoints mid-attempt would invalidate the attempt,
// and snapshots must not depend on storage layout choices.
func DefaultStatePath(workspace string) (string, error) {
	abs, err := filepath.Abs(workspace)
	if err != nil {
		return "", fmt.Errorf("contracts: resolve workspace: %w", err)
	}
	sum := sha256.Sum256([]byte(abs))
	dir := filepath.Join(defaultStateDir(), sanitizeWorkspaceName(abs)+"-"+hex.EncodeToString(sum[:])[:12])
	return filepath.Join(dir, "state.db"), nil
}

// defaultStateDir honors XDG_STATE_HOME on every platform, then falls
// back to the OS convention. Tests point XDG_STATE_HOME at a temp dir
// to keep state hermetic.
func defaultStateDir() string {
	if h := os.Getenv("XDG_STATE_HOME"); h != "" {
		return filepath.Join(h, "vibe")
	}
	if runtime.GOOS == "windows" {
		if h := os.Getenv("LOCALAPPDATA"); h != "" {
			return filepath.Join(h, "vibe")
		}
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		// Last resort: a state dir next to the OS temp dir is still
		// outside every worktree.
		return filepath.Join(os.TempDir(), "vibe-state")
	}
	return filepath.Join(home, ".local", "state", "vibe")
}

// sanitizeWorkspaceName keeps a human-readable workspace prefix for the
// state directory. The hash suffix disambiguates; this is cosmetic only.
func sanitizeWorkspaceName(abs string) string {
	base := filepath.Base(abs)
	if base == "" || base == "." || base == string(filepath.Separator) {
		base = "ws"
	}
	var b strings.Builder
	for _, r := range base {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteRune('_')
		}
	}
	name := b.String()
	if len(name) > 32 {
		name = name[:32]
	}
	if name == "" {
		name = "ws"
	}
	return name
}
