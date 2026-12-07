//go:build !windows

package live_test

import (
	"context"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
)

func TestPhaseBVMIdentityFromRealRuntime(t *testing.T) {
	vm := os.Getenv("VIBE_PHASEB_IDENTITY_VM")
	if vm == "" {
		t.Skip("dedicated VM identity probe not requested")
	}
	podman, err := exec.LookPath("podman")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	observer := runtimeauthority.NewRealPodmanObserver(podman)
	if root := os.Getenv("VIBE_PHASEB_STORAGE_ROOT"); root != "" {
		observer, err = runtimeauthority.NewRealPodmanObserverWithStorage(podman, root, os.Getenv("VIBE_PHASEB_RUNROOT"))
		if err != nil {
			t.Fatal(err)
		}
	}
	o, err := observer.Observe(ctx, vm)
	if err != nil {
		t.Fatal(err)
	}
	id := regexp.MustCompile(`^[0-9a-f]{64}$`)
	if o.VMName != vm || o.MachineState != "running" || !o.ProcessAlive || !o.SocketReachable ||
		!id.MatchString(o.MachineID) || !id.MatchString(o.InstanceID) || o.MachineID == o.InstanceID {
		t.Fatalf("runtime identity incomplete: vm=%q state=%q process=%v socket=%v", o.VMName, o.MachineState, o.ProcessAlive, o.SocketReachable)
	}
	if expected := os.Getenv("VIBE_PHASEB_EXPECT_WORKERS"); expected != "" {
		n, err := strconv.Atoi(expected)
		if err != nil || o.RunningWorkers != n {
			t.Fatalf("dedicated storage inventory: got %d, want %s", o.RunningWorkers, expected)
		}
	}
	t.Logf("machine_id_format=hex64 instance_id_format=hex64 workers=%d restart_verified=%v", o.RunningWorkers, o.RestartPoliciesVerified)
}
