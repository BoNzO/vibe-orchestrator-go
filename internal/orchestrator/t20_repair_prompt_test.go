package orchestrator_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
)

type t20R5RepairFixture struct {
	Project       string                            `json:"project"`
	ConfigMessage string                            `json:"config_message"`
	Task          contracts.PlanTask                `json:"task"`
	Requirements  []contracts.Requirement           `json:"requirements"`
	Feedback      []orchestrator.TaskReviewFeedback `json:"feedback"`
}

func loadT20R5RepairFixture(t *testing.T) t20R5RepairFixture {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "t20_r5_repair_prompt.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f t20R5RepairFixture
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

// TestT20R5RepairPromptDuplicationAndBudget is the red regression for the R5
// run-repair prompt overflow: the full repair description (including the
// failed-check finding) was injected once as task_description and again as
// repair_context, pushing P1 over its 10000-byte budget. The description must
// appear exactly once while keeping every mandatory section and finding.
func TestT20R5RepairPromptDuplicationAndBudget(t *testing.T) {
	f := loadT20R5RepairFixture(t)
	if len(f.Task.Description) < 1500 || !strings.HasPrefix(f.Task.ID, "run-repair-") {
		t.Fatalf("fixture is not the R5 repair case: id=%q bytes=%d", f.Task.ID, len(f.Task.Description))
	}
	prompt, metrics, err := orchestrator.BuildOfflineTaskPromptMeasured(f.Project, f.Task, f.Requirements, f.Feedback, f.ConfigMessage)
	if err != nil {
		t.Fatalf("R5 repair prompt must fit after remediation: %v metrics=%+v", err, metrics)
	}
	if metrics.TotalBytes > metrics.BudgetBytes {
		t.Fatalf("prompt over budget: %d > %d", metrics.TotalBytes, metrics.BudgetBytes)
	}
	if got := strings.Count(prompt, f.Task.Description); got != 1 {
		t.Fatalf("repair description/finding duplicated: occurrences=%d", got)
	}
	if strings.Contains(prompt, "internal/cli/reconcile_strict_duplicates_test.go") == false {
		t.Fatal("required expected files missing")
	}
	if !strings.Contains(prompt, "TestTelemetryHeartbeatUsesWallClockCadence") {
		t.Fatal("failed-check finding lost")
	}
	var taskDescBytes, repairContextBytes int
	for _, sec := range metrics.Sections {
		switch sec.Name {
		case "task_description":
			taskDescBytes += sec.IncludedBytes
		case "repair_context":
			repairContextBytes += sec.IncludedBytes
		}
	}
	if taskDescBytes == 0 {
		t.Fatal("task description section missing")
	}
	if repairContextBytes != 0 {
		t.Fatalf("duplicate repair_context section still present: %d bytes", repairContextBytes)
	}
	// Removing the second full copy must recover the R5 1719-byte description
	// plus its newline (1720 bytes); go-general v1.3 trims 36 bytes net from v1.2
	// (26 - 36 = -10 net against the v1.1 fixture). R16 compacts the shared
	// developer instructions.
	const expected = 9579 - 10 - (1672 - 1265)
	if metrics.TotalBytes != expected {
		t.Fatalf("fixed R5 repair prompt bytes = %d, want %d", metrics.TotalBytes, expected)
	}
	if metrics.TotalChars >= metrics.TotalBytes {
		t.Fatalf("UTF-8 byte/rune accounting not distinct: %+v", metrics)
	}
}
