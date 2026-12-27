package runtimeauthority

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/discovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/enginebridge"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

type HostJournal interface {
	Pending(context.Context) ([]recovery.Intent, error)
	History(context.Context) ([]recovery.Intent, error)
	Effects(context.Context, string) ([]discovery.Effect, error)
	Result(context.Context, string) (discovery.Result, bool, error)
	Prepare(context.Context, string, string, string) (recovery.Intent, error)
	PrepareForAttempt(context.Context, string, string, string, string) (recovery.Intent, error)
	RecordCheckpoint(context.Context, string, int64, string, string) (recovery.Intent, error)
	AuthorizeAdmission(context.Context, string, int64) (int64, error)
	ExpectEffect(context.Context, string, string, string, string) (int64, error)
	ObserveEffect(context.Context, string, string, string, int64, string) (int64, error)
	Settle(context.Context, string, int64, string, string) (int64, error)
	ReadSettlement(context.Context, string) (enginebridge.Settlement, error)
	QuarantineEffect(context.Context, string, string) error
	AuditIdle(context.Context, string) error
	GetExecutionIntent(context.Context, string) (storage.ExecutionIntent, error)
	ListExecutionEffects(context.Context, string) ([]storage.ExecutionEffect, error)
	BindExecutionResult(context.Context, storage.ExecutionResult) error
	CompleteVerifiedExecutionResult(context.Context, storage.ExecutionResult, int64) error
	QuarantineExecution(context.Context, string, string) (storage.ExecutionIncident, error)
	QuarantineDomain(context.Context, string, string) (storage.DomainIncident, error)
	GatewayAuthorizationExists(context.Context, string) (bool, error)
	AbortedSettlement(context.Context, string) (string, bool, error)
	ReworkResult(context.Context, string, string) (storage.ExecutionResult, error)
	CandidateScope(context.Context, string, string) ([]string, error)
	VerifiedAttemptClaim(context.Context, string, string) (bool, error)
	AuthorizedRoot(context.Context, string) (string, error)
	VerifyHistorical(context.Context, string) error
}

var _ HostJournal = (*StorageJournal)(nil)

// HostLoopHandler serves the controller loop-command surface on the host. It is
// invoked only inside the existing AuthorizeGuest/journal binding: a loop call
// never bypasses the guest validation that protects every other journal
// operation.
type HostLoopHandler interface {
	HandleLoopCommand(ctx context.Context, method string, payload json.RawMessage) (any, error)
}

// loopCommandHandler exposes the optional handler installed with
// StorageJournal.WithLoopCommandHandler.
type loopCommandHandler interface {
	LoopCommandHandler() HostLoopHandler
}

func (j *StorageJournal) local() sqlitejournal.Journal { return sqlitejournal.Journal{DB: j.db} }
func (j *StorageJournal) Pending(ctx context.Context) ([]recovery.Intent, error) {
	return j.local().Pending(ctx)
}
func (j *StorageJournal) History(ctx context.Context) ([]recovery.Intent, error) {
	return j.local().History(ctx)
}
func (j *StorageJournal) Effects(ctx context.Context, id string) ([]discovery.Effect, error) {
	return j.local().Effects(ctx, id)
}
func (j *StorageJournal) Result(ctx context.Context, id string) (discovery.Result, bool, error) {
	return j.local().Result(ctx, id)
}
func (j *StorageJournal) Prepare(ctx context.Context, id, runID, workspace string) (recovery.Intent, error) {
	return j.local().Prepare(ctx, id, runID, workspace)
}
func (j *StorageJournal) PrepareForAttempt(ctx context.Context, id, runID, workspace, attemptID string) (recovery.Intent, error) {
	return j.local().PrepareForAttempt(ctx, id, runID, workspace, attemptID)
}
func (j *StorageJournal) RecordCheckpoint(ctx context.Context, id string, rev int64, ref, commit string) (recovery.Intent, error) {
	return j.local().RecordCheckpoint(ctx, id, rev, ref, commit)
}
func (j *StorageJournal) ReadSettlement(ctx context.Context, id string) (enginebridge.Settlement, error) {
	return j.local().ReadSettlement(ctx, id)
}
func (j *StorageJournal) QuarantineEffect(ctx context.Context, id, code string) error {
	return j.local().QuarantineEffect(ctx, id, code)
}
func (j *StorageJournal) AuditIdle(ctx context.Context, source string) error {
	if j.resourcePath != nil {
		mapped, err := j.resourcePath(source)
		if err != nil {
			return err
		}
		source = mapped
	}
	if j.auditIdle == nil {
		return j.local().AuditIdle(ctx, source)
	}
	return j.auditIdle(ctx, source)
}
func (j *StorageJournal) GetExecutionIntent(ctx context.Context, id string) (storage.ExecutionIntent, error) {
	return j.db.GetExecutionIntent(ctx, id)
}
func (j *StorageJournal) ListExecutionEffects(ctx context.Context, id string) ([]storage.ExecutionEffect, error) {
	return j.db.ListExecutionEffects(ctx, id)
}
func (j *StorageJournal) BindExecutionResult(ctx context.Context, r storage.ExecutionResult) error {
	if err := j.verifyResultLedger(ctx, r); err != nil {
		return err
	}
	return j.db.BindExecutionResult(ctx, r)
}
func (j *StorageJournal) CompleteVerifiedExecutionResult(ctx context.Context, r storage.ExecutionResult, rev int64) error {
	if err := j.verifyResultLedger(ctx, r); err != nil {
		return err
	}
	return j.db.CompleteVerifiedExecutionResult(ctx, r, rev)
}

