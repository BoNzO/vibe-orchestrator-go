package phaseb

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/campaign"
	"github.com/BoNzO/vibe-boilerplate-go/internal/ids"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/discovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/offline"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

// manualDeadlineContext models a coordinator deadline expiring at a controlled
// instant, keeping the hermetic second-review timeout deterministic.
type manualDeadlineContext struct {
	parent   context.Context
	deadline time.Time
	done     chan struct{}
	once     sync.Once
}

func newManualDeadlineContext(parent context.Context, deadline time.Time) *manualDeadlineContext {
	if parent == nil {
		parent = context.Background()
	}
	return &manualDeadlineContext{parent: parent, deadline: deadline, done: make(chan struct{})}
}

func (c *manualDeadlineContext) Deadline() (time.Time, bool) { return c.deadline, true }
func (c *manualDeadlineContext) Done() <-chan struct{}       { return c.done }
func (c *manualDeadlineContext) Err() error {
	select {
	case <-c.done:
		return context.DeadlineExceeded
	default:
		return nil
	}
}
func (c *manualDeadlineContext) Value(key any) any { return c.parent.Value(key) }
func (c *manualDeadlineContext) expire()           { c.once.Do(func() { close(c.done) }) }

func TestCommandDeadlinePolicy(t *testing.T) {
	old := defaultCommandTimeout
	defaultCommandTimeout = 250 * time.Millisecond
	defer func() { defaultCommandTimeout = old }()

	standalone, cancel := commandContext(context.Background())
	defer cancel()
	deadline, ok := standalone.Deadline()
	if !ok {
		t.Fatal("standalone host context has no explicit default deadline")
	}
	if remaining := time.Until(deadline); remaining <= 0 || remaining > 2*time.Second {
		t.Fatalf("standalone host default deadline = %s", remaining)
	}

	parentDeadline := time.Now().Add(5 * time.Second).UTC()
	parent, parentCancel := context.WithDeadline(context.Background(), parentDeadline)
	defer parentCancel()
	inherited, inheritedCancel := commandContext(parent)
	defer inheritedCancel()
	got, ok := inherited.Deadline()
	if !ok || got.UnixNano() != parentDeadline.UnixNano() {
		t.Fatalf("inherited deadline = %v ok=%v, want %v", got, ok, parentDeadline)
	}

	guestDefault, guestCancel, err := guestDeadlineContext(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	defer guestCancel()
	if dl, ok := guestDefault.Deadline(); !ok || time.Until(dl) > 2*time.Second {
		t.Fatalf("guest standalone default deadline = %v ok=%v", dl, ok)
	}

	supplied := time.Now().Add(time.Hour).UTC().Truncate(time.Nanosecond)
	guestInherited, guestInheritedCancel, err := guestDeadlineContext(context.Background(), supplied.Format(time.RFC3339Nano))
	if err != nil {
		t.Fatal(err)
	}
	defer guestInheritedCancel()
	if dl, ok := guestInherited.Deadline(); !ok || dl.UnixNano() != supplied.UnixNano() {
		t.Fatalf("guest coordinator deadline = %v ok=%v, want %v", dl, ok, supplied)
	}

	if _, _, err := guestDeadlineContext(context.Background(), "not-a-deadline"); err == nil {
		t.Fatal("invalid guest deadline accepted")
	}

	earlier := time.Now().Add(time.Second).UTC()
	earlierCtx, earlierCancel := context.WithDeadline(context.Background(), earlier)
	defer earlierCancel()
	bounded, boundedCancel, err := guestDeadlineContext(earlierCtx, time.Now().Add(time.Hour).Format(time.RFC3339Nano))
	if err != nil {
		t.Fatal(err)
	}
	defer boundedCancel()
	if dl, ok := bounded.Deadline(); !ok || dl.UnixNano() != earlier.UnixNano() {
		t.Fatalf("guest extended an earlier parent deadline: %v ok=%v want %v", dl, ok, earlier)
	}
}

func TestComposeGuestCommandCarriesCoordinatorDeadline(t *testing.T) {
	cfg, _ := fixture(t)
	deadline := time.Now().Add(37 * time.Minute).UTC().Truncate(time.Nanosecond)
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()
	comp, err := ComposeWithCommand(ctx, cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = comp.Close() }()
	cmd, err := comp.newGuest()
	if err != nil {
		t.Fatal(err)
	}
	args := append([]string(nil), cmd.Args...)
	want := deadline.Format(time.RFC3339Nano)
	found := false
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "--deadline" && args[i+1] == want {
			found = true
		}
	}
	if !found {
		t.Fatalf("guest command does not carry coordinator deadline %s: %v", want, args)
	}
}

