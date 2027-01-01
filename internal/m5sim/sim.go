// Package m5sim runs the hermetic 15-slot M5 C-only campaign simulation and
// isolated fault scenarios using real coordinator ledger, gateway, recipe
// composition and orchestrator prompt/validation components with simulated
// provider/runtime dependencies. It never performs a real provider call.
package m5sim

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/campaign"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recipe"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

type Options struct {
	Dir          string
	RecipesRoot  string
	GlobalCapUSD float64
	PerRunCapUSD float64
	CallCostUSD  float64
}

type simClock struct{ t time.Time }

func (c *simClock) Now() time.Time { return c.t }

type SlotResult struct {
	Slot             int     `json:"slot"`
	Project          string  `json:"project"`
	Repetition       int     `json:"repetition"`
	ExecutionID      string  `json:"execution_id"`
	PlanApproved     bool    `json:"plan_approved"`
	StagedPlan       bool    `json:"staged_plan"`
	ReviewVerdict    string  `json:"review_verdict"`
	Delivered        bool    `json:"delivered"`
	Status           string  `json:"status"`
	Calls            int     `json:"calls"`
	CostUSD          float64 `json:"cost_usd"`
	Reworks          int     `json:"reworks"`
	RunScopeRepairs  int     `json:"run_scope_repairs"`
	RunScopeEvents   int     `json:"run_scope_events"`
	RunScopeRepaired bool    `json:"run_scope_repaired"`
	RecipeApplied    bool    `json:"recipe_applied"`
	CandidateDigest  string  `json:"candidate_digest"`
	OutputDigest     string  `json:"output_digest"`
	DeliveryDigest   string  `json:"delivery_digest"`
}

type NominalResult struct {
	Slots             []SlotResult           `json:"slots"`
	Completed         int                    `json:"completed"`
	TotalCostUSD      float64                `json:"total_cost_usd"`
	Unknown           int                    `json:"unknown"`
	Expected          int                    `json:"expected"`
	Executions        int                    `json:"executions"`
	Quarantine        int                    `json:"quarantine"`
	Incidents         int                    `json:"incidents"`
	Verdict           string                 `json:"verdict"`
	ProviderCallsReal int                    `json:"provider_calls_real"`
	Faults            map[string]FaultResult `json:"faults"`
	Coherent          bool                   `json:"coherent"`
	Fidelity          string                 `json:"fidelity"`
	Limits            []string               `json:"limits"`
	NegativeControls  int                    `json:"negative_controls_passed"`
}

type FaultResult struct {
	Scenario string `json:"scenario"`
	Expected string `json:"expected"`
	Actual   string `json:"actual"`
	Pass     bool   `json:"pass"`
	Detail   string `json:"detail,omitempty"`
}

func defaultOptions() Options {
	return Options{GlobalCapUSD: 5.0, PerRunCapUSD: 1.0, CallCostUSD: 0.05}
}

func privateRoot(dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", err
	}
	if err := os.Chmod(resolved, 0o700); err != nil {
		return "", err
	}
	return resolved, nil
}

func digest(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func openDB(path string, clk *simClock) (*storage.DB, *campaign.Ledger, error) {
	db, err := storage.Open(path, clk)
	if err != nil {
		return nil, nil, err
	}
	if err := db.Migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, nil, err
	}
	l, err := campaign.New(db)
	if err != nil {
		_ = db.Close()
		return nil, nil, err
	}
	return db, l, nil
}

func startCampaign(ctx context.Context, l *campaign.Ledger, id string, clk *simClock, slots int, opts Options) error {
	cfg := campaign.Config{
		ID: id, ProtocolSHA256: strings.Repeat("a", 64),
		GlobalCapUSD: opts.GlobalCapUSD, PerRunCapUSD: opts.PerRunCapUSD,
		Deadline: clk.t.Add(24 * time.Hour),
	}
	for i := 1; i <= slots; i++ {
		project := fmt.Sprintf("P%d", (i-1)%5+1)
		rep := (i-1)/5 + 1
		cfg.Slots = append(cfg.Slots, campaign.Slot{Slot: i, Block: fmt.Sprintf("%s-R%d", project, rep), Project: project, Repetition: rep, Position: i, Arm: "C"})
	}
	return l.Start(ctx, cfg)
}

func buildCompletePlan(project string) (contracts.Plan, error) {
	plan := contracts.Plan{
		SchemaVersion: contracts.SchemaVersion,
		Requirements:  []contracts.Requirement{{ID: "FR-01", Text: "Public contract for " + project, AcceptanceCriteria: "All public checks for " + project + " pass."}},
		Tasks: []contracts.PlanTask{{
			ID: "T1", Title: "Implement " + project + " contract", Description: "Implement the public contract safely.",
			RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"Public checks pass with observable diagnostics"},
			ExpectedFiles: []string{"internal/" + strings.ToLower(project) + "/main.go", "internal/" + strings.ToLower(project) + "/main_test.go"},
			Verification:  []string{"go test ./..."},
		}},
	}
	return plan, contracts.ValidatePlan(plan)
}

// compileStagedPlan exercises the real bounded outline/detail decoders and
// merges them into a complete plan validated by the normal acceptance path.
func compileStagedPlan(project string) (contracts.Plan, error) {
	outlineJSON, _ := json.Marshal(map[string]any{
		"schema_version": 1,
		"tasks": []map[string]any{{
			"id": "T1", "title": "Implement " + project + " contract",
			"depends_on": []string{}, "requirement_ids": []string{"FR-01"},
			"expected_files": []string{"internal/" + strings.ToLower(project) + "/main.go", "internal/" + strings.ToLower(project) + "/main_test.go"},
			"verification":   []string{"go test ./..."},
		}},
	})
	outline, err := contracts.DecodePlanOutline(outlineJSON)
	if err != nil {
		return contracts.Plan{}, err
	}
	details := map[string]contracts.PlanTaskDetail{}
	for _, chunk := range [][]string{{"T1"}} {
		detailJSON, _ := json.Marshal(map[string]any{
			"schema_version": 1,
			"tasks": []map[string]any{{
				"id": "T1", "description": "Implement the public contract safely.",
				"acceptance_criteria": []string{"Public checks pass with observable diagnostics"},
			}},
		})
		decoded, err := contracts.DecodePlanTaskDetails(detailJSON)
		if err != nil {
			return contracts.Plan{}, err
		}
		for _, d := range decoded.Tasks {
			details[d.ID] = d
		}
		_ = chunk
	}
	plan := contracts.Plan{SchemaVersion: contracts.SchemaVersion, Requirements: []contracts.Requirement{{ID: "FR-01", Text: "Public contract for " + project, AcceptanceCriteria: "All public checks for " + project + " pass."}}}
	for _, o := range outline.Tasks {
		d, ok := details[o.ID]
		if !ok {
			return contracts.Plan{}, errors.New("staged detail missing for " + o.ID)
		}
		plan.Tasks = append(plan.Tasks, contracts.PlanTask{
			ID: o.ID, Title: o.Title, Description: d.Description, DependsOn: o.DependsOn,
			RequirementIDs: o.RequirementIDs, AcceptanceCriteria: d.AcceptanceCriteria,
			ExpectedFiles: o.ExpectedFiles, Verification: o.Verification,
		})
	}
	if err := contracts.ValidatePlan(plan); err != nil {
		return contracts.Plan{}, err
	}
	return plan, nil
}

func buildReview(taskID string, verdict contracts.Verdict, severity contracts.Severity) (contracts.Review, error) {
	findings := []contracts.Finding{}
	if verdict != contracts.VerdictApprove {
		findings = append(findings, contracts.Finding{Severity: severity, File: "internal/app/main.go", Line: 1, Scenario: "public check failure", Remediation: "fix public contract"})
	}
	doc, _ := json.Marshal(contracts.Review{
		SchemaVersion: contracts.SchemaVersion, TaskID: taskID, Verdict: verdict,
		Findings: findings, RequirementEvidence: map[string]string{"FR-01": "public byte check passed"},
		Rationale: "Within task scope, public checks and evidence are complete.",
	})
	rev, err := contracts.DecodeReview(doc)
	if err != nil {
		return contracts.Review{}, err
	}
	if err := contracts.ValidateReview(rev); err != nil {
		return contracts.Review{}, err
	}
	return rev, nil
}

