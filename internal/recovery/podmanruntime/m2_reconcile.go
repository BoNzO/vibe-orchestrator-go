package podmanruntime

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// M2 resume reconciliation (P0.2b).
//
// m2Reconcile auto-reconciles an interrupted M2 attempt inside offline
// resume/recover-result. It is idempotent, performs no auto-replay, never
// unlocks admission from an empty inventory, a timeout or a restart, and
// never unblocks on ambiguity: ambiguous states stay in persistent
// quarantine (ADR 0026), determinable states get a verified stop, a grant
// revocation, an attested removal, audit transitions and a coherent
// abort/recover outcome.
//
// Ledger discipline: durable effect, grant and incident state is read from
// the launcher journal (l.db, the same store l.effects writes to);
// quarantine is recorded through l.effects.QuarantineEffect; relay stop and
// removal go through runtime.mutate so they are journaled like the happy
// path. States are read first and only missing transitions are written, so
// rerunning a recorded verdict returns the same verdict without new effects.
//
// NOTE on Runtime.Stop: it only handles managed=1 workers and rejects the
// relay (managed=relay labels). The exited-relay stop below is therefore the
// finishM2 verified stop (mutate relay-stop plus a confirmed-inactive
// re-inspect), not Runtime.Stop. The happy-path stop still belongs to
// finishM2; recovery never stops a live relay.

// M2 reconcile verdicts. The recovered-*, retained-* and no-m2-effects
// verdicts let the resume pipeline continue on its existing path; the
// quarantined-* verdicts stop it after the persistent quarantine has been
// recorded, leaving the intent unsettled so admission stays blocked and a
// later resume reruns the same reconciliation.
const (
	m2VerdictRelayRemoved        = "recovered-relay-removed"
	m2VerdictRelayStoppedRemoved = "recovered-relay-stopped-removed"
	m2VerdictGrantRevoked        = "recovered-grant-revoked"
	m2VerdictNetworkRetained     = "retained-network"
	m2VerdictNoM2Effects         = "no-m2-effects"
	m2VerdictRelayRunning        = "quarantined-relay-running"
	m2VerdictWorkerRunning       = "quarantined-worker-running"
	m2VerdictGrantUncertain      = "quarantined-grant-uncertain"
	m2VerdictRuntimeUnacked      = "quarantined-runtime-unacked"
	m2VerdictRelayUncertain      = "quarantined-relay-uncertain"
)

// Persistent quarantine codes for ambiguous M2 resume states.
const (
	m2CodeRelayRunning   = "m2_relay_running"
	m2CodeWorkerRunning  = "m2_worker_running"
	m2CodeGrantUncertain = "m2_grant_uncertain"
	m2CodeRuntimeUnacked = "m2_runtime_unacked"
	m2CodeRelayUncertain = "m2_relay_uncertain"
)

// M2Reconcile is the cross-package entry point for offline resume: it runs
// the unexported reconcile so the offline pipeline can auto-reconcile M2
// resources before its existing abort-or-recover path.
func (l *OfflineLauncher) M2Reconcile(ctx context.Context, i recovery.Intent) (string, error) {
	return l.m2Reconcile(ctx, i)
}

