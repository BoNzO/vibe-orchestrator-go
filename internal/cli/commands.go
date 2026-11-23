package cli

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/clock"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/fsx"
	"github.com/BoNzO/vibe-boilerplate-go/internal/gates"
	"github.com/BoNzO/vibe-boilerplate-go/internal/logging"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"gopkg.in/yaml.v3"
)

type globalOpts struct {
	config string
	json   bool
}

func (c *command) globals(fs *flag.FlagSet, o *globalOpts) {
	fs.StringVar(&o.config, "config", "vibe.yaml", "config file")
	fs.BoolVar(&o.json, "json", false, "machine-readable output")
}

func absWorkspace() (string, error) {
	ws, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return filepath.Abs(ws)
}

func loadConfig(configPath string) (ws string, cfg contracts.Config, absCfg string, err error) {
	ws, err = absWorkspace()
	if err != nil {
		return "", cfg, "", err
	}
	if configPath == "" {
		configPath = "vibe.yaml"
	}
	if !filepath.IsAbs(configPath) {
		configPath = filepath.Join(ws, configPath)
	}
	cfg, err = contracts.LoadConfig(configPath)
	if err != nil {
		return "", cfg, "", err
	}
	return ws, cfg, configPath, nil
}

// cmdInit creates vibe.yaml and the .vibe layout. It never overwrites:
// re-running init on an initialized workspace is an error, never a
// silent reset, so checked-in configuration cannot vanish.
func (c *command) cmdInit(args []string) int {
	var o globalOpts
	var onlyAgents, forceAgents bool
	if _, ok := c.parseFlags("init", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.BoolVar(&onlyAgents, "agents", false, "write only .opencode/agents files (repair mode)")
		fs.BoolVar(&forceAgents, "force", false, "with --agents: overwrite existing agent files")
	}); !ok {
		return ExitError
	}
	ws, err := absWorkspace()
	if err != nil {
		return c.fail("workspace: %v", err)
	}
	if onlyAgents {
		created, err := writeMissingAgents(ws, resolveAgentFiles(ws, o.config), forceAgents)
		if err != nil {
			return c.fail("%v", err)
		}
		if len(created) == 0 {
			fmt.Fprintln(c.out, "agents: already present, nothing to do")
		} else {
			fmt.Fprintf(c.out, "agents: created %d file(s) under .opencode/agents\n", len(created))
		}
		return ExitOK
	}
	target := o.config
	if !filepath.IsAbs(target) {
		target = filepath.Join(ws, target)
	}
	if _, err := os.Stat(target); err == nil {
		return c.fail("config %s exists: init never overwrites", target)
	}
	vibeDir := filepath.Join(ws, ".vibe")
	if _, err := os.Stat(vibeDir); err == nil {
		return c.fail(".vibe exists: workspace already initialized")
	}
	if err := os.WriteFile(target, ExampleConfig(), 0o600); err != nil {
		return c.fail("write config: %v", err)
	}
	for _, dir := range []string{vibeDir, filepath.Join(vibeDir, "runs")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return c.fail("create dir: %v", err)
		}
	}
	// Run artifacts must never leak into the worktree diff the gates
	// validate: ignore everything under .vibe with a file init owns.
	// Agent schemas live in a temp dir outside the worktree
	// (MaterializeSchemas), so nothing under .vibe changes mid-run.
	if err := os.WriteFile(filepath.Join(vibeDir, ".gitignore"), []byte("*\n"), 0o600); err != nil {
		return c.fail("write ignore: %v", err)
	}
	// Non-interactive engine runs resolve `opencode run --agent <name>`
	// from .opencode/agents (see agents.go): without these definitions
	// the CLI falls back to a default agent whose tool calls are
	// denied, ending every run with terminal="tool-calls".
	if created, err := writeMissingAgents(ws, AgentDefinitions(), false); err != nil {
		return c.fail("%v", err)
	} else if len(created) > 0 {
		fmt.Fprintf(c.out, "agents: created %d file(s) under .opencode/agents\n", len(created))
	}
	fmt.Fprintf(c.out, "initialized: %s\n", target)
	return ExitOK
}

// doctorCheck is one environment check with a stable name.
type doctorCheck struct {
	Name string `json:"name"`
	OK   bool   `json:"ok"`
	Info string `json:"info,omitempty"`
}

