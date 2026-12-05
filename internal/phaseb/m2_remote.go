package phaseb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/offline"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// remoteM2Gateway is the guest-side M2Gateway. Every operation is a typed
// authority request; the provider credential and gateway listener stay on the
// trusted host.
type remoteM2Gateway struct {
	client *runtimeauthority.GuestClient
	guest  runtimeauthority.Guest
}

var _ podmanruntime.M2Gateway = (*remoteM2Gateway)(nil)

func newRemoteM2Gateway(client *runtimeauthority.GuestClient, guest runtimeauthority.Guest) (*remoteM2Gateway, error) {
	if client == nil {
		return nil, errors.New("phaseb guest: M2 gateway requires an authority session")
	}
	return &remoteM2Gateway{client: client, guest: guest}, nil
}

func (g *remoteM2Gateway) Authorize(intent string, route gateway.Route, limits gateway.Limits, expires time.Time) (string, error) {
	token, err := g.client.M2Authorize(context.Background(), g.guest, runtimeauthority.M2AuthorizeRequest{
		IntentID: intent, Route: route, Limits: limits, ExpiresAt: expires,
	})
	return token, mapRemoteM2Error(err)
}

func (g *remoteM2Gateway) Summary(intent string) (gateway.Usage, error) {
	usage, err := g.client.M2Summary(context.Background(), g.guest, intent)
	if err != nil {
		if errors.Is(err, runtimeauthority.ErrM2Unavailable) {
			return gateway.Usage{}, gateway.ErrAccountingUnavailable
		}
		return gateway.Usage{}, mapRemoteM2Error(err)
	}
	return usage, nil
}

func (g *remoteM2Gateway) Revoke(intent string) error {
	return mapRemoteM2Error(g.client.M2Revoke(context.Background(), g.guest, intent))
}

// remoteM2Journal combines the existing remote pipeline journal (effects and
// execution reads) with the typed M2 durability operations. It owns no SQLite
// handle and caches only effect revisions, never gateway state.
type remoteM2Journal struct {
	*offline.RemoteJournal
	client *runtimeauthority.GuestClient
	guest  runtimeauthority.Guest
}

var _ podmanruntime.M2Journal = (*remoteM2Journal)(nil)

func newRemoteM2Journal(client *runtimeauthority.GuestClient, guest runtimeauthority.Guest) (*remoteM2Journal, error) {
	journal, err := offline.NewRemoteJournal(client, guest)
	if err != nil {
		return nil, err
	}
	return &remoteM2Journal{RemoteJournal: journal, client: client, guest: guest}, nil
}

func (j *remoteM2Journal) GatewayState(ctx context.Context, intentID string) (podmanruntime.M2GatewayState, error) {
	state, err := j.client.M2GatewayState(ctx, j.guest, intentID)
	if err != nil {
		return podmanruntime.M2GatewayState{}, mapRemoteM2Error(err)
	}
	return podmanruntime.M2GatewayState{HasGrant: state.HasGrant, State: state.State, Pending: state.Pending}, nil
}

func (j *remoteM2Journal) RevokeGateway(ctx context.Context, intentID string) error {
	return mapRemoteM2Error(j.client.M2RevokeGateway(ctx, j.guest, intentID))
}

func (j *remoteM2Journal) RevokeGatewayActive(ctx context.Context, intentID string) error {
	return mapRemoteM2Error(j.client.M2RevokeGatewayActive(ctx, j.guest, intentID))
}

func (j *remoteM2Journal) OpenExecutionIncident(ctx context.Context, intentID, code string) (storage.ExecutionIncident, error) {
	incident, err := j.client.M2OpenIncident(ctx, j.guest, intentID, code)
	if err != nil {
		return storage.ExecutionIncident{}, mapRemoteM2Error(err)
	}
	return incident, nil
}

// mapRemoteM2Error restores the storage/gateway sentinels the launcher and
// reconciliation already understand. The wire carries only stable codes.
func mapRemoteM2Error(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, runtimeauthority.ErrM2Conflict):
		return fmt.Errorf("%w: %v", storage.ErrGatewayConflict, err)
	case errors.Is(err, runtimeauthority.ErrM2Uncertain):
		return fmt.Errorf("%w: %v", storage.ErrGatewayUncertain, err)
	case errors.Is(err, runtimeauthority.ErrM2Quarantined):
		return fmt.Errorf("%w: %v", storage.ErrExecutionQuarantined, err)
	default:
		return err
	}
}
