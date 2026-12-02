package workspace

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// VerifyJournaledCheckpoints accepts retained historical checkpoint refs only
// when every private ref is listed with an exact commit in the durable journal.
// It still refuses auxiliary worktrees and never removes unknown resources.
func VerifyJournaledCheckpoints(ctx context.Context, root string, checkpoints []Checkpoint, currentBaseline string) error {
	actual, err := repositoryRoot(ctx, root)
	if err != nil || actual != root {
		return errors.New("effect inventory: repository identity uncertain")
	}
	_, all, err := registered(ctx, root)
	if err != nil || len(all) != 1 || all[0] != root {
		return errors.New("effect inventory: unexpected worktree")
	}
	expected := make(map[string]string, len(checkpoints))
	for _, cp := range checkpoints {
		if !strings.HasPrefix(cp.Ref, checkpointPrefix) || cp.Commit == "" || expected[cp.Ref] != "" {
			return errors.New("effect inventory: invalid journaled checkpoint")
		}
		if err := verifyCommit(ctx, root, cp.Commit); err != nil {
			return err
		}
		expected[cp.Ref] = cp.Commit
	}
	raw, err := gitRun(ctx, root, "for-each-ref", "--format=%(refname) %(objectname) %(symref)", "refs/vibe/")
	if err != nil {
		return err
	}
	seen := make(map[string]bool, len(expected))
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 || expected[fields[0]] != fields[1] || seen[fields[0]] {
			return errors.New("effect inventory: unjournaled or altered private ref")
		}
		seen[fields[0]] = true
	}
	if len(seen) != len(expected) {
		return errors.New("effect inventory: missing journaled checkpoint")
	}
	for ref, commit := range expected {
		actual, err := readCheckpointRef(ctx, root, ref)
		if err != nil || actual != commit {
			return errors.New("effect inventory: checkpoint identity mismatch")
		}
	}
	status, err := gitRun(ctx, root, "status", "--porcelain=v1", "-z", "--untracked-files=all", "--ignored", "--ignore-submodules=none")
	if err != nil || len(status) != 0 {
		return errors.New("effect inventory: checkout not clean")
	}
	if currentBaseline != "" {
		head, err := gitRun(ctx, root, "rev-parse", "HEAD")
		if err != nil || strings.TrimSpace(string(head)) != currentBaseline {
			return fmt.Errorf("effect inventory: baseline mismatch head=%s expected=%s", strings.TrimSpace(string(head)), currentBaseline)
		}
	}
	return nil
}