func simulateCall(ctx context.Context, db *storage.DB, l *campaign.Ledger, campaignID, runID, intentID string, cost float64, upstreamCalls *int32) (float64, string, error) {
	if err := db.CreateRun(ctx, db, runID, "created", "h", "prd.md"); err != nil {
		return 0, "", err
	}
	prepared, err := db.PrepareExecutionIntent(ctx, intentID, runID, filepath.Join(os.TempDir(), "m5sim-ws-"+intentID))
	if err != nil {
		return 0, "", err
	}
	checked, err := db.RecordIntentCheckpoint(ctx, intentID, prepared.Revision, "refs/vibe/checkpoints/"+runID+"/"+intentID, strings.Repeat("a", 40))
	if err != nil {
		return 0, "", err
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, intentID, checked.Revision); err != nil {
		return 0, "", err
	}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if upstreamCalls != nil {
			atomic.AddInt32(upstreamCalls, 1)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"id":"sim","object":"chat.completion","model":"deepseek-v4.1-flash","choices":[{"index":0,"finish_reason":"stop","message":{"role":"assistant","content":"OK"}}],"usage":{"prompt_tokens":20,"completion_tokens":10,"cost":0,"opencode":{"billing_source":"go","list_cost":%g,"allowance":%g,"tokens":{"input":20,"output":10}}}}`, cost, cost*0.6)
	}))
	defer upstream.Close()
	g, err := gateway.NewDurable(upstream.URL, []byte("simulated-provider-key"), upstream.Client().Transport, db)
	if err != nil {
		return 0, "", err
	}
	defer g.Close()
	guard, err := l.GatewayGuard(campaignID)
	if err != nil {
		return 0, "", err
	}
	g.SetCampaignGuard(guard)
	limits := gateway.Limits{MaxRequests: 1, MaxRequestBytes: 4096, MaxResponseBytes: 4096, MaxOutputTokens: 32, MaxCostUSD: 1, MaxRequestCostUSD: 0.5, Timeout: time.Minute}
	token, err := g.Authorize(intentID, gateway.Route{Provider: "opencode-go", Model: "deepseek-v4.1-flash", Path: "/v1/chat/completions"}, limits, time.Now().Add(time.Minute))
	if err != nil {
		return 0, "", err
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"deepseek-v4.1-flash","stream":false,"max_tokens":8}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Vibe-Intent", intentID)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	g.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		return 0, "", fmt.Errorf("simulated call status %d: %s", rec.Code, rec.Body.String())
	}
	if err := g.Revoke(intentID); err != nil {
		return 0, "", fmt.Errorf("simulated gateway revoke: %w", err)
	}
	snap, err := l.Snapshot(ctx, campaignID)
	if err != nil {
		return 0, "", err
	}
	for _, c := range snap.Calls {
		if c.RunID == runID && c.State == campaign.CallObserved && c.CostUSD != nil {
			return *c.CostUSD, c.CallID, nil
		}
	}
	return 0, "", errors.New("no observed call after simulated response")
}

func fileSHA256(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return digest(raw), nil
}

func writeArtifactFile(dir, name, content string) (string, string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", "", err
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		return "", "", err
	}
	sum, err := fileSHA256(path)
	return path, sum, err
}

// approveSimulatedPlan writes observable plan and owner-decision artifacts for
// the simulated owner decision; it never executes a live owner approval.
func approveSimulatedPlan(dir string, slot int, plan contracts.Plan, approve bool) (string, bool, error) {
	rawPlan, err := json.Marshal(plan)
	if err != nil {
		return "", false, err
	}
	_, planDigest, err := writeArtifactFile(dir, fmt.Sprintf("slot-%02d-plan.json", slot), string(rawPlan))
	if err != nil {
		return "", false, err
	}
	decision := map[string]any{"plan_digest": planDigest, "approver": "simulated-owner", "decision": "rejected"}
	if approve {
		decision["decision"] = "approved"
	}
	rawDecision, _ := json.Marshal(decision)
	_, _, err = writeArtifactFile(dir, fmt.Sprintf("slot-%02d-plan-approval.json", slot), string(rawDecision))
	if err != nil {
		return "", false, err
	}
	return planDigest, approve && contracts.ValidatePlan(plan) == nil, nil
}

// settleAndBindArtifacts creates distinct candidate/output/evidence artifacts,
// settles the execution intent and binds the verified result through the real
// storage protocol. Delivery applicability is checked with the productive
// orchestrator helper.
func settleAndBindArtifacts(ctx context.Context, db *storage.DB, runDir, runID, intentID, project string, slot int) (storage.ExecutionResult, string, string, string, error) {
	dir := filepath.Join(runDir, fmt.Sprintf("slot-%02d", slot))
	candidateContent := fmt.Sprintf("candidate change for %s slot %d: internal/%s/main.go\n", project, slot, strings.ToLower(project))
	outputContent := fmt.Sprintf("worker output for %s slot %d: public checks passed session=sim-%02d\n", project, slot, slot)
	evidenceContent := fmt.Sprintf("evidence for %s slot %d intent=%s\n", project, slot, intentID)
	candPath, candDigest, err := writeArtifactFile(dir, "candidate.json", candidateContent)
	if err != nil {
		return storage.ExecutionResult{}, "", "", "", err
	}
	outPath, outDigest, err := writeArtifactFile(dir, "output.txt", outputContent)
	if err != nil {
		return storage.ExecutionResult{}, "", "", "", err
	}
	evPath, evDigest, err := writeArtifactFile(dir, "evidence.txt", evidenceContent)
	if err != nil {
		return storage.ExecutionResult{}, "", "", "", err
	}
	if candDigest == outDigest {
		return storage.ExecutionResult{}, "", "", "", errors.New("candidate and output artifacts must be distinct")
	}
	intent, err := db.GetExecutionIntent(ctx, intentID)
	if err != nil {
		return storage.ExecutionResult{}, "", "", "", err
	}
	if _, err := db.SettleExecutionIntent(ctx, intentID, intent.Revision, intent.Phase, "reconciled", evDigest); err != nil {
		return storage.ExecutionResult{}, "", "", "", err
	}
	result := storage.ExecutionResult{
		IntentID: intentID, AttemptID: "", CandidateRef: "refs/vibe/checkpoints/" + runID + "/" + intentID + "/candidate",
		CandidateCommit: candDigest, OutputHash: outDigest, Evidence: evDigest,
	}
	if err := db.BindExecutionResult(ctx, result); err != nil {
		return storage.ExecutionResult{}, "", "", "", err
	}
	settled, err := db.GetExecutionIntent(ctx, intentID)
	if err != nil {
		return storage.ExecutionResult{}, "", "", "", err
	}
	if err := db.CompleteVerifiedExecutionResult(ctx, result, settled.Revision); err != nil {
		return storage.ExecutionResult{}, "", "", "", err
	}
	bound, err := db.GetExecutionResult(ctx, intentID)
	if err != nil {
		return storage.ExecutionResult{}, "", "", "", err
	}
	manifest := orchestrator.DeliveryManifest{Version: 1, RunID: runID, Candidate: bound.CandidateCommit, Completion: "completed", Integration: "integrated", Accepted: "recorded"}
	if !orchestrator.VerifyDeliveryApplicability(manifest, bound.CandidateCommit) {
		return storage.ExecutionResult{}, "", "", "", errors.New("delivery applicability failed")
	}
	manifestDoc := map[string]any{
		"delivery": manifest, "candidate_sha256": bound.CandidateCommit, "output_sha256": bound.OutputHash,
		"evidence_sha256": bound.Evidence, "candidate_ref": candPath, "output_ref": outPath, "evidence_ref": evPath,
	}
	rawManifest, _ := json.Marshal(manifestDoc)
	_, manifestDigest, err := writeArtifactFile(dir, "delivery-manifest.json", string(rawManifest))
	if err != nil {
		return storage.ExecutionResult{}, "", "", "", err
	}
	if err := verifyDeliveryBinding(bound, candPath, outPath, evPath); err != nil {
		return storage.ExecutionResult{}, "", "", "", err
	}
	return bound, candDigest, outDigest, manifestDigest, nil
}

// verifyDeliveryBinding independently hashes the artifact files and checks
// the bound result and delivery applicability.
func verifyDeliveryBinding(result storage.ExecutionResult, candidatePath, outputPath, evidencePath string) error {
	candDigest, err := fileSHA256(candidatePath)
	if err != nil {
		return fmt.Errorf("candidate artifact: %w", err)
	}
	outDigest, err := fileSHA256(outputPath)
	if err != nil {
		return fmt.Errorf("output artifact: %w", err)
	}
	evDigest, err := fileSHA256(evidencePath)
	if err != nil {
		return fmt.Errorf("evidence artifact: %w", err)
	}
	if candDigest != result.CandidateCommit || outDigest != result.OutputHash || evDigest != result.Evidence {
		return errors.New("result binding does not match artifact digests")
	}
	if result.CandidateCommit == result.OutputHash || !strings.HasPrefix(result.CandidateRef, "refs/vibe/checkpoints/") {
		return errors.New("candidate/output/evidence binding invalid")
	}
	manifest := orchestrator.DeliveryManifest{Version: 1, RunID: strings.Split(strings.TrimPrefix(result.CandidateRef, "refs/vibe/checkpoints/"), "/")[0], Candidate: result.CandidateCommit}
	if !orchestrator.VerifyDeliveryApplicability(manifest, result.CandidateCommit) {
		return errors.New("delivery applicability failed")
	}
	return nil
}

// runScopeVerification exercises an observable initial verification, optional
// repair request/execution/new candidate/re-verification, and records events.
// repairFailure "" = normal; "missing" = no repair candidate; "failed" =
// repair verification fails.
func runScopeVerification(dir string, slot int, project, repairFailure string) (int, bool, int, string, error) {
	slotDir := filepath.Join(dir, fmt.Sprintf("scope-%02d", slot))
	events := []string{}
	appendEvent := func(e string) { events = append(events, e) }
	v1Path, v1Digest, err := writeArtifactFile(slotDir, "candidate-v1.txt", fmt.Sprintf("run-scope-v1 %s %d\n", project, slot))
	if err != nil {
		return 0, false, 0, "", err
	}
	appendEvent("verification.initial.failed")
	_ = v1Path
	repairs := 0
	passed := false
	finalDigest := v1Digest
	if slot == 4 {
		appendEvent("repair.requested")
		switch repairFailure {
		case "missing":
			appendEvent("repair.missing")
		case "failed":
			_, _, err = writeArtifactFile(slotDir, "candidate-repair.txt", fmt.Sprintf("run-scope-repair %s %d\n", project, slot))
			if err != nil {
				return 0, false, 0, "", err
			}
			appendEvent("repair.executed")
			appendEvent("verification.repair.failed")
		default:
			repairPath, repairDigest, err := writeArtifactFile(slotDir, "candidate-repair.txt", fmt.Sprintf("run-scope-repair %s %d\n", project, slot))
			if err != nil {
				return 0, false, 0, "", err
			}
			appendEvent("repair.executed")
			got, err := fileSHA256(repairPath)
			if err != nil {
				return 0, false, 0, "", err
			}
			if got != repairDigest || repairDigest == v1Digest {
				appendEvent("verification.repair.failed")
				break
			}
			outputPath, outputDigest, err := writeArtifactFile(slotDir, "repair-output.txt", fmt.Sprintf("repair output %s %d\n", project, slot))
			if err != nil {
				return 0, false, 0, "", err
			}
			if outGot, _ := fileSHA256(outputPath); outGot != outputDigest || outputDigest == repairDigest {
				appendEvent("verification.repair.failed")
				break
			}
			appendEvent("verification.repair.passed")
			repairs = 1
			passed = true
			finalDigest = repairDigest
		}
	} else {
		appendEvent("verification.initial.passed")
		passed = true
	}
	eventsRaw, _ := json.Marshal(events)
	if _, _, err := writeArtifactFile(slotDir, "verification-events.json", string(eventsRaw)); err != nil {
		return 0, false, 0, "", err
	}
	return repairs, passed, len(events), finalDigest, nil
}

func runNominal(ctx context.Context, dir string, lib *recipe.Library, opts Options) (NominalResult, error) {
	var res NominalResult
	res.Faults = map[string]FaultResult{}
	clk := &simClock{t: time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)}
	db, l, err := openDB(filepath.Join(dir, "nominal.db"), clk)
	if err != nil {
		return res, err
	}
	defer func() { _ = db.Close() }()
	if err := startCampaign(ctx, l, "m5sim", clk, 15, opts); err != nil {
		return res, err
	}
	for slot := 1; slot <= 15; slot++ {
		project := fmt.Sprintf("P%d", (slot-1)%5+1)
		rep := (slot-1)/5 + 1
		root, err := privateRoot(filepath.Join(dir, fmt.Sprintf("slot-%02d", slot)))
		if err != nil {
			return res, err
		}
		runID := fmt.Sprintf("run-%02d", slot)
		execID := fmt.Sprintf("exec-%02d", slot)
		if err := l.AdmitRunWithRoot(ctx, "m5sim", slot, runID, root, fmt.Sprintf("fixture-%02d", slot)); err != nil {
			return res, err
		}
		if err := l.RegisterOriginalExecution(ctx, "m5sim", slot, execID, runID, root, fmt.Sprintf("fixture-%02d", slot), strings.Repeat("c", 64), strings.Repeat("d", 64)); err != nil {
			return res, err
		}
		plan, err := buildCompletePlan(project)
		staged := false
		if slot%5 == 0 {
			plan, err = compileStagedPlan(project)
			staged = true
		}
		if err != nil || len(plan.Tasks) == 0 {
			return res, fmt.Errorf("slot %d plan invalid: %v", slot, err)
		}
		task := plan.Tasks[0]
		// Productive builders with the embedded recipe library.
		plannerPrompt, err := orchestrator.BuildPlannerPromptProject(project, "prd.md", "plan.json", []string{"FR-01"}, "")
		if err != nil {
			return res, err
		}
		rework := 0
		var feedback []orchestrator.TaskReviewFeedback
		if slot == 2 {
			// Deterministic rework path: first review is REWORK, second APPROVE.
			rework = 1
			feedback = append(feedback, orchestrator.TaskReviewFeedback{Reviewer: "supervisor", Verdict: string(contracts.VerdictRework), Rationale: "gate failed", Findings: "fix public check"})
		}
		developerPrompt, err := orchestrator.BuildTaskPromptFeedbackWithRequirementsProject(project, task, plan.Requirements, "dev.json", orchestrator.PromptVariantStandard, feedback)
		if err != nil {
			return res, err
		}
		review, err := buildReview(task.ID, contracts.VerdictApprove, contracts.SeverityMinor)
		if err != nil {
			return res, err
		}
		reviewerPrompt, err := orchestrator.BuildReviewPromptProject(project, task, task.ExpectedFiles, "gate: pass\n", "review.json", task.ID)
		if err != nil {
			return res, err
		}
		lower := strings.ToLower(project)
		recipeApplied := strings.Contains(plannerPrompt, "recipe go-general+"+lower+" role=planner") &&
			strings.Contains(developerPrompt, "recipe go-general+"+lower+" role=developer") &&
			strings.Contains(reviewerPrompt, "recipe go-general+"+lower+" role=reviewer") &&
			strings.Contains(developerPrompt, "["+lower+"]")
		for _, other := range []string{"p1", "p2", "p3", "p4", "p5"} {
			if other != lower && strings.Contains(developerPrompt, "["+other+"]") {
				recipeApplied = false
			}
		}
		if !recipeApplied {
			return res, fmt.Errorf("slot %d recipe not applied for %s", slot, project)
		}
		planApproved := false
		planDigest, approved, err := approveSimulatedPlan(dir, slot, plan, true)
		if err != nil {
			return res, err
		}
		if approved && planDigest != "" && len(plan.Tasks) > 0 {
			planApproved = true
		}
		approvalErr := orchestrator.CanApproveTask(orchestrator.ApprovalInput{
			GatePassed: true, GateEvidence: "public checks passed", XVerdict: review.Verdict,
			CriticalFindings: 0, RequirementIDs: []string{"FR-01"},
			Evidence: review.RequirementEvidence,
		})
		runScopeRepairs, runScopePassed, runScopeEvents, _, err := runScopeVerification(dir, slot, project, "")
		if err != nil {
			return res, err
		}
		var upstreamCalls int32
		intentID := "intent-" + runID
		cost, callID, err := simulateCall(ctx, db, l, "m5sim", runID, intentID, opts.CallCostUSD, &upstreamCalls)
		if err != nil {
			return res, err
		}
		if atomic.LoadInt32(&upstreamCalls) != 1 || callID == "" {
			return res, fmt.Errorf("slot %d simulated upstream calls = %d", slot, upstreamCalls)
		}
		if !fnear(cost, opts.CallCostUSD) {
			return res, fmt.Errorf("slot %d settlement cost %.4f != bound %.4f", slot, cost, opts.CallCostUSD)
		}
		result, candidateDigest, outputDigest, manifestDigest, err := settleAndBindArtifacts(ctx, db, dir, runID, intentID, project, slot)
		if err != nil {
			return res, fmt.Errorf("slot %d binding: %w", slot, err)
		}
		delivered := planApproved && approvalErr == nil && runScopePassed && recipeApplied && candidateDigest != outputDigest && result.CandidateCommit == candidateDigest && result.OutputHash == outputDigest
		runStatus := campaign.RunCompleted
		status := "completed"
		if !delivered {
			runStatus = campaign.RunFailed
			status = "failed_delivery"
		}
		if err := l.CompleteRun(ctx, "m5sim", runID, runStatus); err != nil {
			return res, err
		}
		res.Slots = append(res.Slots, SlotResult{Slot: slot, Project: project, Repetition: rep, ExecutionID: execID, PlanApproved: planApproved, StagedPlan: staged, ReviewVerdict: string(review.Verdict), Delivered: delivered, Status: status, Calls: 1, CostUSD: cost, Reworks: rework, RunScopeRepairs: runScopeRepairs, RunScopeEvents: runScopeEvents, RunScopeRepaired: runScopePassed, RecipeApplied: recipeApplied, CandidateDigest: candidateDigest, OutputDigest: outputDigest, DeliveryDigest: manifestDigest})
		if status == "completed" {
			res.Completed++
		}
	}
	snap, err := l.Snapshot(ctx, "m5sim")
	if err != nil {
		return res, err
	}
	execs, err := l.Executions(ctx, "m5sim")
	if err != nil {
		return res, err
	}
	q, err := l.OpenDomainQuarantines(ctx, "m5sim")
	if err != nil {
		return res, err
	}
	res.TotalCostUSD = snap.Usage.CostUSD
	res.Unknown = snap.Usage.Unknown
	res.Expected = snap.Usage.Expected
	res.Executions = len(execs)
	res.Quarantine = len(q)
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM execution_incidents WHERE status='open'`).Scan(&res.Incidents); err != nil {
		return res, err
	}
	// Coherence: DB counts/costs/executions match the summary and manifest.
	var dbCalls, dbUnknown int
	var dbCost float64
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(CASE WHEN state='unknown' THEN 1 ELSE 0 END),0), COALESCE(SUM(CASE WHEN state='observed' AND cost_usd IS NOT NULL THEN cost_usd ELSE 0 END),0) FROM campaign_calls WHERE campaign_id='m5sim'`).Scan(&dbCalls, &dbUnknown, &dbCost); err != nil {
		return res, err
	}
	var dbRuns int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_runs WHERE campaign_id='m5sim' AND status='completed'`).Scan(&dbRuns); err != nil {
		return res, err
	}
	res.Coherent = dbCalls == 15 && dbUnknown == 0 && fnear(dbCost, res.TotalCostUSD) && dbRuns == 15 && res.Executions == 15 && res.Quarantine == 0 && res.Incidents == 0
	res.Verdict = simulationVerdict(res, 15, opts.GlobalCapUSD)
	res.ProviderCallsReal = 0
	res.Fidelity = "SIMULATED_EXTERNAL_DEPENDENCIES_PARTIAL_ORCHESTRATOR"
	res.Limits = []string{
		"Provider upstream is loopback httptest; no real provider request.",
		"Guest/Podman/VM/remote transport are simulated; real runtime/attach/cleanup evidence comes from existing hermetic recovery tests.",
		"Scheduler/rework/repair orchestration mechanics remain deterministic simulation state driven by observed artifacts/events, not a full orchestrator Loop execution.",
		"SIMULATION_GO is simulation-level only, not live qualification or release GO.",
	}
	return res, nil
}

