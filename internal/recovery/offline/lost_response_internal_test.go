package offline

import (
	"context"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

type dropFirstResponse struct {
	net.Conn
	mu      sync.Mutex
	dropped bool
}

func (c *dropFirstResponse) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.dropped {
		c.dropped = true
		return 0, io.ErrClosedPipe
	}
	return c.Conn.Write(p)
}

func lostResponseFixture(t *testing.T) (*storage.DB, *runtimeauthority.Store, runtimeauthority.Guest, *runtimeauthority.StorageJournal, string) {
	t.Helper()
	ctx := context.Background()
	root := t.TempDir()
	workspace := filepath.Join(root, "workspace")
	domain := filepath.Join(root, "domain")
	if err := os.Mkdir(workspace, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(domain, 0o700); err != nil {
		t.Fatal(err)
	}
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
	intent, err := db.PrepareExecutionIntent(ctx, "intent", "run", workspace)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.RecordIntentCheckpoint(ctx, intent.ID, intent.Revision, "refs/vibe/checkpoints/run/intent", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"); err != nil {
		t.Fatal(err)
	}
	cont := filepath.Join(root, "continuity.json")
	if err := os.WriteFile(cont, []byte(`{"version":1,"domains":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	store := runtimeauthority.NewStore(filepath.Join(root, "authority.json"))
	store.ContinuityPath = cont
	record, token, err := store.Create(runtimeauthority.CreateRequest{DomainRoot: domain, Journal: dbPath, VMName: "vm", MachineID: "m", InstanceID: "i"})
	if err != nil {
		t.Fatal(err)
	}
	guest := runtimeauthority.Guest{DomainRoot: domain, JournalRef: record.JournalRef, VMName: "vm", MachineID: "m", InstanceID: "i", Epoch: record.Epoch, Token: token}
	journal, err := runtimeauthority.NewStorageJournal(db, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	return db, store, guest, journal, workspace
}

func startLossyRemote(t *testing.T, store *runtimeauthority.Store, journal *runtimeauthority.StorageJournal, guest runtimeauthority.Guest) *RemoteJournal {
	t.Helper()
	clientConn, serverConn := net.Pipe()
	lossy := &dropFirstResponse{Conn: serverConn}
	go func() {
		_ = runtimeauthority.ServeHostAuthorityWithJournal(context.Background(), lossy, store, journal)
	}()
	client, err := runtimeauthority.NewGuestClient(clientConn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	remote, err := NewRemoteJournal(client, guest)
	if err != nil {
		t.Fatal(err)
	}
	return remote
}

func startNormalRemote(t *testing.T, store *runtimeauthority.Store, journal *runtimeauthority.StorageJournal, guest runtimeauthority.Guest) *RemoteJournal {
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
	remote, err := NewRemoteJournal(client, guest)
	if err != nil {
		t.Fatal(err)
	}
	return remote
}

func TestRemoteJournalLostPrepareResponseDoesNotReplay(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, store, guest, journal, workspace := lostResponseFixture(t)
	existing, err := db.GetExecutionIntent(ctx, "intent")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.SettleExecutionIntent(ctx, existing.ID, existing.Revision, existing.Phase, "aborted", "fixture-preserved"); err != nil {
		t.Fatal(err)
	}
	remote := startLossyRemote(t, store, journal, guest)
	if _, err := remote.Prepare(ctx, "lost-prepare", "run", workspace); err == nil {
		t.Fatal("lost prepare response was reported as success")
	}
	if _, err := db.GetExecutionIntent(ctx, "lost-prepare"); err != nil {
		t.Fatalf("host mutation was not durable after lost response: %v", err)
	}
	normal := startNormalRemote(t, store, journal, guest)
	again, err := normal.Prepare(ctx, "lost-prepare", "run", workspace)
	if err != nil {
		t.Fatalf("idempotent read after lost response failed: %v", err)
	}
	if again.ID != "lost-prepare" {
		t.Fatalf("unexpected intent: %+v", again)
	}
	var count int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM execution_intents WHERE id='lost-prepare'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("lost response duplicated intent: count=%d err=%v", count, err)
	}
}

func TestRemoteJournalObserveRecoversRevisionAfterLostExpect(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, store, guest, journal, _ := lostResponseFixture(t)
	const (
		intentID = "intent"
		kind     = "checkpoint"
		resource = "refs/vibe/checkpoints/run/recovered"
		identity = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	)
	lossy := startLossyRemote(t, store, journal, guest)
	if err := lossy.ExpectEffect(ctx, intentID, kind, resource, identity); err == nil {
		t.Fatal("lost expect response was reported as success")
	}
	var state string
	var revision int64
	if err := db.QueryRowContext(ctx, `SELECT state,revision FROM execution_effects WHERE intent_id=? AND kind=? AND resource=?`, intentID, kind, resource).Scan(&state, &revision); err != nil {
		t.Fatalf("host expectation was not durable: %v", err)
	}
	if state != "expected" || revision != 1 {
		t.Fatalf("unexpected durable expectation: %s rev=%d", state, revision)
	}

	// The fresh guest has no in-memory revision. ObserveEffect must recover it
	// from the durable ledger rather than fail the effect forever.
	normal := startNormalRemote(t, store, journal, guest)
	if err := normal.ObserveEffect(ctx, intentID, kind, resource, identity); err != nil {
		t.Fatalf("observe after lost expect: %v", err)
	}
	if err := db.QueryRowContext(ctx, `SELECT state,revision FROM execution_effects WHERE intent_id=? AND kind=? AND resource=?`, intentID, kind, resource).Scan(&state, &revision); err != nil {
		t.Fatal(err)
	}
	if state != "observed" || revision != 2 {
		t.Fatalf("effect not observed exactly once: %s rev=%d", state, revision)
	}
	// A second observation with the same identity is idempotent, not a replay.
	if err := normal.ObserveEffect(ctx, intentID, kind, resource, identity); err != nil {
		t.Fatalf("idempotent observe: %v", err)
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM execution_effects WHERE intent_id=? AND kind=? AND resource=?`, intentID, kind, resource).Scan(&revision); err != nil {
		t.Fatal(err)
	}
	if revision != 1 {
		t.Fatalf("observe duplicated the effect row: %d", revision)
	}
}

func TestRemoteJournalLostEffectResponseRemainsExpected(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, store, guest, journal, _ := lostResponseFixture(t)
	intent, err := db.GetExecutionIntent(ctx, "intent")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, intent.ID, intent.Revision); err != nil {
		t.Fatal(err)
	}
	remote := startLossyRemote(t, store, journal, guest)
	if err := remote.ExpectEffect(ctx, intent.ID, "runtime", "start:test", "image"); err == nil {
		t.Fatal("lost effect authorization response was reported as success")
	}
	var count, expected int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*),COALESCE(SUM(CASE WHEN state='expected' THEN 1 ELSE 0 END),0) FROM execution_effects WHERE intent_id=?`, intent.ID).Scan(&count, &expected); err != nil {
		t.Fatal(err)
	}
	if count != 1 || expected != 1 {
		t.Fatalf("lost effect response left %d rows (%d expected)", count, expected)
	}
	normal := startNormalRemote(t, store, journal, guest)
	if err := normal.ExpectEffect(ctx, intent.ID, "runtime", "start:test", "image"); err == nil {
		t.Fatal("lost effect authorization was replayed")
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM execution_effects WHERE intent_id=?`, intent.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("replay created another effect: count=%d err=%v", count, err)
	}
}
