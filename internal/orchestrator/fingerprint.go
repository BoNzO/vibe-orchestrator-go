package orchestrator

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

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
		fmt.Sprintf("max_input_tokens=%d", cfg.MaxInputTokens),
		fmt.Sprintf("max_output_tokens=%d", cfg.MaxOutputTokens),
		fmt.Sprintf("max_cost_usd=%s", strconv.FormatFloat(cfg.MaxCostUSD, 'g', -1, 64)),
		fmt.Sprintf("recovery_reserve_usd=%s", strconv.FormatFloat(cfg.RecoveryReserveUSD, 'g', -1, 64)),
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

// ErrConfigDrift means a run already recorded a different configuration. The
// effective configuration is immutable for the life of the run.
var ErrConfigDrift = errors.New("orchestrator: run configuration changed during the run")

// RecordRunConfig appends the fingerprint event once per run start.
func RecordRunConfig(ctx context.Context, db *storage.DB, runID, fingerprint, actor, corrID string) error {
	payload := `{"fingerprint":"` + fingerprint + `"}`
	return db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.AppendEvent(ctx, conn, runID, "", EventRunConfig, actor, payload, corrID)
	})
}

// EnsureRunConfig records the configuration exactly once and refuses a
// different one afterwards. A persistence failure is returned, never ignored:
// a run without its material configuration cannot claim complete attestations.
func EnsureRunConfig(ctx context.Context, db *storage.DB, runID, fingerprint, actor, corrID string) error {
	if db == nil {
		return errors.New("orchestrator: run configuration needs a durable store")
	}
	if fingerprint == "" {
		return errors.New("orchestrator: run configuration fingerprint is required")
	}
	existing, err := RecordedRunConfig(ctx, db, runID)
	if err != nil {
		return err
	}
	insert := fingerprint
	if existing != "" {
		insert = existing
	}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		_, err := conn.ExecContext(ctx, `INSERT INTO run_configs(run_id,fingerprint,created_at) VALUES(?,?,?) ON CONFLICT(run_id) DO NOTHING`, runID, insert, db.Now().Format(time.RFC3339Nano))
		return err
	}); err != nil {
		return err
	}
	stored, err := RecordedRunConfig(ctx, db, runID)
	if err != nil {
		return err
	}
	if stored == "" {
		return errors.New("orchestrator: run configuration not persisted")
	}
	if stored != fingerprint {
		return ErrConfigDrift
	}
	return nil
}

// RecordedRunConfig returns the authoritative configuration binding: the
// durable table first, then the legacy event for runs created before it.
func RecordedRunConfig(ctx context.Context, db *storage.DB, runID string) (string, error) {
	var fp string
	err := db.QueryRowContext(ctx, `SELECT fingerprint FROM run_configs WHERE run_id=?`, runID).Scan(&fp)
	if err == nil {
		return fp, nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return LastConfigFingerprint(ctx, db, runID)
	}
	return "", err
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
