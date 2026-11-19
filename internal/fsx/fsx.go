// Package fsx has small filesystem safety helpers: path containment
// with symlink resolution and atomic file writes.
package fsx

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Contain resolves p against root (following symlinks) and returns the
// absolute path only if it stays inside root.
func Contain(root, p string) (string, error) {
	absRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", fmt.Errorf("fsx: resolve root: %w", err)
	}
	joined := p
	if !filepath.IsAbs(p) {
		joined = filepath.Join(absRoot, p)
	}
	// Resolve the deepest existing ancestor, then rejoin the remainder,
	// so non-existent paths and symlinked parents are handled.
	rest := []string{}
	cursor := joined
	for {
		if _, err := os.Lstat(cursor); err == nil {
			break
		}
		parent := filepath.Dir(cursor)
		if parent == cursor {
			return "", fmt.Errorf("fsx: cannot resolve %q", p)
		}
		rest = append([]string{filepath.Base(cursor)}, rest...)
		cursor = parent
	}
	resolved, err := filepath.EvalSymlinks(cursor)
	if err != nil {
		return "", fmt.Errorf("fsx: resolve path: %w", err)
	}
	abs, err := filepath.Abs(filepath.Join(append([]string{resolved}, rest...)...))
	if err != nil {
		return "", fmt.Errorf("fsx: absolutize: %w", err)
	}
	if abs != absRoot && !strings.HasPrefix(abs, absRoot+string(os.PathSeparator)) {
		return "", fmt.Errorf("fsx: path escapes workspace root: %q", p)
	}
	return abs, nil
}

// WriteFileAtomic writes data with perm via a temp file plus rename,
// so readers never observe a partial file. Missing parents are created.
// The file is fsynced before the rename and the directory afterwards, so
// a crash cannot lose committed run artifacts (prompts, snapshots).
func WriteFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	// Runtime artifacts (prompts, snapshots) live here: the directory
	// itself is owner-only so filenames leak nothing to other users.
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("fsx: mkdir: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return fmt.Errorf("fsx: temp file: %w", err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("fsx: write: %w", err)
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("fsx: chmod: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("fsx: sync: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("fsx: close: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("fsx: rename: %w", err)
	}
	if dh, err := os.Open(dir); err == nil {
		_ = dh.Sync()
		_ = dh.Close()
	}
	return nil
}
