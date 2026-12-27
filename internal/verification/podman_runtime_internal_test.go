package verification

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type testLedger struct {
	expects, observes, quarantines int
	lastResource, lastIdentity     string
}

func (l *testLedger) ExpectEffect(_ context.Context, _, _, resource, _ string) error {
	l.expects++
	l.lastResource = resource
	return nil
}
func (l *testLedger) ObserveEffect(_ context.Context, _, _, _, id string) error {
	l.observes++
	l.lastIdentity = id
	return nil
}
func (l *testLedger) QuarantineEffect(context.Context, string, string) error {
	l.quarantines++
	return nil
}

func TestPodmanRuntimeExecutesInsidePinnedContainer(t *testing.T) {
	ledger := &testLedger{}
	rt, err := NewPodmanRuntime("/usr/bin/podman", "sha256:"+strings.Repeat("a", 64), ledger)
	if err != nil {
		t.Fatal(err)
	}
	if rt.Identity() != "podman:sha256:"+strings.Repeat("a", 64) {
		t.Fatalf("identity: %s", rt.Identity())
	}
	var got, removed []string
	work := t.TempDir()
	rt.setCommand(func(_ context.Context, _ []string, args ...string) ([]byte, []byte, int, error) {
		if args[0] == "container" {
			// Real Podman inspect reports the image ID without the sha256: prefix.
			raw := fmt.Sprintf(`[{"Id":%q,"Image":%q,"State":{"Status":"exited","ExitCode":0},"HostConfig":{"NetworkMode":"none","ReadonlyRootfs":true,"Privileged":false,"SecurityOpt":["no-new-privileges"],"RestartPolicy":{"Name":"no"}},"Mounts":[{"Type":"bind","Source":%q,"Destination":"/work","RW":false}]}]`, strings.Repeat("b", 64), strings.Repeat("a", 64), work)
			return []byte(raw), nil, 0, nil
		}
		if args[0] == "rm" {
			removed = append([]string(nil), args...)
			return nil, nil, 0, nil
		}
		got = append([]string(nil), args...)
		for i, a := range args {
			if a == "--cidfile" && i+1 < len(args) {
				if err := os.WriteFile(args[i+1], []byte(strings.Repeat("b", 64)+"\n"), 0600); err != nil {
					t.Fatal(err)
				}
			}
		}
		return []byte("ok\n"), nil, 0, nil
	})
	out, err := rt.Run(context.Background(), RuntimeRequest{
		Command: []string{"go", "test", "./..."}, WorkDir: work,
		Timeout: time.Second, MaxOutputBytes: 64, Binding: "vadm_test",
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.ExitCode != 0 || out.Stdout != "ok\n" || out.TimedOut {
		t.Fatalf("unexpected outcome: %#v", out)
	}
	joined := strings.Join(got, " ")
	for _, want := range []string{"--pull=never", "--pull=never", "--network=none", "--read-only", "--cap-drop=ALL", "--security-opt=no-new-privileges", ":/work:ro", "--tmpfs=/tmp:rw,size=256m,exec,nosuid,nodev", "--memory=3072m", "--tmpfs=/go-cache:rw,size=1536m,exec,nosuid,nodev", "--env=GOCACHE=/go-cache/go-build", "--env=GOMODCACHE=/go/pkg/mod", "--env=GOTOOLCHAIN=local", "sha256:" + strings.Repeat("a", 64), "go test ./..."} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing %q in %s", want, joined)
		}
	}
	if ledger.expects != 1 || ledger.observes != 1 || ledger.quarantines != 0 || ledger.lastIdentity != strings.Repeat("b", 64) {
		t.Fatalf("ledger not bound: %#v", ledger)
	}
	if len(removed) != 3 || removed[0] != "rm" || removed[1] != "--force" || removed[2] != strings.Repeat("b", 64) {
		t.Fatalf("disposable verification container not removed: %v", removed)
	}
}

