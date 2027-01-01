package phaseb

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func validWallPlan() contracts.Plan {
	return contracts.Plan{
		SchemaVersion: contracts.SchemaVersion,
		Requirements:  []contracts.Requirement{{ID: "FR-01", Text: "app", AcceptanceCriteria: "app"}},
		Tasks: []contracts.PlanTask{{
			ID: "t1", Title: "One", DependsOn: []string{}, RequirementIDs: []string{"FR-01"},
			AcceptanceCriteria: []string{"app"}, ExpectedFiles: []string{"a.txt"}, Verification: []string{"go version"},
		}},
		Risks: []string{}, OpenQuestions: []string{},
	}
}

func planRequestFor(t *testing.T, root, runID string, plan *contracts.Plan) orchestrator.PlanRequest {
	t.Helper()
	return orchestrator.PlanRequest{
		RunID: runID, PRDMarkdown: "| FR-01 | App | app |\n", RunDir: filepath.Join(root, runID),
		WorkspaceRoot: root, DeterministicPlan: plan, RequireApproval: true, MaxAttempts: 1, CorrelationID: "test",
	}
}

func TestCampaignSecondCSlotPausesOnlyWhenHistoricalEffectsResolved(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	invalid := validWallPlan()
	invalid.Tasks[0].ExpectedFiles = []string{"engine/parser/ (duplicate counting helper, if needed)"}
	if _, err := orchestrator.PlanRun(ctx, db, nil, planRequestFor(t, root, "run-a", &invalid)); err == nil || !strings.Contains(err.Error(), "unsafe expected_files") {
		t.Fatalf("invalid first C plan: %v", err)
	}
	var effects, intents, incidents int
	if err := db.QueryRowContext(ctx, `SELECT (SELECT COUNT(*) FROM execution_effects),(SELECT COUNT(*) FROM execution_intents),(SELECT COUNT(*) FROM execution_incidents)`).Scan(&effects, &intents, &incidents); err != nil {
		t.Fatal(err)
	}
	if effects != 0 || intents != 0 || incidents != 0 {
		t.Fatalf("rejected first C plan left durable state: effects=%d intents=%d incidents=%d", effects, intents, incidents)
	}
	budget := func(runID string) {
		t.Helper()
		if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			return db.CreateBudget(ctx, conn, storage.Budget{RunID: runID, MaxAttempts: 1, MaxWallSeconds: 60, WallSemantics: storage.WallSemanticsActiveV2})
		}); err != nil {
			t.Fatal(err)
		}
	}
	validA := validWallPlan()
	if _, err := orchestrator.PlanRun(ctx, db, nil, planRequestFor(t, root, "run-b", &validA)); err != nil {
		t.Fatalf("second C plan: %v", err)
	}
	budget("run-b")
	if err := pauseWallAfterPlan(ctx, db, "run-b"); err != nil {
		t.Fatalf("second C plan pause after resolved history: %v", err)
	}

	validB := validWallPlan()
	if _, err := orchestrator.PlanRun(ctx, db, nil, planRequestFor(t, root, "run-c", &validB)); err != nil {
		t.Fatalf("third C plan: %v", err)
	}
	budget("run-c")
	workspaceDir := t.TempDir()
	if _, err := db.PrepareExecutionIntent(ctx, "intent-historical", "run-a", workspaceDir); err != nil {
		t.Fatal(err)
	}
	ref := "refs/vibe/checkpoints/run-a/candidate-intent-historical"
	if _, err := db.ExpectExecutionEffect(ctx, "intent-historical", "candidate", ref, strings.Repeat("a", 40)); err != nil {
		t.Fatal(err)
	}
	if err := pauseWallAfterPlan(ctx, db, "run-c"); err == nil || !strings.Contains(err.Error(), "1 outstanding records") {
		t.Fatalf("historical unresolved effect was ignored: %v", err)
	}
	if _, err := db.RecordExecutionEffect(ctx, "intent-historical", "candidate", ref, 1, strings.Repeat("b", 40)); err != nil {
		t.Fatal(err)
	}
	if err := pauseWallAfterPlan(ctx, db, "run-c"); err != nil {
		t.Fatalf("pause refused after historical effect resolution: %v", err)
	}
}
