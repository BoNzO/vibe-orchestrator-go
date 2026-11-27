package finalize_test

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

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/evidence"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/finalize"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

type quietRuntime struct{}

func (quietRuntime) Inventory(context.Context) ([]recovery.Worker, error) { return nil, nil }
func (quietRuntime) Stop(context.Context, recovery.Worker) error          { return nil }

type outputLocator string

func (o outputLocator) OutputPath(id string) string { return filepath.Join(string(o), id+".jsonl") }

type manifestVerifier struct{ store evidence.Store }

func (v manifestVerifier) Verify(ctx context.Context, i recovery.Intent, id string) error {
	m, err := v.store.Get(ctx, id)
	if err != nil {
		return err
	}
	if m.Intent != i {
		return errors.New("manifest intent mismatch")
	}
	return nil
}

func git(t *testing.T, root string, args ...string) string {
	t.Helper()
	b, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %s: %v", args, b, err)
	}
	return strings.TrimSpace(string(b))
}

func TestFinalizeTwoSequentialExecutionsAndQuarantine(t *testing.T) {
	ctx := context.Background()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	source, control, outputs, proofs := filepath.Join(root, "source"), filepath.Join(root, "control"), filepath.Join(root, "outputs"), filepath.Join(root, "proofs")
	for _, p := range []string{source, control, outputs, proofs} {
		if err := os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	git(t, source, "init", "-q")
	if err := os.WriteFile(filepath.Join(source, "app.txt"), []byte("baseline\n"), 0600); err != nil {
		t.Fatal(err)
	}
	git(t, source, "add", "app.txt")
	git(t, source, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false", "commit", "-m", "base")
	base := git(t, source, "rev-parse", "HEAD")
	dbPath := filepath.Join(root, "state.db")
	db, err := storage.Open(dbPath, nil)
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
	store, err := evidence.Open(proofs)
	if err != nil {
		t.Fatal(err)
	}
	locator := outputLocator(outputs)
	results := make(map[string]storage.ExecutionResult)
	for _, id := range []string{"first", "second"} {
		i, err := db.PrepareExecutionIntent(ctx, id, "run", source)
		if err != nil {
			t.Fatal(err)
		}
		lease, err := workspace.Acquire(source)
		if err != nil {
			t.Fatal(err)
		}
		cp, err := workspace.CreateCheckpoint(ctx, lease, "run", id, base)
		if err != nil {
			t.Fatal(err)
		}
		i, err = db.RecordIntentCheckpoint(ctx, id, i.Revision, cp.Ref, cp.Commit)
		if err != nil {
			t.Fatal(err)
		}
		i, err = db.AuthorizeExecutionIntent(ctx, id, i.Revision)
		if err != nil {
			t.Fatal(err)
		}
		stage := filepath.Join(root, "stage-"+id)
		if err := os.Mkdir(stage, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(stage, "app.txt"), []byte(id+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
		agent, err := workspace.Acquire(stage)
		if err != nil {
			t.Fatal(err)
		}
		ref, err := workspace.ExpectedCheckpointRef("run", "candidate-"+id)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExpectExecutionEffect(ctx, id, "candidate", ref, base); err != nil {
			t.Fatal(err)
		}
		candidate, err := workspace.ImportCandidate(ctx, lease, agent, "run", "candidate-"+id, base, []workspace.CandidateChange{{Path: "app.txt"}}, workspace.CandidateLimits{MaxChanges: 1, MaxFileBytes: 1024, MaxTotalBytes: 1024})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.RecordExecutionEffect(ctx, id, "candidate", ref, 1, candidate.Commit); err != nil {
			t.Fatal(err)
		}
		if err := agent.Release(); err != nil {
			t.Fatal(err)
		}
		if err := lease.Release(); err != nil {
			t.Fatal(err)
		}
		output := []byte("{\"session\":\"" + id + "\"}\n")
		h := sha256.Sum256(output)
		hash := hex.EncodeToString(h[:])
		if _, err := db.ExpectExecutionEffect(ctx, id, "output", locator.OutputPath(id), hash); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(locator.OutputPath(id), output, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := db.RecordExecutionEffect(ctx, id, "output", locator.OutputPath(id), 1, hash); err != nil {
			t.Fatal(err)
		}
		authorized := recovery.Intent{ID: id, RunID: "run", Workspace: source, Phase: "authorized", Revision: i.Revision, CheckpointRef: cp.Ref, CheckpointCommit: cp.Commit}
		preserved := sha256.Sum256([]byte(id))
		evidenceID, err := store.Put(ctx, evidence.Manifest{Version: 1, Intent: authorized, PreservationSHA256: hex.EncodeToString(preserved[:])})
		if err != nil {
			t.Fatal(err)
		}
		i, err = db.SettleExecutionIntent(ctx, id, i.Revision, i.Phase, "reconciled", evidenceID)
		if err != nil {
			t.Fatal(err)
		}
		result := storage.ExecutionResult{IntentID: id, CandidateRef: candidate.Ref, CandidateCommit: candidate.Commit, OutputHash: hash, Evidence: evidenceID}
		results[id] = result
		if err := db.BindExecutionResult(ctx, result); err != nil {
			t.Fatal(err)
		}
		if err := finalize.Complete(ctx, control, db, quietRuntime{}, manifestVerifier{store}, locator, result); err != nil {
			t.Fatalf("complete %s: %v", id, err)
		}
		got, err := db.GetExecutionIntent(ctx, id)
		if err != nil || got.Outcome != "completed" {
			t.Fatalf("completion %s: %+v %v", id, got, err)
		}
		if git(t, source, "rev-parse", "HEAD") != base || git(t, source, "status", "--porcelain") != "" {
			t.Fatal("canonical checkout changed")
		}
	}
	if err := os.WriteFile(locator.OutputPath("second"), []byte("tampered output\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := finalize.Complete(ctx, control, db, quietRuntime{}, manifestVerifier{store}, locator, results["second"]); err == nil {
		t.Fatal("tampered historical output accepted")
	}
	if err := os.WriteFile(filepath.Join(proofs, results["first"].Evidence+".json"), []byte("tampered evidence"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := finalize.Complete(ctx, control, db, quietRuntime{}, manifestVerifier{store}, locator, results["first"]); err == nil {
		t.Fatal("tampered historical evidence accepted")
	}
	other, err := storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = other.Close() })
	if err := other.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	incidents, err := other.UnresolvedExecutionIncidents(ctx)
	if err != nil || len(incidents) != 2 || incidents[0].IntentID != "first" || incidents[1].IntentID != "second" {
		t.Fatalf("quarantine not persistent: %+v %v", incidents, err)
	}
	if _, err := other.PrepareExecutionIntent(ctx, "third", "run", source); !errors.Is(err, storage.ErrExecutionQuarantined) {
		t.Fatalf("new writer admitted after tamper: %v", err)
	}
}

func TestFinalizeLockAndJournalReadFailuresQuarantineDomain(t *testing.T) {
	ctx := context.Background()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	control, proofs, output := filepath.Join(root, "control"), filepath.Join(root, "proofs"), filepath.Join(root, "outputs")
	for _, path := range []string{control, proofs, output} {
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	dbPath := filepath.Join(root, "state.db")
	db, err := storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	var store evidence.Store
	locator := outputLocator(output)
	result := storage.ExecutionResult{IntentID: "missing"}
	if err := finalize.Complete(ctx, control, nil, quietRuntime{}, manifestVerifier{store}, locator, result); err == nil {
		t.Fatal("nil database accepted")
	}
	closed, err := storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := finalize.Complete(ctx, control, closed, quietRuntime{}, manifestVerifier{store}, locator, storage.ExecutionResult{IntentID: "unknown"}); err == nil {
		t.Fatal("missing intent accepted")
	}
	if err := closed.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = reopened.Close() }()
	if err := reopened.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	assertDomainIncident(t, reopened, "finalize-intent-read")
}

func TestFinalizeControlLockContentionDoesNotQuarantineDomain(t *testing.T) {
	ctx := context.Background()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	control, proofs, output := filepath.Join(root, "control"), filepath.Join(root, "proofs"), filepath.Join(root, "outputs")
	for _, path := range []string{control, proofs, output} {
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	lease, err := workspace.Acquire(control)
	if err != nil {
		t.Fatal(err)
	}
	var store evidence.Store
	err = finalize.Complete(ctx, control, db, quietRuntime{}, manifestVerifier{store}, outputLocator(output), storage.ExecutionResult{IntentID: "unknown"})
	_ = lease.Release()
	if err == nil {
		t.Fatal("busy finalizer control lock accepted")
	}
	rows, err := db.QueryContext(ctx, `SELECT COUNT(*) FROM execution_domain_incidents WHERE status='open'`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("missing incident count")
	}
	var count int
	if err := rows.Scan(&count); err != nil || count != 0 {
		t.Fatalf("normal lock contention quarantined domain: count=%d err=%v", count, err)
	}
}

func assertDomainIncident(t *testing.T, db *storage.DB, want string) {
	t.Helper()
	rows, err := db.QueryContext(context.Background(), `SELECT key FROM execution_domain_incidents WHERE status='open' ORDER BY key`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var keys []string
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			t.Fatal(err)
		}
		keys = append(keys, key)
	}
	if err := rows.Err(); err != nil || len(keys) != 1 || keys[0] != want {
		t.Fatalf("domain quarantine keys=%v want=%s err=%v", keys, want, err)
	}
}
