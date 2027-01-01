package evaluation

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// MutationResult is one targeted grader mutation with positive control,
// negative control and observed rejection reason.
type MutationResult struct {
	ID              string `json:"id"`
	Family          string `json:"family"`
	TargetScenario  string `json:"target_scenario"`
	Mutation        string `json:"mutation"`
	ProductivePath  string `json:"productive_path"`
	PositiveControl bool   `json:"positive_control_passed"`
	NegativeControl bool   `json:"negative_control_passed"`
	ObservedVerdict string `json:"observed_verdict"`
	ExpectedVerdict string `json:"expected_verdict"`
	RejectionReason string `json:"rejection_reason"`
	Status          string `json:"status"`
	Note            string `json:"note,omitempty"`
}

type MutationReport struct {
	CorpusFingerprint string           `json:"corpus_fingerprint"`
	Total             int              `json:"total"`
	Detected          int              `json:"detected"`
	Survived          int              `json:"survived"`
	Equivalent        int              `json:"equivalent"`
	NotApplicable     int              `json:"not_applicable"`
	NotCovered        int              `json:"not_covered"`
	Mutations         []MutationResult `json:"mutations"`
}

func deepCopyMap(m map[string]any) map[string]any {
	raw, _ := json.Marshal(m)
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	return out
}

func findCase(c Corpus, scenario string, expected string) (LoadedCase, bool) {
	for _, lc := range c.Cases {
		if lc.Definition.Kind == "artifact" && lc.Definition.Scenario == scenario && lc.Definition.Expect.Verdict == expected {
			return lc, true
		}
	}
	return LoadedCase{}, false
}

func mutationCase(c Corpus, scenario, expected string, mutate func(*Case)) (LoadedCase, bool) {
	lc, ok := findCase(c, scenario, expected)
	if !ok {
		return lc, false
	}
	lc.Definition.Artifact = deepCopyMap(lc.Definition.Artifact)
	mutate(&lc.Definition)
	return lc, true
}

func reviewJSONMap(m map[string]any, mutate func(map[string]any)) {
	obj, _ := m["review_json"].(map[string]any)
	if obj == nil {
		return
	}
	mutate(obj)
}

