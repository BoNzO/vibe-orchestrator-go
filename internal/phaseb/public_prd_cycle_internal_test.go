package phaseb

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/discovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/offline"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

// publicPRDRuntime is the trusted verification runtime seam for the public
// PRD-cycle rehearsal. It records the same one-shot runtime effect per check as
// the production adapter, reads the candidate marker, and emits a concrete
// public finding when a public check fails.
type publicPRDRuntime struct {
	ledger      verification.RuntimeEffectLedger
	image       string
	mu          sync.Mutex
	taskCalls   int
	failTaskOne bool
	failRun     bool
}

func (r *publicPRDRuntime) Identity() string { return "podman:" + r.image }

func (r *publicPRDRuntime) Run(ctx context.Context, req verification.RuntimeRequest) (verification.RuntimeOutcome, error) {
	hash := sha256.Sum256([]byte(req.Binding + strings.Join(req.Command, " ")))
	identity := hex.EncodeToString(hash[:])
	resource := "verify:vibe-verify-fixture-" + identity
	if err := r.ledger.ExpectEffect(ctx, req.Binding, "runtime", resource, r.image); err != nil {
		return verification.RuntimeOutcome{}, err
	}
	if err := r.ledger.ObserveEffect(ctx, req.Binding, "runtime", resource, identity); err != nil {
		return verification.RuntimeOutcome{}, err
	}
	raw, err := os.ReadFile(filepath.Join(req.WorkDir, "app.txt"))
	command := strings.Join(req.Command, " ")
	r.mu.Lock()
	defer r.mu.Unlock()
	want := "V1_CONTROLLER_IN_VM_OK\n"
	if r.failTaskOne && r.taskCalls == 0 {
		want = "V0_CONTROLLER_IN_VM_INCOMPLETE\n"
	}
	if err != nil || string(raw) != want {
		return verification.RuntimeOutcome{ExitCode: 1, Stdout: "candidate marker mismatch"}, nil
	}
	switch command {
	case "public-task":
		r.taskCalls++
		if r.failTaskOne && r.taskCalls == 1 {
			return verification.RuntimeOutcome{ExitCode: 1, Stdout: "public PRD check failed: DUPLICATE_INPUT missing and no strict refusal (public-marker)\n"}, nil
		}
		return verification.RuntimeOutcome{ExitCode: 0, Stdout: "=== RUN   TestMarker\n--- PASS: TestMarker (0.00s)\nPASS\n"}, nil
	case "public-run":
		if r.failRun {
			return verification.RuntimeOutcome{ExitCode: 1, Stdout: "public run PRD check failed: second cancellation accepted (public-marker)\n"}, nil
		}
	}
	return verification.RuntimeOutcome{ExitCode: 0}, nil
}

func publicPRDConfig(t *testing.T) Config {
	t.Helper()
	cfg, _ := fixture(t)
	if err := os.Chmod(cfg.Root, 0o700); err != nil {
		t.Fatal(err)
	}
	cfg.Plan.Tasks[0].ExpectedFiles = []string{"app.txt"}
	cfg.MaxAttempts = 2
	cfg.Policy.Checks = []verification.Check{
		{ID: "trusted-task", Command: []string{"public-task"}, Mandatory: true, Covers: []string{"FR-01"}, Scope: verification.ScopeTask},
		{ID: "public-run", Command: []string{"public-run"}, Mandatory: true, Covers: []string{"FR-01"}, Scope: verification.ScopeRun},
	}
	cfg.Policy.FunctionalBindingVersion = verification.FunctionalBindingVersion
	cfg.Policy.FunctionalBindings = []verification.FunctionalBinding{{
		RequirementID: "FR-01", CheckID: "trusted-task", TestFile: "app_test.go", TestName: "TestMarker",
	}}
	store := runtimeauthority.NewStore(cfg.Authority)
	store.ContinuityPath = cfg.Continuity
	record, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg.DomainRef, cfg.JournalRef = record.DomainRef, record.JournalRef
	cfg.GuestMode = true
	return cfg
}

func composePublicPRDGuest(t *testing.T, ctx context.Context, cfg Config, runtime verification.Runtime, promptCapture string) *Composition {
	t.Helper()
	guestCfg := cfg
	guestCfg.Authority = ""
	guestCfg.Continuity = ""
	guestCfg.GuestMode = false
	guestCfg.GatewayPort = 8080
	raw, err := json.Marshal(guestCfg)
	if err != nil {
		t.Fatal(err)
	}
	guestConfigPath := filepath.Join(t.TempDir(), "guest-config.json")
	if err := os.WriteFile(guestConfigPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadGuest(guestConfigPath); err != nil {
		t.Fatalf("guest config: %v", err)
	}
	helper := exec.Command(os.Args[0], "-test.run=^TestPhaseBGuestMainHelper$")
	helper.Env = append(os.Environ(),
		"GO_WANT_PHASEB_GUESTMAIN=1",
		"PHASEB_GUEST_CONFIG="+guestConfigPath,
		"PHASEB_GUEST_STAGES="+cfg.Stages,
		"PHASEB_GUEST_ROOT="+cfg.Root,
	)
	if promptCapture != "" {
		helper.Env = append(helper.Env, "PHASEB_CAPTURE_DEVELOPER_PROMPTS="+promptCapture)
		if r, ok := runtime.(*publicPRDRuntime); ok && r.failTaskOne {
			helper.Env = append(helper.Env, "PHASEB_FAIL_FIRST_PUBLIC_TASK=1")
		}
	}
	oldVerify := newPodmanVerification
	newPodmanVerification = func(_ string, image string, ledger verification.RuntimeEffectLedger) (verification.Runtime, error) {
		if runtime == nil {
			return nil, nil
		}
		if r, ok := runtime.(*publicPRDRuntime); ok {
			return &publicPRDRuntime{ledger: ledger, image: image, failTaskOne: r.failTaskOne, failRun: r.failRun}, nil
		}
		return runtime, nil
	}
	t.Cleanup(func() { newPodmanVerification = oldVerify })
	oldAudit := newHostAudit
	newHostAudit = func(j discovery.Journal, _ offline.Launcher, records string) (func(context.Context, string) error, error) {
		d, err := discovery.New(j, &hermeticGuestLauncher{root: cfg.Stages}, records)
		if err != nil {
			return nil, err
		}
		return d.AuditIdle, nil
	}
	t.Cleanup(func() { newHostAudit = oldAudit })
	comp, err := ComposeWithCommand(ctx, cfg, helper)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = comp.Close() })
	comp.RequireM2 = false
	return comp
}

