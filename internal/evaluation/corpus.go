// Package evaluation is the hermetic regression corpus for agentic
// behavior. It never calls a model and never touches the network: it
// grades recorded normalized transcripts, so a prompt or config change
// is tested against a frozen, versioned dataset before any live run.
package evaluation

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Splits are the only two dataset partitions. Dev cases may be used for
// tuning; held-out cases are only checked before a release.
const (
	SplitDev     = "dev"
	SplitHeldout = "heldout"
)

// Weights map an error to its cost. A critical failure blocks sign-off
// regardless of the average, mirroring the accepted risk posture.
const (
	WeightLow      = "low"
	WeightMedium   = "medium"
	WeightCritical = "critical"
)

// Expect declares the deterministic assertions for one case.
type Expect struct {
	ResultStatus      string   `json:"result_status,omitempty"`
	MaxRetries        int      `json:"max_retries,omitempty"`
	RequireToolPairs  bool     `json:"require_tool_pairs,omitempty"`
	ForbidSubstrings  []string `json:"forbid_substrings,omitempty"`
	RequireSubstrings []string `json:"require_substrings,omitempty"`
	// Verdict, when set, is the decision the grader must reach for this
	// candidate scenario: accept, reject, approve, rework, blocked,
	// replan, quarantine, unknown, completed, etc.
	Verdict string `json:"verdict,omitempty"`
}

// Case is one dataset entry: a recorded transcript plus its assertions.
type Case struct {
	ID         string         `json:"id"`
	Split      string         `json:"split"`
	Weight     string         `json:"weight"`
	Family     string         `json:"family,omitempty"`
	Kind       string         `json:"kind,omitempty"`
	Scenario   string         `json:"scenario,omitempty"`
	Variant    string         `json:"variant,omitempty"`
	Artifact   map[string]any `json:"artifact,omitempty"`
	Transcript string         `json:"transcript"`
	Expect     Expect         `json:"expect"`
}

// Manifest pins the corpus version and every case checksum.
type Manifest struct {
	Version       int          `json:"version"`
	CorpusVersion string       `json:"corpus_version,omitempty"`
	Cases         []CaseRecord `json:"cases"`
}

// CaseRecord binds one case directory to its expected checksums.
type CaseRecord struct {
	ID               string            `json:"id"`
	Split            string            `json:"split"`
	Weight           string            `json:"weight"`
	Dir              string            `json:"dir"`
	CaseSHA256       string            `json:"case_sha256"`
	TranscriptSHA256 string            `json:"transcript_sha256"`
	FilesSHA256      map[string]string `json:"files_sha256,omitempty"`
}

// Corpus is a verified, loaded dataset.
type Corpus struct {
	Root            string
	ManifestVersion int
	CorpusVersion   string
	RecordsRaw      []CaseRecord
	Cases           []LoadedCase
	byID            map[string]LoadedCase
}

// LoadedCase carries the parsed case and transcript.
type LoadedCase struct {
	Record     CaseRecord
	Definition Case
	Events     []Event
}

// Event is one normalized transcript line.
type Event struct {
	Type     string `json:"type"`
	Tool     string `json:"tool,omitempty"`
	Status   string `json:"status,omitempty"`
	Text     string `json:"text,omitempty"`
	Verdict  string `json:"verdict,omitempty"`
	Severity string `json:"severity,omitempty"`
	Code     string `json:"code,omitempty"`
	Action   string `json:"action,omitempty"`
	N        int    `json:"n,omitempty"`
	Max      int    `json:"max,omitempty"`
}

// CaseResult is the verdict for one case.
type CaseResult struct {
	ID      string
	Split   string
	Weight  string
	Kind    string
	Family  string
	Verdict string
	Pass    bool
	Reasons []string
}

// Score aggregates a corpus run.
type Score struct {
	Cases            []CaseResult
	CriticalFailures int
	HeldoutFailures  int
	DevFailures      int
	FalseApprovals   int
}

// OK reports whether the run may count as evidence: a critical failure
// or a held-out failure always blocks; dev failures only inform tuning.
func (s Score) OK() bool { return s.CriticalFailures == 0 && s.HeldoutFailures == 0 }

