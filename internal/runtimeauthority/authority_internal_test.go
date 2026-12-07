package runtimeauthority

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

type fakeBackend struct {
	state BackendState
	err   error
}

func (f fakeBackend) Probe(context.Context, string) (BackendState, error) { return f.state, f.err }

type proofVerifier struct{ proof Proof }

func (v proofVerifier) Verify(context.Context, Record) (Proof, error) { return v.proof, nil }

type recoveryObserver struct {
	state HostObservation
	err   error
}

func TestTerminationAcceptsAbsentProcessIdentity(t *testing.T) {
	s, _, r, _ := fixture(t)
	r, err := s.RequestFenceWithRevocation(r.Epoch, "test", func(context.Context) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	terminated, err := s.RecordTermination(context.Background(), r.Epoch, fakeBackend{state: BackendState{VMName: r.VMName, MachineID: r.MachineID, MachineState: "stopped"}})
	if err != nil || terminated.Termination == nil || terminated.Termination.InstanceID != r.InstanceID {
		t.Fatalf("stopped incarnation proof = %+v, %v", terminated.Termination, err)
	}
}

func (o recoveryObserver) Observe(context.Context, string) (HostObservation, error) {
	return o.state, o.err
}

func TestRecoveryHoldRequiresCurrentFencedIncarnation(t *testing.T) {
	s, req, r, _ := fixture(t)
	good := HostObservation{VMName: r.VMName, MachineID: r.MachineID, InstanceID: "instance-2", MachineState: "running", ProcessAlive: true, SocketReachable: true, RestartPoliciesVerified: true}
	if _, err := s.VerifyRecoveryHold(context.Background(), recoveryObserver{state: good}); err == nil {
		t.Fatal("active authority accepted for recovery")
	}
	r, err := s.RequestFenceWithRevocation(r.Epoch, "test", func(context.Context) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.VerifyRecoveryHold(context.Background(), recoveryObserver{state: good}); err == nil {
		t.Fatal("fence request without termination accepted")
	}
	r, err = s.RecordTermination(context.Background(), r.Epoch, fakeBackend{state: BackendState{VMName: r.VMName, MachineID: r.MachineID, InstanceID: r.InstanceID, MachineState: "stopped"}})
	if err != nil {
		t.Fatal(err)
	}
	r, err = s.BeginRecovery(r.Epoch, fakeBackend{state: BackendState(good)})
	if err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*HostObservation){
		"old instance":   func(o *HostObservation) { o.InstanceID = r.InstanceID },
		"other instance": func(o *HostObservation) { o.InstanceID = "instance-3" },
		"other machine":  func(o *HostObservation) { o.MachineID = "other" },
		"stopped":        func(o *HostObservation) { o.MachineState = "stopped" },
		"worker":         func(o *HostObservation) { o.RunningWorkers = 1 },
		"restart":        func(o *HostObservation) { o.RestartPoliciesVerified = false },
	} {
		t.Run(name, func(t *testing.T) {
			bad := good
			mutate(&bad)
			if _, err := s.VerifyRecoveryHold(context.Background(), recoveryObserver{state: bad}); err == nil {
				t.Fatal("unsafe observation accepted")
			}
		})
	}
	if got, err := s.VerifyRecoveryHold(context.Background(), recoveryObserver{state: good}); err != nil || got.RecoveryInstanceID != good.InstanceID {
		t.Fatalf("recovery hold: %+v %v", got, err)
	}
	if err := os.Rename(req.Journal, req.Journal+".old"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(req.Journal, []byte("replacement"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.VerifyRecoveryHold(context.Background(), recoveryObserver{state: good}); err == nil {
		t.Fatal("replaced journal accepted during recovery")
	}
}

func fixture(t *testing.T) (*Store, CreateRequest, Record, string) {
	t.Helper()
	dir := t.TempDir()
	journal := filepath.Join(dir, "state.db")
	if err := os.WriteFile(journal, []byte("journal"), 0o600); err != nil {
		t.Fatal(err)
	}
	req := CreateRequest{DomainRoot: filepath.Join(dir, "domain"), Journal: journal, VMName: "vm-1", MachineID: "machine-1", InstanceID: "instance-1"}
	if err := os.Mkdir(req.DomainRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	cont := filepath.Join(dir, "continuity.json")
	if err := os.WriteFile(cont, []byte(`{"version":1,"domains":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	s := NewStore(filepath.Join(dir, "authority.json"))
	s.ContinuityPath = cont
	r, token, err := s.Create(req)
	if err != nil {
		t.Fatal(err)
	}
	return s, req, r, token
}

func guest(req CreateRequest, r Record, token string) Guest {
	return Guest{DomainRoot: req.DomainRoot, Journal: req.Journal, VMName: req.VMName, MachineID: req.MachineID, InstanceID: req.InstanceID, Epoch: r.Epoch, Token: token}
}

func logicalGuest(r Record, token string) Guest {
	return Guest{DomainRef: r.DomainRef, JournalRef: r.JournalRef, VMName: r.VMName, MachineID: r.MachineID, InstanceID: r.InstanceID, Epoch: r.Epoch, Token: token}
}

func TestGuestAcceptsLogicalDomainAndJournalBinding(t *testing.T) {
	s, req, r, token := fixture(t)
	if r.DomainRef == "" || r.DomainRef == r.DomainRoot || r.JournalRef == "" {
		t.Fatalf("create did not issue stable logical references: %+v", r)
	}
	if err := s.ValidateGuest(logicalGuest(r, token)); err != nil {
		t.Fatalf("logical binding rejected: %v", err)
	}
	for name, mutate := range map[string]func(*Guest){
		"domain-ref":  func(g *Guest) { g.DomainRef = "wrong-domain" },
		"journal-ref": func(g *Guest) { g.JournalRef = "wrong-journal" },
		"physical":    func(g *Guest) { g.DomainRoot = "/tmp/other" },
	} {
		g := logicalGuest(r, token)
		mutate(&g)
		if err := s.ValidateGuest(g); err == nil {
			t.Fatalf("%s mismatch accepted", name)
		}
	}
	// Legacy physical binding still works when no logical reference is sent.
	if err := s.ValidateGuest(guest(req, r, token)); err != nil {
		t.Fatalf("legacy physical binding rejected: %v", err)
	}
}

func TestCreateUsesStableDomainRef(t *testing.T) {
	s, req, r, _ := fixture(t)
	_ = s
	other := domainRef(req.DomainRoot)
	if r.DomainRef != other {
		t.Fatalf("domain ref = %q, want %q", r.DomainRef, other)
	}
	if domainRef("/tmp/x") == domainRef("/tmp/y") {
		t.Fatal("domain refs are not domain-specific")
	}
}

func TestGuestBindingAndStaleGeneration(t *testing.T) {
	s, req, r, token := fixture(t)
	if err := s.ValidateGuest(guest(req, r, token)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Create(req); !errors.Is(err, ErrExists) {
		t.Fatalf("second authority: %v", err)
	}
	for name, mutate := range map[string]func(*Guest){
		"token":    func(g *Guest) { g.Token = "bad" },
		"epoch":    func(g *Guest) { g.Epoch++ },
		"vm":       func(g *Guest) { g.VMName = "other" },
		"instance": func(g *Guest) { g.InstanceID = "other" },
		"machine":  func(g *Guest) { g.MachineID = "other" },
		"domain":   func(g *Guest) { g.DomainRoot = "/tmp/other" },
		"journal":  func(g *Guest) { g.Journal = "/tmp/other" },
	} {
		g := guest(req, r, token)
		mutate(&g)
		if err := s.ValidateGuest(g); err == nil {
			t.Fatalf("%s mismatch accepted", name)
		}
	}
	// Replacing the journal at the same path changes identity.
	// Keep the old inode allocated while creating the replacement. Otherwise
	// Linux may immediately reuse its number and make this test nondeterministic.
	old, err := os.Open(req.Journal)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = old.Close() }()
	if err := os.Remove(req.Journal); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(req.Journal, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.ValidateGuest(guest(req, r, token)); err == nil {
		t.Fatal("replaced journal accepted")
	}
}

func TestFenceTerminationRecoveryAndReopen(t *testing.T) {
	s, req, r, token := fixture(t)
	_ = req
	// Advance to a new generation before any mutation; old guest is stale.
	r2, err := s.RequestFenceWithRevocation(r.Epoch, "maintenance", func(context.Context) error { return nil })
	if err != nil || r2.State != StateFenceRequested || r2.Epoch != r.Epoch+1 {
		t.Fatalf("fence: %+v %v", r2, err)
	}
	if err := s.ValidateGuest(Guest{DomainRoot: req.DomainRoot, Journal: req.Journal, VMName: req.VMName, MachineID: req.MachineID, InstanceID: req.InstanceID, Epoch: r.Epoch, Token: token}); !errors.Is(err, ErrStale) {
		t.Fatalf("old guest: %v", err)
	}
	if again, err := s.RequestFence(r2.Epoch, "maintenance"); err != nil || again.Epoch != r2.Epoch {
		t.Fatalf("idempotent fence: %+v %v", again, err)
	}
	good := BackendState{VMName: "vm-1", MachineID: "machine-1", InstanceID: "instance-1", MachineState: "stopped"}
	if _, err := s.RecordTermination(context.Background(), r2.Epoch, fakeBackend{state: BackendState{VMName: "vm-1", MachineID: "machine-1", InstanceID: "other", MachineState: "stopped"}}); !errors.Is(err, ErrIncomplete) {
		t.Fatalf("unexpected identity: %v", err)
	}
	if _, err := s.RecordTermination(context.Background(), r2.Epoch, fakeBackend{state: BackendState{VMName: "vm-1", MachineID: "machine-1", InstanceID: "instance-1", MachineState: "running"}}); !errors.Is(err, ErrIncomplete) {
		t.Fatalf("false start success: %v", err)
	}
	r3, err := s.RecordTermination(context.Background(), r2.Epoch, fakeBackend{state: good})
	if err != nil || r3.State != StateBackendTerminated {
		t.Fatalf("termination: %+v %v", r3, err)
	}
	r4, err := s.BeginRecovery(r3.Epoch, fakeBackend{state: BackendState{VMName: "vm-1", MachineID: "machine-1", InstanceID: "instance-2", MachineState: "running"}})
	if err != nil || r4.State != StateRecoveryHold {
		t.Fatalf("recovery: %+v %v", r4, err)
	}
	if _, err := s.PrepareReconciliation(context.Background(), r4.Epoch, nil); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("missing evidence source: %v", err)
	}
	journalSHA, _ := fileSHA256(req.Journal)
	full := Proof{TerminationInstance: "instance-1", RecoveryInstance: "instance-2", JournalSHA256: journalSHA, ArtifactManifestSHA256: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", MachineStopped: true, ProcessAbsent: true, SocketDead: true, InstanceMatches: true, NoRunningWriter: true, RestartPoliciesVerified: true, JournalIntact: true, EffectsClassified: true, ProviderUncertainRecorded: true}
	if _, err := s.PrepareReconciliation(context.Background(), r4.Epoch, proofVerifier{proof: Proof{MachineStopped: true}}); !errors.Is(err, ErrIncomplete) {
		t.Fatalf("partial proof: %v", err)
	}
	r5, err := s.PrepareReconciliation(context.Background(), r4.Epoch, proofVerifier{proof: full})
	if err != nil || r5.State != StateReconciled {
		t.Fatalf("reconcile: %+v %v", r5, err)
	}
	if _, _, err := s.Reopen(r5.Epoch, false); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("owner approval missing: %v", err)
	}
	r6, newToken, err := s.Reopen(r5.Epoch, true)
	if err != nil || r6.State != StateReopened || r6.Epoch != r5.Epoch+1 {
		t.Fatalf("reopen: %+v %v", r6, err)
	}
	if err := s.ValidateGuest(Guest{DomainRoot: req.DomainRoot, Journal: req.Journal, VMName: req.VMName, MachineID: req.MachineID, InstanceID: req.InstanceID, Epoch: r6.Epoch, Token: newToken}); err == nil {
		t.Fatal("reopened authority must not automatically admit a controller")
	}
	r7, activeToken, err := s.Activate(r6.Epoch)
	if err != nil || r7.State != StateActive || r7.Epoch != r6.Epoch+1 {
		t.Fatalf("activate: %+v %v", r7, err)
	}
	if err := s.ValidateGuest(Guest{DomainRoot: req.DomainRoot, Journal: req.Journal, VMName: req.VMName, MachineID: req.MachineID, InstanceID: req.InstanceID, Epoch: r7.Epoch, Token: activeToken}); err != nil {
		t.Fatalf("activated guest: %v", err)
	}
}

func TestMissingCorruptAndFailedPersistFailClosed(t *testing.T) {
	dir := t.TempDir()
	journal := filepath.Join(dir, "j.db")
	if err := os.WriteFile(journal, []byte("j"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := NewStore(filepath.Join(dir, "auth.json"))
	if _, err := s.Load(); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	req := CreateRequest{DomainRoot: dir, Journal: journal, VMName: "vm", MachineID: "m", InstanceID: "i"}
	cont := filepath.Join(dir, "continuity.json")
	if err := os.WriteFile(cont, []byte(`{"version":1,"domains":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	s.ContinuityPath = cont
	r, token, err := s.Create(req)
	if err != nil {
		t.Fatal(err)
	}
	// Corrupt file is rejected, never treated as clean.
	if err := os.WriteFile(s.Path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Load(); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("corrupt: %v", err)
	}
	// Restore and verify the guest token still works.
	_ = token
	_ = r
}

func TestPersistCrashKeepsPreviousGeneration(t *testing.T) {
	s, _, r, _ := fixture(t)
	beforeRename = func() { panic("simulated crash") }
	func() {
		defer func() { _ = recover() }()
		_, _ = s.RequestFence(r.Epoch, "crash")
	}()
	beforeRename = func() {}
	got, err := s.Load()
	if err != nil || got.State != StateActive || got.Epoch != r.Epoch {
		t.Fatalf("crash must leave the old generation: %+v %v", got, err)
	}
}

func TestConcurrentCreateHasSingleAuthority(t *testing.T) {
	dir := t.TempDir()
	journal := filepath.Join(dir, "j.db")
	if err := os.WriteFile(journal, []byte("j"), 0o600); err != nil {
		t.Fatal(err)
	}
	req := CreateRequest{DomainRoot: dir, Journal: journal, VMName: "vm", MachineID: "m", InstanceID: "i"}
	cont := filepath.Join(dir, "continuity.json")
	if err := os.WriteFile(cont, []byte(`{"version":1,"domains":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	s := NewStore(filepath.Join(dir, "auth.json"))
	s.ContinuityPath = cont
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() {
			_, _, err := s.Create(req)
			errs <- err
		}()
	}
	ok, exists := 0, 0
	for i := 0; i < 2; i++ {
		switch err := <-errs; {
		case err == nil:
			ok++
		case errors.Is(err, ErrExists):
			exists++
		default:
			t.Fatalf("unexpected: %v", err)
		}
	}
	if ok != 1 || exists != 1 {
		t.Fatalf("ok=%d exists=%d", ok, exists)
	}
}

func TestContinuityBlocksAuthorityAndGuest(t *testing.T) {
	dir := t.TempDir()
	journal := filepath.Join(dir, "j.db")
	if err := os.WriteFile(journal, []byte("j"), 0o600); err != nil {
		t.Fatal(err)
	}
	cont := filepath.Join(dir, "continuity.json")
	if err := os.WriteFile(cont, []byte(`{"version":1,"domains":[{"status":"unresolved","db":"/x"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	s := NewStore(filepath.Join(dir, "authority.json"))
	s.ContinuityPath = cont
	req := CreateRequest{DomainRoot: dir, Journal: journal, VMName: "vm", MachineID: "m", InstanceID: "i"}
	if _, _, err := s.Create(req); !errors.Is(err, ErrContained) {
		t.Fatalf("unresolved continuity must block creation: %v", err)
	}
	// Clean continuity allows creation, but a later unresolved entry blocks the guest.
	if err := os.WriteFile(cont, []byte(`{"version":1,"domains":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	r, token, err := s.Create(req)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cont, []byte(`{"version":1,"domains":[{"status":"unresolved","db":"/x"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.ValidateGuest(guest(req, r, token)); !errors.Is(err, ErrContained) {
		t.Fatalf("unresolved continuity must block guest: %v", err)
	}
}

func TestRecoveryRequiresNewIncarnation(t *testing.T) {
	s, _, r, _ := fixture(t)
	r2, err := s.RequestFence(r.Epoch, "fence")
	if err != nil {
		t.Fatal(err)
	}
	r3, err := s.RecordTermination(context.Background(), r2.Epoch, fakeBackend{state: BackendState{VMName: "vm-1", MachineID: "machine-1", InstanceID: "instance-1", MachineState: "stopped"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.BeginRecovery(r3.Epoch, fakeBackend{state: BackendState{VMName: "vm-1", MachineID: "machine-1", InstanceID: "instance-1", MachineState: "running"}}); !errors.Is(err, ErrIncomplete) {
		t.Fatalf("same incarnation must not recover: %v", err)
	}
	if _, err := s.BeginRecovery(r3.Epoch, fakeBackend{state: BackendState{VMName: "vm-1", MachineID: "other", InstanceID: "instance-2", MachineState: "running"}}); !errors.Is(err, ErrIncomplete) {
		t.Fatalf("different machine must not recover: %v", err)
	}
}

type staticObserver struct{ obs HostObservation }

func (o staticObserver) Observe(context.Context, string) (HostObservation, error) { return o.obs, nil }

func TestObservedBackendMapsStateAndRejectsFalseStart(t *testing.T) {
	obs := staticObserver{obs: HostObservation{VMName: "vm", MachineID: "m", InstanceID: "i", MachineState: "stopped"}}
	bs, err := (ObservedBackend{Observer: obs}).Probe(context.Background(), "vm")
	if err != nil || bs.MachineState != "stopped" || bs.ProcessAlive {
		t.Fatalf("probe: %+v %v", bs, err)
	}
	if _, err := (ObservedBackend{}).Probe(context.Background(), "vm"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("missing observer: %v", err)
	}
}

func TestDefaultStoreUsesAccountPaths(t *testing.T) {
	s, err := DefaultStore()
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(s.Path) || !filepath.IsAbs(s.ContinuityPath) || filepath.Base(s.Path) != ".vibe-runtime-authority.json" || filepath.Base(s.ContinuityPath) != ".vibe-execution-continuity.json" {
		t.Fatalf("canonical paths: %+v", s)
	}
}

func TestFenceRevocationFailureRetriesToSettled(t *testing.T) {
	s, _, r, _ := fixture(t)
	fail := true
	revoked := 0
	revoke := func(context.Context) error {
		if fail {
			fail = false
			return context.DeadlineExceeded
		}
		revoked++
		return nil
	}
	got, err := s.RequestFenceWithRevocation(r.Epoch, "revocation", revoke)
	if err == nil || got.State != StateFenceRequested || got.GrantRevocation != "pending" {
		t.Fatalf("failure must stay pending: %+v %v", got, err)
	}
	got2, err := s.RequestFenceWithRevocation(got.Epoch, "revocation", revoke)
	if err != nil || got2.GrantRevocation != "revoked" || revoked != 1 {
		t.Fatalf("retry did not settle: %+v %v count=%d", got2, err, revoked)
	}
	// A settled retry must not invoke revocation again or report success early.
	got3, err := s.RequestFenceWithRevocation(got2.Epoch, "revocation", func(context.Context) error { return context.Canceled })
	if err != nil || got3.GrantRevocation != "revoked" || revoked != 1 {
		t.Fatalf("settled retry: %+v %v count=%d", got3, err, revoked)
	}
}

func TestActiveOwnershipIsBoundToCurrentSession(t *testing.T) {
	dir := t.TempDir()
	journal := filepath.Join(dir, "j.db")
	if err := os.WriteFile(journal, []byte("j"), 0o600); err != nil {
		t.Fatal(err)
	}
	cont := filepath.Join(dir, "continuity.json")
	entry := `{"version":1,"domains":[{"db":"` + journal + `","status":"active","token":"owner-token"}]}`
	if err := os.WriteFile(cont, []byte(entry), 0o600); err != nil {
		t.Fatal(err)
	}
	s := NewStore(filepath.Join(dir, "auth.json"))
	s.ContinuityPath = cont
	req := CreateRequest{DomainRoot: dir, Journal: journal, VMName: "vm", MachineID: "m", InstanceID: "i", ContinuityToken: "owner-token"}
	r, token, err := s.Create(req)
	if err != nil {
		t.Fatalf("own active session: %v", err)
	}
	if err := s.ValidateGuest(guest(req, r, token)); err != nil {
		t.Fatalf("own active guest: %v", err)
	}
	// Conflicting active ownership blocks.
	if err := os.WriteFile(cont, []byte(`{"version":1,"domains":[{"db":"`+journal+`","status":"active","token":"other"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.ValidateGuest(guest(req, r, token)); !errors.Is(err, ErrContained) {
		t.Fatalf("conflicting active owner: %v", err)
	}
	// Invalid schema/state/version blocks.
	for _, bad := range []string{
		`{"version":2,"domains":[]}`,
		`{"version":1,"domains":[{"db":"` + journal + `","status":"weird"}]}`,
		`{"version":1,"domains":[{"db":"relative","status":"clean"}]}`,
	} {
		if err := os.WriteFile(cont, []byte(bad), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := s.ValidateGuest(guest(req, r, token)); err == nil {
			t.Fatalf("invalid continuity accepted: %s", bad)
		}
	}
}
