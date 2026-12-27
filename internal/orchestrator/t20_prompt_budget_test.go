package orchestrator_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"unicode/utf8"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
)

func loadT20R2P1PromptFixture(t *testing.T) (contracts.PlanTask, []contracts.Requirement, string, string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "t20_r2_p1_developer_prompt.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Project string `json:"project"`
		Task    struct {
			ID                 string   `json:"id"`
			Title              string   `json:"title"`
			Description        string   `json:"description"`
			RequirementIDs     []string `json:"requirement_ids"`
			AcceptanceCriteria []string `json:"acceptance_criteria"`
			ExpectedFiles      []string `json:"expected_files"`
			Verification       []string `json:"verification"`
		} `json:"task"`
		Requirements []contracts.Requirement `json:"requirements"`
		Message      string                  `json:"config_message"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	task := contracts.PlanTask{
		ID: doc.Task.ID, Title: doc.Task.Title, Description: doc.Task.Description,
		RequirementIDs: doc.Task.RequirementIDs, AcceptanceCriteria: doc.Task.AcceptanceCriteria,
		ExpectedFiles: doc.Task.ExpectedFiles, Verification: doc.Task.Verification,
	}
	return task, doc.Requirements, doc.Message, doc.Project
}

func TestT20R2ActualP1DeveloperPromptFitsBudget(t *testing.T) {
	task, reqs, message, project := loadT20R2P1PromptFixture(t)
	prompt, metrics, err := orchestrator.BuildOfflineTaskPromptMeasured(project, task, reqs, nil, message)
	if err != nil {
		t.Fatalf("actual R2 P1 developer prompt failed composition (len(base-ish)=%d message=%d): %v", len(task.Description)+len(task.Title), len(message), err)
	}
	if len(prompt) == 0 || metrics.TotalBytes != len(prompt) || metrics.TotalChars != utf8.RuneCountInString(prompt) {
		t.Fatalf("invalid prompt metrics: prompt=%d metrics=%+v", len(prompt), metrics)
	}
	t.Logf("actual R2 P1 developer prompt bytes=%d chars=%d message_bytes=%d", len(prompt), metrics.TotalChars, len(message))
}
