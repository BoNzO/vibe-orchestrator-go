// Package admission serializes cooperating execution and recovery controllers.
package admission

import (
	"context"
	"errors"
	"fmt"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

// Journal is the trusted durable journal. Authorize must be a one-shot CAS.
// Pending must read the entire writer domain, not only the requested run.
type Journal interface {
	Pending(context.Context) ([]recovery.Intent, error)
	Prepare(context.Context, string, string, string) (recovery.Intent, error)
	RecordCheckpoint(context.Context, string, int64, string, string) (recovery.Intent, error)
	Authorize(context.Context, string, int64) (recovery.Intent, error)
	ExpectEffect(context.Context, string, string, string, string) error
	ObserveEffect(context.Context, string, string, string, string) error
	AuditIdle(context.Context, string) error
}

// Request carries the owner-authorized baseline and a globally unique intent ID.
// The intent ID is also the checkpoint ID; both IDs must be valid Git ref parts.
type Request struct{ IntentID, RunID, Workspace, Baseline, AttemptID string }

// Execute runs a synchronous trusted launcher under the same control lock as
// recovery. All launchers must use this protocol and a single stable control
// root and journal for the entire dedicated runtime domain. Launch must not
// retain the lease, launch later, or settle the intent. A return (even success)
// leaves the intent pending for independent reconciliation. On error, locks
// are released but the pending row blocks further cooperating admission.
// No automatic retry or recovery is performed here.
func Execute(ctx context.Context, controlRoot string, journal Journal, runtime recovery.Runtime, req Request, launch func(context.Context, recovery.Intent, *workspace.Lease) error) (err error) {
	if journal == nil || runtime == nil || launch == nil || req.IntentID == "" || req.RunID == "" {
		return errors.New("admission: missing dependency or identity")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	barrier, err := workspace.Acquire(controlRoot)
	if err != nil {
		return fmt.Errorf("admission control lock: %w", err)
	}
	defer func() { err = errors.Join(err, barrier.Release()) }()
	lease, err := workspace.Acquire(req.Workspace)
	if err != nil {
		return fmt.Errorf("admission workspace lock: %w", err)
	}
	defer func() { err = errors.Join(err, lease.Release()) }()
	if lease.Root() != req.Workspace || barrier.Root() != controlRoot {
		return errors.New("admission: noncanonical path")
	}
	if err := pendingExactly(ctx, journal, nil); err != nil {
		return err
	}
	if err := quiet(ctx, runtime); err != nil {
		return err
	}
	if err := workspace.VerifyCleanBaseline(ctx, lease, req.Baseline); err != nil {
		return err
	}
	// Inspect historical resources under both admission locks before prepare.
	if err := journal.AuditIdle(ctx, req.Workspace); err != nil {
		return fmt.Errorf("admission historical effects: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	recovery.Transition(ctx, "before.intent")
	var i recovery.Intent
	if req.AttemptID != "" {
		claimer, ok := journal.(interface {
			PrepareForAttempt(context.Context, string, string, string, string) (recovery.Intent, error)
		})
		if !ok {
			return errors.New("admission: journal cannot durably claim attempt")
		}
		i, err = claimer.PrepareForAttempt(ctx, req.IntentID, req.RunID, req.Workspace, req.AttemptID)
	} else {
		i, err = journal.Prepare(ctx, req.IntentID, req.RunID, req.Workspace)
	}
	if err != nil {
		return fmt.Errorf("admission prepare: %w", err)
	}
	recovery.Transition(ctx, "after.intent")
	expected := recovery.Intent{ID: req.IntentID, RunID: req.RunID, Workspace: req.Workspace, Phase: "prepared", Revision: 1}
	if i != expected {
		return errors.New("admission: intent is not freshly prepared")
	}
	if err := pendingExactly(ctx, journal, &expected); err != nil {
		return err
	}
	ref, err := workspace.ExpectedCheckpointRef(req.RunID, req.IntentID)
	if err != nil {
		return err
	}
	if err := journal.ExpectEffect(ctx, i.ID, "checkpoint", ref, req.Baseline); err != nil {
		return fmt.Errorf("admission expected checkpoint: %w", err)
	}
	recovery.Transition(ctx, "before.checkpoint")
	cp, err := workspace.CreateCheckpoint(ctx, lease, req.RunID, req.IntentID, req.Baseline)
	if err != nil {
		return err
	}
	recovery.Transition(ctx, "after.checkpoint")
	if err := journal.ObserveEffect(ctx, i.ID, "checkpoint", ref, cp.Commit); err != nil {
		return fmt.Errorf("admission observed checkpoint: %w", err)
	}
	i, err = journal.RecordCheckpoint(ctx, i.ID, i.Revision, cp.Ref, cp.Commit)
	if err != nil {
		return fmt.Errorf("admission checkpoint record: %w", err)
	}
	expected.Phase = "checkpointed"
	expected.Revision++
	expected.CheckpointRef, expected.CheckpointCommit = cp.Ref, cp.Commit
	if i != expected {
		return errors.New("admission: checkpoint record mismatch")
	}
	if err := pendingExactly(ctx, journal, &expected); err != nil {
		return err
	}
	if err := quiet(ctx, runtime); err != nil {
		return err
	}
	if err := workspace.VerifyCleanBaseline(ctx, lease, req.Baseline); err != nil {
		return err
	}
	if _, err := workspace.VerifyCheckpoint(ctx, lease, req.RunID, req.IntentID, req.Baseline); err != nil {
		return err
	}
	recovery.Transition(ctx, "before.authorization")
	i, err = journal.Authorize(ctx, i.ID, i.Revision)
	if err != nil {
		return fmt.Errorf("admission authorize: %w", err)
	}
	recovery.Transition(ctx, "after.authorization")
	expected.Phase = "authorized"
	expected.Revision++
	if i != expected {
		return errors.New("admission: authorization mismatch")
	}
	if err := pendingExactly(ctx, journal, &expected); err != nil {
		return err
	}
	if err := quiet(ctx, runtime); err != nil {
		return err
	}
	if err := workspace.VerifyCleanBaseline(ctx, lease, req.Baseline); err != nil {
		return err
	}
	if _, err := workspace.VerifyCheckpoint(ctx, lease, req.RunID, req.IntentID, req.Baseline); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := launch(ctx, i, lease); err != nil {
		return fmt.Errorf("admission launch: %w", err)
	}
	if err := quiet(ctx, runtime); err != nil {
		return err
	}
	return pendingExactly(ctx, journal, &expected)
}

func pendingExactly(ctx context.Context, j Journal, expected *recovery.Intent) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	rows, err := j.Pending(ctx)
	if err != nil {
		return fmt.Errorf("admission pending: %w", err)
	}
	if expected == nil && len(rows) == 0 {
		return nil
	}
	if expected != nil && len(rows) == 1 && rows[0] == *expected {
		return nil
	}
	return errors.New("admission: unresolved or unexpected intent; recovery required")
}

func quiet(ctx context.Context, r recovery.Runtime) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	workers, err := r.Inventory(ctx)
	if err != nil {
		return fmt.Errorf("admission inventory: %w", err)
	}
	if len(workers) != 0 {
		return errors.New("admission: writer present; recovery required")
	}
	return ctx.Err()
}
