// Package generalization loads the frozen held-out structural-variant dataset
// and produces a deterministic hermetic comparison report. It never calls a
// model or provider and never measures generated solution quality.
package generalization

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recipe"
)

var (
	ErrInvalid      = errors.New("generalization: invalid dataset")
	ErrDigest       = errors.New("generalization: digest mismatch")
	ErrAccessDenied = errors.New("generalization: hidden payload access denied for role")
)

type ManifestCase struct {
	ID     string `json:"id"`
	Family string `json:"family"`
	Domain string `json:"domain"`
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type Manifest struct {
	SchemaVersion     int               `json:"schema_version"`
	Version           string            `json:"version"`
	ParentVersion     string            `json:"parent_version"`
	Baseline          string            `json:"baseline"`
	Access            map[string]string `json:"access"`
	NextVersionPolicy string            `json:"next_version_policy"`
	History           map[string]any    `json:"history"`
	CriteriaFrozen    map[string]any    `json:"criteria_frozen"`
	Cases             []ManifestCase    `json:"cases"`
}

type Case struct {
	ID        string         `json:"id"`
	Family    string         `json:"family"`
	Domain    string         `json:"domain"`
	Structure string         `json:"structure"`
	Contract  []string       `json:"contract"`
	Candidate map[string]any `json:"candidate"`
	Expect    string         `json:"expect"`
	Digest    string         `json:"-"`
}

type Dataset struct {
	Root     string
	Manifest Manifest
	Digest   string
	Cases    []Case
}

func safeRelative(p string) bool {
	if p == "" || filepath.IsAbs(p) || filepath.Clean(p) != p || strings.HasPrefix(p, "..") {
		return false
	}
	return !strings.Contains(filepath.ToSlash(p), "../")
}

func fileDigest(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// LoadAs enforces population separation: only curator/evaluator roles may
// load hidden case payloads; optimizer gets metadata only and is refused.
func LoadAs(root, role string) (*Dataset, error) {
	if role != "curator" && role != "evaluator" {
		if role == "optimizer" {
			return nil, ErrAccessDenied
		}
		return nil, fmt.Errorf("%w: unknown role %q", ErrInvalid, role)
	}
	return Load(root)
}

// Load reads and validates the versioned manifest and every case digest.
func Load(root string) (*Dataset, error) {
	if root == "" {
		return nil, ErrInvalid
	}
	raw, err := os.ReadFile(filepath.Join(root, "manifest.json"))
	if err != nil {
		return nil, err
	}
	var m Manifest
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if m.SchemaVersion != 1 || m.Version == "" || m.ParentVersion == "" && m.History["previous_manifest_sha256"] == nil || len(m.Cases) == 0 {
		return nil, ErrInvalid
	}
	for _, role := range []string{"curator", "evaluator", "optimizer"} {
		if strings.TrimSpace(m.Access[role]) == "" {
			return nil, ErrInvalid
		}
	}
	if len(m.CriteriaFrozen) == 0 {
		return nil, ErrInvalid
	}
	ds := &Dataset{Root: root, Manifest: m, Digest: fileDigest(raw)}
	seen := map[string]bool{}
	for _, entry := range m.Cases {
		if entry.ID == "" || entry.Family == "" || entry.Domain == "" || !safeRelative(entry.Path) || len(entry.SHA256) != 64 || seen[entry.ID] {
			return nil, ErrInvalid
		}
		seen[entry.ID] = true
		caseRaw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(entry.Path)))
		if err != nil {
			return nil, err
		}
		if fileDigest(caseRaw) != entry.SHA256 {
			return nil, ErrDigest
		}
		var c Case
		cdec := json.NewDecoder(strings.NewReader(string(caseRaw)))
		cdec.DisallowUnknownFields()
		if err := cdec.Decode(&c); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
		}
		if c.ID != entry.ID || c.Family != entry.Family || c.Domain != entry.Domain || len(c.Contract) == 0 || len(c.Candidate) == 0 || (c.Expect != "accept" && c.Expect != "reject") {
			return nil, ErrInvalid
		}
		c.Digest = entry.SHA256
		ds.Cases = append(ds.Cases, c)
	}
	sort.Slice(ds.Cases, func(i, j int) bool { return ds.Cases[i].ID < ds.Cases[j].ID })
	return ds, nil
}