func (j *StorageJournal) verifyResultLedger(ctx context.Context, r storage.ExecutionResult) error {
	i, err := j.db.GetExecutionIntent(ctx, r.IntentID)
	if err != nil {
		return err
	}
	if i.Phase != "settled" || (i.Outcome != "reconciled" && i.Outcome != "completed") || i.Evidence != r.Evidence {
		return ErrSettlement
	}
	effects, err := j.db.ListExecutionEffects(ctx, r.IntentID)
	if err != nil {
		return err
	}
	candidate, output := false, false
	for _, e := range effects {
		if e.Kind == "candidate" && e.State == "observed" && e.Resource == r.CandidateRef && e.Identity == r.CandidateCommit {
			candidate = true
		}
		if e.Kind == "output" && e.State == "observed" && e.Identity == r.OutputHash {
			output = true
		}
	}
	if !candidate || !output {
		return fmt.Errorf("%w: result is not bound to observed ledger", ErrSettlement)
	}
	return nil
}
func (j *StorageJournal) QuarantineExecution(ctx context.Context, id, code string) (storage.ExecutionIncident, error) {
	return j.db.QuarantineExecution(ctx, id, code)
}
func (j *StorageJournal) QuarantineDomain(ctx context.Context, key, code string) (storage.DomainIncident, error) {
	return j.db.QuarantineDomain(ctx, key, code)
}
func (j *StorageJournal) AbortedSettlement(ctx context.Context, id string) (string, bool, error) {
	return j.local().AbortedSettlement(ctx, id)
}
func (j *StorageJournal) ReworkResult(ctx context.Context, runID, intentID string) (storage.ExecutionResult, error) {
	return j.local().ReworkResult(ctx, runID, intentID)
}
func (j *StorageJournal) CandidateScope(ctx context.Context, id, runID string) ([]string, error) {
	return j.local().CandidateScope(ctx, id, runID)
}
func (j *StorageJournal) VerifiedAttemptClaim(ctx context.Context, id, runID string) (bool, error) {
	return j.local().VerifiedAttemptClaim(ctx, id, runID)
}

// AuthorizedRoot exposes only the root registry bound to the trusted verifier.
// It never reads a caller-supplied path and fails closed without that binding.
func (j *StorageJournal) AuthorizedRoot(_ context.Context, runID string) (string, error) {
	if j == nil || j.verifier == nil || runID == "" {
		return "", fmt.Errorf("%w: run root authority unavailable", ErrUnauthorized)
	}
	authority, ok := j.verifier.(interface {
		AuthorizedRoot(string) (string, error)
	})
	if !ok {
		return "", fmt.Errorf("%w: run root authority unavailable", ErrUnauthorized)
	}
	return authority.AuthorizedRoot(runID)
}

