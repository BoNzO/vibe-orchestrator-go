package evals_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// F0/T01–T02: the failure catalog is machine-readable, references its
// evidence with matching digests, covers the twelve taxonomy families, and
// keeps its derived counts consistent with the event list.
func TestFailureCatalogIntegrity(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(corpusRoot, "failures", "catalog.json"))
	if err != nil {
		t.Fatal(err)
	}
	var catalog struct {
		SchemaVersion int `json:"schema_version"`
		Sources       []struct {
			Ref    string `json:"ref"`
			SHA256 string `json:"sha256"`
		} `json:"sources"`
		Families []struct {
			ID string `json:"id"`
		} `json:"families"`
		Campaigns []struct {
			ID            string `json:"id"`
			SlotsExecuted int    `json:"slots_executed"`
			SlotsPending  int    `json:"slots_pending"`
			Calls         int    `json:"calls"`
			Observed      int    `json:"observed"`
			Unknown       int    `json:"unknown"`
		} `json:"campaigns"`
		Events []struct {
			ID                 string            `json:"id"`
			PrimaryFamily      string            `json:"primary_family"`
			Fingerprint        string            `json:"fingerprint"`
			EvidenceRefs       []string          `json:"evidence_refs"`
			EvidenceSHA256     map[string]string `json:"evidence_sha256"`
			RecurrenceAfterFix bool              `json:"recurrence_after_fix"`
		} `json:"events"`
		Taxonomy struct {
			Denominators struct {
				ProviderCalls int      `json:"provider_calls"`
				ObservedCalls int      `json:"observed_calls"`
				UnknownCalls  int      `json:"unknown_calls"`
				UnknownRate   *float64 `json:"unknown_call_rate"`
			} `json:"denominators"`
			ByFamilyPrimary map[string]int `json:"by_family_primary"`
			Unique          int            `json:"unique_fingerprints"`
		} `json:"taxonomy"`
		Gaps []struct {
			ID     string `json:"id"`
			Family string `json:"family"`
			Needed string `json:"needed_task"`
		} `json:"gaps"`
	}
	if err := json.Unmarshal(raw, &catalog); err != nil {
		t.Fatal(err)
	}
	if catalog.SchemaVersion != 1 {
		t.Fatalf("schema_version = %d", catalog.SchemaVersion)
	}
	wantFamilies := []string{
		"contract_observable", "api_semantics", "compatibility", "plan_scope",
		"stale_tests", "generated_tests", "fixtures", "model_limits",
		"transport", "runtime", "accounting", "review",
	}
	gotFamilies := map[string]bool{}
	for _, f := range catalog.Families {
		gotFamilies[f.ID] = true
	}
	for _, want := range wantFamilies {
		if !gotFamilies[want] {
			t.Fatalf("missing family %q", want)
		}
	}
	sources := map[string]string{}
	for _, s := range catalog.Sources {
		if strings.HasPrefix(s.Ref, "/") {
			t.Fatalf("source exposes absolute path: %s", s.Ref)
		}
		sources[s.Ref] = s.SHA256
	}
	for ref, want := range sources {
		var doc []byte
		switch {
		case strings.HasPrefix(ref, "docs/en/"):
			doc, err = os.ReadFile(filepath.Join("..", "..", ref))
		case strings.HasPrefix(ref, "git:"):
			doc, err = readArchivedFailureSource(ref)
		default:
			continue // External, hashed campaign artifacts are not in the repository.
		}
		if err != nil {
			t.Fatalf("source %s: %v", ref, err)
		}
		sum := sha256.Sum256(doc)
		if got := hex.EncodeToString(sum[:]); got != want {
			t.Fatalf("source digest %s = %s, catalog %s", ref, got, want)
		}
	}
	campaigns := map[string]bool{}
	totalCalls, totalObserved, totalUnknown := 0, 0, 0
	for _, c := range catalog.Campaigns {
		if c.ID == "" || campaigns[c.ID] {
			t.Fatalf("invalid/duplicate campaign %q", c.ID)
		}
		campaigns[c.ID] = true
		totalCalls += c.Calls
		totalObserved += c.Observed
		totalUnknown += c.Unknown
		if c.Observed+c.Unknown != c.Calls {
			t.Fatalf("campaign %s calls=%d observed=%d unknown=%d", c.ID, c.Calls, c.Observed, c.Unknown)
		}
	}
	if totalCalls != catalog.Taxonomy.Denominators.ProviderCalls ||
		totalObserved != catalog.Taxonomy.Denominators.ObservedCalls ||
		totalUnknown != catalog.Taxonomy.Denominators.UnknownCalls {
		t.Fatalf("denominator mismatch: calls=%d/%d observed=%d/%d unknown=%d/%d",
			totalCalls, catalog.Taxonomy.Denominators.ProviderCalls,
			totalObserved, catalog.Taxonomy.Denominators.ObservedCalls,
			totalUnknown, catalog.Taxonomy.Denominators.UnknownCalls)
	}
	seen := map[string]bool{}
	fp := map[string]bool{}
	byFamily := map[string]int{}
	for _, e := range catalog.Events {
		if e.ID == "" || seen[e.ID] {
			t.Fatalf("invalid/duplicate event id %q", e.ID)
		}
		seen[e.ID] = true
		fp[e.Fingerprint] = true
		if !gotFamilies[e.PrimaryFamily] {
			t.Fatalf("event %s has unknown family %q", e.ID, e.PrimaryFamily)
		}
		byFamily[e.PrimaryFamily]++
		if len(e.EvidenceRefs) == 0 {
			t.Fatalf("event %s has no evidence", e.ID)
		}
		for _, ref := range e.EvidenceRefs {
			want, ok := sources[ref]
			if !ok {
				t.Fatalf("event %s references unknown source %q", e.ID, ref)
			}
			if e.EvidenceSHA256[ref] != want {
				t.Fatalf("event %s evidence digest mismatch for %s", e.ID, ref)
			}
		}
	}
	if len(fp) != catalog.Taxonomy.Unique {
		t.Fatalf("unique fingerprints = %d, taxonomy %d", len(fp), catalog.Taxonomy.Unique)
	}
	for fam, n := range byFamily {
		if catalog.Taxonomy.ByFamilyPrimary[fam] != n {
			t.Fatalf("family %s count = %d, taxonomy %d", fam, n, catalog.Taxonomy.ByFamilyPrimary[fam])
		}
	}
	for _, g := range catalog.Gaps {
		if g.ID == "" || g.Family == "" || g.Needed == "" {
			t.Fatalf("incomplete gap %+v", g)
		}
	}
	docs, err := os.ReadFile(filepath.Join("..", "..", "docs", "en", "M5-FAILURE-CATALOG.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"T01", "T02", "Cause → evidence → test → gap matrix", "R56–R69"} {
		if !strings.Contains(string(docs), want) {
			t.Fatalf("failure catalog doc missing %q", want)
		}
	}
}

// readArchivedFailureSource reads the original bytes from the same immutable
// tree used by the archive integrity test, without fetching or using local
// copies outside the repository.
func readArchivedFailureSource(ref string) ([]byte, error) {
	root := filepath.Join("..", "..")
	raw, err := os.ReadFile(filepath.Join(root, "docs", "history", "REVISION"))
	if err != nil {
		return nil, err
	}
	revision, path, ok := strings.Cut(strings.TrimPrefix(ref, "git:"), ":")
	decoded, decodeErr := hex.DecodeString(revision)
	if !ok || decodeErr != nil || len(decoded) != 20 || revision != strings.TrimSpace(string(raw)) ||
		!strings.HasPrefix(path, "docs/en/") || !filepath.IsLocal(path) || filepath.ToSlash(filepath.Clean(path)) != path {
		return nil, fmt.Errorf("invalid archived evidence reference %q", ref)
	}
	return exec.Command("git", "-C", root, "show", revision+":"+path).Output()
}
