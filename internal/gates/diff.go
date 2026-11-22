package gates

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/fsx"
)

// tailHash hashes the full stream while retaining only the last cap bytes.
type tailHash struct {
	cap int
	buf []byte
	sum hash.Hash
}

func (t *tailHash) Write(p []byte) (int, error) {
	if t.sum == nil {
		t.sum = sha256.New()
	}
	_, _ = t.sum.Write(p)
	t.buf = append(t.buf, p...)
	if t.cap > 0 && len(t.buf) > t.cap {
		t.buf = append([]byte(nil), t.buf[len(t.buf)-t.cap:]...)
	}
	return len(p), nil
}

func (t *tailHash) digest() string {
	if t.sum == nil {
		sum := sha256.Sum256(nil)
		return hex.EncodeToString(sum[:])
	}
	return hex.EncodeToString(t.sum.Sum(nil))
}

func (t *tailHash) tailString(n int) string {
	if len(t.buf) <= n {
		return string(t.buf)
	}
	return string(t.buf[len(t.buf)-n:])
}

// writeBounded copies r to w, failing once more than max bytes flow.
func writeBounded(r io.Reader, w io.Writer, max int64) (int64, error) {
	var total int64
	buf := make([]byte, 32*1024)
	for {
		n, rerr := r.Read(buf)
		if n > 0 {
			total += int64(n)
			if total > max {
				return total, fmt.Errorf("gates: output exceeds %d bytes", max)
			}
			if _, werr := w.Write(buf[:n]); werr != nil {
				return total, werr
			}
		}
		if rerr == io.EOF {
			return total, nil
		}
		if rerr != nil {
			return total, rerr
		}
	}
}

// WorktreeChanges is the uncommitted state of the workspace: every path
// below is repo-relative, forward-slash separated.
type WorktreeChanges struct {
	Modified  []string
	Untracked []string
	Deleted   []string
}

// WorktreeSnapshot fingerprints the dirty files at one point in time.
// Comparing two snapshots attributes only changes made during an attempt,
// even when approved work from earlier tasks is still uncommitted.
type WorktreeSnapshot map[string]string

// StateDBExclusions returns the worktree-relative paths of the SQLite
// sidecar files for the state database at dbPath: the write-ahead log
// and shared-memory index. Every connection rewrites them — including
// read-only dashboard polling — so hashing them invalidates attempt
// diffs on unrelated activity. The main database file stays hashed:
// direct agent tampering with state must still fail the attempt.
// A dbPath outside the worktree yields no exclusions.
func StateDBExclusions(workDir, dbPath string) []string {
	if dbPath == "" {
		return nil
	}
	abs, err := filepath.Abs(dbPath)
	if err != nil {
		return nil
	}
	rel, err := filepath.Rel(workDir, abs)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return nil
	}
	rel = filepath.ToSlash(rel)
	return []string{rel + "-wal", rel + "-shm", rel + "-journal"}
}

// SnapshotChanges records dirty and ignored files with their content.
// Callers snapshot immediately before invoking an agent so service-owned
// writes to .vibe are already in the baseline. Paths listed in exclude
// (worktree-relative, slash-separated, e.g. StateDBExclusions) are not
// fingerprinted: volatile engine internals must not invalidate diffs.
// Symlinks outside the workspace are rejected.
func SnapshotChanges(workDir string, exclude ...string) (WorktreeSnapshot, error) {
	changes, err := CollectChanges(workDir)
	if err != nil {
		return nil, err
	}
	ignored, err := ignoredFiles(workDir)
	if err != nil {
		return nil, err
	}
	paths := append(changes.All(), ignored...)
	skip := map[string]bool{}
	for _, p := range exclude {
		skip[filepath.ToSlash(filepath.Clean(p))] = true
	}
	snapshot := make(WorktreeSnapshot, len(paths))
	for _, p := range paths {
		if skip[p] {
			continue
		}
		if _, err := fsx.Contain(workDir, p); err != nil {
			return nil, err
		}
		full := filepath.Join(workDir, filepath.FromSlash(p))
		if p != ".vibe" && !strings.HasPrefix(p, ".vibe/") {
			if err := contracts.ValidateWorkspacePath(p); err != nil {
				return nil, err
			}
		}
		info, err := os.Lstat(full)
		if os.IsNotExist(err) {
			snapshot[p] = "deleted"
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("gates: stat %q: %w", p, err)
		}
		h := sha256.New()
		_, _ = io.WriteString(h, info.Mode().String())
		if info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(full)
			if err != nil {
				return nil, fmt.Errorf("gates: read symlink %q: %w", p, err)
			}
			_, _ = io.WriteString(h, target)
		} else if info.Mode().IsRegular() {
			f, err := os.Open(full)
			if err != nil {
				return nil, fmt.Errorf("gates: open %q: %w", p, err)
			}
			_, copyErr := io.Copy(h, f)
			closeErr := f.Close()
			if copyErr != nil || closeErr != nil {
				return nil, fmt.Errorf("gates: hash %q: %v %v", p, copyErr, closeErr)
			}
		}
		snapshot[p] = hex.EncodeToString(h.Sum(nil))
	}
	return snapshot, nil
}

