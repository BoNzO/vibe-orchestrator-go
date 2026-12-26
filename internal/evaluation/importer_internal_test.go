package evaluation

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func testImportSource(t *testing.T, cases []ImportCase) (string, string) {
	t.Helper()
	dir := t.TempDir()
	cat := `{"events":[{"id":"E-1","primary_family":"transport","evidence_refs":["docs/en/evidence.md"],"evidence_sha256":{"docs/en/evidence.md":"` + strings.Repeat("a", 64) + `"}}]}`
	catalog := filepath.Join(dir, "catalog.json")
	writeTestFile(t, catalog, cat)
	src := ImportSource{SchemaVersion: 1, CorpusVersion: "test-v1", Cases: cases}
	raw, err := json.Marshal(src)
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(dir, "source.json")
	writeTestFile(t, source, string(raw))
	return source, catalog
}

func validImportCase(id string) ImportCase {
	return ImportCase{
		ID: id, Split: SplitDev, Weight: WeightMedium, Family: "transport",
		Kind: "decision", SourceEvent: "E-1", Synthetic: true,
		Transformation: "normalized synthetic test case",
		Transcript:     []Event{{Type: "provider", Code: "reset_mid_stream", Status: "unknown"}},
		Expect:         Expect{Verdict: "unknown_no_replay"},
	}
}

func TestFailureImporterPreviewSanitizedDeterministic(t *testing.T) {
	source, catalog := testImportSource(t, []ImportCase{validImportCase("case-one"), validImportCase("case-two")})
	before, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "out")
	preview, err := PreviewImport(source, catalog)
	if err != nil {
		t.Fatal(err)
	}
	if preview.CaseCount != 2 || len(preview.Cases) != 2 {
		t.Fatalf("preview = %+v", preview)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("preview created output directory")
	}
	r1, err := Import(source, catalog, filepath.Join(out, "a"))
	if err != nil {
		t.Fatal(err)
	}
	r2, err := Import(source, catalog, filepath.Join(out, "b"))
	if err != nil {
		t.Fatal(err)
	}
	if len(r1) != 2 || len(r2) != 2 {
		t.Fatalf("records = %d/%d", len(r1), len(r2))
	}
	for i := range r1 {
		if r1[i].ID != r2[i].ID || r1[i].CaseSHA256 != r2[i].CaseSHA256 || r1[i].TranscriptSHA256 != r2[i].TranscriptSHA256 {
			t.Fatalf("non-deterministic import: %+v %+v", r1[i], r2[i])
		}
		for _, name := range []string{"case.json", "transcript.jsonl", "provenance.json", "expected.json"} {
			if r1[i].FilesSHA256[name] == "" {
				t.Fatalf("manifest missing %s for %s", name, r1[i].ID)
			}
		}
		dir1 := filepath.Join(out, "a", r1[i].Dir)
		dir2 := filepath.Join(out, "b", r2[i].Dir)
		for _, name := range []string{"case.json", "transcript.jsonl", "provenance.json", "expected.json"} {
			a, _ := os.ReadFile(filepath.Join(dir1, name))
			b, _ := os.ReadFile(filepath.Join(dir2, name))
			if string(a) != string(b) {
				t.Fatalf("%s differs between deterministic imports", name)
			}
			if name == "provenance.json" {
				var p Provenance
				if err := json.Unmarshal(a, &p); err != nil {
					t.Fatal(err)
				}
				sum := sha256.Sum256([]byte(`{"events":[{"id":"E-1","primary_family":"transport","evidence_refs":["docs/en/evidence.md"],"evidence_sha256":{"docs/en/evidence.md":"` + strings.Repeat("a", 64) + `"}}]}`))
				if p.CatalogSHA256 != hex.EncodeToString(sum[:]) || len(p.SourceRefs) != 1 || p.SourceSHA256["docs/en/evidence.md"] == "" {
					t.Fatalf("provenance incomplete: %+v", p)
				}
			}
		}
	}
	after, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("importer modified read-only source")
	}
}

