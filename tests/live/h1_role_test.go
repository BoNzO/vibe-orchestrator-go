package live_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestH1IsolatedRoles attests H.1 from a completed live run. It is opt-in:
// set VIBE_H1_EVIDENCE to the run's evidence directory (written by
// scripts/phase-b/run-live-fixture.sh). Hermetic runs skip it.
func TestH1IsolatedRoles(t *testing.T) {
	dir := os.Getenv("VIBE_H1_EVIDENCE")
	if dir == "" {
		t.Skip("VIBE_H1_EVIDENCE not set")
	}
	raw, err := os.ReadFile(filepath.Join(dir, "verify.log"))
	if err != nil {
		t.Fatalf("H.1 evidence unreadable: %v", err)
	}
	log := string(raw)
	for _, want := range []string{
		"io.vibe.role=plan", "io.vibe.role=review",
		"rw=false", "revoked", "completed",
	} {
		if !strings.Contains(strings.ToLower(log), want) {
			t.Fatalf("H.1 evidence missing %q", want)
		}
	}
	if strings.Contains(log, "VIBE_GUEST_TOKEN=") {
		t.Fatal("H.1 evidence leaks the guest token")
	}
}
