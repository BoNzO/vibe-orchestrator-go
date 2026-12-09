package cli

import (
	"flag"
	"fmt"

	"github.com/BoNzO/vibe-boilerplate-go/internal/logging"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
)

// cmdFailures prints the deterministic failure-cluster report for a run:
// counts by class and code over the recorded audit trail. Read-only and
// model-free, it fixes repair priorities from evidence instead of the
// most recent case.
func (c *command) cmdFailures(args []string) int {
	var o globalOpts
	var runID string
	if _, ok := c.parseFlags("failures", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.StringVar(&runID, "run", "", "run id (required)")
	}); !ok {
		return ExitError
	}
	if runID == "" {
		return c.fail("failures requires --run")
	}
	db, _, err := c.setup(o.config)
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	defer func() { _ = db.Close() }()
	rep, err := orchestrator.BuildFailureCluster(db, runID)
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	if o.json {
		return c.emitJSON(rep)
	}
	fmt.Fprintf(c.out, "run %s: %d classified failure(s)\n", runID, rep.Total)
	for _, e := range rep.Entries {
		fmt.Fprintf(c.out, "  %-14s %-24s %d\n", e.Class, e.Code, e.Count)
	}
	return ExitOK
}
