package runtimeauthority

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// NewRealPodmanObserver constructs production read-only probes for a
// macOS/libkrun Podman machine. Every probe is a separate read-only command and
// contradictory/unknown output returns an error, so the observer fails closed.
func NewRealPodmanObserver(podman string) PodmanObserver {
	return newRealPodmanObserver(podman, "", "")
}

// NewRealPodmanObserverWithStorage observes every container in an isolated
// Podman storage domain. Both paths must be absolute, clean and distinct.
func NewRealPodmanObserverWithStorage(podman, root, runroot string) (PodmanObserver, error) {
	if !filepath.IsAbs(root) || !filepath.IsAbs(runroot) || filepath.Clean(root) != root || filepath.Clean(runroot) != runroot || root == runroot {
		return PodmanObserver{}, fmt.Errorf("%w: invalid Podman storage paths", ErrUnauthorized)
	}
	return newRealPodmanObserver(podman, root, runroot), nil
}

func newRealPodmanObserver(podman, root, runroot string) PodmanObserver {
	if podman == "" {
		podman = "podman"
	}
	return PodmanObserver{
		Run: func(ctx context.Context, args ...string) ([]byte, error) {
			return exec.CommandContext(ctx, podman, args...).Output()
		},
		Process: realProcessProbe,
		Socket:  realSocketProbe(podman),
		Workers: realWorkerProbe(podman, root, runroot),
		Restart: realRestartProbe(podman, root, runroot, realHostAutoStartProbe()),
	}
}

func guestPodmanArgs(vm, root, runroot string, args ...string) []string {
	command := []string{"machine", "ssh", vm, "--", "podman"}
	if root != "" {
		command = append(command, "--root", root, "--runroot", runroot)
	}
	return append(command, args...)
}

// realProcessProbe reads the host process table and requires one live krunkit
// process with the exact VM disk image. The instance identity is derived from
// PID and process start time, not from the PID alone.
func realProcessProbe(ctx context.Context, vm string) (ProcessIdentity, error) {
	raw, err := exec.CommandContext(ctx, "/bin/ps", "-axo", "pid=,lstart=,command=").Output()
	if err != nil {
		return ProcessIdentity{}, fmt.Errorf("runtimeauthority: process probe: %w", err)
	}
	var found ProcessIdentity
	for _, line := range strings.Split(string(raw), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 7 {
			continue
		}
		pid, err := strconv.Atoi(fields[0])
		if err != nil || pid <= 0 {
			continue
		}
		argv := fields[6:]
		if !krunkitMatchesVM(argv, vm) {
			continue
		}
		if found.Alive {
			return ProcessIdentity{}, fmt.Errorf("%w: multiple hypervisor processes for VM", ErrIncomplete)
		}
		sum := sha256.Sum256([]byte(fmt.Sprintf("%d\x00%s", pid, strings.Join(fields[1:6], " "))))
		found = ProcessIdentity{PID: pid, InstanceID: hex.EncodeToString(sum[:]), Alive: true}
	}
	return found, nil
}

func krunkitMatchesVM(argv []string, vm string) bool {
	if len(argv) < 3 || filepath.Base(argv[0]) != "krunkit" || vm == "" {
		return false
	}
	for i := 1; i+1 < len(argv); i++ {
		if argv[i] != "--device" || !strings.HasPrefix(argv[i+1], "virtio-blk,path=") {
			continue
		}
		path := strings.TrimPrefix(argv[i+1], "virtio-blk,path=")
		dir := filepath.Dir(path)
		if filepath.Base(path) == vm+"-arm64.raw" && filepath.Base(dir) == "libkrun" &&
			filepath.Base(filepath.Dir(dir)) == "machine" && filepath.Base(filepath.Dir(filepath.Dir(dir))) == "podman" {
			return true
		}
	}
	return false
}