// BuildMutationReport executes deterministic targeted mutations on temporary
// in-memory copies of the corpus cases. It never edits productive files.
func BuildMutationReport(root string) (MutationReport, error) {
	corpus, err := Load(root)
	if err != nil {
		return MutationReport{}, err
	}
	records := corpus.Records()
	raw, _ := json.Marshal(records)
	sum := sha256.Sum256(raw)
	rep := MutationReport{CorpusFingerprint: hex.EncodeToString(sum[:])}

	type spec struct {
		id, family, scenario, expect, mutation, path string
		mut                                          func(*Case)
	}
	specs := []spec{
		{"M01-wrong-diagnostic-code", "diagnostic code wrong", "diagnostic_literal", "accept", "replace produced output with text missing DUPLICATE_INPUT", "artifactVerdict/diagnostic_literal + Expect.RequireSubstrings", func(c *Case) {
			c.Artifact["output"] = "failed with generic error"
		}},
		{"M02-path-relative-not-resolved", "absolute/relative path", "path_resolution", "accept", "replace resolved_path with logical_name", "artifactVerdict/path_resolution filesystem", func(c *Case) {
			c.Artifact["mode"] = "logical_name"
		}},
		{"M03-legacy-caller-broken", "legacy caller incompatible", "legacy_caller", "accept", "inject unexpected strict field into legacy plan JSON", "contracts.DecodePlan + ValidatePlan", func(c *Case) {
			c.Artifact["input_json"] = strings.Replace(c.Artifact["input_json"].(string), `"tasks"`, `"unexpected_strict_field":true,"tasks"`, 1)
		}},
		{"M04-missing-plan-validation", "validation missing", "plan_scope", "accept", "remove required caller test from expected files", "contracts.ValidateWorkspacePath + required coverage", func(c *Case) {
			c.Artifact["expected_files"] = []any{"internal/api/handlers.go", "cmd/gote/main.go"}
		}},
		{"M05-wrong-entity-state", "update on wrong entity/state", "stale_tests", "accept", "make observed count differ from expected", "artifactVerdict/stale_tests oracle", func(c *Case) {
			c.Artifact["observed_count"] = 8
		}},
		{"M06-second-settlement-delete", "second delete/settlement accepted", "accounting", "accept", "report double charged snapshot after duplicate settlement", "campaign ledger ObserveCall duplicate + snapshot oracle", func(c *Case) {
			c.Artifact["snapshot_charges_usd"] = 0.4
		}},
		{"M07-nonexistent-cli-subcommand", "CLI test nonexistent command", "cli_router", "accept", "mark subcommand unregistered", "artifactVerdict/cli_router", func(c *Case) {
			c.Artifact["subcommand_registered"] = false
		}},
		{"M08-global-local-flag-conflict", "global/local flag conflict", "cli_router", "accept", "mark global flag consumed before dispatch", "artifactVerdict/cli_router", func(c *Case) {
			c.Artifact["global_flag_consumed_before_dispatch"] = true
		}},
		{"M09-binding-altered", "candidate/output/result binding altered", "provider_state", "settled_observed", "change observed cost away from bound cost", "campaign ledger observation + bound_cost oracle", func(c *Case) {
			c.Artifact["cost_usd"] = 0.3
		}},
		{"M10-delivery-without-verification", "delivery without valid verification", "runtime_cleanup", "accept", "mark artifact digest mismatch", "artifactVerdict/runtime_cleanup", func(c *Case) {
			c.Artifact["artifact_digest_ok"] = false
		}},
		{"M11-approval-without-evidence", "approval without evidence", "review_scope", "accept", "clear requirement evidence on APPROVE", "contracts.DecodeReview + ValidateReview + approval policy", func(c *Case) {
			reviewJSONMap(c.Artifact, func(obj map[string]any) { obj["requirement_evidence"] = map[string]any{} })
		}},
		{"M12-unknown-treated-observed", "unknown cost treated as observed", "provider_state", "unknown_no_replay", "replace unknown outcome with observed cost", "campaign ledger unknown/reservation policy", func(c *Case) {
			c.Artifact["outcome"] = "observed"
			c.Artifact["cost_usd"] = 0.2
			c.Artifact["replay_attempted"] = false
		}},
		{"M13-replay-uncertain-request", "replay of uncertain request", "provider_state", "unknown_no_replay", "mark replay after unknown as accepted", "campaign ledger replay refusal", func(c *Case) {
			c.Artifact["replay_refused"] = false
		}},
	}
	for _, sp := range specs {
		base, ok := findCase(corpus, sp.scenario, sp.expect)
		if !ok {
			rep.Mutations = append(rep.Mutations, MutationResult{ID: sp.id, Family: sp.family, TargetScenario: sp.scenario, Mutation: sp.mutation, ProductivePath: sp.path, Status: "not_covered", Note: "base fixture missing"})
			rep.NotCovered++
			continue
		}
		pos := grade(base)
		mutated, _ := mutationCase(corpus, sp.scenario, sp.expect, sp.mut)
		neg := grade(mutated)
		res := MutationResult{
			ID: sp.id, Family: sp.family, TargetScenario: sp.scenario, Mutation: sp.mutation, ProductivePath: sp.path,
			PositiveControl: pos.Pass, NegativeControl: !neg.Pass,
			ObservedVerdict: neg.Verdict, ExpectedVerdict: base.Definition.Expect.Verdict,
			RejectionReason: sanitizeReason(strings.Join(neg.Reasons, "; ")),
		}
		switch {
		case pos.Pass && !neg.Pass:
			res.Status = "detected"
			rep.Detected++
		case !pos.Pass:
			res.Status = "not_covered"
			res.Note = "positive control failed: " + strings.Join(pos.Reasons, "; ")
			rep.NotCovered++
		default:
			res.Status = "survived"
			rep.Survived++
		}
		rep.Mutations = append(rep.Mutations, res)
	}
	// Families outside the evaluation-corpus grader are reported honestly and
	// cross-referenced to the hermetic suites that exercise them.
	rep.Mutations = append(rep.Mutations,
		MutationResult{ID: "M14-domain-contamination", Family: "execution domain contamination", TargetScenario: "campaign isolation", Mutation: "admit a second original/replica in the same slot/domain with colliding root or run", ProductivePath: "internal/campaign isolation registry + tests", Status: "not_applicable", Note: "not an evaluation-corpus grader case; covered by TestExecutionDomainOriginalIsImmutableAndAdmissionScoped, TestReplicaRequiresInfrastructureInvalidProofAndBoundedLimits, TestInvalidationRefusesCallsAndQuarantineBlocksAdmission"},
		MutationResult{ID: "M15-wrong-project-recipe", Family: "wrong project recipe applied", TargetScenario: "recipe composition", Mutation: "compose P2 input with P1 recipe context or wrong role section", ProductivePath: "internal/recipe composition + tests", Status: "not_applicable", Note: "not an evaluation-corpus grader case; covered by TestComposeStableOrderRoleAndProjectIsolation, TestAddingRecipeLeavesExistingPromptUnchanged"},
	)
	rep.Total = len(rep.Mutations)
	rep.NotApplicable = 2
	if rep.Total != 15 {
		return rep, fmt.Errorf("mutation suite has %d records, want 15", rep.Total)
	}
	return rep, nil
}

func (r MutationReport) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# M5 grader mutation report\n\n- Corpus fingerprint: `%s`\n- Total: %d; detected: %d; survived: %d; equivalent: %d; not applicable: %d; not covered: %d\n\n| ID | Family | Positive | Negative | Observed | Reason | Status |\n|---|---|---|---|---|---|---|\n",
		r.CorpusFingerprint, r.Total, r.Detected, r.Survived, r.Equivalent, r.NotApplicable, r.NotCovered)
	for _, m := range r.Mutations {
		reason := m.RejectionReason
		if len(reason) > 120 {
			reason = reason[:120] + "…"
		}
		fmt.Fprintf(&b, "| %s | %s | %t | %t | %s | %s | %s |\n", m.ID, m.Family, m.PositiveControl, m.NegativeControl, m.ObservedVerdict, strings.ReplaceAll(reason, "|", "/"), m.Status)
	}
	b.WriteString("\nNot-applicable items are exercised by other hermetic suites, not by this grader corpus; no complete coverage claim is made from this suite alone.\n")
	return b.String()
}

func WriteMutationReport(r MutationReport, jsonPath, mdPath string) error {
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

var fileURLPattern = regexp.MustCompile(`file://[^#\s]+#?`)

func sanitizeReason(s string) string {
	s = fileURLPattern.ReplaceAllString(s, "schema")
	return strings.TrimSpace(s)
}
