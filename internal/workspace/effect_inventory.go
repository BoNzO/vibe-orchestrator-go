package workspace

import (
	"context"
	"errors"
	"strings"
)

// VerifyExclusiveEffects checks the Git inventory under an already-held source
// lease and exclusive administration. This initial protocol supports only one
// intent and no historical private refs or auxiliary worktrees. It never cleans up.
func VerifyExclusiveEffects(ctx context.Context, root, runID, intentID, phase, ref, commit string) error {
	actual, err := repositoryRoot(ctx, root)
	if err != nil || actual != root {
		return errors.New("effect inventory: repository identity uncertain")
	}
	_, all, err := registered(ctx, root)
	if err != nil || len(all) != 1 || all[0] != root {
		return errors.New("effect inventory: unexpected worktree")
	}
	expected, err := checkpointRef(runID, intentID)
	if err != nil {
		return err
	}
	raw, err := gitRun(ctx, root, "for-each-ref", "--format=%(refname) %(objectname) %(symref)", "refs/vibe/")
	if err != nil {
		return err
	}
	switch phase {
	case "prepared":
		if ref != "" || commit != "" || len(raw) != 0 {
			return errors.New("effect inventory: unrecorded Git effect")
		}
	case "checkpointed", "authorized":
		if ref != expected || string(raw) != ref+" "+commit+" \n" {
			return errors.New("effect inventory: unexpected private refs")
		}
		observed, err := readCheckpointRef(ctx, root, ref)
		if err != nil || observed != commit {
			return errors.New("effect inventory: checkpoint mismatch")
		}
		if err := verifyCommit(ctx, root, commit); err != nil {
			return err
		}
	default:
		return errors.New("effect inventory: invalid phase")
	}
	// Detect dangling expected symbolic refs that for-each-ref may omit.
	if phase == "prepared" {
		observed, err := readCheckpointRef(ctx, root, expected)
		if err != nil || observed != "" {
			return errors.New("effect inventory: unexpected checkpoint")
		}
	}
	status, err := gitRun(ctx, root, "status", "--porcelain=v1", "-z", "--untracked-files=all", "--ignored", "--ignore-submodules=none")
	if err != nil || len(status) != 0 {
		return errors.New("effect inventory: checkout not clean")
	}
	if commit != "" {
		head, err := gitRun(ctx, root, "rev-parse", "HEAD")
		if err != nil || strings.TrimSpace(string(head)) != commit {
			return errors.New("effect inventory: baseline mismatch")
		}
	}
	return nil
}
