package offline

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/admission"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/discovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/enginebridge"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
	"net"
)

type idleAuthorityRuntime struct{}

func (idleAuthorityRuntime) Inventory(context.Context) ([]recovery.Worker, error) { return nil, nil }
func (idleAuthorityRuntime) Stop(context.Context, recovery.Worker) error          { return nil }

type authorityLauncher struct {
	root string
	j    enginebridge.Journal
}

func (l *authorityLauncher) StagePath(id string) string {
	h := sha256.Sum256([]byte(id))
	return filepath.Join(l.root, hex.EncodeToString(h[:]))
}
func (l *authorityLauncher) OutputPath(id string) string {
	return filepath.Join(l.root, ".outputs", filepath.Base(l.StagePath(id))+".jsonl")
}
func (l *authorityLauncher) ObserveRetainedAll(_ context.Context, history []recovery.Intent) ([]podmanruntime.RetainedEffect, error) {
	out := make([]podmanruntime.RetainedEffect, 0, len(history))
	for _, i := range history {
		h := sha256.Sum256([]byte(i.ID))
		out = append(out, podmanruntime.RetainedEffect{IntentID: i.ID, ID: hex.EncodeToString(h[:]), Status: "exited", Stage: l.StagePath(i.ID)})
	}
	return out, nil
}
func (l *authorityLauncher) Launch(ctx context.Context, i recovery.Intent, lease *workspace.Lease, _ opencode.RunConfig) (opencode.Outcome, error) {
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
	if err := os.WriteFile(filepath.Join(stage, "app.txt"), []byte("candidate\n"), 0o600); err != nil {
		return opencode.Outcome{}, err
	}
	name := "vibe-" + filepath.Base(stage)
	if err := l.j.ExpectEffect(ctx, i.ID, "container", name, "fixture-image"); err != nil {
		return opencode.Outcome{}, err
	}
	container := sha256.Sum256([]byte(i.ID))
	if err := l.j.ObserveEffect(ctx, i.ID, "container", name, hex.EncodeToString(container[:])); err != nil {
		return opencode.Outcome{}, err
	}
	raw := []byte("{\"type\":\"step_finish\",\"sessionID\":\"fixture\",\"part\":{\"reason\":\"stop\"}}\n")
	hash := sha256.Sum256(raw)
	if err := l.j.ExpectEffect(ctx, i.ID, "output", l.OutputPath(i.ID), hex.EncodeToString(hash[:])); err != nil {
		return opencode.Outcome{}, err
	}
	if err := os.WriteFile(l.OutputPath(i.ID), raw, 0o600); err != nil {
		return opencode.Outcome{}, err
	}
	if err := l.j.ObserveEffect(ctx, i.ID, "output", l.OutputPath(i.ID), hex.EncodeToString(hash[:])); err != nil {
		return opencode.Outcome{}, err
	}
	return opencode.Outcome{SessionID: "fixture", Result: opencode.Result{SessionID: "fixture", TerminalReason: "stop"}, OutputHash: hex.EncodeToString(hash[:])}, nil
}