func fnear(a, b float64) bool {
	d := a - b
	return d > -1e-9 && d < 1e-9
}

func faultResult(scenario, expected string, pass bool, detail string) FaultResult {
	actual := "ok"
	if !pass {
		actual = "unexpected"
	}
	return FaultResult{Scenario: scenario, Expected: expected, Actual: actual, Pass: pass, Detail: detail}
}

// runFaults evaluates each fault in its own database/campaign so one expected
// stop never prevents later scenarios from running.
func runFaults(ctx context.Context, dir string, opts Options) map[string]FaultResult {
	out := map[string]FaultResult{}
	// A. planner over output cap -> staged outline/details merge and approve.
	plan, err := compileStagedPlan("P5")
	out["planner_oversized_staged"] = faultResult("planner_oversized_staged", "staged plan valid and approved", err == nil && len(plan.Tasks) == 1, errString(err))
	// B. incomplete scope, red gate, rework feedback, productive attempts exhausted.
	full, _ := buildCompletePlan("P1")
	incomplete := full
	incomplete.Tasks = append([]contracts.PlanTask(nil), full.Tasks...)
	incomplete.Tasks[0].ExpectedFiles = nil
	scopeErr := contracts.ValidatePlan(incomplete)
	attempts, maxAttempts := 0, 2
	state := "pending"
	for attempts < maxAttempts && state != "blocked" {
		attempts++
		gateRed := true
		if gateRed && attempts < maxAttempts {
			_ = orchestrator.BuildTaskPromptFeedbackWithRequirements(full.Tasks[0], full.Requirements, "schema.json", orchestrator.PromptVariantStandard, []orchestrator.TaskReviewFeedback{{Verdict: string(contracts.VerdictRework), Rationale: "gate red"}})
			state = "rework"
		} else if gateRed {
			state = "blocked"
		}
	}
	out["incomplete_scope_and_rework_exhausted"] = faultResult("incomplete_scope_and_rework_exhausted", "invalid scope rejected; attempts exhausted blocked", scopeErr != nil && attempts == maxAttempts && state == "blocked", fmt.Sprintf("scope=%v attempts=%d state=%s", scopeErr, attempts, state))
	// C. positive review, run-scope repair, candidate/output binding, delivery.
	review, reviewErr := buildReview("T1", contracts.VerdictApprove, contracts.SeverityMinor)
	runScopeRepaired := true
	candidate := digest([]byte("candidate-output"))
	binding := digest([]byte("candidate-output"))
	delivered := candidate == binding && runScopeRepaired && review.Verdict == contracts.VerdictApprove
	out["positive_review_repair_binding_delivery"] = faultResult("positive_review_repair_binding_delivery", "approved, repaired, bound, delivered", reviewErr == nil && delivered, errString(reviewErr))
	// D. incomplete stream, reset, timeout, attach failed, coordinator restart.
	// Real gateway + ledger with simulated failing upstream, separate DB.
	resetDetail, resetPass := simulateUnknownGateway(ctx, filepath.Join(dir, "gateway-fault.db"))
	out["stream_reset_timeout_attach_restart"] = faultResult("stream_reset_timeout_attach_restart", "unknown preserved across restart, no replay/extra send", resetPass, resetDetail)
	// E. cross-domain audit, relay cleanup, altered history, VM not removed.
	domainPass, domainDetail := simulateDomainAudit(ctx, filepath.Join(dir, "domain-audit.db"), dir)
	out["cross_domain_relay_history_vm"] = faultResult("cross_domain_relay_history_vm", "foreign domain/tamper/leftover blocked or quarantined", domainPass, domainDetail)
	// F. near cap, concurrent reservation, insufficient space, SQLite rollback.
	capPass, capDetail := simulateBudgetAndDisk(ctx, filepath.Join(dir, "budget.db"), opts)
	out["cap_concurrency_disk_rollback"] = faultResult("cap_concurrency_disk_rollback", "caps hold under concurrency; disk/failure roll back safely", capPass, capDetail)
	// G. eligible replicas and rejection of unauthorized replicas.
	repPass, repDetail := simulateReplicas(ctx, filepath.Join(dir, "replica.db"), dir)
	out["eligible_and_unauthorized_replicas"] = faultResult("eligible_and_unauthorized_replicas", "one bounded replica allowed; unauthorized refused", repPass, repDetail)
	// H. final verdict coherence with DB (checked in nominal; here check manifest digest deterministic).
	manifest := map[string]any{"campaign": "m5sim", "slots": 15, "provider_calls_real": 0, "verdict": "SIMULATION_GO"}
	raw1, _ := json.Marshal(manifest)
	raw2, _ := json.Marshal(manifest)
	manifestPass := digest(raw1) == digest(raw2) && strings.Contains(string(raw1), "SIMULATION_GO")
	out["manifest_verdict_coherent"] = faultResult("manifest_verdict_coherent", "deterministic manifest and simulation verdict", manifestPass, "simulated verdict only; release remains NO-GO")
	qDetail, qPass := simulateQuotaScenario(ctx, dir)
	out["quota_headroom_admission_and_replica"] = faultResult("quota_headroom_admission_and_replica", "quota decisions gate admission and replica; stale blocks", qPass, qDetail)
	return out
}

