package phaseb

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/discovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/offline"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

const trialAcceptance = `package greeting

import "testing"

func TestNormalizeNameAcceptance(t *testing.T) {
	if NormalizeName("  Ada  ") != "Ada" || NormalizeName("   ") != "" {
		t.Fatal("FR-01: normalization failed")
	}
}

func TestGreetingAcceptance(t *testing.T) {
	if Greeting("  Ada  ") != "Hello, Ada!" || Greeting("") != "Hello, guest!" {
		t.Fatal("FR-02: greeting failed")
	}
}
`

// Exercise the real gateway protocol in-process. The test substitutes the
// OpenCode client and Podman/VM boundary; Phase B owns workflow and evidence.
type trialDelta struct {
	Content   string `json:"content"`
	ToolCalls []struct {
		ID       string `json:"id"`
		Function struct {
			Name      string `json:"name"`
			Arguments string `json:"arguments"`
		} `json:"function"`
	} `json:"tool_calls"`
}

func trialGatewayTurn(model string, prompt any, offerWrite bool, followup ...map[string]any) (trialDelta, error) {
	var delta trialDelta
	gw, err := gateway.New("http://127.0.0.1:9", []byte("offline-trial"), newSyntheticUpstream(syntheticTrialV1))
	if err != nil {
		return delta, err
	}
	defer gw.Close()
	const endpoint = "/v1/chat/completions"
	const intent = "trial-test"
	token, err := gw.Authorize(intent, gateway.Route{Provider: "opencode-go", Path: endpoint, Model: model}, gateway.Limits{
		MaxRequests: 2, MaxRequestBytes: 1 << 20, MaxResponseBytes: 1 << 20, Timeout: time.Minute,
	}, time.Now().Add(time.Minute))
	if err != nil {
		return delta, err
	}
	messages := append([]map[string]any{{"role": "user", "content": prompt}}, followup...)
	body := map[string]any{"model": model, "stream": true, "messages": messages}
	if offerWrite {
		body["tools"] = []any{map[string]any{"type": "function", "function": map[string]string{"name": "write"}}}
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return delta, err
	}
	req := httptest.NewRequest(http.MethodPost, endpoint, bytes.NewReader(raw))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Vibe-Intent", intent)
	resp := httptest.NewRecorder()
	gw.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		return delta, fmt.Errorf("trial gateway HTTP %d: %s", resp.Code, resp.Body.String())
	}
	for line := range strings.SplitSeq(resp.Body.String(), "\n") {
		payload, ok := strings.CutPrefix(line, "data: ")
		if !ok || payload == "[DONE]" {
			continue
		}
		var chunk struct {
			Choices []struct {
				Delta trialDelta `json:"delta"`
			} `json:"choices"`
		}
		if err := json.Unmarshal([]byte(payload), &chunk); err != nil {
			return delta, err
		}
		for _, choice := range chunk.Choices {
			delta.Content += choice.Delta.Content
			delta.ToolCalls = append(delta.ToolCalls, choice.Delta.ToolCalls...)
		}
	}
	if delta.Content == "" && len(delta.ToolCalls) == 0 {
		return delta, fmt.Errorf("empty trial response: %s", resp.Body.String())
	}
	return delta, nil
}

func applyTrialWrite(stage, prompt string) error {
	delta, err := trialGatewayTurn("synthetic", "\""+prompt+"\"", true)
	if err != nil {
		return err
	}
	if len(delta.ToolCalls) != 1 || delta.ToolCalls[0].Function.Name != "write" {
		return fmt.Errorf("trial developer did not emit exactly one write")
	}
	call := delta.ToolCalls[0]
	var args struct{ FilePath, Content string }
	if err := json.Unmarshal([]byte(call.Function.Arguments), &args); err != nil {
		return err
	}
	name := strings.TrimPrefix(args.FilePath, "/workspace/")
	if args.FilePath != "/workspace/"+name || (name != "normalize.go" && name != "greeting.go") {
		return fmt.Errorf("unexpected trial write target %q", args.FilePath)
	}
	if err := os.WriteFile(filepath.Join(stage, name), []byte(args.Content), 0o600); err != nil {
		return err
	}
	_, err = trialGatewayTurn("synthetic", "\""+prompt+"\"", true,
		map[string]any{"role": "assistant", "tool_calls": []any{map[string]any{"id": call.ID, "type": "function", "function": call.Function}}},
		map[string]any{"role": "tool", "tool_call_id": call.ID, "content": "Wrote file."})
	return err
}

