package runtimeauthority

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

const (
	opAuthorizeAdmission = "authorize_admission"
	opAuthorizeEffect    = "authorize_effect"
	opObserveEffect      = "observe_effect"
	opSettle             = "settle"
)

var (
	ErrEffectConflict = errors.New("runtimeauthority: effect authorization conflict")
	ErrSettlement     = errors.New("runtimeauthority: settlement denied")
)

// AdmissionRequest authorizes one existing checkpointed intent. Revision is the
// current durable intent revision; the host returns the new revision.
type AdmissionRequest struct {
	IntentID string
	Revision int64
}

type AdmissionGrant struct {
	IntentID string
	Revision int64
}

// EffectRequest binds one expected effect to an authorized intent. The returned
// revision is the one-shot expected-effect revision used by ObserveEffect.
type EffectRequest struct {
	IntentID         string
	Kind             string
	Resource         string
	ExpectedIdentity string
}

type EffectGrant struct {
	IntentID string
	Kind     string
	Resource string
	Revision int64
}

type EffectObservation struct {
	IntentID string
	Kind     string
	Resource string
	Revision int64
	Identity string
}

type SettlementRequest struct {
	IntentID string
	Revision int64
	Outcome  string
	Evidence string
}

type SettlementGrant struct {
	IntentID string
	Revision int64
}

// EffectJournal is the minimal durable host-side surface consumed by the
// trusted dispatcher. Implementations must apply their operations atomically
// with the existing intent/effect journal; the protocol never treats a guest
// claim as settlement proof.
type EffectJournal interface {
	JournalPath() string
	AuthorizeAdmission(context.Context, string, int64) (int64, error)
	AuthorizeEffect(context.Context, string, string, string, string) (int64, error)
	ObserveEffect(context.Context, string, string, string, int64, string) (int64, error)
	Settle(context.Context, string, int64, string, string) (int64, error)
}

// StorageJournal adapts the existing SQLite intent/effect journal. Path must be
// the same canonical journal path bound into the host authority record.
type StorageJournal struct {
	normalizePath func(string) (string, error)
	db            *storage.DB
	path          string
	verifier      JournalVerifier
	auditIdle     func(context.Context, string) error
	loopHandler   HostLoopHandler
	m2Handler     HostM2Handler
	resourcePath  func(string) (string, error)
}

func NewStorageJournal(db *storage.DB, path string) (*StorageJournal, error) {
	return NewStorageJournalWithVerifier(db, path, nil)
}

// NewStorageJournalWithVerifier also binds the trusted M1/M2 observation and
// settlement verifier. A nil verifier is fail-closed for observations and
// settlement; the caller must provide the verifier that inspected the real
// artifact, never an identity supplied by the guest alone.
func NewStorageJournalWithVerifier(db *storage.DB, path string, verifier JournalVerifier) (*StorageJournal, error) {
	if db == nil || path == "" || !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return nil, fmt.Errorf("%w: invalid storage journal", ErrProtocol)
	}
	if err := verifyStorageHandle(db, path); err != nil {
		return nil, err
	}
	return &StorageJournal{db: db, path: path, verifier: verifier}, nil
}

// JournalVerifier is implemented by the trusted M1/M2 artifact verifier. It
// must inspect the actual retained effect / evidence, not accept a guest claim.
type JournalVerifier interface {
	VerifyEffect(context.Context, string, string, string, string) error
	VerifySettlement(context.Context, string, string, string) error
}

