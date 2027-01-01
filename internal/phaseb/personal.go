package phaseb

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

var newPersonalProviderGateway = gateway.NewPersonalDurable

const personalMode = "personal-v1"
const personalConsentEvent = "execution.personal.provider_consent"

type personalAction uint8

const (
	personalPlan personalAction = iota + 1
	personalRun
)

type personalActionKey struct{}

func (c Config) personal() bool { return c.ExecutionMode == personalMode }

func validatePersonalConfig(c Config) error {
	if !c.realProvider() || c.CampaignID != "" || c.Plan != nil || c.FixturePreAuthorized || c.GuestMode ||
		c.ReviewerAgent != "plan" || c.ReviewerModel == "" || c.Agent != "build" {
		return errors.New("phaseb: personal-v1 requires the standalone real-provider planner, developer and reviewer")
	}
	// The VM sees the fixture root. Keep the durable authorizations and
	// continuity files on the host side of that boundary.
	state, err := filepath.EvalSymlinks(c.StateRoot)
	if err != nil || !filepath.IsAbs(state) || state != c.StateRoot || overlapPath(state, c.Root) ||
		c.Authority == "" || c.Continuity == "" {
		return errors.New("phaseb: personal-v1 requires canonical host state outside the shared root")
	}
	if info, err := os.Stat(state); err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return errors.New("phaseb: personal-v1 state_root must be private")
	}

	if c.ProviderMaxRequests < 1 || c.ProviderMaxCostUSD <= 0 ||
		c.MaxAttempts < 1 || c.MaxReplans < 0 || c.MaxInputTokens <= 0 || c.MaxOutputTokens <= 0 ||
		c.MaxWallSeconds <= 0 || c.WallSemantics != storage.WallSemanticsActiveV2 ||
		c.MaxCostUSD <= 0 || math.IsNaN(c.MaxCostUSD) || math.IsInf(c.MaxCostUSD, 0) ||
		c.RecoveryReserveUSD < 0 || c.RecoveryReserveUSD >= c.MaxCostUSD {
		return errors.New("phaseb: personal-v1 requires explicit bounded provider and run budgets")
	}
	return nil
}

func personalDigest(c Config) (string, error) {
	if !c.personal() {
		return "", nil
	}
	raw, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func personalOwnerApproved(ctx context.Context, conn storage.Conn, run storage.Run) bool {
	var approved int
	err := conn.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM approvals
		WHERE run_id=? AND kind=? AND status='approved' AND decided_by='owner'
		AND json_extract(payload_json,'$.plan_version_id')=?)`,
		run.ID, orchestrator.ApprovalKindPlan, run.PlanVersionID).Scan(&approved)
	return err == nil && run.PlanVersionID != "" && approved == 1
}

func requirePersonalConsent(ctx context.Context, conn storage.Conn, runID, digest string) error {
	var matches int
	err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM events WHERE run_id=? AND type=? AND actor='owner'
		AND json_extract(payload_json,'$.config_digest')=?`, runID, personalConsentEvent, digest).Scan(&matches)
	if err != nil || matches != 1 {
		return errors.New("phaseb: personal provider consent absent or configuration changed")
	}
	return nil
}

func recordPersonalConsent(ctx context.Context, db *storage.DB, c Config) error {
	digest, err := personalDigest(c)
	if err != nil {
		return err
	}
	return db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		run, err := db.GetRun(ctx, conn, c.RunID)
		if err != nil || run.Status != string(orchestrator.RunPlanning) {
			return errors.New("phaseb: personal consent requires active planning")
		}
		payload, err := json.Marshal(map[string]string{"mode": personalMode, "config_digest": digest})
		if err != nil {
			return err
		}
		return db.AppendEvent(ctx, conn, c.RunID, "", personalConsentEvent, "owner", string(payload), "phaseb")
	})
}

