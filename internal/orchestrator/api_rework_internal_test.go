package orchestrator

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
)

func TestMissingMethodRework(t *testing.T) {
	for _, tc := range []struct {
		diagnostic string
		api        bool
	}{
		{"vet: migration_test.go:58:20: migrator.Down undefined (type *migrate.Migrator has no field or method Down)", true},
		{"reader.go:4:2: tx.Flush undefined (type buffer has no field or method Flush)", true},
		{"helper.go:12: undefined: missingVariable", false},
		{"--- FAIL: TestRead\nError: Should be true", false},
	} {
		f := []TaskReviewFeedback{{Reviewer: "gate", Verdict: "FAIL", Findings: strings.Repeat("ok pkg\n", 400)}, {Reviewer: "gate", Verdict: "FAIL", Findings: tc.diagnostic}}
		p, m, err := BuildOfflineTaskPromptMeasured("generic", contracts.PlanTask{ID: "T", ExpectedFiles: []string{"reader.go"}}, nil, f, "")
		if err != nil || m.FeedbackBytes > m.FeedbackReserveBytes {
			t.Fatalf("composition failed: %v", err)
		}
		if strings.Contains(p, "advisory=api_contract") != tc.api {
			t.Errorf("classification: %s", tc.diagnostic)
		}
		if tc.api {
			for _, want := range []string{"pinned API", "single vs grouped effects", "separate setup", "never change expectations just to pass", tc.diagnostic} {
				if !strings.Contains(p, want) {
					t.Errorf("missing %q", want)
				}
			}
			if strings.Index(p, tc.diagnostic) > strings.Index(p, "ok pkg") {
				t.Error("compiler evidence buried behind package noise")
			}
		}
		if f[0].Findings[:2] != "ok" {
			t.Error("mutated recorded feedback")
		}
	}
}