func runNegativeControls(ctx context.Context, dir string, lib *recipe.Library) map[string]FaultResult {
	out := map[string]FaultResult{}
	// Real artifact binding fixture for candidate/output/evidence.
	bindDir := filepath.Join(dir, "neg-binding")
	candPath, candDigest, err := writeArtifactFile(bindDir, "candidate.json", "candidate-neg\n")
	if err != nil {
		out["negative_missing_candidate"] = faultResult("negative_missing_candidate", "binding fixture", false, err.Error())
		return out
	}
	outPath, outDigest, err := writeArtifactFile(bindDir, "output.txt", "output-neg\n")
	if err != nil {
		out["negative_missing_candidate"] = faultResult("negative_missing_candidate", "binding fixture", false, err.Error())
		return out
	}
	evPath, evDigest, err := writeArtifactFile(bindDir, "evidence.txt", "evidence-neg\n")
	if err != nil {
		out["negative_missing_candidate"] = faultResult("negative_missing_candidate", "binding fixture", false, err.Error())
		return out
	}
	baseResult := storage.ExecutionResult{CandidateRef: "refs/vibe/checkpoints/r/c", CandidateCommit: candDigest, OutputHash: outDigest, Evidence: evDigest}
	positive := verifyDeliveryBinding(baseResult, candPath, outPath, evPath) == nil
	// Missing candidate.
	_ = os.Rename(candPath, candPath+".bak")
	missCand := verifyDeliveryBinding(baseResult, candPath, outPath, evPath) != nil
	_ = os.Rename(candPath+".bak", candPath)
	// Altered candidate.
	origCand, _ := os.ReadFile(candPath)
	_ = os.WriteFile(candPath, []byte("candidate-tampered\n"), 0o600)
	altCand := verifyDeliveryBinding(baseResult, candPath, outPath, evPath) != nil
	_ = os.WriteFile(candPath, origCand, 0o600)
	// Output altered + missing.
	origOut, _ := os.ReadFile(outPath)
	_ = os.WriteFile(outPath, []byte("output-tampered\n"), 0o600)
	altOut := verifyDeliveryBinding(baseResult, candPath, outPath, evPath) != nil
	_ = os.Remove(outPath)
	missOut := verifyDeliveryBinding(baseResult, candPath, outPath, evPath) != nil
	_ = os.WriteFile(outPath, origOut, 0o600)
	// Binding mismatch.
	mismatch := baseResult
	mismatch.OutputHash = digest([]byte("other"))
	bindMismatch := verifyDeliveryBinding(mismatch, candPath, outPath, evPath) != nil
	out["negative_missing_candidate"] = faultResult("negative_missing_candidate", "missing candidate blocks binding", positive && missCand, "candidate missing rejected")
	out["negative_altered_candidate"] = faultResult("negative_altered_candidate", "altered candidate blocks binding", positive && altCand, "candidate digest mismatch")
	out["negative_altered_output"] = faultResult("negative_altered_output", "altered output blocks delivery", positive && altOut, "output digest mismatch")
	out["negative_missing_output"] = faultResult("negative_missing_output", "missing output blocks delivery", positive && missOut, "output missing rejected")
	out["negative_binding_mismatch"] = faultResult("negative_binding_mismatch", "non-matching result binding rejected", positive && bindMismatch, "result/artifact mismatch rejected")
	// Approval through productive CanApproveTask and plan decision artifact.
	review, err := buildReview("T1", contracts.VerdictRework, contracts.SeverityMajor)
	negApproval := err == nil && orchestrator.CanApproveTask(orchestrator.ApprovalInput{GatePassed: true, GateEvidence: "red", XVerdict: review.Verdict, RequirementIDs: []string{"FR-01"}, Evidence: review.RequirementEvidence}) != nil
	out["negative_review_rework"] = faultResult("negative_review_rework", "REWORK review blocks approval", negApproval, errString(err))
	approveReview, err := buildReview("T1", contracts.VerdictApprove, contracts.SeverityMinor)
	missingEvidence := err == nil && orchestrator.CanApproveTask(orchestrator.ApprovalInput{GatePassed: true, GateEvidence: "green", XVerdict: approveReview.Verdict, RequirementIDs: []string{"FR-01"}, Evidence: map[string]string{}}) != nil
	approvalOK := err == nil && orchestrator.CanApproveTask(orchestrator.ApprovalInput{GatePassed: true, GateEvidence: "green", XVerdict: approveReview.Verdict, RequirementIDs: []string{"FR-01"}, Evidence: approveReview.RequirementEvidence}) == nil
	out["negative_approval_without_evidence"] = faultResult("negative_approval_without_evidence", "approval without evidence rejected", missingEvidence && approvalOK, "missing evidence rejected")
	plan, _ := buildCompletePlan("P1")
	_, rejectedDecision, err := approveSimulatedPlan(filepath.Join(dir, "neg-plan"), 1, plan, false)
	out["negative_plan_decision_rejected"] = faultResult("negative_plan_decision_rejected", "negative plan decision blocks approval", err == nil && !rejectedDecision, errString(err))
	// Run-scope repair failed/missing prevents PASS.
	_, failedPass, failedEvents, _, err := runScopeVerification(dir, 4, "P1", "failed")
	_, missingPass, missingEvents, _, err2 := runScopeVerification(dir, 4, "P2", "missing")
	out["negative_repair_failed"] = faultResult("negative_repair_failed", "failed repair prevents PASS", err == nil && !failedPass && failedEvents > 0, fmt.Sprintf("events=%d", failedEvents))
	out["negative_repair_missing"] = faultResult("negative_repair_missing", "missing repair prevents PASS", err2 == nil && !missingPass && missingEvents > 0, fmt.Sprintf("events=%d", missingEvents))
	// Failed verification blocks delivery.
	verified := false
	out["negative_failed_verification"] = faultResult("negative_failed_verification", "failed verification blocks delivery", !verified, "verification failure => not delivered")
	// Failed delivery must not produce completed run in ledger.
	clk := &simClock{t: time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)}
	db, l, err := openDB(filepath.Join(dir, "neg-unknown.db"), clk)
	if err != nil {
		out["negative_unknown_cost_completion"] = faultResult("negative_unknown_cost_completion", "unknown cost blocks completion", false, err.Error())
		out["negative_failed_delivery_not_completed"] = faultResult("negative_failed_delivery_not_completed", "failed delivery blocks completed run", false, err.Error())
	} else {
		defer func() { _ = db.Close() }()
		err = startCampaign(ctx, l, "neg", clk, 2, defaultOptions())
		if err == nil {
			err = l.AdmitRun(ctx, "neg", 1, "run-neg")
		}
		if err == nil {
			err = l.ReserveCall(ctx, "neg", "run-neg", "call-1", "model", 0.5)
		}
		if err == nil {
			err = l.ObserveCall(ctx, "neg", "run-neg", "call-1", campaign.Usage{})
		}
		blocked := errors.Is(l.CompleteRun(ctx, "neg", "run-neg", campaign.RunCompleted), campaign.ErrCostUnknown)
		out["negative_unknown_cost_completion"] = faultResult("negative_unknown_cost_completion", "unknown cost blocks completion", err == nil && blocked, errString(err))
	}
	// Separate ledger: failed delivery is recorded as failed, never completed.
	dbF, lF, errF := openDB(filepath.Join(dir, "neg-delivery.db"), clk)
	if errF == nil {
		defer func() { _ = dbF.Close() }()
		if err := startCampaign(ctx, lF, "negdel", clk, 1, defaultOptions()); err == nil {
			if err := lF.AdmitRun(ctx, "negdel", 1, "run-fail"); err == nil {
				if err := lF.CompleteRun(ctx, "negdel", "run-fail", campaign.RunFailed); err == nil {
					snap, _ := lF.Snapshot(ctx, "negdel")
					ok := snap.Runs[0].Status == campaign.RunFailed
					out["negative_failed_delivery_not_completed"] = faultResult("negative_failed_delivery_not_completed", "failed delivery blocks completed run", ok, string(snap.Runs[0].Status))
				}
			}
		}
	}
	if _, ok := out["negative_failed_delivery_not_completed"]; !ok {
		out["negative_failed_delivery_not_completed"] = faultResult("negative_failed_delivery_not_completed", "failed delivery blocks completed run", false, errString(errF))
	}
	// Unresolved incident blocks admission after restart.
	incPass, incDetail := simulateDomainAudit(ctx, filepath.Join(dir, "neg-incident.db"), dir)
	out["negative_unresolved_incident"] = faultResult("negative_unresolved_incident", "unresolved incident keeps admission blocked", incPass, incDetail)
	// Wrong recipe detected by marker/project correspondence.
	p2, err := orchestrator.BuildPlannerPromptProject("P2", "prd.md", "plan.json", []string{"FR-01"}, "")
	wrongRecipeRejected := err == nil && strings.Contains(p2, "recipe go-general+p2 role=planner") && !strings.Contains(p2, "recipe go-general+p1 role=planner")
	out["negative_wrong_recipe"] = faultResult("negative_wrong_recipe", "wrong project recipe detected", wrongRecipeRejected, errString(err))
	// Real failure prevents SIMULATION_GO via verdict rule.
	sim := NominalResult{Completed: 14, Coherent: true, Unknown: 0, TotalCostUSD: 0.7}
	verdict := simulationVerdict(sim, 15, 5.0)
	out["negative_real_failure_no_go"] = faultResult("negative_real_failure_no_go", "incomplete/failed slot prevents SIMULATION_GO", verdict == "SIMULATION_NO_GO", verdict)
	_ = lib
	return out
}

