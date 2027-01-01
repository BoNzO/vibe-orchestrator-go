package cli

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/logging"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
)

// prdCheckResult is the machine-readable verdict of `vibe prd check`.
// Requirements lists the sorted canonical IDs; Stray the offending
// first cells. Empty lists render as [] (not null) for a stable shape.
type prdCheckResult struct {
	PRD          string   `json:"prd"`
	Requirements []string `json:"requirements"`
	Stray        []string `json:"stray"`
	Readiness    []string `json:"readiness"`
	Blocking     []string `json:"blocking"`
	OK           bool     `json:"ok"`
}

const prdUsage = "usage: vibe prd check --prd FILE [--strict] [--suggest] [--json]\n" +
	"       vibe prd intent --prd FILE --intent FILE\n" +
	"       vibe prd intake --ticket FILE --out-dir DIR\n" +
	"       vibe prd convert --prd FILE [--out FILE] [--json]\n"

// cmdPRD dispatches PRD checks and drafting tools.
func (c *command) cmdPRD(args []string) int {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Fprint(c.out, prdUsage)
		return ExitOK
	}
	switch args[0] {
	case "check":
		return c.cmdPRDCheck(args[1:])
	case "intent":
		return c.cmdPRDIntent(args[1:])
	case "intake":
		return c.cmdPRDIntake(args[1:])
	case "convert":
		return c.cmdPRDConvert(args[1:])
	}
	fmt.Fprintf(c.err, "vibe: unknown prd command %q\n\n", args[0])
	fmt.Fprint(c.out, prdUsage)
	return ExitError
}

// cmdPRDCheck validates the PRD requirement IDs with the same rule the
// planner enforces (I14): no workspace writes, no model call, unless an
// explicit --suggest asks the architect for one round of insertion
// advice. A failed check (exit 1) never implies the workspace changed:
// the suggestion is printed advice, not a fix.
func (c *command) cmdPRDCheck(args []string) int {
	var o globalOpts
	var prdPath string
	var suggest, strict bool
	if _, ok := c.parseFlags("prd check", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.StringVar(&prdPath, "prd", "", "PRD markdown file (required)")
		fs.BoolVar(&suggest, "suggest", false, "ask the architect model how to add missing IDs")
		fs.BoolVar(&strict, "strict", false, "require acceptance criteria on every requirement row")
	}); !ok {
		return ExitError
	}
	if prdPath == "" {
		return c.fail("prd check requires --prd")
	}
	if o.json && suggest {
		return c.fail("prd check: --json and --suggest cannot be combined")
	}
	info, err := os.Stat(prdPath)
	if err != nil {
		return c.fail("read PRD: %v", err)
	}
	if !info.Mode().IsRegular() {
		return c.fail("read PRD: %s is not a regular file", prdPath)
	}
	raw, err := os.ReadFile(prdPath)
	if err != nil {
		return c.fail("read PRD: %v", err)
	}
	if len(raw) == 0 {
		return c.fail("read PRD: %s is empty", prdPath)
	}
	readiness := contracts.CheckReadiness(string(raw), strict)
	res := prdCheckResult{
		PRD:          prdPath,
		Requirements: contracts.ExtractRequirementIDs(string(raw)),
		Stray:        contracts.FindStrayRequirementIDs(string(raw)),
		Readiness:    append([]string{}, readiness.Reasons...),
		Blocking:     append([]string{}, readiness.Blocking...),
		OK:           readiness.OK(),
	}
	if res.Requirements == nil {
		res.Requirements = []string{}
	}
	if res.Stray == nil {
		res.Stray = []string{}
	}
	var verdict string
	if _, err := contracts.CheckRequirementIDs(string(raw)); err != nil {
		verdict = err.Error()
	} else if !res.OK {
		verdict = "missing acceptance criteria on at least one requirement row (strict readiness)"
	}
	if o.json {
		if code := c.emitJSON(res); code != ExitOK {
			return code
		}
		if !res.OK {
			return ExitError
		}
		return ExitOK
	}
	if res.OK {
		fmt.Fprintf(c.out, "ok prd: %d requirement ID(s): %s\n", len(res.Requirements), joinIDs(res.Requirements))
		return ExitOK
	}
	fmt.Fprintf(c.err, "vibe: prd: %s: %s\n", prdPath, verdict)
	if len(res.Requirements) == 0 {
		fmt.Fprint(c.err, "vibe: prd: add a requirements table (| ID | priority | requirement | acceptance |) with FR-##/NFR-## IDs, or rerun with --suggest for architect advice\n")
	}
	if verdict != "" && len(res.Requirements) > 0 {
		fmt.Fprint(c.err, "vibe: prd: add an acceptance column value for every requirement row, or rerun without --strict\n")
	}
	if suggest {
		return c.suggestPRDIDs(o.config, string(raw))
	}
	return ExitError
}

func joinIDs(ids []string) string {
	out := ""
	for i, id := range ids {
		if i > 0 {
			out += ", "
		}
		out += id
	}
	return out
}

// suggestPRDIDs spends exactly one architect call on a PRD that failed
// validation. The model runs with a temp working directory outside the
// workspace and the PRD inline, so even a misconfigured agent cannot
// touch project files; the workspace keeps whatever it had.
func (c *command) suggestPRDIDs(configPath, markdown string) int {
	if !c.legacyTest {
		return c.fail("isolation unavailable: PRD suggestions require admitted container execution")
	}
	_, cfg, _, err := loadConfig(configPath)
	if err != nil {
		return c.fail("suggest needs a workspace config: %v (run vibe init first)", err)
	}
	ctx := context.Background()
	version, err := probeVersion(ctx, cfg.OpenCode.Executable)
	if err != nil {
		return c.fail("suggest needs OpenCode: %v (run opencode auth login and retry)", logging.Redact(err.Error()))
	}
	if err := opencode.CheckSupported(version); err != nil {
		return c.fail("suggest needs OpenCode: %v", err)
	}
	model := cfg.Agents.Architect.Model
	fmt.Fprintf(c.out, "prd: asking the architect model %s for insertion advice (one call; Ctrl-C to skip)\n", model)
	tmp, err := os.MkdirTemp("", "vibe-prd-suggest-")
	if err != nil {
		return c.fail("suggest: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	promptPath, _, err := opencode.WritePromptFile(tmp, "prd-suggest.md", []byte(orchestrator.BuildPRDSuggestPrompt(markdown)))
	if err != nil {
		return c.fail("suggest: %v", err)
	}
	outcome, err := opencode.Run(ctx, opencode.RunConfig{
		Executable:     cfg.OpenCode.Executable,
		Agent:          cfg.Agents.Architect.Name,
		Model:          model,
		WorkDir:        tmp,
		Message:        "Read and follow the instructions in " + promptPath + ". Answer with markdown only.",
		Timeout:        time.Duration(cfg.OpenCode.Timeout),
		MaxOutputBytes: cfg.OpenCode.MaxOutputBytes,
		Env:            opencode.BuildEnv(cfg.OpenCode.EnvAllowlist),
		CLIVersion:     version,
	})
	if err != nil {
		return c.fail("suggest failed: %v", logging.Redact(err.Error()))
	}
	if outcome.TimedOut || outcome.ExitCode != 0 {
		return c.fail("suggest failed: opencode exited %d: %s", outcome.ExitCode, logging.Redact(outcome.StderrTail))
	}
	fmt.Fprintf(c.out, "--- suggested requirements (%s) ---\n%s\n", model, outcome.Result.Text())
	return ExitError
}
