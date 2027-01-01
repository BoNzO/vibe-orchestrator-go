package evaluation

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestArtifactGraderIsInputDrivenNotNameDriven(t *testing.T) {
	c, err := Load("../../evals")
	if err != nil {
		t.Fatal(err)
	}
	artifactCases := 0
	for _, lc := range c.Cases {
		if lc.Definition.Kind != "artifact" {
			continue
		}
		artifactCases++
		base := grade(lc)
		if !base.Pass {
			t.Fatalf("baseline artifact %s failed: %+v", lc.Record.ID, base)
		}
		// Renaming case id and variant must not change the observed verdict.
		renamed := lc
		renamed.Definition.ID = "completely-different-name"
		renamed.Definition.Variant = "arbitrary-renamed-variant"
		got := grade(renamed)
		if got.Verdict != base.Verdict || got.Pass != base.Pass || strings.Join(got.Reasons, ";") != strings.Join(base.Reasons, ";") {
			t.Fatalf("renaming changed result for %s: base=%+v renamed=%+v", lc.Record.ID, base, got)
		}
		// Missing artifact payload must fail closed.
		empty := lc
		empty.Definition = lc.Definition
		empty.Definition.Artifact = nil
		res := grade(empty)
		if res.Verdict != "reject" || len(res.Reasons) == 0 || !strings.Contains(strings.Join(res.Reasons, ";"), "artifact fixture missing") {
			t.Fatalf("missing artifact payload not rejected for %s: %+v", lc.Record.ID, res)
		}
		if lc.Definition.Expect.Verdict == "accept" && res.Pass {
			t.Fatalf("missing artifact payload passed accept case %s: %+v", lc.Record.ID, res)
		}
	}
	if artifactCases != 24 {
		t.Fatalf("artifact cases = %d, want 24", artifactCases)
	}
}

func TestArtifactGraderRejectsAlteredInputsAndAcceptsCorrectVariants(t *testing.T) {
	c, err := Load("../../evals")
	if err != nil {
		t.Fatal(err)
	}
	mutations := []struct {
		scenario string
		expect   string
		mut      func(map[string]any)
	}{
		{"diagnostic_literal", "accept", func(a map[string]any) { a["output"] = "no literal" }},
		{"path_resolution", "accept", func(a map[string]any) { a["mode"] = "logical_name" }},
		{"legacy_caller", "accept", func(a map[string]any) { a["input_json"] = `{"schema_version":1,"bad":true}` }},
		{"plan_scope", "accept", func(a map[string]any) { a["expected_files"] = []any{"a.go"} }},
		{"stale_tests", "accept", func(a map[string]any) { a["observed_count"] = 99 }},
		{"cli_router", "accept", func(a map[string]any) { a["global_flag_consumed_before_dispatch"] = true }},
		{"sqlite_fixture", "accept", func(a map[string]any) { a["ids"] = []any{"same", "same"} }},
		{"staged_plan", "accept", func(a map[string]any) { a["outline"] = "" }},
		{"provider_state", "settled_observed", func(a map[string]any) { a["cost_usd"] = 0.4 }},
		{"runtime_cleanup", "accept", func(a map[string]any) { a["relay_remains"] = true }},
		{"accounting", "accept", func(a map[string]any) { a["snapshot_charges_usd"] = 0.9 }},
		{"review_scope", "accept", func(a map[string]any) { a["review_json"].(map[string]any)["requirement_evidence"] = map[string]any{} }},
	}
	for _, m := range mutations {
		lc, ok := findCase(c, m.scenario, m.expect)
		if !ok {
			t.Fatalf("missing valid case for %s", m.scenario)
		}
		// Positive control: correct variant accepted.
		if res := grade(lc); !res.Pass {
			t.Fatalf("positive control %s failed: %+v", m.scenario, res)
		}
		// Negative control: altered artifact rejected with a reason.
		altered := lc
		raw, _ := json.Marshal(lc.Definition.Artifact)
		var art map[string]any
		_ = json.Unmarshal(raw, &art)
		m.mut(art)
		altered.Definition.Artifact = art
		res := grade(altered)
		if res.Pass || res.Verdict != "reject" || len(res.Reasons) == 0 {
			t.Fatalf("altered artifact accepted for %s: %+v", m.scenario, res)
		}
	}
}

func TestEvidenceClassesDeclared(t *testing.T) {
	c, err := Load("../../evals")
	if err != nil {
		t.Fatal(err)
	}
	classes := map[string]int{}
	for _, lc := range c.Cases {
		class := EvidenceClass(lc)
		if class == "L0_unknown" {
			t.Fatalf("case %s has no evidence class", lc.Record.ID)
		}
		classes[class]++
	}
	for _, want := range []string{"L1_transcript_replay_diagnostic", "L2_policy_decision_replay_diagnostic", "L3_executable_productive_component_fixture", "L3_artifact_contract_fixture"} {
		if classes[want] == 0 {
			t.Fatalf("evidence class %s missing: %+v", want, classes)
		}
	}
}