func personalGatewayPolicy(ctx context.Context, db *storage.DB, c Config) (gateway.PersonalPolicy, error) {
	var policy gateway.PersonalPolicy
	action, _ := ctx.Value(personalActionKey{}).(personalAction)
	digest, err := personalDigest(c)
	if err != nil {
		return policy, err
	}
	switch action {
	case personalPlan:
		var exists int
		if err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM runs WHERE id=?)", c.RunID).Scan(&exists); err != nil || exists != 0 {
			return policy, errors.New("phaseb: personal planning requires a fresh run")
		}
	case personalRun:
		run, err := db.GetRun(ctx, db, c.RunID)
		if err != nil || (run.Status != string(orchestrator.RunReady) && run.Status != string(orchestrator.RunRunning)) ||
			!personalOwnerApproved(ctx, db, run) {
			return policy, errors.New("phaseb: personal run requires approval by owner for the active plan")
		}
		if err := requirePersonalConsent(ctx, db, run.ID, digest); err != nil {
			return policy, err
		}
		if err := verifyPlanMaterial(ctx, db, c, run.PlanVersionID); err != nil {
			return policy, err
		}
	default:
		return policy, errors.New("phaseb: personal provider requires lifecycle admission")
	}
	limitsByModel := map[string]gateway.Limits{}
	models := []string{c.PlannerModel}
	if action == personalRun {
		models = []string{c.Model, c.ReviewerModel}
	}
	for _, model := range models {
		limits, err := podmanruntime.RealProviderLimits(model, c.attemptTimeout(), c.providerRequests(), c.providerCost(), c.providerExplicitBudget())
		if err != nil {
			return policy, err
		}
		limitsByModel[model[len(podmanruntime.M2RealProviderID)+1:]] = limits
	}
	policy.ValidateGrant = func(route gateway.Route, limits gateway.Limits) bool {
		expected, ok := limitsByModel[route.Model]
		return ok && route.Path == podmanruntime.M2RealChatPath &&
			route.Engine == string(podmanruntime.HarnessOpenCode) && limits == expected
	}
	policy.AdmitRequest = func(ctx context.Context, conn storage.Conn, intent string) error {
		return admitPersonalRequest(ctx, db, conn, c, digest, action, intent)
	}
	return policy, nil
}

func admitPersonalRequest(ctx context.Context, db *storage.DB, conn storage.Conn, c Config, digest string, action personalAction, intent string) error {
	var runID string
	var requestCost float64
	if err := conn.QueryRowContext(ctx, `SELECT i.run_id, a.max_request_cost_usd
		FROM execution_intents i JOIN gateway_authorizations a ON a.intent_id=i.id
		WHERE i.id=? AND a.require_cost_bound=1`, intent).Scan(&runID, &requestCost); err != nil || runID != c.RunID {
		return storage.ErrGatewayConflict
	}
	run, err := db.GetRun(ctx, conn, runID)
	if err != nil || !run.Hardened {
		return storage.ErrGatewayConflict
	}
	if err := requirePersonalConsent(ctx, conn, runID, digest); err != nil {
		return err
	}
	switch action {
	case personalPlan:
		if run.Status != string(orchestrator.RunPlanning) {
			return storage.ErrGatewayConflict
		}
	case personalRun:
		if run.Status != string(orchestrator.RunRunning) || !personalOwnerApproved(ctx, conn, run) {
			return storage.ErrGatewayConflict
		}
	default:
		return storage.ErrGatewayConflict
	}
	// Charge the conservative reservation against the owner's cap even
	// when the included allowance makes observed monetary cost zero.
	var runCost, intentCost float64
	if err := conn.QueryRowContext(ctx, `SELECT
		COALESCE(SUM(MAX(r.reserved_cost_usd,r.monetary_cost_usd)),0),
		COALESCE(SUM(CASE WHEN r.intent_id=? THEN MAX(r.reserved_cost_usd,r.monetary_cost_usd) ELSE 0 END),0)
		FROM gateway_requests r JOIN execution_intents i ON i.id=r.intent_id WHERE i.run_id=?`,
		intent, runID).Scan(&runCost, &intentCost); err != nil {
		return err
	}
	if runCost+requestCost > c.MaxCostUSD-c.RecoveryReserveUSD || intentCost+requestCost > c.ProviderMaxCostUSD {
		return fmt.Errorf("phaseb: personal authorization cost exhausted: %w", storage.ErrGatewayConflict)
	}
	return nil
}

func personalPlanSummary(ctx context.Context, db *storage.DB, run storage.Run) (string, json.RawMessage, error) {
	var approval, plan string
	err := db.QueryRowContext(ctx, `SELECT a.id,p.plan_json FROM approvals a JOIN plan_versions p
		ON p.run_id=a.run_id AND p.id=json_extract(a.payload_json,'$.plan_version_id')
		WHERE a.run_id=? AND p.id=? AND a.kind=? AND a.status='pending'`,
		run.ID, run.PlanVersionID, orchestrator.ApprovalKindPlan).Scan(&approval, &plan)
	if err != nil || !json.Valid([]byte(plan)) {
		return "", nil, errors.New("phaseb: missing personal plan or pending approval")
	}
	return approval, json.RawMessage(plan), nil
}