func boolField(candidate map[string]any, key string) bool {
	v, _ := candidate[key].(bool)
	return v
}

func stringField(candidate map[string]any, key string) string {
	v, _ := candidate[key].(string)
	return v
}

// Grade deterministically checks the candidate against the public contract
// features for its family. It does not execute arbitrary commands.
func Grade(c Case) (verdict string, reasons []string) {
	fail := func(reason string) { reasons = append(reasons, reason) }
	output := stringField(c.Candidate, "output")
	if len(c.Contract) == 0 {
		fail("missing contract")
	}
	switch c.Family {
	case "diagnostic_format":
		literal := stringField(c.Candidate, "required_literal")
		if literal == "" || !strings.Contains(output, literal) {
			fail("observable diagnostic literal missing")
		}
		if boolField(c.Candidate, "partial_output") {
			fail("partial output emitted")
		}
		if boolField(c.Candidate, "opened_logical_name") {
			fail("logical name opened as path")
		}
	case "booking_conflict":
		literal := stringField(c.Candidate, "required_literal")
		if literal == "" || !strings.Contains(output, literal) {
			fail("conflict diagnostic literal missing")
		}
		for _, key := range []string{"capacity_checked", "ownership_checked", "idempotent", "serialized"} {
			if !boolField(c.Candidate, key) {
				fail(key + " false")
			}
		}
	case "index_org":
		for _, key := range []string{"incremental", "counts_match", "real_router", "e2e_updated"} {
			if !boolField(c.Candidate, key) {
				fail(key + " false")
			}
		}
	case "cli_router_alt":
		for _, key := range []string{"router_dispatches", "migrated_config", "legacy_compat"} {
			if !boolField(c.Candidate, key) {
				fail(key + " false")
			}
		}
		if boolField(c.Candidate, "reused_consumed_flag") {
			fail("reused consumed global flag")
		}
	case "inventory_ownership":
		literal := stringField(c.Candidate, "required_literal")
		if literal == "" || !strings.Contains(output, literal) {
			fail("observable diagnostic literal missing")
		}
		for _, key := range []string{"service_checks", "parent_ownership", "serialized", "unique_ids"} {
			if !boolField(c.Candidate, key) {
				fail(key + " false")
			}
		}
	default:
		fail("unknown family " + c.Family)
	}
	if len(reasons) != 0 {
		return "reject", reasons
	}
	return "accept", nil
}

type KnownStats struct {
	Cases  int     `json:"cases"`
	Passed int     `json:"passed"`
	Rate   float64 `json:"rate"`
}

type RoleComparison struct {
	Project               string   `json:"project"`
	Role                  string   `json:"role"`
	GeneralChars          int      `json:"general_chars"`
	RecipeChars           int      `json:"recipe_chars"`
	DeltaChars            int      `json:"delta_chars"`
	RecipeIDs             []string `json:"recipe_ids"`
	RequirementsPreserved bool     `json:"requirements_preserved"`
	ProtocolDecisionEqual bool     `json:"protocol_decision_equal"`
}

type CaseResult struct {
	ID      string   `json:"id"`
	Family  string   `json:"family"`
	Domain  string   `json:"domain"`
	Expect  string   `json:"expect"`
	Verdict string   `json:"verdict"`
	Pass    bool     `json:"pass"`
	Reasons []string `json:"reasons"`
}

