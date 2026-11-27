package workspace

import (
	"context"
	"errors"
	"strings"
)

// VerifyCleanBaseline checks the authorized HEAD without changing the checkout.
// The caller holds the source lease and excludes noncooperating writers.
func VerifyCleanBaseline(ctx context.Context, lease *Lease, expected string) error {
	root, err := gitRoot(ctx, lease)
	if err != nil {
		return err
	}
	if err := verifyCommit(ctx, root, expected); err != nil {
		return err
	}
	status, err := gitRun(ctx, root, "--no-optional-locks", "status", "--porcelain=v1", "-z", "--untracked-files=all", "--ignore-submodules=none")
	if err != nil {
		return err
	}
	if len(status) != 0 {
		return errors.New("admission: dirty source")
	}
	head, err := gitRun(ctx, root, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(head)) != expected {
		return errors.New("admission: baseline changed")
	}
	return nil
}
