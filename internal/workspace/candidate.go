package workspace

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// CandidateChange is an exact owner-authorized path. Delete removes a tracked
// baseline file; otherwise the raw bytes are taken from the stopped agent tree.
// The controller, not the agent, must authorize this list against task scope.
type CandidateChange struct {
	Path   string
	Delete bool
}

// CandidateLimits bound imported paths and bytes, not total repository size.
// All limits must be positive; zero is not an unlimited setting.
type CandidateLimits struct {
	MaxChanges    int
	MaxFileBytes  int64
	MaxTotalBytes int64
}

type candidateEntry struct{ mode, oid, target string }

// ValidateCandidatePath deliberately accepts a portable ASCII subset. Ambiguous
// names are rejected rather than normalized or interpreted as Git pathspecs.
// Plans, task scopes and candidate changes all use this same predicate so an
// authorized path can never be rejected only after a worker has run.
func ValidateCandidatePath(path string) error { return candidatePath(path) }

func candidatePath(path string) error {
	if len(path) == 0 || len(path) > 4096 {
		return errors.New("invalid candidate path length")
	}
	for _, part := range strings.Split(path, "/") {
		lower := strings.ToLower(part)
		if part == "" || len(part) > 255 || part == "." || part == ".." || lower == ".git" || strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") || strings.HasPrefix(part, " ") {
			return fmt.Errorf("unsafe candidate path %q", path)
		}
		stem, _, _ := strings.Cut(lower, ".")
		switch stem {
		case "con", "prn", "aux", "nul", "com1", "com2", "com3", "com4", "com5", "com6", "com7", "com8", "com9", "lpt1", "lpt2", "lpt3", "lpt4", "lpt5", "lpt6", "lpt7", "lpt8", "lpt9":
			return fmt.Errorf("reserved candidate path %q", path)
		}
		for _, c := range part {
			switch {
			case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '.', c == '_', c == '-', c == ' ', c == '(', c == ')', c == '[', c == ']':
			default:
				return fmt.Errorf("unsupported candidate path %q", path)
			}
		}
	}
	return nil
}

// candidateTree reads only trusted Git objects. Safe relative symlinks are
// preserved; gitlinks and special entries remain outside this import contract.
// ValidateCandidateChanges applies the same portable path and case-folded
// duplicate rules used by ImportCandidate before any external effect is
// authorized or any runtime is launched.
func ValidateCandidateChanges(changes []CandidateChange) error {
	seen := make(map[string]bool, len(changes))
	for _, change := range changes {
		if err := candidatePath(change.Path); err != nil {
			return err
		}
		folded := strings.ToLower(change.Path)
		if seen[folded] {
			return errors.New("duplicate candidate change")
		}
		seen[folded] = true
	}
	return nil
}

func candidateTree(ctx context.Context, root, base string) (map[string]candidateEntry, error) {
	out, err := gitRun(ctx, root, "ls-tree", "-r", "-z", base)
	if err != nil {
		return nil, err
	}
	entries := make(map[string]candidateEntry)
	for _, record := range strings.Split(string(out), "\x00") {
		if record == "" {
			continue
		}
		meta, path, ok := strings.Cut(record, "\t")
		fields := strings.Fields(meta)
		if !ok || len(fields) != 3 || fields[1] != "blob" || (fields[0] != "100644" && fields[0] != "100755" && fields[0] != "120000") {
			return nil, errors.New("unsupported baseline tree entry")
		}
		if err := candidatePath(path); err != nil {
			return nil, err
		}
		entry := candidateEntry{mode: fields[0], oid: fields[2]}
		if fields[0] == "120000" {
			target, err := candidateSymlinkBlob(ctx, root, fields[2])
			if err != nil {
				return nil, err
			}
			entry.target = target
		}
		entries[path] = entry
	}
	return entries, nil
}