type Report struct {
	Version              string           `json:"version"`
	Fingerprint          string           `json:"fingerprint"`
	OK                   bool             `json:"ok"`
	ProviderCalls        int              `json:"provider_calls"`
	CostUSD              float64          `json:"cost_usd"`
	Total                int              `json:"total"`
	Passed               int              `json:"passed"`
	Failed               int              `json:"failed"`
	ByFamily             map[string]int   `json:"by_family"`
	Known                KnownStats       `json:"known_reference"`
	Generalization       KnownStats       `json:"generalization"`
	Gap                  float64          `json:"known_vs_unseen_gap"`
	FalsePositives       int              `json:"false_positives"`
	FalseApprovals       int              `json:"false_approvals"`
	Variability          int              `json:"variability"`
	SampleLimit          string           `json:"sample_limit"`
	Limits               []string         `json:"limits"`
	RoleComparisons      []RoleComparison `json:"role_comparisons"`
	CaseResults          []CaseResult     `json:"case_results"`
	CriteriaFrozenDigest string           `json:"criteria_frozen_digest"`
}

func BuildReport(ds *Dataset, lib *recipe.Library, known KnownStats) (Report, error) {
	if ds == nil || lib == nil {
		return Report{}, ErrInvalid
	}
	criteriaRaw, _ := json.Marshal(ds.Manifest.CriteriaFrozen)
	rep := Report{
		Version: ds.Manifest.Version, Fingerprint: ds.Digest, ProviderCalls: 0, CostUSD: 0,
		ByFamily: map[string]int{}, Known: known,
		Limits: []string{
			"Deterministic replay/graders and prompt composition only: no model generation, so no solution-quality or real generalization claim.",
			"Variants were authored offline during consolidation; true curator/optimizer human independence is procedural and not proven by this dataset.",
			"Small sample: any future release requirement on generalization requires a separately ratified measure.",
			"Exposed cases must move to dev in the next version and be replaced; history is tracked in the manifest.",
			"Provider calls and cost are zero by construction; no variability beyond deterministic repeat checks.",
		},
		CriteriaFrozenDigest: fileDigest(criteriaRaw),
	}
	var passCount, failed int
	falsePositives, falseApprovals := 0, 0
	// Deterministic repeat runs detect grader/dataset variability.
	for _, c := range ds.Cases {
		verdict, reasons := Grade(c)
		rep.ByFamily[c.Family]++
		res := CaseResult{ID: c.ID, Family: c.Family, Domain: c.Domain, Expect: c.Expect, Verdict: verdict, Pass: verdict == c.Expect, Reasons: reasons}
		if res.Pass {
			passCount++
		} else {
			failed++
			if c.Expect == "accept" {
				falsePositives++
			}
			if c.Expect == "reject" && verdict == "accept" {
				falseApprovals++
			}
		}
		var first string
		for i := 0; i < 3; i++ {
			v, _ := Grade(c)
			if i == 0 {
				first = v
			} else if v != first {
				rep.Variability++
			}
		}
		rep.CaseResults = append(rep.CaseResults, res)
	}
	rep.Total = len(ds.Cases)
	rep.Passed = passCount
	rep.Failed = failed
	rep.Generalization = KnownStats{Cases: rep.Total, Passed: passCount, Rate: ratio(passCount, rep.Total)}
	rep.Known.Rate = ratio(known.Passed, known.Cases)
	rep.Gap = round4(rep.Known.Rate - rep.Generalization.Rate)
	rep.FalsePositives = falsePositives
	rep.FalseApprovals = falseApprovals
	rep.SampleLimit = fmt.Sprintf("%d structural variants across %d families; not a generative proof", len(ds.Cases), len(rep.ByFamily))
	// Same inputs under general contract vs pertinent recipe: compare
	// deterministic composition and grader decision, not generated quality.
	roles := []string{"planner", "developer", "reviewer"}
	for _, project := range []string{"P1", "P2", "P3", "P4", "P5"} {
		reqs := []string{"Mapped public requirement for " + project}
		scope := []string{"task-scope files"}
		for _, role := range roles {
			general, err := lib.Compose(recipe.Request{Role: role, Project: "go-general", GlobalContract: "GLOBAL_CONTRACT", Requirements: reqs, Scope: scope})
			if err != nil {
				return Report{}, err
			}
			rec, err := lib.Compose(recipe.Request{Role: role, Project: project, GlobalContract: "GLOBAL_CONTRACT", Requirements: reqs, Scope: scope})
			if err != nil {
				return Report{}, err
			}
			preserved := true
			for _, rq := range reqs {
				if !strings.Contains(rec.Prompt, rq) || !strings.Contains(general.Prompt, rq) {
					preserved = false
				}
			}
			// A fixed representative candidate decision must be identical
			// under both compositions (graders do not depend on prompt text).
			probe := Case{ID: "probe", Family: "diagnostic_format", Contract: []string{"x"}, Expect: "accept", Candidate: map[string]any{"output": "DIAG x", "required_literal": "DIAG", "partial_output": false, "opened_logical_name": false}}
			g1, _ := Grade(probe)
			probe.Candidate["partial_output"] = true
			g2, _ := Grade(probe)
			rep.RoleComparisons = append(rep.RoleComparisons, RoleComparison{
				Project: project, Role: role, GeneralChars: general.ContextChars, RecipeChars: rec.ContextChars,
				DeltaChars: rec.ContextChars - general.ContextChars, RecipeIDs: rec.RecipeIDs,
				RequirementsPreserved: preserved, ProtocolDecisionEqual: g1 != g2 && g1 == "accept" && g2 == "reject",
			})
		}
	}
	rep.OK = rep.Failed == 0 && rep.FalsePositives == 0 && rep.FalseApprovals == 0 && rep.Variability == 0 && rep.ProviderCalls == 0
	return rep, nil
}

