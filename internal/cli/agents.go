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

//go:embed agents/prd-converter.md
var agentConverter []byte

// AgentDefinitions maps canonical agent file names to their embedded
// content. Used for fresh scaffolds, where nothing exists yet.
func AgentDefinitions() map[string][]byte {
	return map[string][]byte{
		"architect.md":     agentArchitect,
		"developer.md":     agentDeveloper,
		"code-reviewer.md": agentReviewer,
		"prd-converter.md": agentConverter,
	}
}

// RoleContent maps engine roles to their embedded definitions, so
// init --agents can write them under configured names.
func RoleContent() map[string][]byte {
	return map[string][]byte{
		"architect":     agentArchitect,
		"developer":     agentDeveloper,
		"code-reviewer": agentReviewer,
		"prd-converter": agentConverter,
	}
}

// writeMissingAgents creates .opencode/agents/<file> for every entry,
// skipping existing files unless force is set. force overwrites even
// customized files: it exists only to refresh outdated scaffolds, so it
// stays explicit and is never the default.
func writeMissingAgents(ws string, files map[string][]byte, force bool) (created []string, err error) {
	dir := filepath.Join(ws, ".opencode", "agents")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create agents dir: %w", err)
	}
	for name, content := range files {
		path := filepath.Join(dir, name)
		if _, err := os.Stat(path); err == nil && !force {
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
