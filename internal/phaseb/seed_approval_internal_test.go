package phaseb

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// I115: the seeded plan decision is explicit: a deterministic (owner-supplied)
// plan is approved, an agentic plan only inside a pre-authorized fixture, and
// an agentic product plan waits for the owner.
func TestSeededPlanApprovalMatrix(t *testing.T) {
	cases := []struct {
		deterministic, fixture bool
		approve                bool
		approver, reason       string
	}{
		{true, false, true, "owner", "owner-supplied deterministic plan"},
		{true, true, true, "owner", "owner-supplied deterministic plan"}, // rejected by Validate, never reached
		{false, true, true, "fixture-preauthorized", "fixture-preauthorized agentic plan"},
		{false, false, false, "", ""},
	}
	for _, c := range cases {
		approve, approver, reason := seededPlanApproval(c.deterministic, c.fixture)
		if approve != c.approve || approver != c.approver || reason != c.reason {
			t.Fatalf("deterministic=%v fixture=%v => %v %q %q, want %v %q %q",
				c.deterministic, c.fixture, approve, approver, reason, c.approve, c.approver, c.reason)
		}
	}
}

// I115: Seed records the owner decision for a deterministic plan with the
// explicit reason; the run leaves the awaiting-approval state.
func TestSeedDeterministicPlanIsApproved(t *testing.T) {
	cfg, _ := fixture(t)
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	comp := &Composition{DB: db, Config: cfg, Verify: fixtureVerifyRuntime{image: "fixture"}}
	if err := comp.Seed(context.Background()); err != nil {
		t.Fatal(err)
	}
	run, err := db.GetRun(context.Background(), db, cfg.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if run.Status == string(orchestrator.RunAwaitingPlanApproval) {
		t.Fatalf("deterministic plan left awaiting approval")
	}
	var id, status, by, reason string
	if err := db.QueryRowContext(context.Background(), `SELECT id,status,decided_by,reason FROM approvals WHERE run_id=?`, cfg.RunID).Scan(&id, &status, &by, &reason); err != nil {
		t.Fatal(err)
	}
	if status != "approved" || by != "owner" || reason != "owner-supplied deterministic plan" {
		t.Fatalf("decision: status=%s by=%s reason=%q", status, by, reason)
	}
}

// I115: an agentic plan that cannot be produced records no owner decision at
// all; the fixture flag is the only path to an automatic approval.
func TestSeedAgenticWithoutFixtureRecordsNoApproval(t *testing.T) {
	cfg, _ := fixture(t)
	cfg.Plan = nil
	cfg.PlannerAgent, cfg.PlannerModel, cfg.PlanSchema = "plan", "vibe-fixture/plan", filepath.Join(cfg.Root, "plan.schema.json")
	cfg.FixturePreAuthorized = false
	if err := cfg.Validate(); err != nil {
		t.Fatalf("agentic config without fixture flag must be valid: %v", err)
	}
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	comp := &Composition{DB: db, Config: cfg}
	if err := comp.Seed(context.Background()); err == nil {
		t.Fatal("agentic seed without a planner unexpectedly succeeded")
	}
	var decided int
	if err := db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM approvals WHERE run_id=? AND status IN ('approved','rejected')`, cfg.RunID).Scan(&decided); err != nil {
		t.Fatal(err)
	}
	if decided != 0 {
		t.Fatalf("implicit owner decision recorded: %d", decided)
	}
}

// I115: pre-authorization is a fixture perimeter for agentic plans only.
func TestValidateRejectsFixturePreAuthorizationOnDeterministicPlan(t *testing.T) {
	cfg, _ := fixture(t)
	cfg.FixturePreAuthorized = true
	if err := cfg.Validate(); err == nil {
		t.Fatal("fixture pre-authorization accepted for a deterministic plan")
	}
}

// I115: an authorized fixture approves its own X plan under a fixture actor,
// never as the owner, and the run proceeds through the normal lifecycle.
func TestSeedFixtureApprovalUsesFixtureActorAndProceeds(t *testing.T) {
	cfg, helper := fixture(t)
	cfg.Plan = nil
	cfg.FixturePreAuthorized = true
	cfg.PlannerAgent, cfg.PlannerModel, cfg.PlanSchema = "plan", "vibe-fixture/plan", filepath.Join(cfg.Root, "plan.schema.json")
	if err := os.WriteFile(cfg.PlanSchema, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	plan := contracts.Plan{SchemaVersion: contracts.SchemaVersion,
		Requirements: []contracts.Requirement{{ID: "FR-01", Text: "app", AcceptanceCriteria: "app"}},
		Tasks: []contracts.PlanTask{{ID: "t1", Title: "A", Description: "do A", DependsOn: []string{},
			RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"A"},
			ExpectedFiles: []string{"a.txt"}, Verification: []string{"go version"}}},
		Risks: []string{}, OpenQuestions: []string{}}
	raw, _ := json.Marshal(plan)
	old := newPlannerRunner
	newPlannerRunner = func(Config, *podmanruntime.OfflineLauncher, *storage.DB, string) (orchestrator.AgentRunner, error) {
		return opencode.FuncRunner(func(context.Context, opencode.RunConfig) (opencode.Outcome, error) {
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
	run, err := comp.DB.GetRun(context.Background(), comp.DB, cfg.RunID)
	if err != nil || run.Status != "ready" {
		t.Fatalf("run=%+v err=%v", run, err)
	}
	var by, reason string
	if err := comp.DB.QueryRowContext(context.Background(), `SELECT decided_by, reason FROM approvals WHERE run_id=?`, cfg.RunID).Scan(&by, &reason); err != nil {
		t.Fatal(err)
	}
	if by == "owner" {
		t.Fatal("fixture approval attributed to the owner")
	}
	if by != "fixture-preauthorized" || reason != "fixture-preauthorized agentic plan" {
		t.Fatalf("decision by=%q reason=%q", by, reason)
	}
}

// I115: the supported product path never approves a plan implicitly; an owner
// decision on a pending agentic plan uses the normal lifecycle and unblocks it.
func TestOwnerApprovalLifecycleUnblocksPendingAgenticPlan(t *testing.T) {
	cfg, _ := fixture(t)
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	runDir := cfg.runDir()
	if err := os.MkdirAll(runDir, 0o700); err != nil {
		t.Fatal(err)
	}
	schema := filepath.Join(cfg.Root, "plan.schema.json")
	if err := os.WriteFile(schema, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	plan := contracts.Plan{SchemaVersion: contracts.SchemaVersion,
		Requirements: []contracts.Requirement{{ID: "FR-01", Text: "app", AcceptanceCriteria: "app"}},
		Tasks: []contracts.PlanTask{{ID: "t1", Title: "A", Description: "do A", DependsOn: []string{},
			RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"A"},
			ExpectedFiles: []string{"a.txt"}, Verification: []string{"go version"}}},
		Risks: []string{}, OpenQuestions: []string{}}
	raw, _ := json.Marshal(plan)
	runner := opencode.FuncRunner(func(context.Context, opencode.RunConfig) (opencode.Outcome, error) {
		return opencode.Outcome{SessionID: "ses_plan_x", Result: opencode.Result{Texts: []string{string(raw)}, TerminalReason: "stop"}}, nil
	})
	planned, err := orchestrator.PlanRun(context.Background(), db, runner, orchestrator.PlanRequest{
		RunID: cfg.RunID, PRDMarkdown: cfg.PRD, RunDir: runDir, WorkspaceRoot: cfg.Root,
		Hardened: true, OfflineScope: &orchestrator.OfflineScope{Workspace: cfg.Source, Baseline: cfg.Baseline},
		MaxAttempts: 1, CorrelationID: "phaseb", RequireApproval: true,
		Agent: "plan", Model: "vibe-fixture/plan", SchemaRef: schema, Executable: cfg.Podman,
		Timeout: time.Minute, MaxOutputBytes: 8 << 20,
	})
	if err != nil {
		t.Fatal(err)
	}
	run, err := db.GetRun(context.Background(), db, cfg.RunID)
	if err != nil || run.Status != string(orchestrator.RunAwaitingPlanApproval) {
		t.Fatalf("pending run=%+v err=%v", run, err)
	}
	if err := orchestrator.ApprovePlan(context.Background(), db, nil, cfg.RunID, planned.ApprovalID, "owner", true, "owner decision", "test"); err != nil {
		t.Fatal(err)
	}
	run, err = db.GetRun(context.Background(), db, cfg.RunID)
	if err != nil || run.Status != string(orchestrator.RunReady) {
		t.Fatalf("approved run=%+v err=%v", run, err)
	}
	var by string
	if err := db.QueryRowContext(context.Background(), `SELECT decided_by FROM approvals WHERE id=?`, planned.ApprovalID).Scan(&by); err != nil || by != "owner" {
		t.Fatalf("owner decision not recorded: %q %v", by, err)
	}
}

func TestR16SeedChecksRealProjectMessageBeforeApproval(t *testing.T) {
	cfg, _ := fixture(t)
	cfg.Project = "P4"
	// Exactly fills the base budget with the short planner ID. Only
	// namespacing the ID at acceptance exposes the runtime overflow.
	measure := func(msg string) orchestrator.PromptMetrics {
		_, m, err := orchestrator.BuildOfflineTaskPromptMeasured(cfg.Project, cfg.Plan.Tasks[0], cfg.Plan.Requirements, nil, msg)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	cfg.Message = strings.Repeat("x", 7601-measure("x").TotalBytes)
	if measure(cfg.Message).TotalBytes != 7600 {
		t.Fatal("short task must fit")
	}
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err = db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	comp := &Composition{DB: db, Config: cfg, Verify: fixtureVerifyRuntime{image: "fixture"}}
	err = comp.Seed(ctx)
	if err == nil || !strings.Contains(err.Error(), "budget_bytes=7600") {
		t.Fatalf("expected P4 preflight rejection: %v", err)
	}
	if n, err := db.CountPlanVersions(ctx, db, cfg.RunID); err != nil || n != 0 {
		t.Fatalf("plan persisted: %d %v", n, err)
	}
}
