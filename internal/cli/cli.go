// Package cli implements the vibe command surface (E9): init, doctor,
// plan, run, status, tasks, logs, pause, resume, approve, reject and
// report. Every command is a pure function of argv plus injected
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
	"strings"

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
	c := &command{out: stdout, err: stderr}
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
	case "run":
		return c.cmdRunLoop(rest)
	case "status":
		return c.cmdStatus(rest)
	case "tasks":
		return c.cmdTasks(rest)
	case "logs":
		return c.cmdLogs(rest)
	case "pause":
		return c.cmdPause(rest)
	case "resume":
		return c.cmdResume(rest)
	case "recover":
		return c.cmdRecover(rest)
	case "retry":
		return c.cmdRetry(rest)
	case "approve":
		return c.cmdDecide(rest, true)
	case "reject":
		return c.cmdDecide(rest, false)
	case "skip":
		return c.cmdSkip(rest)
	case "report":
		return c.cmdReport(rest)
	default:
		fmt.Fprintf(stderr, "vibe: unknown command %q\n\n", name)
		c.usage()
		return ExitError
	}
}

type command struct {
	out io.Writer
	err io.Writer
}

func (c *command) usage() {
	fmt.Fprint(c.out, `vibe — local-first X/Y/R development platform

Usage: vibe [--config vibe.yaml] <command> [flags]

Commands:
  init                 create vibe.yaml and .vibe/ layout (never overwrites)
  doctor               validate config, probe OpenCode, check repo and state
  plan    --prd F --run ID   snapshot PRD and generate the plan via X
  run     --run ID     drive the serial loop to completion
  status  --run ID     run summary (tasks, approvals, budget)
  tasks   --run ID     list tasks of the active plan
  logs    --run ID     show the audit event trail
  pause   --run ID     park a running run
  resume  --run ID     return a parked run to running
  recover --run ID     reconcile a run after its engine has stopped
  retry   --run ID --task ID   retry an uncertain recovered task
  approve --approval ID   decide a pending plan approval
  reject  --approval ID   reject a pending plan or skip approval
  skip    --run ID --task ID   request a scope-skip decision
  report  --run ID     requirement traceability and evidence report

Flags:
  --config PATH   config file (default vibe.yaml in the workspace root)
  --json          machine-readable output (status, tasks, logs, report, doctor)
  -h, --help      this help

Exit codes: 0 success · 1 error · 2 human decision pending.
The web dashboard (serve) arrives with E10.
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
	dbPath := cfg.Storage.Path
	if !filepath.IsAbs(dbPath) {
		dbPath = filepath.Join(ws, dbPath)
	}
	db, err := storage.Open(dbPath, clock.System{})
	if err != nil {
		return nil, nil, err
	}
	if err := db.Migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, nil, err
	}
	schemas, err := ensureSchemas(ws)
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

// ensureSchemas materializes the embedded agent schemas next to the
// workspace so prompts can point agents at a readable file. The bytes
// always match what validation enforces; existing files are kept.
func ensureSchemas(workspace string) (map[string]string, error) {
	out := map[string]string{}
	for _, name := range []string{"plan", "developer", "review"} {
		data, err := contracts.SchemaText(name)
		if err != nil {
			return nil, err
		}
		rel := filepath.Join(".vibe", "schemas", name+".schema.json")
		full := filepath.Join(workspace, rel)
		if _, err := os.Stat(full); err != nil {
			if werr := fsx.WriteFileAtomic(full, data, 0o600); werr != nil {
				return nil, werr
			}
		}
		out[name] = rel
	}
	return out, nil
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

// runDirFor resolves the run artifact directory for one run id.
func runDirFor(workspace, runID string) (string, error) {
	if runID == "" || runID == "." || runID == ".." || strings.ContainsAny(runID, `/\\`) {
		return "", fmt.Errorf("invalid run id %q: expected one path component", runID)
	}
	root := filepath.Join(workspace, ".vibe", "runs")
	realWorkspace, err := filepath.EvalSymlinks(workspace)
	if err != nil {
		return "", err
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	if realRoot != filepath.Join(realWorkspace, ".vibe", "runs") {
		return "", fmt.Errorf("run artifacts directory is redirected")
	}
	full := filepath.Join(root, runID)
	if info, err := os.Lstat(full); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("run directory %q is a symlink", runID)
	} else if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	return fsx.Contain(root, full)
}

// probeVersion records the CLI version for drift detection. A CLI that
// cannot report its version cannot produce audited attempts.
func probeVersion(ctx context.Context, executable string) (string, error) {
	return opencode.ProbeVersion(ctx, executable)
}
