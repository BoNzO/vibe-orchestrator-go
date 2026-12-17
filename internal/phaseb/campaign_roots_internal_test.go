package phaseb

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/campaign"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/admission"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/offline"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

func registerFixtureCampaignSlot(t *testing.T, cfg Config, campaignID, runID string, slot int) string {
	t.Helper()
	if err := os.Chmod(cfg.Root, 0o700); err != nil {
		t.Fatal(err)
	}
	journal := filepath.Join(cfg.stateRoot(), "state.db")
	if err := os.WriteFile(journal, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	db, err := storage.Open(journal, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	ctx := context.Background()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	store := runtimeauthority.NewStore(cfg.Authority)
	store.ContinuityPath = cfg.Continuity
	record, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if record.DomainRoot != cfg.Root || record.DomainRef == "" {
		t.Fatalf("fixture authority mismatch: %+v", record)
	}
	ledger, err := campaign.New(db)
	if err != nil {
		t.Fatal(err)
	}
	slots := make([]campaign.Slot, slot)
	for i := range slots {
		slots[i] = campaign.Slot{Slot: i + 1, Block: "P1-R1", Project: "P1", Repetition: 1, Position: 1, Arm: "C"}
	}
	slots[slot-1].Position = slot
	if err := ledger.Start(ctx, campaign.Config{
		ID: campaignID, ProtocolSHA256: strings.Repeat("a", 64),
		GlobalCapUSD: 10.70, PerRunCapUSD: 3.21,
		Deadline: time.Now().UTC().Add(time.Hour), Slots: slots,
	}); err != nil {
		t.Fatalf("start fixture campaign: %v", err)
	}
	for i := 1; i <= slot; i++ {
		id := runID
		if i != slot {
			id = runID + "-earlier-" + string(rune('0'+i))
		}
		if err := ledger.AdmitRunWithRoot(ctx, campaignID, i, id, cfg.Root, record.DomainRef); err != nil {
			t.Fatalf("admit fixture slot root=%q ident=%q: %v", cfg.Root, record.DomainRef, err)
		}
	}
	return record.DomainRef
}

type idleCampaignAuditRuntime struct{}

func (idleCampaignAuditRuntime) Inventory(context.Context) ([]recovery.Worker, error) {
	return nil, nil
}
func (idleCampaignAuditRuntime) Stop(context.Context, recovery.Worker) error { return nil }

type idleCampaignAuditLauncher struct{ root string }

func (l *idleCampaignAuditLauncher) StagePath(id string) string {
	h := sha256.Sum256([]byte(id))
	return filepath.Join(l.root, hex.EncodeToString(h[:]))
}
func (l *idleCampaignAuditLauncher) OutputPath(id string) string {
	return filepath.Join(l.root, ".outputs", filepath.Base(l.StagePath(id))+".jsonl")
}
func (l *idleCampaignAuditLauncher) ObserveRetainedAll(context.Context, []recovery.Intent) ([]podmanruntime.RetainedEffect, error) {
	return nil, nil
}
func (l *idleCampaignAuditLauncher) Launch(context.Context, recovery.Intent, *workspace.Lease, opencode.RunConfig) (opencode.Outcome, error) {
	return opencode.Outcome{}, errors.New("audit launcher must not launch")
}

type campaignAuditJournal struct {
	sqlitejournal.Journal
	audit func(context.Context, string) error
}

func (j campaignAuditJournal) AuditIdle(ctx context.Context, source string) error {
	return j.audit(ctx, source)
}

func headCommit(t *testing.T, repo string) string {
	t.Helper()
	out, err := exec.Command("git", "-C", repo, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

func campaignSlotVerifier(t *testing.T, ctx context.Context, db *storage.DB, cfg Config, campaignID, runID, identity string) *offline.ProductVerifier {
	t.Helper()
	v, err := offline.NewProductVerifier(db, cfg.Proofs, cfg.Stages, cfg.Root)
	if err != nil {
		t.Fatal(err)
	}
	if v, err = v.WithGuestMapping(GuestFenceRoot, cfg.Root); err != nil {
		t.Fatal(err)
	}
	if v, err = v.WithCampaignRoots(ctx, campaignID, runID, cfg.Root, identity); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestCampaignSecondCSlotAuditsHistoricalRootsAndReachesWorker(t *testing.T) {
	ctx := context.Background()
	cfgA, _ := fixture(t)
	cfgB, _ := fixture(t)
	for _, root := range []string{cfgA.Root, cfgB.Root} {
		if err := os.Chmod(root, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(parent, 0o700); err != nil {
		t.Fatal(err)
	}
	control := filepath.Join(parent, "control")
	if err := os.Mkdir(control, 0o700); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(parent, "state.db")
	db, err := storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run-a", "created", "h", "prd"); err != nil {
		t.Fatal(err)
	}
	ledger, err := campaign.New(db)
	if err != nil {
		t.Fatal(err)
	}
	const campaignID = "m5-two-slot"
	if err := ledger.Start(ctx, campaign.Config{
		ID: campaignID, ProtocolSHA256: strings.Repeat("a", 64),
		GlobalCapUSD: 10.70, PerRunCapUSD: 3.21,
		Deadline: time.Now().UTC().Add(time.Hour),
		Slots: []campaign.Slot{
			{Slot: 1, Block: "P1-R1", Project: "P1", Repetition: 1, Position: 1, Arm: "C"},
			{Slot: 2, Block: "P1-R1", Project: "P1", Repetition: 1, Position: 2, Arm: "C"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := ledger.AdmitRunWithRoot(ctx, campaignID, 1, "run-a", cfgA.Root, "fixture-a"); err != nil {
		t.Fatal(err)
	}
	vA := campaignSlotVerifier(t, ctx, db, cfgA, campaignID, "run-a", "fixture-a")
	auditA, err := newHostAudit(hostAuditJournal{Journal: sqlitejournal.Journal{DB: db}, mapRunPath: vA.MapRunResource}, &idleCampaignAuditLauncher{root: cfgA.Stages}, cfgA.Records)
	if err != nil {
		t.Fatal(err)
	}
	launchedA := false
	if err := admission.Execute(ctx, control, campaignAuditJournal{Journal: sqlitejournal.Journal{DB: db}, audit: auditA}, idleCampaignAuditRuntime{}, admission.Request{
		IntentID: "intent-a", RunID: "run-a", Workspace: cfgA.Source, Baseline: headCommit(t, cfgA.Source),
	}, func(context.Context, recovery.Intent, *workspace.Lease) error {
		launchedA = true
		return nil
	}); err != nil {
		t.Fatalf("first slot admission: %v", err)
	}
	if !launchedA {
		t.Fatal("first slot did not reach worker")
	}
	intentA, err := db.GetExecutionIntent(ctx, "intent-a")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.SettleExecutionIntent(ctx, intentA.ID, intentA.Revision, intentA.Phase, "aborted", "fixture-slot-a-stopped"); err != nil {
		t.Fatal(err)
	}
	if err := ledger.CompleteRun(ctx, campaignID, "run-a", campaign.RunCompleted); err != nil {
		t.Fatal(err)
	}

	// Restart between slots: new database handle and new campaign ledger.
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run-b", "created", "h", "prd"); err != nil {
		t.Fatal(err)
	}
	ledger, err = campaign.New(db)
	if err != nil {
		t.Fatal(err)
	}
	if err := ledger.AdmitRunWithRoot(ctx, campaignID, 2, "run-b", cfgB.Root, "fixture-b"); err != nil {
		t.Fatal(err)
	}
	vB := campaignSlotVerifier(t, ctx, db, cfgB, campaignID, "run-b", "fixture-b")
	histJournal := hostAuditJournal{Journal: sqlitejournal.Journal{DB: db}, mapRunPath: vB.MapRunResource}
	history, err := histJournal.History(ctx)
	if err != nil || len(history) != 1 || history[0].Workspace != cfgA.Source {
		t.Fatalf("historical mapping after restart: %+v %v", history, err)
	}
	auditB, err := newHostAudit(histJournal, &idleCampaignAuditLauncher{root: cfgB.Stages}, cfgB.Records)
	if err != nil {
		t.Fatal(err)
	}
	launchedB := false
	if err := admission.Execute(ctx, control, campaignAuditJournal{Journal: sqlitejournal.Journal{DB: db}, audit: auditB}, idleCampaignAuditRuntime{}, admission.Request{
		IntentID: "intent-b", RunID: "run-b", Workspace: cfgB.Source, Baseline: headCommit(t, cfgB.Source),
	}, func(context.Context, recovery.Intent, *workspace.Lease) error {
		launchedB = true
		return nil
	}); err != nil {
		t.Fatalf("second slot admission after historical audit: %v", err)
	}
	if !launchedB {
		t.Fatal("second slot did not reach worker after auditing historical roots")
	}

	// The same hermetic two-slot flow also pins the candidate-parent chain and
	// plan verification contract that caused the R2 slot 3/5 and slot 7 failures.
	parentRepo := filepath.Join(parent, "parent-chain")
	if err := os.Mkdir(parentRepo, 0o700); err != nil {
		t.Fatal(err)
	}
	runGit := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-C", parentRepo}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=f", "GIT_AUTHOR_EMAIL=f@x", "GIT_COMMITTER_NAME=f", "GIT_COMMITTER_EMAIL=f@x")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	runGit("init", "-q")
	for i, name := range []string{"B0", "attempt-1", "attempt-2"} {
		if err := os.WriteFile(filepath.Join(parentRepo, "app.txt"), []byte(name+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		runGit("add", "app.txt")
		runGit("commit", "-qm", name)
		if i == 0 {
			_ = runGit("rev-parse", "HEAD")
		}
	}
	attempt2 := runGit("rev-parse", "HEAD")
	attempt1 := runGit("rev-parse", "HEAD~1")
	baselineCommit := runGit("rev-parse", "HEAD~2")
	candRef := "refs/vibe/checkpoints/run-two/candidate-intent-two"
	runGit("update-ref", candRef, attempt2)
	if err := workspace.VerifyCandidateCommit(ctx, parentRepo, "run-two", candRef, attempt2, attempt1); err != nil {
		t.Fatalf("second-attempt candidate parent check: %v", err)
	}
	if err := workspace.VerifyCandidateCommit(ctx, parentRepo, "run-two", candRef, attempt2, baselineCommit); err == nil || !strings.Contains(err.Error(), "baseline parent mismatch") {
		t.Fatalf("wrong candidate parent accepted: %v", err)
	}

	validPlan := *cfgA.Plan
	if _, err := orchestrator.ValidatePlanForRun(validPlan); err != nil {
		t.Fatalf("valid plan rejected in two-slot flow: %v", err)
	}
	invalidPlan := validPlan
	invalidPlan.Tasks = append([]contracts.PlanTask(nil), validPlan.Tasks...)
	invalidPlan.Tasks[0].Verification = []string{"go test -count=1 ./..."}
	if _, err := orchestrator.ValidatePlanForRun(invalidPlan); err == nil || !strings.Contains(err.Error(), "shell metacharacter '='") {
		t.Fatalf("equals-bearing verification plan accepted: %v", err)
	}
}
