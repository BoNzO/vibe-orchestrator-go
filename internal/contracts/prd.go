package contracts

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// prdRequirementPattern matches stable requirement IDs such as FR-01 or
// NFR-12. The prefix allowlist is deliberate: generic LETTERS-## patterns
// also match technical tokens such as SHA-256 or ISO-8601.
var prdRequirementPattern = regexp.MustCompile(`\b((?:FR|NFR)-[0-9]{2,})\b`)

// strayRequirementPattern matches table first cells shaped like a
// requirement ID but outside the canonical scheme. The prefix
// allowlist (fr/nfr/req) is deliberate: a broader `[a-z]+-\d+` would
// also flag delivery cells such as deploy-1 or stage-2 in a table that
// merely mentions an FR, rejecting valid PRDs.
var strayRequirementPattern = regexp.MustCompile(`(?i)^(?:fr|nfr|req)-[0-9]+$`)

func isCanonicalRequirementID(cell string) bool {
	return prdRequirementPattern.MatchString(cell) && cell == prdRequirementPattern.FindString(cell)
}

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
		if !isCanonicalRequirementID(id) {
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

// FindStrayRequirementIDs returns sorted unique table first cells shaped
// like a requirement ID but outside the canonical FR-##/NFR-## scheme
// (REQ-02, fr-01, FR-1), limited to tables that already declare at least
// one canonical ID. A requirements table mixing schemes is almost
// certainly malformed, and silently dropping the row would descope the
// requirement without a trace — while a pure "steps" table with step-##
// rows is left alone. Non-empty means the PRD must be fixed, never
// guessed: callers reject the run before planning.
func FindStrayRequirementIDs(markdown string) []string {
	var tables [][]string
	var current []string
	flush := func() {
		if len(current) > 0 {
			tables = append(tables, append([]string(nil), current...))
			current = nil
		}
	}
	for _, raw := range strings.Split(markdown, "\n") {
		line := strings.TrimSpace(raw)
		if !strings.HasPrefix(line, "|") {
			flush()
			continue
		}
		cells := splitTableRow(line)
		first := ""
		if len(cells) > 0 {
			first = strings.TrimSpace(cells[0])
		}
		current = append(current, first)
	}
	flush()
	var out []string
	seen := map[string]bool{}
	for _, t := range tables {
		hasCanonical := false
		for _, id := range t {
			if isCanonicalRequirementID(id) {
				hasCanonical = true
				break
			}
		}
		if !hasCanonical {
			continue
		}
		for _, id := range t {
			if id == "" || isCanonicalRequirementID(id) || seen[id] {
				continue
			}
			if strayRequirementPattern.MatchString(id) {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	sort.Strings(out)
	return out
}

// CheckRequirementIDs enforces the single ID rule shared by every
// entry point that consumes a PRD (plan, replan, prd check): the
// document must declare at least one canonical FR-##/NFR-## ID, and no
// table row may use a stray scheme. It returns the sorted canonical
// IDs on success so callers never re-extract after validating.
func CheckRequirementIDs(markdown string) ([]string, error) {
	ids := ExtractRequirementIDs(markdown)
	if len(ids) == 0 {
		return nil, fmt.Errorf("PRD has no requirement IDs (expected FR-## style markers)")
	}
	if strays := FindStrayRequirementIDs(markdown); len(strays) > 0 {
		return nil, fmt.Errorf("PRD mixes ID schemes (FR-01 with %s): use FR-## or NFR-## for every requirement row", strings.Join(strays, ", "))
	}
	return ids, nil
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