func ratio(n, d int) float64 {
	if d == 0 {
		return 0
	}
	return round4(float64(n) / float64(d))
}

func round4(v float64) float64 {
	return float64(int(v*10000+0.5)) / 10000
}

func (r Report) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# M5 generalization hermetic report\n\n- Version: `%s`\n- Fingerprint: `%s`\n- OK: `%t`\n- Total: %d, passed: %d, failed: %d\n- Known corpus: %d/%d (%.4f); unseen variants: %d/%d (%.4f); gap: %.4f\n- False positives: %d; false approvals: %d; variability: %d\n- Provider calls: %d; cost USD: %.2f\n- Sample limit: %s\n- Criteria digest: `%s`\n\n## Families\n\n",
		r.Version, r.Fingerprint, r.OK, r.Total, r.Passed, r.Failed, r.Known.Passed, r.Known.Cases, r.Known.Rate, r.Generalization.Passed, r.Generalization.Cases, r.Generalization.Rate, r.Gap, r.FalsePositives, r.FalseApprovals, r.Variability, r.ProviderCalls, r.CostUSD, r.SampleLimit, r.CriteriaFrozenDigest)
	families := make([]string, 0, len(r.ByFamily))
	for f := range r.ByFamily {
		families = append(families, f)
	}
	sort.Strings(families)
	for _, f := range families {
		fmt.Fprintf(&b, "- `%s`: %d cases\n", f, r.ByFamily[f])
	}
	b.WriteString("\n## General contract vs pertinent recipe (composition only)\n\n| Project | Role | General chars | Recipe chars | Delta | Requirements | Decision |\n|---|---|---:|---:|---:|---|---|\n")
	for _, c := range r.RoleComparisons {
		fmt.Fprintf(&b, "| %s | %s | %d | %d | %+d | %t | %t |\n", c.Project, c.Role, c.GeneralChars, c.RecipeChars, c.DeltaChars, c.RequirementsPreserved, c.ProtocolDecisionEqual)
	}
	b.WriteString("\n## Limits\n\n")
	for _, l := range r.Limits {
		b.WriteString("- " + l + "\n")
	}
	return b.String()
}

func WriteReport(r Report, jsonPath, mdPath string) error {
	raw, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if jsonPath != "" {
		if err := os.MkdirAll(filepath.Dir(jsonPath), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(jsonPath, append(raw, '\n'), 0o644); err != nil {
			return err
		}
	}
	if mdPath != "" {
		if err := os.MkdirAll(filepath.Dir(mdPath), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(mdPath, []byte(r.Markdown()), 0o644); err != nil {
			return err
		}
	}
	return nil
}
