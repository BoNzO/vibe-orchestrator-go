package live_test

import (
	"os"
	"path/filepath"
	"testing"
)

// Read-only guard over campaign evidence cards: every card committed
// under docs/en/evidence/ must parse, and a PASS must carry the fields an
// independent reviewer needs. No production behavior depends on it.
func TestCommittedEvidenceCardsParse(t *testing.T) {
	t.Parallel()
	dir := filepath.Join("..", "..", "docs", "en", "evidence")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			t.Skip("no evidence cards committed")
		}
		t.Fatal(err)
	}
	seen := 0
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".yaml" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ParseEvidenceCard(raw); err != nil {
			t.Errorf("%s: %v", e.Name(), err)
		}
		seen++
	}
	if seen == 0 {
		t.Skip("no evidence cards committed")
	}
}