// skippedIgnoredDirs are package-manager dependency directories whose
// content is never agent work. Hashing tens of thousands of vendored
// files on every snapshot costs real time, and package tools rewrite
// caches during gates. Matching is by exact path segment. Build
// outputs (dist, build, out, coverage, ...) are deliberately NOT
// skipped: they can be legitimate agent deliverables, and gate writes
// there fail loudly instead of being silently ignored.
var skippedIgnoredDirs = map[string]bool{
	"node_modules": true, ".npm": true, ".yarn": true, ".pnpm-store": true,
	".venv": true, "venv": true, ".tox": true, ".nox": true,
	"__pycache__": true, ".pytest_cache": true, ".mypy_cache": true, ".ruff_cache": true,
	"vendor": true, ".bundle": true, ".gradle": true,
	// target is a compiler cache (Rust/Maven), never a deliverable: it
	// reaches gigabytes and is rewritten by every build.
	"target": true,
}

func skippedIgnoredPath(p string) bool {
	for _, seg := range strings.Split(filepath.ToSlash(p), "/") {
		if skippedIgnoredDirs[seg] {
			return true
		}
	}
	return false
}

// ignoredFiles includes user files hidden by .gitignore in the attempt
// fingerprint. Git emits NUL-delimited names so unusual filenames are
// preserved. Service state is included so agent edits to it are rejected.
// Dependency and build-cache directories are excluded (see
// skippedIgnoredDirs): they are never agent work.
func ignoredFiles(workDir string) ([]string, error) {
	cmd := exec.Command("git", "-C", workDir, "ls-files", "--others", "--ignored", "--exclude-standard", "-z")
	cmd.Env = gitEnv()
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("gates: list ignored files in %q: %w", workDir, err)
	}
	var paths []string
	for _, raw := range strings.Split(string(out), "\x00") {
		if raw == "" {
			continue
		}
		p := filepath.ToSlash(raw)
		if skippedIgnoredPath(p) {
			continue
		}
		paths = append(paths, p)
	}
	return paths, nil
}

// ChangesSince returns paths whose worktree content differs from the
// baseline, including paths that became clean or were removed.
func ChangesSince(before, after WorktreeSnapshot) WorktreeChanges {
	var out WorktreeChanges
	seen := make(map[string]bool, len(before)+len(after))
	for p := range before {
		seen[p] = true
	}
	for p := range after {
		seen[p] = true
	}
	for p := range seen {
		old, hadOld := before[p]
		newValue, hasNew := after[p]
		if hadOld != hasNew || old != newValue {
			out.Modified = append(out.Modified, p)
		}
	}
	sort.Strings(out.Modified)
	return out
}

// All returns the deduplicated sorted union of changed paths.
func (c WorktreeChanges) All() []string {
	seen := map[string]bool{}
	var out []string
	for _, p := range append(append(append([]string{}, c.Modified...), c.Untracked...), c.Deleted...) {
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

// CollectChanges snapshots `git status` in workDir. The workspace must be
// a git repository; anything else is an infrastructure error. Output is
// NUL-delimited (-z): paths are never C-quoted, and a rename/copy is
// reported as the destination followed by an extra record carrying the
// source, so the removed side stays auditable.
func CollectChanges(workDir string) (WorktreeChanges, error) {
	var changes WorktreeChanges
	// --untracked-files=all lists untracked files individually instead of
	// collapsing whole directories into "dir/".
	// Unset GIT_* overrides: an inherited GIT_DIR, GIT_WORK_TREE,
	// GIT_INDEX_FILE or GIT_OBJECT_DIRECTORY would silently redirect
	// the inspection to another repository.
	cmd := exec.Command("git", "-C", workDir, "status", "--porcelain=v1", "-z", "--untracked-files=all")
	cmd.Env = gitEnv()
	out, err := cmd.Output()
	if err != nil {
		return changes, fmt.Errorf("gates: git status in %q: %w", workDir, err)
	}
	records := strings.Split(string(out), "\x00")
	for i := 0; i < len(records); i++ {
		rec := records[i]
		if rec == "" {
			continue
		}
		if len(rec) < 4 {
			return changes, fmt.Errorf("gates: unreadable git status record %q", rec)
		}
		xy := rec[:2]
		path := filepath.ToSlash(rec[3:])
		switch {
		case xy == "??":
			changes.Untracked = append(changes.Untracked, path)
		case strings.ContainsAny(xy, "RC"):
			// The next record is the rename/copy source: audit it as a
			// deletion so the old path is visible to the diff check.
			changes.Modified = append(changes.Modified, path)
			if i+1 < len(records) && records[i+1] != "" {
				i++
				changes.Deleted = append(changes.Deleted, filepath.ToSlash(records[i]))
			}
		case strings.Contains(xy, "D"):
			changes.Deleted = append(changes.Deleted, path)
		default:
			changes.Modified = append(changes.Modified, path)
		}
	}
	sort.Strings(changes.Modified)
	sort.Strings(changes.Untracked)
	sort.Strings(changes.Deleted)
	return changes, nil
}

func gitEnv() []string {
	var filtered []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "GIT_DIR=") ||
			strings.HasPrefix(kv, "GIT_WORK_TREE=") ||
			strings.HasPrefix(kv, "GIT_INDEX_FILE=") ||
			strings.HasPrefix(kv, "GIT_OBJECT_DIRECTORY=") {
			continue
		}
		filtered = append(filtered, kv)
	}
	return filtered
}

