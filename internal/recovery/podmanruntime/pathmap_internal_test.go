package podmanruntime

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func TestTranslateVolumesUsesGuestPathsOnly(t *testing.T) {
	var got []string
	l := (&OfflineLauncher{}).WithGuestPaths(func(p string) (string, error) {
		if !strings.HasPrefix(p, "/host/") {
			return "", errors.New("outside")
		}
		got = append(got, p)
		return "/fence/" + strings.TrimPrefix(p, "/host/"), nil
	})
	args, err := l.translateVolumes([]string{"create", "--volume=/host/stage:/workspace:ro", "--label=io.vibe.stage=/host/stage"})
	if err != nil {
		t.Fatal(err)
	}
	if args[1] != "--volume=/fence/stage:/workspace:ro" {
		t.Fatalf("volume: %q", args[1])
	}
	if args[2] != "--label=io.vibe.stage=/fence/stage" {
		t.Fatalf("stage label must be guest-side: %q", args[2])
	}
	if len(got) != 2 || got[0] != "/host/stage" || got[1] != "/host/stage" {
		t.Fatalf("mapped: %v", got)
	}
	if got, err := l.translateVolumes([]string{"--volume=/fence/stage:/workspace:ro"}); err != nil || got[0] != "--volume=/fence/stage:/workspace:ro" {
		t.Fatalf("guest path must pass through: %q %v", got, err)
	}
	if _, err := l.translateVolumes([]string{"--volume=relative:/w"}); err == nil {
		t.Fatal("mapping failure must propagate")
	}
	if _, err := l.translateVolumes([]string{"--volume=malformed"}); err == nil {
		t.Fatal("malformed volume accepted")
	}
}

func TestGuestPathDefaultsToIdentity(t *testing.T) {
	l := &OfflineLauncher{}
	if p, err := l.guestPath("/host/x"); err != nil || p != "/host/x" {
		t.Fatalf("identity: %q %v", p, err)
	}
}

func TestStdoutTailIsBounded(t *testing.T) {
	if stdoutTail("  ") != "" {
		t.Fatal("blank tail must be empty")
	}
	if got := stdoutTail("boom"); got != " stdout=boom" {
		t.Fatalf("got %q", got)
	}
	if len(stdoutTail(strings.Repeat("y", 400))) != len(" stdout=")+200 {
		t.Fatal("tail not bounded")
	}
}

func TestProbeGatewayFailsClosed(t *testing.T) {
	dir := t.TempDir()
	relay := dir + "/relay"
	if err := os.WriteFile(relay, []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	rt, err := New("/bin/sh", "", 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	l := &OfflineLauncher{runtime: rt, root: dir, image: OpenCodeM2ImageID, m2: &m2Profile{relayBinary: relay, port: 1}}
	if err := l.probeGateway(context.Background(), "net", "relay"); err == nil {
		t.Fatal("probe must fail when the transport command fails")
	}
}

func TestRelayDiagnosticIsBoundedAndEmptySafe(t *testing.T) {
	if got := (&OfflineLauncher{}).relayDiagnostic(context.Background(), ""); got != "" {
		t.Fatalf("empty relay id must stay silent: %q", got)
	}
}

func TestConfigEnvStateNeverPrintsValues(t *testing.T) {
	rt, err := New("/bin/cat", "", 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	l := &OfflineLauncher{runtime: rt}
	if got := l.configEnvState(context.Background(), "cid"); got != "" {
		t.Fatalf("unexpected state: %q", got)
	}
}

func TestWorkspaceViewDefaultsAndTranslates(t *testing.T) {
	l := &OfflineLauncher{}
	if p, err := l.WorkspacePath("/host/ws"); err != nil || p != "/host/ws" {
		t.Fatalf("default identity: %q %v", p, err)
	}
	l.WithWorkspaceView(func(p string) (string, error) { return "/fence" + strings.TrimPrefix(p, "/host"), nil })
	if p, err := l.WorkspacePath("/host/ws"); err != nil || p != "/fence/ws" {
		t.Fatalf("translate: %q %v", p, err)
	}
	if !l.labelMatches("/host/ws", "/fence/ws") {
		t.Fatal("guest label must match a host expectation through the view")
	}
	if l.labelMatches("/host/ws", "/other/ws") {
		t.Fatal("unrelated label matched")
	}
}
