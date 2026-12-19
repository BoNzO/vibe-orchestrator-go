//go:build !windows

package contract_test

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestR14PreflightMachinePolicy(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not installed")
	}
	script, err := filepath.Abs(filepath.Join("..", "scripts", "m5", "r14_preflight.py"))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name     string
		machines []map[string]any
		ps       string
		allowed  bool
	}{
		{"default_plus_stopped_r12", []map[string]any{
			{"Name": "podman-machine-default", "Running": false},
			{"Name": "vibe-m5r12-20261218T172000Z", "Running": false},
		}, "", true},
		{"default_only", []map[string]any{{"Name": "podman-machine-default", "Running": false}}, "", true},
		{"r12_running_refused", []map[string]any{
			{"Name": "podman-machine-default", "Running": false},
			{"Name": "vibe-m5r12-20261218T172000Z", "Running": true},
		}, "", false},
		{"unknown_machine_refused", []map[string]any{
			{"Name": "podman-machine-default", "Running": false},
			{"Name": "vibe-unknown", "Running": false},
		}, "", false},
		{"default_running_refused", []map[string]any{{"Name": "podman-machine-default", "Running": true}}, "", false},
		{"r12_process_refused", []map[string]any{
			{"Name": "podman-machine-default", "Running": false},
			{"Name": "vibe-m5r12-20261218T172000Z", "Running": false},
		}, "krunkit --device virtio-blk,path=vibe-m5r12-20261218T172000Z-arm64.raw", false},
		{"default_missing_refused", []map[string]any{
			{"Name": "vibe-m5r12-20261218T172000Z", "Running": false},
		}, "", false},
	}
	for _, c := range cases {
		payload, err := json.Marshal(map[string]any{"machines": c.machines, "ps": c.ps})
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(python, script)
		cmd.Stdin = strings.NewReader(string(payload))
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", c.name, err, out)
		}
		var got struct {
			Allowed bool     `json:"allowed"`
			Errors  []string `json:"errors"`
		}
		if err := json.Unmarshal(out, &got); err != nil {
			t.Fatalf("%s: %v\n%s", c.name, err, out)
		}
		if got.Allowed != c.allowed {
			t.Fatalf("%s: allowed=%v want=%v errors=%v", c.name, got.Allowed, c.allowed, got.Errors)
		}
		if !c.allowed && len(got.Errors) == 0 {
			t.Fatalf("%s: refused without reason", c.name)
		}
	}
}
