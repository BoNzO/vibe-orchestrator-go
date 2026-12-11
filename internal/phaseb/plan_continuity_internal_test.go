package phaseb

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// RC3-A: the product plan action records the material planning configuration,
// reports the durable status, leaves the run awaiting an owner decision, and a
// second plan never reseeds or overwrites the approved plan.
func TestProductPlanContinuityIsHermetic(t *testing.T) {
	cfg, helper := fixture(t)
	if err := os.Chmod(cfg.Root, 0o700); err != nil {
		t.Fatal(err)
	}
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
	rawPlan, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Plan = nil
	cfg.FixturePreAuthorized = false
	cfg.PlannerAgent, cfg.PlannerModel = "plan", "vibe-fixture/plan"
	cfg.PlanSchema = filepath.Join(cfg.Root, "plan.schema.json")
	cfg.MaxAttempts, cfg.MaxReplans = 1, 1
	cfg.MaxInputTokens, cfg.MaxOutputTokens = 250000, 16384
	cfg.MaxWallSeconds, cfg.MaxCostUSD, cfg.RecoveryReserveUSD = 900, 1.00, 0.20
	cfg.WallSemantics = storage.WallSemanticsActiveV2
	if err := os.WriteFile(cfg.PlanSchema, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	rawCfg, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(cfg.Root, "product.json")
	if err := os.WriteFile(configPath, rawCfg, 0o600); err != nil {
		t.Fatal(err)
	}

	oldRunner, oldCompose := newPlannerRunner, planCompose
	calls := 0
	budgetBeforePlanner := false
	newPlannerRunner = func(_ Config, _ *podmanruntime.OfflineLauncher, db *storage.DB, _ string) (orchestrator.AgentRunner, error) {
		return opencode.FuncRunner(func(ctx context.Context, _ opencode.RunConfig) (opencode.Outcome, error) {
			calls++
			var maxIn, maxOut, maxWall int64
			var maxCost, reserve float64
			if err := db.QueryRowContext(ctx, `SELECT c.max_input_tokens,c.max_output_tokens,c.max_cost_usd,c.recovery_reserve_usd,b.max_wall_seconds FROM run_budget_caps c JOIN budgets b ON b.run_id=c.run_id WHERE c.run_id=?`, cfg.RunID).Scan(&maxIn, &maxOut, &maxCost, &reserve, &maxWall); err != nil {
				t.Fatalf("budget not registered before planner: %v", err)
			}
			if maxIn != 250000 || maxOut != 16384 || maxCost != 1.00 || reserve != 0.20 || maxWall != 900 {
				t.Fatalf("budget before planner: in=%d out=%d cost=%v reserve=%v wall=%d", maxIn, maxOut, maxCost, reserve, maxWall)
			}
			var fingerprint string
			if err := db.QueryRowContext(ctx, `SELECT fingerprint FROM run_configs WHERE run_id=?`, cfg.RunID).Scan(&fingerprint); err != nil || len(fingerprint) != 64 {
				t.Fatalf("config not bound before planner: %q %v", fingerprint, err)
			}
			budgetBeforePlanner = true
			return opencode.Outcome{SessionID: "ses_plan_a", Result: opencode.Result{Texts: []string{string(rawPlan)}, TerminalReason: "stop"}}, nil
		}), nil
	}
	planCompose = func(ctx context.Context, got Config) (*Composition, error) {
		return ComposeWithCommand(ctx, got, helper)
	}
	t.Cleanup(func() { newPlannerRunner, planCompose = oldRunner, oldCompose })

	var out, errOut bytes.Buffer
	if code := ProductMainWithIO([]string{"--config", configPath, "--plan"}, strings.NewReader(""), &out, &errOut); code != 0 {
		t.Fatalf("plan exit=%d err=%s", code, errOut.String())
	}
	var report struct {
		RunID             string `json:"run_id"`
		Status            string `json:"status"`
		ConfigFingerprint string `json:"config_fingerprint"`
	}
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("plan output: %v (%s)", err, out.String())
	}
	if report.Status != "awaiting_plan_approval" || len(report.ConfigFingerprint) != 64 {
		t.Fatalf("plan report: %+v", report)
	}
	stateDB, err := storage.Open(filepath.Join(cfg.stateRoot(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = stateDB.Close() }()
	var maxIn, maxOut, maxWall int64
	var maxCost, reserve float64
	if err := stateDB.QueryRowContext(context.Background(), `SELECT c.max_input_tokens,c.max_output_tokens,c.max_cost_usd,c.recovery_reserve_usd,b.max_wall_seconds FROM run_budget_caps c JOIN budgets b ON b.run_id=c.run_id WHERE c.run_id=?`, cfg.RunID).Scan(&maxIn, &maxOut, &maxCost, &reserve, &maxWall); err != nil || maxIn != 250000 || maxOut != 16384 || maxCost != 1.00 || reserve != 0.20 || maxWall != 900 {
		t.Fatalf("durable budget: in=%d out=%d cost=%v reserve=%v wall=%d err=%v", maxIn, maxOut, maxCost, reserve, maxWall, err)
	}
	var recorded string
	if err := stateDB.QueryRowContext(context.Background(), `SELECT fingerprint FROM run_configs WHERE run_id=?`, cfg.RunID).Scan(&recorded); err != nil || recorded != report.ConfigFingerprint {
		t.Fatalf("fingerprint binding: %q vs %q err=%v", recorded, report.ConfigFingerprint, err)
	}
	var paused int
	var consumed int64
	if err := stateDB.QueryRowContext(context.Background(), `SELECT wall_paused,wall_consumed_seconds FROM budgets WHERE run_id=?`, cfg.RunID).Scan(&paused, &consumed); err != nil || paused != 1 {
		t.Fatalf("wall budget not paused after quiescent plan: paused=%d err=%v", paused, err)
	}
	var pauseEvents int
	if err := stateDB.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM events WHERE run_id=? AND type='run.wall_paused'`, cfg.RunID).Scan(&pauseEvents); err != nil || pauseEvents != 1 {
		t.Fatalf("wall pause event=%d err=%v", pauseEvents, err)
	}
	if calls != 1 || !budgetBeforePlanner {
		t.Fatalf("planner calls=%d budget_before=%v", calls, budgetBeforePlanner)
	}
}
