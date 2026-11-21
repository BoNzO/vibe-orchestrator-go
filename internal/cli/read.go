package cli

import (
	"context"
	"flag"
	"fmt"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/clock"
	"github.com/BoNzO/vibe-boilerplate-go/internal/fsx"
	"github.com/BoNzO/vibe-boilerplate-go/internal/logging"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// runCtx loads the run row or fails with a stable error.
func (c *command) runCtx(ctx context.Context, db *storage.DB, runID string) (storage.Run, int) {
	run, err := db.GetRun(ctx, db, runID)
	if err != nil {
		return run, c.fail("run %s: %v", runID, logging.Redact(err.Error()))
	}
	return run, ExitOK
}

// cmdStatus prints the run summary: status, tasks, approvals, budget.
func (c *command) cmdStatus(args []string) int {
	var o globalOpts
	var runID string
	if _, ok := c.parseFlags("status", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.StringVar(&runID, "run", "", "run id (required)")
	}); !ok {
		return ExitError
	}
	if runID == "" {
		return c.fail("status requires --run")
	}
	ctx := context.Background()
	db, _, err := c.setup(o.config)
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	defer func() { _ = db.Close() }()
	rep, err := orchestrator.BuildReport(ctx, db, runID)
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	if o.json {
		return c.emitJSON(rep)
	}
	done := 0
	for _, t := range rep.Tasks {
		if t.Status == "approved" || t.Status == "skipped" {
			done++
		}
	}
	fmt.Fprintf(c.out, "run %s: %s (plan v%d, tasks %d/%d done, approvals pending %d, events %d)\n",
		rep.RunID, rep.Status, rep.PlanVersion, done, len(rep.Tasks),
		len(rep.PendingApprovals), rep.Events)
	if rep.Budget != nil {
		fmt.Fprintf(c.out, "budget: attempts %d/%d replans %d/%d wall %ds/%ds tokens %d/%d cost %.4f\n",
			rep.Budget.UsedAttempts, rep.Budget.MaxAttempts,
			rep.Budget.UsedReplans, rep.Budget.MaxReplans,
			rep.Budget.WallSecs, rep.Budget.MaxWallSeconds,
			rep.Budget.InputTokens+rep.Budget.OutputTokens, 0, rep.Budget.Cost)
	}
	return ExitOK
}

// cmdTasks lists the tasks of the active plan with their states.
func (c *command) cmdTasks(args []string) int {
	var o globalOpts
	var runID string
	if _, ok := c.parseFlags("tasks", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.StringVar(&runID, "run", "", "run id (required)")
	}); !ok {
		return ExitError
	}
	if runID == "" {
		return c.fail("tasks requires --run")
	}
	ctx := context.Background()
	db, _, err := c.setup(o.config)
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	defer func() { _ = db.Close() }()
	rep, err := orchestrator.BuildReport(ctx, db, runID)
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	if o.json {
		return c.emitJSON(rep.Tasks)
	}
	for _, t := range rep.Tasks {
		extra := ""
		if t.Verdict != "" {
			extra += " verdict=" + t.Verdict
		}
		if t.GateGreen != nil {
			if *t.GateGreen {
				extra += " gates=green"
			} else {
				extra += " gates=red"
			}
		}
		fmt.Fprintf(c.out, "%s [%s] attempts=%d%s — %s\n", t.ID, t.Status, t.Attempts, extra, t.Title)
	}
	return ExitOK
}

// cmdLogs prints the audit event trail, newest last.
func (c *command) cmdLogs(args []string) int {
	var o globalOpts
	var runID string
	var limit int
	if _, ok := c.parseFlags("logs", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.StringVar(&runID, "run", "", "run id (required)")
		fs.IntVar(&limit, "limit", 100, "max events")
	}); !ok {
		return ExitError
	}
	if runID == "" {
		return c.fail("logs requires --run")
	}
	ctx := context.Background()
	db, _, err := c.setup(o.config)
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	defer func() { _ = db.Close() }()
	if _, code := c.runCtx(ctx, db, runID); code != ExitOK {
		return code
	}
	events, err := db.ListEvents(ctx, db, runID, limit)
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	if o.json {
		return c.emitJSON(events)
	}
	for _, e := range events {
		task := ""
		if e.TaskID != "" {
			task = " " + e.TaskID
		}
		fmt.Fprintf(c.out, "#%d %s%s %s %s %s\n", e.ID, e.Type, task, e.Actor, e.Payload, e.CreatedAt)
	}
	return ExitOK
}

