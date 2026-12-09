// Package cli implements the vibe command surface (E9): init, doctor,
// plan, prd check, run, status, tasks, logs, pause, resume, approve,
// reject and report. Every command is a pure function of argv plus injected
// stdio, so hermetic tests drive the full loop with the fake OpenCode
// CLI. Exit codes are stable: 0 success, 1 error, 2 human decision
// pending (approval, pause, replan review).
package cli

import (
	"context"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/BoNzO/vibe-boilerplate-go/internal/clock"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/fsx"
	"github.com/BoNzO/vibe-boilerplate-go/internal/ids"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// Exit codes. Stable contract: scripts and dashboards match on them.
const (
	ExitOK         = 0
	ExitError      = 1
	ExitNeedsHuman = 2
)

//go:embed example.yaml
var exampleConfig []byte

// ExampleConfig returns the bytes `init` writes. Tests assert it stays
// identical to the canonical config example at the repo root.
func ExampleConfig() []byte {
	return exampleConfig
}

// Run dispatches argv and returns the process exit code. stdio is
// injected so tests capture output without subprocesses.
func Run(args []string, stdout, stderr io.Writer) int {
	if needsIsolatedAgent(args) {
		fmt.Fprintln(stderr, "vibe: isolation unavailable: agent execution requires the admitted container path")
		return ExitError
	}
	return runLegacy(args, stdout, stderr, false)
}

// The legacy dispatcher is reachable only within this package. Product
// entrypoints use Run; test fixtures can exercise old behavior separately.
func runLegacy(args []string, stdout, stderr io.Writer, legacyTest bool) int {
	c := &command{out: stdout, err: stderr, legacyTest: legacyTest}
	if len(args) == 0 {
		c.usage()
		return ExitError
	}
	if args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		c.usage()
		return ExitOK
	}
	name, rest := args[0], args[1:]
	switch name {
	case "init":
		return c.cmdInit(rest)
	case "doctor":
		return c.cmdDoctor(rest)
	case "plan":
		return c.cmdPlan(rest)
	case "prd":
		return c.cmdPRD(rest)
	case "run":
		return c.cmdRunLoop(rest)
	case "offline":
		return c.cmdOffline(rest)
	case "status":
		return c.cmdStatus(rest)
	case "tasks":
		return c.cmdTasks(rest)
	case "logs":
		return c.cmdLogs(rest)
	case "failures":
		return c.cmdFailures(rest)
	case "pause":
		return c.cmdPause(rest)
	case "hold":
		return c.cmdHold(rest)
	case "resume":
		return c.cmdResume(rest)
	case "recover":
		return c.cmdRecover(rest)
	case "delete":
		return c.cmdDelete(rest)
	case "retry":
		return c.cmdRetry(rest)
	case "approve":
		return c.cmdDecide(rest, true)
	case "reject":
		return c.cmdDecide(rest, false)
	case "skip":
		return c.cmdSkip(rest)
	case "serve":
		return c.cmdServe(rest)
	case "version":
		return c.cmdVersion(rest)
	case "report":
		return c.cmdReport(rest)
	case "verify":
		return c.cmdVerify(rest)
	case "fence":
		return c.cmdFence(rest)
	default:
		fmt.Fprintf(stderr, "vibe: unknown command %q\n\n", name)
		c.usage()
		return ExitError
	}
}

func needsIsolatedAgent(args []string) bool {
	if len(args) == 0 {
		return false
	}
	if len(args) == 2 && (args[1] == "-h" || args[1] == "--help") {
		return false
	}
	if len(args) == 3 && args[0] == "prd" && (args[2] == "-h" || args[2] == "--help") {
		return false
	}
	switch args[0] {
	case "plan", "run", "resume", "recover":
		return true
	case "prd":
		if len(args) < 2 {
			return false
		}
		if args[1] == "convert" {
			return true
		}
	}
	return false
}

type command struct {
	offlineContext    context.Context // test-injected transition observer; not a product flag
	offlineDomainRoot string          // injected only by package tests; no product flag or environment override
	out               io.Writer
	err               io.Writer
	legacyTest        bool
}

