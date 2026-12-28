package orchestrator

import (
	"encoding/json"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"os"
	"testing"
)

func TestR16P4RuntimeBudget(t *testing.T) {
	var fx struct {
		Plan    contracts.Plan
		Message string
	}
	raw, err := os.ReadFile("testdata/r16_p4.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if len(fx.Plan.Tasks) != 2 || len(fx.Message) != 476 {
		t.Fatal("fixture drift")
	}
	for _, task := range fx.Plan.Tasks {
		_, m, err := BuildOfflineTaskPromptMeasured("P4", task, fx.Plan.Requirements, nil, fx.Message)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("task %s: %d / %d", task.ID, m.TotalBytes, m.BudgetBytes-m.FeedbackReserveBytes)
		if m.BudgetBytes-m.FeedbackReserveBytes != 7600 || m.TotalBytes > m.BudgetBytes-m.FeedbackReserveBytes {
			t.Fatal(m)
		}
	}
	if err := validatePlanPromptFeasibilityWithMessage("P4", fx.Plan, fx.Message); err != nil {
		t.Fatal(err)
	}
}
