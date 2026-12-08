package live_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestH1IsolatedRoles attests H.1 from a completed live run. The script writes
// attestations.txt while the VM is alive: per-container role label, the
// workspace bind mode and whether the ephemeral provider config leaked into
// the container environment. Opt-in via VIBE_H1_EVIDENCE.
func TestH1IsolatedRoles(t *testing.T) {
	dir := os.Getenv("VIBE_H1_EVIDENCE")
	if dir == "" {
		t.Skip("VIBE_H1_EVIDENCE not set")
	}
	raw, err := os.ReadFile(filepath.Join(dir, "attestations.txt"))
	if err != nil {
		t.Fatalf("H.1 attestations unreadable: %v", err)
	}
	log := string(raw)
	if !strings.Contains(log, "run=completed") {
		t.Fatal("run did not complete")
	}
	plan := regexp.MustCompile(`(?m)^container=\S+ role=plan rw=false envleak=0$`)
	review := regexp.MustCompile(`(?m)^container=\S+ role=review rw=false envleak=0$`)
	worker := regexp.MustCompile(`(?m)^container=\S+ role=worker rw=true envleak=0$`)
	if !plan.MatchString(log) {
		t.Fatal("no read-only planner bind attested")
	}
	if !review.MatchString(log) {
		t.Fatal("no read-only reviewer bind attested")
	}
	if !worker.MatchString(log) {
		t.Fatal("no writable worker bind attested")
	}
	if strings.Contains(log, "envleak=1") {
		t.Fatal("ephemeral provider config leaked into a container")
	}
}
