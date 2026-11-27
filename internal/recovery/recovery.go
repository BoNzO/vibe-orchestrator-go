// Package recovery coordinates maintenance-mode recovery of durable intents.
package recovery

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

// Intent is the recovery-relevant projection of the durable journal row.
type Intent struct {
	ID, RunID, Workspace, Phase     string
	Revision                        int64
	CheckpointRef, CheckpointCommit string
}

// ErrExecutionAborted reports a verified, preserved attempt without a result.
var ErrExecutionAborted = errors.New("recovery: execution aborted without result")

// Journal must return all unresolved intents, not just the selected run.
// Settle must compare phase and revision atomically, and append audit evidence.
type Journal interface {
	Pending(context.Context) ([]Intent, error)
	Settle(context.Context, Intent, string) error
}

// Worker identifies a live or restartable writer in the managed runtime domain.
// ID is an immutable runtime ID, not a reusable name or PID.
type Worker struct{ ID, IntentID, RunID, Workspace string }

// Runtime is a trusted, exhaustive inventory of the configured writer domain.
// Inventory errors, incomplete inventories and uncertain worker identity must
// be reported as errors. Stop must disable restart and stop the entire writer,
// including descendants. A successful Stop is not proof: Inventory is repeated.
type Runtime interface {
	Inventory(context.Context) ([]Worker, error)
	Stop(context.Context, Worker) error
}

// Resolver preserves interrupted changes, reconciles all external effects
// (including unrecorded Git refs/worktrees) and durably stores evidence before
// returning its ID. It must be idempotent. It must not launch writers, accept
// a task, or replay an uncertain attempt. Return an error if any fact is unknown.
// The lease is held by Recover; Resolver must not release it.
type Resolver interface {
	Resolve(context.Context, Intent, *workspace.Lease) (string, error)
}

// Recover runs ONLY in maintenance mode: every launcher must already be
// excluded, including the legacy engine, manual writers and other controllers.
// controlRoot is a stable trusted directory outside all managed workspaces.
// Its lock serializes cooperating recovery sessions, not legacy launchers.
// Success is a point-in-time reconciliation, never a launch authorization.
// On failure any unsettled intents remain pending; earlier settlements may
// have committed. Callers must keep admission
// closed even after cooperative filesystem locks are released.
func Recover(ctx context.Context, controlRoot string, journal Journal, runtime Runtime, resolver Resolver) (err error) {
	if journal == nil || runtime == nil || resolver == nil {
		return errors.New("recovery: missing trusted dependency")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	barrier, err := workspace.Acquire(controlRoot)
	if err != nil {
		return fmt.Errorf("recovery barrier: %w", err)
	}
	defer func() { err = errors.Join(err, barrier.Release()) }()
	pending, err := journal.Pending(ctx)
	if err != nil {
		return fmt.Errorf("recovery journal: %w", err)
	}
	byID := make(map[string]Intent, len(pending))
	leases := make(map[string]*workspace.Lease, len(pending))
	defer func() {
		for _, lease := range leases {
			err = errors.Join(err, lease.Release())
		}
	}()
	for _, i := range pending {
		if err := validateIntent(i); err != nil {
			return err
		}
		if _, exists := byID[i.ID]; exists {
			return errors.New("recovery: duplicate intent")
		}
		lease, err := workspace.Acquire(i.Workspace)
		if err != nil {
			return fmt.Errorf("recovery workspace: %w", err)
		}
		leases[i.ID] = lease
		if lease.Root() != i.Workspace {
			return errors.New("recovery: workspace identity changed")
		}
		byID[i.ID] = i
	}
	workers, err := runtime.Inventory(ctx)
	if err != nil {
		return fmt.Errorf("recovery inventory: %w", err)
	}
	seen := make(map[string]bool, len(workers))
	// Validate the whole inventory before sending any stop command.
	for _, w := range workers {
		i, ok := byID[w.IntentID]
		if !ok || w.ID == "" || seen[w.ID] || w.RunID != i.RunID || w.Workspace != i.Workspace {
			return errors.New("recovery: unknown or ambiguous writer")
		}
		seen[w.ID] = true
	}
	for _, w := range workers {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := runtime.Stop(ctx, w); err != nil {
			return fmt.Errorf("recovery stop: %w", err)
		}
	}
	if err := requireQuiescence(ctx, runtime); err != nil {
		return err
	}
	// An early-phase worker is a protocol violation even if successfully stopped.
	for _, w := range workers {
		if byID[w.IntentID].Phase != "authorized" {
			return errors.New("recovery: writer existed before authorization")
		}
	}
	for _, i := range pending {
		lease := leases[i.ID]
		if err := verifyCheckpoint(ctx, i, lease); err != nil {
			return err
		}
		evidence, err := resolver.Resolve(ctx, i, lease)
		if err != nil {
			return fmt.Errorf("recovery evidence: %w", err)
		}
		if strings.TrimSpace(evidence) == "" || len(evidence) > 4096 {
			return errors.New("recovery: invalid evidence ID")
		}
		if err := verifyCheckpoint(ctx, i, lease); err != nil {
			return err
		}
		if err := requireQuiescence(ctx, runtime); err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		Transition(ctx, "before.settlement")
		if err := journal.Settle(ctx, i, evidence); err != nil {
			return fmt.Errorf("recovery settle: %w", err)
		}
		Transition(ctx, "after.settlement")
	}
	remaining, err := journal.Pending(ctx)
	if err != nil {
		return fmt.Errorf("recovery final journal: %w", err)
	}
	if len(remaining) != 0 {
		return errors.New("recovery: unresolved intents remain")
	}
	return requireQuiescence(ctx, runtime)
}

func validateIntent(i Intent) error {
	if i.ID == "" || i.RunID == "" || i.Revision < 1 || !filepath.IsAbs(i.Workspace) || filepath.Clean(i.Workspace) != i.Workspace {
		return errors.New("recovery: invalid intent identity")
	}
	switch i.Phase {
	case "prepared":
		if i.CheckpointRef != "" || i.CheckpointCommit != "" {
			return errors.New("recovery: prepared intent has checkpoint")
		}
	case "checkpointed", "authorized":
		if i.CheckpointRef == "" || i.CheckpointCommit == "" {
			return errors.New("recovery: missing recorded checkpoint")
		}
	default:
		return errors.New("recovery: invalid pending phase")
	}
	return nil
}

func verifyCheckpoint(ctx context.Context, i Intent, lease *workspace.Lease) error {
	if i.Phase == "prepared" {
		return nil
	} // Resolver must handle possible unrecorded refs.
	prefix := "refs/vibe/checkpoints/" + i.RunID + "/"
	id, ok := strings.CutPrefix(i.CheckpointRef, prefix)
	if !ok {
		return errors.New("recovery: checkpoint belongs to another run")
	}
	if _, err := workspace.VerifyCheckpoint(ctx, lease, i.RunID, id, i.CheckpointCommit); err != nil {
		return fmt.Errorf("recovery checkpoint: %w", err)
	}
	return nil
}

func requireQuiescence(ctx context.Context, runtime Runtime) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	workers, err := runtime.Inventory(ctx)
	if err != nil {
		return fmt.Errorf("recovery inventory: %w", err)
	}
	if len(workers) != 0 {
		return errors.New("recovery: writers remain or reappeared")
	}
	return nil
}
