package discovery

import "testing"

// Host and guest describe the same stages tree with different roots; the
// ledger must match them by the identity below /stages/.
func TestCanonicalPathKeyIsViewIndependent(t *testing.T) {
	host := "/private/tmp/fx/upload/stages/abc123"
	guest := "/fence/stages/abc123"
	if canonicalPathKey(host) != canonicalPathKey(guest) {
		t.Fatalf("prefix leaked: %q vs %q", canonicalPathKey(host), canonicalPathKey(guest))
	}
	if got := canonicalPathKey("/fence/stages/.outputs/abc123.jsonl"); got != ".outputs/abc123.jsonl" {
		t.Fatalf("output key: %q", got)
	}
	if got := canonicalPathKey("refs/vibe/checkpoints/run/intent"); got != "refs/vibe/checkpoints/run/intent" {
		t.Fatalf("non-path resource changed: %q", got)
	}
	if got := canonicalPathKey("/fence/.."); got != "/fence/.." {
		t.Fatalf("relative escape must not be normalized into a key: %q", got)
	}
}
