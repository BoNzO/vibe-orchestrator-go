package podmanruntime

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestMachineRuntimePinsDedicatedStorage(t *testing.T) {
	r, err := NewMachine("/usr/bin/podman", "fixture-vm", StorageConfig{Root: "/var/tmp/fixture-storage", RunRoot: "/var/tmp/fixture-runroot"}, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	cmd := r.execCommand(context.Background(), "inspect", "a'; touch /tmp/unwanted; '")
	if len(cmd.Args) != 6 || strings.Join(cmd.Args[1:5], " ") != "machine ssh fixture-vm --" {
		t.Fatalf("unexpected transport: %q", cmd.Args)
	}
	// Let a local shell parse the generated remote command without executing
	// Podman: malicious-looking resource names must remain a single argument.
	check := exec.Command("sh", "-c", "set -- "+cmd.Args[5]+"; printf '%s\\n' \"$@\"")
	raw, err := check.Output()
	if err != nil {
		t.Fatal(err)
	}
	want := "/usr/bin/podman\n--remote=false\n--root\n/var/tmp/fixture-storage\n--runroot\n/var/tmp/fixture-runroot\ninspect\na'; touch /tmp/unwanted; '\n"
	if string(raw) != want {
		t.Fatalf("remote arguments changed: %q", raw)
	}
	for _, machine := range []string{"", "-bad", "x;id", "a b"} {
		if _, err := NewMachine("/usr/bin/podman", machine, r.storage, time.Minute); err == nil {
			t.Fatalf("machine %q accepted", machine)
		}
	}
	for _, s := range []StorageConfig{{}, {Root: "/var/tmp/a"}, {Root: "/var/tmp/a", RunRoot: "/var/tmp/a/b"}, {Root: "/var/tmp/../a", RunRoot: "/var/tmp/b"}} {
		if _, err := NewMachine("/usr/bin/podman", "fixture", s, time.Minute); err == nil {
			t.Fatalf("storage %+v accepted", s)
		}
	}
}

func TestMachineCommandPreservesTransportErrors(t *testing.T) {
	r, err := NewMachine("/bin/echo", "fixture", StorageConfig{Root: "/var/tmp/root", RunRoot: "/var/tmp/run"}, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	out, _, code, err := r.Command(context.Background(), nil, "inspect", "id")
	if err != nil || code != 0 || !strings.Contains(string(out), "machine ssh fixture") {
		t.Fatalf("command: %q %d %v", out, code, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, _, err := r.Command(ctx, nil, "inspect", "id"); err == nil {
		t.Fatal("cancelled transport succeeded")
	}
}
