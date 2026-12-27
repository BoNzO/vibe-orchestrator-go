package offline_test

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

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/admission"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/offline"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

type idleRuntime struct{}

func (idleRuntime) Inventory(context.Context) ([]recovery.Worker, error) { return nil, nil }
func (idleRuntime) Stop(context.Context, recovery.Worker) error          { return nil }

type fixtureLauncher struct {
	root            string
	j               sqlitejournal.Journal
	badOutcome      bool
	containedIntent string
	unchangedIntent string
}

func (l fixtureLauncher) StagePath(id string) string {
	h := sha256.Sum256([]byte(id))
	return filepath.Join(l.root, hex.EncodeToString(h[:]))
}
func (l fixtureLauncher) OutputPath(id string) string {
	return filepath.Join(l.root, ".outputs", filepath.Base(l.StagePath(id))+".jsonl")
}
func (l fixtureLauncher) ObserveRetainedAll(_ context.Context, history []recovery.Intent) ([]podmanruntime.RetainedEffect, error) {
	var result []podmanruntime.RetainedEffect
	for _, i := range history {
		h := sha256.Sum256([]byte(i.ID))
		result = append(result, podmanruntime.RetainedEffect{IntentID: i.ID, ID: hex.EncodeToString(h[:]), Status: "exited", Stage: l.StagePath(i.ID)})
	}
	return result, nil
}
func (l fixtureLauncher) Launch(ctx context.Context, i recovery.Intent, lease *workspace.Lease, _ opencode.RunConfig) (opencode.Outcome, error) {
	stage := l.StagePath(i.ID)
	if err := l.j.ExpectEffect(ctx, i.ID, "staging", stage, i.CheckpointCommit); err != nil {
		return opencode.Outcome{}, err
	}
	if _, err := workspace.ExportBaseline(ctx, lease, i.CheckpointCommit, stage, workspace.BaselineLimits{MaxFiles: 10, MaxFileBytes: 1024, MaxTotalBytes: 4096}); err != nil {
		return opencode.Outcome{}, err
	}
	if err := l.j.ObserveEffect(ctx, i.ID, "staging", stage, i.CheckpointCommit); err != nil {
		return opencode.Outcome{}, err
	}
	if i.ID != l.unchangedIntent {
		if err := os.WriteFile(filepath.Join(stage, "app.txt"), []byte(i.ID+"\n"), 0600); err != nil {
			return opencode.Outcome{}, err
		}
	}
	name := "vibe-" + filepath.Base(stage)
	if err := l.j.ExpectEffect(ctx, i.ID, "container", name, "fixture-image"); err != nil {
		return opencode.Outcome{}, err
	}
	containerID := sha256.Sum256([]byte(i.ID))
	if err := l.j.ObserveEffect(ctx, i.ID, "container", name, hex.EncodeToString(containerID[:])); err != nil {
		return opencode.Outcome{}, err
	}
	if l.containedIntent == i.ID {
		raw := []byte("diagnostic invalid event stream\n")
		h := sha256.Sum256(raw)
		hash := hex.EncodeToString(h[:])
		if err := l.j.ExpectEffect(ctx, i.ID, "output", l.OutputPath(i.ID), hash); err != nil {
			return opencode.Outcome{}, err
		}
		if err := os.WriteFile(l.OutputPath(i.ID), raw, 0o600); err != nil {
			return opencode.Outcome{}, err
		}
		if err := l.j.ObserveEffect(ctx, i.ID, "output", l.OutputPath(i.ID), hash); err != nil {
			return opencode.Outcome{}, err
		}
		return opencode.Outcome{}, podmanruntime.ContainedFailure(errors.New("offline launcher: invalid event stream"))
	}
	raw := []byte("{\"type\":\"step_finish\",\"sessionID\":\"fixture\",\"part\":{\"reason\":\"stop\"}}\n")
	h := sha256.Sum256(raw)
	hash := hex.EncodeToString(h[:])
	if err := l.j.ExpectEffect(ctx, i.ID, "output", l.OutputPath(i.ID), hash); err != nil {
		return opencode.Outcome{}, err
	}
	if err := os.WriteFile(l.OutputPath(i.ID), raw, 0600); err != nil {
		return opencode.Outcome{}, err
	}
	if err := l.j.ObserveEffect(ctx, i.ID, "output", l.OutputPath(i.ID), hash); err != nil {
		return opencode.Outcome{}, err
	}
	reason := "stop"
	if l.badOutcome {
		reason = "error"
	}
	return opencode.Outcome{SessionID: "fixture", Result: opencode.Result{SessionID: "fixture", TerminalReason: reason}, OutputHash: hash}, nil
}

