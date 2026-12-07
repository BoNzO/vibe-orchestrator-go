// Package runtimeauthority stores the trusted host-side fencing authority for a
// guest controller. It is deliberately not an admission service: it never grants
// work. It binds a controller instance to one VM identity, one journal identity
// and one fencing generation, and it fails closed when the host state is missing
// or inconsistent.
package runtimeauthority

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"time"
)

const Version = 1

type State string

const (
	StateActive            State = "active"
	StateContained         State = "contained"
	StateFenceRequested    State = "fence_requested"
	StateBackendTerminated State = "backend_terminated"
	StateRecoveryHold      State = "recovery_hold"
	StateReconciled        State = "reconciled"
	StateReopened          State = "reopened"
)

var (
	ErrNotFound     = errors.New("runtimeauthority: authority not found")
	ErrExists       = errors.New("runtimeauthority: authority already exists")
	ErrStale        = errors.New("runtimeauthority: stale epoch or token")
	ErrState        = errors.New("runtimeauthority: invalid state transition")
	ErrIncomplete   = errors.New("runtimeauthority: incomplete fencing evidence")
	ErrUnauthorized = errors.New("runtimeauthority: guest is not authorized")
	ErrCorrupt      = errors.New("runtimeauthority: authority file corrupt")
	ErrContained    = errors.New("runtimeauthority: continuity has unresolved or active journals")
)

// BackendState is a read-only probe of the runtime backend.
type BackendState struct {
	VMName                  string
	MachineID               string
	InstanceID              string
	MachineState            string
	ProcessAlive            bool
	SocketReachable         bool
	RunningWorkers          int
	RestartPoliciesVerified bool
}

// Backend probes the VM/backend. Production binds a read-only host observer;
// unknown or contradictory observations fail closed.
type Backend interface {
	Probe(ctx context.Context, vmName string) (BackendState, error)
}

// Proof is the reconciliation evidence. Owner approval is separate and never
// sufficient on its own.
type Proof struct {
	TerminationInstance       string `json:"termination_instance"`
	RecoveryInstance          string `json:"recovery_instance"`
	JournalSHA256             string `json:"journal_sha256"`
	ArtifactManifestSHA256    string `json:"artifact_manifest_sha256"`
	MachineStopped            bool   `json:"machine_stopped"`
	ProcessAbsent             bool   `json:"process_absent"`
	SocketDead                bool   `json:"socket_dead"`
	InstanceMatches           bool   `json:"instance_matches"`
	NoRunningWriter           bool   `json:"no_running_writer"`
	RestartPoliciesVerified   bool   `json:"restart_policies_verified"`
	JournalIntact             bool   `json:"journal_intact"`
	EffectsClassified         bool   `json:"effects_classified"`
	ProviderUncertainRecorded bool   `json:"provider_uncertain_recorded"`
}

func (p Proof) Complete() bool {
	return p.TerminationInstance != "" && p.RecoveryInstance != "" && len(p.JournalSHA256) == 64 && len(p.ArtifactManifestSHA256) == 64 &&
		p.MachineStopped && p.ProcessAbsent && p.SocketDead && p.InstanceMatches &&
		p.NoRunningWriter && p.RestartPoliciesVerified && p.JournalIntact &&
		p.EffectsClassified && p.ProviderUncertainRecorded
}

// Record is the durable host authority.
type Record struct {
	Version            int          `json:"version"`
	DomainRoot         string       `json:"domain_root"`
	DomainRef          string       `json:"domain_ref,omitempty"`
	Journal            string       `json:"journal"`
	JournalDev         uint64       `json:"journal_dev"`
	JournalIno         uint64       `json:"journal_ino"`
	VMName             string       `json:"vm_name"`
	MachineID          string       `json:"machine_id"`
	InstanceID         string       `json:"instance_id"`
	JournalSHA256      string       `json:"journal_sha256"`
	JournalRef         string       `json:"journal_ref,omitempty"`
	ContinuityToken    string       `json:"continuity_token,omitempty"`
	RecoveryInstanceID string       `json:"recovery_instance_id,omitempty"`
	GrantRevocation    string       `json:"grant_revocation,omitempty"`
	Epoch              uint64       `json:"epoch"`
	State              State        `json:"state"`
	TokenHash          string       `json:"token_hash"`
	FenceReason        string       `json:"fence_reason,omitempty"`
	FenceRequested     string       `json:"fence_requested,omitempty"`
	Termination        *Termination `json:"termination,omitempty"`
	RecoveryHold       string       `json:"recovery_hold,omitempty"`
	ReconciledAt       string       `json:"reconciled_at,omitempty"`
	Proof              *Proof       `json:"proof,omitempty"`
	UpdatedAt          string       `json:"updated_at"`
}