// cmdHold parks a running run awaiting a human decision. Unlike pause,
// which records an operator stop, hold records that the engine needs a
// judgment call; resume releases either state.
func (c *command) cmdHold(args []string) int {
	var o globalOpts
	var runID, reason string
	if _, ok := c.parseFlags("hold", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.StringVar(&runID, "run", "", "run id (required)")
		fs.StringVar(&reason, "reason", "operator hold", "reason")
	}); !ok {
		return ExitError
	}
	if runID == "" {
		return c.fail("hold requires --run")
	}
	db, _, err := c.setup(o.config)
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	defer func() { _ = db.Close() }()
	if err := orchestrator.RequestHuman(context.Background(), db, runID, "owner", reason, newCorrID()); err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	fmt.Fprintf(c.out, "run %s awaiting human\n", runID)
	return ExitNeedsHuman
}

// cmdPause parks a running run.
func (c *command) cmdPause(args []string) int {
	var o globalOpts
	var runID, reason string
	if _, ok := c.parseFlags("pause", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.StringVar(&runID, "run", "", "run id (required)")
		fs.StringVar(&reason, "reason", "operator pause", "reason")
	}); !ok {
		return ExitError
	}
	if runID == "" {
		return c.fail("pause requires --run")
	}
	db, _, err := c.setup(o.config)
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	defer func() { _ = db.Close() }()
	if err := orchestrator.PauseRun(context.Background(), db, runID, "owner", reason, newCorrID()); err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	fmt.Fprintf(c.out, "run %s paused\n", runID)
	return ExitOK
}

// cmdResume returns a parked run to running.
func (c *command) cmdResume(args []string) int {
	var o globalOpts
	var runID string
	if _, ok := c.parseFlags("resume", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.StringVar(&runID, "run", "", "run id (required)")
	}); !ok {
		return ExitError
	}
	if runID == "" {
		return c.fail("resume requires --run")
	}
	db, _, err := c.setup(o.config)
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	defer func() { _ = db.Close() }()
	if err := orchestrator.ResumeRun(context.Background(), db, runID, "owner", newCorrID()); err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	fmt.Fprintf(c.out, "run %s running\n", runID)
	return ExitOK
}

// cmdRecover is explicit because the caller must know the previous engine
// has stopped before its running attempts are marked uncertain.
func (c *command) cmdRecover(args []string) int {
	var o globalOpts
	var runID string
	if _, ok := c.parseFlags("recover", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.StringVar(&runID, "run", "", "run id (required)")
	}); !ok {
		return ExitError
	}
	if runID == "" {
		return c.fail("recover requires --run")
	}
	db, st, err := c.setup(o.config)
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	defer func() { _ = db.Close() }()
	runDir, err := fsx.RunDir(st.workspace, runID)
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	if err := orchestrator.RecoverRun(context.Background(), db, runID, runDir, "", "owner", newCorrID()); err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	fmt.Fprintf(c.out, "run %s recovered; inspect blocked tasks before retry or resume\n", runID)
	return ExitOK
}

// cmdRetry records an explicit decision to retry a blocked task. With
// --force it also overrides an exhausted per-task budget and retries a
// failed attempt; the override is audited on the task.ready event.
func (c *command) cmdRetry(args []string) int {
	var o globalOpts
	var runID, taskID string
	var force bool
	if _, ok := c.parseFlags("retry", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.StringVar(&runID, "run", "", "run id (required)")
		fs.StringVar(&taskID, "task", "", "task id (required)")
		fs.BoolVar(&force, "force", false, "explicitly override an exhausted attempt budget for one more attempt")
	}); !ok {
		return ExitError
	}
	if runID == "" || taskID == "" {
		return c.fail("retry requires --run and --task")
	}
	db, st, err := c.setup(o.config)
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	defer func() { _ = db.Close() }()
	if err := orchestrator.RetryRecoveredTask(context.Background(), db, runID, taskID,
		st.config.Execution.MaxAttemptsPerTask, "owner", force, newCorrID()); err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	run, err := db.GetRun(context.Background(), db, runID)
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	if run.Status == "running" {
		fmt.Fprintf(c.out, "task %s ready; run %s resumed by the retry, run it to continue\n", taskID, runID)
		return ExitOK
	}
	fmt.Fprintf(c.out, "task %s ready; run %s is %s, resume it to continue\n", taskID, runID, run.Status)
	return ExitOK
}

