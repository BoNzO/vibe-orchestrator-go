package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/fsx"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// ErrRunBusy refuses a deletion while an engine holds the run: deleting
// under a live worker would pull the artifacts it is writing.
var ErrRunBusy = errors.New("orchestrator: run is executing under another engine")

// DeleteRunRequest is everything a run deletion needs.
type DeleteRunRequest struct {
	RunID     string
	Workspace string
}

// DeleteRunResult reports what deletion removed. ArtifactsWarning is
// non-empty when the database row is gone but the artifact directory
// survived: the run is deleted, only cleanup needs a retry.
type DeleteRunResult struct {
	RunID            string
	Status           string
	ArtifactsRemoved bool
	ArtifactsWarning string
}

// DeleteRun hard-deletes a run: the database row (operational children
// cascade) and the run's own artifact directory. It refuses while an
// engine holds the run and never touches anything outside
// .vibe/runs/<id>: the worktree is left alone. The append-only event log
// survives by design (ADR 0019).
func DeleteRun(ctx context.Context, db *storage.DB, req DeleteRunRequest) (DeleteRunResult, error) {
	var out DeleteRunResult
	if strings.TrimSpace(req.RunID) == "" {
		return out, fmt.Errorf("orchestrator: run id is required")
	}
	if req.Workspace == "" {
		return out, fmt.Errorf("orchestrator: workspace is required")
	}
	runDir, err := fsx.ResolveRunDir(req.Workspace, req.RunID)
	if err != nil {
		return out, err
	}
	// The lock serializes with engines; a held lock means live work.
	// Dashboard loops are re-entrant in-process, so the web layer must
	// refuse those before calling here.
	unlock, err := acquireRunLock(runDir, req.RunID)
	if err != nil {
		if errors.Is(err, errEngineLocked) {
			return out, fmt.Errorf("%w (stop it first)", ErrRunBusy)
		}
		return out, err
	}
	defer unlock()
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		run, err := db.GetRun(ctx, conn, req.RunID)
		if err != nil {
			return err
		}
		out.RunID, out.Status = run.ID, run.Status
		gone, err := db.DeleteRun(ctx, conn, req.RunID)
		if err != nil {
			return err
		}
		if !gone {
			return fmt.Errorf("orchestrator: run vanished: %w", storage.ErrNotFound)
		}
		return nil
	}); err != nil {
		return out, err
	}
	if err := fsx.RemoveRunDir(req.Workspace, req.RunID); err != nil {
		out.ArtifactsWarning = err.Error()
		return out, nil
	}
	out.ArtifactsRemoved = true
	return out, nil
}