type Termination struct {
	VMName          string `json:"vm_name"`
	MachineID       string `json:"machine_id"`
	InstanceID      string `json:"instance_id"`
	MachineState    string `json:"machine_state"`
	ProcessAlive    bool   `json:"process_alive"`
	SocketReachable bool   `json:"socket_reachable"`
	ProbedAt        string `json:"probed_at"`
}

// Store is a host-controlled file with an exclusive lock. The file is never on
// a shared macOS/Linux mount.
type Store struct {
	Path           string
	LockPath       string
	ContinuityPath string
}

// DefaultStore derives the canonical host paths from the OS account, never from
// HOME or arbitrary configuration. The continuity path is the existing account
// registry; no second registry is created.
func DefaultStore() (*Store, error) {
	account, err := user.Current()
	if err != nil || !filepath.IsAbs(account.HomeDir) {
		return nil, errors.New("runtimeauthority: cannot establish OS account authority")
	}
	return &Store{
		Path:           filepath.Join(account.HomeDir, ".vibe-runtime-authority.json"),
		LockPath:       filepath.Join(account.HomeDir, ".vibe-runtime-authority.lock"),
		ContinuityPath: filepath.Join(account.HomeDir, ".vibe-execution-continuity.json"),
	}, nil
}

// beforeRename is a crash-test seam; nil in production.
var beforeRename = func() {}

func NewStore(path string) *Store {
	return &Store{Path: path, LockPath: path + ".lock"}
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func newToken() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func cleanAbs(p string) bool {
	return p != "" && filepath.IsAbs(p) && filepath.Clean(p) == p && !strings.ContainsRune(p, 0)
}

func journalRef(path string) string {
	sum := sha256.Sum256([]byte(path))
	return hex.EncodeToString(sum[:])
}

// domainRef is the stable logical identity of a domain. The guest receives this
// reference instead of the host's physical DomainRoot.
func domainRef(root string) string {
	sum := sha256.Sum256([]byte("domain\x00" + root))
	return hex.EncodeToString(sum[:])
}

func journalIdentity(path string) (uint64, uint64, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return 0, 0, err
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return 0, 0, fmt.Errorf("runtimeauthority: journal is not a regular file")
	}
	return journalFileIdentity(path, info)
}

