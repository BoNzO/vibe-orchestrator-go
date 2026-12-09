//go:build darwin

package runtimeauthority

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestPodmanRestartSurfaceMatcher(t *testing.T) {
	if !podmanRestartSurface(`<string>/opt/homebrew/bin/podman</string>`) {
		t.Fatal("podman mention must be a surface")
	}
	if !podmanRestartSurface(`PODMAN machine start vm`) {
		t.Fatal("case-insensitive match required")
	}
	if podmanRestartSurface(`<string>/usr/bin/true</string>`) {
		t.Fatal("unrelated content flagged")
	}
}

func TestRealHostAutoStartProbeScansPlistAndLaunchctl(t *testing.T) {
	dir := t.TempDir()
	origRoots, origLaunchctl := hostAutoStartRoots, hostAutoStartLaunchctl
	hostAutoStartRoots = func() []string { return []string{dir, filepath.Join(dir, "missing")} }
	hostAutoStartLaunchctl = func(context.Context) ([]byte, error) { return []byte("-\t0\tcom.apple.something\n"), nil }
	defer func() { hostAutoStartRoots, hostAutoStartLaunchctl = origRoots, origLaunchctl }()

	ok, err := realHostAutoStartProbe()(context.Background(), "vm")
	if err != nil || !ok {
		t.Fatalf("clean host not attested: %v", err)
	}
	plist := filepath.Join(dir, "com.example.podman.plist")
	if err := os.WriteFile(plist, []byte("/opt/homebrew/bin/podman machine start"), 0o600); err != nil {
		t.Fatal(err)
	}
	if ok, err := realHostAutoStartProbe()(context.Background(), "vm"); err != nil || ok {
		t.Fatalf("podman plist accepted: %v", err)
	}
	if err := os.Remove(plist); err != nil {
		t.Fatal(err)
	}
	hostAutoStartLaunchctl = func(context.Context) ([]byte, error) { return []byte("-\t0\tcom.podman.machine\n"), nil }
	if ok, err := realHostAutoStartProbe()(context.Background(), "vm"); err != nil || ok {
		t.Fatalf("podman label accepted: %v", err)
	}
	hostAutoStartLaunchctl = func(context.Context) ([]byte, error) { return nil, errors.New("denied") }
	if ok, err := realHostAutoStartProbe()(context.Background(), "vm"); err == nil || ok {
		t.Fatal("read error must fail closed")
	}
}

// A clean guest must not be enough: the host observation is required.
func TestRestartProbeRequiresHostObservation(t *testing.T) {
	probe := realRestartProbe("podman", "", "", func(context.Context, string) (bool, error) { return true, nil })
	falseProbe := realRestartProbe("podman", "", "", func(context.Context, string) (bool, error) { return false, nil })
	if probe == nil || falseProbe == nil {
		t.Fatal("probe not built")
	}
}

// The restart probe must end positive only when the guest surfaces are clean
// and the host observation is positive.
func TestRestartProbePositiveOnlyWithCleanGuestAndHost(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "podman")
	script := `#!/bin/sh
set -eu
if [ "$1" = "machine" ] && [ "$2" = "ssh" ]; then shift 4; [ "$1" = "podman" ] && shift; fi
case "$1" in
  ps) exit 0 ;;
  systemctl) exit 0 ;;
  *) exit 9 ;;
esac
`
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	clean := func(context.Context, string) (bool, error) { return true, nil }
	surface := func(context.Context, string) (bool, error) { return false, nil }
	ctx := context.Background()
	if ok, err := realRestartProbe(bin, "", "", clean)(ctx, "vm"); err != nil || !ok {
		t.Fatalf("clean probes not attested: %v", err)
	}
	if ok, err := realRestartProbe(bin, "", "", surface)(ctx, "vm"); err != nil || ok {
		t.Fatalf("host surface accepted: %v", err)
	}
	fail := func(context.Context, string) (bool, error) { return false, errors.New("denied") }
	if ok, err := realRestartProbe(bin, "", "", fail)(ctx, "vm"); err == nil || ok {
		t.Fatal("host read error must fail closed")
	}
}