func TestGuestMainHonorsSuppliedDeadline(t *testing.T) {
	cfg, _ := fixture(t)
	store := runtimeauthority.NewStore(cfg.Authority)
	store.ContinuityPath = cfg.Continuity
	record, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg.DomainRef, cfg.JournalRef = record.DomainRef, record.JournalRef
	cfg.GatewayPort = 8080
	raw, err := json.Marshal(cfg.GuestSettings())
	if err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(t.TempDir(), "guest.json")
	if err := os.WriteFile(cfgPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(400 * time.Millisecond).UTC().Format(time.RFC3339Nano)
	stdinR, stdinW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = stdinW.Close(); _ = stdinR.Close() }()
	var stderr bytes.Buffer
	child := exec.Command(os.Args[0], "-test.run=^TestPhaseBGuestMainHelper$")
	child.Env = append(os.Environ(),
		"GO_WANT_PHASEB_GUESTMAIN=1",
		"PHASEB_GUEST_CONFIG="+cfgPath,
		"PHASEB_GUEST_STAGES="+cfg.Stages,
		"PHASEB_GUEST_ROOT="+cfg.Root,
		"PHASEB_GUEST_DEADLINE="+deadline,
	)
	child.Stdin, child.Stdout, child.Stderr = stdinR, nil, &stderr
	start := time.Now()
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- child.Wait() }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("guest exited successfully instead of hitting its deadline")
		}
		if elapsed := time.Since(start); elapsed < 150*time.Millisecond || elapsed > 3*time.Second {
			t.Fatalf("guest deadline exit took %s", elapsed)
		}
		if !strings.Contains(stderr.String(), "deadline exceeded") {
			t.Fatalf("guest deadline error missing: %q", stderr.String())
		}
	case <-time.After(5 * time.Second):
		_ = child.Process.Kill()
		t.Fatal("guest ignored its supplied deadline")
	}
}

