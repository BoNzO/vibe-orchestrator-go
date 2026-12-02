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

// RunDir resolves a single run's artifact directory without allowing
// path segments or symlinks to redirect writes outside .vibe/runs. The
// directory tree is created owner-only: plan and serve must work on a
// workspace that only has vibe.yaml, without requiring init first.
// ValidateRunID accepts exactly one safe path component.
func ValidateRunID(runID string) error {
	if runID == "" || runID == "." || runID == ".." || strings.ContainsAny(runID, "/\\") || strings.ContainsRune(runID, 0) {
		return fmt.Errorf("invalid run id %q: expected one path component", runID)
	}
	return nil
}

func RunDir(workspace, runID string) (string, error) {
	if err := ValidateRunID(runID); err != nil {
		return "", err
	}
	root := filepath.Join(workspace, ".vibe", "runs")
	if err := os.MkdirAll(root, 0o700); err != nil {
		return "", err
	}
	realWorkspace, err := filepath.EvalSymlinks(workspace)
	if err != nil {
		return "", err
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	if realRoot != filepath.Join(realWorkspace, ".vibe", "runs") {
		return "", fmt.Errorf("run artifacts directory is redirected")
	}
	full := filepath.Join(root, runID)
	if info, err := os.Lstat(full); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("run directory %q is a symlink", runID)
	} else if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	return Contain(root, full)
}

// ResolveRunDir validates the run id and returns the run directory path
// without creating anything. Reads must use this instead of RunDir: a
// GET must never materialize state on disk. The subsequent Contain (or
// the file read itself) fails when the run directory is absent.
func ResolveRunDir(workspace, runID string) (string, error) {
	if runID == "" || runID == "." || runID == ".." || strings.ContainsAny(runID, `/\\`) {
		return "", fmt.Errorf("invalid run id %q: expected one path component", runID)
	}
	return filepath.Join(workspace, ".vibe", "runs", runID), nil
}

// RemoveRunDir deletes a single run's artifact directory and nothing
// else. It applies the same redirect checks as RunDir but creates
// nothing: removing a run whose directory is already gone succeeds.
func RemoveRunDir(workspace, runID string) error {
	if runID == "" || runID == "." || runID == ".." || strings.ContainsAny(runID, `/\\`) {
		return fmt.Errorf("invalid run id %q: expected one path component", runID)
	}
	root := filepath.Join(workspace, ".vibe", "runs")
	full := filepath.Join(root, runID)
	if info, err := os.Lstat(full); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	} else if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("run directory %q is a symlink", runID)
	}
	realWorkspace, err := filepath.EvalSymlinks(workspace)
	if err != nil {
		// The workspace itself is gone: nothing to remove.
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		// No runs root, no artifacts.
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if realRoot != filepath.Join(realWorkspace, ".vibe", "runs") {
		return fmt.Errorf("run artifacts directory is redirected")
	}
	if _, err := Contain(root, runID); err != nil {
		return err
	}
	return os.RemoveAll(full)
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