func candidateSymlinkBlob(ctx context.Context, root, oid string) (string, error) {
	sizeOut, err := gitRun(ctx, root, "cat-file", "-s", oid)
	if err != nil {
		return "", err
	}
	size, err := strconv.ParseInt(strings.TrimSpace(string(sizeOut)), 10, 64)
	if err != nil || size < 1 || size > 4096 {
		return "", errors.New("unsafe baseline symlink target length")
	}
	raw, err := gitRun(ctx, root, "cat-file", "blob", oid)
	if err != nil {
		return "", err
	}
	if int64(len(raw)) != size {
		return "", errors.New("baseline symlink target size mismatch")
	}
	return string(raw), nil
}

// Check directory aliases, file/directory conflicts and safe baseline symlinks.
func candidateLayout(entries map[string]candidateEntry) error {
	seen := make(map[string]string)
	for path := range entries {
		for p := path; p != "."; p = filepath.Dir(p) {
			folded := strings.ToLower(p)
			if previous, ok := seen[folded]; ok && previous != p {
				return fmt.Errorf("case collision: %q and %q", previous, p)
			}
			seen[folded] = p
			if p != path {
				if _, ok := entries[p]; ok {
					return fmt.Errorf("file/directory conflict: %q", p)
				}
			}
		}
	}
	for path, entry := range entries {
		if entry.mode == "120000" {
			if err := candidateSafeSymlink(path, entry.target, entries); err != nil {
				return err
			}
		}
	}
	return nil
}

func candidateSafeSymlink(link, target string, entries map[string]candidateEntry) error {
	if target == "" || len(target) > 4096 || strings.HasPrefix(target, "/") || strings.ContainsAny(target, "\\\x00\r\n") {
		return fmt.Errorf("unsafe baseline symlink target for %q", link)
	}
	parts := make([]string, 0)
	if dir := path.Dir(link); dir != "." {
		parts = append(parts, strings.Split(dir, "/")...)
	}
	for _, part := range strings.Split(target, "/") {
		if part == "" {
			return fmt.Errorf("unsafe baseline symlink target for %q", link)
		}
		if part == "." {
			continue
		}
		if part == ".." {
			if len(parts) == 0 {
				return fmt.Errorf("escaping baseline symlink target for %q", link)
			}
			parts = parts[:len(parts)-1]
			continue
		}
		if err := candidatePath(part); err != nil {
			return fmt.Errorf("unsafe baseline symlink target for %q: %w", link, err)
		}
		parts = append(parts, part)
	}
	if len(parts) == 0 {
		return fmt.Errorf("unsafe baseline symlink target for %q", link)
	}
	resolved := strings.Join(parts, "/")
	if entry, ok := entries[resolved]; ok {
		if entry.mode == "120000" {
			return fmt.Errorf("chained baseline symlink target for %q", link)
		}
		return nil
	}
	prefix := resolved + "/"
	for candidate := range entries {
		if strings.HasPrefix(candidate, prefix) {
			return nil
		}
	}
	return fmt.Errorf("dangling baseline symlink target for %q", link)
}

