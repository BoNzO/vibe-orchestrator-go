package runtimeauthority

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"testing"
	"time"
)

func TestDedicatedStorageProbeCommands(t *testing.T) {
	if _, err := NewRealPodmanObserverWithStorage("podman", "relative", "/var/tmp/run"); err == nil {
		t.Fatal("relative storage path accepted")
	}
	if _, err := NewRealPodmanObserverWithStorage("podman", "/var/tmp/graph", "/var/tmp/run"); err != nil {
		t.Fatal(err)
	}
	got := guestPodmanArgs("vm", "/var/tmp/graph", "/var/tmp/run", "ps", "-a")
	want := []string{"machine", "ssh", "vm", "--", "podman", "--root", "/var/tmp/graph", "--runroot", "/var/tmp/run", "ps", "-a"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("dedicated storage probe = %q, want %q", got, want)
	}
}

func TestDedicatedWorkerProbeCountsRetainedContainers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "podman")
	script := "#!/bin/sh\n" +
		"case \"$*\" in\n" +
		"  *'--root /var/tmp/graph --runroot /var/tmp/run ps -aq'*) printf 'one\\ntwo\\nthree\\n' ;;\n" +
		"  *) exit 8 ;;\n" +
		"esac\n"
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	n, err := realWorkerProbe(path, "/var/tmp/graph", "/var/tmp/run")(context.Background(), "vm")
	if err != nil || n != 3 {
		t.Fatalf("retained containers: count=%d err=%v", n, err)
	}
}

func TestRestartProbeRequiresUserUnitInventory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "podman")
	script := "#!/bin/sh\n" +
		"case \"$*\" in\n" +
		"  *'ps -aq'*) exit 0 ;;\n" +
		"  *'systemctl --user list-unit-files'*) exit 7 ;;\n" +
		"  *'systemctl list-unit-files'*) exit 0 ;;\n" +
		"  *) exit 8 ;;\n" +
		"esac\n"
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := realRestartProbe(path, "/var/tmp/graph", "/var/tmp/run", func(context.Context, string) (bool, error) { return true, nil })(context.Background(), "vm"); err == nil {
		t.Fatal("missing user restart-unit inventory accepted")
	}
}

func TestKrunProcessMatchesExactVMImage(t *testing.T) {
	vm := "vibe-m2-v14f5-1205"
	argv := []string{"/opt/homebrew/bin/krunkit", "--cpus", "2", "--bootloader", "efi,variable-store=/private/tmp/efi-bl-" + vm + ",create", "--device", "virtio-blk,path=/private/tmp/containers/podman/machine/libkrun/" + vm + "-arm64.raw", "--device", "virtio-net,unixSocketPath=/private/tmp/" + vm + "-gvproxy.sock"}
	if !krunkitMatchesVM(argv, vm) {
		t.Fatal("real krunkit command shape was not attributed to the VM")
	}
	for _, other := range []string{"vibe-m2-v14f5-120", "vibe-m2-v14f5-1205-extra"} {
		if krunkitMatchesVM(argv, other) {
			t.Fatalf("process attributed to %s", other)
		}
	}
	withoutDisk := []string{"/opt/homebrew/bin/krunkit", "--device", "virtio-net,unixSocketPath=/private/tmp/" + vm + "-gvproxy.sock"}
	if krunkitMatchesVM(withoutDisk, vm) {
		t.Fatal("network socket alone accepted as machine identity")
	}
}

func TestEnabledPodmanRestartUnitUsesExactName(t *testing.T) {
	if enabledPodmanRestartUnit([]byte("other-podman-restart.service enabled vendor\n")) {
		t.Fatal("similar unit name accepted")
	}
	if !enabledPodmanRestartUnit([]byte("podman-restart.service enabled vendor\n")) {
		t.Fatal("enabled restart unit missed")
	}
	if !enabledPodmanRestartUnit([]byte("podman-auto-update.service enabled vendor\n")) {
		t.Fatal("enabled auto-update unit missed")
	}
}

func TestLiveKrunProcessIdentity(t *testing.T) {
	vm := os.Getenv("VIBE_PHASEB_IDENTITY_VM")
	if vm == "" {
		t.Skip("dedicated VM process probe not requested")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	proc, err := realProcessProbe(ctx, vm)
	if err != nil {
		t.Fatal(err)
	}
	if !proc.Alive || proc.PID <= 0 || !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(proc.InstanceID) {
		t.Fatalf("VM process identity incomplete: alive=%v pid=%d", proc.Alive, proc.PID)
	}
	t.Log("instance_id_format=hex64")
}
