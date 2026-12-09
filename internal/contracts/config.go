package contracts

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Config is the validated product configuration. Secrets are never stored
// here: credentials belong to OpenCode and the process environment.
type Config struct {
	Version   int             `yaml:"version"`
	OpenCode  OpenCodeConfig  `yaml:"opencode"`
	Agents    AgentsConfig    `yaml:"agents"`
	Execution ExecutionConfig `yaml:"execution"`
	Web       WebConfig       `yaml:"web"`
	Storage   StorageConfig   `yaml:"storage"`
}

// Duration is a time.Duration parsed from strings like "45m".
type Duration time.Duration

// UnmarshalYAML implements yaml.Unmarshaler.
func (d *Duration) UnmarshalYAML(value *yaml.Node) error {
	var s string
	if err := value.Decode(&s); err != nil {
		return fmt.Errorf("duration must be a string like \"45m\": %v", err)
	}
	parsed, err := time.ParseDuration(s)
	if err != nil {
		return fmt.Errorf("invalid duration %q: %w", s, err)
	}
	*d = Duration(parsed)
	return nil
}

// OpenCodeConfig locates and bounds the OpenCode CLI.
type OpenCodeConfig struct {
	Executable     string   `yaml:"executable"`
	Timeout        Duration `yaml:"timeout"`
	MaxOutputBytes int64    `yaml:"max_output_bytes"`
	EnvAllowlist   []string `yaml:"env_allowlist"`
}

// AgentConfig selects the model and permissions for one role.
type AgentConfig struct {
	Name     string `yaml:"name"`
	Model    string `yaml:"model"`
	ReadOnly bool   `yaml:"read_only"`
}

// ReviewerConfig adds the enable switch to an agent.
type ReviewerConfig struct {
	AgentConfig `yaml:",inline"`
	Enabled     *bool `yaml:"enabled"`
}

// AgentsConfig configures X, Y, the optional reviewer R and the
// optional PRD converter.
type AgentsConfig struct {
	Architect AgentConfig    `yaml:"architect"`
	Developer AgentConfig    `yaml:"developer"`
	Reviewer  ReviewerConfig `yaml:"reviewer"`
	Converter AgentConfig    `yaml:"converter"`
}

// ExecutionConfig bounds autonomy: serial work, bounded retries,
// explicit approvals, no automatic destructive actions.
type ExecutionConfig struct {
	MaxParallelTasks    int      `yaml:"max_parallel_tasks"`
	MaxAttemptsPerTask  int      `yaml:"max_attempts_per_task"`
	MaxReplans          int      `yaml:"max_replans"`
	MaxWallTime         Duration `yaml:"max_wall_time"`
	RequirePlanApproval bool     `yaml:"require_plan_approval"`
	AutoCommit          bool     `yaml:"auto_commit"`
	AutoPush            bool     `yaml:"auto_push"`
	AutoDeploy          bool     `yaml:"auto_deploy"`
	RequireQualityGate  bool     `yaml:"require_quality_gate"`
	// RequireAcceptanceCriteria opts into the strict readiness rule:
	// every requirement row must declare acceptance criteria. Off by
	// default so existing PRDs keep working unchanged.
	RequireAcceptanceCriteria bool `yaml:"require_acceptance_criteria"`
	// PromptVariant selects the Y prompt policy: "" or "standard" is the
	// current prompt; "concise" keeps every guardrail and drops procedural
	// instructions only (frontier-model experiment).
	PromptVariant      string   `yaml:"prompt_variant"`
	QualityGateCommand []string `yaml:"quality_gate_command"`
}

// WebConfig binds the local dashboard.
type WebConfig struct {
	Bind                    string `yaml:"bind"`
	Port                    int    `yaml:"port"`
	RequireAuthForMutations bool   `yaml:"require_auth_for_mutations"`
}

// StorageConfig locates the SQLite state.
type StorageConfig struct {
	Path string `yaml:"path"`
}

// DefaultMaxWallTime applies when max_wall_time is unset.
const DefaultMaxWallTime = 4 * time.Hour