func TestPodmanRuntimeRemovesDisposableContainerAndQuarantinesRemovalFailure(t *testing.T) {
	image := "sha256:" + strings.Repeat("a", 64)
	work := t.TempDir()
	for _, tc := range []struct {
		name       string
		rmExit     int
		rmErr      error
		wantRemove bool
	}{
		{name: "removed", wantRemove: true},
		{name: "removal-exit-fails-closed", rmExit: 1},
		{name: "removal-error-fails-closed", rmErr: errors.New("podman rm lost")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ledger := &testLedger{}
			rt, err := NewPodmanRuntime("/usr/bin/podman", image, ledger)
			if err != nil {
				t.Fatal(err)
			}
			var removed bool
			rt.setCommand(func(_ context.Context, _ []string, args ...string) ([]byte, []byte, int, error) {
				switch args[0] {
				case "container":
					raw := fmt.Sprintf(`[{"Id":%q,"Image":%q,"State":{"Status":"exited","ExitCode":0},"HostConfig":{"NetworkMode":"none","ReadonlyRootfs":true,"Privileged":false,"SecurityOpt":["no-new-privileges"],"RestartPolicy":{"Name":"no"}},"Mounts":[{"Type":"bind","Source":%q,"Destination":"/work","RW":false}]}]`, strings.Repeat("b", 64), strings.Repeat("a", 64), work)
					return []byte(raw), nil, 0, nil
				case "rm":
					removed = true
					return nil, nil, tc.rmExit, tc.rmErr
				default:
					for i, a := range args {
						if a == "--cidfile" && i+1 < len(args) {
							if err := os.WriteFile(args[i+1], []byte(strings.Repeat("b", 64)+"\n"), 0600); err != nil {
								t.Fatal(err)
							}
						}
					}
					return []byte("ok\n"), nil, 0, nil
				}
			})
			out, err := rt.Run(context.Background(), RuntimeRequest{
				Command: []string{"true"}, WorkDir: work, Timeout: time.Second, MaxOutputBytes: 64, Binding: "vadm_remove",
			})
			if tc.wantRemove {
				if err != nil || !removed || out.ExitCode != 0 || ledger.observes != 1 || ledger.quarantines != 0 {
					t.Fatalf("successful removal: out=%+v err=%v removed=%v ledger=%+v", out, err, removed, ledger)
				}
				return
			}
			if err == nil || !removed || ledger.observes != 1 || ledger.quarantines != 1 {
				t.Fatalf("removal failure did not quarantine: err=%v removed=%v ledger=%+v", err, removed, ledger)
			}
		})
	}
}

func TestPodmanRuntimeFailsClosedOnUncertainty(t *testing.T) {
	ledger := &testLedger{}
	rt, err := NewPodmanRuntime("/usr/bin/podman", "sha256:"+strings.Repeat("a", 64), ledger)
	if err != nil {
		t.Fatal(err)
	}
	rt.setCommand(func(context.Context, []string, ...string) ([]byte, []byte, int, error) {
		return nil, nil, -1, errors.New("session lost")
	})
	_, err = rt.Run(context.Background(), RuntimeRequest{Command: []string{"true"}, WorkDir: t.TempDir(), Binding: "vadm_test"})
	if err == nil || ledger.quarantines != 1 || ledger.observes != 0 {
		t.Fatalf("uncertain runtime was not quarantined: err=%v ledger=%#v", err, ledger)
	}
}

func TestPodmanRuntimeRejectsUnpinnedImageAndMissingBinding(t *testing.T) {
	ledger := &testLedger{}
	if _, err := NewPodmanRuntime("/usr/bin/podman", "alpine:latest", ledger); err == nil {
		t.Fatal("unpinned image accepted")
	}
	rt, err := NewPodmanRuntime("/usr/bin/podman", "sha256:"+strings.Repeat("a", 64), ledger)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rt.Run(context.Background(), RuntimeRequest{Command: []string{"true"}, WorkDir: t.TempDir()}); err == nil {
		t.Fatal("missing binding accepted")
	}
}

func TestRealPodmanCommandBoundary(t *testing.T) {
	out, _, exit, err := realPodmanCommand(context.Background(), "/bin/echo", nil, "runtime-ok")
	if err != nil || exit != 0 || string(out) != "runtime-ok\n" {
		t.Fatalf("echo: %q %d %v", out, exit, err)
	}
	_, _, exit, err = realPodmanCommand(context.Background(), "/bin/sh", nil, "-c", "exit 7")
	if err != nil || exit != 7 {
		t.Fatalf("exit: %d %v", exit, err)
	}
}

func TestSetReadOnlyModulesValidatesDirectory(t *testing.T) {
	rt := &PodmanRuntime{}
	if err := rt.SetReadOnlyModules("relative"); err == nil {
		t.Fatal("relative module cache accepted")
	}
	if err := rt.SetReadOnlyModules(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("missing module cache accepted")
	}
	if err := rt.SetReadOnlyModules(t.TempDir()); err != nil {
		t.Fatalf("valid module cache rejected: %v", err)
	}
}