// cmdDoctor validates the config, probes OpenCode, and checks the repo
// and the state database. Every check reports explicitly; nothing is
// silently skipped.
func (c *command) cmdDoctor(args []string) int {
	var o globalOpts
	if _, ok := c.parseFlags("doctor", "", args, func(fs *flag.FlagSet) { c.globals(fs, &o) }); !ok {
		return ExitError
	}
	ctx := context.Background()
	checks := []doctorCheck{}
	fail := false
	ws, cfg, cfgPath, cfgErr := loadConfig(o.config)
	if cfgErr != nil {
		checks = append(checks, doctorCheck{Name: "config", Info: cfgErr.Error()})
	} else {
		checks = append(checks, doctorCheck{Name: "config", OK: true, Info: cfgPath})
	}
	if cfgErr == nil {
		if version, err := probeVersion(ctx, cfg.OpenCode.Executable); err != nil {
			checks = append(checks, doctorCheck{Name: "opencode", Info: err.Error()})
		} else if err := opencode.CheckSupported(version); err != nil {
			checks = append(checks, doctorCheck{Name: "opencode", Info: err.Error()})
		} else {
			checks = append(checks, doctorCheck{Name: "opencode", OK: true, Info: "version " + version})
		}
	}
	if _, err := gates.CollectChanges(ws); err != nil {
		checks = append(checks, doctorCheck{Name: "repo", Info: "not a git workspace: " + logging.Redact(err.Error())})
	} else {
		checks = append(checks, doctorCheck{Name: "repo", OK: true, Info: "git worktree readable"})
	}
	if cfgErr == nil {
		// Non-interactive runs resolve --agent from .opencode/agents;
		// without these definitions the CLI falls back to a default
		// agent whose tool calls are denied (terminal="tool-calls").
		// Subagent-only definitions fall back the same way, so the
		// mode must be primary.
		required := []string{cfg.Agents.Architect.Name, cfg.Agents.Developer.Name}
		if cfg.Agents.Reviewer.Enabled == nil || *cfg.Agents.Reviewer.Enabled {
			required = append(required, cfg.Agents.Reviewer.Name)
		}
		if cfg.Agents.Converter.Name != "" {
			required = append(required, cfg.Agents.Converter.Name)
		}
		var missing []string
		var wrongMode []string
		for _, name := range required {
			if name == "" {
				continue
			}
			raw, err := os.ReadFile(filepath.Join(ws, ".opencode", "agents", name+".md"))
			if err != nil {
				missing = append(missing, name+".md")
				continue
			}
			if mode, ok := agentMode(raw); ok && mode != "primary" {
				wrongMode = append(wrongMode, name+".md (mode: "+mode+")")
			}
		}
		if len(missing) > 0 {
			checks = append(checks, doctorCheck{Name: "agents", Info: "missing .opencode/agents/" + strings.Join(missing, ", .opencode/agents/") + ": run `vibe init --agents`"})
		} else if len(wrongMode) > 0 {
			checks = append(checks, doctorCheck{Name: "agents", Info: "not primary, opencode run --agent falls back and its tools are denied: " + strings.Join(wrongMode, ", ") + " (refresh with `vibe init --agents --force` or fix the mode by hand)"})
		} else {
			checks = append(checks, doctorCheck{Name: "agents", OK: true, Info: "agent definitions present"})
		}
	}
	if cfgErr == nil {
		dbPath, derr := resolveDBPath(ws, cfg.Storage.Path, c.err)
		if derr != nil {
			checks = append(checks, doctorCheck{Name: "state", Info: derr.Error()})
		} else if db, err := storage.Open(dbPath, clock.System{}); err != nil {
			checks = append(checks, doctorCheck{Name: "state", Info: err.Error()})
		} else {
			merr := db.Migrate(ctx)
			_ = db.Close()
			if merr != nil {
				checks = append(checks, doctorCheck{Name: "state", Info: merr.Error()})
			} else {
				checks = append(checks, doctorCheck{Name: "state", OK: true, Info: dbPath})
			}
		}
	}
	for _, ch := range checks {
		if !ch.OK {
			fail = true
		}
	}
	if o.json {
		if code := c.emitJSON(checks); code != ExitOK {
			return code
		}
	} else {
		for _, ch := range checks {
			mark := "ok"
			if !ch.OK {
				mark = "FAIL"
			}
			if ch.Info != "" {
				fmt.Fprintf(c.out, "%s %s: %s\n", mark, ch.Name, ch.Info)
			} else {
				fmt.Fprintf(c.out, "%s %s\n", mark, ch.Name)
			}
		}
	}
	if fail {
		return ExitError
	}
	return ExitOK
}