// candidateGit never runs Git in the agent tree. Its temporary index and
// identity are selected by the trusted controller; stdin carries raw data.
func candidateGit(ctx context.Context, root, index string, input []byte, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", root, "-c", "core.hooksPath=/dev/null", "-c", "core.fsmonitor=false", "-c", "core.ignorecase=false", "-c", "core.protectHFS=true", "-c", "core.protectNTFS=true", "-c", "commit.gpgsign=false", "--no-replace-objects"}, args...)...)
	for _, e := range os.Environ() {
		if !strings.HasPrefix(strings.ToUpper(e), "GIT_") {
			cmd.Env = append(cmd.Env, e)
		}
	}
	cmd.Env = append(cmd.Env, "GIT_INDEX_FILE="+index, "GIT_AUTHOR_NAME=Vibe Orchestrator", "GIT_AUTHOR_EMAIL=vibe@localhost.invalid", "GIT_COMMITTER_NAME=Vibe Orchestrator", "GIT_COMMITTER_EMAIL=vibe@localhost.invalid", "GIT_AUTHOR_DATE=2000-01-01T00:00:00Z", "GIT_COMMITTER_DATE=2000-01-01T00:00:00Z")
	cmd.Stdin = bytes.NewReader(input)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("candidate git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(string(out)), nil
}

var errAbsentStagePath = errors.New("missing stage path")

// ErrNoWorkerCandidate indicates a deterministic omission before any candidate write.
var ErrNoWorkerCandidate = errors.New("worker produced no importable candidate")

// candidateRead assumes stopped workers and stable ancestry, verified by the
// controller. It rejects links, special files and device boundaries. The leaf
// is opened without following symlinks and checked again before reading.
func candidateRead(root, path string, limit int64) ([]byte, string, error) {
	info, err := os.Lstat(root)
	if err != nil {
		return nil, "", err
	}
	if !info.IsDir() {
		return nil, "", errors.New("invalid agent root")
	}
	current := root
	parts := strings.Split(path, "/")
	for i, part := range parts {
		current = filepath.Join(current, part)
		st, err := os.Lstat(current)
		if errors.Is(err, os.ErrNotExist) {
			return nil, "", errors.Join(errAbsentStagePath, err)
		}
		if err != nil {
			return nil, "", err
		}
		if !candidateSameDevice(info, st) {
			return nil, "", errors.New("candidate crosses device boundary")
		}
		if i < len(parts)-1 {
			if !st.IsDir() {
				return nil, "", errors.New("candidate ancestor is not a directory")
			}
			continue
		}
		if !candidateRegular(st) || st.Size() > limit {
			return nil, "", errors.New("unsafe or oversized candidate file")
		}
		f, err := openCandidateFile(current)
		if err != nil {
			return nil, "", err
		}
		opened, err := f.Stat()
		if err != nil || !os.SameFile(st, opened) || !candidateRegular(opened) || opened.Size() > limit {
			return nil, "", errors.Join(errors.New("candidate file changed during open"), err, f.Close())
		}
		data, err := io.ReadAll(io.LimitReader(f, limit+1))
		after, statErr := f.Stat()
		closeErr := f.Close()
		if err != nil || statErr != nil || closeErr != nil {
			return nil, "", errors.Join(err, statErr, closeErr)
		}
		if int64(len(data)) > limit || int64(len(data)) != opened.Size() || after.Size() != opened.Size() || !after.ModTime().Equal(opened.ModTime()) || after.Mode() != opened.Mode() || !candidateRegular(after) {
			return nil, "", errors.New("candidate file changed or exceeds limit")
		}
		mode := "100644"
		if opened.Mode().Perm()&0111 != 0 {
			mode = "100755"
		}
		return data, mode, nil
	}
	return nil, "", errors.New("empty candidate path")
}

// ImportCandidate creates a private checkpoint commit with exactly the approved
// changes applied to the expected baseline. It does not modify either checkout,
// HEAD, or the user's index. Caller must hold live leases, reconcile all writers,
// serialize common Git administration, trust host Git/configuration, and persist
// the import intent before calling. On error preserve the agent tree and reconcile
// any Git objects/ref; no blind retry after ambiguous effects.
func ImportCandidate(ctx context.Context, source, agent *Lease, runID, checkpointID, base string, changes []CandidateChange, limits CandidateLimits) (Checkpoint, error) {
	return importCandidate(ctx, source, agent, runID, checkpointID, base, "", changes, limits, nil)
}

// ImportWorkerCandidate checks the complete declared output under the same leases
// as import. The journal callback must succeed before any Git write.
func ImportWorkerCandidate(ctx context.Context, source, agent *Lease, runID, checkpointID, base string, changes []CandidateChange, limits CandidateLimits, expect func() error) (Checkpoint, error) {
	return ImportWorkerDelta(ctx, source, agent, runID, checkpointID, base, "", changes, limits, expect)
}

// ImportWorkerDelta requires progress relative to the exported candidate and
// a cumulative scoped change relative to the authorized baseline.
func ImportWorkerDelta(ctx context.Context, source, agent *Lease, runID, checkpointID, base, previous string, changes []CandidateChange, limits CandidateLimits, expect func() error) (Checkpoint, error) {
	if expect == nil {
		return Checkpoint{}, errors.New("worker candidate journal required")
	}
	return importCandidate(ctx, source, agent, runID, checkpointID, base, previous, changes, limits, expect)
}

// Check all paths even after an omission. Unsafe entries and IO failures take
// precedence over a contained failure. Only explicit deletions authorize removal.
func checkWorkerOutput(ctx context.Context, root, stage, index string, changes []CandidateChange, limits CandidateLimits, base map[string]candidateEntry) error {
	var total int64
	var missing string
	changed := false
	for _, ch := range changes {
		if err := ctx.Err(); err != nil {
			return err
		}
		if ch.Delete {
			changed = true
			continue
		}
		data, mode, err := candidateRead(stage, ch.Path, min(limits.MaxFileBytes, limits.MaxTotalBytes-total))
		if errors.Is(err, errAbsentStagePath) {
			if missing == "" {
				missing = ch.Path
			}
			continue
		}
		if err != nil {
			return fmt.Errorf("inspect %q: %w", ch.Path, err)
		}
		total += int64(len(data))
		old, ok := base[ch.Path]
		if changed || !ok || old.mode != mode {
			changed = true
			continue
		}
		oid, err := candidateGit(ctx, root, index, data, "hash-object", "--no-filters", "--stdin")
		if err != nil {
			return err
		}
		changed = oid != old.oid
	}
	if missing != "" {
		return fmt.Errorf("%w: missing required path %q", ErrNoWorkerCandidate, missing)
	}
	if !changed {
		return fmt.Errorf("%w: unchanged declared files", ErrNoWorkerCandidate)
	}
	return nil
}

func importCandidate(ctx context.Context, source, agent *Lease, runID, checkpointID, base, previous string, changes []CandidateChange, limits CandidateLimits, expect func() error) (Checkpoint, error) {
	root, err := gitRoot(ctx, source)
	if err != nil {
		return Checkpoint{}, err
	}
	if agent == nil || agent.Root() == "" {
		return Checkpoint{}, errors.New("agent workspace lease required")
	}
	agentRoot := agent.Root()
	if overlaps(root, agentRoot) {
		return Checkpoint{}, errors.New("agent overlaps source")
	}
	_, all, err := registered(ctx, root)
	if err != nil {
		return Checkpoint{}, err
	}
	for _, p := range all {
		if overlaps(p, agentRoot) {
			return Checkpoint{}, errors.New("agent overlaps registered worktree")
		}
	}
	common, err := commonGitDir(ctx, root)
	if err != nil {
		return Checkpoint{}, err
	}
	if overlaps(common, agentRoot) {
		return Checkpoint{}, errors.New("agent overlaps Git metadata")
	}
	if _, err := os.Lstat(filepath.Join(agentRoot, ".git")); !errors.Is(err, os.ErrNotExist) {
		return Checkpoint{}, errors.New("agent root contains Git metadata or cannot be inspected")
	}
	if limits.MaxChanges <= 0 || limits.MaxFileBytes <= 0 || limits.MaxTotalBytes <= 0 || limits.MaxFileBytes > 64<<20 || limits.MaxTotalBytes > 1<<30 || limits.MaxChanges > 100000 || len(changes) > limits.MaxChanges {
		return Checkpoint{}, errors.New("invalid or exceeded candidate limits")
	}
	if _, err := checkpointRef(runID, checkpointID); err != nil {
		return Checkpoint{}, err
	}
	if err := verifyCommit(ctx, root, base); err != nil {
		return Checkpoint{}, err
	}
	entries, err := candidateTree(ctx, root, base)
	if err != nil {
		return Checkpoint{}, err
	}
	if err := candidateLayout(entries); err != nil {
		return Checkpoint{}, err
	}
	if err := ValidateCandidateChanges(changes); err != nil {
		return Checkpoint{}, err
	}
	original := make(map[string]candidateEntry, len(changes))
	for _, change := range changes {
		if change.Delete {
			if _, ok := entries[change.Path]; !ok {
				return Checkpoint{}, errors.New("deletion is not a tracked baseline path")
			}
			delete(entries, change.Path)
		} else {
			if old, ok := entries[change.Path]; ok {
				original[change.Path] = old
			}
			entries[change.Path] = candidateEntry{}
		}
	}
	if err := candidateLayout(entries); err != nil {
		return Checkpoint{}, err
	}
	// The scratch directory is trusted host temporary storage, never agent-mounted.
	scratch, err := os.MkdirTemp("", "vibe-candidate-")
	if err != nil {
		return Checkpoint{}, err
	}
	defer func() { _ = os.RemoveAll(scratch) }()
	index := filepath.Join(scratch, "index")
	if expect != nil {
		if err := checkWorkerOutput(ctx, root, agentRoot, index, changes, limits, original); err != nil {
			return Checkpoint{}, err
		}
		if previous != "" {
			prior, err := candidateTree(ctx, root, previous)
			if err != nil {
				return Checkpoint{}, err
			}
			if err := checkWorkerOutput(ctx, root, agentRoot, index, changes, limits, prior); err != nil {
				return Checkpoint{}, err
			}
		}
		if err := expect(); err != nil {
			return Checkpoint{}, err
		}
	}
	var total int64
	for _, change := range changes {
		if err := ctx.Err(); err != nil {
			return Checkpoint{}, err
		}
		if change.Delete {
			continue
		}
		limit := min(limits.MaxFileBytes, limits.MaxTotalBytes-total)
		data, mode, err := candidateRead(agentRoot, change.Path, limit)
		if err != nil {
			return Checkpoint{}, fmt.Errorf("import %q: %w", change.Path, err)
		}
		total += int64(len(data))
		oid, err := candidateGit(ctx, root, index, data, "hash-object", "-w", "--no-filters", "--stdin")
		if err != nil {
			return Checkpoint{}, err
		}
		entries[change.Path] = candidateEntry{mode: mode, oid: oid}
	}
	paths := make([]string, 0, len(entries))
	for p := range entries {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var records bytes.Buffer
	for _, p := range paths {
		e := entries[p]
		fmt.Fprintf(&records, "%s %s\t%s\x00", e.mode, e.oid, p)
	}
	if _, err := candidateGit(ctx, root, index, nil, "read-tree", "--empty"); err != nil {
		return Checkpoint{}, err
	}
	if _, err := candidateGit(ctx, root, index, records.Bytes(), "update-index", "-z", "--index-info"); err != nil {
		return Checkpoint{}, err
	}
	tree, err := candidateGit(ctx, root, index, nil, "write-tree")
	if err != nil {
		return Checkpoint{}, err
	}
	actual, err := candidateTree(ctx, root, tree)
	if err != nil {
		return Checkpoint{}, err
	}
	if !maps.Equal(actual, entries) {
		return Checkpoint{}, errors.New("candidate tree differs from authorized entries")
	}
	// Fixed synthetic identity and timestamp make identical import intent/content
	// reproducible. Actual wall-clock audit belongs to SQLite (M1.5).
	commit, err := candidateGit(ctx, root, index, nil, "commit-tree", tree, "-p", base, "-m", "Vibe candidate "+runID+"/"+checkpointID)
	if err != nil {
		return Checkpoint{}, err
	}
	return CreateCheckpoint(ctx, source, runID, checkpointID, commit)
}
