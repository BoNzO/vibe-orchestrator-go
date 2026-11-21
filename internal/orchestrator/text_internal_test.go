package orchestrator

import "testing"

// truncateRunes must cut on rune boundaries (multibyte text is common in
// agent output) and add the ellipsis only when it actually truncates.
func TestTruncateRunes(t *testing.T) {
	t.Parallel()
	if got := truncateRunes("abc", 5); got != "abc" {
		t.Fatalf("short text must be unchanged: %q", got)
	}
	if got := truncateRunes("abcdef", 3); got != "abc…" {
		t.Fatalf("truncation: %q", got)
	}
	got := truncateRunes("àèìòù", 2)
	if got != "àè…" {
		t.Fatalf("runes must be preserved: %q", got)
	}
	var s string
	for i := 0; i < 10; i++ {
		s += "✓"
	}
	if got := truncateRunes(s, 4); got != "✓✓✓✓…" {
		t.Fatalf("multibyte truncation: %q", got)
	}
}
