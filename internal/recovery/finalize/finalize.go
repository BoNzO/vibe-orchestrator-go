// Package finalize verifies retained offline execution artifacts before the
// journal may mark a reconciled execution complete.
package finalize

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

// EvidenceVerifier must read back the immutable preservation manifest.
type EvidenceVerifier interface {
	Verify(context.Context, recovery.Intent, string) error
}

// OutputLocator is implemented by the trusted offline launcher, never by an
// agent-supplied path. Its root is independently checked before reading.
type OutputLocator interface{ OutputPath(string) string }

// Store is the typed completion journal boundary. It deliberately exposes no
// SQL or database handle.
type Store interface {
	GetExecutionIntent(context.Context, string) (storage.ExecutionIntent, error)
	ListExecutionEffects(context.Context, string) ([]storage.ExecutionEffect, error)
	CompleteVerifiedExecutionResult(context.Context, storage.ExecutionResult, int64) error
	QuarantineExecution(context.Context, string, string) (storage.ExecutionIncident, error)
	QuarantineDomain(context.Context, string, string) (storage.DomainIncident, error)
}

// Complete serializes with admission and recovery, verifies all retained
// artifacts and then commits the completion CAS. A failed verification leaves
// an audited quarantine; a crash before CAS leaves reconciliation blocking
// new admission. Successful execution remains separate from task acceptance.
func Complete(ctx context.Context, controlRoot string, db Store, runtime recovery.Runtime, verifier EvidenceVerifier, output OutputLocator, r storage.ExecutionResult) (err error) {
	if db == nil || runtime == nil || verifier == nil || output == nil || r.IntentID == "" {
		return errors.New("finalize: missing trusted dependency")
	}
	barrier, err := workspace.Acquire(controlRoot)
	if err != nil {
		if errors.Is(err, workspace.ErrBusy) {
			return err
		}
		return errors.Join(err, quarantineDomain(db, "finalize-control-lock", "finalizer_uncertain"))
	}
	defer func() { err = errors.Join(err, barrier.Release()) }()
	i, err := db.GetExecutionIntent(ctx, r.IntentID)
	if err != nil {
		return errors.Join(err, quarantineDomain(db, "finalize-intent-read", "finalizer_uncertain"))
	}
	lease, err := workspace.Acquire(i.Workspace)
	if err != nil {
		return errors.Join(err, quarantine(db, r.IntentID, errors.New("finalize: workspace lock unavailable")))
	}
	defer func() { err = errors.Join(err, lease.Release()) }()
	if i.Phase != "settled" || (i.Outcome != "reconciled" && i.Outcome != "completed") || i.Evidence != r.Evidence || lease.Root() != i.Workspace {
		return quarantine(db, r.IntentID, errors.New("finalize: settlement mismatch"))
	}
	if err := verify(ctx, db, runtime, verifier, output, lease, i, r); err != nil {
		return quarantine(db, r.IntentID, err)
	}
	revision := i.Revision
	if i.Outcome == "completed" {
		revision--
	}
	recovery.Transition(ctx, "before.completion")
	if err := db.CompleteVerifiedExecutionResult(ctx, r, revision); err != nil {
		return quarantine(db, r.IntentID, err)
	}
	recovery.Transition(ctx, "after.completion")
	return nil
}

func verify(ctx context.Context, db Store, runtime recovery.Runtime, verifier EvidenceVerifier, output OutputLocator, lease *workspace.Lease, i storage.ExecutionIntent, r storage.ExecutionResult) error {
	workers, err := runtime.Inventory(ctx)
	if err != nil || len(workers) != 0 {
		return errors.New("finalize: writer domain not quiescent")
	}
	if err := workspace.VerifyCleanBaseline(ctx, lease, i.CheckpointCommit); err != nil {
		return err
	}
	if err := workspace.VerifyCandidateCommit(ctx, i.Workspace, i.RunID, r.CandidateRef, r.CandidateCommit, i.CheckpointCommit); err != nil {
		return err
	}
	path := output.OutputPath(i.ID)
	if err := verifyOutput(path, i.Workspace, r.OutputHash); err != nil {
		return err
	}
	effects, err := db.ListExecutionEffects(ctx, i.ID)
	if err != nil {
		return err
	}
	candidate, captured := false, false
	for _, effect := range effects {
		if effect.Kind == "candidate" && effect.Resource == r.CandidateRef && effect.ExpectedIdentity == i.CheckpointCommit && effect.State == "observed" && effect.Identity == r.CandidateCommit {
			candidate = true
		}
		if effect.Kind == "output" && outputKey(effect.Resource) == outputKey(path) && effect.ExpectedIdentity == r.OutputHash && effect.State == "observed" && effect.Identity == r.OutputHash {
			captured = true
		}
	}
	if !candidate || !captured {
		return errors.New("finalize: candidate or output not bound to ledger")
	}
	authorizedRevision := i.Revision - 1
	if i.Outcome == "completed" {
		authorizedRevision--
	}
	authorized := recovery.Intent{ID: i.ID, RunID: i.RunID, Workspace: i.Workspace, Phase: "authorized", Revision: authorizedRevision, CheckpointRef: i.CheckpointRef, CheckpointCommit: i.CheckpointCommit}
	if err := verifier.Verify(ctx, authorized, r.Evidence); err != nil {
		return err
	}
	workers, err = runtime.Inventory(ctx)
	if err != nil || len(workers) != 0 {
		return errors.New("finalize: writer appeared during verification")
	}
	return ctx.Err()
}

func verifyOutput(path, workspaceRoot, want string) error {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || path == workspaceRoot {
		return errors.New("finalize: invalid output path")
	}
	rel, err := filepath.Rel(workspaceRoot, path)
	if err != nil || filepath.IsAbs(rel) || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))) {
		return errors.New("finalize: output overlaps workspace")
	}
	root := filepath.Dir(path)
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil || resolved != root {
		return errors.New("finalize: output root not canonical")
	}
	parent, err := os.Stat(root)
	if err != nil || !parent.IsDir() || parent.Mode().Perm()&0077 != 0 {
		return errors.New("finalize: output root not private")
	}
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 || st.Size() > 8<<20 {
		return errors.New("finalize: unsafe output file")
	}
	b, err := os.ReadFile(path)
	if err != nil || len(b) > 8<<20 {
		return errors.New("finalize: output unreadable")
	}
	h := sha256.Sum256(b)
	if hex.EncodeToString(h[:]) != want {
		return errors.New("finalize: output digest mismatch")
	}
	return nil
}

func quarantine(db Store, id string, cause error) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := db.QuarantineExecution(ctx, id, "result_inconsistent")
	return errors.Join(cause, err)
}

func quarantineDomain(db Store, key, code string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := db.QuarantineDomain(ctx, key, code)
	return err
}

// outputKey is the view-independent identity of an output path: host and guest
// name the same .outputs entry under different stages roots.
func outputKey(p string) string {
	if i := strings.LastIndex(p, "/.outputs/"); i >= 0 {
		return p[i:]
	}
	return p
}
