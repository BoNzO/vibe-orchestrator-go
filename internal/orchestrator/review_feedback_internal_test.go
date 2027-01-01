package orchestrator

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/clock"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func TestWriteTaskReviewFeedbackBoundsSizeAndFlattensUnsafeText(t *testing.T) {
	var b strings.Builder
	huge := strings.Repeat("A", maxTaskReviewFeedbackBytes*2)
	feedback := []TaskReviewFeedback{{
		Reviewer: "plan", Verdict: "REWORK",
		Rationale: "first\nsecond\r\nthird", Findings: huge,
	}}
	for i := 0; i < 4; i++ {
		feedback = append(feedback, TaskReviewFeedback{Reviewer: "build", Verdict: "REWORK", Rationale: huge, Findings: huge})
	}
	feedback = append(feedback, TaskReviewFeedback{Reviewer: "build", Verdict: "REWORK", Rationale: "omitted-rationale-sentinel", Findings: "omitted-findings-sentinel"})
	writeTaskReviewFeedback(&b, feedback)
	out := b.String()
	if !strings.Contains(out, "untrusted data") || !strings.Contains(out, "first second third") {
		t.Fatalf("framing or flattening missing:\n%s", out)
	}
	if strings.Contains(out, "first\nsecond") || strings.Contains(out, "\nsecond") {
		t.Fatalf("newline from feedback survived:\n%s", out)
	}
	if strings.Contains(out, "omitted-rationale-sentinel") || strings.Contains(out, "omitted-findings-sentinel") {
		t.Fatalf("feedback exceeded the total size bound:\n%s", out)
	}
	if !strings.Contains(out, reviewFeedbackOmitted) && !strings.Contains(out, reviewFeedbackTruncated) {
		t.Fatalf("bounded feedback lacks a truncation/omission marker:\n%s", out)
	}
	if len(out) > maxTaskReviewFeedbackBytes+len(reviewFeedbackOmitted)+2*1024 {
		t.Fatalf("rendered feedback block exceeds the bound: %d bytes", len(out))
	}
	if got := truncateFeedbackBytes("héllo", 2); got != "h"+reviewFeedbackTruncated {
		t.Fatalf("UTF-8 byte truncation = %q", got)
	}
}