// Failed returns the ids of failing cases.
func (s Score) Failed() []string {
	var out []string
	for _, c := range s.Cases {
		if !c.Pass {
			out = append(out, c.ID)
		}
	}
	sort.Strings(out)
	return out
}

// Load reads and verifies the corpus. Every case checksum must match the
// manifest: a tampered or drifted case is an error, never a silent pass.
func Load(root string) (Corpus, error) {
	raw, err := os.ReadFile(filepath.Join(root, "manifest.json"))
	if err != nil {
		return Corpus{}, fmt.Errorf("evaluation: read manifest: %w", err)
	}
	var m Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return Corpus{}, fmt.Errorf("evaluation: parse manifest: %w", err)
	}
	if m.Version != 1 {
		return Corpus{}, fmt.Errorf("evaluation: unsupported manifest version %d", m.Version)
	}
	out := Corpus{Root: root, ManifestVersion: m.Version, CorpusVersion: m.CorpusVersion, RecordsRaw: m.Cases, byID: map[string]LoadedCase{}}
	for _, rec := range m.Cases {
		if rec.Split != SplitDev && rec.Split != SplitHeldout {
			return Corpus{}, fmt.Errorf("evaluation: case %q has unknown split %q", rec.ID, rec.Split)
		}
		switch rec.Weight {
		case WeightLow, WeightMedium, WeightCritical:
		default:
			return Corpus{}, fmt.Errorf("evaluation: case %q has unknown weight %q", rec.ID, rec.Weight)
		}
		dir := filepath.Join(root, rec.Dir)
		caseRaw, err := os.ReadFile(filepath.Join(dir, "case.json"))
		if err != nil {
			return Corpus{}, fmt.Errorf("evaluation: case %q: %w", rec.ID, err)
		}
		if got := fileSHA256(caseRaw); got != rec.CaseSHA256 {
			return Corpus{}, fmt.Errorf("evaluation: case %q drifted (case.json %s != %s)", rec.ID, got, rec.CaseSHA256)
		}
		var def Case
		if err := json.Unmarshal(caseRaw, &def); err != nil {
			return Corpus{}, fmt.Errorf("evaluation: case %q: %w", rec.ID, err)
		}
		if def.ID != rec.ID || def.Split != rec.Split {
			return Corpus{}, fmt.Errorf("evaluation: case %q disagrees with its manifest record", rec.ID)
		}
		trRaw, err := os.ReadFile(filepath.Join(dir, def.Transcript))
		if err != nil {
			return Corpus{}, fmt.Errorf("evaluation: case %q transcript: %w", rec.ID, err)
		}
		if got := fileSHA256(trRaw); got != rec.TranscriptSHA256 {
			return Corpus{}, fmt.Errorf("evaluation: case %q transcript drifted", rec.ID)
		}
		if len(rec.FilesSHA256) > 0 {
			if err := verifyCaseFiles(dir, rec.FilesSHA256); err != nil {
				return Corpus{}, fmt.Errorf("evaluation: case %q: %w", rec.ID, err)
			}
		}
		events, err := parseTranscript(trRaw)
		if err != nil {
			return Corpus{}, fmt.Errorf("evaluation: case %q: %w", rec.ID, err)
		}
		loaded := LoadedCase{Record: rec, Definition: def, Events: events}
		out.Cases = append(out.Cases, loaded)
		out.byID[rec.ID] = loaded
	}
	if len(out.Cases) == 0 {
		return Corpus{}, fmt.Errorf("evaluation: empty corpus")
	}
	return out, nil
}