func (l *OfflineLauncher) m2Reconcile(ctx context.Context, i recovery.Intent) (string, error) {
	recovery.Transition(ctx, "before.m2.reconcile")
	defer recovery.Transition(ctx, "after.m2.reconcile")
	if l == nil || l.runtime == nil || l.effects == nil || l.m2 == nil || l.db == nil {
		return "", errors.New("M2 reconcile: unavailable")
	}
	if i.ID == "" || i.RunID == "" || i.Workspace == "" {
		return "", errors.New("M2 reconcile: invalid intent identity")
	}
	effects, err := l.db.ListExecutionEffects(ctx, i.ID)
	if err != nil {
		return "", err
	}
	network, relayName := m2Names(i.ID)
	var (
		networkObserved, relayObserved bool
		networkIdentity, relayIdentity string
		unacked                        bool
	)
	for _, e := range effects {
		if e.Kind != "runtime" && e.Kind != "network" && e.Kind != "relay" {
			continue
		}
		if e.State == "expected" {
			// A launched mutation without an observed identity may have
			// completed remotely. Nothing below may assume otherwise.
			unacked = true
			continue
		}
		if e.State != "observed" {
			continue
		}
		switch e.Resource {
		case "network:" + network:
			networkObserved = true
			networkIdentity = e.Identity
		case "relay:" + relayName:
			relayObserved = true
			relayIdentity = e.Identity
		}
	}
	observed := func(resource string) bool {
		for _, e := range effects {
			if e.Kind == "runtime" && e.Resource == resource && e.State == "observed" {
				return true
			}
		}
		return false
	}
	// Unacknowledged mutations first: no state below is trustworthy.
	if unacked {
		return l.m2quarantineContained(ctx, i, m2CodeRuntimeUnacked, m2VerdictRuntimeUnacked)
	}
	// A live or uncertain worker for this intent blocks everything. The
	// scan must complete before any decision: an unknown container
	// quarantines at scan level and m2quarantine is only reached with a
	// known state, so fail-closed is never skipped on a partial result.
	scan, err := l.m2scan(ctx, i)
	if err != nil {
		return "", err
	}
	if scan.workerActive {
		return l.m2quarantineContained(ctx, i, m2CodeWorkerRunning, m2VerdictWorkerRunning)
	}
	// The network is never removed here; finishM2 owns removal on the happy
	// path. A missing network is inert, so only a valid attested network is
	// retained. An ID mismatch means the named network was replaced.
	networkValid := false
	if networkObserved {
		recovery.Transition(ctx, "before.m2.network.reconcile")
		liveID, nerr := l.inspectM2Network(ctx, network)
		recovery.Transition(ctx, "after.m2.network.reconcile")
		if nerr != nil {
			return "", nerr
		}
		if liveID != networkIdentity {
			return l.m2quarantineContained(ctx, i, m2CodeRuntimeUnacked, m2VerdictRuntimeUnacked)
		}
		networkValid = true
	}
	if relayObserved {
		if !fullID.MatchString(relayIdentity) {
			return l.m2quarantineContained(ctx, i, m2CodeRelayUncertain, m2VerdictRelayUncertain)
		}
		if observed("relay-remove:" + relayIdentity) {
			// A prior run already removed the relay. A container with the
			// same or another identity must not have reappeared.
			if len(scan.relayIDs) != 0 {
				return l.m2quarantineContained(ctx, i, m2CodeRelayUncertain, m2VerdictRelayUncertain)
			}
			return l.m2finishGrant(ctx, i, networkObserved, networkValid, remoteRelayBranch(observed("relay-stop:"+relayIdentity)))
		}
		if len(scan.relayIDs) != 1 || scan.relayIDs[0] != relayIdentity {
			// Absent, duplicated or identity-mismatched relay without our
			// removal record: unattributed and ambiguous.
			return l.m2quarantineContained(ctx, i, m2CodeRelayUncertain, m2VerdictRelayUncertain)
		}
		c, err := l.runtime.inspect(ctx, relayIdentity)
		if err != nil {
			return "", err
		}
		if err := l.verifyM2Relay(ctx, relayIdentity, i, network); err != nil {
			return l.m2quarantineContained(ctx, i, m2CodeRelayUncertain, m2VerdictRelayUncertain)
		}
		active, err := c.active()
		if err != nil {
			return l.m2quarantineContained(ctx, i, m2CodeRelayUncertain, m2VerdictRelayUncertain)
		}
		if active || l.verifyM2RelayRunning(ctx, relayIdentity) == nil {
			// A live relay may still serve worker requests: never stop it
			// from uncertain recovery. The happy-path stop belongs to
			// finishM2 only.
			return l.m2quarantineContained(ctx, i, m2CodeRelayRunning, m2VerdictRelayRunning)
		}
		switch c.State.Status {
		case "created", "configured":
			if err := l.m2revokeGrant(ctx, i); err != nil {
				return l.m2revokeOutcome(ctx, i, err)
			}
			if err := l.m2removeRelay(ctx, i, relayIdentity); err != nil {
				return "", err
			}
			return l.m2finishGrant(ctx, i, networkObserved, networkValid, m2VerdictRelayRemoved)
		case "exited", "stopped":
			if err := l.m2stopRelay(ctx, i, relayIdentity, observed("relay-stop:"+relayIdentity)); err != nil {
				return "", err
			}
			if err := l.m2revokeGrant(ctx, i); err != nil {
				return l.m2revokeOutcome(ctx, i, err)
			}
			if err := l.m2removeRelay(ctx, i, relayIdentity); err != nil {
				return "", err
			}
			return l.m2finishGrant(ctx, i, networkObserved, networkValid, m2VerdictRelayStoppedRemoved)
		default:
			return l.m2quarantineContained(ctx, i, m2CodeRelayUncertain, m2VerdictRelayUncertain)
		}
	}
	// No relay work is needed: revoke a clean grant, then compose the verdict
	// from the retained network or the grant alone.
	if err := l.m2revokeGrant(ctx, i); err != nil {
		return l.m2revokeOutcome(ctx, i, err)
	}
	return l.m2finishGrant(ctx, i, networkObserved, networkValid, "")
}