// resolveAgentFiles maps engine roles to their on-disk .md filenames
// from vibe.yaml, falling back to canonical names when the config is
// missing, unreadable, or a role is unnamed. It parses names only, so
// repair works even on a config that would not validate.
func resolveAgentFiles(ws, configPath string) map[string][]byte {
	canonical := map[string]string{
		"architect": "architect.md", "developer": "developer.md", "code-reviewer": "code-reviewer.md",
		"prd-converter": "prd-converter.md",
	}
	if configPath == "" {
		configPath = "vibe.yaml"
	}
	if !filepath.IsAbs(configPath) {
		configPath = filepath.Join(ws, configPath)
	}
	names := map[string]string{}
	converterConfigured := false
	if raw, err := os.ReadFile(configPath); err == nil {
		var v struct {
			Agents struct {
				Architect struct {
					Name string `yaml:"name"`
				} `yaml:"architect"`
				Developer struct {
					Name string `yaml:"name"`
				} `yaml:"developer"`
				Reviewer struct {
					Name string `yaml:"name"`
				} `yaml:"reviewer"`
				Converter struct {
					Name  string `yaml:"name"`
					Model string `yaml:"model"`
				} `yaml:"converter"`
			} `yaml:"agents"`
		}
		if err := yaml.Unmarshal(raw, &v); err == nil {
			names = map[string]string{
				"architect":     v.Agents.Architect.Name,
				"developer":     v.Agents.Developer.Name,
				"code-reviewer": v.Agents.Reviewer.Name,
			}
			// The converter is optional: write its definition only when
			// the config actually asks for one.
			if v.Agents.Converter.Name != "" || v.Agents.Converter.Model != "" {
				converterConfigured = true
				names["prd-converter"] = v.Agents.Converter.Name
			}
		}
	}
	content := RoleContent()
	if !converterConfigured {
		delete(content, "prd-converter")
	}
	files := map[string][]byte{}
	for role, body := range content {
		name := names[role]
		if name == "" {
			name = canonical[role]
		} else {
			name += ".md"
		}
		files[name] = body
	}
	return files
}

// agentMode returns the mode declared in an agent definition's YAML
// frontmatter, or false when the file carries none (accepted: the CLI
// default then applies, and only an explicit non-primary mode is known
// to break `opencode run --agent`).
func agentMode(raw []byte) (string, bool) {
	lines := strings.Split(string(raw), "\n")
	if len(lines) < 3 || strings.TrimSpace(lines[0]) != "---" {
		return "", false
	}
	end := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			end = i
			break
		}
	}
	if end < 0 {
		return "", false
	}
	var front struct {
		Mode string `yaml:"mode"`
	}
	if err := yaml.Unmarshal([]byte(strings.Join(lines[1:end], "\n")), &front); err != nil {
		return "", false
	}
	if front.Mode == "" {
		return "", false
	}
	return front.Mode, true
}

// cmdPlan snapshots the PRD and generates the plan via X. When the plan
// needs a human decision the approval id is printed and the exit code
// signals it (2), so scripts can branch without parsing text.
func (c *command) cmdPlan(args []string) int {
	var o globalOpts
	var prdPath, runID, corr string
	fs, ok := c.parseFlags("plan", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.StringVar(&prdPath, "prd", "", "PRD markdown file (required)")
		fs.StringVar(&runID, "run", "", "run id (required)")
		fs.StringVar(&corr, "corr", "", "correlation id (default generated)")
	})
	if !ok {
		return ExitError
	}
	_ = fs
	if prdPath == "" || runID == "" {
		return c.fail("plan requires --prd and --run")
	}
	ctx := context.Background()
	ws, cfg, _, err := loadConfig(o.config)
	if err != nil {
		return c.fail("%v", err)
	}
	raw, err := os.ReadFile(prdPath)
	if err != nil {
		return c.fail("read PRD: %v", err)
	}
	version, err := probeVersion(ctx, cfg.OpenCode.Executable)
	if err != nil {
		return c.fail("%v", err)
	}
	db, st, err := c.setup(o.config)
	if err != nil {
		return c.fail("%v", err)
	}
	defer func() { _ = db.Close() }()
	if corr == "" {
		corr = newCorrID()
	}
	runDir, err := fsx.RunDir(ws, runID)
	if err != nil {
		return c.fail("%v", err)
	}
	res, err := orchestrator.PlanRun(ctx, db, opencode.FuncRunner(opencode.Run), orchestrator.PlanRequest{
		RunID: runID, PRDMarkdown: string(raw), RunDir: runDir,
		WorkspaceRoot: ws, Agent: cfg.Agents.Architect.Name,
		Model: cfg.Agents.Architect.Model, Executable: cfg.OpenCode.Executable,
		CLIVersion: version, SchemaRef: st.schemas["plan"],
		Timeout:        time.Duration(cfg.OpenCode.Timeout),
		MaxOutputBytes: cfg.OpenCode.MaxOutputBytes, MaxAttempts: cfg.Execution.MaxAttemptsPerTask, Env: st.env,
		RequireApproval: cfg.Execution.RequirePlanApproval, CorrelationID: corr,
	})
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	if o.json {
		if code := c.emitJSON(map[string]any{
			"run": runID, "plan_version": res.Version,
			"plan_version_id": res.PlanVersionID, "approval": res.ApprovalID,
			"tasks": res.Order,
		}); code != ExitOK {
			return code
		}
	} else {
		fmt.Fprintf(c.out, "plan v%d ready: %d tasks\n", res.Version, len(res.Order))
	}
	if res.ApprovalID != "" {
		if !o.json {
			fmt.Fprintf(c.out, "approval pending: %s\n", res.ApprovalID)
		}
		return ExitNeedsHuman
	}
	return ExitOK
}