type trialVerifier struct {
	image  string
	ledger verification.RuntimeEffectLedger
}

func (r trialVerifier) Identity() string { return "podman:" + r.image }

func (r trialVerifier) Run(ctx context.Context, req verification.RuntimeRequest) (verification.RuntimeOutcome, error) {
	hash := sha256.Sum256([]byte(req.Binding + strings.Join(req.Command, " ")))
	id := hex.EncodeToString(hash[:])
	resource := "verify:vibe-verify-trial-" + id
	if err := r.ledger.ExpectEffect(ctx, req.Binding, "runtime", resource, r.image); err != nil {
		return verification.RuntimeOutcome{}, err
	}
	if err := r.ledger.ObserveEffect(ctx, req.Binding, "runtime", resource, id); err != nil {
		return verification.RuntimeOutcome{}, err
	}
	cmd := exec.CommandContext(ctx, req.Command[0], req.Command[1:]...)
	cmd.Dir = req.WorkDir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off")
	output, err := cmd.CombinedOutput()
	if cmd.ProcessState == nil {
		return verification.RuntimeOutcome{}, err
	}
	return verification.RuntimeOutcome{ExitCode: cmd.ProcessState.ExitCode(), Stdout: string(output)}, nil
}

func setupTrialProduct(t *testing.T, mode string) (Config, string) {
	t.Helper()
	cfg, _ := fixture(t)
	if err := os.Chmod(cfg.Root, 0o700); err != nil {
		t.Fatal(err)
	}
	cfg.Project = "trial-greeting"
	cfg.ProviderMode, cfg.SyntheticVariant = "synthetic", syntheticTrialV1
	cfg.Plan = nil
	cfg.PlannerAgent, cfg.PlannerModel = "plan", "vibe-fixture/plan"
	cfg.ReviewerAgent, cfg.ReviewerModel = "plan", "vibe-fixture/review"
	cfg.PlanSchema = filepath.Join(cfg.Root, "plan.schema.json")
	cfg.MaxAttempts, cfg.MaxReplans = 1, 0
	cfg.MaxInputTokens, cfg.MaxOutputTokens, cfg.MaxWallSeconds, cfg.MaxCostUSD = 250000, 16384, 180, 1
	cfg.WallSemantics = storage.WallSemanticsActiveV2
	cfg.PRD = "# Greeting\n\n| ID | Priority | Requirement | Acceptance |\n| --- | --- | --- | --- |\n| FR-01 | P0 | Normalize names | Trim whitespace |\n| FR-02 | P0 | Greet a person | Greet the normalized name or guest |\n"
	write := func(path, contents string, mode os.FileMode) {
		t.Helper()
		if err := os.WriteFile(path, []byte(contents), mode); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Remove(filepath.Join(cfg.Source, "app_test.go")); err != nil {
		t.Fatal(err)
	}
	write(cfg.PlanSchema, "{}", 0o600)
	write(filepath.Join(cfg.Source, "smoke_test.go"), "package greeting\nimport \"testing\"\nfunc TestSmoke(t *testing.T) {}\n", 0o600)
	gate := "#!/bin/sh\nset -eu\ngo test ./...\n"
	write(filepath.Join(cfg.Source, "scripts/check"), gate, 0o700)
	write(filepath.Join(cfg.Protected, "scripts/check"), gate, 0o700)
	acceptance := trialAcceptance
	if mode == "fail" {
		acceptance = strings.Replace(acceptance, "Hello, guest!", "Hello, everyone!", 1)
	}
	write(filepath.Join(cfg.Protected, "acceptance_test.go"), acceptance, 0o600)
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", cfg.Source}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %s: %v", args, out, err)
		}
		return strings.TrimSpace(string(out))
	}
	git("add", ".")
	git("-c", "user.name=Trial", "-c", "user.email=trial@example.invalid", "commit", "-qm", "Trial baseline")
	cfg.Baseline = git("rev-parse", "HEAD")
	cfg.Criteria.Requirements = nil
	cfg.Policy = verification.Policy{
		Checks:         []verification.Check{{ID: "trial-task", Command: cfg.GateCommand, Mandatory: true, Scope: verification.ScopeTask}},
		ProtectedPaths: []string{"scripts/check", "acceptance_test.go"}, RunOnlyProtectedPaths: []string{"acceptance_test.go"},
		FunctionalBindingVersion: verification.FunctionalBindingVersion,
	}
	for _, binding := range []verification.FunctionalBinding{
		{RequirementID: "FR-01", CheckID: "trial-fr01", TestFile: "acceptance_test.go", TestName: "TestNormalizeNameAcceptance"},
		{RequirementID: "FR-02", CheckID: "trial-fr02", TestFile: "acceptance_test.go", TestName: "TestGreetingAcceptance"},
	} {
		cfg.Criteria.Requirements = append(cfg.Criteria.Requirements, verification.Criterion{ID: binding.RequirementID, Text: binding.TestName, Mandatory: true})
		cfg.Policy.FunctionalBindings = append(cfg.Policy.FunctionalBindings, binding)
		testName := binding.TestName
		if mode == "missing" && binding.RequirementID == "FR-02" {
			testName = "TestAbsent"
		}
		cfg.Policy.Checks = append(cfg.Policy.Checks, verification.Check{ID: binding.CheckID, Command: []string{"go", "test", "-count=1", "-v", "-run", "^" + testName + "$", "./..."}, Mandatory: true, Covers: []string{binding.RequirementID}, Scope: verification.ScopeRun})
	}
	store := runtimeauthority.NewStore(cfg.Authority)
	record, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg.DomainRef, cfg.JournalRef = record.DomainRef, record.JournalRef
	hostPath := filepath.Join(cfg.Root, "product.json")
	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	write(hostPath, string(raw), 0o600)
	return cfg, hostPath
}

