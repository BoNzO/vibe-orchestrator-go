package podmanruntime

import (
	"errors"
	"os"
	"path/filepath"
)

// VerifyOpenCodeStage rejects project configuration sources that OpenCode may
// execute or merge before an agent starts. It inspects only the exported
// workspace root and leaves every rejected file intact for recovery.
func VerifyOpenCodeStage(stage string) error {
	info, err := os.Stat(stage)
	if err != nil || !info.IsDir() {
		return errors.New("opencode stage: missing workspace")
	}
	return filepath.WalkDir(stage, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return errors.New("opencode stage: configuration inspection failed")
		}
		switch entry.Name() {
		case "opencode.json", "opencode.jsonc", ".opencode":
			return errors.New("opencode stage: project configuration is not authorized")
		}
		return nil
	})
}
