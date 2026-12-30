package orchestrator

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

// DeliveryManifest is derived state: it never stores secrets and never infers a
// status it cannot prove. Completion, integration and acceptance are separate.
type DeliveryManifest struct {
	Version     int    `json:"version"`
	RunID       string `json:"run_id"`
	BuiltAt     string `json:"built_at"`
	Baseline    string `json:"baseline,omitempty"`
	Candidate   string `json:"candidate,omitempty"`
	Completion  string `json:"completion"`
	Integration string `json:"integration"`
	Accepted    string `json:"accepted"`
	Attempts    int    `json:"attempts"`
	// ConfigFingerprint attributes the result to the exact agentic
	// configuration that produced it (I104). Empty when the run
	// predates recording; the gap is declared, never guessed.
	ConfigFingerprint string `json:"config_fingerprint,omitempty"`
	// CriteriaDigest is the digest of the stamped acceptance criteria,
	// i.e. the frozen bar this delivery is judged against (I104).
	CriteriaDigest string                         `json:"criteria_digest,omitempty"`
	Intents        []DeliveryIntent               `json:"intents"`
	Verification   []DeliveryVerification         `json:"verification"`
	Decisions      []DeliveryDecision             `json:"decisions"`
	Incomplete     []string                       `json:"incomplete,omitempty"`
	Functional     []FunctionalRequirementSummary `json:"functional_coverage,omitempty"`
}

type DeliveryIntent struct {
	ID          string  `json:"id"`
	Outcome     string  `json:"outcome"`
	OutputHash  string  `json:"output_hash,omitempty"`
	Evidence    string  `json:"evidence,omitempty"`
	Requests    int     `json:"requests"`
	CostUSD     float64 `json:"cost_usd"`
	CostUnknown bool    `json:"cost_unknown"`
}

type DeliveryVerification struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Hash   string `json:"manifest_hash"`
}

type DeliveryDecision struct {
	Kind     string `json:"kind"`
	Actor    string `json:"actor"`
	Approved bool   `json:"approved"`
	Reason   string `json:"reason,omitempty"`
}

