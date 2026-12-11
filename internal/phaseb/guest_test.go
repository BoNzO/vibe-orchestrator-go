//nolint:testpackage // internal composition seam
package phaseb

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/controller"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

type guestRuntime struct{}

func (guestRuntime) Inventory(context.Context) ([]recovery.Worker, error) { return nil, nil }
func (guestRuntime) Stop(context.Context, recovery.Worker) error          { return nil }

type guestLauncher struct{ root string }

func (l guestLauncher) Launch(context.Context, recovery.Intent, *workspace.Lease, opencode.RunConfig) (opencode.Outcome, error) {
	return opencode.Outcome{}, errors.New("guest test launcher does not execute")
}
func (l guestLauncher) StagePath(id string) string { return filepath.Join(l.root, "stages", id) }
func (l guestLauncher) OutputPath(id string) string {
	return filepath.Join(l.root, "outputs", id+".json")
}
func (l guestLauncher) ObserveRetainedAll(context.Context, []recovery.Intent) ([]podmanruntime.RetainedEffect, error) {
	return nil, nil
}

func TestGuestEntryHasNoSQLiteOpenOrOfflineNew(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(file), "guest.go"))
	if err != nil {
		t.Fatal(err)
	}
	source := string(raw)
	for _, forbidden := range []string{"storage.Open", "offline.New(", "*storage.DB"} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("guest entry contains forbidden host dependency %q", forbidden)
		}
	}
}