// realSocketProbe resolves the machine's Podman socket path from a read-only
// inspect and checks it on the host. An absent path is an error, not false.
func realSocketProbe(podman string) func(context.Context, string) (bool, error) {
	return func(ctx context.Context, vm string) (bool, error) {
		out, err := exec.CommandContext(ctx, podman, "machine", "inspect", vm, "--format", "{{.ConnectionInfo.PodmanSocket.Path}}").Output()
		if err != nil {
			return false, fmt.Errorf("runtimeauthority: socket inspect: %w", err)
		}
		path := strings.TrimSpace(string(out))
		if path == "" {
			return false, fmt.Errorf("runtimeauthority: socket path unavailable")
		}
		conn, err := net.DialTimeout("unix", path, 2*time.Second)
		if err != nil {
			return false, nil
		}
		_ = conn.Close()
		return true, nil
	}
}

// realWorkerProbe counts containers inside the machine through the owner's
// existing Podman connection. It does not create, start or stop anything.
func realWorkerProbe(podman, root, runroot string) func(context.Context, string) (int, error) {
	return func(ctx context.Context, vm string) (int, error) {
		args := []string{"ps", "-aq"}
		if root == "" {
			args = []string{"ps", "-aq", "--filter", "label=io.vibe.managed=1"}
		}
		out, err := exec.CommandContext(ctx, podman, guestPodmanArgs(vm, root, runroot, args...)...).Output()
		if err != nil {
			return 0, fmt.Errorf("runtimeauthority: worker probe: %w", err)
		}
		return len(strings.Fields(string(out))), nil
	}
}

// realRestartProbe verifies the actual restart surfaces: every container's
// restart policy, the enabled podman restart/auto-update units, and the presence
// of a VM auto-start mechanism. Unknown answers fail closed. Socket enablement
// alone is deliberately not accepted as proof.
func realRestartProbe(podman, root, runroot string, hostAutoStartAbsent func(context.Context, string) (bool, error)) func(context.Context, string) (bool, error) {
	return func(ctx context.Context, vm string) (bool, error) {
		ids, err := exec.CommandContext(ctx, podman, guestPodmanArgs(vm, root, runroot, "ps", "-aq")...).Output()
		if err != nil {
			return false, fmt.Errorf("runtimeauthority: restart inventory: %w", err)
		}
		for _, id := range strings.Fields(string(ids)) {
			out, err := exec.CommandContext(ctx, podman, guestPodmanArgs(vm, root, runroot, "inspect", "--format", "{{.HostConfig.RestartPolicy.Name}}", id)...).Output()
			if err != nil {
				return false, fmt.Errorf("runtimeauthority: restart policy: %w", err)
			}
			if strings.TrimSpace(string(out)) != "no" {
				// A non-no policy is a restart surface; report it as unverified
				// rather than failing the whole observation.
				return false, nil
			}
		}
		// systemctl exits 1 when a name glob matches no unit files, even though
		// that is the safe empty result. Query all enabled units instead and
		// inspect exact unit names from the successful response.
		units, err := exec.CommandContext(ctx, podman, "machine", "ssh", vm, "--", "systemctl", "list-unit-files", "--state=enabled", "--no-legend").Output()
		if err != nil {
			return false, fmt.Errorf("runtimeauthority: restart units: %w", err)
		}
		if enabledPodmanRestartUnit(units) {
			return false, nil
		}
		userUnits, err := exec.CommandContext(ctx, podman, "machine", "ssh", vm, "--", "systemctl", "--user", "list-unit-files", "--state=enabled", "--no-legend").Output()
		if err != nil {
			return false, fmt.Errorf("runtimeauthority: user restart units: %w", err)
		}
		if enabledPodmanRestartUnit(userUnits) {
			return false, nil
		}
		// VM auto-start is owned by the host hypervisor configuration: it must be
		// positively absent, otherwise the proof stays incomplete.
		absent, err := hostAutoStartAbsent(ctx, vm)
		if err != nil {
			return false, fmt.Errorf("runtimeauthority: host auto-start: %w", err)
		}
		if !absent {
			return false, nil
		}
		return true, nil
	}
}

func enabledPodmanRestartUnit(units []byte) bool {
	for _, line := range strings.Split(string(units), "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 && (fields[0] == "podman-auto-update.service" || fields[0] == "podman-restart.service") {
			return true
		}
	}
	return false
}