func TestPipelineTwoSequentialRuns(t *testing.T) {
	ctx := context.Background()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	source, control, stages, records, proofs := filepath.Join(root, "source"), filepath.Join(root, "control"), filepath.Join(root, "stages"), filepath.Join(root, "records"), filepath.Join(root, "proofs")
	for _, p := range []string{source, control, stages, filepath.Join(stages, ".outputs"), records, proofs} {
		if err := os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) string {
		t.Helper()
		b, err := exec.Command("git", append([]string{"-C", source}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %s: %v", args, b, err)
		}
		return strings.TrimSpace(string(b))
	}
	git("init", "-q")
	if err := os.WriteFile(filepath.Join(source, "app.txt"), []byte("baseline\n"), 0600); err != nil {
		t.Fatal(err)
	}
	git("add", "app.txt")
	git("-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false", "commit", "-m", "base")
	base := git("rev-parse", "HEAD")
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	p, err := offline.New(control, records, proofs, db, idleRuntime{}, fixtureLauncher{root: stages, j: sqlitejournal.Journal{DB: db}}, workspace.CandidateLimits{MaxChanges: 1, MaxFileBytes: 1024, MaxTotalBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"first", "second"} {
		out, result, err := p.Execute(ctx, admission.Request{IntentID: id, RunID: "run", Workspace: source, Baseline: base}, opencode.RunConfig{}, []workspace.CandidateChange{{Path: "app.txt"}}, "")
		if err != nil || out.OutputHash != result.OutputHash || result.CandidateCommit == "" {
			t.Fatalf("offline run %s: %+v %+v %v", id, out, result, err)
		}
		intent, err := db.GetExecutionIntent(ctx, id)
		if err != nil || intent.Outcome != "completed" {
			t.Fatalf("run %s not completed: %+v %v", id, intent, err)
		}
		recovered, err := p.RecoverResult(ctx, id, "")
		if err != nil || recovered.CandidateCommit != result.CandidateCommit || recovered.Evidence != result.Evidence {
			t.Fatalf("idempotent result recovery %s: %+v %v", id, recovered, err)
		}
		if git("rev-parse", "HEAD") != base || git("status", "--porcelain") != "" {
			t.Fatal("canonical checkout altered")
		}
	}
	rogue := filepath.Join(stages, "unowned-staging")
	if err := os.Mkdir(rogue, 0700); err != nil {
		t.Fatal(err)
	}
	if _, _, err := p.Execute(ctx, admission.Request{IntentID: "rogue-blocked", RunID: "run", Workspace: source, Baseline: base}, opencode.RunConfig{}, []workspace.CandidateChange{{Path: "app.txt"}}, ""); err == nil {
		t.Fatal("historical unowned staging did not block admission")
	}
	if _, err := db.GetExecutionIntent(ctx, "rogue-blocked"); err == nil {
		t.Fatal("unowned staging discovered after intent preparation")
	}
	if err := os.Remove(rogue); err != nil {
		t.Fatal(err)
	}
	other, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = other.Close() }()
	if err := other.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := other.PrepareExecutionIntent(ctx, "after-rogue", "run", source); err != storage.ErrExecutionQuarantined {
		t.Fatalf("historical incident did not persist after artifact disappeared: %v", err)
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM execution_effects WHERE intent_id='second' AND kind='output'`); err != nil {
		t.Fatal(err)
	}
	if _, err := p.RecoverResult(ctx, "second", ""); err == nil {
		t.Fatal("missing historical output ledger accepted")
	}
	incidents, err := db.UnresolvedExecutionIncidents(ctx)
	if err != nil || len(incidents) != 1 || incidents[0].IntentID != "second" {
		t.Fatalf("missing output ledger did not persist quarantine: %+v %v", incidents, err)
	}
}

func TestInvalidOutcomeDoesNotImport(t *testing.T) {
	ctx := context.Background()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	source, control, stages, records, proofs := filepath.Join(root, "source"), filepath.Join(root, "control"), filepath.Join(root, "stages"), filepath.Join(root, "records"), filepath.Join(root, "proofs")
	for _, path := range []string{source, control, stages, filepath.Join(stages, ".outputs"), records, proofs} {
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) string {
		b, err := exec.Command("git", append([]string{"-C", source}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, b)
		}
		return strings.TrimSpace(string(b))
	}
	git("init", "-q")
	if err := os.WriteFile(filepath.Join(source, "app.txt"), []byte("baseline\n"), 0600); err != nil {
		t.Fatal(err)
	}
	git("add", "app.txt")
	git("-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "base")
	base := git("rev-parse", "HEAD")
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	bad, err := offline.New(control, records, proofs, db, idleRuntime{}, fixtureLauncher{root: stages, j: sqlitejournal.Journal{DB: db}, badOutcome: true}, workspace.CandidateLimits{MaxChanges: 1, MaxFileBytes: 1024, MaxTotalBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := bad.Execute(ctx, admission.Request{IntentID: "invalid", RunID: "run", Workspace: source, Baseline: base}, opencode.RunConfig{}, []workspace.CandidateChange{{Path: "app.txt"}}, ""); err == nil {
		t.Fatal("invalid launcher outcome accepted")
	}
	effects, err := db.ListExecutionEffects(ctx, "invalid")
	if err != nil {
		t.Fatal(err)
	}
	for _, effect := range effects {
		if effect.Kind == "candidate" {
			t.Fatal("candidate imported from invalid execution")
		}
	}
}

func TestInvalidCandidatePathDoesNotCreateIntentOrEffect(t *testing.T) {
	ctx := context.Background()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	source, control, stages, records, proofs := filepath.Join(root, "source"), filepath.Join(root, "control"), filepath.Join(root, "stages"), filepath.Join(root, "records"), filepath.Join(root, "proofs")
	for _, path := range []string{source, control, stages, filepath.Join(stages, ".outputs"), records, proofs} {
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) string {
		b, err := exec.Command("git", append([]string{"-C", source}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, b)
		}
		return strings.TrimSpace(string(b))
	}
	git("init", "-q")
	if err := os.WriteFile(filepath.Join(source, "app.txt"), []byte("baseline\n"), 0600); err != nil {
		t.Fatal(err)
	}
	git("add", "app.txt")
	git("-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "base")
	base := git("rev-parse", "HEAD")
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	p, err := offline.New(control, records, proofs, db, idleRuntime{}, fixtureLauncher{root: stages, j: sqlitejournal.Journal{DB: db}}, workspace.CandidateLimits{MaxChanges: 1, MaxFileBytes: 1024, MaxTotalBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := p.Execute(ctx, admission.Request{IntentID: "invalid-path", RunID: "run", Workspace: source, Baseline: base}, opencode.RunConfig{}, []workspace.CandidateChange{{Path: "engine/parser/ (duplicate counting helper, if needed)"}}, ""); err == nil || !strings.Contains(err.Error(), "unsafe candidate path") {
		t.Fatalf("invalid candidate path error: %v", err)
	}
	var intents, effects int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM execution_intents WHERE run_id='run'`).Scan(&intents); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM execution_effects`).Scan(&effects); err != nil {
		t.Fatal(err)
	}
	if intents != 0 || effects != 0 {
		t.Fatalf("invalid path left durable effects: intents=%d effects=%d", intents, effects)
	}
}

type busyRuntime struct{}

func (busyRuntime) Inventory(context.Context) ([]recovery.Worker, error) {
	return []recovery.Worker{{ID: "w1", IntentID: "i1"}}, nil
}
func (busyRuntime) Stop(context.Context, recovery.Worker) error { return nil }

// I99: quiescence is the drain oracle; writers that remain fail closed.
func TestQuiesceRequiresEmptyInventory(t *testing.T) {
	ctx := context.Background()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mk := func(name string) string {
		dir := filepath.Join(root, name)
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run", "created", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	journal := sqlitejournal.Journal{DB: db}
	limits := workspace.CandidateLimits{MaxChanges: 1, MaxFileBytes: 1024, MaxTotalBytes: 1024}
	idle, err := offline.New(mk("control"), mk("records"), mk("proofs"), db, idleRuntime{}, fixtureLauncher{root: mk("stages"), j: journal}, limits)
	if err != nil {
		t.Fatal(err)
	}
	if err := idle.Quiesce(ctx); err != nil {
		t.Fatalf("idle quiesce: %v", err)
	}
	busy, err := offline.New(mk("control2"), mk("records2"), mk("proofs2"), db, busyRuntime{}, fixtureLauncher{root: mk("stages2"), j: journal}, limits)
	if err != nil {
		t.Fatal(err)
	}
	if err := busy.Quiesce(ctx); err == nil {
		t.Fatal("writers remaining reported quiescent")
	}
}

func TestPipelineContainedInvalidStreamAbortsAndNextRunProceeds(t *testing.T) {
	testContainedWorker(t, "stream")
}

func TestR7WorkerWithoutCandidateSettlesBeforeNextLaunch(t *testing.T) {
	for _, mode := range []string{"missing", "unchanged", "partial"} {
		t.Run(mode, func(t *testing.T) { testContainedWorker(t, mode) })
	}
}

func testContainedWorker(t *testing.T, mode string) {
	ctx := context.Background()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	source, control, stages, records, proofs := filepath.Join(root, "source"), filepath.Join(root, "control"), filepath.Join(root, "stages"), filepath.Join(root, "records"), filepath.Join(root, "proofs")
	for _, p := range []string{source, control, stages, filepath.Join(stages, ".outputs"), records, proofs} {
		if err := os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) string {
		b, err := exec.Command("git", append([]string{"-C", source}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, b)
		}
		return strings.TrimSpace(string(b))
	}
	git("init", "-q")
	if err := os.WriteFile(filepath.Join(source, "app.txt"), []byte("baseline\n"), 0600); err != nil {
		t.Fatal(err)
	}
	git("add", "app.txt")
	git("-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "base")
	base := git("rev-parse", "HEAD")
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"first", "second"} {
		if err := db.CreateRun(ctx, db, id, "created", "h", "prd.md"); err != nil {
			t.Fatal(err)
		}
	}
	launcher := fixtureLauncher{root: stages, j: sqlitejournal.Journal{DB: db}}
	changes := []workspace.CandidateChange{{Path: "app.txt"}}
	if mode == "stream" {
		launcher.containedIntent = "first"
	}
	if mode == "missing" || mode == "unchanged" {
		launcher.unchangedIntent = "first"
	}
	if mode == "missing" || mode == "partial" {
		changes = append(changes, workspace.CandidateChange{Path: "internal/cli/reconcile_fail_on_duplicates_test.go"})
	}
	p, err := offline.New(control, records, proofs, db, idleRuntime{}, launcher, workspace.CandidateLimits{MaxChanges: 2, MaxFileBytes: 1024, MaxTotalBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := p.Execute(ctx, admission.Request{IntentID: "first", RunID: "first", Workspace: source, Baseline: base}, opencode.RunConfig{}, changes, ""); err == nil || !podmanruntime.IsContainedFailure(err) {
		t.Fatalf("contained failure error: %v", err)
	}
	var count int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM execution_effects WHERE intent_id='first' AND kind='candidate'").Scan(&count); err != nil || count != 0 {
		t.Fatalf("candidate effects=%d err=%v", count, err)
	}
	first, err := db.GetExecutionIntent(ctx, "first")
	if err != nil || first.Phase != "settled" || first.Outcome != "aborted" {
		t.Fatalf("first contained intent not settled aborted: %+v %v", first, err)
	}
	incidents, err := db.UnresolvedExecutionIncidents(ctx)
	if err != nil || len(incidents) != 0 {
		t.Fatalf("contained failure left open incident: %+v %v", incidents, err)
	}
	raw, err := os.ReadFile(launcher.OutputPath("first"))
	want := "{\"type\":\"step_finish\",\"sessionID\":\"fixture\",\"part\":{\"reason\":\"stop\"}}\n"
	if mode == "stream" {
		want = "diagnostic invalid event stream\n"
	}
	if err != nil || string(raw) != want {
		t.Fatalf("diagnostic output lost: %q %v", raw, err)
	}
	out, result, err := p.Execute(ctx, admission.Request{IntentID: "second", RunID: "second", Workspace: source, Baseline: base}, opencode.RunConfig{}, []workspace.CandidateChange{{Path: "app.txt"}}, "")
	if err != nil || result.CandidateCommit == "" || out.OutputHash != result.OutputHash {
		t.Fatalf("next run after contained failure: %+v %+v %v", out, result, err)
	}
	pending, err := db.PendingExecutionIntents(ctx)
	if err != nil || len(pending) != 0 {
		t.Fatalf("pending after contained recovery: %+v %v", pending, err)
	}
}