func TestFailureImporterRejectsUnsafeAndInvalidSources(t *testing.T) {
	bad := []struct {
		name string
		mut  func(*ImportCase)
	}{
		{"secret", func(c *ImportCase) { c.Transformation = "Authorization: Bearer abcdefghijklmnop" }},
		{"protected", func(c *ImportCase) { c.Transformation = "references m5_protected rubric.json" }},
		{"absolute", func(c *ImportCase) { c.Transformation = "\x2fUsers\x2fexample/private/file" }},
		{"family_mismatch", func(c *ImportCase) { c.SourceEvent = "E-missing" }},
		{"synthetic_missing", func(c *ImportCase) { c.Synthetic = false }},
		{"bad_kind", func(c *ImportCase) { c.Kind = "unknown-kind" }},
		{"bad_scenario", func(c *ImportCase) { c.Kind = "artifact"; c.Scenario = "arbitrary-command" }},
		{"empty_transcript", func(c *ImportCase) { c.Transcript = nil }},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			c := validImportCase("bad-case")
			tc.mut(&c)
			source, catalog := testImportSource(t, []ImportCase{c})
			if _, err := PreviewImport(source, catalog); err == nil {
				t.Fatalf("unsafe source accepted: %+v", c)
			}
		})
	}
	// Duplicate ids and unknown fields must be rejected.
	source, catalog := testImportSource(t, []ImportCase{validImportCase("dup-case"), validImportCase("dup-case")})
	if _, err := PreviewImport(source, catalog); err == nil {
		t.Fatal("duplicate id accepted")
	}
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "catalog.json"), `{"events":[]}`)
	writeTestFile(t, filepath.Join(dir, "source.json"), `{"schema_version":1,"corpus_version":"x","cases":[],"unexpected":true}`)
	if _, err := PreviewImport(filepath.Join(dir, "source.json"), filepath.Join(dir, "catalog.json")); err == nil {
		t.Fatal("unknown source field accepted")
	}
}

func TestCaseFileManifestCoverageRejectsExtraAndMissing(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "case.json"), `{"id":"c"}`)
	writeTestFile(t, filepath.Join(dir, "transcript.jsonl"), `{"type":"text"}`+"\n")
	cSum, _ := fileDigest(filepath.Join(dir, "case.json"))
	tSum, _ := fileDigest(filepath.Join(dir, "transcript.jsonl"))
	files := map[string]string{"case.json": cSum, "transcript.jsonl": tSum}
	if err := verifyCaseFiles(dir, files); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(dir, "unlisted.txt"), "extra")
	if err := verifyCaseFiles(dir, files); err == nil {
		t.Fatal("unlisted file accepted")
	}
	_ = os.Remove(filepath.Join(dir, "unlisted.txt"))
	_ = os.Remove(filepath.Join(dir, "transcript.jsonl"))
	if err := verifyCaseFiles(dir, files); err == nil {
		t.Fatal("missing file accepted")
	}
}

func TestWriteReportWritesBothArtifacts(t *testing.T) {
	dir := t.TempDir()
	report := Report{CorpusVersion: "test", OK: true, Total: 1, Passed: 1, Dev: 1, ProviderCalls: 0}
	jsonPath := filepath.Join(dir, "report.json")
	mdPath := filepath.Join(dir, "report.md")
	if err := WriteReport(report, jsonPath, mdPath); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	var got Report
	if err := json.Unmarshal(raw, &got); err != nil || got.Total != 1 || !got.OK {
		t.Fatalf("json report = %+v err=%v", got, err)
	}
	md, err := os.ReadFile(mdPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(md), "# M5 hermetic evaluation report") || !strings.Contains(string(md), "Provider calls: 0") {
		t.Fatalf("markdown report = %s", md)
	}
	if err := WriteReport(report, filepath.Join(dir, "nested", "only.json"), ""); err != nil {
		t.Fatal(err)
	}
}
