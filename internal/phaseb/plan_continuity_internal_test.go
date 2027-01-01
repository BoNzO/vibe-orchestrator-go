package phaseb

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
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

	oldRunner, oldCompose, oldRunCompose := newPlannerRunner, planCompose, runCompose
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
	t.Cleanup(func() { newPlannerRunner, planCompose, runCompose = oldRunner, oldCompose, oldRunCompose })

	var out, errOut bytes.Buffer
	if code := ProductMainWithIO([]string{"--config", configPath, "--plan"}, strings.NewReader(""), &out, &errOut); code != 0 {
		t.Fatalf("plan exit=%d err=%s", code, errOut.String())
	}
	var report struct {
		RunID              string `json:"run_id"`
		Status             string `json:"status"`
		ConfigFingerprint  string `json:"config_fingerprint"`
		PlanMaterialSHA256 string `json:"plan_material_sha256"`
	}
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("plan output: %v (%s)", err, out.String())
	}
	if report.Status != "awaiting_plan_approval" || len(report.ConfigFingerprint) != 64 || len(report.PlanMaterialSHA256) != 64 {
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

	ctx := context.Background()
	db, err := storage.Open(filepath.Join(cfg.stateRoot(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	run, err := db.GetRun(ctx, db, cfg.RunID)
	if err != nil || run.Status != "awaiting_plan_approval" {
		t.Fatalf("durable run=%+v err=%v", run, err)
	}
	var approvals, attempts int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM approvals WHERE run_id=? AND status IN ('approved','rejected')`, cfg.RunID).Scan(&approvals); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM attempts WHERE run_id=?`, cfg.RunID).Scan(&attempts); err != nil {
		t.Fatal(err)
	}
	if approvals != 0 || attempts != 0 {
		t.Fatalf("plan decided or executed before approval: approvals=%d attempts=%d", approvals, attempts)
	}
	payload, digest, err := LatestPlanMaterial(ctx, db, cfg.RunID)
	if err != nil || digest != report.PlanMaterialSHA256 {
		t.Fatalf("material digest mismatch: %v %s vs %s", err, digest, report.PlanMaterialSHA256)
	}
	var material planMaterial
	if err := json.Unmarshal([]byte(payload), &material); err != nil || material.PlannerAgent != "plan" || material.PlannerModel != "vibe-fixture/plan" || material.Deterministic {
		t.Fatalf("material payload: %+v err=%v", material, err)
	}
	version := run.PlanVersionID

	// Approve the actual plan version, then prove a second plan cannot reseed or
	// overwrite it.
	var approvalID string
	if err := db.QueryRowContext(ctx, `SELECT id FROM approvals WHERE run_id=? AND status='pending'`, cfg.RunID).Scan(&approvalID); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.ApprovePlan(ctx, db, nil, cfg.RunID, approvalID, "owner", true, "owner approval of agentic plan", ""); err != nil {
		t.Fatal(err)
	}
	if run, err := db.GetRun(ctx, db, cfg.RunID); err != nil || run.Status != "ready" || run.PlanVersionID != version {
		t.Fatalf("approved run=%+v err=%v", run, err)
	}
	// Reopen through the product run action. The transport constructor is a
	// deterministic marker after Seed and config validation, before any worker.
	runCompose = func(ctx context.Context, got Config) (*Composition, error) {
		comp, err := ComposeWithCommand(ctx, got, helper)
		if err != nil {
			return nil, err
		}
		comp.newGuest = func() (*exec.Cmd, error) { return nil, errors.New("approved guest dispatch reached") }
		return comp, nil
	}
	errOut.Reset()
	if code := ProductMainWithIO([]string{"--config", configPath, "--run"}, strings.NewReader(""), &out, &errOut); code == 0 || !strings.Contains(errOut.String(), "approved guest dispatch reached") {
		t.Fatalf("approved run did not reach guest dispatch: exit=%d err=%s", code, errOut.String())
	}
	if calls != 1 {
		t.Fatalf("planner replayed on run: %d calls", calls)
	}
	if err := os.WriteFile(cfg.PlanSchema, []byte(`{"changed":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	errOut.Reset()
	if code := ProductMainWithIO([]string{"--config", configPath, "--run"}, strings.NewReader(""), &out, &errOut); code == 0 || strings.Contains(errOut.String(), "approved guest dispatch reached") {
		t.Fatalf("changed schema reached guest: exit=%d err=%s", code, errOut.String())
	}
	if err := os.WriteFile(cfg.PlanSchema, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	errOut.Reset()
	if code := ProductMainWithIO([]string{"--config", configPath, "--plan"}, strings.NewReader(""), &out, &errOut); code == 0 {
		t.Fatal("second plan reseeded an approved run")
	}
	if run, err := db.GetRun(ctx, db, cfg.RunID); err != nil || run.Status != "ready" || run.PlanVersionID != version {
		t.Fatalf("reseed changed the approved plan: %+v err=%v", run, err)
	}
	if _, digest2, err := LatestPlanMaterial(ctx, db, cfg.RunID); err != nil || digest2 != report.PlanMaterialSHA256 {
		t.Fatalf("reseed rewrote plan material: %s err=%v", digest2, err)
	}
	if err := orchestrator.EnsureRunConfig(ctx, db, cfg.RunID, strings.Repeat("a", 64), orchestrator.ActorOrchestrator, "test"); err == nil {
		t.Fatal("recorded configuration was mutable")
	}

	// The approved run is resumed through the same composition: Seed reuses the
	// durable plan and does not create a new plan version or material event.
	comp, err := ComposeWithCommand(ctx, cfg, helper)
	if err != nil {
		t.Fatalf("compose for resume: %v", err)
	}
	defer func() { _ = comp.Close() }()
	if err := comp.Seed(ctx); err != nil {
		t.Fatalf("resume seed: %v", err)
	}
	resumed, err := comp.DB.GetRun(ctx, comp.DB, cfg.RunID)
	if err != nil || resumed.Status != "ready" || resumed.PlanVersionID != version {
		t.Fatalf("resume changed the run: %+v err=%v", resumed, err)
	}
	var materialEvents int
	if err := comp.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM events WHERE run_id=? AND type=?`, cfg.RunID, planMaterialEvent).Scan(&materialEvents); err != nil || materialEvents != 1 {
		t.Fatalf("plan material events=%d err=%v", materialEvents, err)
	}

	// Material planning inputs are bound: a changed schema content or PRD
	// blocks the resume instead of silently reusing the approved plan.
	if err := os.WriteFile(cfg.PlanSchema, []byte(`{"changed":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := LatestPlanMaterial(ctx, comp.DB, cfg.RunID); err != nil {
		t.Fatal(err)
	}
	if err := comp.Seed(ctx); err == nil {
		t.Fatal("resume accepted a changed planning schema")
	}
	if err := os.WriteFile(cfg.PlanSchema, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	comp.Config.PRD = cfg.PRD + "\nFR-02: changed\n"
	if err := comp.Seed(ctx); err == nil {
		t.Fatal("resume accepted a changed PRD")
	}
	comp.Config.PRD = cfg.PRD
	if err := comp.Seed(ctx); err != nil {
		t.Fatalf("resume after restoring material inputs: %v", err)
	}
}

// RC3-LIVE-A: the product entry refuses to plan without finite budget maxima.
func TestProductPlanRequiresBoundedBudget(t *testing.T) {
	cfg, _ := fixture(t)
	cfg.Plan = nil
	cfg.PlannerAgent, cfg.PlannerModel = "plan", "vibe-fixture/plan"
	cfg.PlanSchema = filepath.Join(cfg.Root, "plan.schema.json")
	if err := os.WriteFile(cfg.PlanSchema, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(cfg.Root, "unbounded.json")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := ProductMainWithIO([]string{"--config", path, "--plan"}, strings.NewReader(""), &out, &errOut); code == 0 {
		t.Fatal("unbounded product plan accepted")
	}
	if !strings.Contains(errOut.String(), "bounded budget limits") && !strings.Contains(errOut.String(), "active wall semantics") {
		t.Fatalf("unexpected refusal: %s", errOut.String())
	}
}

// RC3-LIVE-A: bounded maxima without versioned wall semantics are refused.
func TestProductPlanRequiresActiveWallSemantics(t *testing.T) {
	cfg, _ := fixture(t)
	cfg.Plan = nil
	cfg.PlannerAgent, cfg.PlannerModel = "plan", "vibe-fixture/plan"
	cfg.PlanSchema = filepath.Join(cfg.Root, "plan.schema.json")
	if err := os.WriteFile(cfg.PlanSchema, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg.MaxAttempts, cfg.MaxReplans = 1, 1
	cfg.MaxInputTokens, cfg.MaxOutputTokens = 250000, 16384
	cfg.MaxWallSeconds, cfg.MaxCostUSD, cfg.RecoveryReserveUSD = 900, 1.00, 0.20
	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(cfg.Root, "no-semantics.json")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := ProductMainWithIO([]string{"--config", path, "--plan"}, strings.NewReader(""), &out, &errOut); code == 0 {
		t.Fatal("plan without active wall semantics accepted")
	}
	if !strings.Contains(errOut.String(), "active wall semantics") {
		t.Fatalf("unexpected refusal: %s", errOut.String())
	}
}