// VerifyHistorical delegates to the trusted verifier for physical checks
// through the historical run's authorized root.
func (j *StorageJournal) VerifyHistorical(ctx context.Context, intentID string) error {
	if j == nil || j.verifier == nil || intentID == "" {
		return fmt.Errorf("%w: historical verifier unavailable", ErrUnauthorized)
	}
	authority, ok := j.verifier.(interface {
		VerifyHistorical(context.Context, string) error
	})
	if !ok {
		return fmt.Errorf("%w: historical verifier unavailable", ErrUnauthorized)
	}
	return authority.VerifyHistorical(ctx, intentID)
}
func (j *StorageJournal) GatewayAuthorizationExists(ctx context.Context, id string) (bool, error) {
	var exists bool
	err := j.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM gateway_authorizations WHERE intent_id=?)`, id).Scan(&exists)
	return exists, err
}

// WithAuditIdle lets the host compose the existing discovery audit adapter.
func (j *StorageJournal) WithAuditIdle(fn func(context.Context, string) error) *StorageJournal {
	j.auditIdle = fn
	return j
}

// WithLoopCommandHandler installs the optional controller loop surface. Loop
// methods are dispatched under the same AuthorizeGuest/journal binding as every
// other journal method; an unset handler fails closed.
func (j *StorageJournal) WithLoopCommandHandler(handler HostLoopHandler) *StorageJournal {
	j.loopHandler = handler
	return j
}

// LoopCommandHandler exposes the installed loop handler to the journal
// dispatcher.
func (j *StorageJournal) LoopCommandHandler() HostLoopHandler { return j.loopHandler }

// dispatchJournalCall decodes a whitelisted typed payload and returns its
// response. It runs under the caller's AuthorizeGuest guard.
func dispatchJournalCall(ctx context.Context, j HostJournal, method string, payload json.RawMessage) (any, error) {
	if strings.HasPrefix(method, "loop_") {
		provider, ok := j.(loopCommandHandler)
		if !ok || provider.LoopCommandHandler() == nil {
			return nil, fmt.Errorf("%w: loop command handler is not configured", ErrProtocol)
		}
		return provider.LoopCommandHandler().HandleLoopCommand(ctx, method, payload)
	}
	if strings.HasPrefix(method, "m2_") {
		provider, ok := j.(m2CommandHandler)
		if !ok || provider.M2CommandHandler() == nil {
			return nil, &M2Error{Code: m2CodeUnavailable, Err: fmt.Errorf("%w: m2 command handler is not configured", ErrProtocol)}
		}
		return provider.M2CommandHandler().HandleM2Command(ctx, method, payload)
	}
	switch method {
	case "pending":
		var r struct{}
		if len(payload) > 0 {
			if err := decodeStrict(payload, &r); err != nil {
				return nil, err
			}
		}
		return j.Pending(ctx)
	case "history":
		return j.History(ctx)
	case "effects":
		var r struct{ IntentID string }
		if err := decodeStrict(payload, &r); err != nil {
			return nil, err
		}
		return j.Effects(ctx, r.IntentID)
	case "result":
		var r struct{ IntentID string }
		if err := decodeStrict(payload, &r); err != nil {
			return nil, err
		}
		result, found, err := j.Result(ctx, r.IntentID)
		return resultResponse{Result: result, Found: found}, err
	case "prepare":
		var r preparePayload
		if err := decodeStrict(payload, &r); err != nil {
			return nil, err
		}
		return j.Prepare(ctx, r.IntentID, r.RunID, r.Workspace)
	case "prepare_attempt":
		var r prepareAttemptPayload
		if err := decodeStrict(payload, &r); err != nil {
			return nil, err
		}
		return j.PrepareForAttempt(ctx, r.IntentID, r.RunID, r.Workspace, r.AttemptID)
	case "checkpoint":
		var r checkpointPayload
		if err := decodeStrict(payload, &r); err != nil {
			return nil, err
		}
		return j.RecordCheckpoint(ctx, r.IntentID, r.Revision, r.Ref, r.Commit)
	case "authorize":
		var r revisionPayload
		if err := decodeStrict(payload, &r); err != nil {
			return nil, err
		}
		if _, err := j.AuthorizeAdmission(ctx, r.IntentID, r.Revision); err != nil {
			return nil, err
		}
		i, err := j.GetExecutionIntent(ctx, r.IntentID)
		if err != nil {
			return nil, err
		}
		return intentProjection(i), nil
	case "expect":
		var r effectPayload
		if err := decodeStrict(payload, &r); err != nil {
			return nil, err
		}
		rev, err := j.ExpectEffect(ctx, r.IntentID, r.Kind, r.Resource, r.ExpectedIdentity)
		return struct{ Revision int64 }{rev}, err
	case "observe":
		var r observePayload
		if err := decodeStrict(payload, &r); err != nil {
			return nil, err
		}
		rev, err := j.ObserveEffect(ctx, r.IntentID, r.Kind, r.Resource, r.Revision, r.Identity)
		return struct{ Revision int64 }{rev}, err
	case "settle":
		var r settlePayload
		if err := decodeStrict(payload, &r); err != nil {
			return nil, err
		}
		rev, err := j.Settle(ctx, r.IntentID, r.Revision, r.Outcome, r.Evidence)
		return struct{ Revision int64 }{rev}, err
	case "read_settlement":
		var r intentPayload
		if err := decodeStrict(payload, &r); err != nil {
			return nil, err
		}
		return j.ReadSettlement(ctx, r.IntentID)
	case "quarantine_effect":
		var r quarantinePayload
		if err := decodeStrict(payload, &r); err != nil {
			return nil, err
		}
		return nil, j.QuarantineEffect(ctx, r.IntentID, r.Code)
	case "quarantine":
		var r quarantinePayload
		if err := decodeStrict(payload, &r); err != nil {
			return nil, err
		}
		return j.QuarantineExecution(ctx, r.IntentID, r.Code)
	case "quarantine_domain":
		var r quarantineDomainPayload
		if err := decodeStrict(payload, &r); err != nil {
			return nil, err
		}
		return j.QuarantineDomain(ctx, r.Key, r.Code)
	case "audit_idle":
		var r workspacePayload
		if err := decodeStrict(payload, &r); err != nil {
			return nil, err
		}
		return nil, j.AuditIdle(ctx, r.Workspace)
	case "get_intent":
		var r intentPayload
		if err := decodeStrict(payload, &r); err != nil {
			return nil, err
		}
		return j.GetExecutionIntent(ctx, r.IntentID)
	case "list_effects":
		var r intentPayload
		if err := decodeStrict(payload, &r); err != nil {
			return nil, err
		}
		return j.ListExecutionEffects(ctx, r.IntentID)
	case "bind_result":
		var r resultPayload
		if err := decodeStrict(payload, &r); err != nil {
			return nil, err
		}
		return nil, j.BindExecutionResult(ctx, r.Result)
	case "complete_result":
		var r completePayload
		if err := decodeStrict(payload, &r); err != nil {
			return nil, err
		}
		return nil, j.CompleteVerifiedExecutionResult(ctx, r.Result, r.Revision)
	case "aborted_settlement":
		var r intentPayload
		if err := decodeStrict(payload, &r); err != nil {
			return nil, err
		}
		evidence, aborted, err := j.AbortedSettlement(ctx, r.IntentID)
		return struct {
			Evidence string
			Aborted  bool
		}{evidence, aborted}, err
	case "rework_result":
		var r struct{ RunID, IntentID string }
		if err := decodeStrict(payload, &r); err != nil {
			return nil, err
		}
		return j.ReworkResult(ctx, r.RunID, r.IntentID)
	case "candidate_scope":
		var r struct{ IntentID, RunID string }
		if err := decodeStrict(payload, &r); err != nil {
			return nil, err
		}
		return j.CandidateScope(ctx, r.IntentID, r.RunID)
	case "verified_attempt":
		var r struct{ IntentID, RunID string }
		if err := decodeStrict(payload, &r); err != nil {
			return nil, err
		}
		return j.VerifiedAttemptClaim(ctx, r.IntentID, r.RunID)
	case "authorized_root":
		var r struct{ RunID string }
		if err := decodeStrict(payload, &r); err != nil {
			return nil, err
		}
		root, err := j.AuthorizedRoot(ctx, r.RunID)
		return struct{ Root string }{root}, err
	case "verify_historical":
		var r struct{ IntentID string }
		if err := decodeStrict(payload, &r); err != nil {
			return nil, err
		}
		return nil, j.VerifyHistorical(ctx, r.IntentID)
	case "gateway_exists":
		var r intentPayload
		if err := decodeStrict(payload, &r); err != nil {
			return nil, err
		}
		return j.GatewayAuthorizationExists(ctx, r.IntentID)
	default:
		return nil, fmt.Errorf("%w: unknown journal method %q", ErrProtocol, method)
	}
}

func intentProjection(i storage.ExecutionIntent) recovery.Intent {
	return recovery.Intent{ID: i.ID, RunID: i.RunID, Workspace: i.Workspace, Phase: i.Phase, Revision: i.Revision, CheckpointRef: i.CheckpointRef, CheckpointCommit: i.CheckpointCommit}
}

type preparePayload struct{ IntentID, RunID, Workspace string }
type prepareAttemptPayload struct{ IntentID, RunID, Workspace, AttemptID string }
type checkpointPayload struct {
	IntentID, Ref, Commit string
	Revision              int64
}
type revisionPayload struct {
	IntentID string
	Revision int64
}
type effectPayload struct{ IntentID, Kind, Resource, ExpectedIdentity string }
type observePayload struct {
	IntentID, Kind, Resource, Identity string
	Revision                           int64
}
type settlePayload struct {
	IntentID          string
	Revision          int64
	Outcome, Evidence string
}
type intentPayload struct{ IntentID string }
type workspacePayload struct{ Workspace string }
type quarantinePayload struct{ IntentID, Code string }
type quarantineDomainPayload struct{ Key, Code string }
type resultPayload struct{ Result storage.ExecutionResult }
type completePayload struct {
	Result   storage.ExecutionResult
	Revision int64
}

type resultResponse struct {
	Result discovery.Result
	Found  bool
}
