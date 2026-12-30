package phaseb

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/testsupport/podmanfixture"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

// hermeticAgentAdapter is the single test-only planner/reviewer adapter. It
// speaks the existing AgentRunner contract and returns deterministic structured
// texts; it does not bypass PlanRun/RunTaskReviews parsing.
type hermeticAgentAdapter struct {
	role string
	text string
}

func (a hermeticAgentAdapter) Run(context.Context, opencode.RunConfig) (opencode.Outcome, error) {
	return opencode.Outcome{
		SessionID: "hermetic-" + a.role,
		Result:    opencode.Result{Texts: []string{a.text}, TerminalReason: "stop"},
	}, nil
}

// TestHermeticPlannerAdapterThroughPlanRun exercises the adapter through the
// real PlanRun parser and durable plan persistence (no manual plan insertion).
func TestHermeticPlannerAdapterThroughPlanRun(t *testing.T) {
	cfg, _ := fixture(t)
	helper := exec.Command("/usr/bin/true")
	if err := os.Chmod(cfg.Root, 0o700); err != nil {
		t.Fatal(err)
	}
	cfg.Plan = nil
	cfg.FixturePreAuthorized = false
	cfg.PlannerAgent, cfg.PlannerModel = "plan", "vibe-fixture/plan"
	cfg.PlanSchema = filepath.Join(cfg.Root, "plan.schema.json")
	if err := os.WriteFile(cfg.PlanSchema, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{cfg.Stages, filepath.Join(cfg.Stages, ".outputs")} {
		if err := os.MkdirAll(p, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	old := newPlannerRunner
	oldLauncher := newWorkerLauncher
	newPlannerRunner = func(Config, *podmanruntime.OfflineLauncher, *storage.DB, string) (orchestrator.AgentRunner, error) {
		return hermeticAgentAdapter{role: "plan", text: syntheticPlanJSON}, nil
	}
	newWorkerLauncher = func(rt *podmanruntime.Runtime, journal podmanruntime.EffectLedger, root, image string, limits workspace.BaselineLimits, _ *storage.DB, _ *gateway.Gateway, _ int, _, _ string) (*podmanruntime.OfflineLauncher, error) {
		return podmanruntime.NewOfflineLauncher(rt, journal, root, image, limits)
	}
	defer func() { newPlannerRunner, newWorkerLauncher = old, oldLauncher }()
	comp, err := ComposeWithCommand(context.Background(), cfg, helper)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = comp.Close() }()
	if err := comp.Seed(context.Background()); err != nil {
		t.Fatal(err)
	}
	run, err := comp.DB.GetRun(context.Background(), comp.DB, cfg.RunID)
	if err != nil || run.Status != "awaiting_plan_approval" {
		t.Fatalf("plan not persisted through adapter: %+v %v", run, err)
	}
	var versions int
	if err := comp.DB.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM plan_versions WHERE run_id=?`, cfg.RunID).Scan(&versions); err != nil || versions != 1 {
		t.Fatalf("plan versions=%d err=%v", versions, err)
	}
}

// TestHermeticInvalidPlannerOutputStopsBeforeWorker proves invalid planner
// candidate paths and verification commands are refused at PlanRun before any
// task, attempt, execution effect or worker launch, using the real phase B
// composition boundary.
func TestHermeticInvalidPlannerOutputStopsBeforeWorker(t *testing.T) {
	cases := []struct {
		name string
		plan string
		want string
	}{
		{
			name: "unsafe expected file",
			plan: strings.Replace(syntheticPlanJSON, `"expected_files":["app.txt"]`, `"expected_files":["migrations/*.sql"]`, 1),
			want: "unsafe expected_files",
		},
		{
			name: "unsafe verification",
			plan: strings.Replace(syntheticPlanJSON, `"verification":["./scripts/check"]`, `"verification":["go test -count=1 ./..."]`, 1),
			want: "verification",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg, _ := fixture(t)
			if err := os.Chmod(cfg.Root, 0o700); err != nil {
				t.Fatal(err)
			}
			cfg.Plan = nil
			cfg.FixturePreAuthorized = false
			cfg.PlannerAgent, cfg.PlannerModel = "plan", "vibe-fixture/plan"
			cfg.PlanSchema = filepath.Join(cfg.Root, "plan.schema.json")
			if err := os.WriteFile(cfg.PlanSchema, []byte(`{}`), 0o600); err != nil {
				t.Fatal(err)
			}
			for _, p := range []string{cfg.Stages, filepath.Join(cfg.Stages, ".outputs")} {
				if err := os.MkdirAll(p, 0o700); err != nil {
					t.Fatal(err)
				}
			}
			old := newPlannerRunner
			newPlannerRunner = func(Config, *podmanruntime.OfflineLauncher, *storage.DB, string) (orchestrator.AgentRunner, error) {
				return hermeticAgentAdapter{role: "plan", text: tc.plan}, nil
			}
			defer func() { newPlannerRunner = old }()
			comp, err := ComposeWithCommand(context.Background(), cfg, exec.Command("/usr/bin/true"))
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = comp.Close() }()
			err = comp.Seed(context.Background())
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Seed error = %v, want %q", err, tc.want)
			}
			run, rerr := comp.DB.GetRun(context.Background(), comp.DB, cfg.RunID)
			if rerr != nil || run.Status != string(orchestrator.RunCreated) {
				t.Fatalf("invalid plan left run %+v err=%v, want created", run, rerr)
			}
			for _, table := range []string{"plan_versions", "tasks", "attempts", "execution_intents"} {
				var count int
				if qerr := comp.DB.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM `+table+` WHERE run_id=?`, cfg.RunID).Scan(&count); qerr != nil || count != 0 {
					t.Fatalf("invalid plan created %s rows: count=%d err=%v", table, count, qerr)
				}
			}
			var effects int
			if qerr := comp.DB.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM execution_effects`).Scan(&effects); qerr != nil || effects != 0 {
				t.Fatalf("invalid plan created execution effects: count=%d err=%v", effects, qerr)
			}
			var ready int
			if qerr := comp.DB.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM events WHERE run_id=? AND type='run.plan_ready'`, cfg.RunID).Scan(&ready); qerr != nil || ready != 0 {
				t.Fatalf("invalid plan emitted plan_ready: count=%d err=%v", ready, qerr)
			}
		})
	}
}