func TestSyntheticTrialProductDelivery(t *testing.T) {
	for _, mode := range []string{"pass", "fail", "missing"} {
		t.Run(mode, func(t *testing.T) {
			runTrialProduct(t, mode)
		})
	}
}

func TestPersonal08ReviewBindingRetry(t *testing.T) {
	for _, mode := range []string{"binding-retry", "binding-blocked", "binding-missing"} {
		t.Run(mode, func(t *testing.T) { runTrialProduct(t, mode) })
	}
}

// Exact FR-01 claim from the persisted personal-08 supervisor review.
const personal08Claim = `{"version":1,"interface":"NormalizeName(name string) string","implementation":"normalize.go","implementation_ref":"ref:normalize.go#NormalizeName","proof":"gate:trusted-vman_rykkf493318j2m1wrtf0-trial-task [\"./scripts/check\"]: pass (exit 0)","test_file":"acceptance_test.go"}`

func runTrialProduct(t *testing.T, mode string) {
	t.Helper()
	fixtureMode := mode
	if mode == "binding-missing" {
		fixtureMode = "missing"
	}
	cfg, configPath := setupTrialProduct(t, fixtureMode)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	oldPlan, oldRun := planCompose, runCompose
	oldPlanner, oldReviewer, oldVerify, oldAudit := newPlannerRunner, newReviewerRunner, newPodmanVerification, newHostAudit
	t.Cleanup(func() {
		planCompose, runCompose = oldPlan, oldRun
		newPlannerRunner, newReviewerRunner, newPodmanVerification, newHostAudit = oldPlanner, oldReviewer, oldVerify, oldAudit
	})
	planCompose = Compose
	badBindingMode := strings.HasPrefix(mode, "binding-")
	supervisorFR01Calls := 0
	newPlannerRunner = func(c Config, _ *podmanruntime.OfflineLauncher, _ *storage.DB, _ string) (orchestrator.AgentRunner, error) {
		return opencode.FuncRunner(func(_ context.Context, request opencode.RunConfig) (opencode.Outcome, error) {
			message := strings.ReplaceAll(request.Message, c.runDir(), "/workspace/.vibe-run")
			return trialAgentOutcome("plan", message)
		}), nil
	}
	newReviewerRunner = func(_ Config, _ *podmanruntime.OfflineLauncher, _ *storage.DB, _ string) (orchestrator.AgentRunner, error) {
		return opencode.FuncRunner(func(_ context.Context, request opencode.RunConfig) (opencode.Outcome, error) {
			promptPath, err := reviewPathArg(request.Message, "instructions in ")
			if err != nil {
				return opencode.Outcome{}, err
			}
			message, err := trialReviewMessage(promptPath, strings.ReplaceAll(request.Message, promptPath, "/workspace/.vibe-review/instructions.md"))
			if err != nil {
				return opencode.Outcome{}, err
			}
			out, err := trialAgentOutcome("review", message)
			if err != nil || !badBindingMode || request.Agent != "build" || !strings.Contains(message, ".tVDE:") {
				return out, err
			}
			supervisorFR01Calls++
			if supervisorFR01Calls == 2 && (!strings.Contains(request.Message, "FR-01") || !strings.Contains(request.Message, "trial-fr01")) {
				return opencode.Outcome{}, fmt.Errorf("correction did not carry the authoritative FR-01 binding")
			}
			if supervisorFR01Calls == 1 || mode == "binding-blocked" {
				var review contracts.Review
				if err := json.Unmarshal([]byte(out.Result.Texts[0]), &review); err != nil {
					return opencode.Outcome{}, err
				}
				review.RequirementEvidence["FR-01"] = personal08Claim
				raw, err := json.Marshal(review)
				out.Result.Texts = []string{string(raw)}
				return out, err
			}
			return out, nil
		}), nil
	}
	newPodmanVerification = func(_ string, image string, ledger verification.RuntimeEffectLedger) (verification.Runtime, error) {
		return trialVerifier{image: image, ledger: ledger}, nil
	}
	newHostAudit = func(j discovery.Journal, _ offline.Launcher, records string) (func(context.Context, string) error, error) {
		d, err := discovery.New(j, &hermeticGuestLauncher{root: cfg.Stages}, records)
		if err != nil {
			return nil, err
		}
		return d.AuditIdle, nil
	}
	runCompose = func(ctx context.Context, c Config) (*Composition, error) {
		comp, err := Compose(ctx, c)
		if err != nil {
			return nil, err
		}
		comp.RequireM2 = false // The fixture substitutes the container and relay processes.
		comp.newGuest = func() (*exec.Cmd, error) {
			guest := c
			guest.Authority, guest.Continuity = "", ""
			guest.GatewayPort = 8080
			raw, err := json.Marshal(guest)
			if err != nil {
				return nil, err
			}
			path := filepath.Join(cfg.Root, "trial-guest.json")
			if err := os.WriteFile(path, raw, 0o600); err != nil {
				return nil, err
			}
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestPhaseBGuestMainHelper$")
			cmd.Env = append(os.Environ(), "GO_WANT_PHASEB_GUESTMAIN=1", "PHASEB_GUEST_CONFIG="+path, "PHASEB_GUEST_ROOT="+cfg.Root, "PHASEB_GUEST_STAGES="+cfg.Stages)
			return cmd, nil
		}
		return comp, nil
	}

	lifecycle := func(action string) (int, string, string) {
		var out, diag bytes.Buffer
		code := ProductMainContext(ctx, []string{"--config", configPath, action}, nil, &out, &diag)
		return code, out.String(), diag.String()
	}
	if code, out, diag := lifecycle("--check"); code != 0 || !strings.Contains(out, "validated") {
		t.Fatalf("check: %d %s %s", code, out, diag)
	}
	if code, out, diag := lifecycle("--plan"); code != 0 || !strings.Contains(out, "awaiting_plan_approval") {
		t.Fatalf("plan: %d %s %s", code, out, diag)
	}
	if code, _, diag := lifecycle("--run"); code == 0 || !strings.Contains(diag, "awaiting_plan_approval") {
		t.Fatalf("unapproved run: %d %s", code, diag)
	}
	db, err := storage.Open(filepath.Join(cfg.stateRoot(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var attempts int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM attempts WHERE run_id=?", cfg.RunID).Scan(&attempts); err != nil || attempts != 0 {
		t.Fatalf("attempts before approval: %d %v", attempts, err)
	}
	var approval string
	if err := db.QueryRowContext(ctx, "SELECT id FROM approvals WHERE run_id=? AND kind='plan_approval' AND status='pending'", cfg.RunID).Scan(&approval); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.ApprovePlan(ctx, db, nil, cfg.RunID, approval, "owner", true, "Trial approved", "trial"); err != nil {
		t.Fatal(err)
	}
	code, out, diag := lifecycle("--run")
	if badBindingMode && supervisorFR01Calls != 2 {
		t.Fatalf("expected one corrected review on the same attempt, got %d supervisor calls: %s", supervisorFR01Calls, diag)
	}
	if mode == "binding-blocked" {
		if code == 0 || !strings.Contains(diag, "functional evidence binding") {
			t.Fatalf("second invalid review did not block: %d %s %s", code, out, diag)
		}
		var invalid, attempts int
		err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reviews WHERE reviewer='build'`).Scan(&invalid)
		if err != nil || invalid != 0 {
			t.Fatalf("invalid review persisted: %d %v", invalid, err)
		}
		err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM attempts WHERE run_id=?`, cfg.RunID).Scan(&attempts)
		if err != nil || attempts != 1 {
			t.Fatalf("unexpected developer retries: %d %v", attempts, err)
		}
		if _, err := os.Stat(filepath.Join(cfg.runDir(), "delivery-manifest.json")); !os.IsNotExist(err) {
			t.Fatalf("unexpected delivery manifest: %v", err)
		}
		return
	}
	switch mode {
	case "binding-retry":
		mode = "pass"
	case "binding-missing":
		mode = "missing"
	}
	if mode == "pass" && (code != 0 || !strings.Contains(out, `"completed":true`)) {
		t.Fatalf("run: %d %s %s", code, out, diag)
	}
	if mode != "pass" && code == 0 {
		t.Fatalf("expected the product to refuse delivery: %s", out)
	}
	if mode == "missing" && !strings.Contains(diag, "functional_coverage_incomplete") {
		t.Fatalf("missing proof was not the reason delivery failed: %s", diag)
	}
	assertTrialAttempts(t, ctx, db, cfg.RunID, mode == "fail")
	assertTrialRunEvidence(t, ctx, db, cfg.RunID, mode)
	raw, err := os.ReadFile(filepath.Join(cfg.runDir(), "delivery-manifest.json"))
	if mode != "pass" {
		if !os.IsNotExist(err) {
			t.Fatalf("unverified candidate delivered: %s (%v)", raw, err)
		}
		return
	}
	var delivery orchestrator.DeliveryManifest
	if err != nil || json.Unmarshal(raw, &delivery) != nil || delivery.Candidate == "" || len(delivery.Functional) != 2 {
		t.Fatalf("invalid delivery: %s (%v)", raw, err)
	}
	for i, entry := range delivery.Functional {
		if entry.RequirementID != fmt.Sprintf("FR-0%d", i+1) || entry.Status != "VERIFIED" || len(entry.Proofs) != 1 ||
			entry.Proofs[0].CandidateCommit != delivery.Candidate || entry.Proofs[0].ManifestID == "" {
			t.Fatalf("missing functional proof: %+v", entry)
		}
	}
}

func trialAgentOutcome(model, message string) (opencode.Outcome, error) {
	delta, err := trialGatewayTurn(model, trialClientContent(message), false)
	return opencode.Outcome{Result: opencode.Result{TerminalReason: "stop", Texts: []string{delta.Content}}}, err
}

func assertTrialAttempts(t *testing.T, ctx context.Context, db *storage.DB, runID string, allowRepair bool) {
	t.Helper()
	rows, err := db.QueryContext(ctx, "SELECT t.title FROM attempts a JOIN tasks t ON t.id=a.task_id WHERE a.run_id=? ORDER BY a.rowid", runID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var titles []string
	for rows.Next() {
		var title string
		if err := rows.Scan(&title); err != nil {
			t.Fatal(err)
		}
		titles = append(titles, title)
	}
	if rows.Err() != nil || len(titles) < 2 || !reflect.DeepEqual(titles[:2], []string{"Normalize names", "Greet a person"}) ||
		(!allowRepair && len(titles) != 2) {
		t.Fatalf("attempt order: %v (%v)", titles, rows.Err())
	}
}

func assertTrialRunEvidence(t *testing.T, ctx context.Context, db *storage.DB, runID, mode string) {
	t.Helper()
	manifests, err := verification.ManifestsForRun(ctx, db, runID)
	if err != nil {
		t.Fatal(err)
	}
	for i := len(manifests) - 1; i >= 0; i-- {
		if manifests[i].Scope != verification.ScopeRun {
			continue
		}
		for _, result := range manifests[i].Results {
			if result.ID != "trial-fr02" {
				continue
			}
			if len(result.FunctionalEvidence) != 1 ||
				result.FunctionalEvidence[0].Observed != (mode != "missing") ||
				result.FunctionalEvidence[0].Passed != (mode == "pass") ||
				result.Passed != (mode != "fail") {
				t.Fatalf("FR-02 evidence for %s: %+v", mode, result)
			}
			return
		}
		break
	}
	t.Fatalf("no integrated FR-02 result for %s", mode)
}