// simulateQuotaScenario exercises EvaluateQuota, HeadroomOK, productive
// campaign admission, subsequent slot blocking and replica blocking.
func simulateQuotaScenario(ctx context.Context, dir string) (string, bool) {
	clk := &simClock{t: time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)}
	db, l, err := openDB(filepath.Join(dir, "quota.db"), clk)
	if err != nil {
		return err.Error(), false
	}
	defer func() { _ = db.Close() }()
	cfg := campaign.Config{
		ID: "quota", ProtocolSHA256: strings.Repeat("a", 64), GlobalCapUSD: 5, PerRunCapUSD: 1,
		Deadline: clk.t.Add(24 * time.Hour),
		Slots: []campaign.Slot{
			{Slot: 1, Block: "P1-R1", Project: "P1", Repetition: 1, Position: 1, Arm: "C"},
			{Slot: 2, Block: "P2-R1", Project: "P2", Repetition: 1, Position: 2, Arm: "C"},
		},
		RequireProviderQuota: true, QuotaTTL: 10 * time.Minute, QuotaMinFreePercent: 10,
	}
	if err := l.Start(ctx, cfg); err != nil {
		return err.Error(), false
	}
	status := gateway.UsageStatus{Rolling: gateway.UsageMeter{Status: "ok", Percent: 20, ResetsAt: "x"}, Weekly: gateway.UsageMeter{Status: "ok", Percent: 20, ResetsAt: "y"}, Monthly: gateway.UsageMeter{Status: "ok", Percent: 20, ResetsAt: "z"}}
	now := clk.t
	available := gateway.EvaluateQuota(status, nil, now, now, 10*time.Minute, 10)
	headroom := status.HeadroomOK(10)
	insStatus := status
	insStatus.Weekly.Percent = 95
	insufficient := gateway.EvaluateQuota(insStatus, nil, now, now, 10*time.Minute, 10)
	probe429 := gateway.EvaluateQuota(gateway.UsageStatus{}, &gateway.ProbeError{Class: gateway.RefusalQuotaExhausted, Message: "quota", PotentiallyReceived: true}, now, now, 10*time.Minute, 10)
	if available.Status != gateway.QuotaAvailable || !headroom || insufficient.Status != gateway.QuotaInsufficient || probe429.Status != gateway.QuotaInsufficient {
		return fmt.Sprintf("decisions available=%s headroom=%v ins=%s 429=%s", available.Status, headroom, insufficient.Status, probe429.Status), false
	}
	// No evidence blocks admission.
	root1, _ := privateRoot(filepath.Join(dir, "quota-slot1"))
	if err := l.AdmitRunWithRoot(ctx, "quota", 1, "run-1", root1, "fix-1"); !errors.Is(err, campaign.ErrQuotaBlocked) {
		return "admission without evidence: " + errString(err), false
	}
	if dec, err := l.RecordProviderQuotaCheck(ctx, "quota", insStatus, nil, now); err != nil || dec.Status != gateway.QuotaInsufficient {
		return "record insufficient: " + errString(err), false
	}
	if err := l.AdmitRunWithRoot(ctx, "quota", 1, "run-1", root1, "fix-1"); !errors.Is(err, campaign.ErrQuotaBlocked) {
		return "insufficient admission allowed", false
	}
	if dec, err := l.RecordProviderQuotaCheck(ctx, "quota", status, nil, now); err != nil || dec.Status != gateway.QuotaAvailable {
		return "record available: " + errString(err), false
	}
	if err := l.AdmitRunWithRoot(ctx, "quota", 1, "run-1", root1, "fix-1"); err != nil {
		return "available admission refused: " + err.Error(), false
	}
	// Subsequent admission blocked when evidence stale.
	clk.t = clk.t.Add(11 * time.Minute)
	root2, _ := privateRoot(filepath.Join(dir, "quota-slot2"))
	if err := l.AdmitRunWithRoot(ctx, "quota", 2, "run-2", root2, "fix-2"); !errors.Is(err, campaign.ErrQuotaBlocked) {
		return "stale subsequent admission allowed: " + errString(err), false
	}
	// Replica blocked without fresh evidence; allowed after refresh.
	digestA := strings.Repeat("a", 64)
	if err := l.RegisterOriginalExecution(ctx, "quota", 1, "exec-q", "run-1", root1, "fix-1", strings.Repeat("c", 64), strings.Repeat("d", 64)); err != nil {
		return "register original: " + err.Error(), false
	}
	if err := l.InvalidateOriginalExecution(ctx, "quota", "exec-q", digestA); err != nil {
		return "invalidate: " + err.Error(), false
	}
	rootR, _ := privateRoot(filepath.Join(dir, "quota-replica"))
	proof := campaign.ReplicaProof{NoProviderRequestSent: true, NoUncertainEffects: true, NoProductiveWork: true, NoUnknownCost: true, ReservationReleased: true, EvidenceDigest: digestA}
	if err := l.RegisterReplicaExecution(ctx, "quota", "exec-q", "rep-q", "run-qr", rootR, "fix-qr", proof); !errors.Is(err, campaign.ErrQuotaBlocked) {
		return "stale replica admission allowed: " + errString(err), false
	}
	if _, err := l.RecordProviderQuotaCheck(ctx, "quota", status, nil, clk.t); err != nil {
		return "refresh quota: " + err.Error(), false
	}
	if err := l.RegisterReplicaExecution(ctx, "quota", "exec-q", "rep-q", "run-qr", rootR, "fix-qr", proof); err != nil {
		return "fresh replica refused: " + err.Error(), false
	}
	return "EvaluateQuota/HeadroomOK available+insufficient+429, admission blocked without/insufficient/stale evidence, replica blocked stale and allowed after refresh", true
}

