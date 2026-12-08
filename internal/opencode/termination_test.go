package opencode_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
)

// A timed-out agent must be verified gone, including grandchildren that ignore
// SIGTERM: the runner escalates to SIGKILL on the process group.
func TestTimeoutTerminationIsVerified(t *testing.T) {
	if _, err := os.Stat("/bin/sh"); err != nil {
		t.Skip("requires a POSIX shell")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "agent.sh")
	script := "#!/bin/sh\ntrap '' TERM\nsleep 30 &\nwait\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := opencode.RunConfig{Executable: bin, Agent: "developer", Model: "m", Timeout: 300 * time.Millisecond, MaxOutputBytes: 1 << 20, Message: "wait", Env: []string{"PATH=/usr/bin:/bin"}}
	out, err := opencode.Run(context.Background(), cfg)
	if err == nil || !out.TimedOut {
		t.Fatalf("expected timeout: %v timedout=%v", err, out.TimedOut)
	}
	if !out.TerminationVerified {
		t.Fatal("termination of the process group was not verified")
	}
}
