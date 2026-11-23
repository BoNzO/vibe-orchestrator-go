package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"

	"github.com/BoNzO/vibe-boilerplate-go/internal/logging"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// deleteResult is the machine-readable verdict of `vibe delete`.
type deleteResult struct {
	RunID            string `json:"run_id"`
	Status           string `json:"status"`
	ArtifactsRemoved bool   `json:"artifacts_removed"`
	ArtifactsWarning string `json:"artifacts_warning,omitempty"`
	OK               bool   `json:"ok"`
	Error            string `json:"error,omitempty"`
}

// cmdDelete hard-deletes a run and its artifacts. Deletion is
// irreversible, so it requires --yes: without it the command names
// what would be removed and refuses.
func (c *command) cmdDelete(args []string) int {
	var o globalOpts
	var runID string
	var yes bool
	if _, ok := c.parseFlags("delete", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.StringVar(&runID, "run", "", "run id to delete (required)")
		fs.BoolVar(&yes, "yes", false, "confirm irreversible deletion")
	}); !ok {
		return ExitError
	}
	if runID == "" {
		return c.fail("delete requires --run")
	}
	db, st, err := c.setup(o.config)
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	defer func() { _ = db.Close() }()
	ctx := context.Background()
	status := func() string {
		var s string
		_ = db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			run, err := db.GetRun(ctx, conn, runID)
			if err != nil {
				return err
			}
			s = run.Status
			return nil
		})
		return s
	}
	// Fail closed: without --yes, name the run and stop.
	if !yes {
		if s := status(); s == "" {
			return c.fail("run %s not found", runID)
		} else {
			return c.fail("not deleting run %s (status %s): re-run with --yes to hard-delete the run and .vibe/runs/%s", runID, s, runID)
		}
	}
	result := deleteResult{RunID: runID}
	res, err := orchestrator.DeleteRun(ctx, db, orchestrator.DeleteRunRequest{RunID: runID, Workspace: st.workspace})
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			result.Error = fmt.Sprintf("run %s not found", runID)
		} else {
			result.Error = logging.Redact(err.Error())
		}
		if o.json {
			return c.emitJSON(result)
		}
		return c.fail("%s", result.Error)
	}
	result.OK = true
	result.Status = res.Status
	result.ArtifactsRemoved = res.ArtifactsRemoved
	result.ArtifactsWarning = res.ArtifactsWarning
	if o.json {
		return c.emitJSON(result)
	}
	fmt.Fprintf(c.out, "deleted run %s (status %s, artifacts removed)\n", res.RunID, res.Status)
	if res.ArtifactsWarning != "" {
		fmt.Fprintf(c.err, "vibe: warning: %s\n", logging.Redact(res.ArtifactsWarning))
	}
	return ExitOK
}
