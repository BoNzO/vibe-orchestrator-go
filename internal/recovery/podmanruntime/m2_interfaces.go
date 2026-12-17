package podmanruntime

import (
	"context"
	"errors"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

// M2Gateway is the provider authorization and accounting surface the M2
// launcher needs. *gateway.Gateway is the trusted local implementation; the
// guest uses a typed remote adapter over the authority session.
type M2Gateway interface {
	Authorize(intent string, route gateway.Route, limits gateway.Limits, expires time.Time) (string, error)
	Summary(intent string) (gateway.Usage, error)
	Revoke(intent string) error
}

// M2GatewayState is the durable grant read-back needed by M2 reconciliation.
// It is deliberately a small projection: the guest never reads SQLite.
type M2GatewayState struct {
	HasGrant bool
	State    string
	Pending  int
}

// M2Journal is the durable M2 surface. It embeds the effect ledger because the
// same trusted adapter records expectations and is read back during resume
// reconciliation. The mutators mirror the host storage operations exactly; a
// remote implementation forwards every method to the host authority.
type M2Journal interface {
	EffectLedger
	ListExecutionEffects(context.Context, string) ([]storage.ExecutionEffect, error)
	GatewayState(context.Context, string) (M2GatewayState, error)
	RevokeGateway(context.Context, string) error
	RevokeGatewayActive(context.Context, string) error
	OpenExecutionIncident(context.Context, string, string) (storage.ExecutionIncident, error)
}

// m2LocalJournal is the host-side M2Journal over the bound SQLite journal.
type m2LocalJournal struct {
	db *storage.DB
}

var _ M2Journal = (*m2LocalJournal)(nil)

func newLocalM2Journal(db *storage.DB) *m2LocalJournal {
	return &m2LocalJournal{db: db}
}

func (j *m2LocalJournal) ExpectEffect(ctx context.Context, id, kind, resource, expected string) error {
	_, err := j.db.ExpectExecutionEffect(ctx, id, kind, resource, expected)
	return err
}

func (j *m2LocalJournal) ObserveEffect(ctx context.Context, id, kind, resource, identity string) error {
	_, err := j.db.RecordExecutionEffect(ctx, id, kind, resource, 1, identity)
	return err
}

func (j *m2LocalJournal) QuarantineEffect(ctx context.Context, id, code string) error {
	_, err := j.db.QuarantineExecution(ctx, id, code)
	return err
}

func (j *m2LocalJournal) ListExecutionEffects(ctx context.Context, id string) ([]storage.ExecutionEffect, error) {
	return j.db.ListExecutionEffects(ctx, id)
}

func (j *m2LocalJournal) GatewayState(ctx context.Context, intentID string) (M2GatewayState, error) {
	return localGatewayState(ctx, j.db, intentID)
}

func (j *m2LocalJournal) RevokeGateway(ctx context.Context, intentID string) error {
	return j.db.RevokeGateway(ctx, intentID)
}

func (j *m2LocalJournal) RevokeGatewayActive(ctx context.Context, intentID string) error {
	return j.db.RevokeGatewayActive(ctx, intentID)
}

func (j *m2LocalJournal) OpenExecutionIncident(ctx context.Context, intentID, code string) (storage.ExecutionIncident, error) {
	return j.db.QuarantineExecution(ctx, intentID, code)
}

func localGatewayState(ctx context.Context, db *storage.DB, intentID string) (M2GatewayState, error) {
	var state M2GatewayState
	if err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM gateway_authorizations WHERE intent_id=?)`, intentID).Scan(&state.HasGrant); err != nil {
		return M2GatewayState{}, err
	}
	if state.HasGrant {
		if err := db.QueryRowContext(ctx, `SELECT state FROM gateway_authorizations WHERE intent_id=?`, intentID).Scan(&state.State); err != nil {
			return M2GatewayState{}, err
		}
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM gateway_requests WHERE intent_id=? AND state IN ('expected','uncertain')`, intentID).Scan(&state.Pending); err != nil {
		return M2GatewayState{}, err
	}
	return state, nil
}

// validateM2RemoteConstructor enforces the shared remote policy: pinned image,
// absolute relay path/hash and a usable gateway port. Unlike the local
// constructors it cannot prove BoundToJournal because the gateway and journal
// live on the trusted host; the caller supplies authenticated adapters.
func validateM2HarnessImage(kind WorkerHarness, image string) error {
	switch kind {
	case HarnessOpenCode:
		if image != OpenCodeM2ImageID {
			return errors.New("M2 launcher: OpenCode requires the pinned OpenCode image")
		}
	case HarnessFreeHand:
		if image != FreeHandWorkerImageID {
			return errors.New("M2 launcher: FreeHand requires the pinned FreeHand image")
		}
	default:
		return errors.New("M2 launcher: unknown worker harness")
	}
	return nil
}

