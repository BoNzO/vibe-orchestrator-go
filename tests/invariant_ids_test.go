package contract_test

import (
	"path/filepath"
	"testing"
)

func TestInvariantIDsAreUnique(t *testing.T) {
	root := repoRoot(t)
	for _, language := range []string{"en", "it"} {
		t.Run(language, func(t *testing.T) {
			rows, _ := parseInvariants(t, filepath.Join(root, "docs", language, "INVARIANTS.md"))
			seen := make(map[string]bool)
			for _, row := range rows {
				if seen[row.ID] {
					t.Errorf("duplicate invariant ID %s", row.ID)
				}
				seen[row.ID] = true
			}
		})
	}
}
