package runtimeauthority

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

type acceptJournalVerifier struct{}

func (acceptJournalVerifier) VerifyEffect(_ context.Context, _, _, _, identity string) error {
	if identity == "" {
		return ErrUnauthorized
	}
	return nil
}

func (acceptJournalVerifier) VerifySettlement(_ context.Context, _, _, evidence string) error {
	if evidence == "" {
		return ErrSettlement
	}
	return nil
}

func enforcementFixture(t *testing.T) (*Store, CreateRequest, Record, string, storage.ExecutionIntent, *StorageJournal, string) {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()
	journalPath := filepath.Join(dir, "state.db")
	db, err := storage.Open(journalPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run-1", "created", "source-hash", "prd.md"); err != nil {
		t.Fatal(err)
	}
	domain := filepath.Join(dir, "domain")
	if err := os.Mkdir(domain, 0o700); err != nil {
		t.Fatal(err)
	}
	intent, err := db.PrepareExecutionIntent(ctx, "intent-1", "run-1", domain)
	if err != nil {
		t.Fatal(err)
	}
	intent, err = db.RecordIntentCheckpoint(ctx, intent.ID, intent.Revision, "refs/vibe/checkpoints/run-1/intent-1", strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	continuity := filepath.Join(dir, "continuity.json")
	if err := os.WriteFile(continuity, []byte(`{"version":1,"domains":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	store := NewStore(filepath.Join(dir, "authority.json"))
	store.ContinuityPath = continuity
	req := CreateRequest{DomainRoot: domain, Journal: journalPath, VMName: "vm-1", MachineID: "machine-1", InstanceID: "instance-1"}
	record, token, err := store.Create(req)
	if err != nil {
		t.Fatal(err)
	}
	journal, err := NewStorageJournalWithVerifier(db, journalPath, acceptJournalVerifier{})
	if err != nil {
		t.Fatal(err)
	}
	return store, req, record, token, intent, journal, dir
}

func startEnforcementDispatcher(t *testing.T, store *Store, journal EffectJournal) *authorityHarness {
	t.Helper()
	client, server := net.Pipe()
	h := &authorityHarness{conn: client, done: make(chan error, 1)}
	go func() { h.done <- ServeHostAuthorityWithJournal(context.Background(), server, store, journal) }()
	t.Cleanup(func() {
		_ = client.Close()
		_ = h.wait(t, time.Second)
	})
	return h
}

func TestStorageJournalRejectsReplacedJournalAfterOpen(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.db")
	db, err := storage.Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := NewStorageJournalWithVerifier(db, path, acceptJournalVerifier{}); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(dir, "old.db")
	if err := os.Rename(path, old); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("replacement"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewStorageJournalWithVerifier(db, path, acceptJournalVerifier{}); err == nil {
		t.Fatal("replaced journal accepted for an open handle")
	}
}

func TestAuthorityEnforcementLifecycle(t *testing.T) {
	ctx := context.Background()
	store, req, record, token, intent, journal, _ := enforcementFixture(t)
	h := startEnforcementDispatcher(t, store, journal)
	client, err := NewGuestClient(h.conn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close() }()
	guest := validGuest(req, record, token)

	admission, err := client.AuthorizeAdmission(ctx, guest, AdmissionRequest{IntentID: intent.ID, Revision: intent.Revision})
	if err != nil {
		t.Fatalf("admission: %v", err)
	}
	if admission.Revision != intent.Revision+1 {
		t.Fatalf("admission revision = %d, want %d", admission.Revision, intent.Revision+1)
	}
	if persisted, err := journal.db.GetExecutionIntent(ctx, intent.ID); err != nil || persisted.Phase != "authorized" {
		t.Fatalf("admission not durable: %+v %v", persisted, err)
	}

	effect := EffectRequest{IntentID: intent.ID, Kind: "runtime", Resource: "start:container-1", ExpectedIdentity: "image-digest"}
	grant, err := client.AuthorizeEffect(ctx, guest, effect)
	if err != nil {
		t.Fatalf("effect authorization: %v", err)
	}
	if grant.Revision < 1 {
		t.Fatalf("effect revision = %d", grant.Revision)
	}
	if _, err := client.AuthorizeEffect(ctx, guest, effect); err == nil {
		t.Fatal("duplicate effect authorization was accepted")
	}
	effects, err := journal.db.ListExecutionEffects(ctx, intent.ID)
	if err != nil || len(effects) != 1 || effects[0].State != "expected" {
		t.Fatalf("effect rows after duplicate: %+v %v", effects, err)
	}

	settlement := SettlementRequest{IntentID: intent.ID, Revision: admission.Revision, Outcome: "reconciled", Evidence: strings.Repeat("e", 64)}
	if _, err := client.Settle(ctx, guest, settlement); err == nil {
		t.Fatal("settlement accepted with an unobserved effect")
	}
	effects, err = journal.db.ListExecutionEffects(ctx, intent.ID)
	if err != nil || len(effects) != 1 || effects[0].State != "expected" {
		t.Fatalf("unobserved effect changed: %+v %v", effects, err)
	}

	observedRevision, err := client.ObserveEffect(ctx, guest, EffectObservation{IntentID: intent.ID, Kind: effect.Kind, Resource: effect.Resource, Revision: grant.Revision, Identity: "container-1-observed"})
	if err != nil {
		t.Fatalf("observe: %v", err)
	}
	if observedRevision != grant.Revision+1 {
		t.Fatalf("observed revision = %d, want %d", observedRevision, grant.Revision+1)
	}
	if _, err := client.Settle(ctx, guest, settlement); err != nil {
		t.Fatalf("settlement after observation: %v", err)
	}
	settled, err := journal.db.GetExecutionIntent(ctx, intent.ID)
	if err != nil || settled.Phase != "settled" || settled.Outcome != "reconciled" {
		t.Fatalf("settlement not durable: %+v %v", settled, err)
	}
}

func TestAuthorityEnforcementRejectsMismatchedIntentAndJournal(t *testing.T) {
	ctx := context.Background()
	for name, mutate := range map[string]func(*EffectRequest, *Guest){
		"intent":   func(r *EffectRequest, _ *Guest) { r.IntentID = "other-intent" },
		"journal":  func(_ *EffectRequest, g *Guest) { g.Journal = filepath.Join(t.TempDir(), "other.db") },
		"domain":   func(_ *EffectRequest, g *Guest) { g.DomainRoot = filepath.Join(t.TempDir(), "other-domain") },
		"token":    func(_ *EffectRequest, g *Guest) { g.Token = "wrong" },
		"instance": func(_ *EffectRequest, g *Guest) { g.InstanceID = "other-instance" },
	} {
		t.Run(name, func(t *testing.T) {
			store, req, record, token, intent, journal, _ := enforcementFixture(t)
			h := startEnforcementDispatcher(t, store, journal)
			client, err := NewGuestClient(h.conn)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = client.Close() }()
			guest := validGuest(req, record, token)
			admission, err := client.AuthorizeAdmission(ctx, guest, AdmissionRequest{IntentID: intent.ID, Revision: intent.Revision})
			if err != nil {
				t.Fatal(err)
			}
			request := EffectRequest{IntentID: intent.ID, Kind: "runtime", Resource: "start:container-1", ExpectedIdentity: "image-digest"}
			mutate(&request, &guest)
			if _, err := client.AuthorizeEffect(ctx, guest, request); err == nil {
				t.Fatal("mismatched authorization was accepted")
			}
			effects, err := journal.db.ListExecutionEffects(ctx, intent.ID)
			if err != nil || len(effects) != 0 {
				t.Fatalf("mismatch created an effect: %+v %v", effects, err)
			}
			_ = admission
		})
	}
}

type rejectJournalVerifier struct{ wantsIntent string }

func (v rejectJournalVerifier) VerifyEffect(context.Context, string, string, string, string) error {
	return ErrUnauthorized
}
func (v rejectJournalVerifier) VerifySettlement(_ context.Context, intentID, _, _ string) error {
	if v.wantsIntent != "" && intentID != v.wantsIntent {
		return ErrSettlement
	}
	return ErrSettlement
}

func TestAuthorityEnforcementRejectsUnverifiedEvidence(t *testing.T) {
	ctx := context.Background()
	store, req, record, token, intent, journal, _ := enforcementFixture(t)
	h := startEnforcementDispatcher(t, store, journal)
	client, err := NewGuestClient(h.conn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close() }()
	guest := validGuest(req, record, token)
	admission, err := client.AuthorizeAdmission(ctx, guest, AdmissionRequest{IntentID: intent.ID, Revision: intent.Revision})
	if err != nil {
		t.Fatal(err)
	}
	effect := EffectRequest{IntentID: intent.ID, Kind: "output", Resource: "/tmp/evidence", ExpectedIdentity: strings.Repeat("a", 64)}
	grant, err := client.AuthorizeEffect(ctx, guest, effect)
	if err != nil {
		t.Fatal(err)
	}
	journal.verifier = rejectJournalVerifier{wantsIntent: intent.ID}
	if _, err := client.ObserveEffect(ctx, guest, EffectObservation{IntentID: intent.ID, Kind: effect.Kind, Resource: effect.Resource, Revision: grant.Revision, Identity: strings.Repeat("e", 64)}); err == nil {
		t.Fatal("unverified effect identity was accepted")
	}
	if _, err := client.Settle(ctx, guest, SettlementRequest{IntentID: intent.ID, Revision: admission.Revision, Outcome: "aborted", Evidence: strings.Repeat("e", 64)}); err == nil {
		t.Fatal("abort without preservation proof was accepted")
	}
	effects, err := journal.db.ListExecutionEffects(ctx, intent.ID)
	if err != nil || len(effects) != 1 || effects[0].State != "expected" {
		t.Fatalf("unverified evidence changed the effect: %+v %v", effects, err)
	}
}

func TestAuthorityEnforcementRevokedSessionCannotAuthorize(t *testing.T) {
	ctx := context.Background()
	store, req, record, token, intent, journal, _ := enforcementFixture(t)
	h := startEnforcementDispatcher(t, store, journal)
	client, err := NewGuestClient(h.conn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close() }()
	guest := validGuest(req, record, token)
	if _, err := store.RequestFence(record.Epoch, "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := client.AuthorizeAdmission(ctx, guest, AdmissionRequest{IntentID: intent.ID, Revision: intent.Revision}); err == nil {
		t.Fatal("retired session authorized admission")
	}
	if effects, err := journal.db.ListExecutionEffects(ctx, intent.ID); err != nil || len(effects) != 0 {
		t.Fatalf("retired session created effects: %+v %v", effects, err)
	}
}

func TestAuthorityEnforcementLostChannelBeforeAuthorizationFailsClosed(t *testing.T) {
	store, req, record, token, intent, journal, _ := enforcementFixture(t)
	_ = journal
	clientConn, serverConn := net.Pipe()
	_ = serverConn.Close()
	client, err := NewGuestClient(clientConn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close() }()
	if _, err := client.AuthorizeAdmission(context.Background(), validGuest(req, record, token), AdmissionRequest{IntentID: intent.ID, Revision: intent.Revision}); err == nil {
		t.Fatal("lost channel authorized admission")
	}
	if persisted, err := store.Load(); err != nil || persisted.State != StateActive {
		t.Fatalf("lost channel changed authority: %+v %v", persisted, err)
	}
}

func TestAuthorityEnforcementLostChannelDoesNotReplay(t *testing.T) {
	ctx := context.Background()
	store, req, record, token, intent, journal, _ := enforcementFixture(t)
	h := startEnforcementDispatcher(t, store, journal)
	client, err := NewGuestClient(h.conn)
	if err != nil {
		t.Fatal(err)
	}
	guest := validGuest(req, record, token)
	if _, err := client.AuthorizeAdmission(ctx, guest, AdmissionRequest{IntentID: intent.ID, Revision: intent.Revision}); err != nil {
		t.Fatal(err)
	}
	effect := EffectRequest{IntentID: intent.ID, Kind: "runtime", Resource: "start:container-1", ExpectedIdentity: "image-digest"}
	if _, err := client.AuthorizeEffect(ctx, guest, effect); err != nil {
		t.Fatal(err)
	}
	_ = client.Close()
	if err := h.wait(t, 2*time.Second); err != nil {
		t.Fatal(err)
	}

	recovery := startEnforcementDispatcher(t, store, journal)
	recoveryClient, err := NewGuestClient(recovery.conn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = recoveryClient.Close() }()
	if _, err := recoveryClient.AuthorizeEffect(ctx, guest, effect); err == nil {
		t.Fatal("lost authorization was replayed")
	}
	effects, err := journal.db.ListExecutionEffects(ctx, intent.ID)
	if err != nil || len(effects) != 1 || effects[0].State != "expected" {
		t.Fatalf("replay changed expected effect: %+v %v", effects, err)
	}
}

func TestFenceWithRevocationIsMandatoryAndJournalBound(t *testing.T) {
	ctx := context.Background()
	store, req, record, token, intent, journal, dir := enforcementFixture(t)
	guest := validGuest(req, record, token)
	if _, err := NewStorageJournalWithVerifier(journal.db, filepath.Join(dir, "other.db"), acceptJournalVerifier{}); err == nil {
		t.Fatal("journal handle was accepted for a different path")
	}
	if _, err := FenceWithRevocation(ctx, store, journal, record.Epoch, "test", nil); err == nil {
		t.Fatal("fence accepted a missing revocation")
	}
	var revoked atomic.Int32
	fenced, err := FenceWithRevocation(ctx, store, journal, record.Epoch, "test", func(context.Context) error {
		revoked.Add(1)
		return nil
	})
	if err != nil || fenced.State != StateFenceRequested || revoked.Load() != 1 {
		t.Fatalf("fence: %+v revoked=%d err=%v", fenced, revoked.Load(), err)
	}
	if err := store.AuthorizeGuest(guest, func() error { return nil }); err == nil {
		t.Fatal("authorization succeeded after fencing")
	}
	_ = intent
}

type unverifiableRevocationJournal struct {
	EffectJournal
}

func (unverifiableRevocationJournal) VerifyNoActiveGrants(context.Context) error {
	return errors.New("grants remain active")
}

func TestFenceRejectsUnverifiedRevocation(t *testing.T) {
	ctx := context.Background()
	store, _, record, _, _, journal, _ := enforcementFixture(t)
	wrapped := unverifiableRevocationJournal{EffectJournal: journal}
	if _, err := FenceWithRevocation(ctx, store, wrapped, record.Epoch, "test", func(context.Context) error { return nil }); err == nil {
		t.Fatal("ineffective revocation callback was accepted as proof")
	}
}

func TestPreviouslyIssuedEffectSurvivesFencingUnobserved(t *testing.T) {
	ctx := context.Background()
	store, req, record, token, intent, journal, _ := enforcementFixture(t)
	h := startEnforcementDispatcher(t, store, journal)
	client, err := NewGuestClient(h.conn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close() }()
	guest := validGuest(req, record, token)
	if _, err := client.AuthorizeAdmission(ctx, guest, AdmissionRequest{IntentID: intent.ID, Revision: intent.Revision}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.AuthorizeEffect(ctx, guest, EffectRequest{IntentID: intent.ID, Kind: "runtime", Resource: "start:container-1", ExpectedIdentity: "image"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.RequestFence(record.Epoch, "test"); err != nil {
		t.Fatal(err)
	}
	effects, err := journal.db.ListExecutionEffects(ctx, intent.ID)
	if err != nil || len(effects) != 1 || effects[0].State != "expected" {
		t.Fatalf("previously issued effect was lost at fencing: %+v %v", effects, err)
	}
	if _, err := client.Settle(ctx, guest, SettlementRequest{IntentID: intent.ID, Revision: intent.Revision + 1, Outcome: "reconciled", Evidence: strings.Repeat("e", 64)}); err == nil {
		t.Fatal("settlement accepted with a previously issued unobserved effect")
	}
}

func TestConcurrentFenceCannotInterleaveNewAuthorization(t *testing.T) {
	store, req, record, token, _, _, _ := enforcementFixture(t)
	guest := validGuest(req, record, token)
	entered := make(chan struct{})
	release := make(chan struct{})
	authDone := make(chan error, 1)
	go func() {
		authDone <- store.AuthorizeGuest(guest, func() error {
			close(entered)
			<-release
			return nil
		})
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("authorization did not start")
	}
	fenceDone := make(chan error, 1)
	go func() {
		_, err := store.RequestFence(record.Epoch, "concurrent")
		fenceDone <- err
	}()
	select {
	case err := <-fenceDone:
		t.Fatalf("fence completed while authorization held the authority lock: %v", err)
	case <-time.After(25 * time.Millisecond):
	}
	close(release)
	if err := <-authDone; err != nil {
		t.Fatalf("pre-fence authorization: %v", err)
	}
	if err := <-fenceDone; err != nil {
		t.Fatalf("fence after authorization: %v", err)
	}
	if err := store.AuthorizeGuest(guest, func() error { return nil }); err == nil {
		t.Fatal("new authorization succeeded after concurrent fencing")
	}
}

// The guest protocol carries the opaque journal reference, not the host path:
// a guest that does not echo the journal path must still be authorized when
// the record identity matches, otherwise the second intent of a run is denied.
func TestAuthorityEnforcementAcceptsGuestWithoutEchoedJournal(t *testing.T) {
	ctx := context.Background()
	store, req, record, token, intent, journal, _ := enforcementFixture(t)
	h := startEnforcementDispatcher(t, store, journal)
	client, err := NewGuestClient(h.conn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close() }()
	guest := validGuest(req, record, token)
	guest.Journal = ""
	guest.DomainRef = record.DomainRef
	guest.JournalRef = record.JournalRef
	if _, err := client.AuthorizeAdmission(ctx, guest, AdmissionRequest{IntentID: intent.ID, Revision: intent.Revision}); err != nil {
		t.Fatalf("admission without echoed journal: %v", err)
	}
	wrong := validGuest(req, record, token)
	wrong.DomainRef = record.DomainRef
	wrong.JournalRef = record.JournalRef
	wrong.Journal = filepath.Join(t.TempDir(), "other.db")
	if _, err := client.AuthorizeAdmission(ctx, wrong, AdmissionRequest{IntentID: intent.ID, Revision: intent.Revision + 1}); err == nil {
		t.Fatal("explicit wrong journal path was accepted")
	}
}
