package orchestrator_test

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
)

func TestR10SupervisorReviewPinsCanonicalTaskID(t *testing.T) {
	id := "rdDIwLXMwMi1wMi1yMS1j.v1.tVDItYXBpLXJvb20taWQ"
	for _, role := range []struct {
		name   string
		prompt func(contracts.PlanTask) string
	}{
		{"plan", func(task contracts.PlanTask) string {
			return orchestrator.BuildReviewPrompt(task, []string{"store.go"}, "passed", "review.schema.json", id)
		}},
		{"build", func(task contracts.PlanTask) string {
			return orchestrator.BuildSupervisorPrompt(task, []string{"store.go"}, "passed", "", "review.schema.json", id)
		}},
	} {
		t.Run(role.name, func(t *testing.T) {
			prompt := role.prompt(contracts.PlanTask{ID: id, Title: "room id"})
			if !strings.Contains(prompt, "Set \"task_id\" to \""+id+"\".") {
				t.Fatal("canonical task ID not pinned")
			}
			if strings.Contains(prompt, "Set \"task_id\" to \""+id+"-1-build\".") {
				t.Fatal("filename suffix used as task ID")
			}
		})
	}
}
