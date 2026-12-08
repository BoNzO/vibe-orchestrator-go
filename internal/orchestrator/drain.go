package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// DrainQuiesce proves that no writer remains after a stop request. It must
// consult a trusted runtime, never an agent claim.
type DrainQuiesce func(context.Context) error

// DrainAttempt records a stop request and completes only after the quiesce
// oracle confirms cessation. An ambiguous outcome is recorded as such: it never
// claims a verified stop (ADR 0042, I99).
func DrainAttempt(ctx context.Context, db *storage.DB, runID, taskID, corr, reason string, quiesce DrainQuiesce) error {
	payload := map[string]any{"reason": reason}
	if age, observed := ProgressAge(ctx, db, runID); observed {
		payload["progress_age_seconds"] = int64(age.Seconds())
	} else {
		// Never present "no progress observed" as a zero age.
		payload["progress_age"] = "never_observed"
	}
	requested, _ := json.Marshal(payload)
	if db != nil {
		_ = db.AppendEvent(ctx, db, runID, taskID, "execution.drain.requested", string(ActorOrchestrator), string(requested), corr)
	}
	// The stop and its verification must survive a cancelled loop context.
	drainCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 45*time.Second)
	defer cancel()
	if quiesce == nil {
		return errors.New("orchestrator: drain requires a quiesce oracle")
	}
	if err := quiesce(drainCtx); err != nil {
		if db != nil {
			ambiguous, _ := json.Marshal(map[string]string{"reason": reason, "why": err.Error()})
			_ = db.AppendEvent(drainCtx, db, runID, taskID, "execution.drain.ambiguous", string(ActorOrchestrator), string(ambiguous), corr)
		}
		return fmt.Errorf("orchestrator: drain not verified: %w", err)
	}
	if db != nil {
		verified, _ := json.Marshal(map[string]string{"reason": reason})
		_ = db.AppendEvent(drainCtx, db, runID, taskID, "execution.drain.verified", string(ActorOrchestrator), string(verified), corr)
	}
	return nil
}

// ProgressAge reports how long ago the last trusted progress event was, and
// whether one was ever observed. A missing observation is declared, never
// rendered as zero (TM-09: a signal, never a retry).
func ProgressAge(ctx context.Context, db *storage.DB, runID string) (time.Duration, bool) {
	if db == nil {
		return 0, false
	}
	ev, err := db.LastEvent(ctx, db, runID)
	if err != nil || ev.CreatedAt == "" {
		return 0, false
	}
	at, err := time.Parse(time.RFC3339Nano, ev.CreatedAt)
	if err != nil {
		return 0, false
	}
	age := time.Since(at)
	if age < 0 {
		age = 0
	}
	return age, true
}