// TestCampaignDeadlineDuringSecondReviewRecordsUnknownAndPreservesCandidate
// reproduces R8 hermetically: after a grounded REWORK, attempt 2 completes and
// its second review is interrupted by the coordinator deadline. The task is
// blocked, the in-flight provider call is unknown with its reservation kept,
// and the candidate remains durable instead of being replayed.
func TestCampaignDeadlineDuringSecondReviewRecordsUnknownAndPreservesCandidate(t *testing.T) {
	cfg, helperEnv, configPath, campaignID := hermeticReworkedProductFixture(t)

	var (
		reviewMu        sync.Mutex
		reviewCalls     int
		secondReview    = make(chan struct{})
		secondReviewOne sync.Once
	)
	oldReviewer := newReviewerRunner
	newReviewerRunner = func(c Config, _ *podmanruntime.OfflineLauncher, db *storage.DB, _ string) (orchestrator.AgentRunner, error) {
		tasks, err := db.ListTasks(context.Background(), db, c.RunID)
		if err != nil {
			return nil, err
		}
		if len(tasks) != 1 {
			return nil, fmt.Errorf("review fixture expected one task, got %d", len(tasks))
		}
		rework := fmt.Sprintf(`{"schema_version":1,"task_id":%q,"verdict":"REWORK","findings":[{"severity":"major","file":"app.txt","line":1,"scenario":"incomplete","remediation":"finish the implementation"}],"requirement_evidence":{},"rationale":"rework once"}`, tasks[0].ID)
		return opencode.FuncRunner(func(ctx context.Context, runCfg opencode.RunConfig) (opencode.Outcome, error) {
			reviewMu.Lock()
			reviewCalls++
			n := reviewCalls
			reviewMu.Unlock()
			if n <= 2 {
				return hermeticAgentAdapter{role: "review", text: rework}.Run(ctx, runCfg)
			}
			// Attempt 2 review: durable intent plus an in-flight campaign call.
			candidate, err := verification.LatestCandidate(context.Background(), db, c.RunID)
			if err != nil {
				return opencode.Outcome{}, err
			}
			intentID, err := ids.New("intent")
			if err != nil {
				return opencode.Outcome{}, err
			}
			if _, err := db.PrepareExecutionIntent(ctx, intentID, c.RunID, candidate.Workspace); err != nil {
				return opencode.Outcome{}, err
			}
			ref, err := workspace.ExpectedCheckpointRef(c.RunID, intentID)
			if err != nil {
				return opencode.Outcome{}, err
			}
			intent, err := db.RecordIntentCheckpoint(ctx, intentID, 1, ref, candidate.Baseline)
			if err != nil {
				return opencode.Outcome{}, err
			}
			if _, err := db.AuthorizeExecutionIntent(ctx, intentID, intent.Revision); err != nil {
				return opencode.Outcome{}, err
			}
			ledger, err := campaign.New(db)
			if err != nil {
				return opencode.Outcome{}, err
			}
			guard, err := ledger.GatewayGuard(campaignID)
			if err != nil {
				return opencode.Outcome{}, err
			}
			callID, err := guard.Reserve(context.Background(), intentID, "claude-haiku-5-5", 0.294912)
			if err != nil {
				return opencode.Outcome{}, err
			}
			secondReviewOne.Do(func() { close(secondReview) })
			select {
			case <-ctx.Done():
			case <-time.After(5 * time.Second):
				_ = guard.ObserveUnknown(context.Background(), intentID, callID)
				return opencode.Outcome{}, errors.New("coordinator deadline was not propagated to the second review")
			}
			if err := guard.ObserveUnknown(context.Background(), intentID, callID); err != nil {
				return opencode.Outcome{}, err
			}
			return opencode.Outcome{}, ctx.Err()
		}), nil
	}
	t.Cleanup(func() { newReviewerRunner = oldReviewer })

	oldRunCompose := runCompose
	runCompose = func(ctx context.Context, got Config) (*Composition, error) {
		next, err := ComposeWithCommand(ctx, got, nil)
		if err != nil {
			return nil, err
		}
		next.RequireM2 = false
		next.newGuest = func() (*exec.Cmd, error) {
			cmd := exec.Command(os.Args[0], "-test.run=TestPhaseBGuestMainHelper")
			env := append([]string(nil), helperEnv...)
			if dl, ok := ctx.Deadline(); ok {
				env = append(env, "PHASEB_GUEST_DEADLINE="+dl.UTC().Format(time.RFC3339Nano))
			}
			cmd.Env = env
			return cmd, nil
		}
		return next, nil
	}
	t.Cleanup(func() { runCompose = oldRunCompose })

	deadline := time.Now().Add(time.Hour).UTC()
	manual := newManualDeadlineContext(context.Background(), deadline)
	var stdout, stderr bytes.Buffer
	finished := make(chan struct{})
	go func() {
		select {
		case <-secondReview:
			manual.expire()
		case <-finished:
		}
	}()
	code := ProductMainContext(manual, []string{"--config", configPath, "--run"}, strings.NewReader(""), &stdout, &stderr)
	close(finished)
	if code == 0 {
		t.Fatalf("timed-out product run succeeded: stdout=%s stderr=%s", stdout.String(), stderr.String())
	}

	db, err := storage.Open(filepath.Join(cfg.stateRoot(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	checkCtx := context.Background()
	tasks, err := db.ListTasks(checkCtx, db, cfg.RunID)
	if err != nil || len(tasks) != 1 {
		t.Fatalf("tasks after timeout: %+v err=%v", tasks, err)
	}
	if orchestrator.TaskStatus(tasks[0].Status) != orchestrator.TaskBlocked || tasks[0].AttemptCount != 2 {
		t.Fatalf("task after timeout: status=%s attempts=%d", tasks[0].Status, tasks[0].AttemptCount)
	}
	var attempts int
	var attemptStatuses []string
	rows, err := db.QueryContext(checkCtx, `SELECT status FROM attempts WHERE run_id=? ORDER BY n`, cfg.RunID)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var status string
		if err := rows.Scan(&status); err != nil {
			_ = rows.Close()
			t.Fatal(err)
		}
		attempts++
		attemptStatuses = append(attemptStatuses, status)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	if attempts != 2 || attemptStatuses[0] != "succeeded" || attemptStatuses[1] != "succeeded" {
		t.Fatalf("attempts after timeout: %d %v", attempts, attemptStatuses)
	}
	var blockedReason string
	if err := db.QueryRowContext(checkCtx, `SELECT payload_json FROM events WHERE run_id=? AND type='task.blocked' ORDER BY rowid DESC LIMIT 1`, cfg.RunID).Scan(&blockedReason); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(blockedReason, "deadline exceeded") {
		t.Fatalf("timeout did not interrupt the second review: %s", blockedReason)
	}
	var reworked int
	if err := db.QueryRowContext(checkCtx, `SELECT COUNT(*) FROM events WHERE run_id=? AND type='task.rework'`, cfg.RunID).Scan(&reworked); err != nil || reworked != 1 {
		t.Fatalf("rework events=%d err=%v", reworked, err)
	}

	// The timed-out second review left its authorized intent pending; the
	// candidate from attempt 2 stays durable for explicit recovery.
	var pendingID, pendingPhase string
	if err := db.QueryRowContext(checkCtx, `SELECT id,phase FROM execution_intents WHERE run_id=? AND phase<>'settled'`, cfg.RunID).Scan(&pendingID, &pendingPhase); err != nil {
		t.Fatalf("pending review intent: %v", err)
	}
	if pendingPhase != "authorized" {
		t.Fatalf("pending review intent phase = %q", pendingPhase)
	}
	candidate, err := verification.LatestCandidate(checkCtx, db, cfg.RunID)
	if err != nil || candidate.Commit == "" || candidate.Workspace == "" {
		t.Fatalf("candidate after timeout: %+v err=%v", candidate, err)
	}
	output, err := exec.Command("git", "-C", candidate.Workspace, "show", candidate.Commit+":app.txt").CombinedOutput()
	if err != nil || string(output) != "V1_CONTROLLER_IN_VM_OK\n" {
		t.Fatalf("durable candidate unavailable: %q %v", output, err)
	}

	ledger, err := campaign.New(db)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := ledger.Snapshot(checkCtx, campaignID)
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Calls) != 1 {
		t.Fatalf("campaign calls after timeout: %+v", snap.Calls)
	}
	call := snap.Calls[0]
	if call.State != campaign.CallUnknown || call.Provenance != campaign.ProvenanceUnknown || call.CostUSD != nil || call.ReservedUSD != 0.294912 {
		t.Fatalf("uncertain call was not preserved: %+v", call)
	}
	if snap.Usage.Unknown != 1 || snap.Usage.ReservedUSD != 0.294912 || snap.Usage.CostUSD != 0 || snap.Usage.Provenance != campaign.ProvenanceUnknown {
		t.Fatalf("campaign usage after timeout: %+v", snap.Usage)
	}
	if err := ledger.ReserveCall(checkCtx, campaignID, cfg.RunID, "call-after-timeout", "model", 0.01); !errors.Is(err, campaign.ErrCostUnknown) {
		t.Fatalf("unknown cost did not block a blind replay: %v", err)
	}
	var completed int
	if err := db.QueryRowContext(checkCtx, `SELECT COUNT(*) FROM events WHERE run_id=? AND type='run.completed'`, cfg.RunID).Scan(&completed); err != nil || completed != 0 {
		t.Fatalf("false completion events=%d err=%v", completed, err)
	}
	if _, err := os.Stat(filepath.Join(cfg.runDir(), "delivery-manifest.json")); !os.IsNotExist(err) {
		t.Fatalf("timed-out run wrote a delivery manifest: %v", err)
	}
}

func hermeticReworkedProductFixture(t *testing.T) (Config, []string, string, string) {
	t.Helper()
	cfg, _ := fixture(t)
	if err := os.Chmod(cfg.Root, 0o700); err != nil {
		t.Fatal(err)
	}
	cfg.Plan = nil
	cfg.PlannerAgent, cfg.PlannerModel = "plan", "vibe-fixture/plan"
	cfg.ReviewerAgent, cfg.ReviewerModel = "plan", "vibe-fixture/review"
	cfg.PlanSchema = filepath.Join(cfg.Root, "plan.schema.json")
	cfg.MaxAttempts, cfg.MaxReplans = 2, 1
	cfg.MaxInputTokens, cfg.MaxOutputTokens, cfg.MaxWallSeconds = 250000, 16384, 1800
	cfg.MaxCostUSD, cfg.RecoveryReserveUSD = 1, 0.2
	cfg.WallSemantics = storage.WallSemanticsActiveV2
	cfg.CampaignID = "m5timeout"
	if err := os.WriteFile(cfg.PlanSchema, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	oldPlanner := newPlannerRunner
	newPlannerRunner = func(Config, *podmanruntime.OfflineLauncher, *storage.DB, string) (orchestrator.AgentRunner, error) {
		return hermeticAgentAdapter{role: "plan", text: syntheticPlanJSON}, nil
	}
	t.Cleanup(func() { newPlannerRunner = oldPlanner })

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	store := runtimeauthority.NewStore(cfg.Authority)
	store.ContinuityPath = cfg.Continuity
	record, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg.GuestMode = false
	cfg.DomainRef, cfg.JournalRef = record.DomainRef, record.JournalRef
	cfg.Policy.Checks = append(cfg.Policy.Checks, verification.Check{
		ID: "trusted-task", Command: []string{"trusted-task"}, Mandatory: true,
		Covers: []string{"C1"}, Scope: verification.ScopeTask,
	})
	guestCfg := cfg
	guestCfg.Authority, guestCfg.Continuity, guestCfg.GuestMode = "", "", false
	guestCfg.GatewayPort = 8080
	guestRaw, err := json.Marshal(guestCfg)
	if err != nil {
		t.Fatal(err)
	}
	guestConfigPath := filepath.Join(t.TempDir(), "guest-config.json")
	if err := os.WriteFile(guestConfigPath, guestRaw, 0o600); err != nil {
		t.Fatal(err)
	}
	helperEnv := append(os.Environ(),
		"GO_WANT_PHASEB_GUESTMAIN=1",
		"PHASEB_GUEST_CONFIG="+guestConfigPath,
		"PHASEB_GUEST_STAGES="+cfg.Stages,
		"PHASEB_GUEST_ROOT="+cfg.Root,
	)
	oldVerify := newPodmanVerification
	newPodmanVerification = func(_ string, image string, ledger verification.RuntimeEffectLedger) (verification.Runtime, error) {
		return fixtureVerifyRuntime{ledger: ledger, image: image}, nil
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

	comp, err := ComposeWithCommand(ctx, cfg, exec.Command(os.Args[0], "-test.run=TestPhaseBGuestMainHelper"))
	if err != nil {
		t.Fatal(err)
	}
	comp.RequireM2 = false
	if err := comp.Seed(ctx); err != nil {
		t.Fatal(err)
	}
	var approvalID string
	if err := comp.DB.QueryRowContext(ctx, `SELECT id FROM approvals WHERE run_id=? AND status='pending'`, cfg.RunID).Scan(&approvalID); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.ApprovePlan(ctx, comp.DB, nil, cfg.RunID, approvalID, "owner", true, "hermetic approved plan", ""); err != nil {
		t.Fatal(err)
	}
	ledger, err := campaign.New(comp.DB)
	if err != nil {
		t.Fatal(err)
	}
	campaignID := cfg.CampaignID
	if err := ledger.Start(ctx, campaign.Config{
		ID: campaignID, ProtocolSHA256: strings.Repeat("a", 64),
		GlobalCapUSD: 10.70, PerRunCapUSD: 3.21,
		Deadline: time.Now().UTC().Add(time.Hour),
		Slots:    []campaign.Slot{{Slot: 1, Block: "P1-R1", Project: "P1", Repetition: 1, Position: 1, Arm: "C"}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := ledger.AdmitRun(ctx, campaignID, 1, cfg.RunID); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(cfg.Root, "product.json")
	if err := os.WriteFile(configPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := comp.Close(); err != nil {
		t.Fatal(err)
	}
	return cfg, helperEnv, configPath, campaignID
}