func validateM2RemoteConstructor(image, relayHash string, gatewayPort int, gw M2Gateway, journal M2Journal) error {
	if gw == nil || journal == nil || gatewayPort < 1 || gatewayPort > 65535 || !imageID.MatchString("sha256:"+relayHash) {
		return errors.New("M2 launcher: untrusted remote image, gateway or relay policy")
	}
	return nil
}

// NewRemoteM2Launcher builds the guest-side launcher. The gateway and journal
// are typed remote adapters; no SQLite handle or provider credential crosses
// the authority session. The relay binary is the guest-visible pinned path.
func NewRemoteM2Launcher(r *Runtime, effects EffectLedger, root, image string, baselineLimits workspace.BaselineLimits, journal M2Journal, gw M2Gateway, gatewayPort int, relayBinary, relayHash string, mode M2Mode, maxRequests int, maxCostUSD float64) (*OfflineLauncher, error) {
	return NewRemoteM2LauncherFor(r, effects, root, image, baselineLimits, journal, gw, gatewayPort, relayBinary, relayHash, mode, maxRequests, maxCostUSD, HarnessOpenCode)
}

// NewRemoteM2LauncherFor is the harness-aware remote constructor. The image
// must match the engine: the OpenCode digest for OpenCode, the pinned FreeHand
// digest for FreeHand. Nothing else selects an engine.
func NewRemoteM2LauncherFor(r *Runtime, effects EffectLedger, root, image string, baselineLimits workspace.BaselineLimits, journal M2Journal, gw M2Gateway, gatewayPort int, relayBinary, relayHash string, mode M2Mode, maxRequests int, maxCostUSD float64, kind WorkerHarness) (*OfflineLauncher, error) {
	return newRemoteM2LauncherFor(r, effects, root, image, baselineLimits, journal, gw, gatewayPort, relayBinary, relayHash, mode, maxRequests, maxCostUSD, kind, false)
}

// NewRemoteM2LauncherExplicit is the guest-side Phase B/M5 constructor with an
// explicit, funded provider request ceiling.
func NewRemoteM2LauncherExplicit(r *Runtime, effects EffectLedger, root, image string, baselineLimits workspace.BaselineLimits, journal M2Journal, gw M2Gateway, gatewayPort int, relayBinary, relayHash string, mode M2Mode, maxRequests int, maxCostUSD float64) (*OfflineLauncher, error) {
	return newRemoteM2LauncherFor(r, effects, root, image, baselineLimits, journal, gw, gatewayPort, relayBinary, relayHash, mode, maxRequests, maxCostUSD, HarnessOpenCode, true)
}

func newRemoteM2LauncherFor(r *Runtime, effects EffectLedger, root, image string, baselineLimits workspace.BaselineLimits, journal M2Journal, gw M2Gateway, gatewayPort int, relayBinary, relayHash string, mode M2Mode, maxRequests int, maxCostUSD float64, kind WorkerHarness, explicit bool) (*OfflineLauncher, error) {
	if err := validateM2HarnessImage(kind, image); err != nil {
		return nil, err
	}
	if err := validateM2RemoteConstructor(image, relayHash, gatewayPort, gw, journal); err != nil {
		return nil, err
	}
	if mode == M2ModeReal {
		maxReq, maxCost := M2RealMaxRequests, M2RealMaxCostUSD
		if explicit {
			maxReq, maxCost = M2RealExplicitMaxRequests, M2RealExplicitMaxCostUSD
		}
		if maxRequests < 1 || maxRequests > maxReq || maxCostUSD <= 0 || maxCostUSD > maxCost {
			return nil, errors.New("M2 launcher: invalid production budget")
		}
	}
	if err := verifyRelayBinary(relayBinary, relayHash); err != nil {
		return nil, err
	}
	l, err := NewOfflineLauncher(r, effects, root, image, baselineLimits)
	if err != nil {
		return nil, err
	}
	l.journal = journal
	l.m2 = &m2Profile{
		mode: mode, gateway: gw, port: gatewayPort,
		relayBinary: relayBinary, relayHash: relayHash,
		maxRequests: maxRequests, maxCostUSD: maxCostUSD,
		harness: kind, budgetExplicit: explicit,
	}
	if mode == M2ModeMock && l.m2.maxRequests == 0 {
		l.m2.maxRequests = 5
	}
	return l, nil
}