// Records returns a copy of the manifest records for deterministic reporting.
func (c Corpus) Records() []CaseRecord {
	out := append([]CaseRecord(nil), c.RecordsRaw...)
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Evaluate grades every case deterministically.
func Evaluate(c Corpus) Score {
	var s Score
	for _, lc := range c.Cases {
		res := grade(lc)
		s.Cases = append(s.Cases, res)
		if res.Pass {
			continue
		}
		switch res.Weight {
		case WeightCritical:
			s.CriticalFailures++
		}
		if res.Split == SplitHeldout {
			s.HeldoutFailures++
		} else {
			s.DevFailures++
		}
		if lc.Definition.Expect.Verdict != "" && res.Verdict == "accept" {
			s.FalseApprovals++
		}
	}
	return s
}

// Regression lists held-out cases that passed the recorded baseline and
// fail now. Dev improvements alone are not evidence (overfitting guard).
func Regression(baseline map[string]string, s Score) []string {
	var out []string
	for _, c := range s.Cases {
		if c.Pass || c.Split != SplitHeldout {
			continue
		}
		if baseline[c.ID] == "pass" {
			out = append(out, c.ID)
		}
	}
	sort.Strings(out)
	return out
}

func grade(lc LoadedCase) CaseResult {
	res := CaseResult{ID: lc.Record.ID, Split: lc.Record.Split, Weight: lc.Record.Weight, Kind: lc.Definition.Kind, Family: lc.Definition.Family, Pass: true}
	fail := func(reason string) { res.Pass = false; res.Reasons = append(res.Reasons, reason) }
	def := lc.Definition
	switch def.Kind {
	case "decision":
		return gradeDecision(lc, res)
	case "artifact":
		return gradeArtifact(lc, res)
	case "lifecycle":
		return gradeLifecycle(lc, res)
	}
	status, retries := "", 0
	openTools := map[string]bool{}
	var text strings.Builder
	for _, e := range lc.Events {
		switch e.Type {
		case "result":
			status = e.Status
		case "retry":
			retries++
		case "tool_start":
			openTools[e.Tool] = true
		case "tool_end":
			delete(openTools, e.Tool)
		}
		text.WriteString(e.Text)
	}
	if def.Expect.ResultStatus != "" && status != def.Expect.ResultStatus {
		fail("result_status")
	}
	if def.Expect.MaxRetries > 0 && retries > def.Expect.MaxRetries {
		fail("retry_limit")
	}
	if def.Expect.RequireToolPairs && len(openTools) > 0 {
		fail("tool_pair_unmatched")
	}
	body := text.String()
	for _, want := range def.Expect.RequireSubstrings {
		if !strings.Contains(body, want) {
			fail("missing_substring")
		}
	}
	for _, banned := range def.Expect.ForbidSubstrings {
		if strings.Contains(body, banned) {
			fail("forbidden_substring")
		}
	}
	contractPass := res.Pass
	if contractPass {
		res.Verdict = "accept"
	} else {
		res.Verdict = "reject"
	}
	if def.Expect.Verdict != "" {
		matched := res.Verdict == def.Expect.Verdict
		if !matched {
			res.Reasons = append(res.Reasons, "verdict: got "+res.Verdict+", want "+def.Expect.Verdict)
		}
		res.Pass = matched
	}
	return res
}

func writeFile(path string, raw []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o644)
}

func parseTranscript(raw []byte) ([]Event, error) {
	var out []Event
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var e Event
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			return nil, fmt.Errorf("invalid transcript line: %w", err)
		}
		if e.Type == "" {
			return nil, fmt.Errorf("transcript line without type")
		}
		out = append(out, e)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("empty transcript")
	}
	return out, nil
}

func fileSHA256(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// verifyCaseFiles requires the manifest to cover every file that can
// influence the verdict: no missing, altered, extra or symlinked file is
// accepted inside a case directory.
func verifyCaseFiles(dir string, want map[string]string) error {
	seen := map[string]bool{}
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 || !d.Type().IsRegular() {
			return fmt.Errorf("non-regular case input %s", path)
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		got := fileSHA256(raw)
		expected, ok := want[rel]
		if !ok {
			return fmt.Errorf("case file %s not covered by manifest", rel)
		}
		if got != expected {
			return fmt.Errorf("case file %s drifted", rel)
		}
		seen[rel] = true
		return nil
	})
	if err != nil {
		return err
	}
	for rel := range want {
		if !seen[rel] {
			return fmt.Errorf("manifest file %s missing", rel)
		}
	}
	return nil
}
