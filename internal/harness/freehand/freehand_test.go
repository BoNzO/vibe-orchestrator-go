package freehand_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/harness"
	"github.com/BoNzO/vibe-boilerplate-go/internal/harness/freehand"
)

// I110: credentials travel by env name only, never in argv.
func TestArgvKeepsSecretsOutOfArgv(t *testing.T) {
	t.Parallel()
	req := freehand.Request{Binary: "freehand", Task: "do it", Provider: "openai-chat",
		APIBase: "http://127.0.0.1:8080/v1", APIKeyEnv: "VIBE_RELAY_TOKEN", Model: "m"}
	args, err := req.Argv()
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(args, " ")
	for _, want := range []string{"-p", "do it", "--json", "--provider openai-chat", "--api-base", "--api-key-env VIBE_RELAY_TOKEN"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("argv missing %q: %v", want, args)
		}
	}
	if _, err := (freehand.Request{Binary: "freehand", Task: "x", Provider: "openai-chat"}).Argv(); err == nil {
		t.Fatal("provider without key env accepted")
	}
}

// I110: the adapter maps the exit taxonomy and never claims verified
// termination (only the launcher can observe the process group).
func TestRunMapsExitsAndNeverClaimsVerifiedKill(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	script := filepath.Join(dir, "freehand")
	body := "#!/bin/sh\nprintf '%s\\n' '{\"type\":\"session\",\"schema\":1,\"id\":\"fh-1\"}'\nprintf '%s\\n' '{\"type\":\"result\",\"status\":\"ok\"}'\nexit 0\n"
	if err := os.WriteFile(script, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
	out, err := freehand.Run(context.Background(), freehand.Request{Binary: script, Task: "x", Timeout: 10 * time.Second, Env: []string{"PATH=/usr/bin:/bin"}})
	if err != nil {
		t.Fatal(err)
	}
	if out.ExitClass != harness.ExitOK || out.SessionID != "fh-1" || out.TerminationVerified {
		t.Fatalf("outcome: %+v", out)
	}
	if !out.Usage.Unknown {
		t.Fatal("engine usage must stay a claim")
	}
	bad := filepath.Join(dir, "freehand-bad")
	if err := os.WriteFile(bad, []byte("#!/bin/sh\nexit 2\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := freehand.Run(context.Background(), freehand.Request{Binary: bad, Task: "x", Timeout: 10 * time.Second, Env: []string{"PATH=/usr/bin:/bin"}}); err == nil {
		t.Fatal("start error accepted")
	}
}
