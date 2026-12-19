package phaseb

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/campaign"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/admission"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

// R15 exposed that a shared campaign journal can span disposable per-slot
// runtime domains: each slot VM has its own canonical fixture root and fixture
// identity. Historical containers from a disposed slot are not expected in a
// fresh VM, while retained containers inside the current domain stay mandatory.
func TestCampaignPerSlotRuntimeDomainAuditsOwnHistoryOnly(t *testing.T) {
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
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	for _, runID := range []string{"run-a", "run-b"} {
		if err := db.CreateRun(ctx, db, runID, "created", "h", "prd"); err != nil {
			t.Fatal(err)
		}
	}
	identity := func(c Config) string {
		store := runtimeauthority.NewStore(c.Authority)
		store.ContinuityPath = c.Continuity
		record, err := store.Load()
		if err != nil {
			t.Fatal(err)
		}
		if record.DomainRef == "" {
			t.Fatal("fixture authority has no domain ref")
		}
		return record.DomainRef
	}
	identityA, identityB := identity(cfgA), identity(cfgB)
	if identityA == identityB {
		t.Fatal("per-slot fixture roots must have distinct domain identities")
	}
	ledger, err := campaign.New(db)
	if err != nil {
		t.Fatal(err)
	}
	const campaignID = "m5-per-slot-domain"
	if err := ledger.Start(ctx, campaign.Config{
		ID: campaignID, ProtocolSHA256: strings.Repeat("a", 64),
		GlobalCapUSD: 10.70, PerRunCapUSD: 3.21,
		Deadline: time.Now().UTC().Add(time.Hour),
		Slots: []campaign.Slot{
			{Slot: 1, Block: "P1-R1", Project: "P1", Repetition: 1, Position: 1, Arm: "C"},
			{Slot: 2, Block: "P2-R1", Project: "P2", Repetition: 1, Position: 2, Arm: "C"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := ledger.AdmitRunWithRoot(ctx, campaignID, 1, "run-a", cfgA.Root, identityA); err != nil {
		t.Fatal(err)
	}
	if err := ledger.AdmitRunWithRoot(ctx, campaignID, 2, "run-b", cfgB.Root, identityB); err != nil {
		t.Fatal(err)
	}

	// Slot 1 records a settled plan-like intent with a container observed in
	// its own runtime domain; that VM is disposed before slot 2 starts.
	vA := campaignSlotVerifier(t, ctx, db, cfgA, campaignID, "run-a", identityA)
	auditA, err := newHostAudit(hostAuditJournal{
		Journal: sqlitejournal.Journal{DB: db}, mapRunPath: vA.MapRunResource, domainRoot: cfgA.Root,
	}, &idleCampaignAuditLauncher{root: cfgA.Stages}, cfgA.Records)
	if err != nil {
		t.Fatal(err)
	}
	journalA := campaignAuditJournal{Journal: sqlitejournal.Journal{DB: db}, audit: auditA}
	launcherA := &idleCampaignAuditLauncher{root: cfgA.Stages}
	var stageA string
	launchedA := false
	if err := admission.Execute(ctx, control, journalA, idleCampaignAuditRuntime{}, admission.Request{
		IntentID: "intent-a", RunID: "run-a", Workspace: cfgA.Source, Baseline: headCommit(t, cfgA.Source),
	}, func(ctx context.Context, i recovery.Intent, _ *workspace.Lease) error {
		launchedA = true
		stageA = launcherA.StagePath(i.ID)
		if err := os.Mkdir(stageA, 0o700); err != nil {
			return err
		}
		if err := journalA.ExpectEffect(ctx, i.ID, "staging", stageA, i.CheckpointCommit); err != nil {
			return err
		}
		if err := journalA.ObserveEffect(ctx, i.ID, "staging", stageA, i.CheckpointCommit); err != nil {
			return err
		}
		resource := "vibe-" + filepath.Base(stageA)
		if err := journalA.ExpectEffect(ctx, i.ID, "container", resource, "fixture-image"); err != nil {
			return err
		}
		return journalA.ObserveEffect(ctx, i.ID, "container", resource, strings.Repeat("a", 64))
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
	if _, err := db.SettleExecutionIntent(ctx, intentA.ID, intentA.Revision, intentA.Phase, "aborted", "plan-output-hash"); err != nil {
		t.Fatal(err)
	}
	if err := ledger.CompleteRun(ctx, campaignID, "run-a", campaign.RunCompleted); err != nil {
		t.Fatal(err)
	}

	// Slot 2 runs in a fresh VM with no retained containers. Its audit must
	// still verify slot 1's historical checkpoints/artifacts through the
	// campaign root registry, but must not expect slot 1's container here.
	vB := campaignSlotVerifier(t, ctx, db, cfgB, campaignID, "run-b", identityB)
	histJournal := hostAuditJournal{
		Journal: sqlitejournal.Journal{DB: db}, mapRunPath: vB.MapRunResource, domainRoot: cfgB.Root,
	}
	auditB, err := newHostAudit(histJournal, &idleCampaignAuditLauncher{root: cfgB.Stages}, cfgB.Records)
	if err != nil {
		t.Fatal(err)
	}
	if err := auditB(ctx, cfgB.Source); err != nil {
		t.Fatalf("second slot admission audit after fresh VM: %v", err)
	}
	foreign := &retainedCampaignAuditLauncher{
		idleCampaignAuditLauncher: idleCampaignAuditLauncher{root: cfgB.Stages},
		effects: []podmanruntime.RetainedEffect{
			{IntentID: "intent-a", ID: strings.Repeat("a", 64), Status: "exited", Stage: stageA},
		},
	}
	foreignAudit, err := newHostAudit(histJournal, foreign, cfgB.Records)
	if err != nil {
		t.Fatal(err)
	}
	if err := foreignAudit(ctx, cfgB.Source); err == nil || !strings.Contains(err.Error(), "retained container outside current runtime domain") {
		t.Fatalf("foreign-domain retained container accepted or wrong failure: %v", err)
	}
	launchedB := false
	if err := admission.Execute(ctx, control, campaignAuditJournal{Journal: sqlitejournal.Journal{DB: db}, audit: auditB}, idleCampaignAuditRuntime{}, admission.Request{
		IntentID: "intent-b", RunID: "run-b", Workspace: cfgB.Source, Baseline: headCommit(t, cfgB.Source),
	}, func(context.Context, recovery.Intent, *workspace.Lease) error {
		launchedB = true
		return nil
	}); err != nil {
		t.Fatalf("second slot admission in fresh domain: %v", err)
	}
	if !launchedB {
		t.Fatal("second slot did not reach worker after historical domain audit")
	}
}