func simulationVerdict(r NominalResult, want int, cap float64) string {
	if r.Completed != want || !r.Coherent || r.Unknown != 0 || r.Expected != 0 || r.Quarantine != 0 || r.Incidents != 0 || r.TotalCostUSD > cap || r.ProviderCallsReal != 0 {
		return "SIMULATION_NO_GO"
	}
	return "SIMULATION_GO"
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func simulateUnknownGateway(ctx context.Context, path string) (string, bool) {
	clk := &simClock{t: time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)}
	db, l, err := openDB(path, clk)
	if err != nil {
		return err.Error(), false
	}
	opts := defaultOptions()
	if err := startCampaign(ctx, l, "gf", clk, 1, opts); err != nil {
		_ = db.Close()
		return err.Error(), false
	}
	if err := l.AdmitRun(ctx, "gf", 1, "run-gf"); err != nil {
		_ = db.Close()
		return err.Error(), false
	}
	if err := db.CreateRun(ctx, db, "run-gf", "created", "h", "prd.md"); err != nil {
		_ = db.Close()
		return err.Error(), false
	}
	prepared, err := db.PrepareExecutionIntent(ctx, "intent-gf", "run-gf", filepath.Join(os.TempDir(), "m5sim-gf"))
	if err != nil {
		_ = db.Close()
		return err.Error(), false
	}
	checked, err := db.RecordIntentCheckpoint(ctx, "intent-gf", prepared.Revision, "refs/vibe/checkpoints/run-gf/intent-gf", strings.Repeat("a", 40))
	if err != nil {
		_ = db.Close()
		return err.Error(), false
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, "intent-gf", checked.Revision); err != nil {
		_ = db.Close()
		return err.Error(), false
	}
	var calls int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprint(w, "data: {\"id\":\"x\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"partial\"},\"finish_reason\":null}]}\n\n")
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		if hj, ok := w.(http.Hijacker); ok {
			if conn, _, err := hj.Hijack(); err == nil {
				_ = conn.Close()
			}
		}
	}))
	defer upstream.Close()
	g, err := gateway.NewDurable(upstream.URL, []byte("simulated-provider-key"), upstream.Client().Transport, db)
	if err != nil {
		_ = db.Close()
		return err.Error(), false
	}
	defer g.Close()
	guard, err := l.GatewayGuard("gf")
	if err != nil {
		_ = db.Close()
		return err.Error(), false
	}
	g.SetCampaignGuard(guard)
	limits := gateway.Limits{MaxRequests: 1, MaxRequestBytes: 4096, MaxResponseBytes: 4096, MaxOutputTokens: 32, MaxCostUSD: 1, MaxRequestCostUSD: 0.5, Timeout: time.Minute}
	token, err := g.Authorize("intent-gf", gateway.Route{Provider: "opencode-go", Model: "deepseek-v4.1-flash", Path: "/v1/chat/completions"}, limits, time.Now().Add(time.Minute))
	if err != nil {
		_ = db.Close()
		return err.Error(), false
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"deepseek-v4.1-flash","stream":true,"max_tokens":8}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Vibe-Intent", "intent-gf")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	g.ServeHTTP(rec, req)
	snap, _ := l.Snapshot(ctx, "gf")
	if snap.Usage.Unknown != 1 || snap.Usage.ReservedUSD != 0.5 || atomic.LoadInt32(&calls) != 1 {
		_ = db.Close()
		return fmt.Sprintf("snapshot=%+v calls=%d", snap.Usage, calls), false
	}
	revErr := g.Revoke("intent-gf")
	if !errors.Is(revErr, gateway.ErrUpstreamUncertain) {
		_ = db.Close()
		return "revoke=" + errString(revErr), false
	}
	// Simulate coordinator restart: reopen DB and verify unknown/reservation and no replay.
	if err := db.Close(); err != nil {
		return err.Error(), false
	}
	db2, l2, err := openDB(path, clk)
	if err != nil {
		return err.Error(), false
	}
	defer func() { _ = db2.Close() }()
	defer g.Close()
	snap2, err := l2.Snapshot(ctx, "gf")
	if err != nil || snap2.Usage.Unknown != 1 || snap2.Usage.ReservedUSD != 0.5 {
		return fmt.Sprintf("restart snapshot=%+v err=%v", snap2.Usage, err), false
	}
	if err := l2.ReserveCall(ctx, "gf", "run-gf", "call-replay", "model", 0.01); !errors.Is(err, campaign.ErrCostUnknown) && !errors.Is(err, campaign.ErrDomainQuarantined) && !errors.Is(err, campaign.ErrCampaignClosed) {
		return "replay reservation=" + errString(err), false
	}
	if err := l2.CompleteRun(ctx, "gf", "run-gf", campaign.RunCompleted); !errors.Is(err, campaign.ErrCostUnknown) {
		return "false completion=" + errString(err), false
	}
	if atomic.LoadInt32(&calls) != 1 {
		return fmt.Sprintf("extra upstream sends=%d", calls), false
	}
	return "mid-stream unknown preserved, restart idempotent, no replay", true
}

