package live_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestH1IsolatedRoles attests H.1 from a completed live run. The trusted
// launcher logs one sandbox line per verified container (role and bind mode);
// the script adds the run verdict and the unrevoked-grant count from the durable
// journal. Opt-in via VIBE_H1_EVIDENCE.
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
	for _, want := range []regexp.Regexp{
		*regexp.MustCompile(` sandbox: role=plan intent=\S+ bind=ro container=\S+`),
		*regexp.MustCompile(` sandbox: role=review intent=\S+ bind=ro container=\S+`),
		*regexp.MustCompile(` sandbox: role=worker intent=\S+ bind=rw container=\S+`),
	} {
		if !want.MatchString(log) {
			t.Fatalf("missing attestation %s", want.String())
		}
	}
	if !strings.Contains(log, "grants_unrevoked=0") {
		t.Fatal("a provider grant remained active")
	}
}
