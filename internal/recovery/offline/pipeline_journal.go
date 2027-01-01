package offline

import (
	"context"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/discovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/enginebridge"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// PipelineJournal is the typed journal boundary used by the offline pipeline.
// It exposes no SQL, database handle or arbitrary path. The local adapter
// wraps SQLite; the remote adapter carries these calls over the host session.
type PipelineJournal interface {
	enginebridge.Journal
	discovery.Journal

	PrepareForAttempt(context.Context, string, string, string, string) (recovery.Intent, error)
	GetIntent(context.Context, string) (storage.ExecutionIntent, error)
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
	SettleWithOutcome(context.Context, recovery.Intent, string, string) error
}

type localPipelineJournal struct {
	sqlitejournal.Journal
	db    *storage.DB
	audit func(context.Context, string) error
}

func newLocalPipelineJournal(db *storage.DB, audit func(context.Context, string) error) *localPipelineJournal {
	return &localPipelineJournal{Journal: sqlitejournal.Journal{DB: db}, db: db, audit: audit}
}

func (j *localPipelineJournal) AuditIdle(ctx context.Context, source string) error {
	if j.audit == nil {
		return j.Journal.AuditIdle(ctx, source)
	}
	return j.audit(ctx, source)
}
func (j *localPipelineJournal) SettleWithOutcome(ctx context.Context, i recovery.Intent, outcome, evidence string) error {
	_, err := j.db.SettleExecutionIntent(ctx, i.ID, i.Revision, i.Phase, outcome, evidence)
	return err
}
func (j *localPipelineJournal) GetIntent(ctx context.Context, id string) (storage.ExecutionIntent, error) {
	return j.db.GetExecutionIntent(ctx, id)
}
func (j *localPipelineJournal) GetExecutionIntent(ctx context.Context, id string) (storage.ExecutionIntent, error) {
	return j.db.GetExecutionIntent(ctx, id)
}
func (j *localPipelineJournal) ListExecutionEffects(ctx context.Context, id string) ([]storage.ExecutionEffect, error) {
	return j.db.ListExecutionEffects(ctx, id)
}
func (j *localPipelineJournal) PrepareForAttempt(ctx context.Context, id, runID, workspace, attemptID string) (recovery.Intent, error) {
	i, err := j.db.PrepareExecutionIntentForAttempt(ctx, id, runID, workspace, attemptID)
	return recovery.Intent{ID: i.ID, RunID: i.RunID, Workspace: i.Workspace, Phase: i.Phase, Revision: i.Revision, CheckpointRef: i.CheckpointRef, CheckpointCommit: i.CheckpointCommit}, err
}
func (j *localPipelineJournal) BindExecutionResult(ctx context.Context, r storage.ExecutionResult) error {
	return j.db.BindExecutionResult(ctx, r)
}
func (j *localPipelineJournal) CompleteVerifiedExecutionResult(ctx context.Context, r storage.ExecutionResult, revision int64) error {
	return j.db.CompleteVerifiedExecutionResult(ctx, r, revision)
}
func (j *localPipelineJournal) QuarantineExecution(ctx context.Context, id, code string) (storage.ExecutionIncident, error) {
	return j.db.QuarantineExecution(ctx, id, code)
}
func (j *localPipelineJournal) QuarantineDomain(ctx context.Context, key, code string) (storage.DomainIncident, error) {
	return j.db.QuarantineDomain(ctx, key, code)
}
func (j *localPipelineJournal) AbortedSettlement(ctx context.Context, id string) (string, bool, error) {
	return j.Journal.AbortedSettlement(ctx, id)
}
func (j *localPipelineJournal) CandidateScope(ctx context.Context, id, runID string) ([]string, error) {
	return j.Journal.CandidateScope(ctx, id, runID)
}
func (j *localPipelineJournal) VerifiedAttemptClaim(ctx context.Context, id, runID string) (bool, error) {
	return j.Journal.VerifiedAttemptClaim(ctx, id, runID)
}
func (j *localPipelineJournal) GatewayAuthorizationExists(ctx context.Context, id string) (bool, error) {
	var exists bool
	err := j.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM gateway_authorizations WHERE intent_id=?)`, id).Scan(&exists)
	return exists, err
}
