package evaluation

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Report is the deterministic machine-readable evaluation summary. It never
// calls a model or provider; ProviderCalls is always zero.
type Report struct {
	CorpusVersion       string         `json:"corpus_version"`
	CorpusFingerprint   string         `json:"corpus_fingerprint"`
	OK                  bool           `json:"ok"`
	ProviderCalls       int            `json:"provider_calls"`
	Total               int            `json:"total"`
	Passed              int            `json:"passed"`
	Failed              int            `json:"failed"`
	Dev                 int            `json:"dev"`
	Heldout             int            `json:"heldout"`
	CriticalFailures    int            `json:"critical_failures"`
	HeldoutRegressions  []string       `json:"heldout_regressions"`
	DevRegressions      []string       `json:"dev_regressions"`
	FalseApprovals      int            `json:"false_approvals"`
	ByFamily            map[string]int `json:"by_family"`
	ByWeight            map[string]int `json:"by_weight"`
	EvidenceClasses     map[string]int `json:"evidence_classes"`
	FailedCaseIDs       []string       `json:"failed_case_ids"`
	BaselineCases       int            `json:"baseline_cases"`
	MissingFromBaseline []string       `json:"missing_from_baseline"`
}

// CompareBaseline reports heldout and dev regressions against the recorded
// baseline. Fixing a red test never updates the baseline automatically.
func CompareBaseline(baseline map[string]string, s Score) (heldout, dev []string) {
	for _, c := range s.Cases {
		if c.Pass || baseline[c.ID] != "pass" {
			continue
		}
		if c.Split == SplitHeldout {
			heldout = append(heldout, c.ID)
		} else {
			dev = append(dev, c.ID)
		}
	}
	sort.Strings(heldout)
	sort.Strings(dev)
	return heldout, dev
}

var _ = sha256.Sum256
var _ = hex.EncodeToString
var _ = fmt.Sprintf
var _ = strings.Join

// BuildReport evaluates a loaded corpus against baseline.json. The baseline
// must cover every case; missing entries are reported rather than guessed.
func BuildReport(c Corpus, baseline map[string]string) Report {
	score := Evaluate(c)
	raw, _ := json.Marshal(c.Records())
	sum := sha256.Sum256(raw)
	rep := Report{
		CorpusVersion:     fmt.Sprintf("%d", c.ManifestVersion),
		CorpusFingerprint: hex.EncodeToString(sum[:]),
		OK:                score.OK(), ProviderCalls: 0, Total: len(score.Cases),
		CriticalFailures: score.CriticalFailures, FalseApprovals: score.FalseApprovals,
		ByFamily: map[string]int{}, ByWeight: map[string]int{}, EvidenceClasses: map[string]int{}, BaselineCases: len(baseline),
	}
	for _, cr := range c.Cases {
		family := cr.Definition.Family
		if family == "" {
			family = "legacy"
		}
		rep.ByFamily[family]++
		rep.ByWeight[cr.Record.Weight]++
		rep.EvidenceClasses[EvidenceClass(cr)]++
	}
	for _, res := range score.Cases {
		if res.Pass {
			rep.Passed++
		} else {
			rep.Failed++
			rep.FailedCaseIDs = append(rep.FailedCaseIDs, res.ID)
		}
		if res.Split == SplitHeldout {
			rep.Heldout++
		} else {
			rep.Dev++
		}
		if _, ok := baseline[res.ID]; !ok {
			rep.MissingFromBaseline = append(rep.MissingFromBaseline, res.ID)
		}
	}
	rep.HeldoutRegressions, rep.DevRegressions = CompareBaseline(baseline, score)
	if len(rep.MissingFromBaseline) > 0 {
		rep.OK = false
	}
	sort.Strings(rep.FailedCaseIDs)
	sort.Strings(rep.MissingFromBaseline)
	return rep
}

// Markdown renders the human-readable report.
func (r Report) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# M5 hermetic evaluation report\n\n")
	fmt.Fprintf(&b, "- Corpus version: `%s`\n- Fingerprint: `%s`\n- OK: `%t`\n- Cases: %d total (%d dev, %d heldout), %d passed, %d failed\n- Critical failures: %d\n- Heldout regressions: %d %v\n- Dev regressions: %d %v\n- False approvals: %d\n- Provider calls: %d (always zero)\n",
		r.CorpusVersion, r.CorpusFingerprint, r.OK, r.Total, r.Dev, r.Heldout, r.Passed, r.Failed,
		r.CriticalFailures, len(r.HeldoutRegressions), r.HeldoutRegressions,
		len(r.DevRegressions), r.DevRegressions, r.FalseApprovals, r.ProviderCalls)
	if len(r.MissingFromBaseline) > 0 {
		fmt.Fprintf(&b, "- Missing from baseline: %v\n", r.MissingFromBaseline)
	}
	classes := make([]string, 0, len(r.EvidenceClasses))
	for c := range r.EvidenceClasses {
		classes = append(classes, c)
	}
	sort.Strings(classes)
	b.WriteString("- Evidence classes:\n")
	for _, c := range classes {
		fmt.Fprintf(&b, "  - `%s`: %d\n", c, r.EvidenceClasses[c])
	}
	return b.String()
}

// WriteReport writes deterministic JSON and Markdown reports.
func WriteReport(r Report, jsonPath, markdownPath string) error {
	raw, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if jsonPath != "" {
		if err := writeFile(jsonPath, append(raw, '\n')); err != nil {
			return err
		}
	}
	if markdownPath != "" {
		if err := writeFile(markdownPath, []byte(r.Markdown())); err != nil {
			return err
		}
	}
	return nil
}
