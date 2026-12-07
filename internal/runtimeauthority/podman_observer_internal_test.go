package runtimeauthority

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func inspectJSON(t *testing.T, state string) []byte {
	t.Helper()
	body, err := json.Marshal([]map[string]any{{"Name": "vm", "Created": "2026-12-01T00:00:00Z", "State": state, "ConfigDir": map[string]string{"Path": "/config"}}})
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func observer(t *testing.T, state string, proc ProcessIdentity, socket bool, workers int) PodmanObserver {
	return PodmanObserver{
		Run:     func(context.Context, ...string) ([]byte, error) { return inspectJSON(t, state), nil },
		Process: func(context.Context, string) (ProcessIdentity, error) { return proc, nil },
		Socket:  func(context.Context, string) (bool, error) { return socket, nil },
		Workers: func(context.Context, string) (int, error) { return workers, nil },
		Restart: func(context.Context, string) (bool, error) { return true, nil },
	}
}

func TestPodmanObserverDistinguishesIncarnationAndFalseState(t *testing.T) {
	_ = ExecCommandRunner
	o := observer(t, "running", ProcessIdentity{PID: 1, InstanceID: "inc-1", Alive: true}, true, 1)
	obs, err := o.Observe(context.Background(), "vm")
	if err != nil || obs.InstanceID != "inc-1" || obs.MachineID == "" || !obs.ProcessAlive {
		t.Fatalf("running: %+v %v", obs, err)
	}
	// Same machine, new incarnation after controlled restart.
	o2 := observer(t, "running", ProcessIdentity{PID: 2, InstanceID: "inc-2", Alive: true}, true, 0)
	obs2, err := o2.Observe(context.Background(), "vm")
	if err != nil || obs2.MachineID != obs.MachineID || obs2.InstanceID == obs.InstanceID {
		t.Fatalf("incarnation: %+v/%+v %v", obs, obs2, err)
	}
	// A positive command result cannot mask a stopped machine with a live process.
	bad := observer(t, "stopped", ProcessIdentity{PID: 2, InstanceID: "inc-2", Alive: true}, false, 0)
	if _, err := bad.Observe(context.Background(), "vm"); !errors.Is(err, ErrIncomplete) {
		t.Fatalf("false stopped accepted: %v", err)
	}
	// Unknown state fails closed.
	unknown := observer(t, "starting", ProcessIdentity{PID: 1, InstanceID: "i", Alive: false}, false, 0)
	if _, err := unknown.Observe(context.Background(), "vm"); !errors.Is(err, ErrIncomplete) {
		t.Fatalf("unknown state accepted: %v", err)
	}
	// Missing observer fails closed.
	if _, err := (PodmanObserver{}).Observe(context.Background(), "vm"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("missing observer: %v", err)
	}
}

func TestStoppedObserverDoesNotRequireGuestSSH(t *testing.T) {
	o := observer(t, "stopped", ProcessIdentity{}, false, 0)
	o.Workers = func(context.Context, string) (int, error) { t.Fatal("queried stopped guest workers"); return 0, nil }
	o.Restart = func(context.Context, string) (bool, error) {
		t.Fatal("queried stopped guest restart units")
		return false, nil
	}
	got, err := o.Observe(context.Background(), "vm")
	if err != nil || got.MachineID == "" || got.InstanceID != "" || got.MachineState != "stopped" || got.ProcessAlive || got.SocketReachable {
		t.Fatalf("stopped observation = %+v, %v", got, err)
	}
}

func TestExecCommandRunnerAndConstructor(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sh command fixture unavailable on Windows")
	}
	dir := t.TempDir()
	script := "#!/bin/sh\nprintf '%s' '[]'\n"
	if err := os.WriteFile(filepath.Join(dir, "podman"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	old := os.Getenv("PATH")
	t.Setenv("PATH", dir+":"+old)
	out, err := ExecCommandRunner(context.Background(), "machine", "inspect", "vm")
	if err != nil || string(out) != "[]" {
		t.Fatalf("exec: %s %v", out, err)
	}
	o := NewPodmanObserver(func(context.Context, string) (ProcessIdentity, error) { return ProcessIdentity{}, nil }, func(context.Context, string) (bool, error) { return false, nil }, func(context.Context, string) (int, error) { return 0, nil }, func(context.Context, string) (bool, error) { return true, nil })
	if o.Run == nil || o.Process == nil {
		t.Fatal("constructor did not bind probes")
	}
}