// TestHermeticReviewerAdapterShape pins the deterministic reviewer payload used
// by RunTaskReviews parsing.
func TestHermeticReviewerAdapterShape(t *testing.T) {
	out, err := (hermeticAgentAdapter{role: "review", text: syntheticReview("task-1")}).Run(context.Background(), opencode.RunConfig{})
	if err != nil || len(out.Result.Texts) != 1 || out.Result.TerminalReason != "stop" {
		t.Fatalf("adapter outcome: %+v %v", out, err)
	}
}

// TestHermeticPodmanRPC is the subprocess helper for the shared Podman fixture.
func TestHermeticPodmanRPC(t *testing.T) {
	root := os.Getenv("VIBE_FIXTURE_ROOT")
	if root == "" {
		t.Skip("subprocess helper")
	}
	args := os.Args
	for len(args) > 0 && args[0] != "--" {
		args = args[1:]
	}
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) > 1 && args[0] == "--connection" {
		args = args[2:]
	}
	// Phase B wraps commands as: machine ssh <vm> -- "<quoted podman argv>".
	if len(args) > 0 && args[0] == "machine" {
		args = nil
		for _, arg := range os.Args {
			if strings.Contains(arg, "/usr/bin/podman") {
				fields := strings.Fields(strings.ReplaceAll(arg, "'", ""))
				// strip /usr/bin/podman --connection <name>
				if len(fields) > 3 {
					args = fields[3:]
				}
				break
			}
		}
	}
	if len(args) == 0 {
		os.Exit(80)
	}
	os.Exit(podmanfixture.Serve(root, args, os.Stdout))
}