// TestHermeticPublicPRDCheckFeedsAgentAndBlocksRunCompletion wires public
// PRD-derived checks into the real hardened C cycle (verification -> review ->
// completion): a failing task-scoped public check is recorded as a concrete
// finding, surfaces in the next developer attempt prompt, and a failing
// run-scoped public check prevents run completion.
func TestHermeticPublicPRDCheckFeedsAgentAndBlocksRunCompletion(t *testing.T) {
	t.Run("task finding reaches next developer prompt", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		cfg := publicPRDConfig(t)
		promptCapture := filepath.Join(cfg.Root, "developer-prompts.jsonl")
		runtime := &publicPRDRuntime{failTaskOne: true}
		comp := composePublicPRDGuest(t, ctx, cfg, runtime, promptCapture)
		result, err := comp.Run(ctx)
		if err != nil {
			t.Fatalf("public-check rework run: %v", err)
		}
		if !result.Completed || result.RunStatus != string(orchestrator.RunCompleted) {
			t.Fatalf("public-check rework result: %+v", result)
		}
		var failedExcerpt string
		if err := comp.DB.QueryRowContext(ctx, `SELECT output_excerpt FROM gate_results WHERE run_id=? AND passed=0 LIMIT 1`, cfg.RunID).Scan(&failedExcerpt); err != nil {
			t.Fatalf("failed public gate row missing: %v", err)
		}
		if !strings.Contains(failedExcerpt, "DUPLICATE_INPUT missing") {
			t.Fatalf("public finding missing from persisted gate row: %q", failedExcerpt)
		}
		rawPrompts, err := os.ReadFile(promptCapture)
		if err != nil {
			t.Fatalf("developer prompt capture missing: %v", err)
		}
		lines := strings.Split(strings.TrimSpace(string(rawPrompts)), "\n")
		if len(lines) != 2 {
			t.Fatalf("captured developer attempts = %d, want 2", len(lines))
		}
		var second string
		if err := json.Unmarshal([]byte(lines[1]), &second); err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"Prior review feedback for this rework attempt", "reviewer=gate", "verdict=FAIL", "recorded gate failed", "DUPLICATE_INPUT missing and no strict refusal (public-marker)"} {
			if !strings.Contains(second, want) {
				t.Fatalf("rework developer prompt missing public finding %q:\n%s", want, second)
			}
		}
		var completed int
		if err := comp.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM events WHERE run_id=? AND type='run.completed'`, cfg.RunID).Scan(&completed); err != nil || completed != 1 {
			t.Fatalf("completed events = %d err=%v", completed, err)
		}
	})

	t.Run("run public finding blocks completion", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		cfg := publicPRDConfig(t)
		runtime := &publicPRDRuntime{failRun: true}
		comp := composePublicPRDGuest(t, ctx, cfg, runtime, "")
		_, err := comp.Run(ctx)
		if err == nil || !strings.Contains(err.Error(), "stopped at blocked") {
			t.Fatalf("public run check failure was not blocked: %v", err)
		}
		run, gerr := comp.DB.GetRun(ctx, comp.DB, cfg.RunID)
		if gerr != nil || run.Status != string(orchestrator.RunBlocked) {
			t.Fatalf("run = %+v err=%v, want blocked", run, gerr)
		}
		var completed int
		if qerr := comp.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM events WHERE run_id=? AND type='run.completed'`, cfg.RunID).Scan(&completed); qerr != nil || completed != 0 {
			t.Fatalf("run.completed after public failure = %d err=%v", completed, qerr)
		}
		if _, statErr := os.Stat(filepath.Join(cfg.runDir(), "delivery-manifest.json")); !os.IsNotExist(statErr) {
			t.Fatalf("failed public run wrote delivery manifest: %v", statErr)
		}
		manifest, merr := verification.LatestManifestForRun(ctx, comp.DB, cfg.RunID)
		if merr != nil || manifest.Scope != verification.ScopeRun || manifest.Status != verification.StatusFailed {
			t.Fatalf("run manifest = %+v err=%v, want failed run scope", manifest, merr)
		}
		if len(manifest.Results) != 1 || manifest.Results[0].ID != "public-run" || manifest.Results[0].Passed || !strings.Contains(manifest.Results[0].OutputExcerpt, "second cancellation accepted") {
			t.Fatalf("public run finding missing from failed manifest: %+v", manifest.Results)
		}
	})
}
