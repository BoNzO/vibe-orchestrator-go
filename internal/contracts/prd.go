package contracts

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"sort"
)

// prdRequirementPattern matches stable requirement IDs such as FR-01 or
// NFR-12 in Markdown tables and headings.
var prdRequirementPattern = regexp.MustCompile(`\b([A-Z]{2,}-[0-9]{2,})\b`)

// ExtractRequirementIDs returns the sorted unique requirement IDs found in
// a PRD snapshot. IDs are the canonical requirement set: plans must cover
// exactly these, no more and no less.
func ExtractRequirementIDs(markdown string) []string {
	seen := map[string]bool{}
	for _, m := range prdRequirementPattern.FindAllStringSubmatch(markdown, -1) {
		seen[m[1]] = true
	}
	ids := make([]string, 0, len(seen))
	for id := range seen {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// SnapshotHash returns the SHA-256 hex digest of a PRD snapshot,
// stored on the run for immutability checks.
func SnapshotHash(markdown string) string {
	sum := sha256.Sum256([]byte(markdown))
	return hex.EncodeToString(sum[:])
}
