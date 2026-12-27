package offline

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/discovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/enginebridge"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// RemoteJournal is the guest-side PipelineJournal. It owns no SQLite handle;
// every method is a typed request to the host authority.
type RemoteJournal struct {
	client  *runtimeauthority.GuestClient
	guest   runtimeauthority.Guest
	mu      sync.Mutex
	effects map[string]int64
}

func NewRemoteJournal(client *runtimeauthority.GuestClient, guest runtimeauthority.Guest) (*RemoteJournal, error) {
	if client == nil {
		return nil, errors.New("offline remote journal: missing session")
	}
	return &RemoteJournal{client: client, guest: guest, effects: map[string]int64{}}, nil
}

func (j *RemoteJournal) call(ctx context.Context, method string, req, out any) error {
	if err := j.client.JournalCall(ctx, j.guest, method, req, out); err != nil {
		return fmt.Errorf("offline remote journal %s: %w", method, err)
	}
	return nil
}
func (j *RemoteJournal) Pending(ctx context.Context) ([]recovery.Intent, error) {
	var out []recovery.Intent
	return out, j.call(ctx, "pending", struct{}{}, &out)
}
func (j *RemoteJournal) History(ctx context.Context) ([]recovery.Intent, error) {
	var out []recovery.Intent
	return out, j.call(ctx, "history", struct{}{}, &out)
}
func (j *RemoteJournal) Effects(ctx context.Context, id string) ([]discovery.Effect, error) {
	var out []discovery.Effect
	return out, j.call(ctx, "effects", struct{ IntentID string }{id}, &out)
}
func (j *RemoteJournal) Result(ctx context.Context, id string) (discovery.Result, bool, error) {
	var out struct {
		Result discovery.Result
		Found  bool
	}
	if err := j.call(ctx, "result", struct{ IntentID string }{id}, &out); err != nil {
		return discovery.Result{}, false, err
	}
	return out.Result, out.Found, nil
}
func (j *RemoteJournal) Prepare(ctx context.Context, id, runID, workspace string) (recovery.Intent, error) {
	var out recovery.Intent
	err := j.call(ctx, "prepare", struct{ IntentID, RunID, Workspace string }{id, runID, workspace}, &out)
	return out, err
}
func (j *RemoteJournal) PrepareForAttempt(ctx context.Context, id, runID, workspace, attemptID string) (recovery.Intent, error) {
	var out recovery.Intent
	err := j.call(ctx, "prepare_attempt", struct{ IntentID, RunID, Workspace, AttemptID string }{id, runID, workspace, attemptID}, &out)
	return out, err
}
func (j *RemoteJournal) RecordCheckpoint(ctx context.Context, id string, rev int64, ref, commit string) (recovery.Intent, error) {
	var out recovery.Intent
	err := j.call(ctx, "checkpoint", struct {
		IntentID, Ref, Commit string
		Revision              int64
	}{id, ref, commit, rev}, &out)
	return out, err
}
func (j *RemoteJournal) Authorize(ctx context.Context, id string, rev int64) (recovery.Intent, error) {
	var out recovery.Intent
	if err := j.call(ctx, "authorize", struct {
		IntentID string
		Revision int64
	}{id, rev}, &out); err != nil {
		return recovery.Intent{}, err
	}
	return out, nil
}
func (j *RemoteJournal) ExpectEffect(ctx context.Context, id, kind, resource, expected string) error {
	var out struct{ Revision int64 }
	if err := j.call(ctx, "expect", struct{ IntentID, Kind, Resource, ExpectedIdentity string }{id, kind, resource, expected}, &out); err != nil {
		return err
	}
	j.mu.Lock()
	j.effects[effectKey(id, kind, resource)] = out.Revision
	j.mu.Unlock()
	return nil
}
func (j *RemoteJournal) ObserveEffect(ctx context.Context, id, kind, resource, identity string) error {
	key := effectKey(id, kind, resource)
	j.mu.Lock()
	rev, ok := j.effects[key]
	j.mu.Unlock()
	if !ok {
		// A lost ExpectEffect response leaves the host with a durable expected
		// row but this guest without the revision. Recover it from the ledger
		// instead of failing the effect forever; an observed row with the same
		// identity means the mutation already happened and is idempotent.
		effects, err := j.ListExecutionEffects(ctx, id)
		if err != nil {
			return err
		}
		for _, e := range effects {
			if e.Kind != kind || e.Resource != resource {
				continue
			}
			switch e.State {
			case "expected":
				rev, ok = e.Revision, true
			case "observed":
				if e.Identity != identity {
					return fmt.Errorf("offline remote journal: effect %s was observed with another identity", key)
				}
				return nil
			}
			if ok {
				break
			}
		}
	}
	if !ok {
		return fmt.Errorf("offline remote journal: effect %s has no authorization", key)
	}
	var out struct{ Revision int64 }
	if err := j.call(ctx, "observe", struct {
		IntentID, Kind, Resource, Identity string
		Revision                           int64
	}{id, kind, resource, identity, rev}, &out); err != nil {
		// Drop the cached revision: a retry must re-read the durable ledger,
		// which resolves both a lost response and an observed row.
		j.mu.Lock()
		delete(j.effects, key)
		j.mu.Unlock()
		return err
	}
	j.mu.Lock()
	delete(j.effects, key)
	j.mu.Unlock()
	return nil
}
func (j *RemoteJournal) Settle(ctx context.Context, i recovery.Intent, evidence string) error {
	effects, err := j.ListExecutionEffects(ctx, i.ID)
	if err != nil {
		return err
	}
	output, candidate := false, false
	for _, e := range effects {
		output = output || e.Kind == "output" && e.State == "observed"
		candidate = candidate || e.Kind == "candidate" && e.State == "observed"
	}
	outcome := "aborted"
	if output && candidate {
		outcome = "reconciled"
	}
	return j.SettleWithOutcome(ctx, i, outcome, evidence)
}
func (j *RemoteJournal) SettleWithOutcome(ctx context.Context, i recovery.Intent, outcome, evidence string) error {
	var out struct{ Revision int64 }
	return j.call(ctx, "settle", struct {
		IntentID          string
		Revision          int64
		Outcome, Evidence string
	}{i.ID, i.Revision, outcome, evidence}, &out)
}
func (j *RemoteJournal) ReadSettlement(ctx context.Context, id string) (enginebridge.Settlement, error) {
	var out enginebridge.Settlement
	err := j.call(ctx, "read_settlement", struct{ IntentID string }{id}, &out)
	return out, err
}
func (j *RemoteJournal) QuarantineEffect(ctx context.Context, id, code string) error {
	return j.call(ctx, "quarantine_effect", struct{ IntentID, Code string }{id, code}, nil)
}
func (j *RemoteJournal) AuditIdle(ctx context.Context, source string) error {
	return j.call(ctx, "audit_idle", struct{ Workspace string }{source}, nil)
}
func (j *RemoteJournal) GetExecutionIntent(ctx context.Context, id string) (storage.ExecutionIntent, error) {
	var out storage.ExecutionIntent
	return out, j.call(ctx, "get_intent", struct{ IntentID string }{id}, &out)
}
func (j *RemoteJournal) GetIntent(ctx context.Context, id string) (storage.ExecutionIntent, error) {
	return j.GetExecutionIntent(ctx, id)
}
func (j *RemoteJournal) ListExecutionEffects(ctx context.Context, id string) ([]storage.ExecutionEffect, error) {
	var out []storage.ExecutionEffect
	return out, j.call(ctx, "list_effects", struct{ IntentID string }{id}, &out)
}
func (j *RemoteJournal) BindExecutionResult(ctx context.Context, r storage.ExecutionResult) error {
	return j.call(ctx, "bind_result", struct{ Result storage.ExecutionResult }{r}, nil)
}
func (j *RemoteJournal) CompleteVerifiedExecutionResult(ctx context.Context, r storage.ExecutionResult, rev int64) error {
	return j.call(ctx, "complete_result", struct {
		Result   storage.ExecutionResult
		Revision int64
	}{r, rev}, nil)
}
func (j *RemoteJournal) QuarantineExecution(ctx context.Context, id, code string) (storage.ExecutionIncident, error) {
	var out storage.ExecutionIncident
	return out, j.call(ctx, "quarantine", struct{ IntentID, Code string }{id, code}, &out)
}
func (j *RemoteJournal) QuarantineDomain(ctx context.Context, key, code string) (storage.DomainIncident, error) {
	var out storage.DomainIncident
	return out, j.call(ctx, "quarantine_domain", struct{ Key, Code string }{key, code}, &out)
}
func (j *RemoteJournal) AbortedSettlement(ctx context.Context, id string) (string, bool, error) {
	var out struct {
		Evidence string
		Aborted  bool
	}
	if err := j.call(ctx, "aborted_settlement", struct{ IntentID string }{id}, &out); err != nil {
		return "", false, err
	}
	return out.Evidence, out.Aborted, nil
}
func (j *RemoteJournal) CandidateScope(ctx context.Context, id, runID string) ([]string, error) {
	var out []string
	return out, j.call(ctx, "candidate_scope", struct{ IntentID, RunID string }{id, runID}, &out)
}
func (j *RemoteJournal) VerifiedAttemptClaim(ctx context.Context, id, runID string) (bool, error) {
	var out bool
	return out, j.call(ctx, "verified_attempt", struct{ IntentID, RunID string }{id, runID}, &out)
}

