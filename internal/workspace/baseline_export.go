package workspace

import (
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/BoNzO/vibe-boilerplate-go/internal/fsx"
	"hash"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// BaselineLimits bound the materialized file count and raw Git blob bytes.
// Zero is never unlimited. The trusted repository's tree enumeration is not
// itself a bounded adversarial input; the source must be local and trusted.
type BaselineLimits struct {
	MaxFiles                    int
	MaxFileBytes, MaxTotalBytes int64
}

// BaselineExport describes a successfully materialized, Git-metadata-free tree.
// It is not an attestation that the tree has remained unchanged since export.
type BaselineExport struct {
	Root, Commit string
	Files        int
	Bytes        int64
}

// ExportBaseline materializes raw Git blobs from an authorized commit into a
// previously absent directory under a private, canonical host-owned parent.
// It does not run checkout filters, Git hooks, or copy the source checkout.
// The caller must hold the source lease, have durably registered the intent
// and destination, and exclude all noncooperating writers. No agent may access
// the destination until success. Failures can leave a partial directory; never
// delete or reuse it blindly. No operation in this function launches an agent.
func ExportBaseline(ctx context.Context, source *Lease, commit, destination string, limits BaselineLimits) (BaselineExport, error) {
	return exportBaseline(ctx, source, commit, destination, limits, false)
}

// ExportBaselineIndex uses the same lease, destination and tree checks as
// ExportBaseline but exposes only sorted, JSON-escaped paths to the planner.
func ExportBaselineIndex(ctx context.Context, source *Lease, commit, destination string, limits BaselineLimits) error {
	_, err := exportBaseline(ctx, source, commit, destination, limits, true)
	return err
}

func exportBaseline(ctx context.Context, source *Lease, commit, destination string, limits BaselineLimits, indexOnly bool) (BaselineExport, error) {
	if err := ctx.Err(); err != nil {
		return BaselineExport{}, err
	}
	if limits.MaxFiles < 1 || limits.MaxFiles > 100000 || limits.MaxFileBytes < 1 || limits.MaxFileBytes > 64<<20 || limits.MaxTotalBytes < 1 || limits.MaxTotalBytes > 1<<30 {
		return BaselineExport{}, errors.New("baseline export: invalid limits")
	}
	root, err := gitRoot(ctx, source)
	if err != nil {
		return BaselineExport{}, err
	}
	if err := verifyCommit(ctx, root, commit); err != nil {
		return BaselineExport{}, err
	}
	target, err := targetPath(destination)
	if err != nil {
		return BaselineExport{}, err
	}
	if target != destination || overlaps(root, target) {
		return BaselineExport{}, errors.New("baseline export: noncanonical or overlapping destination")
	}
	parent := filepath.Dir(target)
	st, err := os.Stat(parent)
	if err != nil {
		return BaselineExport{}, err
	}
	if !st.IsDir() || st.Mode().Perm()&0077 != 0 {
		return BaselineExport{}, errors.New("baseline export: parent must be private")
	}
	if _, err := os.Lstat(target); !errors.Is(err, os.ErrNotExist) {
		return BaselineExport{}, errors.New("baseline export: destination exists or cannot be inspected")
	}
	_, all, err := registered(ctx, root)
	if err != nil {
		return BaselineExport{}, err
	}
	for _, p := range all {
		if overlaps(p, target) {
			return BaselineExport{}, errors.New("baseline export: overlaps registered worktree")
		}
	}
	common, err := commonGitDir(ctx, root)
	if err != nil {
		return BaselineExport{}, err
	}
	if overlaps(common, target) {
		return BaselineExport{}, errors.New("baseline export: overlaps Git metadata")
	}
	entries, err := candidateTree(ctx, root, commit)
	if err != nil {
		return BaselineExport{}, err
	}
	if err := candidateLayout(entries); err != nil {
		return BaselineExport{}, err
	}
	if len(entries) > limits.MaxFiles {
		return BaselineExport{}, errors.New("baseline export: file count limit")
	}
	paths := make([]string, 0, len(entries))
	for p := range entries {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	sizes := make(map[string]int64, len(paths))
	var total int64
	for _, p := range paths {
		if err := ctx.Err(); err != nil {
			return BaselineExport{}, err
		}
		data, err := gitRun(ctx, root, "cat-file", "-s", entries[p].oid)
		if err != nil {
			return BaselineExport{}, err
		}
		n, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
		if err != nil || n < 0 || n > limits.MaxFileBytes || n > limits.MaxTotalBytes-total {
			return BaselineExport{}, errors.New("baseline export: blob size exceeds limits or is invalid")
		}
		sizes[p] = n
		total += n
	}
	if err := ctx.Err(); err != nil {
		return BaselineExport{}, err
	}
	if err := os.Mkdir(target, 0700); err != nil {
		return BaselineExport{}, err
	}
	if indexOnly {
		raw, err := json.MarshalIndent(paths, "", "  ")
		if err != nil || len(raw) > 16<<10 {
			return BaselineExport{}, errors.New("baseline export: planner path index exceeds limit")
		}
		return BaselineExport{}, fsx.WriteFileAtomic(filepath.Join(target, "baseline-paths.json"), raw, 0600)
	}
	dirs := map[string]bool{target: true}
	for _, p := range paths {
		if err := ctx.Err(); err != nil {
			return BaselineExport{}, err
		}
		dest := filepath.Join(target, filepath.FromSlash(p))
		dir := filepath.Dir(dest)
		if err := os.MkdirAll(dir, 0700); err != nil {
			return BaselineExport{}, err
		}
		for d := dir; d != target; d = filepath.Dir(d) {
			dirs[d] = true
		}
		if entries[p].mode == "120000" {
			if err := os.Symlink(entries[p].target, dest); err != nil {
				return BaselineExport{}, fmt.Errorf("baseline export symlink %q: %w", p, err)
			}
			continue
		}
		mode := os.FileMode(0600)
		if entries[p].mode == "100755" {
			mode = 0700
		}
		if err := exportBlob(ctx, root, entries[p].oid, dest, sizes[p], mode); err != nil {
			return BaselineExport{}, fmt.Errorf("baseline export %q: %w", p, err)
		}
	}
	// Flush every new directory from children to parents, then the trusted parent.
	order := make([]string, 0, len(dirs))
	for d := range dirs {
		order = append(order, d)
	}
	sort.Slice(order, func(i, j int) bool { return len(order[i]) > len(order[j]) })
	for _, d := range append(order, parent) {
		f, err := os.Open(d)
		if err != nil {
			return BaselineExport{}, err
		}
		if err := errors.Join(f.Sync(), f.Close()); err != nil {
			return BaselineExport{}, err
		}
	}
	if err := ctx.Err(); err != nil {
		return BaselineExport{}, err
	}
	return BaselineExport{Root: target, Commit: commit, Files: len(paths), Bytes: total}, nil
}

// exportWriter refuses excess output before writing it to the destination.
type exportWriter struct {
	w    io.Writer
	left int64
}

func (w *exportWriter) Write(p []byte) (int, error) {
	if int64(len(p)) > w.left {
		return 0, errors.New("baseline export: blob larger than advertised")
	}
	n, err := w.w.Write(p)
	w.left -= int64(n)
	return n, err
}

// exportBlob reads raw bytes, not smudged checkout content. The write cap
// remains enforced even if the blob size reported by Git was incorrect.
func exportBlob(ctx context.Context, root, oid, dest string, size int64, mode os.FileMode) (err error) {
	// Match the repository's Git object format, not a new signature scheme.
	var h hash.Hash
	switch len(oid) {
	case 40:
		h = sha1.New()
	case 64:
		h = sha256.New()
	default:
		return errors.New("baseline export: invalid Git object ID")
	}
	if _, err := fmt.Fprintf(h, "blob %d\x00", size); err != nil {
		return err
	}
	f, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	cmd := exec.CommandContext(ctx, "git", "-C", root, "-c", "core.hooksPath=/dev/null", "-c", "core.fsmonitor=false", "--no-replace-objects", "cat-file", "blob", oid)
	for _, e := range os.Environ() {
		if !strings.HasPrefix(strings.ToUpper(e), "GIT_") {
			cmd.Env = append(cmd.Env, e)
		}
	}
	cmd.Env = append(cmd.Env, "GIT_NO_LAZY_FETCH=1")
	cmd.WaitDelay = 2 * time.Second
	w := &exportWriter{w: io.MultiWriter(f, h), left: size}
	cmd.Stdout = w
	if err := cmd.Run(); err != nil {
		return err
	}
	if w.left != 0 {
		return errors.New("baseline export: blob shorter than advertised")
	}
	if hex.EncodeToString(h.Sum(nil)) != oid {
		return errors.New("baseline export: Git object digest mismatch")
	}
	if err := f.Chmod(mode); err != nil {
		return err
	}
	return f.Sync()
}
