package controller

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// M2Gateway is the host-owned provider authorization surface. The concrete
// implementation is *gateway.Gateway, which owns the credential.
type M2Gateway interface {
	Authorize(intent string, route gateway.Route, limits gateway.Limits, expires time.Time) (string, error)
	Summary(intent string) (gateway.Usage, error)
	Revoke(intent string) error
}

// HostM2CommandHandler is the StorageJournal adapter for the typed M2 protocol.
// It is constructed with the trusted DB and gateway and invoked only inside the
// existing AuthorizeGuest lock, so the guest never receives either handle.
type HostM2CommandHandler struct {
	db      *storage.DB
	gateway M2Gateway
}

var _ runtimeauthority.HostM2Handler = (*HostM2CommandHandler)(nil)

func NewHostM2CommandHandler(db *storage.DB, gw M2Gateway) *HostM2CommandHandler {
	return &HostM2CommandHandler{db: db, gateway: gw}
}

// HandleM2Command decodes one strict payload and applies it on the host.
func (h *HostM2CommandHandler) HandleM2Command(ctx context.Context, method string, payload []byte) (any, error) {
	if h == nil || h.db == nil || h.gateway == nil {
		return nil, runtimeauthority.ClassifyM2Error(errors.New("controller: m2 handler is not configured"))
	}
	switch method {
	case "m2_authorize":
		var req runtimeauthority.M2AuthorizeRequest
		if err := json.Unmarshal(payload, &req); err != nil {
			return nil, runtimeauthority.ClassifyM2Error(fmt.Errorf("controller: invalid m2 authorize payload: %w", err))
		}
		token, err := h.gateway.Authorize(req.IntentID, req.Route, req.Limits, req.ExpiresAt)
		if err != nil {
			return nil, runtimeauthority.ClassifyM2Error(err)
		}
		return runtimeauthority.M2AuthorizeResponse{Token: token}, nil
	case "m2_summary":
		var req runtimeauthority.M2IntentRequest
		if err := json.Unmarshal(payload, &req); err != nil {
			return nil, runtimeauthority.ClassifyM2Error(fmt.Errorf("controller: invalid m2 summary payload: %w", err))
		}
		usage, err := h.gateway.Summary(req.IntentID)
		if err != nil {
			return nil, runtimeauthority.ClassifyM2Error(err)
		}
		return usage, nil
	case "m2_revoke":
		var req runtimeauthority.M2IntentRequest
		if err := json.Unmarshal(payload, &req); err != nil {
			return nil, runtimeauthority.ClassifyM2Error(fmt.Errorf("controller: invalid m2 revoke payload: %w", err))
		}
		if err := h.gateway.Revoke(req.IntentID); err != nil {
			return nil, runtimeauthority.ClassifyM2Error(err)
		}
		return nil, nil
	case "m2_gateway_state":
		var req runtimeauthority.M2IntentRequest
		if err := json.Unmarshal(payload, &req); err != nil {
			return nil, runtimeauthority.ClassifyM2Error(fmt.Errorf("controller: invalid m2 gateway state payload: %w", err))
		}
		state, err := gatewayState(ctx, h.db, req.IntentID)
		if err != nil {
			return nil, runtimeauthority.ClassifyM2Error(err)
		}
		return state, nil
	case "m2_revoke_gateway":
		var req runtimeauthority.M2IntentRequest
		if err := json.Unmarshal(payload, &req); err != nil {
			return nil, runtimeauthority.ClassifyM2Error(fmt.Errorf("controller: invalid m2 revoke gateway payload: %w", err))
		}
		if err := h.db.RevokeGateway(ctx, req.IntentID); err != nil {
			return nil, runtimeauthority.ClassifyM2Error(err)
		}
		return nil, nil
	case "m2_revoke_gateway_active":
		var req runtimeauthority.M2IntentRequest
		if err := json.Unmarshal(payload, &req); err != nil {
			return nil, runtimeauthority.ClassifyM2Error(fmt.Errorf("controller: invalid m2 revoke active payload: %w", err))
		}
		if err := h.db.RevokeGatewayActive(ctx, req.IntentID); err != nil {
			return nil, runtimeauthority.ClassifyM2Error(err)
		}
		return nil, nil
	case "m2_open_incident":
		var req runtimeauthority.M2IncidentRequest
		if err := json.Unmarshal(payload, &req); err != nil {
			return nil, runtimeauthority.ClassifyM2Error(fmt.Errorf("controller: invalid m2 incident payload: %w", err))
		}
		incident, err := h.db.QuarantineExecution(ctx, req.IntentID, req.Code)
		if err != nil {
			return nil, runtimeauthority.ClassifyM2Error(err)
		}
		return incident, nil
	default:
		return nil, runtimeauthority.ClassifyM2Error(fmt.Errorf("controller: unsupported m2 command %q", method))
	}
}

func gatewayState(ctx context.Context, db *storage.DB, intentID string) (runtimeauthority.M2GatewayState, error) {
	var state runtimeauthority.M2GatewayState
	if err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM gateway_authorizations WHERE intent_id=?)`, intentID).Scan(&state.HasGrant); err != nil {
		return runtimeauthority.M2GatewayState{}, err
	}
	if state.HasGrant {
		if err := db.QueryRowContext(ctx, `SELECT state FROM gateway_authorizations WHERE intent_id=?`, intentID).Scan(&state.State); err != nil {
			return runtimeauthority.M2GatewayState{}, err
		}
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM gateway_requests WHERE intent_id=? AND state IN ('expected','uncertain')`, intentID).Scan(&state.Pending); err != nil {
		return runtimeauthority.M2GatewayState{}, err
	}
	return state, nil
}