// TestHermeticProductVerticalSlice drives X, approval, and Y on one run,
// then verifies that a red trusted gate blocks completion.
func TestHermeticProductVerticalSlice(t *testing.T) {
	ctx := context.Background()
	cfg, helper := fixture(t)
	if err := os.Chmod(cfg.Root, 0o700); err != nil {
		t.Fatal(err)
	}
	cfg.Plan = nil
	cfg.FixturePreAuthorized = false
	cfg.PlannerAgent, cfg.PlannerModel = "plan", "vibe-fixture/plan"
	cfg.PlanSchema = filepath.Join(cfg.Root, "plan.schema.json")
	if err := os.WriteFile(cfg.PlanSchema, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg.MaxAttempts, cfg.MaxReplans = 1, 1
	cfg.MaxInputTokens, cfg.MaxOutputTokens = 250000, 16384
	cfg.MaxWallSeconds, cfg.MaxCostUSD, cfg.RecoveryReserveUSD = 900, 1.00, 0.20
	cfg.WallSemantics = storage.WallSemanticsActiveV2
	cfg.Machine, cfg.Connection = "fixture", "fixture"
	cfg.DeveloperImage, cfg.VerifierImage = podmanruntime.OpenCodeM2ImageID, podmanfixture.Digest
	script := filepath.Join(cfg.Root, "podman-fixture")
	body := "#!/bin/sh\nexec '" + strings.ReplaceAll(os.Args[0], "'", "'\\''") + "' -test.run='^TestHermeticPodmanRPC$' -- \"$@\"\n"
	if err := os.WriteFile(script, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg.Podman = script
	cfg.Policy.Checks = append(cfg.Policy.Checks, verification.Check{
		ID: "trusted-task", Command: []string{"trusted-task"}, Mandatory: true,
		Covers: []string{"FR-01"}, Scope: verification.ScopeTask,
	})
	cfg.Policy.FunctionalBindingVersion = verification.FunctionalBindingVersion
	cfg.Policy.FunctionalBindings = []verification.FunctionalBinding{{
		RequirementID: "FR-01", CheckID: "trusted-task", TestFile: "app_test.go", TestName: "TestMarker",
	}}
	oldVerify := newPodmanVerification
	newPodmanVerification = func(_ string, image string, ledger verification.RuntimeEffectLedger) (verification.Runtime, error) {
		return fixtureVerifyRuntime{ledger: ledger, image: image}, nil
	}
	defer func() { newPodmanVerification = oldVerify }()
	t.Setenv("VIBE_FIXTURE_ROOT", cfg.Root)
	t.Setenv("VIBE_FIXTURE_MARKER", "RC3_LIVE_A_OK\n")
	t.Setenv("VIBE_FIXTURE_IMAGE", podmanruntime.OpenCodeM2ImageID)
	for _, p := range []string{cfg.Stages, filepath.Join(cfg.Stages, ".outputs")} {
		if err := os.MkdirAll(p, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	old := newPlannerRunner
	oldLauncher := newWorkerLauncher
	newPlannerRunner = func(Config, *podmanruntime.OfflineLauncher, *storage.DB, string) (orchestrator.AgentRunner, error) {
		return hermeticAgentAdapter{role: "plan", text: syntheticPlanJSON}, nil
	}
	newWorkerLauncher = func(rt *podmanruntime.Runtime, journal podmanruntime.EffectLedger, root, image string, limits workspace.BaselineLimits, _ *storage.DB, _ *gateway.Gateway, _ int, _, _ string) (*podmanruntime.OfflineLauncher, error) {
		return podmanruntime.NewOfflineLauncher(rt, journal, root, image, limits)
	}
	defer func() { newPlannerRunner, newWorkerLauncher = old, oldLauncher }()
	comp, err := ComposeWithCommand(ctx, cfg, helper)
	if err != nil {
		t.Fatal(err)
	}
	if err := comp.Seed(ctx); err != nil {
		t.Fatal(err)
	}
	run, err := comp.DB.GetRun(ctx, comp.DB, cfg.RunID)
	if err != nil || run.Status != "awaiting_plan_approval" {
		t.Fatalf("after seed: %+v %v", run, err)
	}
	if _, err := comp.Run(ctx); err == nil {
		t.Fatal("run before approval accepted")
	}
	var attempts int
	if err := comp.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM attempts WHERE run_id=?`, cfg.RunID).Scan(&attempts); err != nil || attempts != 0 {
		t.Fatalf("attempts before approval: %d %v", attempts, err)
	}
	var approvalID string
	if err := comp.DB.QueryRowContext(ctx, `SELECT id FROM approvals WHERE run_id=? AND status='pending'`, cfg.RunID).Scan(&approvalID); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.ApprovePlan(ctx, comp.DB, nil, cfg.RunID, approvalID, "owner", true, "hermetic vertical slice", "vs"); err != nil {
		t.Fatal(err)
	}
	_ = comp.Close()
	secondHelper := exec.Command(os.Args[0], "-test.run=TestPhaseBGuestHelper")
	secondHelper.Env = append(os.Environ(), "GO_WANT_PHASEB_GUEST=1")
	comp, err = ComposeWithCommand(ctx, cfg, secondHelper)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = comp.Close() }()
	run, err = comp.DB.GetRun(ctx, comp.DB, cfg.RunID)
	if err != nil || run.Status != "ready" {
		t.Fatalf("after approval: %+v %v", run, err)
	}
	resultRun, err := comp.Run(ctx)
	if err != nil {
		t.Fatalf("vertical slice Y failed after approval (run=%s plan=%s approval=%s): %v", cfg.RunID, run.PlanVersionID, approvalID, err)
	}
	if resultRun.RunStatus != string(orchestrator.RunBlocked) || resultRun.Completed || !strings.Contains(resultRun.Reason, "recorded gates are red") {
		t.Fatalf("red gate authorized completion: %+v", resultRun)
	}
	history, err := comp.DB.ExecutionIntentHistory(ctx)
	if err != nil || len(history) != 1 || history[0].RunID != cfg.RunID {
		t.Fatalf("execution intents: %+v %v", history, err)
	}
	result, err := comp.DB.GetExecutionResult(ctx, history[0].ID)
	if err != nil {
		t.Fatalf("candidate result: %v", err)
	}
	output, err := exec.Command("git", "-C", history[0].Workspace, "show", result.CandidateCommit+":app.txt").CombinedOutput()
	if err != nil || string(output) != "RC3_LIVE_A_OK\n" {
		t.Fatalf("candidate app.txt: %q %v", output, err)
	}
	if _, err := os.Stat(filepath.Join(cfg.Source, "app.txt")); !os.IsNotExist(err) {
		t.Fatalf("source workspace changed: %v", err)
	}
}