// LoadConfig reads, strictly parses, defaults and validates a config file.
func LoadConfig(path string) (Config, error) {
	var c Config
	data, err := os.ReadFile(path)
	if err != nil {
		return c, fmt.Errorf("contracts: read config: %w", err)
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&c); err != nil {
		return c, fmt.Errorf("contracts: parse config: %w", err)
	}
	// A second document is configuration noise or a merge accident:
	// reject it loudly instead of silently ignoring it.
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return c, fmt.Errorf("contracts: parse config: multiple YAML documents are not allowed")
	}
	c.applyDefaults()
	if err := c.Validate(); err != nil {
		return c, err
	}
	return c, nil
}

func (c *Config) applyDefaults() {
	if c.Agents.Reviewer.Enabled == nil {
		enabled := true
		c.Agents.Reviewer.Enabled = &enabled
	}
	if time.Duration(c.Execution.MaxWallTime) == 0 {
		c.Execution.MaxWallTime = Duration(DefaultMaxWallTime)
	}
	// No default for storage.path: empty means the state database lives
	// outside the worktree (see DefaultStatePath).
}

// Validate enforces every product invariant on configuration.
func (c Config) Validate() error {
	var errs ValidationErrors
	add := func(path, reason string) {
		errs = append(errs, FieldError{Path: path, Reason: reason})
	}
	if c.Version != 1 {
		add("version", "must be 1")
	}
	if c.OpenCode.Executable == "" {
		add("opencode.executable", "must not be empty")
	}
	if time.Duration(c.OpenCode.Timeout) <= 0 {
		add("opencode.timeout", "must be positive, e.g. \"45m\"")
	}
	if c.OpenCode.MaxOutputBytes <= 0 {
		add("opencode.max_output_bytes", "must be positive")
	}
	if len(c.OpenCode.EnvAllowlist) == 0 {
		add("opencode.env_allowlist", "must list the environment passed to agents (fail-closed: no implicit inheritance)")
	}
	for _, rule := range c.OpenCode.EnvAllowlist {
		if rule == "" {
			add("opencode.env_allowlist", "rules must not be empty")
		}
		if rule == "*" {
			add("opencode.env_allowlist", "\"*\" would leak every secret to the agent; list explicit names or PREFIX_*")
		}
	}
	if c.Agents.Architect.Name == "" {
		add("agents.architect.name", "must not be empty")
	}
	if c.Agents.Architect.Model == "" {
		add("agents.architect.model", "must not be empty")
	}
	if !c.Agents.Architect.ReadOnly {
		add("agents.architect.read_only", "architect X must be read-only")
	}
	if c.Agents.Developer.Name == "" {
		add("agents.developer.name", "must not be empty")
	}
	if c.Agents.Developer.Model == "" {
		add("agents.developer.model", "must not be empty")
	}
	if c.Agents.Developer.ReadOnly {
		add("agents.developer.read_only", "developer Y must be allowed to write")
	}
	if c.Agents.Reviewer.Enabled == nil || *c.Agents.Reviewer.Enabled {
		if c.Agents.Reviewer.Name != "" && c.Agents.Reviewer.Name == c.Agents.Architect.Name {
			add("agents.reviewer.name", "reviewer and architect must have distinct names")
		}
		if c.Agents.Reviewer.Name == "" {
			add("agents.reviewer.name", "must not be empty when reviewer is enabled")
		}
		if c.Agents.Reviewer.Model == "" {
			add("agents.reviewer.model", "must not be empty when reviewer is enabled")
		}
		if !c.Agents.Reviewer.ReadOnly {
			add("agents.reviewer.read_only", "reviewer R must be read-only")
		}
	}
	// The converter is optional: existing configs keep working. When it
	// is configured, it must be a complete, read-only, distinct agent.
	conv := c.Agents.Converter
	if conv.Name != "" || conv.Model != "" {
		if conv.Name == "" {
			add("agents.converter.name", "must not be empty when the converter is configured")
		}
		if conv.Model == "" {
			add("agents.converter.model", "must not be empty when the converter is configured")
		}
		if !conv.ReadOnly {
			add("agents.converter.read_only", "the PRD converter must be read-only")
		}
		for _, other := range []struct{ field, name string }{
			{"agents.architect.name", c.Agents.Architect.Name},
			{"agents.developer.name", c.Agents.Developer.Name},
			{"agents.reviewer.name", c.Agents.Reviewer.Name},
		} {
			if conv.Name != "" && conv.Name == other.name {
				add("agents.converter.name", "must differ from "+other.field)
			}
		}
	}
	if c.Execution.MaxParallelTasks != 1 {
		add("execution.max_parallel_tasks", "v1 executes serially: must be 1")
	}
	switch c.Execution.PromptVariant {
	case "", "standard", "concise":
	default:
		add("execution.prompt_variant", `must be "", "standard" or "concise"`)
	}
	if c.Execution.MaxAttemptsPerTask < 1 {
		add("execution.max_attempts_per_task", "must be >= 1")
	}
	if c.Execution.MaxReplans < 0 {
		add("execution.max_replans", "must be >= 0")
	}
	if time.Duration(c.Execution.MaxWallTime) <= 0 {
		add("execution.max_wall_time", "must be positive")
	}
	if c.Execution.AutoCommit || c.Execution.AutoPush || c.Execution.AutoDeploy {
		add("execution.auto_*", "automatic commit/push/deploy are forbidden in v1")
	}
	if !c.Execution.RequireQualityGate {
		add("execution.require_quality_gate", "quality gates are mandatory in v1 and cannot be disabled")
	}
	if len(c.Execution.QualityGateCommand) == 0 {
		add("execution.quality_gate_command", "required: the mandatory gate command")
	} else if !hasScriptsCheck(c.Execution.QualityGateCommand) {
		add("execution.quality_gate_command", "must be ./scripts/check without arguments, the mandatory gate")
	}
	if !c.Web.RequireAuthForMutations {
		add("web.require_auth_for_mutations", "authentication for mutating API calls is mandatory in v1")
	}
	switch c.Web.Bind {
	case "127.0.0.1", "::1", "localhost":
	default:
		add("web.bind", "must be a loopback address (127.0.0.1, ::1, localhost)")
	}
	if c.Web.Port < 1 || c.Web.Port > 65535 {
		add("web.port", "must be a valid TCP port")
	}
	// Empty storage.path selects the default location outside the
	// worktree; an explicit path must stay workspace-relative.
	if c.Storage.Path != "" {
		if err := validateStoragePath(c.Storage.Path); err != nil {
			add("storage.path", err.Error())
		}
	}
	return errs.Valid()
}