// remoteRelayBranch recovers the verdict branch after a restart between a
// prior stop and removal: only missing transitions are rewritten.
func remoteRelayBranch(stopped bool) string {
	if stopped {
		return m2VerdictRelayStoppedRemoved
	}
	return m2VerdictRelayRemoved
}

// m2grant reads the durable grant state and its pending requests.
func (l *OfflineLauncher) m2grant(ctx context.Context, intentID string) (hasGrant bool, state string, pending int, err error) {
	if err := l.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM gateway_authorizations WHERE intent_id=?)`, intentID).Scan(&hasGrant); err != nil {
		return false, "", 0, err
	}
	if hasGrant {
		if err := l.db.QueryRowContext(ctx, `SELECT state FROM gateway_authorizations WHERE intent_id=?`, intentID).Scan(&state); err != nil {
			return false, "", 0, err
		}
	}
	if err := l.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM gateway_requests WHERE intent_id=? AND state IN ('expected','uncertain')`, intentID).Scan(&pending); err != nil {
		return false, "", 0, err
	}
	return hasGrant, state, pending, nil
}

// m2scan inventories the dedicated domain like Runtime.Inventory but stays
// usable with a relay present: relays for this intent are collected for the
// relay block, unknown containers fail closed, and only this intent's live
// managed workers report active.
type m2Scan struct {
	workerActive bool
	relayIDs     []string
}

func (l *OfflineLauncher) m2scan(ctx context.Context, i recovery.Intent) (m2Scan, error) {
	var s m2Scan
	if err := l.runtime.requireRootless(ctx); err != nil {
		return s, err
	}
	raw, err := l.runtime.command(ctx, "ps", "--all", "--quiet", "--no-trunc", "--sync")
	if err != nil {
		return s, err
	}
	seen := make(map[string]bool)
	for _, id := range strings.Fields(string(raw)) {
		if seen[id] {
			return s, errors.New("M2 reconcile: duplicate container")
		}
		seen[id] = true
		c, err := l.runtime.inspect(ctx, id)
		if err != nil {
			return s, err
		}
		w, werr := c.worker()
		if werr != nil {
			if c.Config.Labels["io.vibe.managed"] != "relay" || c.Config.Labels["io.vibe.intent"] != i.ID {
				return s, errors.New("M2 reconcile: unknown container")
			}
			s.relayIDs = append(s.relayIDs, id)
			continue
		}
		if w.IntentID != i.ID {
			continue
		}
		active, err := c.active()
		if err != nil || active {
			// An uncertain worker may still be live: fail closed as active.
			s.workerActive = true
		}
	}
	return s, nil
}

// m2stopRelay performs the finishM2 verified stop for an exited relay,
// skipping only an already observed stop. A successful stop is followed by
// a confirmed-inactive re-inspect; anything else fails closed.
func (l *OfflineLauncher) m2stopRelay(ctx context.Context, i recovery.Intent, relayID string, stopObserved bool) error {
	if stopObserved {
		return nil
	}
	w := recovery.Worker{ID: relayID, IntentID: i.ID, RunID: i.RunID, Workspace: i.Workspace}
	if _, err := l.runtime.mutate(ctx, w, "relay-stop", "stop", "--time=3", relayID); err != nil {
		return err
	}
	c, err := l.runtime.inspect(ctx, relayID)
	if err != nil {
		return err
	}
	active, err := c.active()
	if err != nil || active {
		return errors.New("M2 reconcile: relay still active")
	}
	return nil
}

// m2revokeGrant revokes a clean grant: active, with zero pending requests.
// A nil return means no revocation was needed (no grant or already revoked);
// errGrantPending means the grant must stay untouched in quarantine.
var errGrantPending = errors.New("M2 reconcile: grant has pending requests")

func (l *OfflineLauncher) m2revokeGrant(ctx context.Context, i recovery.Intent) error {
	hasGrant, state, pending, err := l.m2grant(ctx, i.ID)
	if err != nil {
		return err
	}
	if !hasGrant || state == "revoked" {
		return nil
	}
	if state == "uncertain" || pending != 0 {
		return errGrantPending
	}
	if l.m2.gateway != nil {
		if _, serr := l.m2.gateway.Summary(i.ID); serr != nil && errors.Is(serr, storage.ErrGatewayUncertain) {
			return errGrantPending
		}
	}
	recovery.Transition(ctx, "before.m2.revoke")
	revErr := l.db.RevokeGateway(ctx, i.ID)
	recovery.Transition(ctx, "after.m2.revoke")
	if revErr != nil {
		if errors.Is(revErr, storage.ErrGatewayUncertain) {
			return errGrantPending
		}
		if errors.Is(revErr, storage.ErrGatewayConflict) {
			_, state, _, err := l.m2grant(ctx, i.ID)
			if err != nil {
				return err
			}
			if state == "revoked" {
				return nil
			}
			return errGrantPending
		}
		return revErr
	}
	return nil
}