// ValidateDiff enforces the claiming contract: every actual change must be
// claimed by the developer result, every claimed file must exist in the
// worktree, and every change must be inside the task's expected files.
// Extra work or lies both fail the attempt. All paths stay inside the
// workspace and outside reserved directories.
func ValidateDiff(workDir string, changes WorktreeChanges, claimed, expected []string) error {
	actual := changes.All()
	for _, p := range actual {
		if _, err := fsx.Contain(workDir, p); err != nil {
			return fmt.Errorf("gates: change escapes workspace: %w", err)
		}
		if err := contracts.ValidateWorkspacePath(p); err != nil {
			return fmt.Errorf("gates: forbidden change: %w", err)
		}
	}
	allowed := map[string]bool{}
	for _, p := range expected {
		allowed[normalizeClaim(p)] = true
	}
	if len(expected) > 0 && len(actual) == 0 {
		// A rework may find the task's work already done by a previous
		// attempt: the per-attempt baseline then shows no change, even
		// though the expected files are correct. Accept the no-op only
		// when every expected file exists in the worktree and every
		// claimed file is one of them; the gate and the reviewer still
		// judge the content. Anything else keeps failing here so an
		// inventing or idle agent cannot reach verifying.
		for _, p := range claimed {
			if err := contracts.ValidateWorkspacePath(p); err != nil {
				return fmt.Errorf("gates: forbidden claim: %w", err)
			}
			if !allowed[normalizeClaim(p)] {
				return fmt.Errorf("gates: no worktree changes for expected files %v (claimed file %q is not expected)", expected, p)
			}
		}
		for _, p := range expected {
			full, err := fsx.Contain(workDir, normalizeClaim(p))
			if err != nil {
				return fmt.Errorf("gates: expected file escapes workspace: %s", p)
			}
			if _, err := os.Stat(full); err != nil {
				return fmt.Errorf("gates: no worktree changes for expected files %v (missing %s)", expected, p)
			}
		}
		return nil
	}
	have := map[string]bool{}
	for _, p := range claimed {
		if err := contracts.ValidateWorkspacePath(p); err != nil {
			return fmt.Errorf("gates: forbidden claim: %w", err)
		}
		have[normalizeClaim(p)] = true
	}
	want := map[string]bool{}
	for _, p := range actual {
		want[p] = true
	}
	var undeclared, missing, unexpected []string
	for _, p := range actual {
		if !have[p] {
			undeclared = append(undeclared, p)
		}
	}
	for _, p := range claimed {
		if !want[normalizeClaim(p)] {
			missing = append(missing, p)
		}
	}
	for _, p := range actual {
		if !allowed[p] {
			unexpected = append(unexpected, p)
		}
	}
	if len(undeclared) > 0 || len(missing) > 0 || len(unexpected) > 0 {
		return fmt.Errorf("gates: diff mismatch: undeclared=%v missing=%v unexpected=%v", undeclared, missing, unexpected)
	}
	return nil
}

// normalizeClaim canonicalizes a claimed path the same way git reports
// worktree paths: no leading ./, forward slashes.
func normalizeClaim(p string) string {
	return filepath.ToSlash(filepath.Clean(p))
}

// CommandJSON renders argv for audit rows.
func CommandJSON(cmd []string) string {
	raw, err := json.Marshal(cmd)
	if err != nil {
		return "[]"
	}
	return string(raw)
}