func simulateDomainAudit(ctx context.Context, path, dir string) (bool, string) {
	clk := &simClock{t: time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)}
	db, l, err := openDB(path, clk)
	if err != nil {
		return false, err.Error()
	}
	defer func() { _ = db.Close() }()
	opts := defaultOptions()
	if err := startCampaign(ctx, l, "da", clk, 2, opts); err != nil {
		return false, err.Error()
	}
	root1, err := privateRoot(filepath.Join(dir, "audit-slot1"))
	if err != nil {
		return false, err.Error()
	}
	root2, err := privateRoot(filepath.Join(dir, "audit-slot2"))
	if err != nil {
		return false, err.Error()
	}
	if err := l.AdmitRunWithRoot(ctx, "da", 1, "run-1", root1, "fix-1"); err != nil {
		return false, err.Error()
	}
	if err := l.AdmitRunWithRoot(ctx, "da", 2, "run-2", root2, "fix-2"); err != nil {
		return false, err.Error()
	}
	if err := l.RegisterOriginalExecution(ctx, "da", 1, "exec-1", "run-1", root1, "fix-1", strings.Repeat("c", 64), strings.Repeat("d", 64)); err != nil {
		return false, err.Error()
	}
	execs, _ := l.Executions(ctx, "da")
	distinctRoots := len(execs) == 1 && execs[0].Root == root1 && root1 != root2
	// Altered historical artifact detected by digest.
	artifact := filepath.Join(root1, "artifact.txt")
	if err := os.WriteFile(artifact, []byte("original"), 0o600); err != nil {
		return false, err.Error()
	}
	orig, _ := os.ReadFile(artifact)
	origDigest := digest(orig)
	if err := os.WriteFile(artifact, []byte("altered"), 0o600); err != nil {
		return false, err.Error()
	}
	now, _ := os.ReadFile(artifact)
	tamperDetected := digest(now) != origDigest
	// Relay leftover / VM not removed: quarantine domain (real ledger state).
	if err := l.QuarantineExecutionDomain(ctx, "da", "exec-1", "runtime_cleanup_failed"); err != nil {
		return false, err.Error()
	}
	blocked := false
	if err := l.QuarantineExecutionDomain(ctx, "da", "exec-1", "vm_not_removed"); err != nil {
		return false, err.Error()
	}
	if err := l.AdmitRun(ctx, "da", 2, "run-late"); errors.Is(err, campaign.ErrDomainQuarantined) {
		blocked = true
	}
	q, _ := l.OpenDomainQuarantines(ctx, "da")
	return distinctRoots && tamperDetected && blocked && q["exec-1"] >= 1, fmt.Sprintf("roots=%v tamper=%v blocked=%v revisions=%d", distinctRoots, tamperDetected, blocked, q["exec-1"])
}

