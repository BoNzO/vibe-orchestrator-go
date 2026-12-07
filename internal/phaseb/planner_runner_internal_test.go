package phaseb

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func TestValidateAcceptsAgenticPlannerConfig(t *testing.T) {
	cfg, _ := fixture(t)
	cfg.Plan = nil
	cfg.PlannerAgent = "plan"
	cfg.PlannerModel = "vibe-fixture/plan"
	cfg.PlanSchema = filepath.Join(cfg.Root, "plan.schema.json")
	if err := cfg.Validate(); err != nil {
		t.Fatalf("agentic config rejected: %v", err)
	}
	cfg.PlannerAgent = "build"
	if err := cfg.Validate(); err == nil {
		t.Fatal("writer agent accepted as planner")
	}
	cfg.PlannerAgent = "plan"
	cfg.Plan = &contracts.Plan{SchemaVersion: contracts.SchemaVersion}
	if err := cfg.Validate(); err == nil {
		t.Fatal("dual plan source accepted")
	}
}

func TestSeedAgenticPlanUsesIsolatedRunner(t *testing.T) {
	cfg, helper := fixture(t)
	plan := contracts.Plan{
		SchemaVersion: contracts.SchemaVersion,
		Requirements:  []contracts.Requirement{{ID: "FR-01", Text: "app", AcceptanceCriteria: "app"}},
		Tasks: []contracts.PlanTask{{
			ID: "t1", Title: "A", Description: "do A", DependsOn: []string{},
			RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"A"},
			ExpectedFiles: []string{"a.txt"}, Verification: []string{"go version"},
		}},
		Risks: []string{}, OpenQuestions: []string{},
	}
	cfg.Plan = nil
	cfg.PlannerAgent = "plan"
	cfg.PlannerModel = "vibe-fixture/plan"
	cfg.PlanSchema = filepath.Join(cfg.Root, "plan.schema.json")
	if err := os.WriteFile(cfg.PlanSchema, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	old := newPlannerRunner
	newPlannerRunner = func(Config, *podmanruntime.OfflineLauncher, *storage.DB, string) (orchestrator.AgentRunner, error) {
		return opencode.FuncRunner(func(context.Context, opencode.RunConfig) (opencode.Outcome, error) {
			calls++
			return opencode.Outcome{SessionID: "ses_plan_x", Result: opencode.Result{Texts: []string{string(raw)}, TerminalReason: "stop"}}, nil
		}), nil
	}
	defer func() { newPlannerRunner = old }()
	comp, err := ComposeWithCommand(context.Background(), cfg, helper)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = comp.Close() }()
	if err := comp.Seed(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("planner calls=%d, want 1", calls)
	}
	run, err := comp.DB.GetRun(context.Background(), comp.DB, cfg.RunID)
	if err != nil || run.Status != "ready" {
		t.Fatalf("run=%+v err=%v", run, err)
	}
}

func TestIsolatedPlannerFailsClosedWithoutDependencies(t *testing.T) {
	cfg, _ := fixture(t)
	cfg.PlannerAgent = "plan"
	cfg.PlannerModel = "vibe-fixture/plan"
	cfg.PlanSchema = filepath.Join(cfg.Root, "plan.schema.json")
	if _, err := newIsolatedPlanner(cfg, nil, nil, t.TempDir()); err == nil {
		t.Fatal("planner without launcher accepted")
	}
	cfg.PlannerAgent = "build"
	if _, err := newIsolatedPlanner(cfg, nil, nil, t.TempDir()); err == nil {
		t.Fatal("writer planner accepted")
	}
}

func TestValidateReviewerConfiguration(t *testing.T) {
	cfg, _ := fixture(t)
	cfg.ReviewerAgent = "plan"
	cfg.ReviewerModel = "vibe-fixture/review"
	if err := cfg.Validate(); err != nil {
		t.Fatalf("read-only reviewer rejected: %v", err)
	}
	cfg.ReviewerAgent = "build"
	if err := cfg.Validate(); err == nil {
		t.Fatal("writer agent accepted as reviewer")
	}
	cfg.ReviewerAgent = "plan"
	cfg.ReviewerModel = ""
	if err := cfg.Validate(); err == nil {
		t.Fatal("reviewer without model accepted")
	}
}

func TestIsolatedReviewerFailsClosedWithoutDependencies(t *testing.T) {
	cfg, _ := fixture(t)
	cfg.ReviewerAgent = "plan"
	cfg.ReviewerModel = "vibe-fixture/review"
	if _, err := newIsolatedReviewer(cfg, nil, nil, t.TempDir()); err == nil {
		t.Fatal("reviewer without launcher accepted")
	}
	cfg.ReviewerAgent = "build"
	if _, err := newIsolatedReviewer(cfg, nil, nil, t.TempDir()); err == nil {
		t.Fatal("writer reviewer accepted")
	}
}

func TestReviewPathArgAndStageFailClosed(t *testing.T) {
	if p, err := reviewPathArg("Read and follow the instructions in /a/b/c.md. Answer.", "instructions in "); err != nil || p != "/a/b/c.md" {
		t.Fatalf("path=%q err=%v", p, err)
	}
	if _, err := reviewPathArg("no marker here", "instructions in "); err == nil {
		t.Fatal("missing marker accepted")
	}
	if _, err := reviewPathArg("instructions in relative.md.", "instructions in "); err == nil {
		t.Fatal("relative path accepted")
	}
	cfg, _ := fixture(t)
	db, err := storage.Open(filepath.Join(cfg.Root, "review.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := copyTrusted(cfg.ReviewSchema, filepath.Join(cfg.Root, "copy.out")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := reviewStage(context.Background(), cfg, db, cfg.runDir(), "Read and follow the instructions in "+filepath.Join(cfg.runDir(), "p.md")+". The JSON must validate against "+filepath.Join(cfg.runDir(), "s.json")+"."); err == nil {
		t.Fatal("review stage without candidate accepted")
	}
}
