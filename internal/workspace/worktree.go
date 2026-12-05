package workspace

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Worktree describes a registered detached checkout. Head is the observed
// commit, not an authorization to discard changes or a durable checkpoint.
type Worktree struct {
	Path string
	Head string
}

// gitRun uses the trusted host Git installation and repository configuration.
// Callers must trust checkout filters and the repository's administrative data.
// The controller must supply a trusted host environment. GIT_* overrides
// are stripped; Git hooks, fsmonitor and replacement objects are disabled.
// Optional index refresh writes are disabled so host inventory cannot replace
// the index while the guest reads the same repository through a shared mount.
func gitRun(ctx context.Context, root string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"--no-optional-locks", "-C", root, "-c", "core.hooksPath=/dev/null", "-c", "core.fsmonitor=false", "--no-replace-objects"}, args...)...)
	for _, e := range os.Environ() {
		if !strings.HasPrefix(strings.ToUpper(e), "GIT_") {
			cmd.Env = append(cmd.Env, e)
		}
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

func repositoryRoot(ctx context.Context, root string) (string, error) {
	out, err := gitRun(ctx, root, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(strings.TrimSuffix(string(out), "\n"))
}

func gitRoot(ctx context.Context, lease *Lease) (string, error) {
	if lease == nil || lease.Root() == "" {
		return "", errors.New("source workspace lease required")
	}
	root := lease.Root()
	actual, err := repositoryRoot(ctx, root)
	if err != nil {
		return "", err
	}
	if actual != root {
		return "", errors.New("lease must cover the Git worktree root")
	}
	return root, nil
}

func commonGitDir(ctx context.Context, root string) (string, error) {
	out, err := gitRun(ctx, root, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(strings.TrimSuffix(string(out), "\n"))
}

func overlaps(a, b string) bool {
	within := func(parent, child string) bool {
		r, err := filepath.Rel(parent, child)
		return err == nil && r != ".." && !strings.HasPrefix(r, ".."+string(filepath.Separator))
	}
	return within(a, b) || within(b, a)
}

// targetPath requires a pre-existing trusted parent and rejects a symlink leaf.
func targetPath(path string) (string, error) {
	if path == "" || !filepath.IsAbs(path) {
		return "", errors.New("absolute worktree destination required")
	}
	path = filepath.Clean(path)
	parent, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return "", err
	}
	p := filepath.Join(parent, filepath.Base(path))
	st, err := os.Lstat(p)
	if err == nil && (st.Mode()&os.ModeSymlink != 0 || !st.IsDir()) {
		return "", errors.New("destination is not a real directory")
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	return p, nil
}

// registered reads Git's NUL-delimited inventory, including paths with spaces.
func registered(ctx context.Context, root string) ([]Worktree, []string, error) {
	out, err := gitRun(ctx, root, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return nil, nil, err
	}
	var detached []Worktree
	var all []string
	var item Worktree
	isDetached := false
	for _, field := range strings.Split(string(out), "\x00") {
		switch {
		case strings.HasPrefix(field, "worktree "):
			item = Worktree{Path: strings.TrimPrefix(field, "worktree ")}
			all = append(all, item.Path)
		case strings.HasPrefix(field, "HEAD "):
			item.Head = strings.TrimPrefix(field, "HEAD ")
		case field == "detached":
			isDetached = true
		case field == "":
			if isDetached && item.Path != "" && item.Head != "" {
				detached = append(detached, item)
			}
			item = Worktree{}
			isDetached = false
		}
	}
	return detached, all, nil
}

// CreateWorktree creates a detached checkout of the clean source HEAD. The
// caller must hold a live source lease and serialize administrative operations
// on the common Git directory. Destination must be under a trusted directory
// outside every registered worktree and Git administration directory. Persist
// an execution intent before calling in production; errors may leave artifacts.
func CreateWorktree(ctx context.Context, lease *Lease, destination string) (Worktree, error) {
	root, target, err := prepareWorktree(ctx, lease, destination)
	if err != nil {
		return Worktree{}, err
	}
	status, err := gitRun(ctx, root, "status", "--porcelain=v1", "-z", "--untracked-files=all", "--ignore-submodules=none")
	if err != nil {
		return Worktree{}, err
	}
	if len(status) != 0 {
		return Worktree{}, errors.New("source worktree is dirty")
	}
	head, err := gitRun(ctx, root, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return Worktree{}, err
	}
	baseline := strings.TrimSpace(string(head))
	return addDetachedWorktree(ctx, lease, root, target, baseline)
}

func prepareWorktree(ctx context.Context, lease *Lease, destination string) (string, string, error) {
	root, err := gitRoot(ctx, lease)
	if err != nil {
		return "", "", err
	}
	target, err := targetPath(destination)
	if err != nil {
		return "", "", err
	}
	if _, err := os.Lstat(target); !errors.Is(err, os.ErrNotExist) {
		return "", "", errors.New("destination must not exist")
	}
	_, all, err := registered(ctx, root)
	if err != nil {
		return "", "", err
	}
	for _, p := range all {
		if overlaps(p, target) {
			return "", "", errors.New("destination overlaps a registered worktree")
		}
	}
	commonPath, err := commonGitDir(ctx, root)
	if err != nil {
		return "", "", err
	}
	if overlaps(commonPath, target) {
		return "", "", errors.New("destination overlaps Git metadata")
	}
	return root, target, nil
}

func addDetachedWorktree(ctx context.Context, lease *Lease, root, target, baseline string) (Worktree, error) {
	if _, err := gitRun(ctx, root, "worktree", "add", "--detach", "--", target, baseline); err != nil {
		return Worktree{}, err
	}
	w, err := InspectWorktree(ctx, lease, target)
	if err != nil {
		return Worktree{}, err
	}
	if w.Head != baseline {
		return Worktree{}, errors.New("created worktree HEAD differs from baseline")
	}
	return w, nil
}

// InspectWorktree discovers an existing registered detached worktree by exact
// path, without adopting it or authorizing execution. The caller must compare
// its identity to a durable intent and reconcile any surviving workers.
func InspectWorktree(ctx context.Context, lease *Lease, destination string) (Worktree, error) {
	root, err := gitRoot(ctx, lease)
	if err != nil {
		return Worktree{}, err
	}
	target, err := targetPath(destination)
	if err != nil {
		return Worktree{}, err
	}
	if _, err := os.Stat(target); err != nil {
		return Worktree{}, err
	}
	detached, _, err := registered(ctx, root)
	if err != nil {
		return Worktree{}, err
	}
	for _, w := range detached {
		if w.Path == target && w.Path != root {
			actual, err := repositoryRoot(ctx, target)
			if err != nil {
				return Worktree{}, err
			}
			if actual != target {
				return Worktree{}, errors.New("registered checkout root mismatch")
			}
			sourceCommon, err := commonGitDir(ctx, root)
			if err != nil {
				return Worktree{}, err
			}
			targetCommon, err := commonGitDir(ctx, target)
			if err != nil {
				return Worktree{}, err
			}
			if targetCommon != sourceCommon {
				return Worktree{}, errors.New("registered checkout belongs to another repository")
			}
			head, err := gitRun(ctx, target, "rev-parse", "--verify", "HEAD^{commit}")
			if err != nil {
				return Worktree{}, err
			}
			if strings.TrimSpace(string(head)) != w.Head {
				return Worktree{}, errors.New("registered checkout HEAD mismatch")
			}
			return w, nil
		}
	}
	return Worktree{}, errors.New("destination is not a registered detached worktree")
}

// RemoveBaselineWorktree removes only an unchanged detached checkout of the
// explicitly supplied baseline. It refuses dirty, ignored or advanced work,
// and never forces removal. Caller must prove ownership, stop all workers and
// hold both source and target leases; this is not a run deletion API.
func RemoveBaselineWorktree(ctx context.Context, source, target *Lease, expectedBaseline string) error {
	if target == nil || target.Root() == "" {
		return errors.New("target workspace lease required")
	}
	w, err := InspectWorktree(ctx, source, target.Root())
	if err != nil {
		return err
	}
	if expectedBaseline == "" || w.Head != expectedBaseline {
		return errors.New("worktree HEAD differs from authorized baseline")
	}
	status, err := gitRun(ctx, w.Path, "status", "--porcelain=v1", "-z", "--untracked-files=all", "--ignored", "--ignore-submodules=none")
	if err != nil {
		return err
	}
	if len(status) != 0 {
		return errors.New("worktree contains changes or ignored files")
	}
	_, err = gitRun(ctx, source.Root(), "worktree", "remove", "--", w.Path)
	return err
}

// CreateExecutionClone creates a disposable execution repository from the
// authoritative source at the immutable baseline. The original repository is not
// modified; the clone owns its candidate commits and private refs.
func CreateExecutionClone(ctx context.Context, source, destination, baseline string) error {
	if _, err := os.Lstat(destination); !errors.Is(err, os.ErrNotExist) {
		return errors.New("execution clone destination must not exist")
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0o700); err != nil {
		return err
	}
	if _, err := gitRun(ctx, filepath.Dir(source), "clone", "--quiet", "--no-hardlinks", "--", source, destination); err != nil {
		return err
	}
	if err := os.Chmod(destination, 0o700); err != nil {
		return err
	}
	// Local clone may omit private checkpoint refs; fetch them explicitly when
	// the authorized baseline is not reachable from cloned branches.
	if _, err := gitRun(ctx, destination, "cat-file", "-e", baseline+"^{commit}"); err != nil {
		if _, ferr := gitRun(ctx, destination, "fetch", "--quiet", "--no-tags", source, "+refs/vibe/*:refs/vibe/*"); ferr != nil {
			return ferr
		}
	}
	if _, err := gitRun(ctx, destination, "checkout", "--detach", baseline); err != nil {
		return err
	}
	status, err := gitRun(ctx, destination, "status", "--porcelain=v1", "--untracked-files=all")
	if err != nil || len(status) != 0 {
		return errors.New("execution clone is not clean")
	}
	return nil
}

// CheckoutExecutionBase makes a disposable execution clone match the authorized
// base. It never touches the authoritative source.
func CheckoutExecutionBase(ctx context.Context, repo, baseline string) error {
	if _, err := gitRun(ctx, repo, "checkout", "--detach", baseline); err != nil {
		return err
	}
	status, err := gitRun(ctx, repo, "status", "--porcelain=v1", "--untracked-files=all")
	if err != nil || len(status) != 0 {
		return errors.New("execution clone is not clean after checkout")
	}
	return nil
}
