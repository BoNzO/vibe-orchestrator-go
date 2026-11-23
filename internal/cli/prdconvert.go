package cli

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/fsx"
	"github.com/BoNzO/vibe-boilerplate-go/internal/logging"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
)

// prdConvertResult is the machine-readable verdict of `vibe prd convert`.
type prdConvertResult struct {
	Input        string   `json:"input"`
	Output       string   `json:"output"`
	Model        string   `json:"model"`
	Fallback     bool     `json:"fallback"`
	Requirements []string `json:"requirements"`
	OK           bool     `json:"ok"`
	Error        string   `json:"error,omitempty"`
}

// defaultConvertOut derives the output path from the input: <name>.md
// becomes <name>.vibe.md, anything else gets the suffix appended.
func defaultConvertOut(in string) string {
	if strings.HasSuffix(in, ".md") {
		return strings.TrimSuffix(in, ".md") + ".vibe.md"
	}
	return in + ".vibe.md"
}

// cmdPRDConvert rewrites an unoptimized PRD into the platform format and
// writes it only when it passes the same ID rule the planner enforces.
// The model runs in a temp dir with the PRD inline: it can never touch
// the workspace, and the input file is never overwritten.
func (c *command) cmdPRDConvert(args []string) int {
	var o globalOpts
	var prdPath, outPath string
	var verbose bool
	if _, ok := c.parseFlags("prd convert", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.StringVar(&prdPath, "prd", "", "PRD markdown file to convert (required)")
		fs.StringVar(&outPath, "out", "", "output file (default <prd>.vibe.md)")
		fs.BoolVar(&verbose, "verbose", false, "stream converter tool calls to stderr")
	}); !ok {
		return ExitError
	}
	if prdPath == "" {
		return c.fail("prd convert requires --prd")
	}
	if outPath == "" {
		outPath = defaultConvertOut(prdPath)
	}
	if samePath(prdPath, outPath) {
		return c.fail("prd convert: --out must differ from --prd (the input is never overwritten)")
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
	_, cfg, _, err := loadConfig(o.config)
	if err != nil {
		return c.fail("convert needs a workspace config: %v (run vibe init first)", err)
	}
	ctx := context.Background()
	version, err := probeVersion(ctx, cfg.OpenCode.Executable)
	if err != nil {
		return c.fail("convert needs OpenCode: %v (run opencode auth login and retry)", logging.Redact(err.Error()))
	}
	if err := opencode.CheckSupported(version); err != nil {
		return c.fail("convert needs OpenCode: %v", err)
	}
	// The converter agent is always scaffolded; when no converter model is
	// configured we keep its instructions and borrow the architect model.
	agent, model := cfg.Agents.Converter.Name, cfg.Agents.Converter.Model
	fallback := false
	if agent == "" {
		agent = "prd-converter"
	}
	if model == "" {
		model = cfg.Agents.Architect.Model
		fallback = true
	}
	if _, err := os.Stat(filepath.Join(".opencode", "agents", agent+".md")); err != nil {
		return c.fail("convert: missing agent definition .opencode/agents/%s.md: run `vibe init --agents`", agent)
	}
	res, convErr := orchestrator.ConvertPRD(ctx, opencode.FuncRunner(opencode.Run), orchestrator.ConvertPRDRequest{
		Markdown:       string(raw),
		Executable:     cfg.OpenCode.Executable,
		Agent:          agent,
		Model:          model,
		CLIVersion:     version,
		Timeout:        time.Duration(cfg.OpenCode.Timeout),
		MaxOutputBytes: cfg.OpenCode.MaxOutputBytes,
		Env:            opencode.BuildEnv(cfg.OpenCode.EnvAllowlist),
		OnActivity:     convertActivityLogger(c, verbose),
	})
	result := prdConvertResult{Input: prdPath, Output: outPath, Model: model, Fallback: fallback}
	if convErr != nil {
		// Persist the rejected text for inspection, never as the PRD.
		if res.Markdown != "" {
			rejected := outPath + ".rejected.md"
			if werr := fsx.WriteFileAtomic(rejected, []byte(res.Markdown), 0o600); werr == nil {
				fmt.Fprintf(c.err, "vibe: prd convert: raw output saved to %s\n", rejected)
			}
		}
		result.Error = logging.Redact(convErr.Error())
		if o.json {
			if code := c.emitJSON(result); code != ExitOK {
				return code
			}
			return ExitError
		}
		return c.fail("prd convert: %v", logging.Redact(convErr.Error()))
	}
	if err := fsx.WriteFileAtomic(outPath, []byte(res.Markdown), 0o644); err != nil {
		return c.fail("prd convert: write %s: %v", outPath, err)
	}
	result.OK = true
	result.Requirements = res.Requirements
	if o.json {
		return c.emitJSON(result)
	}
	fmt.Fprintf(c.out, "converted: %s (%d requirement(s), model %s%s)\n", outPath, len(res.Requirements), model, fallbackNote(fallback))
	return ExitOK
}

// convertActivityLogger streams the converter's tool calls and errors to
// stderr when --verbose is set, so a long conversion stays observable.
// Nil without the flag; stdout keeps only the verdict (or JSON).
func convertActivityLogger(c *command, verbose bool) func(opencode.Activity) {
	if !verbose {
		return nil
	}
	return func(a opencode.Activity) {
		switch a.Kind {
		case "tool":
			fmt.Fprintf(c.err, "converter: tool %s %s (%s)\n", a.Tool, a.Target, a.Status)
		case "error":
			fmt.Fprintf(c.err, "converter: error %s: %s\n", a.Name, a.Error)
		}
	}
}

func fallbackNote(fallback bool) string {
	if fallback {
		return ", fallback: architect"
	}
	return ""
}

// samePath reports whether two paths name the same file, resolving
// symlinks when possible so `--out` cannot alias the input through them.
func samePath(a, b string) bool {
	absA, errA := filepath.Abs(a)
	absB, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		return a == b
	}
	if absA == absB {
		return true
	}
	realA, errA := filepath.EvalSymlinks(absA)
	realB, errB := filepath.EvalSymlinks(absB)
	if errA == nil && errB == nil {
		return realA == realB
	}
	return false
}
