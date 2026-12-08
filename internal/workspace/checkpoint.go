package workspace

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Checkpoint identifies an immutable private reference and its full commit ID.
// Persist both fields and the repository identity in the durable intent.
type Checkpoint struct {
	Ref    string
	Commit string
}

// ErrCheckpointConflict indicates a private reference disagrees with intent.
var ErrCheckpointConflict = errors.New("checkpoint reference conflicts with intent")

const checkpointPrefix = "refs/vibe/checkpoints/"

func checkpointRef(runID, checkpointID string) (string, error) {
	for _, id := range []string{runID, checkpointID} {
		if len(id) == 0 || len(id) > 128 || strings.HasPrefix(id, "-") {
			return "", errors.New("invalid checkpoint identifier")
		}
		for _, c := range id {
			if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '-' && c != '_' {
				return "", errors.New("invalid checkpoint identifier")
			}
		}
	}
	return checkpointPrefix + runID + "/" + checkpointID, nil
}

// ExpectedCheckpointRef returns the deterministic private ref before it is
// created, so a controller can journal the expected Git effect first.
func ExpectedCheckpointRef(runID, checkpointID string) (string, error) {
	return checkpointRef(runID, checkpointID)
}

// InspectExpectedCheckpoint identifies a partial checkpoint creation without
// writing a ref. A different tip is an integrity conflict, never adopted.
func InspectExpectedCheckpoint(ctx context.Context, root, runID, checkpointID, expected string) (bool, error) {
	ref, err := checkpointRef(runID, checkpointID)
	if err != nil {
		return false, err
	}
	actual, err := readCheckpointRef(ctx, root, ref)
	if err != nil {
		return false, err
	}
	if actual != "" && actual != expected {
		return false, ErrCheckpointConflict
	}
	return actual != "", nil
}

// CandidateRefPresent checks the deterministic private import ref. Its
// absence may justify preserving a stage without claiming a candidate.
func CandidateRefPresent(ctx context.Context, root, runID, intentID string) (bool, error) {
	commit, err := ReadCandidateRef(ctx, root, runID, intentID)
	return commit != "", err
}

// ReadCandidateRef obtains the immutable ref identity for independent
// verification after the importer published it but before journal binding.
func ReadCandidateRef(ctx context.Context, root, runID, intentID string) (string, error) {
	ref, err := checkpointRef(runID, "candidate-"+intentID)
	if err != nil {
		return "", err
	}
	return readCheckpointRef(ctx, root, ref)
}

func verifyCommit(ctx context.Context, root, commit string) error {
	format, err := gitRun(ctx, root, "rev-parse", "--show-object-format")
	if err != nil {
		return err
	}
	size := 0
	switch strings.TrimSpace(string(format)) {
	case "sha1":
		size = 40
	case "sha256":
		size = 64
	default:
		return errors.New("unsupported Git object format")
	}
	if _, err := hex.DecodeString(commit); err != nil || len(commit) != size || strings.ToLower(commit) != commit {
		return errors.New("full lowercase Git commit ID required")
	}
	kind, err := gitRun(ctx, root, "cat-file", "-t", commit)
	if err != nil {
		return fmt.Errorf("checkpoint object %s not in %s: %w", commit, root, err)
	}
	if strings.TrimSpace(string(kind)) != "commit" {
		return errors.New("checkpoint object is not a commit")
	}
	return nil
}

// readCheckpointRef refuses symbolic refs, including dangling symbolic refs.
// Caller serializes trusted Git administration; CAS protects direct refs.
func readCheckpointRef(ctx context.Context, root, ref string) (string, error) {
	_, err := gitRun(ctx, root, "symbolic-ref", "-q", ref)
	if err == nil {
		return "", ErrCheckpointConflict
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		return "", err
	}
	out, err := gitRun(ctx, root, "for-each-ref", "--format=%(refname) %(objectname)", ref)
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(out), "\n") {
		name, oid, ok := strings.Cut(line, " ")
		if ok && name == ref {
			return oid, nil
		}
	}
	return "", nil
}

// CreateCheckpoint pins an explicitly authorized existing commit. It never
// commits dirty files or changes HEAD. Retrying with identical intent is safe.
// Caller holds a live source lease, serializes common Git administration,
// and persists intent before calling. Errors require reconciliation.
func CreateCheckpoint(ctx context.Context, lease *Lease, runID, checkpointID, commit string) (Checkpoint, error) {
	root, err := gitRoot(ctx, lease)
	if err != nil {
		return Checkpoint{}, err
	}
	ref, err := checkpointRef(runID, checkpointID)
	if err != nil {
		return Checkpoint{}, err
	}
	if err := verifyCommit(ctx, root, commit); err != nil {
		return Checkpoint{}, err
	}
	existing, err := readCheckpointRef(ctx, root, ref)
	if err != nil {
		return Checkpoint{}, err
	}
	if existing != "" && existing != commit {
		return Checkpoint{}, ErrCheckpointConflict
	}
	if existing == "" {
		if _, err := gitRun(ctx, root, "update-ref", "--no-deref", ref, commit, strings.Repeat("0", len(commit))); err != nil {
			return Checkpoint{}, err
		}
	}
	return VerifyCheckpoint(ctx, lease, runID, checkpointID, commit)
}

// VerifyCheckpoint compares the private ref with the durable expected commit.
// A missing or changed ref is a conflict; never silently adopt its current tip.
func VerifyCheckpoint(ctx context.Context, lease *Lease, runID, checkpointID, expected string) (Checkpoint, error) {
	root, err := gitRoot(ctx, lease)
	if err != nil {
		return Checkpoint{}, err
	}
	ref, err := checkpointRef(runID, checkpointID)
	if err != nil {
		return Checkpoint{}, err
	}
	if err := verifyCommit(ctx, root, expected); err != nil {
		return Checkpoint{}, err
	}
	actual, err := readCheckpointRef(ctx, root, ref)
	if err != nil {
		return Checkpoint{}, err
	}
	if actual != expected {
		return Checkpoint{}, ErrCheckpointConflict
	}
	return Checkpoint{Ref: ref, Commit: expected}, nil
}

// RestoreCheckpoint creates a fresh detached worktree from a verified ref.
// It never resets an existing directory, preserving interrupted changes.
// Caller must reconcile workers and persist the destination intent first.
// Git configuration, filters, and administration must be trusted.
func RestoreCheckpoint(ctx context.Context, lease *Lease, runID, checkpointID, expected, destination string) (Worktree, error) {
	cp, err := VerifyCheckpoint(ctx, lease, runID, checkpointID, expected)
	if err != nil {
		return Worktree{}, err
	}
	root, target, err := prepareWorktree(ctx, lease, destination)
	if err != nil {
		return Worktree{}, err
	}
	w, err := addDetachedWorktree(ctx, lease, root, target, cp.Commit)
	if err != nil {
		return Worktree{}, err
	}
	if _, err := VerifyCheckpoint(ctx, lease, runID, checkpointID, expected); err != nil {
		return Worktree{}, fmt.Errorf("checkpoint changed during restore; reconcile destination: %w", err)
	}
	return w, nil
}
