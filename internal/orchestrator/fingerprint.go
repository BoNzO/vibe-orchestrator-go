package orchestrator

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// EventRunConfig records the effective agent configuration of a run as
// a stable fingerprint. It is metadata only: no state transition reads
// it, and the delivery manifest cites it to attribute results.
const EventRunConfig = "run.config"

// ConfigFingerprint is a stable digest over the effective agentic
// configuration. Two runs with different agents, models, attempt or
// replan budgets carry different fingerprints; the same configuration
// is stable across restarts and machines.
func ConfigFingerprint(cfg LoopConfig) string {
	parts := []string{
		"architect=" + cfg.ArchitectAgent + "/" + cfg.ArchitectModel,
		"developer=" + cfg.DeveloperAgent + "/" + cfg.DeveloperModel,
		"reviewer=" + cfg.ReviewerAgent + "/" + cfg.ReviewerModel,
		fmt.Sprintf("reviewer_enabled=%t", cfg.ReviewerEnabled),
		fmt.Sprintf("max_attempts=%d", cfg.MaxAttempts),
		fmt.Sprintf("max_replans=%d", cfg.MaxReplans),
		fmt.Sprintf("gate=%s", strings.Join(cfg.GateCommand, " ")),
	}
	sum := sha256.Sum256([]byte(strings.Join(parts, "\n")))
	return hex.EncodeToString(sum[:])
}

// CriteriaDigest is the digest of the stamped acceptance criteria of a
// run's plan version. Criteria are stored when the plan version is
// created, so the digest changes only with a new plan version, never
// with runtime progress: it is the frozen bar in one value.
func CriteriaDigest(tasks []storage.Task) string {
	lines := make([]string, 0, len(tasks))
	for _, t := range tasks {
		acc := append([]string(nil), t.AcceptanceCriteria...)
		sort.Strings(acc)
		lines = append(lines, t.PlanVersionID+"|"+t.ID+"|"+strings.Join(acc, ";"))
	}
	sort.Strings(lines)
	sum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	return hex.EncodeToString(sum[:])
}

// RecordRunConfig appends the fingerprint event once per run start. It
// is best-effort metadata: a failure never blocks execution, and the
// manifest declares the missing fingerprint instead of inventing one.
func RecordRunConfig(ctx context.Context, db *storage.DB, runID, fingerprint, actor, corrID string) error {
	payload := `{"fingerprint":"` + fingerprint + `"}`
	return db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.AppendEvent(ctx, conn, runID, "", EventRunConfig, actor, payload, corrID)
	})
}

// LastConfigFingerprint returns the newest recorded fingerprint, or ""
// when the run predates its recording.
func LastConfigFingerprint(ctx context.Context, db *storage.DB, runID string) (string, error) {
	events, err := db.ListEventsAfter(ctx, db, runID, 0, 0)
	if err != nil {
		return "", err
	}
	fp := ""
	for _, e := range events {
		if e.Type != EventRunConfig {
			continue
		}
		var payload struct {
			Fingerprint string `json:"fingerprint"`
		}
		if err := jsonUnmarshal(e.Payload, &payload); err == nil && payload.Fingerprint != "" {
			fp = payload.Fingerprint
		}
	}
	return fp, nil
}

// jsonUnmarshal keeps the fingerprint reader independent from the
// storage payload type while staying a single, obvious operation.
func jsonUnmarshal(raw string, v any) error {
	return json.Unmarshal([]byte(raw), v)
}
