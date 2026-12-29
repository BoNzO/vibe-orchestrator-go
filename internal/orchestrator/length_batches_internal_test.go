package orchestrator

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
)

func TestWorkerLengthBatches(t *testing.T) {
	paths := strings.Fields("domain.go port.go service.go service_test.go mock.go storage.go wire.go main.go api.go api_test.go café.go")
	for _, project := range []string{"generic", "P1", "P2", "P3", "P4", "P5"} {
		for _, n := range []int{1, 2, 11} {
			task := contracts.PlanTask{ID: "T", Title: "Update", ExpectedFiles: paths[:n], AcceptanceCriteria: []string{"Keep public API stable"}}
			initial, err := buildOfflineTaskPromptProject(project, "", task, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			for i, v := range []string{offlineLengthRetry, offlineLengthRetryFinal} {
				got, err := buildOfflineTaskPromptProject(project, v, task, nil, nil)
				if err != nil {
					t.Fatal(err)
				}
				var rows []string
				for j := 0; j < n; j += 2 - i {
					rows = append(rows, strings.Join(paths[j:min(n, j+2-i)], ", "))
				}
				if !strings.Contains(got, "one batch per line:\n"+strings.Join(rows, "\n")+"\n") || len(got) > len(initial) || !strings.Contains(got, "Keep public API stable") || !strings.Contains(got, []string{"40 lines", "16 lines"}[i]) {
					t.Fatalf("missing bounded batches or scope drift project=%q n=%d variant=%s", project, n, v)
				}
			}
		}
	}
}
