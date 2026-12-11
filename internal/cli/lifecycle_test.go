package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/cli"
)

// I115/I120: lifecycle is the single product entry; guest mode and fixture
// pre-authorization are refused by the dispatcher, and exactly one action is
// required.
func TestLifecycleProductEntryRefusals(t *testing.T) {
	ws := t.TempDir()
	chdir(t, ws)
	writeConfig(t, ws, "/bin/false")
	cfg := filepath.Join(ws, "fixture.json")
	if err := os.WriteFile(cfg, []byte(`{"fixture_pre_authorized":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"lifecycle", "--config", cfg, "--plan"},
		{"lifecycle", "--plan"},
		{"lifecycle", "--config", cfg},
		{"lifecycle", "--config", cfg, "--plan", "--run"},
		{"lifecycle", "--config", cfg, "--guest"},
		{"lifecycle", "--config", cfg, "-guest"},
		{"lifecycle", "--config", cfg, "--guest=true"},
		{"lifecycle", "--config", cfg, "-guest=true"},
		{"lifecycle", "--config", cfg, "--reconcile-network"},
		{"lifecycle", "--config", cfg, "--reconcile-absent-relay"},
		{"lifecycle", "--config", cfg, "--plan", "extra"},
	} {
		code, _, errOut := runCLI(t, args...)
		if code == cli.ExitOK {
			t.Fatalf("%v accepted: %s", args, errOut)
		}
	}
	// A fixture-free config reaches the composition instead of the guard.
	plain := filepath.Join(ws, "plain.json")
	if err := os.WriteFile(plain, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := runCLI(t, "lifecycle", "--config", plain, "--check")
	if code == cli.ExitOK || !strings.Contains(errOut, "bounded budget limits") {
		t.Fatalf("invalid config reached product check: exit=%d err=%q", code, errOut)
	}
}

func TestLifecycleCheckValidatesLayoutWithoutMutation(t *testing.T) {
	ws := t.TempDir()
	chdir(t, ws)
	cfg := filepath.Join(ws, "bounded.json")
	body := `{"max_attempts":1,"max_replans":1,"max_wall_seconds":60,"max_input_tokens":10,"max_output_tokens":10,"max_cost_usd":1,"wall_semantics":"active-v2"}`
	if err := os.WriteFile(cfg, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := runCLI(t, "lifecycle", "--config", cfg, "--check")
	if code == cli.ExitOK || errOut == "" {
		t.Fatalf("invalid layout accepted: exit=%d err=%q", code, errOut)
	}
}