func (s *Store) lock() (*os.File, error) {
	f, err := os.OpenFile(s.LockPath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := flockFile(f); err != nil {
		_ = f.Close()
		return nil, err
	}
	return f, nil
}

func unlock(f *os.File) error {
	ferr := funlockFile(f)
	cerr := f.Close()
	return errors.Join(ferr, cerr)
}

func validateRecord(r Record) error {
	if r.Version != Version || !cleanAbs(r.DomainRoot) || !cleanAbs(r.Journal) || r.VMName == "" || r.MachineID == "" || r.InstanceID == "" || len(r.JournalSHA256) != 64 || r.Epoch == 0 || len(r.TokenHash) != 64 {
		return ErrCorrupt
	}
	switch r.State {
	case StateActive, StateContained, StateFenceRequested, StateBackendTerminated, StateRecoveryHold, StateReconciled, StateReopened:
	default:
		return ErrCorrupt
	}
	return nil
}

func (s *Store) loadUnlocked() (Record, error) {
	info, err := os.Lstat(s.Path)
	if errors.Is(err, os.ErrNotExist) {
		return Record{}, ErrNotFound
	}
	if err != nil {
		return Record{}, err
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm()&0077 != 0 || info.Size() > 128<<10 {
		return Record{}, ErrCorrupt
	}
	raw, err := os.ReadFile(s.Path)
	if err != nil {
		return Record{}, err
	}
	var r Record
	if err := json.Unmarshal(raw, &r); err != nil {
		return Record{}, ErrCorrupt
	}
	if err := validateRecord(r); err != nil {
		return Record{}, err
	}
	return r, nil
}

func (s *Store) saveUnlocked(r Record) error {
	r.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	raw, err := json.Marshal(r)
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.Path)
	tmp, err := os.CreateTemp(dir, ".authority-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer func() { _ = os.Remove(name) }()
	if err := tmp.Chmod(0600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := errors.Join(tmp.Sync(), tmp.Close()); err != nil {
		return err
	}
	beforeRename()
	if err := os.Rename(name, s.Path); err != nil {
		return err
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	return errors.Join(d.Sync(), d.Close())
}

// Load reads the authority.
func (s *Store) Load() (Record, error) {
	f, err := s.lock()
	if err != nil {
		return Record{}, err
	}
	defer func() { _ = unlock(f) }()
	return s.loadUnlocked()
}

// CreateRequest binds a new generation to one VM, journal identity and domain.
// DomainRef is optional: when empty a stable logical reference is derived from
// DomainRoot. The physical DomainRoot always stays host-side.
type CreateRequest struct {
	DomainRoot      string
	DomainRef       string
	Journal         string
	VMName          string
	MachineID       string
	InstanceID      string
	ContinuityToken string
}

// Create writes the initial Active authority and returns its guest token. It
// refuses an existing authority: there is exactly one host authority file.
func (s *Store) Create(req CreateRequest) (Record, string, error) {
	if !cleanAbs(req.DomainRoot) || !cleanAbs(req.Journal) || req.VMName == "" || req.MachineID == "" || req.InstanceID == "" {
		return Record{}, "", fmt.Errorf("runtimeauthority: invalid create request")
	}
	if err := checkContinuity(s.ContinuityPath, req.Journal, req.ContinuityToken); err != nil {
		return Record{}, "", err
	}
	journalSHA, err := fileSHA256(req.Journal)
	if err != nil {
		return Record{}, "", err
	}
	dev, ino, err := journalIdentity(req.Journal)
	if err != nil {
		return Record{}, "", err
	}
	f, err := s.lock()
	if err != nil {
		return Record{}, "", err
	}
	defer func() { _ = unlock(f) }()
	if _, err := s.loadUnlocked(); err == nil {
		return Record{}, "", ErrExists
	} else if !errors.Is(err, ErrNotFound) {
		return Record{}, "", err
	}
	token, err := newToken()
	if err != nil {
		return Record{}, "", err
	}
	domain := req.DomainRef
	if domain == "" {
		domain = domainRef(req.DomainRoot)
	}
	r := Record{Version: Version, DomainRoot: req.DomainRoot, DomainRef: domain, Journal: req.Journal, JournalDev: dev, JournalIno: ino,
		VMName: req.VMName, MachineID: req.MachineID, InstanceID: req.InstanceID, JournalSHA256: journalSHA, JournalRef: journalRef(req.Journal), ContinuityToken: req.ContinuityToken,
		Epoch: 1, State: StateActive, TokenHash: hashToken(token)}
	if err := s.saveUnlocked(r); err != nil {
		return Record{}, "", err
	}
	return r, token, nil
}

// Guest is the authorization presented by the controller inside the VM. When
// DomainRef or JournalRef is set the guest proves the logical binding and must
// not need the host's physical DomainRoot or journal path.
type Guest struct {
	DomainRoot string
	DomainRef  string
	Journal    string
	JournalRef string
	VMName     string
	MachineID  string
	InstanceID string
	Epoch      uint64
	Token      string
}

// ValidateGuest fails closed when the host authority is missing, inconsistent,
// stale, bound to another journal/VM/instance, or not active.
func (s *Store) ValidateGuest(g Guest) error {
	f, err := s.lock()
	if err != nil {
		return err
	}
	defer func() { _ = unlock(f) }()
	r, err := s.loadUnlocked()
	if err != nil {
		return err
	}
	return validateGuestRecord(s.ContinuityPath, r, g)
}

// AuthorizeGuest validates the guest binding while holding the host authority
// lock and runs action before releasing it. Fencing uses the same lock, so an
// authorization either completes before the fence intent is durable or fails
// after fencing/revocation; there is no validate-then-mutate race window.
func (s *Store) AuthorizeGuest(g Guest, action func() error) error {
	f, err := s.lock()
	if err != nil {
		return err
	}
	defer func() { _ = unlock(f) }()
	r, err := s.loadUnlocked()
	if err != nil {
		return err
	}
	if err := validateGuestRecord(s.ContinuityPath, r, g); err != nil {
		return err
	}
	if action != nil {
		return action()
	}
	return nil
}

func validateGuestRecord(continuityPath string, r Record, g Guest) error {
	if g.JournalRef != "" {
		if g.Journal != "" && g.Journal != r.Journal {
			return ErrStale
		}
		if r.JournalRef == "" || g.JournalRef != r.JournalRef {
			return ErrStale
		}
		g.Journal = r.Journal
	}
	if g.DomainRef != "" {
		if g.DomainRoot != "" && g.DomainRoot != r.DomainRoot {
			return ErrStale
		}
		if r.DomainRef == "" || g.DomainRef != r.DomainRef {
			return ErrStale
		}
		g.DomainRoot = r.DomainRoot
	} else if g.DomainRoot != r.DomainRoot {
		// Legacy physical binding: a guest without DomainRef must still prove
		// the exact host domain root.
		return ErrStale
	}
	if g.Journal != r.Journal || g.VMName != r.VMName || g.MachineID != r.MachineID || g.InstanceID != r.InstanceID || g.Epoch != r.Epoch {
		return ErrStale
	}
	if err := checkContinuity(continuityPath, r.Journal, r.ContinuityToken); err != nil {
		return err
	}
	if r.State != StateActive {
		return fmt.Errorf("%w: authority state %s", ErrUnauthorized, r.State)
	}
	dev, ino, err := journalIdentity(r.Journal)
	if err != nil || dev != r.JournalDev || ino != r.JournalIno {
		return fmt.Errorf("%w: journal identity changed", ErrUnauthorized)
	}
	if subtle.ConstantTimeCompare([]byte(hashToken(g.Token)), []byte(r.TokenHash)) != 1 {
		return ErrStale
	}
	return nil
}

// RequestFence persists the fencing intent and advances the generation before
// any infrastructure mutation. Repeating with the new epoch is idempotent.
func (s *Store) RequestFence(epoch uint64, reason string) (Record, error) {
	return s.RequestFenceWithRevocation(epoch, reason, nil)
}

// RequestFenceWithRevocation also revokes existing grants after the fencing
// intent is durable. If revocation fails, the record stays fence_requested and
// the error is returned: fail closed, never silently active.
func (s *Store) RequestFenceWithRevocation(epoch uint64, reason string, revoke func(context.Context) error) (Record, error) {
	f, err := s.lock()
	if err != nil {
		return Record{}, err
	}
	defer func() { _ = unlock(f) }()
	r, err := s.loadUnlocked()
	if err != nil {
		return Record{}, err
	}
	if r.State == StateFenceRequested && r.Epoch == epoch {
		if r.GrantRevocation == "revoked" {
			return r, nil
		}
		if revoke == nil {
			return r, nil
		}
		if err := revoke(context.Background()); err != nil {
			return r, err
		}
		r.GrantRevocation = "revoked"
		if err := s.saveUnlocked(r); err != nil {
			return Record{}, err
		}
		return r, nil
	}
	if r.Epoch != epoch {
		return Record{}, ErrStale
	}
	if r.State != StateActive && r.State != StateContained {
		return Record{}, fmt.Errorf("%w: cannot fence from %s", ErrState, r.State)
	}
	r.State = StateFenceRequested
	r.Epoch++
	r.FenceReason = reason
	r.FenceRequested = time.Now().UTC().Format(time.RFC3339Nano)
	r.GrantRevocation = "pending"
	if err := s.saveUnlocked(r); err != nil {
		return Record{}, err
	}
	if revoke == nil {
		return r, nil
	}
	if err := revoke(context.Background()); err != nil {
		return r, err
	}
	r.GrantRevocation = "revoked"
	if err := s.saveUnlocked(r); err != nil {
		return Record{}, err
	}
	return r, nil
}

// RecordTermination probes the backend and stores complete termination evidence.
// A stopped backend has no live process incarnation to observe; its prior
// incarnation is taken from the already bound authority after process and
// socket absence have been verified for the same machine.
func (s *Store) RecordTermination(ctx context.Context, epoch uint64, backend Backend) (Record, error) {
	if backend == nil {
		return Record{}, fmt.Errorf("runtimeauthority: a trusted backend probe is required")
	}
	f, err := s.lock()
	if err != nil {
		return Record{}, err
	}
	defer func() { _ = unlock(f) }()
	r, err := s.loadUnlocked()
	if err != nil {
		return Record{}, err
	}
	if r.Epoch != epoch {
		return Record{}, ErrStale
	}
	if r.State == StateBackendTerminated {
		return r, nil
	}
	if r.State != StateFenceRequested {
		return Record{}, fmt.Errorf("%w: termination before fence request", ErrState)
	}
	bs, err := backend.Probe(ctx, r.VMName)
	if err != nil {
		return Record{}, fmt.Errorf("runtimeauthority: backend probe: %w", err)
	}
	if bs.VMName != r.VMName || bs.MachineID != r.MachineID || (bs.InstanceID != "" && bs.InstanceID != r.InstanceID) {
		return Record{}, fmt.Errorf("%w: unexpected backend machine or incarnation identity", ErrIncomplete)
	}
	if bs.MachineState != "stopped" || bs.ProcessAlive || bs.SocketReachable {
		return Record{}, fmt.Errorf("%w: backend not terminated (state=%s alive=%v socket=%v)", ErrIncomplete, bs.MachineState, bs.ProcessAlive, bs.SocketReachable)
	}
	r.State = StateBackendTerminated
	r.Termination = &Termination{VMName: bs.VMName, MachineID: bs.MachineID, InstanceID: r.InstanceID, MachineState: bs.MachineState, ProcessAlive: bs.ProcessAlive, SocketReachable: bs.SocketReachable, ProbedAt: time.Now().UTC().Format(time.RFC3339Nano)}
	if err := s.saveUnlocked(r); err != nil {
		return Record{}, err
	}
	return r, nil
}

// BeginRecovery moves to a recovery hold after termination. A positive machine
// start exit is not evidence; the caller must supply the backend probe state.
func (s *Store) BeginRecovery(epoch uint64, backend Backend) (Record, error) {
	if backend == nil {
		return Record{}, fmt.Errorf("runtimeauthority: a trusted backend probe is required")
	}
	f, err := s.lock()
	if err != nil {
		return Record{}, err
	}
	defer func() { _ = unlock(f) }()
	r, err := s.loadUnlocked()
	if err != nil {
		return Record{}, err
	}
	if r.Epoch != epoch {
		return Record{}, ErrStale
	}
	if r.State != StateBackendTerminated {
		return Record{}, fmt.Errorf("%w: recovery before termination evidence", ErrState)
	}
	bs, err := backend.Probe(context.Background(), r.VMName)
	if err != nil || bs.MachineState != "running" || bs.InstanceID == r.InstanceID || bs.MachineID != r.MachineID || r.Termination == nil || r.Termination.InstanceID == bs.InstanceID {
		return Record{}, fmt.Errorf("%w: recovery must be a new incarnation of the same machine", ErrIncomplete)
	}
	r.RecoveryInstanceID = bs.InstanceID
	r.State = StateRecoveryHold
	r.RecoveryHold = time.Now().UTC().Format(time.RFC3339Nano)
	if err := s.saveUnlocked(r); err != nil {
		return Record{}, err
	}
	return r, nil
}

// ReconciliationVerifier is the authoritative evidence source. Production has
// no verifier wired in this mission, so production reconciliation is disabled.
// Callers cannot submit proof booleans directly.
type ReconciliationVerifier interface {
	Verify(ctx context.Context, r Record) (Proof, error)
}

// PrepareReconciliation records evidence produced by a trusted verifier. It
// never reopens admissions.
func (s *Store) PrepareReconciliation(ctx context.Context, epoch uint64, verifier ReconciliationVerifier) (Record, error) {
	if verifier == nil {
		return Record{}, fmt.Errorf("%w: reconciliation evidence source unavailable", ErrUnauthorized)
	}
	f, err := s.lock()
	if err != nil {
		return Record{}, err
	}
	defer func() { _ = unlock(f) }()
	r, err := s.loadUnlocked()
	if err != nil {
		return Record{}, err
	}
	if r.Epoch != epoch {
		return Record{}, ErrStale
	}
	if r.State != StateRecoveryHold {
		return Record{}, fmt.Errorf("%w: reconciliation before recovery hold", ErrState)
	}
	proof, err := verifier.Verify(ctx, r)
	if err != nil {
		return Record{}, err
	}
	if !proof.Complete() || r.Termination == nil || proof.TerminationInstance != r.Termination.InstanceID || proof.RecoveryInstance != r.RecoveryInstanceID || proof.JournalSHA256 != r.JournalSHA256 {
		return Record{}, ErrIncomplete
	}
	r.State = StateReconciled
	r.Proof = &proof
	r.ReconciledAt = time.Now().UTC().Format(time.RFC3339Nano)
	if err := s.saveUnlocked(r); err != nil {
		return Record{}, err
	}
	return r, nil
}

// Reopen is the only generation change after reconciliation. Owner approval is
// necessary but not sufficient: the complete proof is required. Reopened still
// does not grant admission; the existing continuity/admission authority does.
func (s *Store) Reopen(epoch uint64, ownerApproved bool) (Record, string, error) {
	if !ownerApproved {
		return Record{}, "", ErrUnauthorized
	}
	f, err := s.lock()
	if err != nil {
		return Record{}, "", err
	}
	defer func() { _ = unlock(f) }()
	r, err := s.loadUnlocked()
	if err != nil {
		return Record{}, "", err
	}
	if r.Epoch != epoch {
		return Record{}, "", ErrStale
	}
	if r.GrantRevocation != "revoked" || r.State != StateReconciled || r.Termination == nil || r.Proof == nil || !r.Proof.Complete() ||
		r.Proof.TerminationInstance != r.Termination.InstanceID || r.Proof.RecoveryInstance != r.RecoveryInstanceID ||
		r.Proof.JournalSHA256 != r.JournalSHA256 {
		return Record{}, "", fmt.Errorf("%w: stored reconciliation evidence is not applicable", ErrIncomplete)
	}
	token, err := newToken()
	if err != nil {
		return Record{}, "", err
	}
	r.State = StateReopened
	r.Epoch++
	r.TokenHash = hashToken(token)
	if err := s.saveUnlocked(r); err != nil {
		return Record{}, "", err
	}
	return r, token, nil
}

// Activate is the final step: it requires a Reopened authority, a clean existing
// continuity registry, and issues the only token accepted by ValidateGuest. It
// does not modify the continuity registry or reopen historical incidents.
func (s *Store) Activate(epoch uint64) (Record, string, error) {
	f, err := s.lock()
	if err != nil {
		return Record{}, "", err
	}
	defer func() { _ = unlock(f) }()
	r, err := s.loadUnlocked()
	if err != nil {
		return Record{}, "", err
	}
	if err := checkContinuity(s.ContinuityPath, r.Journal, r.ContinuityToken); err != nil {
		return Record{}, "", err
	}
	if r.Epoch != epoch {
		return Record{}, "", ErrStale
	}
	if r.GrantRevocation != "revoked" {
		return Record{}, "", fmt.Errorf("%w: grant revocation is not verified", ErrIncomplete)
	}
	if r.State != StateReopened {
		return Record{}, "", fmt.Errorf("%w: activation before authorized reopening", ErrState)
	}
	token, err := newToken()
	if err != nil {
		return Record{}, "", err
	}
	r.State = StateActive
	r.Epoch++
	r.TokenHash = hashToken(token)
	if err := s.saveUnlocked(r); err != nil {
		return Record{}, "", err
	}
	return r, token, nil
}