func verifyStorageHandle(db *storage.DB, path string) error {
	rows, err := db.QueryContext(context.Background(), `PRAGMA database_list`)
	if err != nil {
		return fmt.Errorf("%w: inspect database handle: %v", ErrProtocol, err)
	}
	defer func() { _ = rows.Close() }()
	actual := ""
	for rows.Next() {
		var seq int
		var name, file string
		if err := rows.Scan(&seq, &name, &file); err != nil {
			return fmt.Errorf("%w: inspect database handle: %v", ErrProtocol, err)
		}
		if name == "main" {
			actual = file
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("%w: inspect database handle: %v", ErrProtocol, err)
	}
	if actual == "" || db.Path() != path {
		return fmt.Errorf("%w: database handle is not the bound journal", ErrProtocol)
	}
	a, err := db.MainFileInfo()
	if err != nil {
		return fmt.Errorf("%w: bound journal identity: %v", ErrProtocol, err)
	}
	b, err := os.Stat(actual)
	if err != nil || !os.SameFile(a, b) {
		return fmt.Errorf("%w: bound journal identity changed", ErrProtocol)
	}
	return nil
}

func (j *StorageJournal) JournalPath() string { return j.path }

func (j *StorageJournal) AuthorizeAdmission(ctx context.Context, intentID string, revision int64) (int64, error) {
	i, err := j.db.AuthorizeExecutionIntent(ctx, intentID, revision)
	return i.Revision, err
}

// NormalizeResource maps a guest resource (e.g. /fence/stages/x) to the host
// path guarded by the authority journal, so host-side discovery and guest-side
// writers agree on one key.
func (j *StorageJournal) NormalizeResource(normalize func(string) (string, error)) *StorageJournal {
	j.normalizePath = normalize
	return j
}

func (j *StorageJournal) normalizeResource(kind, resource string) (string, error) {
	if j.normalizePath == nil || (kind != "staging" && kind != "output" && kind != "workspace") {
		return resource, nil
	}
	return j.normalizePath(resource)
}

func (j *StorageJournal) ExpectEffect(ctx context.Context, intentID, kind, resource, expected string) (int64, error) {
	if mapped, err := j.normalizeResource(kind, resource); err != nil {
		return 0, err
	} else {
		resource = mapped
	}
	if kind == "checkpoint" {
		e, err := j.db.ExpectExecutionEffect(ctx, intentID, kind, resource, expected)
		return e.Revision, err
	}
	return j.AuthorizeEffect(ctx, intentID, kind, resource, expected)
}

func (j *StorageJournal) AuthorizeEffect(ctx context.Context, intentID, kind, resource, expected string) (int64, error) {
	if mapped, err := j.normalizeResource(kind, resource); err != nil {
		return 0, err
	} else {
		resource = mapped
	}
	e, err := j.db.AuthorizeExecutionEffect(ctx, intentID, kind, resource, expected)
	return e.Revision, err
}

func (j *StorageJournal) ObserveEffect(ctx context.Context, intentID, kind, resource string, revision int64, identity string) (int64, error) {
	if mapped, err := j.normalizeResource(kind, resource); err != nil {
		return 0, err
	} else {
		resource = mapped
	}
	if kind == "checkpoint" {
		e, err := j.db.RecordExecutionEffect(ctx, intentID, kind, resource, revision, identity)
		return e.Revision, err
	}
	if j.verifier == nil {
		return 0, fmt.Errorf("%w: effect observation verifier is required", ErrSettlement)
	}
	verifiedResource := resource
	if j.resourcePath != nil && (kind == "output" || kind == "staging") {
		mapped, err := j.resourcePath(resource)
		if err != nil {
			return 0, err
		}
		verifiedResource = mapped
	}
	if err := j.verifier.VerifyEffect(ctx, intentID, kind, verifiedResource, identity); err != nil {
		return 0, err
	}
	e, err := j.db.RecordExecutionEffect(ctx, intentID, kind, resource, revision, identity)
	return e.Revision, err
}

// WithResourcePath installs the trusted guest-to-host artifact mapper used
// before verification. The durable ledger keeps the logical guest resource.
func (j *StorageJournal) WithResourcePath(mapper func(string) (string, error)) *StorageJournal {
	j.resourcePath = mapper
	return j
}

func (j *StorageJournal) Settle(ctx context.Context, intentID string, revision int64, outcome, evidence string) (int64, error) {
	if j.verifier == nil {
		return 0, fmt.Errorf("%w: settlement verifier is required", ErrSettlement)
	}
	if err := j.verifier.VerifySettlement(ctx, intentID, outcome, evidence); err != nil {
		return 0, err
	}
	current, err := j.db.GetExecutionIntent(ctx, intentID)
	if err != nil {
		return 0, err
	}
	i, err := j.db.SettleExecutionIntent(ctx, intentID, revision, current.Phase, outcome, evidence)
	return i.Revision, err
}

// VerifyNoActiveGrants proves that the revocation callback actually changed
// the durable grant ledger. A non-nil callback that returns nil is not proof.
func (j *StorageJournal) VerifyNoActiveGrants(ctx context.Context) error {
	var active int
	if err := j.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM gateway_authorizations WHERE state<>'revoked')`).Scan(&active); err != nil {
		return err
	}
	if active != 0 {
		return fmt.Errorf("%w: gateway grants remain active", ErrSettlement)
	}
	return nil
}

func (c *GuestClient) AuthorizeAdmission(ctx context.Context, guest Guest, request AdmissionRequest) (AdmissionGrant, error) {
	response, err := c.roundTrip(ctx, func(id string) wireRequest {
		return wireRequest{Version: ProtocolVersion, ID: id, Op: opAuthorizeAdmission, Guest: guest, IntentID: request.IntentID, Revision: request.Revision}
	})
	if err != nil {
		return AdmissionGrant{}, err
	}
	if err := responseOK(response); err != nil {
		return AdmissionGrant{}, err
	}
	if response.Revision < 1 {
		return AdmissionGrant{}, fmt.Errorf("%w: missing admission revision", ErrProtocol)
	}
	return AdmissionGrant{IntentID: request.IntentID, Revision: response.Revision}, nil
}

func (c *GuestClient) AuthorizeEffect(ctx context.Context, guest Guest, request EffectRequest) (EffectGrant, error) {
	response, err := c.roundTrip(ctx, func(id string) wireRequest {
		return wireRequest{Version: ProtocolVersion, ID: id, Op: opAuthorizeEffect, Guest: guest,
			IntentID: request.IntentID, Kind: request.Kind, Resource: request.Resource, ExpectedIdentity: request.ExpectedIdentity}
	})
	if err != nil {
		return EffectGrant{}, err
	}
	if err := responseOK(response); err != nil {
		return EffectGrant{}, err
	}
	if response.Revision < 1 {
		return EffectGrant{}, fmt.Errorf("%w: missing effect revision", ErrProtocol)
	}
	return EffectGrant{IntentID: request.IntentID, Kind: request.Kind, Resource: request.Resource, Revision: response.Revision}, nil
}

func (c *GuestClient) ObserveEffect(ctx context.Context, guest Guest, observation EffectObservation) (int64, error) {
	response, err := c.roundTrip(ctx, func(id string) wireRequest {
		return wireRequest{Version: ProtocolVersion, ID: id, Op: opObserveEffect, Guest: guest,
			IntentID: observation.IntentID, Kind: observation.Kind, Resource: observation.Resource,
			Revision: observation.Revision, Identity: observation.Identity}
	})
	if err != nil {
		return 0, err
	}
	if err := responseOK(response); err != nil {
		return 0, err
	}
	return response.Revision, nil
}

func (c *GuestClient) Settle(ctx context.Context, guest Guest, request SettlementRequest) (SettlementGrant, error) {
	response, err := c.roundTrip(ctx, func(id string) wireRequest {
		return wireRequest{Version: ProtocolVersion, ID: id, Op: opSettle, Guest: guest,
			IntentID: request.IntentID, Revision: request.Revision, Outcome: request.Outcome, Evidence: request.Evidence}
	})
	if err != nil {
		return SettlementGrant{}, err
	}
	if err := responseOK(response); err != nil {
		return SettlementGrant{}, err
	}
	return SettlementGrant{IntentID: request.IntentID, Revision: response.Revision}, nil
}

// FenceWithRevocation persists the fencing intent and invokes the mandatory
// grant revocation only when the journal is the one bound to the authority
// record. A nil revoker is rejected rather than silently skipping revocation.
func FenceWithRevocation(ctx context.Context, store *Store, journal EffectJournal, epoch uint64, reason string, revoke func(context.Context) error) (Record, error) {
	if store == nil || journal == nil || revoke == nil || ctx == nil {
		return Record{}, fmt.Errorf("%w: fencing requires authority, journal and revocation", ErrUnauthorized)
	}
	record, err := store.Load()
	if err != nil {
		return Record{}, err
	}
	if filepath.Clean(record.Journal) != filepath.Clean(journal.JournalPath()) {
		return Record{}, fmt.Errorf("%w: journal is not bound to authority", ErrUnauthorized)
	}
	record, err = store.RequestFenceWithRevocation(epoch, reason, revoke)
	if err != nil {
		return record, err
	}
	verifier, ok := journal.(interface {
		VerifyNoActiveGrants(context.Context) error
	})
	if !ok {
		return record, fmt.Errorf("%w: journal cannot verify revocation", ErrSettlement)
	}
	if err := verifier.VerifyNoActiveGrants(ctx); err != nil {
		return record, err
	}
	return record, nil
}

// ServeHostAuthorityWithJournal extends the V1.1 dispatcher with the minimum
// durable operations. Every operation validates the guest binding while
// holding the host authority lock; fencing therefore cannot interleave a new
// authorization after it has entered fence_requested.
func ServeHostAuthorityWithJournal(ctx context.Context, transport io.ReadWriteCloser, store *Store, journal EffectJournal) error {
	if transport == nil || store == nil {
		return fmt.Errorf("%w: transport and authority are required", ErrProtocol)
	}
	if ctx == nil {
		return fmt.Errorf("%w: context is required", ErrProtocol)
	}
	done := make(chan struct{})
	watcherDone := make(chan struct{})
	go func() {
		defer close(watcherDone)
		select {
		case <-ctx.Done():
			_ = transport.Close()
		case <-done:
		}
	}()
	defer func() {
		close(done)
		<-watcherDone
		_ = transport.Close()
	}()

	if err := ctx.Err(); err != nil {
		return err
	}
	scanner := bufio.NewScanner(transport)
	scanner.Buffer(make([]byte, 4096), maxSessionFrame)
	for scanner.Scan() {
		frame := append([]byte(nil), scanner.Bytes()...)
		var request wireRequest
		if err := decodeStrict(frame, &request); err != nil {
			return fmt.Errorf("%w: decode request: %v", ErrProtocol, err)
		}
		if request.Version != ProtocolVersion || request.ID == "" || len(request.ID) > maxSessionID {
			return fmt.Errorf("%w: invalid request envelope", ErrProtocol)
		}
		response := dispatchRequest(ctx, store, journal, request)
		raw, err := json.Marshal(response)
		if err != nil {
			return fmt.Errorf("%w: encode response: %v", ErrProtocol, err)
		}
		if err := writeFrame(transport, append(raw, '\n')); err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			return fmt.Errorf("%w: write response: %v", ErrSessionClosed, err)
		}
	}
	if err := scanner.Err(); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		return fmt.Errorf("%w: read request: %v", ErrProtocol, err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return nil
}

func dispatchRequest(ctx context.Context, store *Store, journal EffectJournal, request wireRequest) wireResponse {
	response := wireResponse{Version: ProtocolVersion, ID: request.ID, Op: request.Op}
	if request.Op == opJournalCall {
		if journal == nil {
			response.Error = "journal_unavailable"
			return response
		}
		host, ok := journal.(HostJournal)
		if !ok {
			response.Error = "journal_unavailable"
			return response
		}
		if request.Method == "" || len(request.Payload) > maxSessionFrame {
			response.Error = "invalid_request"
			return response
		}
		if request.Guest.JournalRef != "" {
			record, err := store.Load()
			if err != nil || record.JournalRef != request.Guest.JournalRef {
				response.Error = "denied"
				return response
			}
			if filepath.Clean(record.Journal) != filepath.Clean(journal.JournalPath()) {
				response.Error = "denied"
				return response
			}
		}
		err := store.AuthorizeGuest(request.Guest, func() error {
			out, err := dispatchJournalCall(ctx, host, request.Method, request.Payload)
			if err != nil {
				return err
			}
			raw, err := json.Marshal(out)
			if err != nil {
				return err
			}
			response.Payload = raw
			return nil
		})
		if err != nil {
			if code := protocolCode(err); code != "" {
				response.Code = code
				response.Error = err.Error()
			} else {
				response.Error = err.Error()
			}
			return response
		}
		response.OK = true
		return response
	}
	if request.Op != opValidateSession && request.Op != opAuthorizeAdmission && request.Op != opAuthorizeEffect && request.Op != opObserveEffect && request.Op != opSettle {
		response.Error = "unknown_operation"
		return response
	}
	if request.Op == opValidateSession {
		if err := store.AuthorizeGuest(request.Guest, nil); err != nil {
			response.Error = "unauthorized"
			return response
		}
		response.OK = true
		return response
	}
	if journal == nil {
		response.Error = "journal_unavailable"
		return response
	}
	err := store.AuthorizeGuest(request.Guest, func() error {
		// The guest protocol identifies the journal by reference; the host path
		// is authoritative and only compared when the guest echoes one.
		if request.Guest.Journal != "" && filepath.Clean(journal.JournalPath()) != filepath.Clean(request.Guest.Journal) {
			return ErrUnauthorized
		}
		switch request.Op {
		case opAuthorizeAdmission:
			revision, err := journal.AuthorizeAdmission(ctx, request.IntentID, request.Revision)
			response.Revision = revision
			return err
		case opAuthorizeEffect:
			revision, err := journal.AuthorizeEffect(ctx, request.IntentID, request.Kind, request.Resource, request.ExpectedIdentity)
			response.Revision = revision
			return err
		case opObserveEffect:
			revision, err := journal.ObserveEffect(ctx, request.IntentID, request.Kind, request.Resource, request.Revision, request.Identity)
			response.Revision = revision
			return err
		case opSettle:
			revision, err := journal.Settle(ctx, request.IntentID, request.Revision, request.Outcome, request.Evidence)
			response.Revision = revision
			return err
		default:
			return ErrProtocol
		}
	})
	if err != nil {
		response.Revision = 0
		response.Error = err.Error()
		return response
	}
	response.OK = true
	return response
}
