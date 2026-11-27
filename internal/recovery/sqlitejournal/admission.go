package sqlitejournal

import (
	"context"
	"errors"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/admission"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

var _ admission.Journal = Journal{}

// A bare SQLite journal cannot prove absence of stopped containers, staging
// directories or unjournaled refs. The offline pipeline supplies the audited
// wrapper; direct admission through this adapter fails closed.
func (Journal) AuditIdle(context.Context, string) error {
	return errors.New("sqlite journal: direct historical effect discovery required")
}

func admissionIntent(i storage.ExecutionIntent, err error) (recovery.Intent, error) {
	return recovery.Intent{ID: i.ID, RunID: i.RunID, Workspace: i.Workspace, Phase: i.Phase, Revision: i.Revision, CheckpointRef: i.CheckpointRef, CheckpointCommit: i.CheckpointCommit}, err
}

// Prepare records the durable pre-effect intent.
func (j Journal) Prepare(ctx context.Context, id, runID, root string) (recovery.Intent, error) {
	return admissionIntent(j.DB.PrepareExecutionIntent(ctx, id, runID, root))
}

// PrepareForAttempt atomically binds one active product attempt to its intent.
func (j Journal) PrepareForAttempt(ctx context.Context, id, runID, root, attemptID string) (recovery.Intent, error) {
	return admissionIntent(j.DB.PrepareExecutionIntentForAttempt(ctx, id, runID, root, attemptID))
}

// RecordCheckpoint persists the verified reference and commit.
func (j Journal) RecordCheckpoint(ctx context.Context, id string, rev int64, ref, commit string) (recovery.Intent, error) {
	return admissionIntent(j.DB.RecordIntentCheckpoint(ctx, id, rev, ref, commit))
}

// Authorize transitions the checkpointed intent once using CAS.
func (j Journal) Authorize(ctx context.Context, id string, rev int64) (recovery.Intent, error) {
	return admissionIntent(j.DB.AuthorizeExecutionIntent(ctx, id, rev))
}

// ExpectEffect durably commits an effect before the trusted caller performs it.
func (j Journal) ExpectEffect(ctx context.Context, id, kind, resource, expected string) error {
	_, err := j.DB.ExpectExecutionEffect(ctx, id, kind, resource, expected)
	return err
}

// ObserveEffect records an immutable observed identity by revision CAS.
func (j Journal) ObserveEffect(ctx context.Context, id, kind, resource, identity string) error {
	_, err := j.DB.RecordExecutionEffect(ctx, id, kind, resource, 1, identity)
	return err
}

// QuarantineEffect keeps uncertain external effects from admitting new work.
func (j Journal) QuarantineEffect(ctx context.Context, id, code string) error {
	_, err := j.DB.QuarantineExecution(ctx, id, code)
	return err
}
