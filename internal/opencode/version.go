package opencode

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

var versionPattern = regexp.MustCompile(`^(\d+\.\d+\.\d+)`)

// MinSupportedVersion is the oldest OpenCode CLI the orchestrator is
// tested against. Newer CLIs are accepted (the version is recorded on
// every attempt for drift detection); older ones fail closed in
// `vibe doctor` instead of breaking mid-run on an unknown protocol.
const MinSupportedVersion = "1.18.0"

// CheckSupported rejects CLI versions older than MinSupportedVersion.
// Unknown formats are rejected too: an unparsable version cannot be
// compared, so it must not run unattended.
func CheckSupported(version string) error {
	parse := func(v string) ([3]int, bool) {
		var out [3]int
		parts := strings.SplitN(v, ".", 4)
		if len(parts) < 3 {
			return out, false
		}
		for i := 0; i < 3; i++ {
			n, err := strconv.Atoi(parts[i])
			if err != nil || n < 0 {
				return out, false
			}
			out[i] = n
		}
		return out, true
	}
	have, ok := parse(strings.TrimSpace(version))
	if !ok {
		return fmt.Errorf("opencode: unsupported version %q (need >= %s)", version, MinSupportedVersion)
	}
	want, _ := parse(MinSupportedVersion)
	if have != want && (have[0] < want[0] ||
		(have[0] == want[0] && (have[1] < want[1] ||
			(have[1] == want[1] && have[2] < want[2])))) {
		return fmt.Errorf("opencode: version %s is older than supported %s", version, MinSupportedVersion)
	}
	return nil
}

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
