package evaluation

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// ImportSource is the sanitized, deterministic input for the offline failure
// case importer. It contains reconstructed normalized cases, never raw
// provider payloads, protected rubric data or credentials.
type ImportSource struct {
	SchemaVersion int          `json:"schema_version"`
	CorpusVersion string       `json:"corpus_version"`
	Cases         []ImportCase `json:"cases"`
}

type ImportCase struct {
	ID             string         `json:"id"`
	Split          string         `json:"split"`
	Weight         string         `json:"weight"`
	Family         string         `json:"family"`
	Kind           string         `json:"kind"`
	Scenario       string         `json:"scenario,omitempty"`
	Variant        string         `json:"variant,omitempty"`
	SourceEvent    string         `json:"source_event,omitempty"`
	Synthetic      bool           `json:"synthetic"`
	Transformation string         `json:"transformation"`
	Artifact       map[string]any `json:"artifact,omitempty"`
	Transcript     []Event        `json:"transcript"`
	Expect         Expect         `json:"expect"`
}

type Provenance struct {
	CaseID         string            `json:"case_id"`
	Split          string            `json:"split"`
	Family         string            `json:"family"`
	SourceEvent    string            `json:"source_event,omitempty"`
	SourceRefs     []string          `json:"source_refs,omitempty"`
	SourceSHA256   map[string]string `json:"source_sha256,omitempty"`
	CatalogSHA256  string            `json:"catalog_sha256"`
	Synthetic      bool              `json:"synthetic"`
	Transformation string            `json:"transformation"`
}

type ImportPreview struct {
	SchemaVersion int                  `json:"schema_version"`
	CorpusVersion string               `json:"corpus_version"`
	CatalogSHA256 string               `json:"catalog_sha256"`
	CaseCount     int                  `json:"case_count"`
	Cases         []ImportPreviewEntry `json:"cases"`
}

type ImportPreviewEntry struct {
	ID             string   `json:"id"`
	Split          string   `json:"split"`
	Weight         string   `json:"weight"`
	Family         string   `json:"family"`
	Kind           string   `json:"kind"`
	Scenario       string   `json:"scenario,omitempty"`
	Variant        string   `json:"variant,omitempty"`
	SourceEvent    string   `json:"source_event,omitempty"`
	Synthetic      bool     `json:"synthetic"`
	Transformation string   `json:"transformation"`
	Files          []string `json:"files"`
}

type catalogDocument struct {
	Events []struct {
		ID             string            `json:"id"`
		PrimaryFamily  string            `json:"primary_family"`
		EvidenceRefs   []string          `json:"evidence_refs"`
		EvidenceSHA256 map[string]string `json:"evidence_sha256"`
	} `json:"events"`
}

