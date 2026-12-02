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
	if podman == "" {
		podman = "podman"
	}
	return PodmanObserver{
		Run: func(ctx context.Context, args ...string) ([]byte, error) {
			return exec.CommandContext(ctx, podman, args...).Output()
		},
		Process: realProcessProbe,
		Socket:  realSocketProbe(podman),
		Workers: realWorkerProbe(podman),
		Restart: realRestartProbe(podman),
	}
}

// realProcessProbe reads the host process table and requires a live krunkit or
// gvproxy process attributed to the requested machine. The instance identity is
// derived from PID and process start time, not from the PID alone.
func realProcessProbe(ctx context.Context, vm string) (ProcessIdentity, error) {
	raw, err := exec.CommandContext(ctx, "/bin/ps", "-axo", "pid=,lstart=,command=").Output()
	if err != nil {
		return ProcessIdentity{}, fmt.Errorf("runtimeauthority: process probe: %w", err)
	}
	for _, line := range strings.Split(string(raw), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 7 {
			continue
		}
		pid, err := strconv.Atoi(fields[0])
		if err != nil || pid <= 0 {
			continue
		}
		exe := filepath.Base(fields[6])
		argv := fields[6:]
		if exe != "krunkit" && exe != "gvproxy" {
			continue
		}
		exact := false
		for _, arg := range argv[1:] {
			if arg == vm {
				exact = true
			}
		}
		if !exact {
			continue
		}
		// A network helper is not the hypervisor incarnation; do not accept it
		// as the machine's backend process identity.
		if exe != "krunkit" {
			continue
		}
		sum := sha256.Sum256([]byte(fmt.Sprintf("%d\x00%s", pid, strings.Join(fields[1:6], " "))))
		return ProcessIdentity{PID: pid, InstanceID: hex.EncodeToString(sum[:]), Alive: true}, nil
	}
	return ProcessIdentity{}, nil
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
func realWorkerProbe(podman string) func(context.Context, string) (int, error) {
	return func(ctx context.Context, vm string) (int, error) {
		out, err := exec.CommandContext(ctx, podman, "machine", "ssh", vm, "--", "podman", "ps", "-a", "--filter", "label=io.vibe.managed=1", "--format", "{{.ID}}").Output()
		if err != nil {
			return 0, fmt.Errorf("runtimeauthority: worker probe: %w", err)
		}
		n := 0
		for _, line := range strings.Split(string(out), "\n") {
			if strings.TrimSpace(line) != "" {
				n++
			}
		}
		return n, nil
	}
}

// realRestartProbe verifies the actual restart surfaces: every container's
// restart policy, the enabled podman restart/auto-update units, and the presence
// of a VM auto-start mechanism. Unknown answers fail closed. Socket enablement
// alone is deliberately not accepted as proof.
func realRestartProbe(podman string) func(context.Context, string) (bool, error) {
	return func(ctx context.Context, vm string) (bool, error) {
		ids, err := exec.CommandContext(ctx, podman, "machine", "ssh", vm, "--", "podman", "ps", "-aq").Output()
		if err != nil {
			return false, fmt.Errorf("runtimeauthority: restart inventory: %w", err)
		}
		for _, id := range strings.Fields(string(ids)) {
			out, err := exec.CommandContext(ctx, podman, "machine", "ssh", vm, "--", "podman", "inspect", "--format", "{{.HostConfig.RestartPolicy.Name}}", id).Output()
			if err != nil {
				return false, fmt.Errorf("runtimeauthority: restart policy: %w", err)
			}
			if strings.TrimSpace(string(out)) != "no" {
				// A non-no policy is a restart surface; report it as unverified
				// rather than failing the whole observation.
				return false, nil
			}
		}
		units, err := exec.CommandContext(ctx, podman, "machine", "ssh", vm, "--", "systemctl", "list-unit-files", "--state=enabled", "podman*.service").Output()
		if err != nil {
			return false, fmt.Errorf("runtimeauthority: restart units: %w", err)
		}
		if strings.Contains(string(units), "podman-auto-update.service") || strings.Contains(string(units), "podman-restart.service") {
			return false, nil
		}
		// VM auto-start is owned by the host hypervisor configuration; without
		// a positively observed value the proof remains incomplete.
		return false, nil
	}
}