// cmdDecide records a human decision on a plan or skip approval.
// approve=true approves, false rejects.
func (c *command) cmdDecide(args []string, approve bool) int {
	verb := "approve"
	if !approve {
		verb = "reject"
	}
	var o globalOpts
	var approvalID, reason, actor string
	if _, ok := c.parseFlags(verb, "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.StringVar(&approvalID, "approval", "", "approval id (required)")
		fs.StringVar(&reason, "reason", "", "decision reason")
		fs.StringVar(&actor, "actor", "owner", "deciding human")
	}); !ok {
		return ExitError
	}
	if approvalID == "" {
		return c.fail("%s requires --approval", verb)
	}
	ctx := context.Background()
	db, _, err := c.setup(o.config)
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	defer func() { _ = db.Close() }()
	appr, err := db.GetApproval(ctx, db, approvalID)
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	corr := newCorrID()
	switch appr.Kind {
	case orchestrator.ApprovalKindPlan:
		if err := orchestrator.ApprovePlan(ctx, db, clock.System{}, appr.RunID, approvalID, actor, approve, reason, corr); err != nil {
			return c.fail("%v", logging.Redact(err.Error()))
		}
	case orchestrator.ApprovalKindSkip:
		if err := orchestrator.DecideSkipApproval(ctx, db, approvalID, actor, approve, reason, corr); err != nil {
			return c.fail("%v", logging.Redact(err.Error()))
		}
	default:
		return c.fail("unknown approval kind %q", appr.Kind)
	}
	fmt.Fprintf(c.out, "approval %s %sed\n", approvalID, verb[:len(verb)-1])
	return ExitOK
}

// cmdSkip requests a human scope decision to drop one in-scope task.
// The request only opens the decision; approve applies it.
func (c *command) cmdSkip(args []string) int {
	var o globalOpts
	var runID, taskID, risk, reason string
	var ttl string
	if _, ok := c.parseFlags("skip", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.StringVar(&runID, "run", "", "run id (required)")
		fs.StringVar(&taskID, "task", "", "task id (required)")
		fs.StringVar(&risk, "risk", "scope", "risk note")
		fs.StringVar(&reason, "reason", "", "why the scope is dropped")
		fs.StringVar(&ttl, "ttl", "", "decision validity like 24h (default 24h)")
	}); !ok {
		return ExitError
	}
	if runID == "" || taskID == "" {
		return c.fail("skip requires --run and --task")
	}
	var dur time.Duration
	if ttl != "" {
		var err error
		dur, err = time.ParseDuration(ttl)
		if err != nil || dur <= 0 {
			return c.fail("bad --ttl %q", ttl)
		}
	}
	db, _, err := c.setup(o.config)
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	defer func() { _ = db.Close() }()
	id, err := orchestrator.RequestSkipApproval(context.Background(), db, runID, taskID, risk, reason, dur, "owner", newCorrID())
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	if !o.json {
		fmt.Fprintf(c.out, "skip requested: %s (reason: %s); the run parks until you decide, then resume it\n", id, reason)
		return ExitNeedsHuman
	}
	if code := c.emitJSON(map[string]any{"approval": id}); code != ExitOK {
		return code
	}
	return ExitNeedsHuman
}

// cmdReport prints the requirement traceability and evidence report.
func (c *command) cmdReport(args []string) int {
	var o globalOpts
	var runID, format, outPath string
	if _, ok := c.parseFlags("report", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.StringVar(&runID, "run", "", "run id (required)")
		fs.StringVar(&format, "format", "md", "md or json")
		fs.StringVar(&outPath, "out", "", "write to file instead of stdout")
	}); !ok {
		return ExitError
	}
	if runID == "" {
		return c.fail("report requires --run")
	}
	if format != "md" && format != "json" {
		return c.fail("format must be md or json")
	}
	if o.json {
		format = "json"
	}
	ctx := context.Background()
	db, _, err := c.setup(o.config)
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	defer func() { _ = db.Close() }()
	rep, err := orchestrator.BuildReport(ctx, db, runID)
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	var data string
	if format == "json" {
		raw, err := jsonMarshal(rep)
		if err != nil {
			return c.fail("%v", err)
		}
		data = raw
	} else {
		data = renderMarkdown(rep)
	}
	if outPath != "" {
		if err := writeReportFile(outPath, data); err != nil {
			return c.fail("%v", err)
		}
		fmt.Fprintf(c.out, "report written: %s\n", outPath)
		return ExitOK
	}
	fmt.Fprintln(c.out, data)
	return ExitOK
}
