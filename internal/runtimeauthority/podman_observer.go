package runtimeauthority

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// CommandRunner is the read-only host command boundary. Production can bind it
// to the trusted podman binary; tests inject deterministic responses.
type CommandRunner func(ctx context.Context, args ...string) ([]byte, error)

// ProcessIdentity is the concrete backend incarnation observed by the host. A
// PID alone is not identity; the observer requires an explicit incarnation ID
// derived from process start identity.
type ProcessIdentity struct {
	PID        int
	InstanceID string
	Alive      bool
}

// PodmanObserver implements HostObserver using Podman machine inspect plus
// injected process/socket/worker/restart probes. Stopped machines do not expose
// guest worker or unit inventories over SSH. It never mutates the VM.
type PodmanObserver struct {
	Run     CommandRunner
	Process func(ctx context.Context, vm string) (ProcessIdentity, error)
	Socket  func(ctx context.Context, vm string) (bool, error)
	Workers func(ctx context.Context, vm string) (int, error)
	Restart func(ctx context.Context, vm string) (bool, error)
}

type machineInspect struct {
	Name      string `json:"Name"`
	Created   string `json:"Created"`
	State     string `json:"State"`
	ConfigDir struct {
		Path string `json:"Path"`
	} `json:"ConfigDir"`
}

func (o PodmanObserver) Observe(ctx context.Context, vmName string) (HostObservation, error) {
	if o.Run == nil || o.Process == nil || o.Socket == nil || o.Workers == nil || o.Restart == nil || strings.TrimSpace(vmName) == "" {
		return HostObservation{}, ErrUnauthorized
	}
	raw, err := o.Run(ctx, "machine", "inspect", vmName)
	if err != nil {
		return HostObservation{}, fmt.Errorf("runtimeauthority: inspect: %w", err)
	}
	var list []machineInspect
	if err := json.Unmarshal(raw, &list); err != nil || len(list) != 1 {
		return HostObservation{}, fmt.Errorf("%w: invalid machine inspect", ErrCorrupt)
	}
	m := list[0]
	if m.Name != vmName || m.Created == "" || m.State == "" || m.ConfigDir.Path == "" {
		return HostObservation{}, fmt.Errorf("%w: incomplete machine identity", ErrCorrupt)
	}
	sum := sha256.Sum256([]byte(m.Name + "\x00" + m.Created + "\x00" + m.ConfigDir.Path))
	machineID := hex.EncodeToString(sum[:])
	proc, err := o.Process(ctx, vmName)
	if err != nil {
		return HostObservation{}, err
	}
	socket, err := o.Socket(ctx, vmName)
	if err != nil {
		return HostObservation{}, err
	}
	if m.State == "stopped" {
		if proc.Alive || proc.InstanceID != "" || socket {
			return HostObservation{}, fmt.Errorf("%w: machine stopped but process/socket still present", ErrIncomplete)
		}
		return HostObservation{VMName: m.Name, MachineID: machineID, MachineState: m.State}, nil
	}
	if m.State != "running" {
		return HostObservation{}, fmt.Errorf("%w: unknown machine state %q", ErrIncomplete, m.State)
	}
	if !proc.Alive || strings.TrimSpace(proc.InstanceID) == "" {
		return HostObservation{}, fmt.Errorf("%w: running machine lacks backend incarnation identity", ErrIncomplete)
	}
	workers, err := o.Workers(ctx, vmName)
	if err != nil {
		return HostObservation{}, err
	}
	restart, err := o.Restart(ctx, vmName)
	if err != nil {
		return HostObservation{}, err
	}
	return HostObservation{VMName: m.Name, MachineID: machineID, InstanceID: proc.InstanceID, MachineState: m.State,
		ProcessAlive: proc.Alive, SocketReachable: socket, RunningWorkers: workers, RestartPoliciesVerified: restart}, nil
}

// NewPodmanObserver binds the read-only podman command adapter to the caller's
// trusted process/socket/worker/restart probes. No live probing is enabled by
// default; callers must supply the probes explicitly.
func NewPodmanObserver(process func(context.Context, string) (ProcessIdentity, error), socket func(context.Context, string) (bool, error), workers func(context.Context, string) (int, error), restart func(context.Context, string) (bool, error)) PodmanObserver {
	return PodmanObserver{Run: ExecCommandRunner, Process: process, Socket: socket, Workers: workers, Restart: restart}
}

// ExecCommandRunner is the real read-only host adapter for `podman machine
// inspect` (read-only). It is not wired to a fencing operation in this mission.
func ExecCommandRunner(ctx context.Context, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, "podman", args...).Output()
}
