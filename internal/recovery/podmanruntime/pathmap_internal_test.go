package podmanruntime

import (
	"errors"
	"strings"
	"testing"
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
	if args[2] != "--label=io.vibe.stage=/host/stage" {
		t.Fatalf("label must stay host-side: %q", args[2])
	}
	if len(got) != 1 || got[0] != "/host/stage" {
		t.Fatalf("mapped: %v", got)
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
