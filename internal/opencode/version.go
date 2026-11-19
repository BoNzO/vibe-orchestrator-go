package opencode

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"regexp"
)

var versionPattern = regexp.MustCompile(`^(\d+\.\d+\.\d+)`)

// ProbeVersion runs `<executable> --version` and returns the dotted
// version. The orchestrator records it on every attempt for drift
// detection; no model is contacted.
func ProbeVersion(ctx context.Context, executable string) (string, error) {
	if executable == "" {
		return "", fmt.Errorf("opencode: empty executable")
	}
	out, err := exec.CommandContext(ctx, executable, "--version").Output()
	if err != nil {
		return "", fmt.Errorf("opencode: version probe: %w", err)
	}
	m := versionPattern.FindSubmatch(bytes.TrimSpace(out))
	if m == nil {
		return "", fmt.Errorf("opencode: unparsable version %q", string(out))
	}
	return string(m[1]), nil
}
