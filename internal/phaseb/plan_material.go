package phaseb

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// planMaterial is the exact planning input recorded before an owner decision.
// It is append-only audit data; it is not the run configuration fingerprint.
type planMaterial struct {
	PersonalDigest   string `json:"personal_digest,omitempty"`
	RunID            string `json:"run_id"`
	Project          string `json:"project,omitempty"`
	PlanVersionID    string `json:"plan_version_id"`
	Version          int    `json:"version"`
	Deterministic    bool   `json:"deterministic"`
	PlannerAgent     string `json:"planner_agent,omitempty"`
	PlannerModel     string `json:"planner_model,omitempty"`
	PlanSchema       string `json:"plan_schema,omitempty"`
	PlanSchemaSHA256 string `json:"plan_schema_sha256,omitempty"`
	PromptVariant    string `json:"prompt_variant,omitempty"`
	PRDSHA256        string `json:"prd_sha256"`
}

const planMaterialEvent = "execution.plan.material"

// recordPlanMaterial writes the material planning configuration and returns
// the digest a reader can compare against the stored event.
func recordPlanMaterial(ctx context.Context, db *storage.DB, cfg Config, planned orchestrator.PlanResult) (string, error) {
	if db == nil {
		return "", errors.New("phaseb: plan material needs a durable store")
	}
	m := planMaterial{
		RunID: cfg.RunID, Project: cfg.projectName(), PlanVersionID: planned.PlanVersionID, Version: planned.Version,
		Deterministic: cfg.Plan != nil, PRDSHA256: contracts.SnapshotHash(cfg.PRD),
	}
	digest, err := personalDigest(cfg)
	if err != nil {
		return "", err
	}
	m.PersonalDigest = digest

	if !m.Deterministic {
		m.PlannerAgent, m.PlannerModel, m.PlanSchema, m.PromptVariant = cfg.PlannerAgent, cfg.PlannerModel, cfg.PlanSchema, cfg.PromptVariant
		rawSchema, err := os.ReadFile(cfg.PlanSchema)
		if err != nil {
			return "", fmt.Errorf("phaseb: planning schema unreadable: %w", err)
		}
		sum := sha256.Sum256(rawSchema)
		m.PlanSchemaSHA256 = hex.EncodeToString(sum[:])
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	if err := db.AppendEvent(ctx, db, cfg.RunID, "", planMaterialEvent, string(orchestrator.ActorOrchestrator), string(raw), "phaseb"); err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

// LatestPlanMaterial reads the durable material configuration of a run.
func LatestPlanMaterial(ctx context.Context, db *storage.DB, runID string) (string, string, error) {
	var payload string
	if err := db.QueryRowContext(ctx, `SELECT payload_json FROM events WHERE run_id=? AND type=? ORDER BY id DESC LIMIT 1`, runID, planMaterialEvent).Scan(&payload); err != nil {
		return "", "", fmt.Errorf("phaseb: plan material is not recorded: %w", err)
	}
	sum := sha256.Sum256([]byte(payload))
	return payload, hex.EncodeToString(sum[:]), nil
}

// verifyPlanMaterial binds a resumed run to the PRD, planning schema content and
// planner configuration recorded at plan time.
func verifyPlanMaterial(ctx context.Context, db *storage.DB, cfg Config, runPlanVersion string) error {
	payload, _, err := LatestPlanMaterial(ctx, db, cfg.RunID)
	if err != nil {
		return err
	}
	var recorded planMaterial
	if err := json.Unmarshal([]byte(payload), &recorded); err != nil {
		return fmt.Errorf("phaseb: plan material corrupt: %w", err)
	}
	digest, err := personalDigest(cfg)
	if err != nil || recorded.PersonalDigest != digest {
		return errors.New("phaseb: personal execution contract changed after planning")
	}

	if recorded.Project != cfg.projectName() {
		return fmt.Errorf("phaseb: recipe project changed after approval")
	}
	if recorded.PlanVersionID != runPlanVersion {
		return fmt.Errorf("phaseb: approved plan version changed")
	}
	if recorded.PRDHashSHA() != contracts.SnapshotHash(cfg.PRD) {
		return fmt.Errorf("phaseb: PRD changed after approval")
	}
	if recorded.Deterministic != (cfg.Plan != nil) {
		return fmt.Errorf("phaseb: plan source changed after approval")
	}
	if !recorded.Deterministic {
		if recorded.PlannerAgent != cfg.PlannerAgent || recorded.PlannerModel != cfg.PlannerModel || recorded.PlanSchema != cfg.PlanSchema || recorded.PromptVariant != cfg.PromptVariant {
			return fmt.Errorf("phaseb: planner configuration changed after approval")
		}
		rawSchema, err := os.ReadFile(cfg.PlanSchema)
		if err != nil {
			return fmt.Errorf("phaseb: planning schema unreadable: %w", err)
		}
		sum := sha256.Sum256(rawSchema)
		if recorded.PlanSchemaSHA256 != hex.EncodeToString(sum[:]) {
			return fmt.Errorf("phaseb: planning schema changed after approval")
		}
	}
	return nil
}

func (m planMaterial) PRDHashSHA() string { return m.PRDSHA256 }