// m2revokeOutcome maps a revocation failure to its quarantine verdict.
func (l *OfflineLauncher) m2revokeOutcome(ctx context.Context, i recovery.Intent, err error) (string, error) {
	if errors.Is(err, errGrantPending) {
		return l.m2quarantine(ctx, i.ID, m2CodeGrantUncertain, m2VerdictGrantUncertain)
	}
	return "", err
}

// m2removeRelay removes the attested relay. Callers verify attestation and
// inactivity first; the removal itself is journaled through runtime.mutate.
func (l *OfflineLauncher) m2removeRelay(ctx context.Context, i recovery.Intent, relayID string) error {
	w := recovery.Worker{ID: relayID, IntentID: i.ID, RunID: i.RunID, Workspace: i.Workspace}
	_, err := l.runtime.mutate(ctx, w, "relay-remove", "rm", relayID)
	return err
}

// m2finishGrant composes the final verdict once relay work is done (or was
// never needed). A revoked grant is reported as a suffix, and the suffix is
// stable across retries because it derives from the final durable state.
func (l *OfflineLauncher) m2finishGrant(ctx context.Context, i recovery.Intent, networkObserved, networkValid bool, relayBase string) (string, error) {
	hasGrant, state, _, err := l.m2grant(ctx, i.ID)
	if err != nil {
		return "", err
	}
	revoked := hasGrant && state == "revoked"
	base := relayBase
	switch {
	case base != "":
	case networkObserved && networkValid:
		base = m2VerdictNetworkRetained
	case revoked:
		base = m2VerdictGrantRevoked
	default:
		base = m2VerdictNoM2Effects
	}
	if revoked && (strings.HasPrefix(base, "recovered-relay") || base == m2VerdictNetworkRetained) {
		base += "-grant-revoked"
	}
	return base, nil
}

// m2containGrant makes an active M2 grant unusable on an ambiguous resume.
// The transition to "uncertain" is the honest record: the token stops
// authorizing new work while acknowledging that a request may already have
// been served. A grant already revoked or uncertain is left untouched, so a
// rerun stays idempotent.
func (l *OfflineLauncher) m2containGrant(ctx context.Context, i recovery.Intent) error {
	hasGrant, state, _, err := l.m2grant(ctx, i.ID)
	if err != nil {
		return err
	}
	if !hasGrant || state != "active" {
		return nil
	}
	recovery.Transition(ctx, "before.m2.revoke")
	revErr := l.db.RevokeGatewayActive(ctx, i.ID)
	recovery.Transition(ctx, "after.m2.revoke")
	if revErr == nil || errors.Is(revErr, storage.ErrGatewayUncertain) {
		return nil
	}
	return revErr
}

// m2quarantineContained persists an ambiguous quarantine and contains the
// grant before returning. Containment is what turns "ambiguous" into an
// actual block: without it a still-live relay or worker keeps an active
// token and can open new requests.
func (l *OfflineLauncher) m2quarantineContained(ctx context.Context, i recovery.Intent, code, verdict string) (string, error) {
	if err := l.m2containGrant(ctx, i); err != nil {
		return "", err
	}
	return l.m2quarantine(ctx, i.ID, code, verdict)
}

// m2quarantine records the persistent quarantine for an ambiguous state,
// writing only a missing transition: reruns return the same verdict without
// new effects. A different open incident conflicts instead of overwriting.
func (l *OfflineLauncher) m2quarantine(ctx context.Context, intentID, code, verdict string) (string, error) {
	var existing string
	err := l.db.QueryRowContext(ctx, `SELECT code FROM execution_incidents WHERE intent_id=? AND status='open'`, intentID).Scan(&existing)
	switch {
	case err == nil:
		if existing == code {
			return verdict, nil
		}
		return "", errors.New("M2 reconcile: conflicting quarantine")
	case errors.Is(err, sql.ErrNoRows):
		if err := l.effects.QuarantineEffect(ctx, intentID, code); err != nil {
			return "", err
		}
		return verdict, nil
	default:
		return "", err
	}
}