var (
	importIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{2,80}$`)
	secretPatterns  = []*regexp.Regexp{
		regexp.MustCompile(`(?i)bearer\s+[a-z0-9._-]{12,}`),
		regexp.MustCompile(`(?i)\bsk-[a-z0-9]{12,}`),
		regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`),
		regexp.MustCompile(`(?i)(api[_-]?key|password|secret|token)\s*[:=]\s*["']?[a-z0-9._-]{8,}`),
	}
	forbiddenImportPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)m5[-_]protected|testm5protected|rubric\.json`),
		regexp.MustCompile(`\x2fUsers\x2f|\x2fhome\x2f|\x2fprivate\x2f|\x2fvar\x2ffolders\x2f`),
	}
	allowedFamilies = map[string]bool{
		"contract_observable": true, "api_semantics": true, "compatibility": true,
		"plan_scope": true, "stale_tests": true, "generated_tests": true,
		"fixtures": true, "model_limits": true, "transport": true,
		"runtime": true, "accounting": true, "review": true,
	}
	allowedArtifactScenarios = map[string]bool{
		"path_resolution": true, "diagnostic_literal": true, "legacy_caller": true,
		"plan_scope": true, "stale_tests": true, "cli_router": true,
		"sqlite_fixture": true, "staged_plan": true, "provider_state": true,
		"runtime_cleanup": true, "accounting": true, "review_scope": true,
	}
)

func fileDigest(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func loadImportSource(sourcePath, catalogPath string) (ImportSource, catalogDocument, string, error) {
	var src ImportSource
	raw, err := os.ReadFile(sourcePath)
	if err != nil {
		return src, catalogDocument{}, "", err
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&src); err != nil {
		return src, catalogDocument{}, "", fmt.Errorf("import source schema: %w", err)
	}
	var cat catalogDocument
	catRaw, err := os.ReadFile(catalogPath)
	if err != nil {
		return src, cat, "", fmt.Errorf("failure catalog: %w", err)
	}
	if err := json.Unmarshal(catRaw, &cat); err != nil {
		return src, cat, "", fmt.Errorf("failure catalog: %w", err)
	}
	catSum := sha256.Sum256(catRaw)
	return src, cat, hex.EncodeToString(catSum[:]), nil
}

// PreviewImport validates a sanitized source and returns the deterministic
// transformation preview without writing anything.
func PreviewImport(sourcePath, catalogPath string) (ImportPreview, error) {
	src, cat, catSHA, err := loadImportSource(sourcePath, catalogPath)
	if err != nil {
		return ImportPreview{}, err
	}
	if src.SchemaVersion != 1 || strings.TrimSpace(src.CorpusVersion) == "" {
		return ImportPreview{}, fmt.Errorf("import source: schema_version 1 and corpus_version required")
	}
	if len(src.Cases) == 0 || len(src.Cases) > 250 {
		return ImportPreview{}, fmt.Errorf("import source: 1..250 cases required")
	}
	catEvents := map[string]catalogDocument{}
	_ = catEvents
	eventByID := map[string]int{}
	for i := range cat.Events {
		eventByID[cat.Events[i].ID] = i
	}
	seen := map[string]bool{}
	out := ImportPreview{SchemaVersion: 1, CorpusVersion: src.CorpusVersion, CatalogSHA256: catSHA}
	for _, c := range src.Cases {
		if !importIDPattern.MatchString(c.ID) || seen[c.ID] {
			return ImportPreview{}, fmt.Errorf("import source: invalid or duplicate id %q", c.ID)
		}
		seen[c.ID] = true
		if c.Split != SplitDev && c.Split != SplitHeldout {
			return ImportPreview{}, fmt.Errorf("case %q: invalid split %q", c.ID, c.Split)
		}
		if c.Weight != WeightLow && c.Weight != WeightMedium && c.Weight != WeightCritical {
			return ImportPreview{}, fmt.Errorf("case %q: invalid weight %q", c.ID, c.Weight)
		}
		if !allowedFamilies[c.Family] {
			return ImportPreview{}, fmt.Errorf("case %q: invalid family %q", c.ID, c.Family)
		}
		if c.Kind != "transcript" && c.Kind != "decision" && c.Kind != "artifact" && c.Kind != "lifecycle" {
			return ImportPreview{}, fmt.Errorf("case %q: invalid kind %q", c.ID, c.Kind)
		}
		if c.Kind == "artifact" && (!allowedArtifactScenarios[c.Scenario] || len(c.Artifact) == 0) {
			return ImportPreview{}, fmt.Errorf("case %q: invalid artifact scenario or missing artifact fixture", c.ID)
		}
		if c.Kind != "artifact" && len(c.Artifact) != 0 {
			return ImportPreview{}, fmt.Errorf("case %q: artifact fixture on non-artifact case", c.ID)
		}
		if len(c.Transcript) == 0 {
			return ImportPreview{}, fmt.Errorf("case %q: empty transcript", c.ID)
		}
		for _, e := range c.Transcript {
			if strings.TrimSpace(e.Type) == "" {
				return ImportPreview{}, fmt.Errorf("case %q: transcript event without type", c.ID)
			}
		}
		if !c.Synthetic || strings.TrimSpace(c.Transformation) == "" {
			return ImportPreview{}, fmt.Errorf("case %q: synthetic=true and non-empty transformation are required", c.ID)
		}
		if c.SourceEvent != "" {
			idx, ok := eventByID[c.SourceEvent]
			if !ok {
				return ImportPreview{}, fmt.Errorf("case %q: unknown source_event %q", c.ID, c.SourceEvent)
			}
			if cat.Events[idx].PrimaryFamily != c.Family {
				return ImportPreview{}, fmt.Errorf("case %q: source_event family %q differs from %q", c.ID, cat.Events[idx].PrimaryFamily, c.Family)
			}
		}
		// Scan all verbatim strings for secrets, protected-rubric references and
		// absolute home/temp paths.
		var walk func(any) error
		walk = func(v any) error {
			switch t := v.(type) {
			case string:
				for _, re := range secretPatterns {
					if re.MatchString(t) {
						return fmt.Errorf("case %q: secret-like content rejected", c.ID)
					}
				}
				for _, re := range forbiddenImportPatterns {
					if re.MatchString(t) {
						return fmt.Errorf("case %q: protected/absolute content rejected", c.ID)
					}
				}
			case []Event:
				for _, x := range t {
					if err := walk(x); err != nil {
						return err
					}
				}
			case map[string]any:
				for _, x := range t {
					if err := walk(x); err != nil {
						return err
					}
				}
			case []any:
				for _, x := range t {
					if err := walk(x); err != nil {
						return err
					}
				}
			}
			return nil
		}
		if err := walk(c.Transcript); err != nil {
			return ImportPreview{}, err
		}
		if err := walk(c.Artifact); err != nil {
			return ImportPreview{}, err
		}
		rawCase, err := json.Marshal(c)
		if err != nil {
			return ImportPreview{}, err
		}
		for _, re := range secretPatterns {
			if re.MatchString(string(rawCase)) {
				return ImportPreview{}, fmt.Errorf("case %q: secret-like content rejected", c.ID)
			}
		}
		for _, re := range forbiddenImportPatterns {
			if re.MatchString(string(rawCase)) {
				return ImportPreview{}, fmt.Errorf("case %q: protected/absolute content rejected", c.ID)
			}
		}
		out.Cases = append(out.Cases, ImportPreviewEntry{
			ID: c.ID, Split: c.Split, Weight: c.Weight, Family: c.Family, Kind: c.Kind,
			Scenario: c.Scenario, Variant: c.Variant, SourceEvent: c.SourceEvent,
			Synthetic: c.Synthetic, Transformation: c.Transformation,
			Files: []string{"case.json", "transcript.jsonl", "provenance.json", "expected.json"},
		})
	}
	out.CaseCount = len(out.Cases)
	return out, nil
}

// Import writes sanitized deterministic cases and returns manifest records.
// It refuses to overwrite an existing case directory or any invalid source.
func Import(sourcePath, catalogPath, outDir string) ([]CaseRecord, error) {
	preview, err := PreviewImport(sourcePath, catalogPath)
	if err != nil {
		return nil, err
	}
	src, cat, catSHA, err := loadImportSource(sourcePath, catalogPath)
	if err != nil {
		return nil, err
	}
	if src.CorpusVersion != preview.CorpusVersion {
		return nil, fmt.Errorf("import source changed during import")
	}
	eventByID := map[string]int{}
	for i := range cat.Events {
		eventByID[cat.Events[i].ID] = i
	}
	var records []CaseRecord
	for _, c := range src.Cases {
		dir := filepath.Join(outDir, c.Split, c.ID)
		if _, err := os.Stat(dir); err == nil {
			return nil, fmt.Errorf("case %q: destination already exists: %s", c.ID, dir)
		} else if !os.IsNotExist(err) {
			return nil, err
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
		prov := Provenance{
			CaseID: c.ID, Split: c.Split, Family: c.Family, SourceEvent: c.SourceEvent,
			CatalogSHA256: catSHA, Synthetic: c.Synthetic, Transformation: c.Transformation,
		}
		if c.SourceEvent != "" {
			ev := cat.Events[eventByID[c.SourceEvent]]
			prov.SourceRefs = append([]string(nil), ev.EvidenceRefs...)
			prov.SourceSHA256 = map[string]string{}
			for k, v := range ev.EvidenceSHA256 {
				prov.SourceSHA256[k] = v
			}
		}
		if err := writeImportCase(dir, c, prov); err != nil {
			return nil, err
		}
		files := map[string]string{}
		for _, name := range []string{"case.json", "transcript.jsonl", "provenance.json", "expected.json"} {
			d, err := fileDigest(filepath.Join(dir, name))
			if err != nil {
				return nil, err
			}
			files[name] = d
		}
		records = append(records, CaseRecord{
			ID: c.ID, Split: c.Split, Weight: c.Weight, Dir: filepath.ToSlash(filepath.Join(c.Split, c.ID)),
			CaseSHA256: files["case.json"], TranscriptSHA256: files["transcript.jsonl"], FilesSHA256: files,
		})
	}
	sort.Slice(records, func(i, j int) bool { return records[i].ID < records[j].ID })
	return records, nil
}

func writeImportCase(dir string, c ImportCase, prov Provenance) error {
	caseDef := Case{ID: c.ID, Split: c.Split, Weight: c.Weight, Family: c.Family,
		Kind: c.Kind, Scenario: c.Scenario, Variant: c.Variant, Artifact: c.Artifact, Transcript: "transcript.jsonl", Expect: c.Expect}
	caseRaw, err := json.MarshalIndent(caseDef, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "case.json"), append(caseRaw, '\n'), 0o644); err != nil {
		return err
	}
	var trans []byte
	for _, e := range c.Transcript {
		line, err := json.Marshal(e)
		if err != nil {
			return err
		}
		trans = append(trans, line...)
		trans = append(trans, '\n')
	}
	if err := os.WriteFile(filepath.Join(dir, "transcript.jsonl"), trans, 0o644); err != nil {
		return err
	}
	provRaw, err := json.MarshalIndent(prov, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "provenance.json"), append(provRaw, '\n'), 0o644); err != nil {
		return err
	}
	expectedRaw, err := json.MarshalIndent(map[string]any{"case_id": c.ID, "verdict": c.Expect.Verdict, "expect": c.Expect}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "expected.json"), append(expectedRaw, '\n'), 0o644)
}