// hasScriptsCheck requires the mandatory gate as the command itself:
// an extra argument mentioning ./scripts/check must not satisfy it.
func hasScriptsCheck(cmd []string) bool {
	if len(cmd) != 1 {
		return false
	}
	return cmd[0] == "./scripts/check" || cmd[0] == "scripts/check"
}

// validateStoragePath keeps an explicit state database location safe:
// it must be relative and canonical so config cannot redirect state to
// system locations (absolute paths stay rejected; the outside-worktree
// default needs no configuration). Checks run on the slash-normalized
// form plus explicit Windows drive and UNC rejection, so a config
// validated on Unix stays safe when the workspace moves to Windows and
// vice versa.
func validateStoragePath(p string) error {
	if p == "" {
		return fmt.Errorf("must not be empty")
	}
	if filepath.IsAbs(p) {
		return fmt.Errorf("must be relative to the workspace, got %q", p)
	}
	if len(p) >= 2 && p[1] == ':' && isDriveLetter(p[0]) {
		return fmt.Errorf("must be relative to the workspace, got %q", p)
	}
	if strings.HasPrefix(p, `\\`) {
		return fmt.Errorf("must be relative to the workspace, got %q", p)
	}
	slash := filepath.ToSlash(p)
	clean := path.Clean(slash)
	// Split on both separators: a config validated on Unix stays safe
	// when the workspace moves to Windows, where backslash separates.
	for _, seg := range strings.FieldsFunc(clean, func(r rune) bool { return r == '/' || r == '\\' }) {
		if seg == ".." {
			return fmt.Errorf("must not escape the workspace, got %q", p)
		}
	}
	if clean != slash {
		return fmt.Errorf("must be canonical (use %q)", clean)
	}
	return nil
}