// cmdRunLoop drives the serial engine loop to a resting state.
func (c *command) cmdRunLoop(args []string) int {
	var o globalOpts
	var runID, corr string
	var maxIter int
	fs, ok := c.parseFlags("run", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.StringVar(&runID, "run", "", "run id (required)")
		fs.StringVar(&corr, "corr", "", "correlation id (default generated)")
		fs.IntVar(&maxIter, "max-iterations", orchestrator.DefaultLoopIterations, "loop backstop")
	})
	if !ok {
		return ExitError
	}
	_ = fs
	if runID == "" {
		return c.fail("run requires --run")
	}
	// Ctrl-C stops the loop between tasks: every attempt commits
	// atomically, so interruption never leaves half-written state.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ws, cfg, _, err := loadConfig(o.config)
	if err != nil {
		return c.fail("%v", err)
	}
	version, err := probeVersion(ctx, cfg.OpenCode.Executable)
	if err != nil {
		return c.fail("%v", err)
	}
	db, st, err := c.setup(o.config)
	if err != nil {
		return c.fail("%v", err)
	}
	defer func() { _ = db.Close() }()
	if corr == "" {
		corr = newCorrID()
	}
	runDir, err := fsx.RunDir(ws, runID)
	if err != nil {
		return c.fail("%v", err)
	}
	revAgent, revModel := "", ""
	if cfg.Agents.Reviewer.Enabled != nil && *cfg.Agents.Reviewer.Enabled {
		revAgent, revModel = cfg.Agents.Reviewer.Name, cfg.Agents.Reviewer.Model
	}
	res, err := orchestrator.Loop(ctx, db, opencode.FuncRunner(opencode.Run), orchestrator.LoopConfig{
		RunID: runID, RunDir: runDir, WorkspaceRoot: ws, WorkDir: ws,
		Executable: cfg.OpenCode.Executable, CLIVersion: version,
		ArchitectAgent: cfg.Agents.Architect.Name, ArchitectModel: cfg.Agents.Architect.Model,
		DeveloperAgent: cfg.Agents.Developer.Name, DeveloperModel: cfg.Agents.Developer.Model,
		ReviewerAgent: revAgent, ReviewerModel: revModel,
		ReviewerEnabled: revAgent != "",
		Env:             st.env, GateCommand: cfg.Execution.QualityGateCommand,
		SchemaPlan: st.schemas["plan"], SchemaDeveloper: st.schemas["developer"], SchemaReview: st.schemas["review"],
		TimeoutAttempt: time.Duration(cfg.OpenCode.Timeout),
		TimeoutGate:    orchestrator.DefaultGateTimeout,
		TimeoutReview:  time.Duration(cfg.OpenCode.Timeout),
		TimeoutPlan:    orchestrator.DefaultPlannerTimeout,
		MaxOutputBytes: cfg.OpenCode.MaxOutputBytes,
		MaxAttempts:    cfg.Execution.MaxAttemptsPerTask,
		MaxReplans:     cfg.Execution.MaxReplans,
		MaxWallSeconds: int64(time.Duration(cfg.Execution.MaxWallTime) / time.Second),
		MaxIterations:  maxIter, CorrelationID: corr,
	})
	if err != nil {
		return c.fail("%v", logging.Redact(err.Error()))
	}
	if o.json {
		if code := c.emitJSON(map[string]any{
			"run": res.RunStatus, "completed": res.Completed,
			"approval_pending": res.ApprovalPending, "iterations": res.Iterations,
			"reason": res.Reason,
		}); code != ExitOK {
			return code
		}
	} else {
		fmt.Fprintf(c.out, "run %s after %d iterations: %s\n", res.RunStatus, res.Iterations, res.Reason)
	}
	switch {
	case res.Completed:
		return ExitOK
	case res.ApprovalPending || res.RunStatus == "paused" || res.RunStatus == "awaiting_human":
		return ExitNeedsHuman
	default:
		return ExitError
	}
}
