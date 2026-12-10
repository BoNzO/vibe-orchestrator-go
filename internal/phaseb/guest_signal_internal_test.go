package phaseb

import (
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// TestGuestMainSignalHelper runs the real controller in a child process.
func TestGuestMainSignalHelper(t *testing.T) {
	if os.Getenv("VIBE_GUEST_SIGNAL_HELPER") != "1" {
		t.Skip("subprocess helper")
	}
	os.Exit(GuestMain(os.Getenv("VIBE_GUEST_CONFIG"), os.Stdin, os.Stdout, os.Stderr))
}

// I116: with a silent host (nobody answers on stdin) an interrupt must end the
// controller promptly - real process, real pipes, no test-side release.
func TestGuestMainExitsOnInterruptWithSilentHost(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cfg := map[string]any{
		"domain_ref": "d", "journal_ref": "j",
		"root": root, "source": filepath.Join(root, "source"),
		"control": filepath.Join(root, "control"), "stages": filepath.Join(root, "stages"),
		"records": filepath.Join(root, "records"), "proofs": filepath.Join(root, "proofs"),
		"run_id": "run-guest", "vm_name": "vm-guest",
		"machine_id": "machine", "instance_id": "instance", "guest_token": "token", "epoch": 1,
		"podman": "/usr/bin/podman", "agent": "build", "model": "m", "message": "x",
		"gate_command": []string{"true"},
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(root, "guest.json")
	if err := os.WriteFile(cfgPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	stdinR, stdinW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = stdinW.Close(); _ = stdinR.Close() }()
	stdoutR, stdoutW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = stdoutR.Close(); _ = stdoutW.Close() }()
	// Drain the one request the controller writes; the host never answers.
	go func() { _, _ = io.Copy(io.Discard, stdoutR) }()
	child := exec.Command(os.Args[0], "-test.run=^TestGuestMainSignalHelper$")
	child.Env = append(os.Environ(), "VIBE_GUEST_SIGNAL_HELPER=1", "VIBE_GUEST_CONFIG="+cfgPath)
	child.Stdin, child.Stdout, child.Stderr = stdinR, stdoutW, io.Discard
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond) // the controller is now blocked reading
	start := time.Now()
	if err := child.Process.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{}, 1)
	go func() { _ = child.Wait(); close(done) }()
	select {
	case <-done:
		if elapsed := time.Since(start); elapsed > 2*time.Second {
			t.Fatalf("controller exit took %s", elapsed)
		}
	case <-time.After(3 * time.Second):
		_ = child.Process.Kill()
		t.Fatal("controller did not exit on interrupt")
	}
}
