package workspace

import (
	"context"
	"errors"
	"strings"
)

// VerifyCandidateCommit checks a journaled candidate ref, exact object and
// single baseline parent. Caller must hold the workspace control lock.
func VerifyCandidateCommit(ctx context.Context, root, runID, ref, commit, base string) error {
	id, ok := strings.CutPrefix(ref, checkpointPrefix+runID+"/")
	if !ok {
		return errors.New("candidate verification: ref belongs to another run")
	}
	expected, err := checkpointRef(runID, id)
	if err != nil || expected != ref {
		return errors.New("candidate verification: unsafe ref")
	}
	if err := verifyCommit(ctx, root, commit); err != nil {
		return err
	}
	if err := verifyCommit(ctx, root, base); err != nil {
		return err
	}
	actual, err := readCheckpointRef(ctx, root, ref)
	if err != nil || actual != commit {
		return errors.New("candidate verification: ref identity mismatch")
	}
	raw, err := gitRun(ctx, root, "rev-list", "--parents", "-n", "1", commit)
	if err != nil {
		return err
	}
	parents := strings.Fields(string(raw))
	if len(parents) != 2 || parents[0] != commit || parents[1] != base {
		return errors.New("candidate verification: baseline parent mismatch")
	}
	return nil
}

// VerifyCandidateScope checks the changed paths against the task's persisted
// explicit file allowlist. It must follow VerifyCandidateCommit.
func VerifyCandidateScope(ctx context.Context, root, base, commit string, allowed []string) error {
	if len(allowed) == 0 {
		return errors.New("candidate verification: empty authorized scope")
	}
	want := make(map[string]bool, len(allowed))
	for _, p := range allowed {
		if p == "" || want[p] {
			return errors.New("candidate verification: invalid authorized scope")
		}
		want[p] = true
	}
	raw, err := gitRun(ctx, root, "diff-tree", "--no-commit-id", "--name-only", "-r", "-z", base, commit)
	if err != nil {
		return err
	}
	changed := false
	for _, name := range strings.Split(strings.TrimSuffix(string(raw), "\x00"), "\x00") {
		if name == "" || !want[name] {
			return errors.New("candidate verification: changed path outside authorized scope")
		}
		changed = true
	}
	if !changed {
		return errors.New("candidate verification: no candidate changes")
	}
	return nil
}

// ReworkTree binds the verified export tree to one launch under the same lease.
// The zero value always selects the authorized baseline.
type ReworkTree struct {
	lease                     *Lease
	run, intent, commit, base string
}

func VerifyReworkTree(ctx context.Context, source *Lease, run, intent, ref, commit, base string, allowed []string) (ReworkTree, error) {
	if err := VerifyCandidateCommit(ctx, source.Root(), run, ref, commit, base); err != nil {
		return ReworkTree{}, err
	}
	if err := VerifyCandidateScope(ctx, source.Root(), base, commit, allowed); err != nil {
		return ReworkTree{}, err
	}
	return ReworkTree{source, run, intent, commit, base}, nil
}

func (tree ReworkTree) Export(ctx context.Context, source *Lease, run, intent, base, stage string, limits BaselineLimits) (BaselineExport, error) {
	commit := base
	if tree.lease != nil {
		if tree.lease != source || tree.run != run || tree.intent != intent || tree.base != base {
			return BaselineExport{}, errors.New("rework: foreign lease or intent")
		}
		commit = tree.commit
	}
	return ExportBaseline(ctx, source, commit, stage, limits)
}
