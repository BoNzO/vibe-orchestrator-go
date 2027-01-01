package orchestrator

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

// FailureClass is a controller-owned decision derived from typed evidence. The
// order is fixed: integrity and ambiguous outcomes first, then authority and
// limits, configuration, and only then a certainly-retryable transient.
type FailureClass string

const (
	FailureIntegrity      FailureClass = "integrity"
	FailureAuthority      FailureClass = "authority"
	FailureConfiguration  FailureClass = "configuration"
	FailureTransient      FailureClass = "transient"
	FailureImplementation FailureClass = "implementation"
	FailureUnknown        FailureClass = "unknown"
)

// Failure is the durable classification of one error. Retryable stays false in
// this delivery (ADR 0041): no retry is enabled before real-provider measures.
type Failure struct {
	Class FailureClass `json:"class"`
	Code  string       `json:"code"`
}

// ClassifyFailure maps typed errors to a class. It never inspects free text: a
// failure that is not provably classified is "unknown", which stops prudently.
func ClassifyFailure(err error) Failure {
	switch {
	case err == nil:
		return Failure{Class: FailureImplementation, Code: "none"}
	case errors.Is(err, verification.ErrNotApplicable), errors.Is(err, verification.ErrStale),
		errors.Is(err, verification.ErrNoManifest), errors.Is(err, verification.ErrNoPolicy),
		errors.Is(err, verification.ErrCorrupt):
		return Failure{Class: FailureIntegrity, Code: "evidence_invalid"}
	case errors.Is(err, storage.ErrExecutionQuarantined), errors.Is(err, storage.ErrIntentConflict), errors.Is(err, storage.ErrGatewayConflict):
		return Failure{Class: FailureIntegrity, Code: "state_ambiguous"}
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		return Failure{Class: FailureIntegrity, Code: "timeout_ambiguous"}
	case errors.Is(err, verification.ErrNotAuthorized):
		return Failure{Class: FailureAuthority, Code: "unauthorized"}
	case errors.Is(err, verification.ErrChecksFailed):
		return Failure{Class: FailureImplementation, Code: "checks_failed"}
	default:
		return Failure{Class: FailureUnknown, Code: "unclassified"}
	}
}

// RecordFailureClass persists the classification as a durable audit event in the
// existing events table. The payload carries only class and code: never error
// text, prompts or paths.
func RecordFailureClass(ctx context.Context, db *storage.DB, runID, taskID, correlation string, cause error) error {
	f := ClassifyFailure(cause)
	payload, err := json.Marshal(f)
	if err != nil {
		return err
	}
	return db.AppendEvent(ctx, db, runID, taskID, "execution.failure_class", string(ActorOrchestrator), string(payload), correlation)
}
