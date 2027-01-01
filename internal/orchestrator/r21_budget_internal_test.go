package orchestrator

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
)

func TestR21P5RuntimeBudget(t *testing.T) {
	var fx struct {
		Plan    contracts.Plan
		Message string
	}
	raw, err := os.ReadFile("testdata/r21_p5.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if len(fx.Plan.Tasks) != 4 {
		t.Fatal("fixture drift")
	}
	fx.Plan.Tasks = namespaceTasks(fx.Plan.Tasks, "t20-s01-p5-r1-c", 1)
	for i, task := range fx.Plan.Tasks {
		prompt, m, err := BuildOfflineTaskPromptMeasured("P5", task, fx.Plan.Requirements, nil, fx.Message)
		if err != nil {
			t.Errorf("T%d: %v", i+1, err)
			continue
		}
		base := m.BudgetBytes - m.FeedbackReserveBytes
		t.Logf("T%d: %d / %d", i+1, len(prompt), base)
		if m.FeedbackReserveBytes != 8192 || len(prompt) > base || !strings.Contains(prompt, fx.Message) {
			t.Fatal("mandatory content or reserve lost")
		}
		if i != 1 {
			continue
		}
		for _, r := range fx.Plan.Requirements {
			if !strings.Contains(prompt, r.Text) || !strings.Contains(prompt, r.AcceptanceCriteria) {
				t.Fatal("missing PRD constraint", r.ID)
			}
		}
		// Exercise the exact mandatory boundary after optional advice yields.
		mandatory := len(prompt)
		for _, section := range m.Sections {
			if section.Name == "migration_contract" && !section.Required {
				mandatory -= section.IncludedBytes
			}
		}
		padding := strings.Repeat("x", base-mandatory)
		if full, _, err := BuildOfflineTaskPromptMeasured("P5", task, fx.Plan.Requirements, nil, fx.Message+padding); err != nil || len(full) != base || !strings.Contains(full, fx.Message+padding) {
			t.Fatalf("mandatory boundary: got %d bytes, want %d: %v", len(full), base, err)
		}
		if _, _, err := BuildOfflineTaskPromptMeasured("P5", task, fx.Plan.Requirements, nil, fx.Message+padding+"x"); err == nil || !strings.Contains(err.Error(), "overflow_bytes=1 ") {
			t.Fatalf("expected rejection at +1 byte: %v", err)
		}
	}
	if err := validatePlanPromptFeasibilityWithMessage("P5", fx.Plan, fx.Message); err != nil {
		t.Fatal(err)
	}
}
