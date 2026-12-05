package runtimeauthority

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// Typed M2 protocol errors. They cross the authority session as a stable code
// so the guest adapter can map them back to the storage/gateway sentinels
// without parsing strings.
var (
	ErrM2Conflict    = errors.New("runtimeauthority: m2 conflict")
	ErrM2Uncertain   = errors.New("runtimeauthority: m2 uncertain")
	ErrM2Quarantined = errors.New("runtimeauthority: m2 quarantined")
	ErrM2Unavailable = errors.New("runtimeauthority: m2 unavailable")
)

const (
	m2CodeConflict    = "m2_conflict"
	m2CodeUncertain   = "m2_uncertain"
	m2CodeQuarantined = "m2_quarantined"
	m2CodeUnavailable = "m2_unavailable"
)

// M2Error carries a typed M2 failure code over the authority protocol.
type M2Error struct {
	Code string
	Err  error
}

func (e *M2Error) Error() string {
	if e == nil {
		return "runtimeauthority: m2 error"
	}
	if e.Err == nil {
		return "runtimeauthority: " + e.Code
	}
	return e.Err.Error()
}

func (e *M2Error) Unwrap() error { return e.Err }

// ProtocolCode is read by the host dispatcher to populate wireResponse.Code.
func (e *M2Error) ProtocolCode() string {
	if e == nil {
		return ""
	}
	return e.Code
}

// ClassifyM2Error exposes the wire-safe classification to the host adapter.
func ClassifyM2Error(err error) error { return typedM2Error(err) }

// typedM2Error classifies a storage/gateway failure into a wire-safe code.
func typedM2Error(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, storage.ErrGatewayUncertain):
		return &M2Error{Code: m2CodeUncertain, Err: err}
	case errors.Is(err, storage.ErrGatewayConflict), errors.Is(err, storage.ErrIntentConflict):
		return &M2Error{Code: m2CodeConflict, Err: err}
	case errors.Is(err, storage.ErrExecutionQuarantined):
		return &M2Error{Code: m2CodeQuarantined, Err: err}
	case errors.Is(err, gateway.ErrAccountingUnavailable), errors.Is(err, gateway.ErrUpstreamUncertain):
		return &M2Error{Code: m2CodeUnavailable, Err: err}
	default:
		return &M2Error{Code: m2CodeUnavailable, Err: err}
	}
}

// M2AuthorizeRequest is the typed request for m2_authorize. The guest sends
// only policy already derived by the trusted launcher; the host gateway owns
// the provider credential.
type M2AuthorizeRequest struct {
	IntentID  string
	Route     gateway.Route
	Limits    gateway.Limits
	ExpiresAt time.Time
}

type M2AuthorizeResponse struct {
	Token string
}

// M2GatewayState is the remote projection of the durable grant state.
type M2GatewayState struct {
	HasGrant bool
	State    string
	Pending  int
}

// M2IntentRequest is the common intent-only payload.
type M2IntentRequest struct {
	IntentID string
}

type M2IncidentRequest struct {
	IntentID string
	Code     string
}

// M2 methods on GuestClient. They reuse the correlated journal_call envelope,
// so every operation is authorized against the guest/journal binding while
// holding the host authority lock.
func (c *GuestClient) M2Authorize(ctx context.Context, guest Guest, req M2AuthorizeRequest) (string, error) {
	var out M2AuthorizeResponse
	if err := c.JournalCall(ctx, guest, "m2_authorize", req, &out); err != nil {
		return "", err
	}
	if out.Token == "" {
		return "", fmt.Errorf("%w: empty authorization token", ErrProtocol)
	}
	return out.Token, nil
}

func (c *GuestClient) M2Summary(ctx context.Context, guest Guest, intentID string) (gateway.Usage, error) {
	var out gateway.Usage
	err := c.JournalCall(ctx, guest, "m2_summary", M2IntentRequest{IntentID: intentID}, &out)
	return out, err
}

func (c *GuestClient) M2Revoke(ctx context.Context, guest Guest, intentID string) error {
	return c.JournalCall(ctx, guest, "m2_revoke", M2IntentRequest{IntentID: intentID}, nil)
}

func (c *GuestClient) M2GatewayState(ctx context.Context, guest Guest, intentID string) (M2GatewayState, error) {
	var out M2GatewayState
	err := c.JournalCall(ctx, guest, "m2_gateway_state", M2IntentRequest{IntentID: intentID}, &out)
	return out, err
}

func (c *GuestClient) M2RevokeGateway(ctx context.Context, guest Guest, intentID string) error {
	return c.JournalCall(ctx, guest, "m2_revoke_gateway", M2IntentRequest{IntentID: intentID}, nil)
}

func (c *GuestClient) M2RevokeGatewayActive(ctx context.Context, guest Guest, intentID string) error {
	return c.JournalCall(ctx, guest, "m2_revoke_gateway_active", M2IntentRequest{IntentID: intentID}, nil)
}

func (c *GuestClient) M2OpenIncident(ctx context.Context, guest Guest, intentID, code string) (storage.ExecutionIncident, error) {
	var out storage.ExecutionIncident
	err := c.JournalCall(ctx, guest, "m2_open_incident", M2IncidentRequest{IntentID: intentID, Code: code}, &out)
	return out, err
}

// HostM2Handler serves the typed M2 surface on the trusted host. It is
// installed on StorageJournal and invoked only inside AuthorizeGuest.
type HostM2Handler interface {
	HandleM2Command(ctx context.Context, method string, payload []byte) (any, error)
}

// M2CommandHandler exposes the optional handler installed with
// StorageJournal.WithM2CommandHandler.
type m2CommandHandler interface {
	M2CommandHandler() HostM2Handler
}

func (j *StorageJournal) WithM2CommandHandler(handler HostM2Handler) *StorageJournal {
	j.m2Handler = handler
	return j
}

func (j *StorageJournal) M2CommandHandler() HostM2Handler { return j.m2Handler }

// protocolCoder is implemented by errors that carry a stable wire code.
type protocolCoder interface {
	ProtocolCode() string
}

func protocolCode(err error) string {
	var coded protocolCoder
	if errors.As(err, &coded) {
		return coded.ProtocolCode()
	}
	return ""
}
