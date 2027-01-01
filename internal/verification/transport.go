package verification

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// NewTransportPodmanRuntime uses a trusted host command transport and a private
// shared scratch root. Only disposable verification inputs cross this boundary;
// the ledger remains host-owned. Runtime paths are checked against inspected
// mounts, and the image entrypoint cannot replace the trusted policy command.
func NewTransportPodmanRuntime(podman, image string, ledger RuntimeEffectLedger, command PodmanCommand, scratch string, runtimePath func(string) (string, error)) (*PodmanRuntime, error) {
	resolved, err := filepath.EvalSymlinks(scratch)
	if err != nil || resolved != scratch || !filepath.IsAbs(scratch) || command == nil || runtimePath == nil {
		return nil, fmt.Errorf("verification: invalid transport scratch")
	}
	info, err := os.Stat(scratch)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return nil, fmt.Errorf("verification: transport scratch must be private")
	}
	r, err := NewPodmanRuntime(podman, image, ledger)
	if err != nil {
		return nil, err
	}
	r.run, r.scratchRoot, r.runtimePath = command, scratch, runtimePath
	return r, nil
}

func (r *PodmanRuntime) runSnapshot(ctx context.Context, req RuntimeRequest) (RuntimeOutcome, error) {
	before, err := TreeHash(req.WorkDir)
	if err != nil {
		return RuntimeOutcome{}, err
	}
	tmp, err := os.MkdirTemp(r.scratchRoot, "vibe-verify-input-*")
	if err != nil {
		return RuntimeOutcome{}, err
	}
	retain := false
	defer func() {
		if !retain {
			_ = os.RemoveAll(tmp)
		}
	}()
	snapshot := filepath.Join(tmp, "input")
	if err := os.CopyFS(snapshot, os.DirFS(req.WorkDir)); err != nil {
		return RuntimeOutcome{}, err
	}
	// CopyFS adds default read permissions. Restore the exact file modes so
	// the snapshot hash, including executable trusted checks, is unchanged.
	if err := filepath.WalkDir(req.WorkDir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return nil
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("verification: nonregular snapshot input")
		}
		rel, err := filepath.Rel(req.WorkDir, path)
		if err != nil {
			return err
		}
		return os.Chmod(filepath.Join(snapshot, rel), info.Mode().Perm())
	}); err != nil {
		return RuntimeOutcome{}, err
	}
	copied, err := TreeHash(snapshot)
	if err != nil || copied != before {
		return RuntimeOutcome{}, fmt.Errorf("verification: snapshot identity mismatch")
	}
	// Virtiofs files are owned by the host UID, which differs from root in a
	// rootless verifier container. Grant read and, only where already present,
	// execute permission inside this disposable snapshot.
	if err := filepath.WalkDir(snapshot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return nil
		}
		mode := os.FileMode(0644)
		if entry.IsDir() {
			mode = 0755
		} else {
			info, err := entry.Info()
			if err != nil {
				return err
			}
			if info.Mode().Perm()&0111 != 0 {
				mode = 0755
			}
		}
		return os.Chmod(path, mode)
	}); err != nil {
		return RuntimeOutcome{}, err
	}
	containerHash, err := TreeHash(snapshot)
	if err != nil {
		return RuntimeOutcome{}, err
	}
	req.WorkDir = snapshot
	out, err := r.runCheck(ctx, req)
	if err != nil {
		retain = true
		return RuntimeOutcome{}, err
	}
	after, err := TreeHash(snapshot)
	if err != nil || after != containerHash {
		retain = true
		_ = r.ledger.QuarantineEffect(context.WithoutCancel(ctx), req.Binding, "verification_input_changed")
		return RuntimeOutcome{}, fmt.Errorf("verification: transport input changed during check")
	}
	return out, nil
}
