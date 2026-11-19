package contracts

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"sort"
	"strings"
)

// prdRequirementPattern matches stable requirement IDs such as FR-01 or
// NFR-12. The prefix allowlist is deliberate: generic LETTERS-## patterns
// also match technical tokens such as SHA-256 or ISO-8601.
var prdRequirementPattern = regexp.MustCompile(`\b((?:FR|NFR)-[0-9]{2,})\b`)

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

// ExtractRequirements parses Markdown table rows whose first cell is a
// requirement ID and returns the canonical text per ID. Tables are the
// normative form (`| FR-01 | priority | requirement | acceptance |`);
// prose mentions are covered by ExtractRequirementIDs but carry no text.
func ExtractRequirements(markdown string) []Requirement {
	byID := map[string]Requirement{}
	var order []string
	for _, line := range strings.Split(markdown, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "|") {
			continue
		}
		cells := splitTableRow(line)
		if len(cells) == 0 {
			continue
		}
		id := strings.TrimSpace(cells[0])
		if !prdRequirementPattern.MatchString(id) || id != prdRequirementPattern.FindString(id) {
			continue
		}
		if _, ok := byID[id]; !ok {
			order = append(order, id)
		}
		r := Requirement{ID: id}
		if len(cells) >= 3 {
			r.Text = strings.TrimSpace(cells[2])
		}
		if len(cells) >= 4 {
			r.AcceptanceCriteria = strings.TrimSpace(cells[3])
		}
		if r.Text == "" && len(cells) > 1 {
			r.Text = strings.TrimSpace(strings.Join(cells[1:], " / "))
		}
		byID[id] = r
	}
	sort.Strings(order)
	out := make([]Requirement, 0, len(order))
	for _, id := range order {
		out = append(out, byID[id])
	}
	return out
}

// splitTableRow splits a Markdown table row into positional cells. Empty
// cells are preserved (a missing priority must not shift the requirement
// text into the wrong column); only the empty strings produced by the
// leading and trailing pipes are dropped.
func splitTableRow(line string) []string {
	parts := strings.Split(line, "|")
	cells := make([]string, 0, len(parts))
	for i, p := range parts {
		t := strings.TrimSpace(p)
		if t == "" && (i == 0 || i == len(parts)-1) {
			continue
		}
		cells = append(cells, t)
	}
	return cells
}

// SnapshotHash returns the SHA-256 hex digest of a PRD snapshot,
// stored on the run for immutability checks.
func SnapshotHash(markdown string) string {
	sum := sha256.Sum256([]byte(markdown))
	return hex.EncodeToString(sum[:])
}
