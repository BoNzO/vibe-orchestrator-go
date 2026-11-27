package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/BoNzO/vibe-boilerplate-go/internal/clock"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/offline"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

type offlineChanges []string

func (c *offlineChanges) String() string { return "candidate paths" }
func (c *offlineChanges) Set(s string) error {
	*c = append(*c, s)
	return nil
}

// cmdOffline exposes deterministic scheduling, isolated execution and result
// recovery. It never grants task approval or invokes M2 reviews and gates.
func (c *command) cmdOffline(args []string) (code int) {
	if len(args) == 0 || (args[0] != "execute" && args[0] != "recover-result" && args[0] != "run-plan" && args[0] != "resume") {
		return c.fail("offline: expected execute, recover-result, run-plan or resume")
	}
	action := args[0]
	fs := flag.NewFlagSet("offline "+action, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var dbPath, control, stages, records, proofs, connection, podman, imageID string
	var runID, intentID, attemptID, source, baseline, agent, model, message string
	var planPath, prdPath, runDir string
	var approvePlan bool
	var changes offlineChanges
	fs.StringVar(&planPath, "plan", "", "deterministic owner-provided plan JSON")
	fs.StringVar(&prdPath, "prd", "", "test PRD snapshot input")
	fs.StringVar(&runDir, "run-dir", "", "private run lifecycle directory")
	fs.BoolVar(&approvePlan, "approve-plan", false, "explicitly authorize the supplied deterministic plan; does not approve tasks")
	fs.StringVar(&dbPath, "db", "", "existing SQLite state file")
	fs.StringVar(&control, "control", "", "private execution control directory")
	fs.StringVar(&stages, "stages", "", "private staging directory")
	fs.StringVar(&records, "records", "", "private retained-effect records directory")
	fs.StringVar(&proofs, "proofs", "", "private preservation proofs directory")
	fs.StringVar(&connection, "connection", "", "dedicated rootless Podman connection")
	fs.StringVar(&podman, "podman", "", "absolute trusted Podman binary")
	fs.StringVar(&imageID, "image-id", "", "immutable locally available image ID")
	fs.StringVar(&runID, "run", "", "existing run ID")
	fs.StringVar(&intentID, "intent", "", "new or settled intent ID")
	fs.StringVar(&attemptID, "attempt", "", "existing running attempt ID")
	fs.StringVar(&source, "workspace", "", "isolated clean run worktree")
	fs.StringVar(&baseline, "baseline", "", "authorized baseline Git commit")
	fs.StringVar(&agent, "agent", "", "offline image agent")
	fs.StringVar(&model, "model", "", "offline image model")
	fs.StringVar(&message, "message", "", "literal bounded invocation message")
	fs.Var(&changes, "change", "candidate path to import; repeat for each path")
	if err := fs.Parse(args[1:]); err != nil || len(fs.Args()) != 0 {
		return c.fail("offline: invalid arguments")
	}
	if dbPath == "" || control == "" || stages == "" || records == "" || proofs == "" || connection == "" || podman == "" || imageID == "" {
		return c.fail("offline: missing explicit trusted input")
	}
	if action != "run-plan" && action != "resume" && (intentID == "" || attemptID == "" || (action == "execute" && (runID == "" || source == "" || baseline == "" || agent == "" || model == "" || message == "" || len(changes) == 0))) {
		return c.fail("offline: missing execution identity or candidate paths")
	}
	if action == "run-plan" && (planPath == "" || prdPath == "" || runDir == "" || runID == "" || source == "" || baseline == "" || !approvePlan || agent == "" || model == "" || message == "" || attemptID != "" || intentID != "" || len(changes) != 0) {
		return c.fail("offline: run-plan requires explicit plan approval and scope; attempt, intent and changes are derived")
	}
	if action == "resume" && (runID == "" || source != "" || baseline != "" || runDir != "" || agent != "" || model != "" || message != "" || planPath != "" || prdPath != "" || approvePlan || intentID != "" || attemptID != "" || len(changes) != 0) {
		return c.fail("offline: resume derives scope and invocation from the authorized run")
	}
	for _, p := range []string{dbPath, control, stages, records, proofs, podman} {
		if !filepath.IsAbs(p) || filepath.Clean(p) != p {
			return c.fail("offline: trusted paths must be absolute and clean")
		}
	}
	if action != "recover-result" && action != "resume" && (!filepath.IsAbs(source) || filepath.Clean(source) != source) {
		return c.fail("offline: workspace must be absolute and clean")
	}
	for _, sensitive := range []string{dbPath, control, records, proofs} {
		if offlinePathsOverlap(stages, sensitive) || (source != "" && offlinePathsOverlap(source, sensitive)) {
			return c.fail("offline: sensitive state paths overlap an agent or source workspace")
		}
	}
	if source != "" && offlinePathsOverlap(stages, source) {
		return c.fail("offline: staging and source workspace overlap")
	}
	if action == "execute" {
		return c.fail("offline: direct attempt execution retired; use run-plan or resume")
	}
	for _, dir := range []string{control, stages, records, proofs, filepath.Dir(dbPath)} {
		resolved, err := filepath.EvalSymlinks(dir)
		if err != nil || resolved != dir {
			return c.fail("offline: trusted directory must exist without symbolic aliases: %s", dir)
		}
	}
	if source != "" {
		resolved, err := filepath.EvalSymlinks(source)
		if err != nil || resolved != source {
			return c.fail("offline: workspace must exist without symbolic aliases")
		}
	}
	if action == "run-plan" {
		for _, private := range []string{stages, source, control, records, proofs, dbPath} {
			if offlinePathsOverlap(runDir, private) {
				return c.fail("offline: run directory overlaps execution resources")
			}
		}
	}
	if info, err := os.Lstat(dbPath); err == nil && !info.Mode().IsRegular() {
		return c.fail("offline: database must be a regular file without aliases")
	} else if err != nil && !os.IsNotExist(err) {
		return c.fail("offline: database path: %v", err)
	}
	parent := c.offlineContext
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, 35*time.Minute)
	defer cancel()
	domainRoot := c.offlineDomainRoot
	if domainRoot == "" {
		account, err := user.Current()
		if err != nil || !filepath.IsAbs(account.HomeDir) {
			return c.fail("offline: cannot establish OS account authority")
		}
		domainRoot = filepath.Join(account.HomeDir, ".vibe-execution-domain")
	}
	for _, resource := range []string{source, stages, dbPath, control, records, proofs, runDir} {
		if resource != "" && offlinePathsOverlap(resource, domainRoot) {
			return c.fail("offline: execution resource overlaps domain authority")
		}
	}
	domain, err := bindOfflineDomain(domainRoot, offlineDomainConfig{DB: dbPath, Control: control, Stages: stages, Records: records, Proofs: proofs, Binary: podman, Connection: connection, Image: imageID})
	if err != nil {
		return c.fail("offline: domain: %v", err)
	}
	defer func() { _ = domain.Release() }()
	db, err := storage.Open(dbPath, nil)
	if err != nil {
		return c.fail("offline: open state: %v", err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		return c.fail("offline: migrate state: %v", err)
	}
	if err := verifyJournalWatermark(ctx, db, domain.Root()); err != nil {
		return c.fail("offline: journal authority: %v", err)
	}
	defer func() {
		sealCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := sealJournalWatermark(sealCtx, db, domain.Root()); err != nil {
			code = c.fail("offline: seal journal authority: %v", err)
		}
	}()
	if action != "run-plan" && action != "resume" {
		if err := verifyOfflineAttempt(ctx, db, attemptID, runID, action == "execute"); err != nil {
			return c.fail("offline: attempt: %v", err)
		}
	}
	invocation := opencode.RunConfig{Agent: agent, Model: model, Message: message, Timeout: 30 * time.Second, MaxOutputBytes: 8 << 20}
	if action == "resume" {
		if err := db.QueryRowContext(ctx, `SELECT s.workspace,s.baseline,v.run_dir,v.agent,v.model,v.message,v.timeout_ns,v.output_limit FROM offline_run_scopes s JOIN offline_run_invocations v ON v.run_id=s.run_id WHERE s.run_id=?`, runID).Scan(&source, &baseline, &runDir, &invocation.Agent, &invocation.Model, &invocation.Message, &invocation.Timeout, &invocation.MaxOutputBytes); err != nil {
			return c.fail("offline: resume metadata: %v", err)
		}
		for _, private := range []string{dbPath, control, stages, records, proofs, domain.Root()} {
			if offlinePathsOverlap(source, private) || offlinePathsOverlap(runDir, private) {
				return c.fail("offline: resumed paths overlap trusted resources")
			}
		}
		resolved, err := filepath.EvalSymlinks(runDir)
		if err != nil || resolved != runDir {
			return c.fail("offline: resumed run directory changed")
		}
	}
	runtime, err := podmanruntime.New(podman, connection, 30*time.Second)
	if err != nil {
		return c.fail("offline: runtime: %v", err)
	}
	journal := sqlitejournal.Journal{DB: db}
	runtime = runtime.WithLedger(journal)
	launcher, err := podmanruntime.NewOfflineLauncher(runtime, journal, stages, imageID, workspace.BaselineLimits{MaxFiles: 1000, MaxFileBytes: 8 << 20, MaxTotalBytes: 128 << 20})
	if err != nil {
		return c.fail("offline: launcher: %v", err)
	}
	pipeline, err := offline.New(control, records, proofs, db, runtime, launcher, workspace.CandidateLimits{MaxChanges: 100, MaxFileBytes: 8 << 20, MaxTotalBytes: 128 << 20})
	if err != nil {
		return c.fail("offline: pipeline: %v", err)
	}
	if action == "resume" {
		return c.runOfflineLoop(ctx, db, pipeline, runID, runDir, invocation)
	}
	if action == "run-plan" {
		return c.runOfflinePlan(ctx, db, pipeline, runID, runDir, planPath, prdPath, source, baseline, opencode.RunConfig{Agent: agent, Model: model, Message: message, Timeout: 30 * time.Second, MaxOutputBytes: 8 << 20})
	}
	result, err := pipeline.RecoverResult(ctx, intentID, attemptID)
	if err != nil {
		return c.fail("offline: %s: %v", action, err)
	}
	if err := json.NewEncoder(c.out).Encode(result); err != nil {
		return c.fail("offline: write result: %v", err)
	}
	return ExitOK
}

func offlinePathsOverlap(a, b string) bool {
	for _, pair := range [][2]string{{a, b}, {b, a}} {
		rel, err := filepath.Rel(pair[0], pair[1])
		if err == nil && (rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))) {
			return true
		}
	}
	return false
}