// AuthorizedRoot asks the trusted host for the canonical root registered to a
// run, so cross-domain discovery never reuses the current guest /fence view for
// historical artifacts.
func (j *RemoteJournal) AuthorizedRoot(ctx context.Context, runID string) (string, error) {
	var out struct{ Root string }
	if err := j.call(ctx, "authorized_root", struct{ RunID string }{runID}, &out); err != nil {
		return "", err
	}
	return out.Root, nil
}

// VerifyHistorical asks the trusted host to re-read a historical intent's
// artifacts through its own authorized campaign root.
func (j *RemoteJournal) VerifyHistorical(ctx context.Context, intentID string) error {
	return j.call(ctx, "verify_historical", struct{ IntentID string }{intentID}, nil)
}
func (j *RemoteJournal) GatewayAuthorizationExists(ctx context.Context, id string) (bool, error) {
	var out bool
	return out, j.call(ctx, "gateway_exists", struct{ IntentID string }{id}, &out)
}

func effectKey(intentID, kind, resource string) string {
	return intentID + "\x00" + kind + "\x00" + resource
}

func (j *RemoteJournal) ReworkResult(ctx context.Context, runID, intentID string) (storage.ExecutionResult, error) {
	var out storage.ExecutionResult
	err := j.call(ctx, "rework_result", struct{ RunID, IntentID string }{runID, intentID}, &out)
	return out, err
}