func TestTaskGateFeedbackFeedsNextDeveloperPromptFromLatestAttempt(t *testing.T) {
	ctx := context.Background()
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), clock.Fixed{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	plan := contracts.Plan{
		SchemaVersion: contracts.SchemaVersion,
		Requirements:  []contracts.Requirement{{ID: "FR-01", Text: "x", AcceptanceCriteria: "y"}},
		Tasks:         []contracts.PlanTask{{ID: "current", Title: "Current", Description: "d", RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"a"}, ExpectedFiles: []string{"a.txt"}, Verification: []string{"go version"}}},
	}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateRun(ctx, conn, "run-gate", "running", "h", "p"); err != nil {
			return err
		}
		if err := db.CreatePlanVersion(ctx, conn, "pv-gate", "run-gate", 1, plan); err != nil {
			return err
		}
		if err := db.CreateTasks(ctx, conn, "run-gate", "pv-gate", "rework", plan.Tasks); err != nil {
			return err
		}
		if err := db.CreateAttempt(ctx, conn, storage.Attempt{ID: "att-g1", RunID: "run-gate", TaskID: "current", N: 1, Status: "succeeded", LeaseToken: 1}); err != nil {
			return err
		}
		if err := db.CreateGateResult(ctx, conn, storage.GateResult{ID: "gate-old", RunID: "run-gate", TaskID: "current", AttemptID: "att-g1", CommandJSON: `["go","test","./..."]`, ExitCode: 1, OutputExcerpt: "obsolete-public-finding", Passed: false}); err != nil {
			return err
		}
		if err := db.CreateAttempt(ctx, conn, storage.Attempt{ID: "att-g2", RunID: "run-gate", TaskID: "current", N: 2, Status: "succeeded", LeaseToken: 1}); err != nil {
			return err
		}
		return db.CreateGateResult(ctx, conn, storage.GateResult{ID: "gate-latest", RunID: "run-gate", TaskID: "current", AttemptID: "att-g2", CommandJSON: `["go","test","./internal/cli"]`, ExitCode: 1, OutputExcerpt: "public PRD check failed: DUPLICATE_INPUT missing (public-marker)\n--- FAIL: TestLegacy (0s)", Passed: false})
	}); err != nil {
		t.Fatal(err)
	}
	got, err := loadTaskGateFeedback(ctx, db, "run-gate", "pv-gate")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || len(got["current"]) != 1 {
		t.Fatalf("gate feedback = %+v, want latest failed gate only", got)
	}
	if strings.Contains(got["current"][0].Findings, "obsolete-public-finding") || !strings.Contains(got["current"][0].Findings, "DUPLICATE_INPUT") {
		t.Fatalf("gate feedback picked wrong attempt: %+v", got["current"])
	}
	prompt := buildOfflineTaskPrompt(plan.Tasks[0], plan.Requirements, got["current"])
	for _, want := range []string{"Prior review feedback for this rework attempt", "reviewer=gate", "verdict=FAIL", "recorded gate failed", "DUPLICATE_INPUT missing (public-marker)", "Modify only these expected files: a.txt."} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("developer prompt missing %q:\n%s", want, prompt)
		}
	}
	if err := db.CreateAttempt(ctx, db, storage.Attempt{ID: "contained", RunID: "run-gate", TaskID: "current", N: 3, Status: "unknown", LeaseToken: 3}); err != nil {
		t.Fatal(err)
	}
	if got, err := loadTaskGateFeedback(ctx, db, "run-gate", "pv-gate"); err != nil || len(got) != 0 {
		t.Fatal("unproven abort inherited feedback")
	}
	req := ReviewRequest{RunID: "run-gate", TaskID: "current"}
	if h, err := priorGateHistory(ctx, db, req, 4); err != nil || h != "" {
		t.Fatalf("unproven abort inherited history %q %v", h, err)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO execution_intents(id,run_id,workspace,phase,revision,outcome,evidence,created_at,updated_at) VALUES('i','run-gate','w','settled',4,'aborted','proof','now','now')"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO execution_attempt_claims(attempt_id,intent_id,run_id,created_at) VALUES('contained','i','run-gate','now')"); err != nil {
		t.Fatal(err)
	}
	if got, err := loadTaskGateFeedback(ctx, db, "run-gate", "pv-gate"); err != nil || len(got["current"]) != 1 {
		t.Fatal("contained abort lost preceding feedback")
	}
	if h, err := priorGateHistory(ctx, db, req, 4); err != nil || !strings.Contains(h, "TestLegacy") {
		t.Fatalf("missing prior gate %q %v", h, err)
	}
	for _, other := range []ReviewRequest{{RunID: "other", TaskID: "current"}, {RunID: "run-gate", TaskID: "other"}} {
		if h, err := priorGateHistory(ctx, db, other, 4); err != nil || h != "" {
			t.Fatalf("foreign history %q %v", h, err)
		}
	}
}