func verifyOfflineAttempt(ctx context.Context, db *storage.DB, attemptID, runID string, fresh bool) error {
	var gotRun, attemptStatus, taskStatus, runStatus string
	err := db.QueryRowContext(ctx, `SELECT a.run_id,a.status,t.status,r.status FROM attempts a JOIN tasks t ON t.id=a.task_id JOIN runs r ON r.id=a.run_id WHERE a.id=?`, attemptID).Scan(&gotRun, &attemptStatus, &taskStatus, &runStatus)
	if err != nil {
		return err
	}
	if fresh {
		// A running row alone is not owner authorization. The scheduler is now
		// connected: only run-plan/resume may derive scope and invoke a writer.
		return fmt.Errorf("offline: direct attempt execution retired; use run-plan or resume: %w", storage.ErrIntentConflict)
	}

	return nil
}

// runOfflinePlan enters the same planner lifecycle and serial scheduler as a normal run.
func (c *command) runOfflinePlan(ctx context.Context, db *storage.DB, pipeline *offline.Pipeline, runID, runDir, planPath, prdPath, source, baseline string, invocation opencode.RunConfig) int {
	if !filepath.IsAbs(runDir) || filepath.Clean(runDir) != runDir || offlinePathsOverlap(runDir, source) {
		return c.fail("offline: invalid private run directory")
	}
	resolved, err := filepath.EvalSymlinks(runDir)
	if err != nil || resolved != runDir {
		return c.fail("offline: run directory must exist without aliases")
	}
	raw, err := os.ReadFile(planPath)
	if err != nil {
		return c.fail("offline: read plan: %v", err)
	}
	plan, err := contracts.DecodePlan(raw)
	if err != nil {
		return c.fail("offline: decode plan: %v", err)
	}
	prd, err := os.ReadFile(prdPath)
	if err != nil {
		return c.fail("offline: read PRD: %v", err)
	}
	planned, err := orchestrator.PlanRun(ctx, db, nil, orchestrator.PlanRequest{RunID: runID, RunDir: runDir, PRDMarkdown: string(prd), DeterministicPlan: &plan, OfflineScope: &orchestrator.OfflineScope{Workspace: source, Baseline: baseline}, OfflineInvocation: &invocation, MaxAttempts: 1})
	if err != nil {
		return c.fail("offline: plan lifecycle: %v", err)
	}
	if err := orchestrator.ApprovePlan(ctx, db, clock.System{}, runID, planned.ApprovalID, "owner", true, "explicit --approve-plan", ""); err != nil {
		return c.fail("offline: authorize plan: %v", err)
	}
	return c.runOfflineLoop(ctx, db, pipeline, runID, runDir, invocation)
}

func (c *command) runOfflineLoop(ctx context.Context, db *storage.DB, pipeline *offline.Pipeline, runID, runDir string, invocation opencode.RunConfig) int {
	result, err := orchestrator.Loop(ctx, db, nil, orchestrator.LoopConfig{RunID: runID, RunDir: runDir, MaxAttempts: 1, MaxWallSeconds: 1800, Offline: &orchestrator.OfflineExecution{Pipeline: pipeline, Invocation: invocation}})
	if err != nil {
		return c.fail("offline: scheduler: %v", err)
	}
	if err := json.NewEncoder(c.out).Encode(result); err != nil {
		return c.fail("offline: write result: %v", err)
	}
	return ExitOK
}