func (c *command) usage() {
	fmt.Fprint(c.out, `vibe — local-first X/Y/R development platform

Usage: vibe [--config vibe.yaml] <command> [flags]

Commands:
  init                 create vibe.yaml and .vibe/ layout (never overwrites)
  init --agents        write agent files for configured names (missing only, or overwrite with --force)
  doctor               validate config, probe OpenCode, check repo and state
  plan    --prd F --run ID   snapshot PRD and generate the plan via X
  prd check --prd F [--suggest]   validate PRD requirement IDs before planning
  prd convert --prd F [--out F]   rewrite an unoptimized PRD into the platform format
  run     --run ID     drive the serial loop to completion
  offline run-plan      schedule an owner-approved deterministic plan in the isolated M1 pipeline
    --authority-stdio --authority-config F  run the remote-journal guest controller
  offline execute       retired: use the authorized run-plan/resume lifecycle
  offline resume        recover an authorized offline run without overriding scope or invocation
  offline recover-result   verify a settled offline attempt after controller restart
  status  --run ID     run summary (tasks, approvals, budget)
  tasks   --run ID     list tasks of the active plan
  logs    --run ID     show the audit event trail
  failures --run ID [--json]   cluster recorded failure classifications
  pause   --run ID     park a running run
  hold    --run ID     park a running run awaiting a human decision
  resume  --run ID     return a paused or awaiting run to running
  recover --run ID     reconcile a run after its engine has stopped
  delete  --run ID --yes   hard-delete a run and its artifacts (irreversible)
  retry   --run ID --task ID   retry an uncertain recovered task
  approve --approval ID   decide a pending plan approval
  reject  --approval ID   reject a pending plan or skip approval
  skip    --run ID --task ID   request a scope-skip decision
  report  --run ID     requirement traceability and evidence report
  verify init --run ID --prd F        create an immutable hardened run
  verify criteria|policy --run ID --file F   owner-versioned protected inputs
  verify task|final --run ID ...      run the trusted verification lifecycle (no live runtime in this build)
  verify status --run ID [--json]     read-only verification state
  fence status --authority F          read-only host fencing authority
  fence request --authority F --epoch N --reason R   persist fencing intent
  serve                  embedded dashboard (loopback only, bearer auth)
  version                build version

Flags:
  --config PATH   config file (default vibe.yaml in the workspace root)
  --json          machine-readable output (status, tasks, logs, report, doctor, prd check)
  -h, --help      this help

Exit codes: 0 success · 1 error · 2 human decision pending.
Set VIBE_AUTH_TOKEN to authorize dashboard mutations.
Run vibe version to identify the release under test.
`)
}

func (c *command) fail(format string, args ...any) int {
	fmt.Fprintf(c.err, "vibe: "+format+"\n", args...)
	return ExitError
}

// settings carries the resolved workspace context of one invocation.
type settings struct {
	workspace string
	config    contracts.Config
	env       []string
	schemas   map[string]string
}

// resolveDBPath maps the configured storage.path to a database file.
// Empty selects the default location outside the worktree; relative
// paths resolve against the workspace (legacy layout). When the default
// is selected but no database exists there yet, a legacy in-worktree
// database is reused with a warning instead of silently forking state.
func resolveDBPath(ws, configured string, warn io.Writer) (string, error) {
	if configured != "" {
		return filepath.Join(ws, configured), nil
	}
	def, err := contracts.DefaultStatePath(ws)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(def); err == nil {
		return def, nil
	}
	if legacy, lerr := fsx.Contain(ws, filepath.Join(".vibe", "state.db")); lerr == nil {
		if _, serr := os.Stat(legacy); serr == nil {
			if warn != nil {
				fmt.Fprintf(warn, "vibe: warning: using legacy in-worktree state database at %s; move it to %s to keep engine state out of worktree diffs\n", legacy, def)
			}
			return legacy, nil
		}
	}
	return def, nil
}

func (c *command) setup(configPath string) (*storage.DB, *settings, error) {
	ws, err := os.Getwd()
	if err != nil {
		return nil, nil, fmt.Errorf("workspace: %w", err)
	}
	ws, err = filepath.Abs(ws)
	if err != nil {
		return nil, nil, fmt.Errorf("workspace: %w", err)
	}
	if configPath == "" {
		configPath = "vibe.yaml"
	}
	if !filepath.IsAbs(configPath) {
		configPath = filepath.Join(ws, configPath)
	}
	cfg, err := contracts.LoadConfig(configPath)
	if err != nil {
		return nil, nil, err
	}
	dbPath, err := resolveDBPath(ws, cfg.Storage.Path, c.err)
	if err != nil {
		return nil, nil, err
	}
	db, err := storage.Open(dbPath, clock.System{})
	if err != nil {
		return nil, nil, err
	}
	if err := db.Migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, nil, err
	}
	_, schemas, err := contracts.MaterializeSchemas()
	if err != nil {
		_ = db.Close()
		return nil, nil, err
	}
	return db, &settings{
		workspace: ws, config: cfg,
		env:     opencode.BuildEnv(cfg.OpenCode.EnvAllowlist),
		schemas: schemas,
	}, nil
}

func (c *command) parseFlags(name, usage string, args []string, fn func(fs *flag.FlagSet)) (*flag.FlagSet, bool) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(c.err)
	fn(fs)
	if err := fs.Parse(args); err != nil {
		return nil, false
	}
	_ = usage
	return fs, true
}

func (c *command) emitJSON(v any) int {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return c.fail("encode json: %v", err)
	}
	fmt.Fprintln(c.out, string(raw))
	return ExitOK
}

func newCorrID() string {
	id, err := ids.New("corr")
	if err != nil {
		return "corr-fallback"
	}
	return id
}

// probeVersion records the CLI version for drift detection. A CLI that
// cannot report its version cannot produce audited attempts.
func probeVersion(ctx context.Context, executable string) (string, error) {
	return opencode.ProbeVersion(ctx, executable)
}