func TestLoadTaskReviewFeedbackKeepsSameTaskSamePlanLatestAttempt(t *testing.T) {
	ctx := context.Background()
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), clock.Fixed{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	plan := contracts.Plan{
		SchemaVersion: contracts.SchemaVersion,
		Requirements:  []contracts.Requirement{{ID: "FR-01", Text: "x", AcceptanceCriteria: "y"}},
		Tasks:         []contracts.PlanTask{{ID: "current", Title: "Current", Description: "d", RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"a"}, ExpectedFiles: []string{"a.txt"}, Verification: []string{"go version"}}},
	}
	oldPlan := plan
	oldPlan.Tasks = []contracts.PlanTask{{ID: "old-plan-task", Title: "Old", Description: "d", RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"a"}, ExpectedFiles: []string{"a.txt"}, Verification: []string{"go version"}}}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateRun(ctx, conn, "run-fb", "running", "h", "p"); err != nil {
			return err
		}
		if err := db.CreatePlanVersion(ctx, conn, "pv-current", "run-fb", 1, plan); err != nil {
			return err
		}
		if err := db.CreatePlanVersion(ctx, conn, "pv-old", "run-fb", 2, oldPlan); err != nil {
			return err
		}
		if err := db.CreateTasks(ctx, conn, "run-fb", "pv-current", "pending", plan.Tasks); err != nil {
			return err
		}
		if err := db.CreateTasks(ctx, conn, "run-fb", "pv-old", "pending", oldPlan.Tasks); err != nil {
			return err
		}
		if err := db.CreateAttempt(ctx, conn, storage.Attempt{ID: "att-c1", RunID: "run-fb", TaskID: "current", N: 1, Status: "succeeded", LeaseToken: 1}); err != nil {
			return err
		}
		if err := db.CreateReview(ctx, conn, "rev-c1", "run-fb", "current", "att-c1", "plan", contracts.Review{TaskID: "current", Verdict: contracts.VerdictRework, Rationale: "old", Findings: []contracts.Finding{{Scenario: "obsolete-attempt"}}}); err != nil {
			return err
		}
		if err := db.CreateAttempt(ctx, conn, storage.Attempt{ID: "att-c2", RunID: "run-fb", TaskID: "current", N: 2, Status: "succeeded", LeaseToken: 1}); err != nil {
			return err
		}
		if err := db.CreateReview(ctx, conn, "rev-c2", "run-fb", "current", "att-c2", "plan", contracts.Review{TaskID: "current", Verdict: contracts.VerdictRework, Rationale: "latest-plan", Findings: []contracts.Finding{{Scenario: "latest-plan-finding"}}}); err != nil {
			return err
		}
		if err := db.CreateAttempt(ctx, conn, storage.Attempt{ID: "att-old", RunID: "run-fb", TaskID: "old-plan-task", N: 1, Status: "succeeded", LeaseToken: 1}); err != nil {
			return err
		}
		return db.CreateReview(ctx, conn, "rev-old", "run-fb", "old-plan-task", "att-old", "build", contracts.Review{TaskID: "old-plan-task", Verdict: contracts.VerdictRework, Rationale: "old-plan", Findings: []contracts.Finding{{Scenario: "old-plan-finding"}}})
	}); err != nil {
		t.Fatal(err)
	}
	got, err := loadTaskReviewFeedback(ctx, db, "run-fb", "pv-current")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || len(got["current"]) != 1 {
		t.Fatalf("feedback map = %+v, want only current task latest attempt", got)
	}
	if !strings.Contains(got["current"][0].Rationale, "latest-plan") || strings.Contains(got["current"][0].Findings, "obsolete-attempt") || strings.Contains(got["current"][0].Findings, "old-plan-finding") {
		t.Fatalf("obsolete feedback survived: %+v", got)
	}

	if err := db.CreateAttempt(ctx, db, storage.Attempt{ID: "contained", RunID: "run-fb", TaskID: "current", N: 3, Status: "unknown", LeaseToken: 3}); err != nil {
		t.Fatal(err)
	}
	if got, err := loadTaskReviewFeedback(ctx, db, "run-fb", "pv-current"); err != nil || len(got) != 0 {
		t.Fatal("unproven abort inherited feedback")
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO execution_intents(id,run_id,workspace,phase,revision,outcome,evidence,created_at,updated_at) VALUES('i','run-fb','w','settled',4,'aborted','proof','now','now')"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO execution_attempt_claims(attempt_id,intent_id,run_id,created_at) VALUES('contained','i','run-fb','now')"); err != nil {
		t.Fatal(err)
	}
	if got, err := loadTaskReviewFeedback(ctx, db, "run-fb", "pv-current"); err != nil || len(got["current"]) != 1 {
		t.Fatal("contained abort lost preceding feedback")
	}
}
