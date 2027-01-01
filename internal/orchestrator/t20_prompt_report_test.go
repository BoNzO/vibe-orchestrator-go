package orchestrator_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
)

const t20PromptReportPath = "testdata/t20_r3_prompt_report.json"

type t20ReportEntry struct {
	Project         string                                `json:"project"`
	Scenario        string                                `json:"scenario"`
	Bytes           int                                   `json:"bytes"`
	Chars           int                                   `json:"chars"`
	EstimatedTokens int                                   `json:"estimated_tokens"`
	BudgetBytes     int                                   `json:"budget_bytes"`
	WithinBudget    bool                                  `json:"within_budget"`
	Sections        []orchestrator.PromptSectionTelemetry `json:"sections,omitempty"`
}

type t20Report struct {
	SchemaVersion int              `json:"schema_version"`
	Fixture       string           `json:"fixture"`
	Unit          string           `json:"unit"`
	TokenEstimate string           `json:"token_estimate"`
	BudgetSource  string           `json:"budget_source"`
	Projects      []string         `json:"projects"`
	Entries       []t20ReportEntry `json:"entries"`
}

func buildT20PromptReport(t *testing.T, fx t20PromptFixture) t20Report {
	t.Helper()
	projects := []string{"P1", "P2", "P3", "P4", "P5", "generic"}
	rep := t20Report{
		SchemaVersion: 1,
		Fixture:       "internal/orchestrator/testdata/t20_r3_prompt_fixtures.json",
		Unit:          "utf8_bytes",
		TokenEstimate: "ceil(unicode_chars/4), conservative estimate only",
		BudgetSource:  "verification-recipes/manifest.json + developer and supervisor feedback reserves",
		Projects:      projects,
	}
	add := func(project, scenario, out string, budget int, sections []orchestrator.PromptSectionTelemetry) {
		chars := len([]rune(out))
		rep.Entries = append(rep.Entries, t20ReportEntry{
			Project: project, Scenario: scenario, Bytes: len(out), Chars: chars,
			EstimatedTokens: (chars + 3) / 4, BudgetBytes: budget,
			WithinBudget: len(out) <= budget, Sections: sections,
		})
	}
	for _, proj := range projects {
		p := fx.Projects[proj]
		budget := promptBudgetFor(t, proj)
		rework := []orchestrator.TaskReviewFeedback{{Reviewer: "plan", Verdict: "REWORK", Rationale: "Fix observable diagnostic and add router test.", Findings: `[{"scenario":"duplicate-input"}]`}}
		gate := []orchestrator.TaskReviewFeedback{{Reviewer: "gate", Verdict: "FAIL", Rationale: "go test failed", Findings: "DUPLICATE_INPUT assertion missing"}}
		repairTask := p.Task
		repairTask.ID = "run-repair-fixture-1"
		repairTask.Description = "Repair run-scope public check failure: " + p.Task.Description
		measured := []struct {
			name     string
			task     contracts.PlanTask
			feedback []orchestrator.TaskReviewFeedback
			offline  bool
		}{
			{"offline-initial", p.Task, nil, true},
			{"offline-rework", p.Task, rework, true},
			{"offline-gate-failure", p.Task, gate, true},
			{"offline-repair", repairTask, nil, true},
			{"standard-initial", p.Task, nil, false},
			{"standard-rework", p.Task, rework, false},
		}
		for _, m := range measured {
			var out string
			var metrics orchestrator.PromptMetrics
			var err error
			if m.offline {
				out, metrics, err = orchestrator.BuildOfflineTaskPromptMeasured(proj, m.task, p.Requirements, m.feedback, p.ConfigMessage)
			} else {
				out, metrics, err = orchestrator.BuildTaskPromptProjectMeasured(proj, m.task, p.Requirements, "schema.json", orchestrator.PromptVariantStandard, m.feedback)
			}
			if err != nil {
				t.Fatalf("%s %s: %v", proj, m.name, err)
			}
			add(proj, m.name, out, metrics.BudgetBytes, metrics.Sections)
		}
		supervisor, metrics, err := orchestrator.BuildSupervisorPromptMeasured(proj, p.Task, p.Task.ExpectedFiles, "go test: pass", priorReviewR31(), "schema.json", p.Task.ID)
		if err != nil {
			t.Fatal(err)
		}
		add(proj, "supervisor", supervisor, metrics.BudgetBytes, metrics.Sections)
		plain := []struct {
			name string
			fn   func() (string, error)
		}{
			{"planner", func() (string, error) {
				return orchestrator.BuildPlannerPromptProject(proj, "prd.md", "schema.json", []string{"FR-01", "FR-02"}, "")
			}},
			{"planner-staged-outline", func() (string, error) {
				return orchestrator.BuildPlanOutlinePromptProject(proj, "prd.md", "schema.outline.json", []string{"FR-01", "FR-02"}, "")
			}},
			{"planner-staged-details", func() (string, error) {
				return orchestrator.BuildPlanDetailsPromptProject(proj, "prd.md", "schema.details.json", "outline.json", []string{p.Task.ID}, "")
			}},
			{"reviewer", func() (string, error) {
				return orchestrator.BuildReviewPromptProject(proj, p.Task, p.Task.ExpectedFiles, "go test: pass", "schema.json", p.Task.ID)
			}},
		}
		for _, sc := range plain {
			out, err := sc.fn()
			if err != nil {
				t.Fatalf("%s %s: %v", proj, sc.name, err)
			}
			add(proj, sc.name, out, budget, nil)
		}
	}
	return rep
}

// TestT20R3PromptReportIsDeterministicAndVersioned pins the deterministic,
// versioned prompt measurement report consumed by the gate: byte counts,
// Unicode character counts, conservative token estimates, budget usage and
// per-section telemetry.
func TestT20R3PromptReportIsDeterministicAndVersioned(t *testing.T) {
	fx := loadT20R3PromptFixtures(t)
	rep := buildT20PromptReport(t, fx)
	got, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, '\n')
	again, err := json.MarshalIndent(buildT20PromptReport(t, fx), "", "  ")
	if err != nil || string(again)+"\n" != string(got) {
		t.Fatal("prompt report is not deterministic")
	}
	if os.Getenv("UPDATE_T20_PROMPT_REPORT") == "1" {
		if err := os.WriteFile(t20PromptReportPath, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(t20PromptReportPath)
	if err != nil {
		t.Fatalf("read versioned report: %v", err)
	}
	if string(want) != string(got) {
		t.Fatalf("versioned prompt report is stale; regenerate with UPDATE_T20_PROMPT_REPORT=1 go test ./internal/orchestrator -run TestT20R3PromptReportIsDeterministicAndVersioned")
	}
	if len(rep.Entries) != 6*11 {
		t.Fatalf("report entries = %d, want 66", len(rep.Entries))
	}
	for _, e := range rep.Entries {
		if !e.WithinBudget {
			t.Fatalf("scenario over budget: %+v", e)
		}
	}
	// Verify byte vs Unicode character vs token-estimate distinction using a
	// non-ASCII fixture entry.
	nonASCII := false
	for _, e := range rep.Entries {
		if e.Bytes > e.Chars && e.EstimatedTokens == (e.Chars+3)/4 {
			nonASCII = true
		}
	}
	if !nonASCII {
		t.Fatal("report does not distinguish UTF-8 bytes from Unicode characters")
	}
}

var _ = filepath.Join
