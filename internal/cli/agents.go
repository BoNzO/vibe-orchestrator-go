package cli

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Embedded agent definitions for non-interactive engine runs.
//
// `opencode run --agent <name>` resolves a primary agent from
// .opencode/agents/<name>.md in the project. Without one the CLI falls
// back to a default agent whose tool calls are denied off-screen, and
// the run ends with terminal="tool-calls" (the first read already
// fails: "The user rejected permission to use this specific tool
// call"). These definitions grant read-only tools explicitly
// (architect/reviewer) plus edit for the developer, so the engine never
// depends on interactive approvals. They live in the workspace, not in
// /tmp, because permission grants must travel with the project.

//go:embed agents/architect.md
var agentArchitect []byte

//go:embed agents/developer.md
var agentDeveloper []byte

//go:embed agents/code-reviewer.md
var agentReviewer []byte

// AgentDefinitions maps agent file names to their embedded content. The
// keys are file names (not agent short names) to keep the on-disk
// layout explicit; vibe.yaml maps roles to names separately.
func AgentDefinitions() map[string][]byte {
	return map[string][]byte{
		"architect.md":     agentArchitect,
		"developer.md":     agentDeveloper,
		"code-reviewer.md": agentReviewer,
	}
}

// writeMissingAgents creates .opencode/agents/<name>.md for every
// embedded definition that does not already exist, and returns the
// created file names in sorted order. Existing files are never
// touched: a customized agent setup always wins over the scaffold.
func writeMissingAgents(ws string) (created []string, err error) {
	dir := filepath.Join(ws, ".opencode", "agents")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create agents dir: %w", err)
	}
	for name, content := range AgentDefinitions() {
		path := filepath.Join(dir, name)
		if _, serr := os.Stat(path); serr == nil {
			continue
		}
		if err := os.WriteFile(path, content, 0o644); err != nil {
			return created, fmt.Errorf("write agent %s: %w", name, err)
		}
		created = append(created, name)
	}
	sort.Strings(created)
	return created, nil
}