func TestGuestCompositionUsesRemoteJournalWithoutSQLite(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	journalPath := filepath.Join(root, "state.db")
	db, err := storage.Open(journalPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	plan := contracts.Plan{
		SchemaVersion: 1,
		Requirements:  []contracts.Requirement{{ID: "R1", Text: "requirement", AcceptanceCriteria: "ok"}},
		Tasks: []contracts.PlanTask{{
			ID: "task-1", Title: "task", Description: "do it",
			RequirementIDs: []string{"R1"}, ExpectedFiles: []string{"main.go"},
			Verification: []string{"go test ./..."}, AcceptanceCriteria: []string{"works"},
		}},
	}
	if err := db.CreateRun(ctx, db, "run-1", "ready", "prd-hash", "prd.md"); err != nil {
		t.Fatal(err)
	}
	if err := db.CreatePlanVersion(ctx, db, "pv-1", "run-1", 1, plan); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateTasks(ctx, db, "run-1", "pv-1", "pending", plan.Tasks); err != nil {
		t.Fatal(err)
	}
	continuity := filepath.Join(root, "continuity.json")
	if err := os.WriteFile(continuity, []byte(`{"version":1,"domains":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	store := runtimeauthority.NewStore(filepath.Join(root, "authority.json"))
	store.ContinuityPath = continuity
	record, token, err := store.Create(runtimeauthority.CreateRequest{
		DomainRoot: root, Journal: journalPath,
		VMName: "vm-1", MachineID: "machine-1", InstanceID: "instance-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	journal, err := runtimeauthority.NewStorageJournal(db, journalPath)
	if err != nil {
		t.Fatal(err)
	}
	journal.WithLoopCommandHandler(controller.NewHostLoopCommandHandler(db))
	guest := runtimeauthority.Guest{
		DomainRoot: root, Journal: journalPath, VMName: "vm-1", MachineID: "machine-1",
		InstanceID: "instance-1", Epoch: record.Epoch, Token: token,
	}

	clientConn, serverConn := net.Pipe()
	done := make(chan error, 1)
	go func() {
		done <- runtimeauthority.ServeHostAuthorityWithJournal(ctx, serverConn, store, journal)
	}()
	client, err := runtimeauthority.NewGuestClient(clientConn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = client.Close()
		select {
		case err := <-done:
			if err != nil && !errors.Is(err, context.Canceled) {
				t.Logf("dispatcher ended: %v", err)
			}
		case <-time.After(2 * time.Second):
		}
	})

	control := filepath.Join(root, "control")
	records := filepath.Join(root, "records")
	proofs := filepath.Join(root, "proofs")
	stages := filepath.Join(root, "stages")
	for _, dir := range []string{control, records, proofs, stages} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	loop := orchestrator.LoopConfig{
		RunID: "run-1", RunDir: filepath.Join(root, "run"), WorkspaceRoot: root,
		MaxAttempts: 1, Offline: &orchestrator.OfflineExecution{},
	}
	comp, err := NewGuestComposition(client, guest, "run-1", GuestPaths{Control: control, Records: records, Proofs: proofs}, GuestComponents{
		Runtime: guestRuntime{}, Launcher: guestLauncher{root: root},
		Limits: workspace.CandidateLimits{MaxChanges: 1, MaxFileBytes: 1024, MaxTotalBytes: 4096},
	}, loop)
	if err != nil {
		t.Fatal(err)
	}
	if comp.Journal == nil || comp.LoopJournal == nil || comp.Pipeline == nil {
		t.Fatalf("incomplete guest composition: %#v", comp)
	}
	snap, err := comp.LoopJournal.LoadSnapshot(ctx, "run-1")
	if err != nil {
		t.Fatalf("remote snapshot: %v", err)
	}
	if snap.Run.ID != "run-1" || !snap.HasPlan || len(snap.Tasks) != 1 {
		t.Fatalf("unexpected remote snapshot: %+v", snap)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	_, _ = comp.Run(cancelled)
}

func TestGuestCompositionServiceCoverage(t *testing.T) {
	cfg := Config{RunID: "run", Root: t.TempDir(), Source: t.TempDir(), Podman: "/usr/bin/podman", Agent: "build", Model: "fixture"}
	loop := guestLoopConfig(cfg)
	if loop.RunID != "run" || loop.Offline == nil {
		t.Fatalf("guest loop config: %+v", loop)
	}
	_ = stdioTransport{}.Close()
	if code := GuestMain(filepath.Join(t.TempDir(), "missing.json"), strings.NewReader(""), io.Discard, io.Discard); code == 0 {
		t.Fatal("missing guest config accepted")
	}
	if err := (&Composition{}).ServeAuthority(context.Background(), nil); err == nil {
		t.Fatal("empty authority composition accepted")
	}
}

// The default guest launcher is the remote M2 launcher: it composes the pinned
// relay and typed remote M2 adapters instead of the local SQLite launcher.
func TestGuestDefaultLauncherUsesRemoteM2(t *testing.T) {
	f := newRemoteM2Fixture(t, "intent-guest-launcher")
	cfg, _ := fixture(t)
	stages, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cfg.Stages = filepath.Join(stages, "staging")
	if err := os.MkdirAll(filepath.Join(cfg.Stages, ".outputs"), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg.GatewayPort = 1234
	bin := filepath.Join(stages, "podman")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	runtime, err := podmanruntime.New(bin, "dedicated", 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	launcher, err := newGuestLauncher(cfg, runtime, f.journal, f.journal, f.gw)
	if err != nil {
		t.Fatal(err)
	}
	if launcher == nil {
		t.Fatal("guest default launcher is nil")
	}
}

func TestGuestEntryRequiresLogicalJournal(t *testing.T) {
	cfg, _ := fixture(t)
	path := filepath.Join(t.TempDir(), "guest.json")
	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	if code := GuestMain(path, strings.NewReader(""), &out, &stderr); code == 0 {
		t.Fatal("missing journal ref accepted")
	}
	if out.Len() != 0 || !strings.Contains(stderr.String(), "journal_ref") {
		t.Fatal("missing journal_ref was not rejected before transport")
	}
}

func TestGuestEntrySendsOnlyLogicalJournal(t *testing.T) {
	cfg, _ := fixture(t)
	cfg.JournalRef = "journal-test"
	cfg.DomainRef = "domain-test"
	cfg.GatewayPort = 8080
	path := filepath.Join(t.TempDir(), "guest.json")
	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	if code := GuestMain(path, strings.NewReader(""), &out, &stderr); code == 0 {
		t.Fatal("closed authority accepted")
	}
	var request struct {
		Guest runtimeauthority.Guest `json:"guest"`
	}
	if err := json.Unmarshal(out.Bytes(), &request); err != nil {
		t.Fatal("missing authority request")
	}
	if request.Guest.Journal != "" || request.Guest.JournalRef != cfg.JournalRef {
		t.Fatal("guest sent physical or incorrect journal binding")
	}
	if request.Guest.DomainRoot != "" || request.Guest.DomainRef != cfg.DomainRef {
		t.Fatal("guest sent physical or incorrect domain binding")
	}
}