func startProductAuthority(t *testing.T, store *runtimeauthority.Store, journal *runtimeauthority.StorageJournal) *runtimeauthority.GuestClient {
	t.Helper()
	clientConn, serverConn := net.Pipe()
	go func() {
		_ = runtimeauthority.ServeHostAuthorityWithJournal(context.Background(), serverConn, store, journal)
	}()
	client, err := runtimeauthority.NewGuestClient(clientConn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func TestProductVerifierRejectsMissingReplacedOrForeignArtifacts(t *testing.T) {
	ctx := context.Background()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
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
	workspaceDir := filepath.Join(root, "workspace")
	proofs := filepath.Join(root, "proofs")
	if err := os.MkdirAll(workspaceDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(proofs, 0o700); err != nil {
		t.Fatal(err)
	}
	intent, err := db.PrepareExecutionIntent(ctx, "intent", "run", workspaceDir)
	if err != nil {
		t.Fatal(err)
	}
	intent, err = db.RecordIntentCheckpoint(ctx, intent.ID, intent.Revision, "refs/vibe/checkpoints/run/intent", strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, intent.ID, intent.Revision); err != nil {
		t.Fatal(err)
	}
	artifact := filepath.Join(root, "output.jsonl")
	if err := os.WriteFile(artifact, []byte("output\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256([]byte("output\n"))
	if _, err := db.ExpectExecutionEffect(ctx, intent.ID, "output", artifact, hex.EncodeToString(hash[:])); err != nil {
		t.Fatal(err)
	}
	verifier, err := NewProductVerifier(db, proofs, root)
	if err != nil {
		t.Fatal(err)
	}
	if err := verifier.VerifyEffect(ctx, intent.ID, "output", artifact, hex.EncodeToString(hash[:])); err != nil {
		t.Fatalf("valid artifact rejected: %v", err)
	}
	if err := verifier.VerifyEffect(ctx, "other-intent", "output", artifact, hex.EncodeToString(hash[:])); err == nil {
		t.Fatal("foreign intent accepted")
	}
	if err := os.WriteFile(artifact, []byte("replaced\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := verifier.VerifyEffect(ctx, intent.ID, "output", artifact, hex.EncodeToString(hash[:])); err == nil {
		t.Fatal("replaced artifact accepted")
	}
	if err := os.Remove(artifact); err != nil {
		t.Fatal(err)
	}
	if err := verifier.VerifyEffect(ctx, intent.ID, "output", artifact, hex.EncodeToString(hash[:])); err == nil {
		t.Fatal("missing artifact accepted")
	}
	if err := verifier.VerifySettlement(ctx, intent.ID, "reconciled", strings.Repeat("f", 64)); err == nil {
		t.Fatal("missing evidence manifest accepted")
	}
}

func TestProductVerifierMapsGuestArtifactsAndRejectsEscape(t *testing.T) {
	ctx := context.Background()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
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
	proofs := filepath.Join(root, "proofs")
	if err := os.MkdirAll(proofs, 0o700); err != nil {
		t.Fatal(err)
	}
	intent, err := db.PrepareExecutionIntent(ctx, "intent", "run", "/fence")
	if err != nil {
		t.Fatal(err)
	}
	intent, err = db.RecordIntentCheckpoint(ctx, intent.ID, intent.Revision, "refs/vibe/checkpoints/run/intent", strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, intent.ID, intent.Revision); err != nil {
		t.Fatal(err)
	}
	artifact := filepath.Join(root, "output.jsonl")
	if err := os.WriteFile(artifact, []byte("output\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte("output\n"))
	logical := "/fence/output.jsonl"
	if _, err := db.ExpectExecutionEffect(ctx, intent.ID, "output", logical, hex.EncodeToString(sum[:])); err != nil {
		t.Fatal(err)
	}
	verifier, err := NewProductVerifier(db, proofs, root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := verifier.WithGuestMapping("/fence", root); err != nil {
		t.Fatal(err)
	}
	if got, err := verifier.MapResource(logical); err != nil || got != artifact {
		t.Fatalf("mapping = %q, %v", got, err)
	}
	if err := verifier.VerifyEffect(ctx, intent.ID, "output", logical, hex.EncodeToString(sum[:])); err != nil {
		t.Fatalf("mapped artifact rejected: %v", err)
	}
	// StorageJournal maps resources before invoking the verifier; the durable
	// ledger still holds the logical guest path.
	if err := verifier.VerifyEffect(ctx, intent.ID, "output", artifact, hex.EncodeToString(sum[:])); err != nil {
		t.Fatalf("pre-mapped artifact rejected: %v", err)
	}
	git := func(args ...string) string {
		t.Helper()
		raw, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git: %v: %s", err, raw)
		}
		return strings.TrimSpace(string(raw))
	}
	git("init", "-q")
	git("add", "output.jsonl")
	git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "commit", "-qm", "candidate")
	commit := git("rev-parse", "HEAD")
	ref := "refs/vibe/candidates/run/intent"
	git("update-ref", ref, commit)
	if _, err := db.ExpectExecutionEffect(ctx, intent.ID, "candidate", ref, commit); err != nil {
		t.Fatal(err)
	}
	if err := verifier.VerifyEffect(ctx, intent.ID, "candidate", ref, commit); err != nil {
		t.Fatalf("mapped candidate rejected: %v", err)
	}
	if err := verifier.VerifyEffect(ctx, intent.ID, "candidate", ref, strings.Repeat("f", 40)); err == nil {
		t.Fatal("altered candidate accepted")
	}

	for _, escape := range []string{"/fence/../outside", "/fence//etc/passwd", "/fence/../../etc/passwd", "/outside-host-roots"} {
		if _, err := verifier.MapResource(escape); err == nil {
			t.Fatalf("escape %q accepted", escape)
		}
	}
	link := filepath.Join(root, "linked-output.jsonl")
	if err := os.Symlink("/etc/passwd", link); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExpectExecutionEffect(ctx, intent.ID, "output", "/fence/linked-output.jsonl", strings.Repeat("0", 64)); err != nil {
		t.Fatal(err)
	}
	if err := verifier.VerifyEffect(ctx, intent.ID, "output", "/fence/linked-output.jsonl", strings.Repeat("0", 64)); err == nil {
		t.Fatal("symlinked artifact accepted")
	}
}

func TestProductPipelineUsesHostGuestAuthority(t *testing.T) {
	ctx := context.Background()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	source, control, stages, records, proofs := filepath.Join(root, "source"), filepath.Join(root, "control"), filepath.Join(root, "stages"), filepath.Join(root, "records"), filepath.Join(root, "proofs")
	for _, p := range []string{source, control, stages, filepath.Join(stages, ".outputs"), records, proofs} {
		if err := os.Mkdir(p, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) string {
		t.Helper()
		b, err := exec.Command("git", append([]string{"-C", source}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, b)
		}
		return strings.TrimSpace(string(b))
	}
	git("init", "-q")
	if err := os.WriteFile(filepath.Join(source, "app.txt"), []byte("baseline\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	git("add", "app.txt")
	git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "baseline")
	baseline := git("rev-parse", "HEAD")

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
	continuity := filepath.Join(root, "continuity.json")
	if err := os.WriteFile(continuity, []byte(`{"version":1,"domains":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	store := runtimeauthority.NewStore(filepath.Join(root, "authority.json"))
	store.ContinuityPath = continuity
	req := runtimeauthority.CreateRequest{DomainRoot: filepath.Join(root, "domain"), Journal: dbPath, VMName: "vm", MachineID: "machine", InstanceID: "instance"}
	if err := os.Mkdir(req.DomainRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	record, token, err := store.Create(req)
	if err != nil {
		t.Fatal(err)
	}
	launcher := &authorityLauncher{root: stages}
	baseJournal := sqlitejournal.Journal{DB: db}
	hostDiscovery, err := discovery.New(baseJournal, launcher, records)
	if err != nil {
		t.Fatal(err)
	}
	audit := auditedJournal{baseJournal, hostDiscovery}
	verifier, err := NewProductVerifier(db, proofs, root)
	if err != nil {
		t.Fatal(err)
	}
	journal, err := runtimeauthority.NewStorageJournalWithVerifier(db, dbPath, verifier)
	if err != nil {
		t.Fatal(err)
	}
	journal = journal.WithAuditIdle(audit.AuditIdle)
	client := startProductAuthority(t, store, journal)
	guest := runtimeauthority.Guest{DomainRoot: req.DomainRoot, JournalRef: record.JournalRef, VMName: req.VMName, MachineID: req.MachineID, InstanceID: req.InstanceID, Epoch: record.Epoch, Token: token}

	authority, err := NewRemoteJournal(client, guest)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := authority.PrepareForAttempt(ctx, "missing-attempt-intent", "run", source, "missing-attempt"); err == nil {
		t.Fatal("missing attempt was claimed")
	}
	closedConn, closedServer := net.Pipe()
	_ = closedServer.Close()
	closedClient, err := runtimeauthority.NewGuestClient(closedConn)
	if err != nil {
		t.Fatal(err)
	}
	closedJournal, err := NewRemoteJournal(closedClient, guest)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := closedJournal.Prepare(ctx, "unauthorized-intent", "run", source); err == nil {
		t.Fatal("prepare succeeded without a valid session")
	}
	if _, err := db.GetExecutionIntent(ctx, "unauthorized-intent"); err == nil {
		t.Fatal("missing session created an intent")
	}
	_ = closedClient.Close()

	if err := authority.QuarantineEffect(ctx, "missing-intent", "test"); err == nil {
		t.Fatal("missing intent was quarantined")
	}
	launcher.j = authority
	pipeline, err := NewWithJournal(control, records, proofs, authority, idleAuthorityRuntime{}, launcher, workspace.CandidateLimits{MaxChanges: 1, MaxFileBytes: 1024, MaxTotalBytes: 4096})
	if err != nil {
		t.Fatal(err)
	}
	out, result, err := pipeline.Execute(ctx, admission.Request{IntentID: "authority-intent", RunID: "run", Workspace: source, Baseline: baseline}, opencode.RunConfig{}, []workspace.CandidateChange{{Path: "app.txt"}}, "")
	if err != nil {
		t.Fatalf("integrated product run: %v", err)
	}
	if out.OutputHash != result.OutputHash || result.CandidateCommit == "" || result.Evidence == "" {
		t.Fatalf("result not durable: %+v %+v", out, result)
	}
	intent, err := db.GetExecutionIntent(ctx, "authority-intent")
	if err != nil || intent.Phase != "settled" || intent.Outcome != "completed" {
		t.Fatalf("bookkeeping did not complete: %+v %v", intent, err)
	}
	if err := authority.VerifyHistorical(ctx, intent.ID); err != nil {
		t.Fatalf("historical verification through host authority failed: %v", err)
	}
	effects, err := db.ListExecutionEffects(ctx, "authority-intent")
	if err != nil {
		t.Fatal(err)
	}
	expected, observed := 0, 0
	for _, effect := range effects {
		if effect.State == "expected" {
			expected++
		}
		if effect.State == "observed" {
			observed++
		}
	}
	if expected != 0 || observed == 0 {
		t.Fatalf("effects not settled through protocol: %+v", effects)
	}

	badGuest := guest
	badGuest.JournalRef = "wrong-journal"
	badRemote, err := NewRemoteJournal(client, badGuest)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := badRemote.Prepare(ctx, "wrong-journal-intent", "run", source); err == nil {
		t.Fatal("wrong logical journal accepted")
	}
	if _, err := db.GetExecutionIntent(ctx, "wrong-journal-intent"); err == nil {
		t.Fatal("wrong logical journal created an intent")
	}

	if _, err := authority.QuarantineExecution(ctx, "missing-intent", "test"); err == nil {
		t.Fatal("missing intent quarantined")
	}
	if _, err := authority.QuarantineDomain(ctx, "test-domain", "test"); err != nil {
		t.Fatalf("domain quarantine: %v", err)
	}
	if exists, err := authority.GatewayAuthorizationExists(ctx, "missing-intent"); err != nil || exists {
		t.Fatalf("gateway scope: %v %v", exists, err)
	}
	if _, _, err := authority.AbortedSettlement(ctx, "missing-intent"); err == nil {
		t.Fatal("missing abort evidence reported as settled")
	}
	if _, err := authority.ReworkResult(ctx, "run", "missing-attempt"); err == nil {
		t.Fatal("remote rework accepted missing attempt")
	}
	if _, err := authority.CandidateScope(ctx, "missing-intent", "run"); err == nil {
		t.Fatal("missing candidate scope reported as authorized")
	}
	if ok, err := authority.VerifiedAttemptClaim(ctx, "missing-intent", "run"); err != nil || ok {
		t.Fatalf("missing claim: %v %v", ok, err)
	}
	localJournal := newLocalPipelineJournal(db, nil)
	if _, _, err := localJournal.AbortedSettlement(ctx, "missing-intent"); err == nil {
		t.Fatal("local missing abort evidence reported as settled")
	}
	if _, err := localJournal.CandidateScope(ctx, "missing-intent", "run"); err == nil {
		t.Fatal("local missing candidate scope reported as authorized")
	}
	if ok, err := localJournal.VerifiedAttemptClaim(ctx, "missing-intent", "run"); err != nil || ok {
		t.Fatalf("local missing claim: %v %v", ok, err)
	}
	if _, err := localJournal.QuarantineDomain(ctx, "local-domain", "test"); err != nil {
		t.Fatalf("local domain quarantine: %v", err)
	}
	if exists, err := localJournal.GatewayAuthorizationExists(ctx, "missing-intent"); err != nil || exists {
		t.Fatalf("local gateway scope: %v %v", exists, err)
	}

	if _, err := store.RequestFence(record.Epoch, "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := authority.Prepare(ctx, "stale-intent", "run", source); err == nil {
		t.Fatal("stale epoch accepted")
	}
	if _, err := db.GetExecutionIntent(ctx, "stale-intent"); err == nil {
		t.Fatal("stale epoch created an intent")
	}
}

// I117: container/runtime observations are trusted only after the trusted
// launcher attests existence, intent ownership, state and immutable identity;
// the verifier enforces the ledger binding and the immutable-identity shape,
// and refuses an unbound or malformed observation.
func TestProductVerifierRuntimeObservationContract(t *testing.T) {
	ctx := context.Background()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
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
	workspaceDir := filepath.Join(root, "workspace")
	proofs := filepath.Join(root, "proofs")
	for _, p := range []string{workspaceDir, proofs} {
		if err := os.MkdirAll(p, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	intent, err := db.PrepareExecutionIntent(ctx, "intent", "run", workspaceDir)
	if err != nil {
		t.Fatal(err)
	}
	intent, err = db.RecordIntentCheckpoint(ctx, intent.ID, intent.Revision, "refs/vibe/checkpoints/run/intent", strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, intent.ID, intent.Revision); err != nil {
		t.Fatal(err)
	}
	verifier, err := NewProductVerifier(db, proofs, root)
	if err != nil {
		t.Fatal(err)
	}
	cid := strings.Repeat("b", 64)
	resource := "start:" + cid
	if _, err := db.ExpectExecutionEffect(ctx, intent.ID, "runtime", resource, cid); err != nil {
		t.Fatal(err)
	}
	if err := verifier.VerifyEffect(ctx, intent.ID, "runtime", resource, cid); err != nil {
		t.Fatalf("bound runtime observation rejected: %v", err)
	}
	// A well-formed identity that names another container must never become
	// an observed effect.
	if err := verifier.VerifyEffect(ctx, intent.ID, "runtime", resource, strings.Repeat("d", 64)); err == nil {
		t.Fatal("foreign runtime identity accepted for a start effect")
	}
	if err := verifier.VerifyEffect(ctx, intent.ID, "runtime", "start:"+strings.Repeat("e", 64), cid); err == nil {
		t.Fatal("unbound runtime observation accepted")
	}
	for _, bad := range []string{"", strings.Repeat("d", 63), strings.Repeat("z", 64)} {
		if err := verifier.VerifyEffect(ctx, intent.ID, "runtime", resource, bad); err == nil {
			t.Fatalf("malformed runtime identity accepted: %q", bad)
		}
	}
}