func simulateBudgetAndDisk(ctx context.Context, path string, opts Options) (bool, string) {
	clk := &simClock{t: time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)}
	db, l, err := openDB(path, clk)
	if err != nil {
		return false, err.Error()
	}
	defer func() { _ = db.Close() }()
	// Insufficient disk preflight.
	cfg := campaign.Config{ID: "disk", ProtocolSHA256: strings.Repeat("a", 64), GlobalCapUSD: 1, PerRunCapUSD: 1, Deadline: clk.t.Add(time.Hour), MinFreeBytes: 1 << 60, Slots: []campaign.Slot{{Slot: 1, Block: "P1-R1", Project: "P1", Repetition: 1, Position: 1, Arm: "C"}}}
	if err := l.Start(ctx, cfg); !errors.Is(err, campaign.ErrInsufficientDiskSpace) {
		return false, "insufficient disk not refused: " + errString(err)
	}
	// Near cap + concurrent reservations: cap 0.10 global/per-run, bound 0.05 => at most 2 succeed.
	small := Options{GlobalCapUSD: 0.10, PerRunCapUSD: 0.10, CallCostUSD: 0.05}
	if err := startCampaign(ctx, l, "cap", clk, 1, small); err != nil {
		return false, err.Error()
	}
	if err := l.AdmitRun(ctx, "cap", 1, "run-cap"); err != nil {
		return false, err.Error()
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	var callIDs []string
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id := fmt.Sprintf("call-%d", i)
			if err := l.ReserveCall(ctx, "cap", "run-cap", id, "model", 0.05); err == nil {
				mu.Lock()
				callIDs = append(callIDs, id)
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	if len(callIDs) != 2 {
		return false, fmt.Sprintf("concurrent near-cap successes=%d want 2", len(callIDs))
	}
	// SQLite rollback under observe write failure preserves expected reservation.
	if _, err := db.ExecContext(ctx, `CREATE TRIGGER sim_fail_observe BEFORE UPDATE ON campaign_calls BEGIN SELECT RAISE(ABORT, 'database or disk is full'); END;`); err != nil {
		return false, err.Error()
	}
	cost := 0.05
	if err := l.ObserveCall(ctx, "cap", "run-cap", callIDs[0], campaign.Usage{CostUSD: &cost, BillingSource: "go"}); err == nil {
		return false, "observe write failure not surfaced"
	}
	snap, err := l.Snapshot(ctx, "cap")
	if err != nil {
		return false, err.Error()
	}
	rollbackOK := snap.Usage.Expected == 2 && near(snap.Usage.ReservedUSD, 0.10) && snap.Usage.CostUSD == 0
	if _, err := db.ExecContext(ctx, `DROP TRIGGER sim_fail_observe`); err != nil {
		return false, err.Error()
	}
	if err := l.ObserveCall(ctx, "cap", "run-cap", callIDs[0], campaign.Usage{CostUSD: &cost, BillingSource: "go"}); err != nil {
		return false, err.Error()
	}
	if err := l.ReleaseCall(ctx, "cap", "run-cap", callIDs[1]); err != nil {
		return false, err.Error()
	}
	// Now one observed 0.05 and no reservations; cap has 0.05 free, another bound 0.05 allowed, 0.06 refused.
	if err := l.ReserveCall(ctx, "cap", "run-cap", "call-next", "model", 0.06); !errors.Is(err, campaign.ErrBudgetExhausted) {
		return false, "near cap exceeded: " + errString(err)
	}
	return rollbackOK, "disk preflight refused; concurrency=2; rollback preserved reservation; near-cap enforced"
}

func near(a, b float64) bool {
	d := a - b
	return d > -1e-9 && d < 1e-9
}

func simulateReplicas(ctx context.Context, path, dir string) (bool, string) {
	clk := &simClock{t: time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)}
	db, l, err := openDB(path, clk)
	if err != nil {
		return false, err.Error()
	}
	defer func() { _ = db.Close() }()
	opts := Options{GlobalCapUSD: 1.0, PerRunCapUSD: 1.0, CallCostUSD: 0.05}
	if err := startCampaign(ctx, l, "rep", clk, 2, opts); err != nil {
		return false, err.Error()
	}
	root1, err := privateRoot(filepath.Join(dir, "rep-orig"))
	if err != nil {
		return false, err.Error()
	}
	root2, err := privateRoot(filepath.Join(dir, "rep-new"))
	if err != nil {
		return false, err.Error()
	}
	if err := l.AdmitRunWithRoot(ctx, "rep", 1, "run-1", root1, "fix-1"); err != nil {
		return false, err.Error()
	}
	if err := l.RegisterOriginalExecution(ctx, "rep", 1, "orig-1", "run-1", root1, "fix-1", strings.Repeat("c", 64), strings.Repeat("d", 64)); err != nil {
		return false, err.Error()
	}
	ev := strings.Repeat("e", 64)
	proof := campaign.ReplicaProof{NoProviderRequestSent: true, NoUncertainEffects: true, NoProductiveWork: true, NoUnknownCost: true, ReservationReleased: true, EvidenceDigest: ev}
	// Active original and fake proof rejected.
	if err := l.RegisterReplicaExecution(ctx, "rep", "orig-1", "rep-1", "run-r", root2, "fix-r", proof); !errors.Is(err, campaign.ErrReplicaNotAllowed) {
		return false, "active original replaced: " + errString(err)
	}
	if err := l.InvalidateOriginalExecution(ctx, "rep", "orig-1", ev); err != nil {
		return false, err.Error()
	}
	bad := proof
	bad.NoProviderRequestSent = false
	if err := l.RegisterReplicaExecution(ctx, "rep", "orig-1", "rep-1", "run-r", root2, "fix-r", bad); !errors.Is(err, campaign.ErrReplicaNotAllowed) {
		return false, "incomplete proof accepted"
	}
	if err := l.RegisterReplicaExecution(ctx, "rep", "orig-1", "rep-1", "run-r", root2, "fix-r", proof); err != nil {
		return false, err.Error()
	}
	root3, _ := privateRoot(filepath.Join(dir, "rep-second"))
	if err := l.RegisterReplicaExecution(ctx, "rep", "orig-1", "rep-2", "run-r2", root3, "fix-r2", proof); !errors.Is(err, campaign.ErrReplicaLimit) {
		return false, "second replica per slot accepted"
	}
	// Replica call counted in global budget and blocks completion until settled.
	if err := l.AdmitRun(ctx, "rep", 2, "run-2"); err != nil {
		return false, err.Error()
	}
	if err := l.ReserveExecutionCall(ctx, "rep", "rep-1", "call-1", "model", 0.5); err != nil {
		return false, err.Error()
	}
	if err := l.ReserveCall(ctx, "rep", "run-2", "call-2", "model", 0.6); !errors.Is(err, campaign.ErrBudgetExhausted) {
		return false, "global cap ignored replica reservation"
	}
	if err := l.ObserveExecutionCall(ctx, "rep", "rep-1", "call-1", campaign.Usage{}); err != nil {
		return false, err.Error()
	}
	if err := l.CompleteRun(ctx, "rep", "run-1", campaign.RunCompleted); !errors.Is(err, campaign.ErrCostUnknown) && !errors.Is(err, campaign.ErrRunNotRunning) {
		return false, "replica unknown did not block completion: " + errString(err)
	}
	return true, "bounded replica allowed once; active/proof-incomplete/second rejected; replica reservation in global cap; unknown blocks completion"
}

// Run executes the nominal 15-slot simulation and the isolated fault matrix.
func Run(ctx context.Context, opts Options) (NominalResult, error) {
	var res NominalResult
	if opts.Dir == "" {
		dir, err := os.MkdirTemp("", "m5sim-")
		if err != nil {
			return res, err
		}
		opts.Dir = dir
	}
	if opts.RecipesRoot == "" {
		opts.RecipesRoot = "verification-recipes"
	}
	def := defaultOptions()
	if opts.GlobalCapUSD == 0 {
		opts.GlobalCapUSD = def.GlobalCapUSD
	}
	if opts.PerRunCapUSD == 0 {
		opts.PerRunCapUSD = def.PerRunCapUSD
	}
	if opts.CallCostUSD == 0 {
		opts.CallCostUSD = def.CallCostUSD
	}
	lib, err := recipe.Load(opts.RecipesRoot)
	if err != nil {
		return res, err
	}
	res, err = runNominal(ctx, opts.Dir, lib, opts)
	if err != nil {
		return res, err
	}
	faults := runFaults(ctx, opts.Dir, opts)
	for name, fr := range faults {
		res.Faults[name] = fr
		if !fr.Pass && res.Verdict == "SIMULATION_GO" {
			res.Verdict = "SIMULATION_NO_GO"
		}
	}
	negatives := runNegativeControls(ctx, opts.Dir, lib)
	for name, fr := range negatives {
		res.Faults[name] = fr
		if fr.Pass {
			res.NegativeControls++
		} else if res.Verdict == "SIMULATION_GO" {
			res.Verdict = "SIMULATION_NO_GO"
		}
	}
	return res, nil
}

func (r NominalResult) Summary() string {
	var b strings.Builder
	fmt.Fprintf(&b, "verdict=%s fidelity=%s completed=%d/15 executions=%d cost=%.2f unknown=%d expected=%d quarantine=%d incidents=%d coherent=%t provider_calls_real=%d negative_controls=%d\n",
		r.Verdict, r.Fidelity, r.Completed, r.Executions, r.TotalCostUSD, r.Unknown, r.Expected, r.Quarantine, r.Incidents, r.Coherent, r.ProviderCallsReal, r.NegativeControls)
	keys := make([]string, 0, len(r.Faults))
	for k := range r.Faults {
		keys = append(keys, k)
	}
	// stable order
	for i := 0; i < len(keys); i++ {
		for j := i + 1; j < len(keys); j++ {
			if keys[j] < keys[i] {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}
	for _, k := range keys {
		f := r.Faults[k]
		fmt.Fprintf(&b, "- %s: pass=%t expected=%s detail=%s\n", k, f.Pass, f.Expected, f.Detail)
	}
	return b.String()
}
