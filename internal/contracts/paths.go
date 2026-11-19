package contracts

import (
	"fmt"
	"path"
	"strings"
)

// reservedTopDirs can never be named by agent file lists: version control
// metadata and orchestrator runtime state are off limits.
var reservedTopDirs = []string{".git", ".vibe"}

// ValidateWorkspacePath rejects agent-declared file paths that escape the
// workspace or touch reserved directories. Paths must be relative,
// forward-slash, drive-letter free, and contain no ".." segments.
func ValidateWorkspacePath(p string) error {
	if p == "" {
		return fmt.Errorf("path must not be empty")
	}
	if path.IsAbs(p) {
		return fmt.Errorf("path %q must be relative to the workspace", p)
	}
	if len(p) >= 2 && p[1] == ':' && isDriveLetter(p[0]) {
		return fmt.Errorf("path %q must not use a Windows drive letter", p)
	}
	if strings.Contains(p, "\\") {
		return fmt.Errorf("path %q must use forward slashes", p)
	}
	clean := path.Clean(p)
	if clean == "." {
		return fmt.Errorf("path %q must name a file", p)
	}
	for _, seg := range strings.Split(clean, "/") {
		if seg == ".." {
			return fmt.Errorf("path %q escapes the workspace", p)
		}
	}
	top := strings.Split(clean, "/")[0]
	for _, reserved := range reservedTopDirs {
		if top == reserved {
			return fmt.Errorf("path %q touches reserved directory %q", p, reserved)
		}
	}
	if clean != p && p != "./"+clean {
		return fmt.Errorf("path %q is not canonical (use %q)", p, clean)
	}
	return nil
}

func isDriveLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}
