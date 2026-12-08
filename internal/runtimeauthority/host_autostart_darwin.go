//go:build darwin

package runtimeauthority

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// hostAutoStartRoots are the host locations that can register an automatic
// start. They are variables so the hermetic tests can point at temp dirs.
var hostAutoStartRoots = func() []string {
	home, _ := os.UserHomeDir()
	return []string{
		filepath.Join(home, "Library", "LaunchAgents"),
		"/Library/LaunchAgents",
		"/Library/LaunchDaemons",
	}
}

// hostAutoStartLaunchctl lists the loaded launchd labels on the host.
var hostAutoStartLaunchctl = func(ctx context.Context) ([]byte, error) {
	return exec.CommandContext(ctx, "launchctl", "list").Output()
}

// podmanRestartSurface reports whether a launchd plist or label can start
// podman by itself. The heuristic is deliberately conservative: any mention of
// podman is a surface, so the attestation can fail but never falsely pass.
func podmanRestartSurface(content string) bool {
	return strings.Contains(strings.ToLower(content), "podman")
}

// realHostAutoStartProbe positively attests that no host mechanism starts the
// VM or podman automatically. Unknown reads fail closed.
func realHostAutoStartProbe() func(context.Context, string) (bool, error) {
	return func(ctx context.Context, _ string) (bool, error) {
		for _, dir := range hostAutoStartRoots() {
			entries, err := os.ReadDir(dir)
			if err != nil {
				if os.IsNotExist(err) {
					continue
				}
				return false, err
			}
			for _, entry := range entries {
				if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".plist") {
					continue
				}
				raw, err := os.ReadFile(filepath.Join(dir, entry.Name()))
				if err != nil {
					return false, err
				}
				if podmanRestartSurface(string(raw)) {
					return false, nil
				}
			}
		}
		labels, err := hostAutoStartLaunchctl(ctx)
		if err != nil {
			return false, err
		}
		if podmanRestartSurface(string(labels)) {
			return false, nil
		}
		return true, nil
	}
}