// BuildDeliveryManifest reads the authoritative rows and declares every gap it
// cannot prove (ADR 0043).
func BuildDeliveryManifest(ctx context.Context, db *storage.DB, journal LoopJournal, runID string) (DeliveryManifest, error) {
	m := DeliveryManifest{Version: 1, RunID: runID, BuiltAt: time.Now().UTC().Format(time.RFC3339Nano),
		Completion: "unknown", Integration: "not_integrated", Accepted: "not_recorded"}
	if scope, err := journal.OfflineScope(ctx, runID); err == nil {
		m.Baseline = scope.Baseline
	}
	snap, err := journal.LoadSnapshot(ctx, runID)
	if err != nil {
		return m, err
	}
	m.Completion = snap.Run.Status
	headWorkspace := ""
	if head, err := db.IntegratedHead(ctx, db, runID); err == nil {
		m.Candidate = head.Commit
		m.Integration = "integrated"
		headWorkspace = head.Workspace
	} else if errors.Is(err, storage.ErrNotFound) {
		m.Incomplete = append(m.Incomplete, "no_integrated_candidate")
	} else {
		return m, err
	}
	if fp, err := RecordedRunConfig(ctx, db, runID); err == nil {
		m.ConfigFingerprint = fp
		if fp == "" {
			m.Incomplete = append(m.Incomplete, "config_fingerprint_missing")
		}
	} else {
		m.Incomplete = append(m.Incomplete, "config_fingerprint_unreadable")
	}
	if tasks, err := db.ListTasks(ctx, db, runID); err == nil {
		m.CriteriaDigest = CriteriaDigest(tasks)
	} else {
		m.Incomplete = append(m.Incomplete, "criteria_unreadable")
	}
	if attempts, err := db.AttemptsForRun(ctx, runID); err == nil {
		m.Attempts = len(attempts)
	} else {
		m.Incomplete = append(m.Incomplete, "attempts_unreadable")
	}
	intents, err := db.ExecutionIntentsForRun(ctx, runID)
	if err != nil {
		return m, err
	}
	for _, i := range intents {
		di := DeliveryIntent{ID: i.ID, Outcome: i.Outcome, Evidence: i.Evidence}
		if r, err := db.GetExecutionResult(ctx, i.ID); err == nil {
			di.OutputHash = r.OutputHash
			di.Evidence = r.Evidence
		} else if !errors.Is(err, storage.ErrNotFound) {
			return m, err
		} else if i.Phase == "settled" && i.Outcome != "aborted" {
			m.Incomplete = append(m.Incomplete, "intent_without_result")
		}
		if usage, err := db.GatewayUsage(ctx, i.ID); err == nil {
			di.Requests = usage.Requests
			di.CostUSD = usage.MonetaryCostUSD
			di.CostUnknown = usage.BillingSource != "go"
		} else if !errors.Is(err, storage.ErrNotFound) {
			di.CostUnknown = true
		}
		m.Intents = append(m.Intents, di)
	}
	if manifests, err := verification.ManifestsForRun(ctx, db, runID); err == nil {
		for _, v := range manifests {
			m.Verification = append(m.Verification, DeliveryVerification{ID: v.ID, Status: v.Status, Hash: v.ManifestHash})
		}
	} else {
		m.Incomplete = append(m.Incomplete, "verification_unreadable")
	}
	tasksForFunctional, tfErr := db.ListTasks(ctx, db, runID)
	if tfErr == nil {
		matrix, merr := runFunctionalMatrix(ctx, db, snap, tasksForFunctional, m.Candidate, headWorkspace)
		if merr != nil {
			return m, merr
		}
		if matrix == nil {
			m.Incomplete = append(m.Incomplete, "functional_coverage_missing")
		} else {
			m.Functional = summarizeFunctional(matrix)
			if !matrix.Complete || len(matrix.Rows) == 0 {
				m.Incomplete = append(m.Incomplete, "functional_coverage_incomplete")
			}
		}
	} else {
		m.Incomplete = append(m.Incomplete, "functional_tasks_unreadable")
	}
	if decisions, err := verification.DecisionsForRun(ctx, db, runID); err == nil {
		for _, d := range decisions {
			m.Decisions = append(m.Decisions, DeliveryDecision{Kind: d.Kind, Actor: d.Actor, Approved: d.Approved, Reason: d.Reason})
			if d.Actor == verification.ActorOwner && d.Approved {
				m.Accepted = "recorded"
			}
		}
	} else {
		m.Incomplete = append(m.Incomplete, "decisions_unreadable")
	}
	return m, nil
}

// VerifyDeliveryApplicability fails when the integration head moved after the
// manifest was built: evidence never applies to a different snapshot.
func VerifyDeliveryApplicability(m DeliveryManifest, currentCandidate string) bool {
	return m.Candidate != "" && m.Candidate == currentCandidate
}

// WriteDeliveryManifest persists the manifest in the run directory (0600) and
// records its digest as a durable event. It returns the digest.
func WriteDeliveryManifest(ctx context.Context, db *storage.DB, journal LoopJournal, cfg LoopConfig) (string, error) {
	m, err := BuildDeliveryManifest(ctx, db, journal, cfg.RunID)
	if err != nil {
		return "", err
	}
	for _, reason := range m.Incomplete {
		if strings.HasPrefix(reason, "functional_") {
			return "", fmt.Errorf("orchestrator: delivery requires complete functional coverage (%s)", reason)
		}
	}
	if len(m.Functional) == 0 {
		return "", errors.New("orchestrator: delivery requires functional coverage evidence")
	}
	for _, row := range m.Functional {
		if !row.Satisfied || row.Status != "VERIFIED" || len(row.Proofs) == 0 {
			return "", fmt.Errorf("orchestrator: delivery requires complete functional coverage for %s", row.RequirementID)
		}
	}
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return "", err
	}
	if cfg.RunDir == "" {
		return "", errors.New("orchestrator: delivery manifest requires a run directory")
	}
	path := filepath.Join(cfg.RunDir, "delivery-manifest.json")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	digest := hex.EncodeToString(sum[:])
	if err := db.AppendEvent(ctx, db, cfg.RunID, "", "delivery.manifest", string(ActorOrchestrator), `{"sha256":"`+digest+`"}`, cfg.CorrelationID); err != nil {
		return "", err
	}
	return digest, nil
}
